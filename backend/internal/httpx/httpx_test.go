package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRespondErrorHidesInternalMessage(t *testing.T) {
	w := httptest.NewRecorder()
	RespondError(w, httptest.NewRequest("GET", "/", nil), errors.New("pq: secret detail"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestAbortHandlerIsNotSwallowed(t *testing.T) {
	r := NewRouter()
	r.Get("/abort", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	defer func() {
		if rec := recover(); rec != http.ErrAbortHandler {
			t.Fatalf("expected ErrAbortHandler to propagate, got %v", rec)
		}
	}()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/abort", nil))
}

func TestMapped(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{ErrValidation{Fields: map[string]string{"email": "required"}}, 422, "validation"},
		{ErrUnauthorized, 401, "unauthorized"},
		{ErrForbidden, 403, "forbidden"},
		{ErrNotFound, 404, "not_found"},
		{ErrConflict, 409, "conflict"},
		{ErrRateLimited, 429, "rate_limited"},
		{http.ErrAbortHandler, 500, "internal"},
	}
	for _, c := range cases {
		s, code := Mapped(c.err)
		if s != c.status || code != c.code {
			t.Errorf("%v: got %d %s, want %d %s", c.err, s, code, c.status, c.code)
		}
	}
}

func TestRespondErrorFormat(t *testing.T) {
	w := httptest.NewRecorder()
	RespondError(w, httptest.NewRequest("GET", "/", nil), ErrValidation{Fields: map[string]string{"email": "required"}})
	if w.Code != 422 {
		t.Fatalf("status %d", w.Code)
	}
	var b struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b.Error.Code != "validation" || b.Error.Fields["email"] != "required" {
		t.Fatalf("body %s", w.Body.String())
	}
}

func TestRecoverer(t *testing.T) {
	r := NewRouter()
	r.Get("/boom", func(http.ResponseWriter, *http.Request) { panic("x") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/boom", nil))
	if w.Code != 500 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestTrustedProxiesClientIP(t *testing.T) {
	proxies, err := ParseTrustedProxies("10.0.0.0/8, 192.168.1.5")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		proxies TrustedProxies
		peer    string
		xff     []string
		want    string
	}{
		{"no trusted proxies ignores the header", nil, "203.0.113.9:1234", []string{"1.2.3.4"}, "203.0.113.9"},
		{"untrusted peer cannot spoof", proxies, "203.0.113.9:1234", []string{"1.2.3.4"}, "203.0.113.9"},
		{"trusted peer without header is the peer", proxies, "10.1.2.3:80", nil, "10.1.2.3"},
		{"trusted peer, one hop", proxies, "10.1.2.3:80", []string{"198.51.100.7"}, "198.51.100.7"},
		{"spoofed left part is skipped", proxies, "10.1.2.3:80", []string{"1.2.3.4, 198.51.100.7"}, "198.51.100.7"},
		{"trusted chain resolves to the first untrusted hop", proxies, "10.1.2.3:80", []string{"198.51.100.7, 10.9.9.9, 192.168.1.5"}, "198.51.100.7"},
		{"several header lines", proxies, "10.1.2.3:80", []string{"1.2.3.4", "198.51.100.7"}, "198.51.100.7"},
		{"malformed hop stops the walk", proxies, "10.1.2.3:80", []string{"nonsense, 10.9.9.9"}, "10.9.9.9"},
		{"all hops trusted gives the leftmost", proxies, "10.1.2.3:80", []string{"10.5.5.5, 10.9.9.9"}, "10.5.5.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.peer
			for _, v := range tc.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			if got := tc.proxies.ClientIP(r); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestParseTrustedProxiesErrors(t *testing.T) {
	for _, bad := range []string{"nope", "10.0.0.0/99", "10.0.0.1,x"} {
		if _, err := ParseTrustedProxies(bad); err == nil {
			t.Fatalf("%q: expected an error", bad)
		}
	}
	if p, err := ParseTrustedProxies(""); err != nil || len(p) != 0 {
		t.Fatalf("empty list: %v %v", p, err)
	}
}

func TestLimitUsesForwardedClientBehindTrustedProxy(t *testing.T) {
	proxies, _ := ParseTrustedProxies("10.0.0.0/8")
	l := NewRateLimiter(1, time.Minute).WithTrustedProxies(proxies)
	h := l.Limit(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	call := func(client string) int {
		r := httptest.NewRequest("POST", "/", nil)
		r.RemoteAddr = "10.0.0.2:5555"
		r.Header.Set("X-Forwarded-For", client)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if call("198.51.100.1") != 204 || call("198.51.100.2") != 204 {
		t.Fatal("two different clients behind one proxy must have separate limits")
	}
	if call("198.51.100.1") != 429 {
		t.Fatal("the same client must be limited")
	}
}

func TestClientIPIPv6AndKeys(t *testing.T) {
	proxies, err := ParseTrustedProxies("fd00::/8, 10.0.0.0/8")
	if err != nil {
		t.Fatal(err)
	}
	req := func(peer string, xff ...string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = peer
		for _, v := range xff {
			r.Header.Add("X-Forwarded-For", v)
		}
		return r
	}
	cases := []struct {
		name string
		r    *http.Request
		want string
	}{
		{"ipv6 peer is normalised", req("[2001:DB8:0:0:0:0:0:1]:443"), "2001:db8::1"},
		{"trusted ipv6 peer forwards an ipv6 client", req("[fd00::2]:443", "2001:db8::77"), "2001:db8::77"},
		{"ipv4-mapped trusted peer", req("[::ffff:10.0.0.5]:80", "198.51.100.7"), "198.51.100.7"},
	}
	for _, tc := range cases {
		if got := proxies.ClientIP(tc.r); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
	if limiterKey("203.0.113.9") != "203.0.113.9" {
		t.Error("an IPv4 address is its own key")
	}
	if limiterKey("2001:db8:1:2:aaaa::1") != limiterKey("2001:db8:1:2:bbbb::9") {
		t.Error("addresses of one /64 share a bucket")
	}
	if limiterKey("2001:db8:1:2::1") == limiterKey("2001:db8:1:3::1") {
		t.Error("different /64 networks have different buckets")
	}
}

func TestParseTrustedProxiesRejectsEverything(t *testing.T) {
	for _, bad := range []string{"0.0.0.0/0", "::/0", "10.0.0.0/8, 0.0.0.0/0"} {
		if _, err := ParseTrustedProxies(bad); err == nil {
			t.Errorf("%q must be rejected: it makes the header spoofable", bad)
		}
	}
}

func TestSweepRunsOncePerWindow(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	l := NewRateLimiter(5, time.Minute)
	l.now = func() time.Time { return now }
	for i := 0; i <= sweepThreshold+5; i++ {
		l.Allow(string(rune('a'+i%26)) + time.Duration(i).String())
	}
	first := l.lastSweep
	if first.IsZero() {
		t.Fatal("expected a sweep once the number of keys passed the threshold")
	}
	now = now.Add(10 * time.Second)
	l.Allow("another-key")
	if !l.lastSweep.Equal(first) {
		t.Fatal("a second sweep inside the same window is the CPU amplification the limiter must avoid")
	}
	now = now.Add(2 * time.Minute)
	l.Allow("late-key")
	if l.lastSweep.Equal(first) {
		t.Fatal("a sweep is due after a full window")
	}
}
