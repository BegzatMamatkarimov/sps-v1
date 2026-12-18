package httpx

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter is an in-memory sliding-window limiter: at most `limit` events per `window` per key.
type RateLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	now       func() time.Time
	hits      map[string][]time.Time
	lastSweep time.Time // sweeping scans every key: at most once per window
	proxies   TrustedProxies
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, now: time.Now, hits: map[string][]time.Time{}}
}

// Allow records an attempt for key and reports whether it is within the limit.
func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-l.window)
	if len(l.hits) > sweepThreshold && now.Sub(l.lastSweep) >= l.window {
		l.sweep(cutoff)
		l.lastSweep = now
	}
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// sweepThreshold is the number of tracked keys above which expired keys are dropped, so memory stays
// bounded by the number of clients active within one window.
const sweepThreshold = 1024

// sweep removes keys without any hit inside the window. The caller holds the lock.
func (l *RateLimiter) sweep(cutoff time.Time) {
	for key, hits := range l.hits {
		live := false
		for _, t := range hits {
			if t.After(cutoff) {
				live = true
				break
			}
		}
		if !live {
			delete(l.hits, key)
		}
	}
}

// TrustedProxies are the networks whose X-Forwarded-For header may be believed (env TRUSTED_PROXIES).
// The zero value trusts nobody: the client is the peer address.
type TrustedProxies []*net.IPNet

// ParseTrustedProxies reads a comma-separated list of CIDRs or single addresses.
func ParseTrustedProxies(list string) (TrustedProxies, error) {
	var out TrustedProxies
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !strings.Contains(item, "/") {
			ip := net.ParseIP(item)
			if ip == nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an address or CIDR", item)
			}
			bits := 8 * len(ip.To16())
			if ip4 := ip.To4(); ip4 != nil {
				ip, bits = ip4, 32
			}
			out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, n, err := net.ParseCIDR(item)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an address or CIDR", item)
		}
		out = append(out, n)
	}
	for _, n := range out {
		if ones, _ := n.Mask.Size(); ones == 0 {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q trusts every address, which makes X-Forwarded-For spoofable", n.String())
		}
	}
	return out, nil
}

func (p TrustedProxies) trusts(ip net.IP) bool {
	for _, n := range p {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// ClientIP returns the address of the client. Without trusted proxies, or when the peer is not one of
// them, it is the peer address and every forwarding header is ignored (a client can write them).
// When the peer is trusted, X-Forwarded-For is walked from the right and the first hop that is not a
// trusted proxy is the client; a malformed hop stops the walk at the last good address.
func (p TrustedProxies) ClientIP(r *http.Request) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	ip := net.ParseIP(peer)
	if ip == nil {
		return peer
	}
	peer = ip.String()
	if !p.trusts(ip) {
		return peer
	}
	client := peer
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop := net.ParseIP(strings.TrimSpace(hops[i]))
		if hop == nil {
			return client
		}
		client = hop.String()
		if !p.trusts(hop) {
			return client
		}
	}
	return client
}

// ClientIP is the client address when no proxy is trusted: the peer address.
func ClientIP(r *http.Request) string { return TrustedProxies(nil).ClientIP(r) }

// WithTrustedProxies makes Limit key requests by the client address behind these proxies.
func (l *RateLimiter) WithTrustedProxies(p TrustedProxies) *RateLimiter {
	l.proxies = p
	return l
}

// limiterKey is the bucket of a client address: an IPv4 address as it is, an IPv6 address by its /64, because
// one subscriber owns a whole /64 and could otherwise rotate addresses to escape the limit.
func limiterKey(addr string) string {
	ip := net.ParseIP(addr)
	if ip == nil || ip.To4() != nil {
		return addr
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// Limit is a middleware that answers 429 rate_limited once the client IP exceeds the limiter.
func (l *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow(limiterKey(l.proxies.ClientIP(r))) {
			RespondError(w, r, ErrRateLimited)
			return
		}
		next.ServeHTTP(w, r)
	})
}
