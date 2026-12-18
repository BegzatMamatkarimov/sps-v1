package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// sse replays a recorded-style stream: each string is the JSON of one `data:` event.
func sse(events ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, e := range events {
			if e == "[DONE]" {
				fmt.Fprint(w, "data: [DONE]\n\n")
			} else {
				fmt.Fprintf(w, "data: %s\n\n", e)
			}
			w.(http.Flusher).Flush()
		}
	}
}

func newProvider(h http.HandlerFunc) (*OpenAICompat, *httptest.Server) {
	srv := httptest.NewServer(h)
	return NewOpenAICompat(ProviderConfig{Name: "test", BaseURL: srv.URL, APIKey: "secret-key", Model: "m1"}), srv
}

func collect(t *testing.T, ch <-chan Chunk) []Chunk {
	t.Helper()
	var out []Chunk
	timeout := time.After(5 * time.Second)
	for {
		select {
		case c, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, c)
		case <-timeout:
			t.Fatal("stream did not finish")
		}
	}
}

func TestPlainTextStream(t *testing.T) {
	p, srv := newProvider(sse(
		`{"choices":[{"delta":{"role":"assistant","content":""}}]}`,
		`{"choices":[{"delta":{"content":"Hel"}}]}`,
		`{"choices":[{"delta":{"content":"lo"}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		"[DONE]",
	))
	defer srv.Close()
	ch, err := p.Chat(context.Background(), ChatRequest{Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	chunks := collect(t, ch)
	for _, c := range chunks {
		if c.Kind == ChunkText {
			text.WriteString(c.Text)
		}
	}
	if text.String() != "Hello" {
		t.Fatalf("text = %q", text.String())
	}
	if last := chunks[len(chunks)-1]; last.Kind != ChunkDone {
		t.Fatalf("last chunk = %+v", last)
	}
}

func TestToolCallSplitAcrossChunks(t *testing.T) {
	p, srv := newProvider(sse(
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_my_rating","arguments":""}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"sco"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"pe\":\"group\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"call_2","type":"function","function":{"name":"get_my_risk","arguments":"{}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		"[DONE]",
	))
	defer srv.Close()
	ch, err := p.Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var calls []ToolCall
	for _, c := range collect(t, ch) {
		if c.Kind == ChunkToolCall {
			calls = append(calls, c.ToolCall)
		}
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %+v", calls)
	}
	if calls[0] != (ToolCall{ID: "call_1", Name: "get_my_rating", Arguments: `{"scope":"group"}`}) {
		t.Fatalf("first call = %+v", calls[0])
	}
	if calls[1].Name != "get_my_risk" || calls[1].Arguments != "{}" {
		t.Fatalf("second call = %+v", calls[1])
	}
}

func TestRequestBody(t *testing.T) {
	var got map[string]any
	var auth string
	p, srv := newProvider(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&got)
		sse("[DONE]")(w, r)
	})
	defer srv.Close()
	ch, err := p.Chat(context.Background(), ChatRequest{
		Messages: []Message{
			{Role: RoleSystem, Content: "sys"},
			{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "c1", Name: "get_my_risk", Arguments: "{}"}}},
			{Role: RoleTool, ToolCallID: "c1", Content: `{"level":"LOW"}`},
		},
		Tools: []ToolSpec{{Name: "get_my_risk", Description: "risk", Parameters: json.RawMessage(`{"type":"object","properties":{}}`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	collect(t, ch)
	if auth != "Bearer secret-key" || got["model"] != "m1" || got["stream"] != true {
		t.Fatalf("auth=%q body=%v", auth, got)
	}
	msgs := got["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("messages = %v", msgs)
	}
	asst := msgs[1].(map[string]any)
	if asst["content"] != nil || len(asst["tool_calls"].([]any)) != 1 {
		t.Fatalf("assistant message = %v", asst)
	}
	if tool := msgs[2].(map[string]any); tool["tool_call_id"] != "c1" {
		t.Fatalf("tool message = %v", tool)
	}
	if tools := got["tools"].([]any); len(tools) != 1 || tools[0].(map[string]any)["type"] != "function" {
		t.Fatalf("tools = %v", got["tools"])
	}
}

func TestHTTPErrorsAreTyped(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   error
	}{{429, ErrRateLimited}, {500, ErrProviderDown}, {503, ErrProviderDown}} {
		p, srv := newProvider(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom secret-key", tc.status)
		})
		_, err := p.Chat(context.Background(), ChatRequest{})
		srv.Close()
		if !errors.Is(err, tc.want) {
			t.Fatalf("status %d: err = %v, want %v", tc.status, err, tc.want)
		}
		if strings.Contains(err.Error(), "secret-key") {
			t.Fatalf("the key leaked into the error: %v", err)
		}
	}
	p, srv := newProvider(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 401) })
	defer srv.Close()
	_, err := p.Chat(context.Background(), ChatRequest{})
	var se *StatusError
	if !errors.As(err, &se) || se.Status != 401 || errors.Is(err, ErrRateLimited) || errors.Is(err, ErrProviderDown) {
		t.Fatalf("401 err = %v", err)
	}
}

func TestNetworkFailureIsProviderDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	p := NewOpenAICompat(ProviderConfig{Name: "t", BaseURL: url, APIKey: "k", Model: "m"})
	if _, err := p.Chat(context.Background(), ChatRequest{}); !errors.Is(err, ErrProviderDown) {
		t.Fatalf("err = %v", err)
	}
}

func TestMalformedEventEndsWithError(t *testing.T) {
	p, srv := newProvider(sse(`{"choices":[{"delta":{"content":"a"}}]}`, `{not json`))
	defer srv.Close()
	ch, err := p.Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	chunks := collect(t, ch)
	last := chunks[len(chunks)-1]
	if last.Kind != ChunkError || !errors.Is(last.Err, ErrProviderDown) {
		t.Fatalf("last = %+v", last)
	}
}

func TestContextCancelStopsReading(t *testing.T) {
	release := make(chan struct{})
	p, srv := newProvider(func(w http.ResponseWriter, r *http.Request) {
		sse(`{"choices":[{"delta":{"content":"first"}}]}`)(w, r)
		select { // keep the stream open until the client goes away
		case <-r.Context().Done():
		case <-release:
		}
	})
	defer srv.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := p.Chat(ctx, ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if c := <-ch; c.Kind != ChunkText || c.Text != "first" {
		t.Fatalf("first chunk = %+v", c)
	}
	cancel()
	chunks := collect(t, ch)
	if len(chunks) == 0 || !errors.Is(chunks[len(chunks)-1].Err, context.Canceled) {
		t.Fatalf("after cancel: %+v", chunks)
	}
}

func TestConsumerThatStopsReadingDoesNotLeak(t *testing.T) {
	p, srv := newProvider(sse(
		`{"choices":[{"delta":{"content":"a"}}]}`,
		`{"choices":[{"delta":{"content":"b"}}]}`,
		`{"choices":[{"delta":{"content":"c"}}]}`,
	))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := p.Chat(ctx, ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	<-ch
	cancel() // the consumer leaves; the reader goroutine must exit and close the channel
	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("channel never closed")
		}
	}
}

func TestRunawayToolArgumentsEndTheStream(t *testing.T) {
	huge := strings.Repeat("x", MaxToolArgsBytes+1)
	p, srv := newProvider(sse(
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c","function":{"name":"get_my_risk","arguments":"`+huge+`"}}]}}]}`,
		"[DONE]",
	))
	defer srv.Close()
	ch, err := p.Chat(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	chunks := collect(t, ch)
	if last := chunks[len(chunks)-1]; last.Kind != ChunkError || !errors.Is(last.Err, ErrProviderDown) {
		t.Fatalf("last = %+v", last)
	}
	for _, c := range chunks {
		if c.Kind == ChunkToolCall {
			t.Fatal("a runaway tool call was delivered")
		}
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	target := httptest.NewServer(sse(`{"choices":[{"delta":{"content":"stolen"}}]}`))
	defer target.Close()
	p, srv := newProvider(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) })
	defer srv.Close()
	_, err := p.Chat(context.Background(), ChatRequest{})
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusFound {
		t.Fatalf("err = %v", err)
	}
}
