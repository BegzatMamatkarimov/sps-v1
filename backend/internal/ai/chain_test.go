package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"sps/internal/config"
)

// fake is a scripted provider: Chat returns Err, or streams Chunks.
type fake struct {
	name   string
	err    error
	chunks []Chunk
	block  bool // never answers (until the context ends)
	calls  int
}

func (f *fake) Name() string  { return f.name }
func (f *fake) Model() string { return f.name + "-model" }
func (f *fake) Chat(ctx context.Context, _ ChatRequest) (<-chan Chunk, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make(chan Chunk)
	go func() {
		defer close(out)
		if f.block {
			<-ctx.Done()
			return
		}
		for _, c := range f.chunks {
			if !send(ctx, out, c) {
				return
			}
		}
	}()
	return out, nil
}

func text(s string) Chunk { return Chunk{Kind: ChunkText, Text: s} }

var done = Chunk{Kind: ChunkDone}

func read(t *testing.T, s *Stream) (string, Chunk) {
	t.Helper()
	var sb strings.Builder
	var last Chunk
	timeout := time.After(5 * time.Second)
	for {
		select {
		case c, ok := <-s.Chunks:
			if !ok {
				return sb.String(), last
			}
			last = c
			if c.Kind == ChunkText {
				sb.WriteString(c.Text)
			}
		case <-timeout:
			t.Fatal("stream did not finish")
		}
	}
}

func TestFallbackOnRateLimit(t *testing.T) {
	first := &fake{name: "a", err: &StatusError{Provider: "a", Status: 429}}
	second := &fake{name: "b", chunks: []Chunk{text("ok"), done}}
	s, err := NewChain(time.Second, first, second).Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	got, last := read(t, s)
	if got != "ok" || last.Kind != ChunkDone || s.Provider != "b" || s.Model != "b-model" {
		t.Fatalf("got %q last=%+v stream=%s/%s", got, last, s.Provider, s.Model)
	}
}

func TestFallbackOnServerErrorAndFirstChunkError(t *testing.T) {
	down := &fake{name: "a", err: &StatusError{Provider: "a", Status: 502}}
	broken := &fake{name: "b", chunks: []Chunk{{Kind: ChunkError, Err: ErrProviderDown}}}
	good := &fake{name: "c", chunks: []Chunk{text("fine"), done}}
	s, err := NewChain(time.Second, down, broken, good).Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := read(t, s); got != "fine" || s.Provider != "c" {
		t.Fatalf("got %q from %s", got, s.Provider)
	}
}

func TestFallbackOnTimeout(t *testing.T) {
	silent := &fake{name: "slow", block: true}
	good := &fake{name: "b", chunks: []Chunk{text("late but fine"), done}}
	start := time.Now()
	s, err := NewChain(50*time.Millisecond, silent, good).Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := read(t, s); got != "late but fine" {
		t.Fatalf("got %q", got)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("the timeout did not trigger")
	}
}

func TestNoFallbackAfterFirstDelta(t *testing.T) {
	broken := errors.New("stream broke")
	first := &fake{name: "a", chunks: []Chunk{text("par"), {Kind: ChunkError, Err: broken}}}
	second := &fake{name: "b", chunks: []Chunk{text("never"), done}}
	s, err := NewChain(time.Second, first, second).Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	got, last := read(t, s)
	if got != "par" || last.Kind != ChunkError || !errors.Is(last.Err, broken) {
		t.Fatalf("got %q last=%+v", got, last)
	}
	if second.calls != 0 {
		t.Fatal("the chain fell back after the first delta")
	}
}

