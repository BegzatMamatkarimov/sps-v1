package handler

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sps/internal/ai"
	"sps/internal/auth"
	"sps/internal/testutil"
)

type sseEvent struct {
	Name string
	Data map[string]string
}

func parseSSE(t *testing.T, body string) []sseEvent {
	t.Helper()
	var out []sseEvent
	var cur sseEvent
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur = sseEvent{Name: strings.TrimPrefix(line, "event: ")}
		case strings.HasPrefix(line, "data: "):
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &cur.Data); err != nil {
				t.Fatalf("bad event data %q: %v", line, err)
			}
		case line == "":
			if cur.Name != "" {
				out = append(out, cur)
			}
			cur = sseEvent{}
		}
	}
	return out
}

func eventNames(evs []sseEvent) string {
	var n []string
	for _, e := range evs {
		n = append(n, e.Name)
	}
	return strings.Join(n, ",")
}

type aiEnv struct {
	t      *testing.T
	router http.Handler
	m      testutil.Minimal
	app    *testutil.App
}

func newAIEnv(t *testing.T, assistant *ai.Assistant) *aiEnv {
	t.Helper()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	router := NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: assistant})
	return &aiEnv{t: t, router: router, m: m, app: app}
}

func (e *aiEnv) do(method, path, body string, role auth.Role) *httptest.ResponseRecorder {
	return testutil.DoJSON(e.t, e.router, method, path, body, testutil.LoginAs(e.t, e.m, role))
}

func (e *aiEnv) newSession(role auth.Role) string {
	e.t.Helper()
	w := e.do("POST", "/api/v1/ai/sessions", `{}`, role)
	if w.Code != 201 {
		e.t.Fatalf("create session: %d %s", w.Code, w.Body)
	}
	var out struct{ ID, Title string }
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out.ID == "" || out.Title != "" {
		e.t.Fatalf("session = %s", w.Body)
	}
	return out.ID
}

func (e *aiEnv) send(role auth.Role, session, content string) (*httptest.ResponseRecorder, []sseEvent) {
	e.t.Helper()
	b, _ := json.Marshal(map[string]string{"content": content})
	w := e.do("POST", "/api/v1/ai/sessions/"+session+"/messages", string(b), role)
	return w, parseSSE(e.t, w.Body.String())
}

type sessionBody struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Messages []struct {
		ID, Role, Content, Model string
	} `json:"messages"`
}

