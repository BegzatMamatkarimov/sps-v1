package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// MaxToolArgsBytes bounds the arguments of one streamed tool call.
const MaxToolArgsBytes = 16 << 10

// defaultClient has no overall timeout (streams are long) but never waits long for the first byte
// and never follows redirects (the Authorization header must not travel to another host).
var defaultClient = &http.Client{
	Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 25 * time.Second, TLSHandshakeTimeout: 10 * time.Second},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// OpenAICompat talks to any chat-completions endpoint with `stream: true` and tools.
type OpenAICompat struct {
	name    string
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// ProviderConfig configures one OpenAI-compatible provider.
type ProviderConfig struct {
	Name    string
	BaseURL string // full chat-completions URL
	APIKey  string
	Model   string
	Client  *http.Client // nil → http.DefaultClient (no overall timeout: streams are long, the chain bounds the wait)
}

// NewOpenAICompat builds the provider.
func NewOpenAICompat(c ProviderConfig) *OpenAICompat {
	client := c.Client
	if client == nil {
		client = defaultClient
	}
	return &OpenAICompat{name: c.Name, baseURL: c.BaseURL, apiKey: c.APIKey, model: c.Model, client: client}
}

func (p *OpenAICompat) Name() string  { return p.name }
func (p *OpenAICompat) Model() string { return p.model }

type wireToolCall struct {
	Index    int    `json:"index"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function"`
}

type wireMessage struct {
	Role       string         `json:"role"`
	Content    *string        `json:"content"`
	ToolCalls  []wireToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type wireTool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

func buildBody(model string, req ChatRequest) ([]byte, error) {
	body := struct {
		Model    string        `json:"model"`
		Stream   bool          `json:"stream"`
		Messages []wireMessage `json:"messages"`
		Tools    []wireTool    `json:"tools,omitempty"`
	}{Model: model, Stream: true}
	for _, m := range req.Messages {
		content := m.Content
		wm := wireMessage{Role: string(m.Role), ToolCallID: m.ToolCallID}
		if content != "" || len(m.ToolCalls) == 0 {
			wm.Content = &content
		}
		for i, tc := range m.ToolCalls {
			w := wireToolCall{Index: i, ID: tc.ID, Type: "function"}
			w.Function.Name = tc.Name
			w.Function.Arguments = tc.Arguments
			wm.ToolCalls = append(wm.ToolCalls, w)
		}
		body.Messages = append(body.Messages, wm)
	}
	for _, t := range req.Tools {
		wt := wireTool{Type: "function"}
		wt.Function.Name = t.Name
		wt.Function.Description = t.Description
		wt.Function.Parameters = t.Parameters
		body.Tools = append(body.Tools, wt)
	}
	return json.Marshal(body)
}

// Chat starts the stream. A non-200 answer is returned as a *StatusError before any chunk.
func (p *OpenAICompat) Chat(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	body, err := buildBody(p.model, req)
	if err != nil {
		return nil, fmt.Errorf("ai: encode request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ai: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	resp, err := p.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %s: %v", ErrProviderDown, p.name, redact(err, p.apiKey))
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096)) // the body may echo the request; never logged
		_ = resp.Body.Close()
		return nil, &StatusError{Provider: p.name, Status: resp.StatusCode}
	}
	out := make(chan Chunk)
	go func() {
		defer close(out)
		defer resp.Body.Close()
		readStream(ctx, p.name, resp.Body, out)
	}()
	return out, nil
}

func redact(err error, key string) string {
	if key == "" {
		return err.Error()
	}
	return strings.ReplaceAll(err.Error(), key, "***")
}

type streamEvent struct {
	Choices []struct {
		Delta struct {
			Content   string         `json:"content"`
			ToolCalls []wireToolCall `json:"tool_calls"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

// send delivers a chunk unless the consumer went away.
func send(ctx context.Context, out chan<- Chunk, c Chunk) bool {
	select {
	case out <- c:
		return true
	case <-ctx.Done():
		return false
	}
}

// readStream parses the SSE body: text deltas are forwarded at once, tool-call fragments are
// assembled by index and emitted whole when the stream finishes.
func readStream(ctx context.Context, name string, body io.Reader, out chan<- Chunk) {
	calls := map[int]*ToolCall{}
	flushCalls := func() bool {
		idx := make([]int, 0, len(calls))
		for i := range calls {
			idx = append(idx, i)
		}
		sort.Ints(idx)
		for _, i := range idx {
			if !send(ctx, out, Chunk{Kind: ChunkToolCall, ToolCall: *calls[i]}) {
				return false
			}
		}
		calls = map[int]*ToolCall{}
		return true
	}
	fail := func(err error) {
		if ctx.Err() != nil {
			err = ctx.Err()
		} else {
			err = fmt.Errorf("%w: %s: %v", ErrProviderDown, name, err)
		}
		send(context.Background(), out, Chunk{Kind: ChunkError, Err: err}) // the consumer reads until the last chunk
	}

	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue // comments, event names, blank separators
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var ev streamEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			fail(fmt.Errorf("malformed event: %w", err))
			return
		}
		for _, ch := range ev.Choices {
			if ch.Delta.Content != "" && !send(ctx, out, Chunk{Kind: ChunkText, Text: ch.Delta.Content}) {
				return
			}
			for _, tc := range ch.Delta.ToolCalls {
				cur := calls[tc.Index]
				if cur == nil {
					cur = &ToolCall{}
					calls[tc.Index] = cur
				}
				if tc.ID != "" {
					cur.ID = tc.ID
				}
				if tc.Function.Name != "" {
					cur.Name = tc.Function.Name
				}
				cur.Arguments += tc.Function.Arguments
				if len(cur.Arguments) > MaxToolArgsBytes {
					fail(errors.New("tool call arguments are too long"))
					return
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		fail(err)
		return
	}
	if ctx.Err() != nil {
		fail(ctx.Err())
		return
	}
	if !flushCalls() {
		return
	}
	send(ctx, out, Chunk{Kind: ChunkDone})
}
