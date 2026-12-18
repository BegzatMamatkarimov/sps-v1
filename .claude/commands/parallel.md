---
description: Run all lanes of a stage in parallel as subagents, then join
argument-hint: <stage>, e.g. S4
---
Run stage $ARGUMENTS in parallel inside this session.

1. Read only the rows of $ARGUMENTS in `docs/parallel.md#plan`. Base branch per `docs/parallel.md#rules`.
2. Launch one `sps-lane` subagent per lane at the same time (background, each in its own worktree), passing stage, lane letter, task ids and the base branch. Do not read code yourself while they run.
3. When all report: if a lane stopped, finish its remaining tasks yourself sequentially after the join merge (same rules).
4. Otherwise run `/join $ARGUMENTS`.
If subagents in worktrees are not available in this environment, say so and tell me to use `/lane` in separate sessions instead.
