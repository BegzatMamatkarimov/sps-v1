# SPS — Student Performance System

Web system for monitoring student performance and achievements with an AI assistant. Commissioned diploma project. Monorepo: Go API + React SPA + PostgreSQL.

## Layout
- `backend/` Go API (rules: `backend/CLAUDE.md`)
- `frontend/` React SPA (rules: `frontend/CLAUDE.md`)
- `docs/` specs = source of truth. `docs/tasks/` = work queue. `docs/progress.md` = checklist.
- `scripts/cloud-setup.sh` runs automatically in cloud sessions (starts PostgreSQL, installs deps).

## Workflow
Work only through tasks: `/next` or `/task <ID>`. One task = one commit. Never start a task whose predecessors are unchecked in `docs/progress.md`.

## Parallel work
Optional lanes: `docs/parallel.md` (`/lane`, `/join`, `/parallel`). Never improvise parallelism outside that plan.

## Skills and agents
- Recipes: `sps-endpoint`, `sps-page`, `sps-migration`, `sps-merge-lanes`. Use them instead of exploring the codebase.
- Reference skills vendored from ECC: `golang-patterns`, `golang-testing`, `postgres-patterns`, `react-testing`, `frontend-a11y`, `e2e-testing`. Project docs override them.
- Models: the main session and lanes run on Sonnet. Web search or docs lookup → delegate to `sps-researcher` (Haiku). A design gap larger than one field or one UI detail (new entity, new endpoint, changed formula, new screen) → ask `sps-architect` (Opus) for a proposal before coding; in autonomous mode apply its proposal and record it as an ASSUMPTION.
- Agents: `sps-reviewer`, `sps-architect`, `sps-lane`, `sps-researcher`, and `ecc-*` only in the situations their descriptions name.

## Context budget (important)
- Read only the files named in the task's `Read:` line, and only the named `#section`. Never read `docs/` wholesale.
- Find code with Grep/Glob before opening files. Do not re-read a file you already read this session.
- Do not paste large outputs. On test failure show only the failing test and its error.
- No subagents for a single task. `sps-reviewer` runs only via `/stage-review`.
- After ~4 tasks or a finished stage: push, open a PR, tell the user to start a fresh session.

## Commands
```
make setup      # install deps (go mod download, npm ci)
make db-up      # local only: PostgreSQL via docker compose (cloud: already running)
make migrate    # apply migrations
make seed       # deterministic demo data
make gen        # sqlc generate
make dev-api    # API on :8080
make dev-web    # SPA on :5173 (proxies /api to :8080)
make test       # backend + frontend tests
make lint       # go vet + eslint + tsc
make check      # lint + test (must pass before every commit)
make stack-up   # migrate + seed + API :8080 + built SPA :4173 in background
make smoke      # API smoke checks with golden values
make shots STAGE=S3   # Playwright walkthrough + screenshots
make stack-down
```

## Owner away (autonomous mode)
In `/auto` and in subagent lanes the owner is not available. Do not stop on questions unless the step is irreversible (deleting data or branches, force push, changing `main`) or would change product scope. Otherwise choose the option most consistent with `docs/`, apply it, record it in the task journal as `ASSUMPTION: question → choice → why`, and continue. Every assumption ends up in the stage report.

## Limits and resume
State lives in `docs/reports/RUN-STATE.md` (pushed after every task). A usage-limit stop is a pause, not a failure: record `paused-limit`, push, stop quietly. `/auto` with no arguments resumes. Never restart a stage from scratch.

## Verification and reports
`docs/verification.md` (L1 every task, L2 every stage: stack-up, smoke, browser walkthrough with screenshots). Every stage ends with a Russian report via the `sps-report` skill (`docs/reports/S<N>.md` + `STATUS.md`).

## Hard rules
- Spec conflict or missing detail: ask (interactive) or record an ASSUMPTION (autonomous). Never invent scope: new endpoints, screens or fields beyond the docs.
- Access control is enforced in the backend on every endpoint and every AI tool (matrix: `docs/api.md#access`).
- No hardcoded UI strings (i18n keys) and no hardcoded thresholds, weights or scales (DB `settings`, `grade_scale`, `achievement_points`).
- AI assistant reads data only through typed tools. Never text-to-SQL.
- No new dependency unless the task or `docs/architecture.md#stack` names it.
- Never commit `.env`, keys or uploaded files.
- Code, identifiers, comments, commits: English. Conventional commits: `feat(api): ... [S3-02]`.
- If a spec must change, edit the doc in the same commit and add a line to `docs/decisions.md`.