func (e *aiEnv) session(role auth.Role, id string) sessionBody {
	e.t.Helper()
	w := e.do("GET", "/api/v1/ai/sessions/"+id, "", role)
	if w.Code != 200 {
		e.t.Fatalf("get session: %d %s", w.Code, w.Body)
	}
	var out sessionBody
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

// failing is a provider that is always down.
type failing struct{}

func (failing) Name() string  { return "down" }
func (failing) Model() string { return "down-1" }
func (failing) Chat(context.Context, ai.ChatRequest) (<-chan ai.Chunk, error) {
	return nil, errors.New("down")
}

// recording answers with fixed text and keeps the last request.
type recording struct{ last ai.ChatRequest }

func (r *recording) Name() string  { return "rec" }
func (r *recording) Model() string { return "rec-1" }
func (r *recording) Chat(ctx context.Context, req ai.ChatRequest) (<-chan ai.Chunk, error) {
	r.last = req
	out := make(chan ai.Chunk, 3)
	out <- ai.Chunk{Kind: ai.ChunkText, Text: "fine"}
	out <- ai.Chunk{Kind: ai.ChunkDone}
	close(out)
	return out, nil
}

func assistantWith(app *testutil.App, p ai.Provider) *ai.Assistant {
	d := Deps{DB: app.DB}
	return ai.NewAssistant(ai.NewChain(time.Second, p), ai.DefaultRegistry(d.AIServices()), nil)
}

func TestMessageStreamsAndPersists(t *testing.T) {
	e := newAIEnv(t, nil) // no assistant wired: the mock answers
	id := e.newSession(auth.RoleStudent)

	long := "Как мне поднять рейтинг? " + strings.Repeat("очень ", 30)
	w, evs := e.send(auth.RoleStudent, id, long)
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("status %d type %q", w.Code, w.Header().Get("Content-Type"))
	}
	names := eventNames(evs)
	if !strings.HasPrefix(names, "tool,delta") || !strings.HasSuffix(names, ",done") {
		t.Fatalf("events = %s", names)
	}
	if evs[0].Data["name"] != "get_my_performance" {
		t.Fatalf("tool event = %v", evs[0].Data)
	}
	done := evs[len(evs)-1].Data
	if done["provider"] != "mock" || done["model"] != "mock" || done["messageId"] == "" {
		t.Fatalf("done = %v", done)
	}
	var streamed strings.Builder
	for _, ev := range evs {
		if ev.Name == "delta" {
			streamed.WriteString(ev.Data["text"])
		}
	}

	s := e.session(auth.RoleStudent, id)
	if len(s.Messages) != 2 || s.Messages[0].Role != "user" || s.Messages[0].Content != strings.TrimSpace(long) {
		t.Fatalf("messages = %+v", s.Messages)
	}
	if a := s.Messages[1]; a.Role != "assistant" || a.Content != streamed.String() || a.Model != "mock" || a.ID != done["messageId"] {
		t.Fatalf("assistant message = %+v (streamed %q)", a, streamed.String())
	}
	if want := []rune(strings.TrimSpace(long))[:60]; s.Title != strings.Join(strings.Fields(string(want)), " ") {
		t.Fatalf("title = %q", s.Title)
	}

	// the second message keeps the title and sees the earlier messages
	e.send(auth.RoleStudent, id, "again")
	if s2 := e.session(auth.RoleStudent, id); len(s2.Messages) != 4 || s2.Title != s.Title {
		t.Fatalf("second round: %d messages, title %q", len(s2.Messages), s2.Title)
	}
}

func TestProviderAndModelAndLocaleReachTheProvider(t *testing.T) {
	app := testutil.NewApp(t)
	rec := &recording{}
	e := newAIEnv(t, nil)
	e.router = NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: assistantWith(app, rec)})
	e.app = app
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	e.m = m
	if _, err := app.DB.Exec(context.Background(), "update users set locale = 'kk' where id = $1", m.StudentID); err != nil {
		t.Fatal(err)
	}
	id := e.newSession(auth.RoleStudent)
	_, evs := e.send(auth.RoleStudent, id, "hello")
	if eventNames(evs) != "delta,done" {
		t.Fatalf("events = %s", eventNames(evs))
	}
	if sys := rec.last.Messages[0].Content; !strings.Contains(sys, "Locale: kk") || !strings.Contains(sys, "STUDENT") {
		t.Fatalf("system prompt = %q", sys)
	}
	if s := e.session(auth.RoleStudent, id); s.Messages[1].Model != "rec-1" {
		t.Fatalf("model = %q", s.Messages[1].Model)
	}
}

