# Stage 7 — Polish and delivery
Goal: demo-ready product that starts with one command.

### S7-01 States audit
Read: frontend/CLAUDE.md
Do: go through every route in `screens.md` headings; confirm loading, empty, error states and toasts exist; fix gaps; unify page titles (`document.title` per route).
Done: checklist of routes with ✔ in the PR description.

### S7-02 Responsive pass
Read: design-system.md#responsive
Do: check each page at 390, 768, 1280 px (Playwright screenshots if a browser is available, otherwise code review of layouts); fix overflow, tables, dialogs, composer.

### S7-03 Accessibility pass
Read: design-system.md#accessibility
Do: labels for icon buttons, focus order in dialogs, `aria-invalid` on forms, chart `aria-label`s, contrast of tinted badges in both themes; add `eslint-plugin-jsx-a11y` and fix findings.

### S7-04 Docker delivery
Read: architecture.md#overview
Do: `backend/Dockerfile` (multi-stage, static binary, non-root), `frontend/Dockerfile` (build + nginx with SPA fallback and `/api`, `/uploads` proxy), compose services `api` (runs migrate then serve; env from `.env`) and `web` (port 3000); `make up` = build, start, seed once; uploads volume.
Done: on a clean clone `cp .env.example .env && make up` opens the app on http://localhost:3000. (Docker may be unavailable in the cloud session: then validate with `docker compose config` and ask the owner to run it locally.)

### S7-05 README
Read: README.md
Do: Russian README (short; links to `RUN.md` for details): what it is, screenshots placeholder section, quick start (Docker) and dev start (Make), demo accounts, AI keys setup (where to get free keys, how fallback and mock work), project structure, tests.

### S7-06 E2E smoke
Read: testing.md#layers, verification.md
Do: Playwright test (in `frontend/e2e/demo.spec.ts`, reusing the walkthrough helpers) of the demo scenario against the seeded app: student logs in → adds a hackathon → advisor approves → student's `gpa_plus` place improves → assistant (mock provider) answers → dean analytics loads. CI job `e2e`.
Done: test green locally or in CI.

### S7-07 Demo script, thesis notes, requirements check
Read: architecture.md, ai-assistant.md, product-brief.md
Do: `docs/reports/FINAL.md` in Russian: every requirement line of `product-brief.md` with ✅/⚠️/❌ and where it is in the app (screen + account), plus every backlog item marked «не входит в MVP»; `docs/demo.md` (5-minute script in Russian, step by step with accounts and what to say); `docs/thesis-notes/` in Russian for the thesis author: `architecture.md` (components, request flow, ER description), `algorithms.md` (formulas for total, GPA, risk, rating with the golden example), `ai.md` (provider layer, tools, safety), `testing.md` (strategy and numbers: test counts, coverage).
