# AI assistant

Users: STUDENT and TEACHER. Free models only, switchable, with fallback.

## Provider layer
```go
type Provider interface {
    Name() string
    Chat(ctx, ChatRequest) (<-chan Chunk, error) // streaming; Chunk = text delta | tool call | done | error
}
```
- One implementation `openaiCompat` (chat completions with `tools` and `stream: true`) configured per provider by base URL, key and model from env. Providers: `gemini`, `groq`, `openrouter`.
- `mock` provider: deterministic. It calls the first available tool for the role and returns a short templated answer. Used in tests and when no keys are set.
- `Chain`: tries providers in `AI_PROVIDERS` order; on 429, 5xx, timeout (30 s) or network error before the first delta it moves to the next; all failed → `ai_unavailable`.
- Before implementing S5-01, check each provider's current docs for the base URL, the free model id and tool-calling support. Record them in `.env.example` and `decisions.md`. Do not rely on memory for model names.

## Tools
JSON-schema tools; handlers receive the actor and call the same services as the HTTP API, so access rules are identical. Results are compact JSON (no ids the user does not need, max 20 list items).
| Tool | Role | Args | Returns |
|---|---|---|---|
| get_my_performance | STUDENT | `semester?: "current"\|"all"` | gpa, semesterGpa, grades per subject (rk1, rk2, exam, total, letter), attendance per subject |
| get_my_rating | STUDENT | `scope?: "group"\|"course"` | place and group size in both modes, gap to the next place |
| get_my_risk | STUDENT | none | level, score, reasons |
| get_my_achievements | STUDENT | none | list with status and points, total points |
| recommend_events | STUDENT | none | upcoming events whose tags meet the tags of the student's strong subjects (total ≥ `recommend.strong_min`): title, dates, deadline, tags, matched tags, score |
| list_events | STUDENT, TEACHER | `type?`, `when?` | upcoming events: title, type, dates, deadline, tags, url |
| get_students_at_risk | TEACHER | none | students of own offerings with MEDIUM or HIGH risk and reasons |
| get_offering_stats | TEACHER | `subject?` | per own offering: average total, grade distribution, attendance rate, at-risk count |

## Assistant loop
1. Build messages: system prompt + last 10 messages of the session + the new user message.
2. Call the chain with the tools allowed for the actor's role.
3. On tool calls: execute, append results, call again. At most 4 rounds; then force a final answer without tools.
4. Stream text deltas to the client (SSE); emit `tool` events so the UI can show "looking at your grades…".
5. Persist the user message and the final assistant message (with provider and model). The session title is the first 60 characters of the first user message.

## System prompt
- You are the academic assistant of the SPS system. Answer in the user's language (`locale`: ru, kk or en).
- Use only data returned by tools. If a tool returned nothing, say so. Never invent grades, places or events.
- Give specific, actionable advice: which subject pulls the GPA down and how many points are missing for the next letter, how many absences keep attendance above the threshold, which catalog events fit and their deadlines.
- Explain risk using the reason codes in plain words; be supportive, not alarming.
- Do not promise decisions of the dean's office. Do not discuss other students by name with a student.
- Refuse requests outside study, performance, achievements and events in one sentence.
- Keep answers short: up to about 150 words, lists for steps.

## Limits
Message 1–2000 chars; 20 messages per user per hour (in-memory limiter) → `rate_limited`.

## Full version
Model picker in the chat UI, provider settings for the dean, event recommendations by tags and strong subjects, ML risk model replacing rules (`Risk.method`).
