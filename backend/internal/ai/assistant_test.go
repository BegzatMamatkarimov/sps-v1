package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"sps/internal/auth"
)

// scripted answers the n-th call with the n-th script (the last one repeats) and records requests.
type scripted struct {
	scripts [][]Chunk
	reqs    []ChatRequest
	err     error
}

func (s *scripted) Name() string  { return "scripted" }
func (s *scripted) Model() string { return "scripted-1" }
func (s *scripted) Chat(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	s.reqs = append(s.reqs, req)
	if s.err != nil {
		return nil, s.err
	}
	script := s.scripts[min(len(s.reqs)-1, len(s.scripts)-1)]
	out := make(chan Chunk)
	go func() {
		defer close(out)
		for _, c := range script {
			if !send(ctx, out, c) {
				return
			}
		}
	}()
	return out, nil
}

func say(parts ...string) []Chunk {
	var c []Chunk
	for _, p := range parts {
		c = append(c, Chunk{Kind: ChunkText, Text: p})
	}
	return append(c, Chunk{Kind: ChunkDone})
}

func callTool(id, name, args string) []Chunk {
	return []Chunk{{Kind: ChunkToolCall, ToolCall: ToolCall{ID: id, Name: name, Arguments: args}}, {Kind: ChunkDone}}
}

func testTools(ran *[]string) *Registry {
	return NewRegistry(
		Tool{Name: "echo", Description: "echo", Schema: json.RawMessage(noArgs), Roles: []auth.Role{auth.RoleStudent},
			Run: func(_ context.Context, _ auth.Actor, args json.RawMessage) (any, error) {
				*ran = append(*ran, "echo")
				return map[string]string{"ok": "yes"}, nil
			}},
		Tool{Name: "picky", Description: "needs args", Schema: json.RawMessage(noArgs), Roles: []auth.Role{auth.RoleStudent},
			Run: func(context.Context, auth.Actor, json.RawMessage) (any, error) {
				return nil, &ToolError{Msg: "argument x is required"}
			}},
		Tool{Name: "teacher_only", Description: "secret", Schema: json.RawMessage(noArgs), Roles: []auth.Role{auth.RoleTeacher},
			Run: func(context.Context, auth.Actor, json.RawMessage) (any, error) {
				*ran = append(*ran, "teacher_only")
				return map[string]string{"students": "everything"}, nil
			}},
	)
}

var studentActor = auth.Actor{UserID: "u1", Role: auth.RoleStudent}

func newAssistant(p Provider, ran *[]string) *Assistant {
	return NewAssistant(NewChain(time.Second, p), testTools(ran), func() time.Time { return time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC) })
}

func drain2(t *testing.T, ch <-chan Event) []Event {
	t.Helper()
	var out []Event
	timeout := time.After(5 * time.Second)
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, e)
		case <-timeout:
			t.Fatal("reply did not finish")
		}
	}
}

func kinds(evs []Event) string {
	var b strings.Builder
	for _, e := range evs {
		b.WriteString(map[EventKind]string{EventDelta: "D", EventTool: "T", EventDone: "E", EventError: "X"}[e.Kind])
	}
	return b.String()
}

func answer(evs []Event) string {
	var b strings.Builder
	for _, e := range evs {
		b.WriteString(e.Text)
	}
	return b.String()
}

func TestReplyWithoutTools(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{say("Hello", " there")}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "en", nil, "hi"))
	if kinds(evs) != "DDE" || answer(evs) != "Hello there" {
		t.Fatalf("events = %s %q", kinds(evs), answer(evs))
	}
	if done := evs[len(evs)-1]; done.Provider != "scripted" || done.Model != "scripted-1" {
		t.Fatalf("done = %+v", done)
	}
	req := p.reqs[0]
	if req.Messages[0].Role != RoleSystem || !strings.Contains(req.Messages[0].Content, "Locale: en") || !strings.Contains(req.Messages[0].Content, "2026-11-15") || !strings.Contains(req.Messages[0].Content, "STUDENT") {
		t.Fatalf("system prompt = %q", req.Messages[0].Content)
	}
	last := req.Messages[len(req.Messages)-1]
	if last.Role != RoleUser || last.Content != "hi" {
		t.Fatalf("last message = %+v", last)
	}
	var names []string
	for _, s := range req.Tools {
		names = append(names, s.Name)
	}
	if strings.Join(names, ",") != "echo,picky" {
		t.Fatalf("tools offered to a student = %v", names)
	}
}