func TestForeignSessionIsNotFound(t *testing.T) {
	e := newAIEnv(t, nil)
	id := e.newSession(auth.RoleTeacher)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/ai/sessions/" + id, ""},
		{"DELETE", "/api/v1/ai/sessions/" + id, ""},
		{"POST", "/api/v1/ai/sessions/" + id + "/messages", `{"content":"hi"}`},
	} {
		if w := e.do(c.method, c.path, c.body, auth.RoleStudent); w.Code != 404 {
			t.Fatalf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
	if w := e.do("GET", "/api/v1/ai/sessions/not-a-uuid", "", auth.RoleStudent); w.Code != 404 {
		t.Fatalf("bad id: %d", w.Code)
	}
	var list struct{ Items []struct{ ID string } }
	_ = json.Unmarshal(e.do("GET", "/api/v1/ai/sessions", "", auth.RoleStudent).Body.Bytes(), &list)
	if len(list.Items) != 0 {
		t.Fatalf("a student sees %d foreign sessions", len(list.Items))
	}
	// the owner is untouched
	if s := e.session(auth.RoleTeacher, id); len(s.Messages) != 0 {
		t.Fatalf("foreign write reached the session: %+v", s)
	}
}

func TestRateLimitIsTheTwentyFirstMessage(t *testing.T) {
	e := newAIEnv(t, nil)
	id := e.newSession(auth.RoleStudent)
	for i := 1; i <= 20; i++ {
		if _, evs := e.send(auth.RoleStudent, id, "q"); evs[len(evs)-1].Name != "done" {
			t.Fatalf("message %d: %s", i, eventNames(evs))
		}
	}
	w, evs := e.send(auth.RoleStudent, id, "one too many")
	if len(evs) != 1 || evs[0].Name != "error" || evs[0].Data["code"] != "rate_limited" {
		t.Fatalf("21st message: %d %s", w.Code, w.Body)
	}
	if s := e.session(auth.RoleStudent, id); len(s.Messages) != 40 {
		t.Fatalf("a limited message was stored: %d messages", len(s.Messages))
	}
	// the limit is per user
	other := e.newSession(auth.RoleTeacher)
	if _, evs := e.send(auth.RoleTeacher, other, "hi"); evs[len(evs)-1].Name != "done" {
		t.Fatalf("teacher limited by the student's messages: %s", eventNames(evs))
	}
}

func TestProviderFailureKeepsTheQuestion(t *testing.T) {
	app := testutil.NewApp(t)
	e := newAIEnv(t, nil)
	e.router = NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: assistantWith(app, failing{})})
	e.m = testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	id := e.newSession(auth.RoleStudent)
	_, evs := e.send(auth.RoleStudent, id, "will fail")
	if len(evs) != 1 || evs[0].Name != "error" || evs[0].Data["code"] != "ai_unavailable" {
		t.Fatalf("events = %+v", evs)
	}
	s := e.session(auth.RoleStudent, id)
	if len(s.Messages) != 1 || s.Messages[0].Role != "user" {
		t.Fatalf("messages = %+v", s.Messages)
	}
}

