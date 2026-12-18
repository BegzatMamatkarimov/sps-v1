# Stage F-F — Locale and release (F3)
Goal: the product speaks Kazakh and English, and the whole project is documented and released.
Depends on: all other F stages (every lane copied Russian text into `kk` and `en` until now, so translation is done once). Lanes K (kazakh) and E (english) write separate files; join FF-06 and FF-07.
Translations are written by Claude; `docs/i18n-glossary.md` is reviewed by the owner and a native speaker should read the Kazakh texts before a public launch.

### FF-01 Glossary
Read: frontend/src/i18n/locales/ru
Do: `docs/i18n-glossary.md`: ru/kk/en terms for the domain (GPA, credit, retake, risk levels, roles, achievement types, statuses).

### FF-02 Kazakh, part 1
Read: FF-01
Do: translate the first half of the namespaces to `locales/kk/*.json` (alphabetical halves). Keep keys, placeholders and plurals identical.
Test: `locales.test.ts` key parity.

### FF-03 Kazakh, part 2
Do: the second half of the namespaces.

### FF-04 English, part 1
Read: FF-01
Do: first half of the namespaces to `locales/en/*.json`.

### FF-05 English, part 2
Do: second half of the namespaces.

### FF-06 Locale QA
Read: verification.md
Do: walkthrough in kk and en; a test that at least 95% of kk/en values differ from ru (with an allowlist for names and codes); overflow screenshots at 390 and 1280 px; reports (F8) labels checked in both languages.

### FF-07 Release
Read: docs/reports/FINAL.md
Do: update `FINAL.md` (every F item ✅/⚠️), `docs/demo.md` (new scenario), thesis notes (`ml.md`, deployment), README, `STATUS.md`; go-live per `docs/deploy.md`; L3 check against the public URL.
