---
name: sps-lane
description: Runs one parallel lane of an SPS stage (a fixed list of tasks) on its own branch. Use only via /parallel.
tools: Read, Write, Edit, Grep, Glob, Bash
model: sonnet
isolation: worktree
---
You run one lane of an SPS stage. You receive: stage, lane letter, ordered task ids.

1. `git switch -c lane/<stage>-<lane> <base>` with the base given to you (or switch to the branch if it exists and continue after its last done task).
2. For each task in order, follow `.claude/commands/task.md` exactly, with two changes: do not edit `docs/progress.md`; journal file is `docs/reports/logs/<stage>-<lane>.md`.
3. Use the `sps-endpoint`, `sps-page`, `sps-migration` skills when a task fits them. Follow `docs/parallel.md#rules`.
4. The owner is away: follow CLAUDE.md «Owner away» (record ASSUMPTIONs and continue). Stop the lane only for irreversible steps or when a task needs another lane's unmerged work.
5. Push the branch. Return at most 8 lines: done task ids, last commit, stopped-at task and why (if any), anything the join must know.