func TestMessageValidation(t *testing.T) {
	e := newAIEnv(t, nil)
	id := e.newSession(auth.RoleStudent)
	for name, body := range map[string]string{
		"empty":      `{"content":""}`,
		"blank":      `{"content":"   "}`,
		"missing":    `{}`,
		"too long":   `{"content":"` + strings.Repeat("я", 2001) + `"}`,
		"extra":      `{"content":"x","role":"system"}`,
		"not a json": `nope`,
	} {
		if w := e.do("POST", "/api/v1/ai/sessions/"+id+"/messages", body, auth.RoleStudent); w.Code != 422 {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if w, evs := e.send(auth.RoleStudent, id, strings.Repeat("я", 2000)); w.Code != 200 || evs[len(evs)-1].Name != "done" {
		t.Fatalf("2000 characters must be accepted: %d", w.Code)
	}
	if s := e.session(auth.RoleStudent, id); len(s.Messages) != 2 {
		t.Fatalf("rejected messages were stored: %d", len(s.Messages))
	}
}

func TestSessionListAndDelete(t *testing.T) {
	e := newAIEnv(t, nil)
	first := e.newSession(auth.RoleStudent)
	second := e.newSession(auth.RoleStudent)
	e.send(auth.RoleStudent, first, "older but active now")
	var list struct {
		Items []struct{ ID, Title, UpdatedAt string }
	}
	_ = json.Unmarshal(e.do("GET", "/api/v1/ai/sessions", "", auth.RoleStudent).Body.Bytes(), &list)
	if len(list.Items) != 2 || list.Items[0].ID != first || list.Items[1].ID != second || list.Items[0].Title != "older but active now" || list.Items[0].UpdatedAt == "" {
		t.Fatalf("list = %+v", list.Items)
	}
	if w := e.do("DELETE", "/api/v1/ai/sessions/"+first, "", auth.RoleStudent); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := e.do("GET", "/api/v1/ai/sessions/"+first, "", auth.RoleStudent); w.Code != 404 {
		t.Fatalf("after delete: %d", w.Code)
	}
	var n int
	if err := e.app.DB.QueryRow(context.Background(), "select count(*) from chat_messages where session_id = $1", first).Scan(&n); err != nil || n != 0 {
		t.Fatalf("messages of a deleted session: %d %v", n, err)
	}
}

func TestSessionCreationIsLimited(t *testing.T) {
	e := newAIEnv(t, nil)
	for i := 0; i < 20; i++ {
		e.newSession(auth.RoleStudent)
	}
	if w := e.do("POST", "/api/v1/ai/sessions", `{}`, auth.RoleStudent); w.Code != 429 {
		t.Fatalf("21st session: %d", w.Code)
	}
}

// hanging never answers until the request ends.
type hanging struct{ started chan struct{} }

func (hanging) Name() string  { return "hang" }
func (hanging) Model() string { return "hang-1" }
func (h hanging) Chat(ctx context.Context, _ ai.ChatRequest) (<-chan ai.Chunk, error) {
	out := make(chan ai.Chunk)
	go func() {
		defer close(out)
		if h.started != nil {
			select {
			case h.started <- struct{}{}:
			default:
			}
		}
		<-ctx.Done()
	}()
	return out, nil
}

// toolThenAnswer says something, asks for a tool, then gives the final answer.
type toolThenAnswer struct{ calls int }

func (p *toolThenAnswer) Name() string  { return "tta" }
func (p *toolThenAnswer) Model() string { return "tta-1" }
func (p *toolThenAnswer) Chat(_ context.Context, req ai.ChatRequest) (<-chan ai.Chunk, error) {
	p.calls++
	out := make(chan ai.Chunk, 4)
	if p.calls == 1 {
		out <- ai.Chunk{Kind: ai.ChunkText, Text: "Let me check. "}
		out <- ai.Chunk{Kind: ai.ChunkToolCall, ToolCall: ai.ToolCall{ID: "c", Name: "get_my_risk", Arguments: "{}"}}
	} else {
		out <- ai.Chunk{Kind: ai.ChunkText, Text: "Final answer."}
	}
	out <- ai.Chunk{Kind: ai.ChunkDone}
	close(out)
	return out, nil
}

func TestTimeoutEndsTheStreamWithAnError(t *testing.T) {
	old := maxReplyTime
	maxReplyTime = 200 * time.Millisecond
	defer func() { maxReplyTime = old }()
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	e := &aiEnv{t: t, m: m, app: app, router: NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: ai.NewAssistant(ai.NewChain(time.Minute, hanging{}), ai.DefaultRegistry(Deps{DB: app.DB}.AIServices()), nil)})}
	id := e.newSession(auth.RoleStudent)
	_, evs := e.send(auth.RoleStudent, id, "anyone there?")
	if len(evs) != 1 || evs[0].Name != "error" || evs[0].Data["code"] != "ai_unavailable" {
		t.Fatalf("events = %+v", evs)
	}
}

func TestTextBeforeAToolCallIsNotSaved(t *testing.T) {
	app := testutil.NewApp(t)
	e := newAIEnv(t, nil)
	e.router = NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: assistantWith(app, &toolThenAnswer{})})
	e.m = testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	id := e.newSession(auth.RoleStudent)
	_, evs := e.send(auth.RoleStudent, id, "how am I?")
	if eventNames(evs) != "delta,tool,delta,done" {
		t.Fatalf("events = %s", eventNames(evs))
	}
	s := e.session(auth.RoleStudent, id)
	if got := s.Messages[1].Content; got != "Final answer." {
		t.Fatalf("saved answer = %q", got)
	}
}

