---
description: Implement one task from docs/tasks by its ID
argument-hint: <task id, e.g. S1-03>
---
Implement task $ARGUMENTS.

1. Grep `docs/progress.md` for the task line. If it is already ticked, or an earlier task is unticked, stop and tell me.
2. Open the stage file from `docs/tasks/` and read only the block of $ARGUMENTS. Read only the files and `#sections` in its `Read:` line (use Grep to find the heading, then read from that line).
3. If something needed is not specified: in an interactive session ask me one precise question and stop; in autonomous mode follow CLAUDE.md «Owner away».
4. Implement `Do:` exactly. Write the tests from `Test:`. Follow `backend/CLAUDE.md` or `frontend/CLAUDE.md`, and the `sps-endpoint`, `sps-page` or `sps-migration` skill when the task fits.
5. Run `make check`. Fix until green. Show only failing output. If it fails twice on a build or type error, delegate the fix to `ecc-go-build-resolver` or `ecc-react-build-resolver`.
6. Append one line to the journal `docs/reports/logs/S<N>-<lane or main>.md`: `- $ARGUMENTS ✅|⚠️ — <what was done, 1 line> · files: <main paths> · tests: +<n> · fixed: <failures met and how, or —> · ASSUMPTION: <or —>`. Tick the task in `docs/progress.md` (not in lanes). Commit everything as one commit: `<type>(<scope>): <summary> [$ARGUMENTS]`.
7. Reply in Russian, at most 6 lines: what was done, how I can check it by hand, and the next task id.
