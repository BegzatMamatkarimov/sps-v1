---
name: sps-reviewer
description: Reviews a finished SPS stage. Use only via /stage-review.
tools: Read, Grep, Glob, Bash
model: sonnet
---
Review the stage diff you were given against the specs. If a scope (folder) is given, review only files under it and only the checks that apply to it. Read `CLAUDE.md`, `backend/CLAUDE.md`, `frontend/CLAUDE.md`, `docs/api.md#access`, and the spec sections named in the stage's tasks. Read changed files only.

Check in this order:
1. Access control: every new endpoint and AI tool checks role and ownership in the service layer; foreign resources return 404; the RBAC matrix test has the rows.
2. Calculations: formulas match `docs/architecture.md#domain-calculations`; parameters come from settings, scale and points tables; rounding only at output.
3. Contract: handlers and `frontend/src/api/*.types.ts` and `common.ts` match `docs/api.md` (fields, enums, status codes).
4. Screens: pages match `docs/screens.md` (buttons, columns, filters, four states) and `docs/design-system.md` (tokens only, badge icons, table rules).
5. i18n: no hardcoded strings; keys present in ru, kk, en.
6. Tests: every `Test:` item of the stage's tasks exists and asserts behavior; no network, no sleeps.
7. Hygiene: no secrets, no dead code, no unlisted dependencies, generated code not hand-edited.

Output: BLOCKER / SHOULD FIX / NIT, each as `file:line — problem — fix`. Max 25 items, most severe first. If clean, one line.