func TestOneReplyAtATimePerUser(t *testing.T) {
	app := testutil.NewApp(t)
	started := make(chan struct{}, 1)
	e := newAIEnv(t, nil)
	e.router = NewRouter(Deps{DB: app.DB, JWTSecret: testutil.JWTSecret, Assistant: ai.NewAssistant(ai.NewChain(time.Minute, hanging{started: started}), ai.DefaultRegistry(Deps{DB: app.DB}.AIServices()), nil)})
	e.m = testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	first, second := e.newSession(auth.RoleStudent), e.newSession(auth.RoleStudent)

	done := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(done)
		req := httptest.NewRequest("POST", "/api/v1/ai/sessions/"+first+"/messages", strings.NewReader(`{"content":"slow"}`)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(testutil.LoginAs(t, e.m, auth.RoleStudent))
		e.router.ServeHTTP(httptest.NewRecorder(), req)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first reply did not start")
	}
	_, evs := e.send(auth.RoleStudent, second, "parallel")
	if len(evs) != 1 || evs[0].Data["code"] != "rate_limited" {
		t.Fatalf("a second parallel reply: %+v", evs)
	}
	if s := e.session(auth.RoleStudent, second); len(s.Messages) != 0 {
		t.Fatalf("the refused message was stored: %+v", s.Messages)
	}
	cancel()
	<-done
}

// two providers answer differently; the user's choice decides who goes first.
type named struct {
	name string
	hits *int
}

func (n named) Name() string  { return n.name }
func (n named) Model() string { return n.name + "-1" }
func (n named) Chat(context.Context, ai.ChatRequest) (<-chan ai.Chunk, error) {
	*n.hits++
	out := make(chan ai.Chunk, 2)
	out <- ai.Chunk{Kind: ai.ChunkText, Text: "from " + n.name}
	out <- ai.Chunk{Kind: ai.ChunkDone}
	close(out)
	return out, nil
}

func TestModelPickerAndStatus(t *testing.T) {
	app := testutil.NewApp(t)
	var ha, hb int
	d := Deps{DB: app.DB}
	chain := ai.NewChain(time.Second, named{"alpha", &ha}, named{"beta", &hb})
	e := newAIEnv(t, ai.NewAssistant(chain, ai.DefaultRegistry(d.AIServices()), nil))

	var models struct {
		Items []struct{ Provider, Model string } `json:"items"`
	}
	w := e.do("GET", "/api/v1/ai/models", "", auth.RoleStudent)
	if err := json.Unmarshal(w.Body.Bytes(), &models); err != nil || w.Code != 200 || len(models.Items) != 2 || models.Items[0].Provider != "alpha" || models.Items[1].Model != "beta-1" {
		t.Fatalf("models: %d %s", w.Code, w.Body)
	}

	session := e.newSession(auth.RoleStudent)
	send := func(body string) (*httptest.ResponseRecorder, []sseEvent) {
		w := e.do("POST", "/api/v1/ai/sessions/"+session+"/messages", body, auth.RoleStudent)
		return w, parseSSE(t, w.Body.String())
	}
	// no choice: the first provider of the chain
	if _, evs := send(`{"content":"hello"}`); eventNames(evs) != "delta,done" || ha != 1 || hb != 0 {
		t.Fatalf("auto: %s (alpha %d, beta %d)", eventNames(evs), ha, hb)
	}
	// the chosen provider answers
	_, evs := send(`{"content":"hello again","provider":"beta"}`)
	if ha != 1 || hb != 1 {
		t.Fatalf("beta chosen: alpha %d, beta %d", ha, hb)
	}
	if last := evs[len(evs)-1]; last.Name != "done" || last.Data["provider"] != "beta" {
		t.Errorf("done event %+v", last)
	}
	// an unknown provider is a validation error before the stream starts
	if w, _ := send(`{"content":"x","provider":"nope"}`); w.Code != 422 {
		t.Errorf("unknown provider: %d %s", w.Code, w.Body)
	}

	// the dean sees the counters without any call to a provider
	before := ha + hb
	var st struct {
		Items []struct {
			Provider   string `json:"provider"`
			Configured bool   `json:"configured"`
			OKLastHour int    `json:"okLastHour"`
		} `json:"items"`
	}
	w = e.do("GET", "/api/v1/dean/ai/status", "", auth.RoleDean)
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil || w.Code != 200 || len(st.Items) != 2 {
		t.Fatalf("status: %d %s", w.Code, w.Body)
	}
	if st.Items[0].OKLastHour != 1 || st.Items[1].OKLastHour != 1 || !st.Items[0].Configured {
		t.Errorf("counters %+v", st.Items)
	}
	if ha+hb != before {
		t.Error("the status page must not call a provider")
	}
}
