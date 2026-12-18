---
description: Run one parallel lane in this session (open one session per lane)
argument-hint: <stage> <lane>, e.g. S4 F
---
Run lane $ARGUMENTS from `docs/parallel.md#plan`.

1. Find the row for the stage and the task list of the lane. Base branch per `docs/parallel.md#rules` (main, or the previous stage branch if its PR is open).
2. `git switch -c lane/<stage>-<lane> <base>` (or switch to it if it exists, and continue after its last done task).
3. For each task in order run the `/task` procedure, but do not tick `docs/progress.md`; journal file `docs/reports/logs/<stage>-<lane>.md`. Use the `sps-endpoint`, `sps-page`, `sps-migration` skills where they fit.
4. Ask me when a task is ambiguous (I am here in this session).
5. Push after every task. At the end reply in Russian, at most 5 lines: done tasks and "запусти /join <stage>, когда все дорожки готовы".
