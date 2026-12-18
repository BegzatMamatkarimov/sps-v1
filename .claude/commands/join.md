---
description: Merge finished lanes of a stage, run the join tasks, review
argument-hint: <stage>, e.g. S4
---
All lanes of stage $ARGUMENTS are pushed. Use the `sps-merge-lanes` skill to merge them into `stage-<N>` (merge order from `docs/parallel.md`).
Then run the join tasks/checks of $ARGUMENTS from `docs/parallel.md#plan` with the normal `/task` procedure, and finish with `/stage-review $ARGUMENTS` (its PR goes from `stage-<N>` to `main`).
