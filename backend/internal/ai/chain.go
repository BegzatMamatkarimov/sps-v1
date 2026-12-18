package ai

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// DefaultFirstChunkTimeout bounds the wait for a provider to start answering.
const DefaultFirstChunkTimeout = 30 * time.Second

// Stream is a running reply and the provider that produces it.
type Stream struct {
	Provider string
	Model    string
	Chunks   <-chan Chunk
}

// Chain tries providers in order. Falling back is possible only before the first chunk: once
// the reader has seen a delta or a tool call, a failure is reported as it is.
type Chain struct {
	providers    []Provider
	timeout      time.Duration
	unconfigured []ModelInfo // listed in the dean's status page only: no key or model, never called
	mu           sync.Mutex
	stats        map[string]*providerStats
	now          func() time.Time
}

// NewChain builds a chain; a zero timeout means DefaultFirstChunkTimeout.
func NewChain(timeout time.Duration, providers ...Provider) *Chain {
	if timeout <= 0 {
		timeout = DefaultFirstChunkTimeout
	}
	return &Chain{providers: providers, timeout: timeout, stats: map[string]*providerStats{}, now: time.Now}
}

// Names lists the providers in priority order.
func (c *Chain) Names() []string {
	out := make([]string, len(c.providers))
	for i, p := range c.providers {
		out[i] = p.Name()
	}
	return out
}

// Chat returns the stream of the first provider that starts answering, or ErrUnavailable.
func (c *Chain) Chat(ctx context.Context, req ChatRequest) (*Stream, error) {
	return c.ChatFirst(ctx, req, "")
}

// ChatFirst is Chat with the named provider tried first (the user's choice); the rest of the chain follows in
// its usual order, so a failing choice still falls back. An unknown name is ignored: callers validate it.
func (c *Chain) ChatFirst(ctx context.Context, req ChatRequest, first string) (*Stream, error) {
	var failures []error
	for _, p := range c.ordered(first) {
		s, err := c.try(ctx, p, req)
		if ctx.Err() == nil { // a cancelled or timed-out request says nothing about the provider
			c.record(p.Name(), err)
		}
		if err == nil {
			return s, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		slog.Warn("ai provider failed, trying the next one", "provider", p.Name(), "err", err)
		failures = append(failures, fmt.Errorf("%s: %w", p.Name(), err))
	}
	return nil, fmt.Errorf("%w: %w", ErrUnavailable, errors.Join(failures...))
}

// try starts one provider and waits for its first chunk. A provider that answers with tool calls
// emits them only once they are complete, so the timeout covers that whole (short) answer.
func (c *Chain) try(ctx context.Context, p Provider, req ChatRequest) (*Stream, error) {
	attempt, cancel := context.WithCancel(ctx) // lives as long as the stream; cancelled when it ends
	ch, err := p.Chat(attempt, req)
	if err != nil {
		cancel()
		return nil, err
	}
	timer := time.NewTimer(c.timeout)
	defer timer.Stop()
	var first Chunk
	var ok bool
	select {
	case first, ok = <-ch:
	case <-timer.C:
		cancel()
		go drain(ch)
		return nil, fmt.Errorf("%w: no answer in %s", ErrProviderDown, c.timeout)
	case <-ctx.Done():
		cancel()
		go drain(ch)
		return nil, ctx.Err()
	}
	if !ok {
		cancel()
		return nil, fmt.Errorf("%w: empty stream", ErrProviderDown)
	}
	if first.Kind == ChunkError {
		cancel()
		go drain(ch)
		return nil, first.Err
	}
	out := make(chan Chunk)
	go func() {
		defer close(out)
		defer cancel()
		if !send(ctx, out, first) {
			return
		}
		for ch2 := range ch {
			if !send(ctx, out, ch2) {
				go drain(ch)
				return
			}
		}
	}()
	return &Stream{Provider: p.Name(), Model: p.Model(), Chunks: out}, nil
}

func drain(ch <-chan Chunk) {
	for range ch { //nolint:revive // lets the provider goroutine finish
	}
}

// ordered returns the providers with the named one first.
func (c *Chain) ordered(first string) []Provider {
	if first == "" {
		return c.providers
	}
	out := make([]Provider, 0, len(c.providers))
	for _, p := range c.providers {
		if p.Name() == first {
			out = append(out, p)
		}
	}
	for _, p := range c.providers {
		if p.Name() != first {
			out = append(out, p)
		}
	}
	return out
}

// ModelInfo names a provider and the model it runs.
type ModelInfo struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// Models lists the usable providers in priority order (for the model picker).
func (c *Chain) Models() []ModelInfo {
	out := make([]ModelInfo, len(c.providers))
	for i, p := range c.providers {
		out[i] = ModelInfo{Provider: p.Name(), Model: p.Model()}
	}
	return out
}

// SetUnconfigured remembers providers that are listed in the order but lack a key or model.
func (c *Chain) SetUnconfigured(list []ModelInfo) { c.unconfigured = list }

// providerStats are the in-memory counters of one provider: nothing is stored, a restart clears them.
type providerStats struct {
	lastOK    time.Time
	lastError string
	lastFail  time.Time
	ok, fail  []time.Time // attempts of the last hour
}

// ProviderStatus is one row of GET /dean/ai/status. LastError is a class (rate_limited, unavailable,
// error), never the provider's own text, which may carry details the dean must not see.
type ProviderStatus struct {
	Provider     string     `json:"provider"`
	Model        string     `json:"model"`
	Configured   bool       `json:"configured"`
	LastOKAt     *time.Time `json:"lastOkAt,omitempty"`
	LastError    *string    `json:"lastError,omitempty"`
	OKLastHour   int        `json:"okLastHour"`
	FailLastHour int        `json:"failLastHour"`
}

// record counts the outcome of one attempt. A cancelled request says nothing about the provider.
func (c *Chain) record(name string, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.stats[name]
	if st == nil {
		st = &providerStats{}
		c.stats[name] = st
	}
	if err == nil {
		st.lastOK = now
		st.ok = append(prune(st.ok, now), now)
		return
	}
	st.lastFail = now
	st.fail = append(prune(st.fail, now), now)
	switch {
	case errors.Is(err, ErrRateLimited):
		st.lastError = "rate_limited"
	case errors.Is(err, ErrProviderDown):
		st.lastError = "unavailable"
	default:
		st.lastError = "error"
	}
}

func prune(ts []time.Time, now time.Time) []time.Time {
	cut := now.Add(-time.Hour)
	i := 0
	for i < len(ts) && ts[i].Before(cut) {
		i++
	}
	return ts[i:]
}

// Status reports the counters of every provider: the usable ones in priority order, then the unconfigured.
func (c *Chain) Status() []ProviderStatus {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]ProviderStatus, 0, len(c.providers)+len(c.unconfigured))
	for _, p := range c.providers {
		row := ProviderStatus{Provider: p.Name(), Model: p.Model(), Configured: true}
		if st := c.stats[p.Name()]; st != nil {
			row.OKLastHour, row.FailLastHour = len(prune(st.ok, now)), len(prune(st.fail, now))
			if !st.lastOK.IsZero() {
				t := st.lastOK
				row.LastOKAt = &t
			}
			if st.lastError != "" {
				e := st.lastError
				row.LastError = &e
			}
		}
		out = append(out, row)
	}
	for _, u := range c.unconfigured {
		out = append(out, ProviderStatus{Provider: u.Provider, Model: u.Model})
	}
	return out
}
