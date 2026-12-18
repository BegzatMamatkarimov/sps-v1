# Stage F-C — Intelligence: ML risk (F7), recommendations (F6), model picker (F5)
Goal: the risk can be computed by a trained model and compared with the rules; the assistant recommends events and the user can pick a provider.
Depends on: F-B (settings page). Wave 0: FC-01 solo (migration 0007 and the contract). Then lanes B (FC-02…FC-06), X (FC-07, FC-08), F (FC-09, FC-10). Join FC-11.
Default `risk_method` stays `RULES`; smoke golden values must not change.

### FC-01 Contract and migration (solo)
Read: data-model.md#configuration, api.md#shared-types
Do: migration 0007: `subjects.tags text[] not null default '{}'`; settings keys `risk_method` (`"RULES"`), `risk_ml` (`{"medium":0.35,"high":0.65}`), `recommend` (`{"strong_min":80,"limit":5}`) inserted with `on conflict do nothing` and also in `seed/reference.go`; tags in the seed. `Risk` gets `method` (`RULES|ML`) and optional `probability` in Go, TS types and MSW mocks.
Test: seed counts; existing suites stay green.

### FC-02 `internal/ml`
Read: architecture.md (domain calculations)
Do: pure package (no database): standardizer, logistic regression (deterministic batch gradient descent with L2), metrics (ROC curve and AUC, PR-AUC, precision/recall/F1 at a threshold, Brier score, confusion matrix, bootstrap confidence interval).
Test: table tests against known values; coverage ≥ 90%.

### FC-03 Cohort generator and features
Read: docs/thesis-notes/algorithms.md
Do: synthetic cohort generator (own random seed, latent ability and engagement, semester shocks; parameters documented, not tuned to the rules) and the feature extractor with a mid-semester cutoff. Label: the student ends the semester with at least one new debt or a semester GPA below `gpa_low`. Features: cumulative GPA, GPA change over the last two semesters, attendance so far, earlier debts, mean RK1 %, share of missing RK1 marks, achievement points (capped). The same extractor serves live inference.
Test: deterministic output; records after the cutoff are ignored.

### FC-04 `api ml-train`
Read: FC-02, FC-03
Do: command that trains with hyperparameters and threshold chosen by 5-fold cross-validation on the training cohort only, writes the embedded `internal/ml/model.json` and the result tables to `docs/thesis-notes/ml.md`. Evaluation once, on an independent synthetic test seed and on the demo seed's previous semester (cut at its midpoint, n = 60, shown with a confidence interval); the rules baseline is scored on the same rows.
Test: retraining reproduces the artifact byte for byte.

### FC-05 Risk service with method switch
Read: architecture.md (domain calculations), decisions.md (8, 20)
Do: `risk_method` selects the method; under ML the level comes from the `risk_ml` cut-offs and `reasons` keep the factual rule codes (decision A4: the dean page shows per-feature contributions).
Test: smoke unchanged under RULES; level boundaries under ML.

### FC-06 Risk model endpoints
Read: api.md#dean
Do: `GET /dean/risk-model` (metrics, ROC points, coefficients, data description), `GET /dean/risk-compare` (3×3 agreement matrix, list of disagreements).
Test: shapes, RBAC rows.

### FC-07 Event recommendations
Read: ai-assistant.md#tools
Do: recommendation service (event tags × the student's strong subjects, `recommend` settings), `GET /student/events/recommended`, assistant tool `recommend_events` (student role only).
Test: scoring table test; a student never sees another student's data; tool role binding.

### FC-08 Model picker and provider status
Read: ai-assistant.md#providers
Do: `GET /ai/models` (STUDENT, TEACHER), optional `provider` in the message body (the chosen provider goes first, then the rest of the chain), in-memory provider counters, `GET /dean/ai/status` (no live pings, they would spend quota).
Test: fake providers (chosen first, then fallback); RBAC.

### FC-09 Risk UI
Read: screens.md#dean-risk-model
Do: RiskBadge tooltip (method, probability); `/dean/risk-model` page: metric cards ML vs Rules, ROC chart, coefficient bars, agreement matrix, disagreements table.
Test: badge branches.

### FC-10 Recommendations, picker, settings UI
Read: screens.md#student-events, screens.md#assistant, screens.md#dean-settings
Do: "Recommended for you" strip on student events (≤ 5 cards with matched tags; hidden when empty); composer model select ("Auto" plus `/ai/models`); Risk-method select and Assistant tab on the settings page.
Test: select payloads.

### FC-11 Join
Read: verification.md
Do: `e2e/walkthrough/fc.spec.ts` (dean switches to ML, badges change, switches back); `smoke_fc`; `docs/thesis-notes/ml.md` written by FC-04 is linked from `FINAL.md`.