func TestAllFailed(t *testing.T) {
	a := &fake{name: "a", err: &StatusError{Provider: "a", Status: 429}}
	b := &fake{name: "b", err: &StatusError{Provider: "b", Status: 500}}
	_, err := NewChain(time.Second, a, b).Chat(context.Background(), ChatRequest{})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestCancelledContextIsNotUnavailable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewChain(time.Second, &fake{name: "a", block: true}).Chat(ctx, ChatRequest{})
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestBuildChain(t *testing.T) {
	t.Run("no keys leaves the mock", func(t *testing.T) {
		c := BuildChain(config.AIConfig{Order: []string{"gemini", "groq", "openrouter", "mock"}, Providers: map[string]config.AIProvider{
			"gemini": {APIKey: "k"}, // no model: skipped
		}})
		if names := c.Names(); len(names) != 1 || names[0] != "mock" {
			t.Fatalf("names = %v", names)
		}
	})
	t.Run("order is kept and unusable providers skipped", func(t *testing.T) {
		c := BuildChain(config.AIConfig{Order: []string{"groq", "gemini", "mock"}, Providers: map[string]config.AIProvider{
			"groq": {APIKey: "k", Model: "m"}, "gemini": {},
		}})
		if names := c.Names(); len(names) != 2 || names[0] != "groq" || names[1] != "mock" {
			t.Fatalf("names = %v", names)
		}
	})
	t.Run("a keyed provider without mock in the list", func(t *testing.T) {
		c := BuildChain(config.AIConfig{Order: []string{"openrouter"}, Providers: map[string]config.AIProvider{"openrouter": {APIKey: "k", Model: "m"}}})
		if names := c.Names(); len(names) != 1 || names[0] != "openrouter" {
			t.Fatalf("names = %v", names)
		}
	})
}

func TestMock(t *testing.T) {
	tools := []ToolSpec{{Name: "get_my_performance"}, {Name: "get_my_risk"}}
	collect := func(msgs []Message, tools []ToolSpec) (string, []ToolCall) {
		ch, err := Mock{}.Chat(context.Background(), ChatRequest{Messages: msgs, Tools: tools})
		if err != nil {
			t.Fatal(err)
		}
		var sb strings.Builder
		var calls []ToolCall
		for c := range ch {
			switch c.Kind {
			case ChunkText:
				sb.WriteString(c.Text)
			case ChunkToolCall:
				calls = append(calls, c.ToolCall)
			}
		}
		return sb.String(), calls
	}
	user := Message{Role: RoleUser, Content: "hi"}
	if _, calls := collect([]Message{user}, tools); len(calls) != 1 || calls[0].Name != "get_my_performance" {
		t.Fatalf("expected the first tool, got %+v", calls)
	}
	res := Message{Role: RoleTool, ToolCallID: "mock-1", Content: `{"gpa":2.68}`}
	got, calls := collect([]Message{{Role: RoleSystem, Content: "x\nLocale: en"}, user, res}, tools)
	if len(calls) != 0 || !strings.Contains(got, `{"gpa":2.68}`) || !strings.HasPrefix(got, "No AI provider") {
		t.Fatalf("answer = %q calls=%v", got, calls)
	}
	if got, _ := collect([]Message{user}, nil); !strings.HasPrefix(got, "Режим без ИИ") {
		t.Fatalf("no-tools answer = %q", got)
	}
	long := Message{Role: RoleTool, Content: strings.Repeat("я", 2000)}
	if got, _ := collect([]Message{user, long}, tools); len([]rune(got)) > 700 {
		t.Fatalf("tool output not truncated: %d runes", len([]rune(got)))
	}
}

func TestChosenProviderGoesFirstThenTheRest(t *testing.T) {
	a := &fake{name: "a", chunks: []Chunk{text("from a"), done}}
	b := &fake{name: "b", chunks: []Chunk{text("from b"), done}}
	c := NewChain(time.Second, a, b)

	s, err := c.ChatFirst(context.Background(), ChatRequest{}, "b")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := read(t, s); got != "from b" || s.Provider != "b" || a.calls != 0 {
		t.Fatalf("the chosen provider answers first: %q from %s, a called %d times", got, s.Provider, a.calls)
	}

	// a failing choice still falls back to the rest of the chain, in order
	b.err = ErrRateLimited
	s, err = c.ChatFirst(context.Background(), ChatRequest{}, "b")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := read(t, s); got != "from a" || s.Provider != "a" {
		t.Fatalf("fallback after the choice failed: %q from %s", got, s.Provider)
	}

	// an unknown choice is ignored
	s, _ = c.ChatFirst(context.Background(), ChatRequest{}, "nope")
	if got, _ := read(t, s); got != "from a" {
		t.Fatalf("unknown choice: %q", got)
	}
	if names := c.Models(); len(names) != 2 || names[0] != (ModelInfo{"a", "a-model"}) {
		t.Errorf("models %v", names)
	}
}

func TestStatusCountsAndHidesProviderText(t *testing.T) {
	a := &fake{name: "a", err: &StatusError{Provider: "a", Status: 500}}
	b := &fake{name: "b", chunks: []Chunk{text("ok"), done}}
	c := NewChain(time.Second, a, b)
	c.SetUnconfigured([]ModelInfo{{Provider: "gemini", Model: ""}})
	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return clock }

	for i := 0; i < 2; i++ {
		s, err := c.Chat(context.Background(), ChatRequest{})
		if err != nil {
			t.Fatal(err)
		}
		read(t, s)
	}
	st := c.Status()
	if len(st) != 3 || st[0].FailLastHour != 2 || st[0].OKLastHour != 0 || st[1].OKLastHour != 2 || st[1].LastOKAt == nil {
		t.Fatalf("status %+v", st)
	}
	if st[0].LastError == nil || *st[0].LastError == "" || strings.Contains(*st[0].LastError, "answered") {
		t.Errorf("last error must be a class, got %v", st[0].LastError)
	}
	if st[2].Configured || st[2].Provider != "gemini" {
		t.Errorf("unconfigured row %+v", st[2])
	}

	// counters cover one hour only
	clock = clock.Add(61 * time.Minute)
	if st := c.Status(); st[0].FailLastHour != 0 || st[1].OKLastHour != 0 {
		t.Errorf("after an hour: %+v", st)
	}
}

func TestBuildChainListsUnconfiguredProviders(t *testing.T) {
	c := BuildChain(config.AIConfig{
		Order:     []string{"groq", "gemini", "mock"},
		Providers: map[string]config.AIProvider{"groq": {APIKey: "k", Model: "m"}, "gemini": {Model: "g-1"}},
	})
	st := c.Status()
	if len(st) != 3 || !st[0].Configured || st[0].Provider != "groq" || st[1].Provider != "mock" ||
		st[2].Configured || st[2].Provider != "gemini" || st[2].Model != "g-1" {
		t.Fatalf("status %+v", st)
	}
}
