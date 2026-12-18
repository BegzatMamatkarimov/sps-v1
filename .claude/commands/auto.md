---
description: Autonomous run of stages while the owner is away; resumable after usage-limit pauses. No arguments = resume.
argument-hint: <stages> e.g. S3 or S1-S2 S3 ; empty = resume from docs/reports/RUN-STATE.md
---
The owner is away. Work fully autonomously (CLAUDE.md «Owner away»).

## 0. Start / resume (always first, cheap)
1. `git fetch origin`. Read `docs/reports/RUN-STATE.md` (on the newest stage branch if it exists, else main).
2. Stages = `$ARGUMENTS`; if empty, use `stages_left` + `current_stage` from RUN-STATE. If RUN-STATE says `done`/`idle` and no argument: reply «Нечего продолжать» and stop (zero further work).
3. Lock: if `status: running` and `last_heartbeat` is under 40 min old, another run is active: reply «уже идёт» and stop. Older = dead run, take over.
4. Continue, do not restart: check out the existing stage/lane branch from origin, trust `docs/progress.md` ticks, run only unticked tasks. Existing lane branches are reused, not recreated.
5. Set `status: running`, heartbeat now; commit+push.

## 1. Per stage (S1 and S2 always together as `S1-S2`)
1. Base: `origin/main` or previous stage branch (stacked).
2. Lanes in `docs/parallel.md#plan` → `/parallel <stage>`; if worktree subagents are unavailable, run tasks sequentially on `stage-<N>` in plan order.
3. Join, then `/stage-review <stage>` (review, L2, Russian report, PR).
4. Report ❌ → stop the whole run.

## 2. After EVERY task
Tick `docs/progress.md`, update RUN-STATE (`last_done_task`, heartbeat, `stages_left`), commit and `git push -u origin <branch>`. Push failure: retry 4× with 2/4/8/16 s backoff.

## 3. Usage limit reached (not an error)
Do not retry in a loop. Finish nothing half-done: if a task is mid-way, `git stash`-free: commit WIP as `wip(<task>): paused by limit [skip-ci]` only if `make check` passes, else leave the tree clean via `git checkout .`. Set `status: paused-limit`, `note`, push. Write `docs/reports/<stage>.md` with status ⚠️ «приостановлено лимитом: сделано X, осталось Y, продолжить командой /auto». Then end the turn with a one-line Russian message.

## 4. Other stops
Irreversible step, or red `make check` after 3 attempts: `status: stopped-error`, report ❌ (sps-report), push.

## 5. Finish
`status: done`, push. Never merge into `main`. Reply in Russian, max 8 lines: per stage status, PR, report path; what the owner must do.
