# Backlog — full version (after MVP)
Planned on 2026-12-15 (decisions 36–39): stage files `stage-FA-platform.md`, `stage-FB-admin.md`, `stage-FC-intelligence.md`, `stage-FD-data.md`, `stage-FE-engagement.md`, `stage-FF-release.md`. Order: F-A → F-B → F-C → F-D → F-E → F-F; F1→F-B, F7/F6/F5→F-C, F2/F8→F-D, F4/F9→F-E, F3→F-F, design refresh and public deployment→F-A. Progress: `progress.md`.

| ID | Item | Notes |
|---|---|---|
| F1 | Dean admin: users, groups, offerings CRUD; settings (scale, points, thresholds, weights) | unlocks real configuration |
| F2 | Excel import: students, grades, attendance (xlsx template, dry-run preview, row errors) | excelize |
| F3 | Translations kk and en; locale QA | replaces copied ru texts |
| F4 | Schedule: slots per offering, week view for student and teacher | new table schedule_slots |
| F5 | Assistant: model picker in chat, provider status for dean | uses the existing chain |
| F6 | Event recommendations: tags × strong subjects; assistant tool `recommend_events` | |
| F7 | ML risk model: logistic regression trained on seed/open data, metrics (ROC-AUC, precision, recall), `Risk.method = ML`, comparison with rules | key "intelligent" part for the thesis |
| F8 | Reports: PDF/Excel export of transcript, group report, achievements portfolio | |
| F9 | Notifications: in-app (review result, risk change, new event) | |
