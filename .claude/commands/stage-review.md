---
description: Review a finished stage before merging
argument-hint: <stage, e.g. S3>
---
Stage $ARGUMENTS is finished. Run these reviewers in parallel on the stage diff (`git diff origin/main...HEAD`), each limited to its scope:
- `sps-reviewer` with scope `backend/`
- `sps-reviewer` with scope `frontend/`
- `ecc-database-reviewer` only for S1, S3, S6 (scope: `backend/migrations`, `backend/queries`)
- `ecc-security-reviewer` only for S1, S4, S5 (scope: auth, handlers, uploads, `internal/ai`)

Merge their lists, drop duplicates, fix every BLOCKER and SHOULD FIX in separate `fix:` commits, run `make check`, then:
1. Run L2 from `docs/verification.md`: extend `scripts/smoke.sh` with `smoke_<stage>` and write `frontend/e2e/walkthrough/<stage>.spec.ts` from the stage demo steps; `make stack-up && make smoke && make shots STAGE=$ARGUMENTS && make stack-down`. Fix failures, repeat.
2. Write the report with the `sps-report` skill (`docs/reports/$ARGUMENTS.md`, `STATUS.md`), add one Log line to `docs/progress.md`, commit `docs(report): stage $ARGUMENTS`.
3. Push and open a PR titled `Stage $ARGUMENTS: <stage goal>` to `main` (or to the previous stage branch if that PR is still open); PR body = the report's «Итог», «Не сделано», «Проверь сам».
4. Reply in Russian, max 6 lines: status, PR link, report path.
