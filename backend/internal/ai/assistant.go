package ai

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"sps/internal/auth"
)

const (
	// MaxToolRounds is how many times the model may ask for tools before a final answer is forced.
	MaxToolRounds = 4
	// HistoryWindow is the number of earlier messages sent to the model.
	HistoryWindow = 10
	// MaxCallsPerRound bounds the tools one model answer may run; the rest get an error result.
	MaxCallsPerRound = 4
	// MaxAnswerBytes bounds the text of one provider answer (about 150 words are asked for).
	MaxAnswerBytes = 32 << 10
)

// EventKind tells what an Event carries.
type EventKind int

const (
	EventDelta EventKind = iota + 1 // Text delta of the answer
	EventTool                       // a tool is being run (Tool = its name)
	EventDone                       // the answer is complete; the last event of a successful reply
	EventError                      // the reply failed; the last event of a failed reply
)

// Event is one step of a reply, in the order the user should see it.
type Event struct {
	Kind     EventKind
	Text     string
	Tool     string
	Provider string // EventDone: the provider that wrote the final answer
	Model    string
	Err      error // EventError: ErrUnavailable or ErrRateLimited-like; a cancelled request produces no event
}

// HistoryMessage is an earlier message of the session (user or assistant text only).
type HistoryMessage struct {
	Role    Role
	Content string
}

// Assistant answers a user message from the user's own data through tools.
type Assistant struct {
	chain *Chain
	tools *Registry
	now   func() time.Time
}

// NewAssistant wires the provider chain and the tools; a nil clock means time.Now.
func NewAssistant(chain *Chain, tools *Registry, now func() time.Time) *Assistant {
	if now == nil {
		now = time.Now
	}
	return &Assistant{chain: chain, tools: tools, now: now}
}

// Reply runs the loop of docs/ai-assistant.md#assistant-loop and streams the events. The channel
// is closed after the last event; cancel ctx to stop (the consumer must read until close or cancel).
func (a *Assistant) Reply(ctx context.Context, actor auth.Actor, locale string, history []HistoryMessage, userMsg string) <-chan Event {
	return a.ReplyWith(ctx, actor, locale, history, userMsg, "")
}

// Chain is the provider chain, for the model list and the provider status.
func (a *Assistant) Chain() *Chain { return a.chain }

// ReplyWith is Reply with the named provider tried first (the user's choice from the model picker).
func (a *Assistant) ReplyWith(ctx context.Context, actor auth.Actor, locale string, history []HistoryMessage, userMsg, provider string) <-chan Event {
	out := make(chan Event)
	go func() {
		defer close(out)
		emit := func(e Event) bool {
			select {
			case out <- e:
				return true
			case <-ctx.Done():
				return false
			}
		}
		if err := a.run(ctx, actor, locale, history, userMsg, provider, emit); err != nil && ctx.Err() == nil {
			emit(Event{Kind: EventError, Err: err})
		}
	}()
	return out
}

func (a *Assistant) run(ctx context.Context, actor auth.Actor, locale string, history []HistoryMessage, userMsg, provider string, emit func(Event) bool) error {
	if len(history) > HistoryWindow {
		history = history[len(history)-HistoryWindow:]
	}
	msgs := make([]Message, 0, len(history)+2)
	msgs = append(msgs, Message{Role: RoleSystem, Content: SystemPrompt(actor.Role, locale, a.now())})
	for _, h := range history {
		msgs = append(msgs, Message{Role: h.Role, Content: h.Content})
	}
	msgs = append(msgs, Message{Role: RoleUser, Content: userMsg})
	specs := a.tools.Specs(actor.Role)

	for round := 0; ; round++ {
		forced := round >= MaxToolRounds // the last call has no tools: the model has to answer
		req := ChatRequest{Messages: msgs}
		if !forced {
			req.Tools = specs
		}
		stream, err := a.chain.ChatFirst(ctx, req, provider)
		if err != nil {
			return err
		}
		text, calls, err := a.consume(ctx, stream, emit)
		if err != nil {
			return err
		}
		if len(calls) == 0 || forced {
			if text == "" {
				slog.Warn("ai: the model produced no answer", "provider", stream.Provider, "forced", forced)
				return ErrUnavailable
			}
			emit(Event{Kind: EventDone, Provider: stream.Provider, Model: stream.Model})
			return nil
		}
		for i := range calls {
			if calls[i].ID == "" { // some providers omit ids; the tool message must still point at its call
				calls[i].ID = fmt.Sprintf("call_%d_%d", round, i)
			}
		}
		msgs = append(msgs, Message{Role: RoleAssistant, Content: text, ToolCalls: calls})
		for i, c := range calls {
			if i >= MaxCallsPerRound { // a hostile or confused model must not fan out expensive tools
				msgs = append(msgs, Message{Role: RoleTool, ToolCallID: c.ID, Content: errResult("too many tool calls in one step").Content})
				continue
			}
			if !emit(Event{Kind: EventTool, Tool: c.Name}) {
				return ctx.Err()
			}
			res := a.tools.Call(ctx, actor, c.Name, c.Arguments)
			msgs = append(msgs, Message{Role: RoleTool, ToolCallID: c.ID, Content: res.Content})
		}
	}
}

// consume forwards the text of one provider answer and collects its tool calls.
func (a *Assistant) consume(ctx context.Context, s *Stream, emit func(Event) bool) (string, []ToolCall, error) {
	var text []byte
	var calls []ToolCall
	for c := range s.Chunks {
		switch c.Kind {
		case ChunkText:
			text = append(text, c.Text...)
			if len(text) > MaxAnswerBytes {
				return "", nil, fmt.Errorf("%w: the answer is too long", ErrUnavailable)
			}
			if !emit(Event{Kind: EventDelta, Text: c.Text}) {
				return "", nil, ctx.Err()
			}
		case ChunkToolCall:
			calls = append(calls, c.ToolCall)
		case ChunkError:
			if ctx.Err() != nil {
				return "", nil, ctx.Err()
			}
			slog.Warn("ai stream failed", "provider", s.Provider, "err", c.Err)
			return "", nil, errors.Join(ErrUnavailable, c.Err)
		}
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	return string(text), calls, nil
}
