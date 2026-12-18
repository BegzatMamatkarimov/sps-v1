# Parallel lanes

Optional. Sequential `/next` is always valid. Parallel lanes save wall-clock time; total tokens stay about the same because each task is done once and every lane loads only its own context.

## Rules
- A lane = one branch + one session or one subagent, running its tasks in order with the normal `/task` procedure, except: do NOT tick `docs/progress.md` (the join does that).
- Base branch: `origin/main`, or the previous stage branch `stage-<N-1>` when its PR is still open (stacked stages in /auto).
- Each lane appends one line per task to `docs/reports/logs/S<N>-<lane>.md` (see `/task` step 6).
- Lanes of one wave never touch the same feature files. Shared registries are one-line-per-feature (`routes.go`, `src/app/routes.tsx`) and merge by union.
- Migrations: only lane `B` of a wave may add them.
- A lane never waits for another lane. If it needs something from another lane, it stops and reports.
- Frontend lanes code against `docs/api.md` with MSW mocks; the real API is checked at the join.
- Max 3 lanes. Do not start a lane with fewer than 2 tasks: startup cost would exceed the gain.
- Branch names: `lane/S<N>-<lane>`; join branch `stage-<N>`. In S1+S2 the join branch is `stage-1-2` and the report is `docs/reports/S1-S2.md`.

## Plan
`→` = runs after the wave before it. Lanes in one row run in parallel.

| Stage | Wave | Lane B (backend) | Lane F (frontend) | Lane X | Join (sequential, after merge) |
|---|---|---|---|---|---|
| S0 | 1 | S0-01 (solo) | | | |
| S0 | 2 | S0-02, S0-03, S0-04 | S0-05 | | S0-06, S0-07, S0-08 |
| S1+S2 | 1 | S1-01 … S1-09 | S1-10, S2-01, S2-02, S2-03, S2-04, S2-06, S2-05, S2-07, S2-08, S2-09 | | check: demo logins against the real API |
| S3 | 1 | S3-01 … S3-07 | S3-08, S3-09, S3-10, S3-11 | | check: golden numbers on the dashboard |
| S4 | 1 | S4-01, S4-02, S4-06, S4-08 | S4-03, S4-04, S4-05, S4-07, S4-09, S4-10 | | S4-11 |
| S5 | 1 | S5-01 … S5-06 | S5-07, S5-08 | | S5-09 |
| S6 | 1 | teacher: S6-01, S6-02, S6-03, S6-04, S6-05 | | advisor+dean: S6-06, S6-07, S6-08, S6-09, S6-10, S6-11 | S6-12 |
| S7 | 1 | ops: S7-04, S7-05, S7-07 | S7-01, S7-02, S7-03 | | S7-06 |
| F-A | 1 | ops: FA-01, FA-02, FA-03, FA-04 | design: FA-05, FA-06, FA-07, FA-08 | | FA-09 |
| F-B | 1 | FB-01 … FB-05 | FB-06, FB-07, FB-08, FB-09 | | FB-10 |
| F-C | 1 | FC-01 (solo) | | | |
| F-C | 2 | ML: FC-02, FC-03, FC-04, FC-05, FC-06 | FC-09, FC-10 | AI: FC-07, FC-08 | FC-11 |
| F-D | 1 | FD-01 (solo) | | | |
| F-D | 2 | import: FD-02, FD-03 | FD-04, FD-07 | reports: FD-05, FD-06 | FD-08 |
| F-E | 1 | FE-01 … FE-04 | FE-05, FE-06, FE-07 | | FE-08 |
| F-F | 1 | kk: FF-02, FF-03 (FF-01 first, solo) | | en: FF-04, FF-05 | FF-06, FF-07 |

In S6 lane B covers teacher backend + frontend and lane X advisor/dean backend + frontend (different features, so no file overlap); only lane B adds migrations if any are needed.
Stage S1+S2 is one combined wave: the design system does not need the backend. Merge order at every join: B, then X, then F.

## Expected effect
| Stage | Tasks | Longest lane | Speed-up |
|---|---|---|---|
| S1+S2 | 19 | 10 | ~2× |
| S3 | 11 | 7 | ~1.5× |
| S4 | 11 | 6 + 1 | ~1.6× |
| S5 | 9 | 6 + 1 | ~1.3× |
| S6 | 12 | 6 + 1 | ~1.7× |
| S7 | 7 | 3 + 1 | ~1.7× |
Token overhead per extra lane: its startup context (CLAUDE.md + area rules, ~2–3k tokens) plus the join (merge, one `make check`). That is a few percent of a stage.

Full-version stages: only lane B adds migrations (0006 F-B, 0007 F-C, 0008 and 0009 F-E); in F-A the ops lane and the design lane share no files; in F-F the kk and en lanes write separate locale folders.
