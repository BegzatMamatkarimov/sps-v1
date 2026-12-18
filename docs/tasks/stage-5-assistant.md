# Stage 5 — AI assistant
Goal: chat that answers from the user's real data through tools, on free models with fallback; fully testable without network.

### S5-01 Provider layer
Read: ai-assistant.md#provider-layer, architecture.md#environment-variables
Do: ask `sps-researcher` to check current provider docs (base URL, free model id, tool calling) and write them to `.env.example` and `decisions.md`; `internal/ai`: types (`Message`, `ToolSpec`, `ToolCall`, `Chunk`), `Provider` interface, `openaiCompat` with SSE stream parsing (text deltas, incremental tool-call arguments), config from env.
Test: against an `httptest` server replaying recorded-style SSE: plain text stream; tool call split across chunks; 429 and 500 surface as typed errors; context cancel stops reading.

### S5-02 Mock provider and chain
Read: ai-assistant.md#provider-layer
Do: `mock` provider; `Chain` with ordered fallback and 30 s timeout; skips providers without keys.
Test: first fails with 429 → second answers; failure after the first delta does not fall back (error event); all fail → `ai_unavailable`; no keys → mock.

### S5-03 Tools: student
Read: ai-assistant.md#tools, backend/CLAUDE.md
Do: tool registry (`name, schema, roles, handler(ctx, actor, args)`); `get_my_performance`, `get_my_rating`, `get_my_risk`, `get_my_achievements`, `list_events` built on existing services; compact result structs.
Test: each tool on `SeedMinimal`; registry returns only tools for the role; invalid args → tool error result (not a crash).

### S5-04 Tools: teacher
Read: ai-assistant.md#tools
Do: `get_students_at_risk`, `get_offering_stats` (needs teacher service queries: own offerings with student snapshots; reuse in S6-01).
Test: teacher sees only own offerings' students; other teacher's subject name returns an empty result.

### S5-05 Assistant loop
Read: ai-assistant.md#assistant-loop, ai-assistant.md#system-prompt
Do: `Assistant.Reply(ctx, actor, locale, history, userMsg) <-chan Event`; system prompt builder (role, locale, date); tool round loop with limit 4; history window 10.
Test (scripted fake provider): no tool → text; one tool round; exceeds 4 rounds → forced final answer; tool error is passed back to the model; the model requesting a tool outside the role gets an error result.

### S5-06 Chat API
Read: api.md#ai, ai-assistant.md#limits
Do: sqlc queries; handlers sessions list/create/get/delete; `POST …/messages` as SSE (headers, flush, events per spec, client disconnect cancels the provider call); persistence and title rule; per-user hourly limiter.
Test: stream contains delta and done events; messages persisted with provider and model; foreign session → 404; 21st message → `rate_limited`; advisor → 403 (matrix rows).

### S5-07 Assistant page
Read: screens.md#assistant, api.md#ai
Do: `api/ai.ts` incl. an SSE reader on `fetch` (POST) with abort; page layout, sessions list with create and delete, empty state with role suggestions, message list, composer with Enter/Shift+Enter, Stop while streaming, auto-scroll that pauses when the user scrolls up.
Test: SSE reader parses delta, tool, done, error; send appends the user message and streams the reply; Stop aborts.

### S5-08 Rendering and errors
Read: screens.md#assistant
Do: markdown rendering (react-markdown + remark-gfm, links open in a new tab, no raw HTML), tool-status caption, model caption and copy button, error states with Retry, counter near the limit, deep link `/assistant?q=` used by the dashboard risk banner (prefills, does not auto-send).
Test: error event shows the right text and Retry resends; `?q=` prefills the composer.

### S5-09 Scoping guard tests
Read: ai-assistant.md#tools, api.md#access
Do: tests only. Scripted fake provider tries: calling a tool with another student's id in args (args have no id fields → ignored), calling a teacher tool as a student, prompt text asking for another student's grades. Assert no foreign data appears in tool results.
Done: stage demo with keys set locally: "Как мне поднять рейтинг?" answers with the golden student's real subjects and catalog events; with no keys the mock answers.
