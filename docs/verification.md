# Verification protocol

Three levels. An agent never reports a stage as done without L1 and L2.

## L1 — every task
`make check` green (lint + unit + API tests). Failures fixed inside the task.

## L2 — every stage (in /join or /stage-review, before the report)
1. `make stack-up`: migrate + seed the dev DB, start the API (:8080) and the built SPA preview (:4173, proxies `/api`) in the background; waits for `/api/v1/health`.
2. `make smoke`: `scripts/smoke.sh` — curl checks. Logs in as each demo role, calls every endpoint the stage added, asserts status codes and the golden values from `testing.md#golden`. Each stage appends its checks to the script (one function per stage: `smoke_s3`, …).
3. `make shots STAGE=S<N>`: Playwright walkthrough `frontend/e2e/walkthrough/s<n>.spec.ts` — performs the stage demo steps in a real browser against the running stack and saves screenshots to `docs/reports/screenshots/S<N>/` (`<nn>-<screen>-<desktop|mobile>-<light|dark>.png`; desktop 1280×800 light for every screen, plus mobile 390×844 and dark for the main screen of the stage). Max ~12 screenshots per stage. It also fails on any console error or failed request.
4. `make stack-down`.
5. Anything that failed at L2 is fixed in `fix:` commits and the run is repeated. What could not be fixed goes into the report under «Не сделано / проблемы».

If a browser cannot be installed in the environment (network allowlist), run L2.1–L2.2 only, write in the report which domain was blocked, and list the screens for the owner to check by hand.

## L3 — owner
The report's section «Проверь сам» lists exact steps: commands, demo account, clicks, expected numbers. The owner checks locally or on the Vercel preview (`RUN.md`).

## Rules
- Screenshots are committed (small PNGs); they let the owner review UI from a phone on GitHub.
- Never weaken a test or an assertion to make it pass. If a spec value is wrong, fix the spec with a `decisions.md` line and say so in the report.
- Golden values are the acceptance numbers: GPA 2.68, attendance 79%, risk MEDIUM, 30 points, gpa_plus score 2.98.