func TestOneToolRound(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("c1", "echo", "{}"), say("Done: yes")}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "how am I"))
	if kinds(evs) != "TDE" || evs[0].Tool != "echo" || answer(evs) != "Done: yes" {
		t.Fatalf("events = %s %+v", kinds(evs), evs)
	}
	if len(ran) != 1 {
		t.Fatalf("ran = %v", ran)
	}
	second := p.reqs[1].Messages
	asst, tool := second[len(second)-2], second[len(second)-1]
	if asst.Role != RoleAssistant || len(asst.ToolCalls) != 1 || asst.ToolCalls[0].ID != "c1" {
		t.Fatalf("assistant message = %+v", asst)
	}
	if tool.Role != RoleTool || tool.ToolCallID != "c1" || tool.Content != `{"ok":"yes"}` {
		t.Fatalf("tool message = %+v", tool)
	}
}

func TestMissingToolCallIDGetsOne(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("", "echo", ""), say("ok")}}
	var ran []string
	drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	second := p.reqs[1].Messages
	asst, tool := second[len(second)-2], second[len(second)-1]
	if asst.ToolCalls[0].ID == "" || asst.ToolCalls[0].ID != tool.ToolCallID {
		t.Fatalf("ids: %q / %q", asst.ToolCalls[0].ID, tool.ToolCallID)
	}
}

func TestToolRoundsAreLimitedAndTheLastCallHasNoTools(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("c", "echo", "{}"), callTool("c", "echo", "{}"), callTool("c", "echo", "{}"), callTool("c", "echo", "{}"), say("final")}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if len(p.reqs) != MaxToolRounds+1 {
		t.Fatalf("provider calls = %d", len(p.reqs))
	}
	for i, r := range p.reqs {
		if (i < MaxToolRounds) != (len(r.Tools) > 0) {
			t.Fatalf("call %d offered %d tools", i, len(r.Tools))
		}
	}
	if kinds(evs) != "TTTTDE" || answer(evs) != "final" || len(ran) != MaxToolRounds {
		t.Fatalf("events = %s ran=%v", kinds(evs), ran)
	}
}

func TestForcedAnswerThatAsksForToolsAgainFails(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("c", "echo", "{}")}} // never answers in text
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	last := evs[len(evs)-1]
	if last.Kind != EventError || !errors.Is(last.Err, ErrUnavailable) {
		t.Fatalf("events = %s last=%+v", kinds(evs), last)
	}
}

func TestToolErrorIsPassedBackToTheModel(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("c1", "picky", "{}"), say("sorry")}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if kinds(evs) != "TDE" {
		t.Fatalf("events = %s", kinds(evs))
	}
	msgs := p.reqs[1].Messages
	if got := msgs[len(msgs)-1].Content; got != `{"error":"argument x is required"}` {
		t.Fatalf("tool message = %s", got)
	}
}

func TestToolOutsideTheRoleIsAnErrorResult(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{callTool("c1", "teacher_only", "{}"), say("cannot")}}
	var ran []string
	drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "show me every student"))
	if len(ran) != 0 {
		t.Fatalf("the teacher tool ran for a student: %v", ran)
	}
	msgs := p.reqs[1].Messages
	if got := msgs[len(msgs)-1].Content; !strings.Contains(got, "unknown tool") || strings.Contains(got, "everything") {
		t.Fatalf("tool message = %s", got)
	}
}

