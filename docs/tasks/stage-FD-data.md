# Stage F-D — Data in and out: Excel import (F2), reports (F8)
Goal: the dean loads students, grades and attendance from Excel and anyone entitled can download PDF/Excel documents.
Depends on: F-B (users and offerings services). Wave 0: FD-01 solo (dependencies and helpers). Then lanes B (import: FD-02, FD-03), X (reports: FD-05, FD-06), F (FD-04, FD-07). Join FD-08. No migrations.
Import and templates are DEAN only. New dependencies are named in `architecture.md#stack` by FD-01.

### FD-01 Dependencies and helpers (solo)
Read: architecture.md#stack
Do: add `github.com/xuri/excelize/v2` and a PDF library to `architecture.md#stack` (ASSUMPTION: `signintech/gopdf`; the researcher checks that it is maintained and supports embedded fonts; fall back to another library if not). `internal/xlsx` (header-mapped read, table write), `internal/report` (embedded Noto Sans with its OFL licence file; ru/kk/en label map).
Test: a PDF containing ә ғ қ ң ө ұ ү һ і renders; label-map key parity across languages.

### FD-02 Templates and students import
Read: api.md#dean
Do: `GET /dean/import/{students|grades|attendance}/template`; `POST /dean/import/students?dryRun=` (multipart, ≤ 2 MB, ≤ 5000 rows) returning `{dryRun,rows,created,updated,errors:[{row,column,code}],credentials?}`. Imported accounts get a random password returned once in the commit response (downloadable).
Test: row errors with column and code; merged cells and date cells; limits.

### FD-03 Grades and attendance import
Read: api.md#dean
Do: the same endpoint family for grades and attendance. Commit is one transaction: all or nothing; a commit with errors answers 422. Re-import is idempotent.
Test: any error rolls everything back; re-import changes nothing.

### FD-04 Import page
Read: screens.md#dean-import
Do: stepper Kind → Template download → Upload → Preview (errors highlighted per row) → Commit (disabled while there are errors) → Result (credentials download).
Test: Commit disabled with errors.

### FD-05 Transcript and portfolio
Read: api.md#access
Do: `GET /reports/transcript?studentId&format=pdf|xlsx`, `GET /reports/portfolio?studentId` (pdf). Access: student own, advisor own group, dean all, teacher 403. Labels use the user's locale.
Test: the golden student's PDF text contains 2.68; access matrix rows.

### FD-06 Group report
Read: api.md#access
Do: `GET /reports/group/{id}?semesterId&format=pdf|xlsx`. Access: advisor own group, dean all.
Test: matrix and content.

### FD-07 Download menus
Read: screens.md#downloads
Do: shared `DownloadMenu` (PDF/Excel) placed on student grades, achievements, the staff student page, advisor dashboard and the dean group row; items depend on role.
Test: menu items per role.

### FD-08 Join
Read: verification.md
Do: `e2e/walkthrough/fd.spec.ts` (dean imports a file with one error, fixes it, commits; student downloads a transcript); `smoke_fd`.
