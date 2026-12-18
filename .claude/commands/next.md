---
description: Implement the next unticked task from docs/progress.md
argument-hint: [how many tasks in a row, default 1]
---
Find the first unticked task in `docs/progress.md` (Grep for `- [ ]`, take the first match) and run the `/task` procedure for it.

If an argument is given ($ARGUMENTS), continue with the following tasks up to that number, one commit per task. Stop early when a task needs my answer (interactive session), when `make check` cannot be made green, or when a stage ends.

At the end push the branch. If a stage ended, say so and suggest `/stage-review <stage>`; otherwise suggest opening a PR after about 4 tasks and starting a fresh session.