func TestHistoryWindow(t *testing.T) {
	var hist []HistoryMessage
	for i := 0; i < 14; i++ {
		role := RoleUser
		if i%2 == 1 {
			role = RoleAssistant
		}
		hist = append(hist, HistoryMessage{Role: role, Content: fmt.Sprintf("m%d", i)})
	}
	p := &scripted{scripts: [][]Chunk{say("ok")}}
	var ran []string
	drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", hist, "new"))
	msgs := p.reqs[0].Messages
	if len(msgs) != 1+HistoryWindow+1 || msgs[1].Content != "m4" || msgs[len(msgs)-1].Content != "new" {
		t.Fatalf("%d messages, first history %q", len(msgs), msgs[1].Content)
	}
}

func TestAllProvidersFailed(t *testing.T) {
	p := &scripted{err: &StatusError{Provider: "scripted", Status: 429}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if kinds(evs) != "X" || !errors.Is(evs[0].Err, ErrUnavailable) {
		t.Fatalf("events = %s", kinds(evs))
	}
}

func TestStreamFailureAfterTextIsAnErrorEvent(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{{{Kind: ChunkText, Text: "part"}, {Kind: ChunkError, Err: ErrProviderDown}}}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if kinds(evs) != "DX" || !errors.Is(evs[1].Err, ErrUnavailable) {
		t.Fatalf("events = %s", kinds(evs))
	}
}

func TestCancelStopsTheReply(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{say("a", "b", "c", "d")}}
	var ran []string
	ctx, cancel := context.WithCancel(context.Background())
	ch := newAssistant(p, &ran).Reply(ctx, studentActor, "ru", nil, "x")
	<-ch
	cancel()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("the reply did not stop after cancel")
		}
	}
}

func TestLocaleNormalisation(t *testing.T) {
	if NormalizeLocale("kk") != "kk" || NormalizeLocale("de") != "ru" || NormalizeLocale("") != "ru" {
		t.Fatal("locale normalisation")
	}
}

func TestMockThroughTheAssistant(t *testing.T) {
	var ran []string
	a := NewAssistant(NewChain(time.Second, Mock{}), testTools(&ran), nil)
	evs := drain2(t, a.Reply(context.Background(), studentActor, "en", nil, "hello"))
	if kinds(evs) == "" || kinds(evs)[0] != 'T' || evs[0].Tool != "echo" || !strings.Contains(answer(evs), `{"ok":"yes"}`) || evs[len(evs)-1].Provider != "mock" {
		t.Fatalf("events = %s %q", kinds(evs), answer(evs))
	}
}

func TestTooManyToolCallsInOneStep(t *testing.T) {
	var calls []Chunk
	for i := 0; i < MaxCallsPerRound+3; i++ {
		calls = append(calls, Chunk{Kind: ChunkToolCall, ToolCall: ToolCall{ID: fmt.Sprintf("c%d", i), Name: "echo", Arguments: "{}"}})
	}
	p := &scripted{scripts: [][]Chunk{append(calls, Chunk{Kind: ChunkDone}), say("ok")}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if len(ran) != MaxCallsPerRound || evs[len(evs)-1].Kind != EventDone {
		t.Fatalf("ran %d tools, events %s", len(ran), kinds(evs))
	}
	var tools []Message
	for _, m := range p.reqs[1].Messages {
		if m.Role == RoleTool {
			tools = append(tools, m)
		}
	}
	if len(tools) != MaxCallsPerRound+3 || !strings.Contains(tools[len(tools)-1].Content, "too many tool calls") {
		t.Fatalf("every call needs an answer, the extra ones an error: %d messages", len(tools))
	}
}

func TestAnAnswerBeyondTheCapFails(t *testing.T) {
	p := &scripted{scripts: [][]Chunk{say(strings.Repeat("a", MaxAnswerBytes+1))}}
	var ran []string
	evs := drain2(t, newAssistant(p, &ran).Reply(context.Background(), studentActor, "ru", nil, "x"))
	if last := evs[len(evs)-1]; last.Kind != EventError || !errors.Is(last.Err, ErrUnavailable) {
		t.Fatalf("events = %s", kinds(evs))
	}
}
