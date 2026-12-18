---
name: sps-merge-lanes
description: Procedure for merging parallel lane branches of one SPS stage into a stage branch and resolving the usual conflicts. Use in /join.
---
# Merge lanes

1. `git fetch origin`; create `stage-<N>` from `origin/main` (or check it out if it exists).
2. Merge lane branches in the order listed in `docs/parallel.md` for the stage, `git merge --no-ff origin/<lane-branch>`.
3. Conflict rules:
   - `backend/internal/store/*` (sqlc output): take either side, then `make gen` and commit.
   - `routes.go`, `src/app/routes.tsx`, i18n `common.json`, `src/mocks/handlers/index.ts`, `src/mocks/data.ts`, `scripts/smoke.sh`: keep both sides (union), sorted.
   - `go.mod`/`go.sum`, `package.json`/`package-lock.json`: keep both dependency sets, then `go mod tidy` / `npm install` and commit.
   - Anything else: read both versions, keep the behavior both lanes' tests expect; if unclear, stop and ask.
4. Tick all merged tasks in `docs/progress.md` (lanes do not tick).
5. `make check` must be green; fix integration issues in `fix(<scope>): ... [S<N>-join]` commits.
6. Continue with the stage's join tasks from `docs/parallel.md`, then `/stage-review`.
