# Stage 2 — Design system and shell
Goal: the product already looks finished before features exist: tokens, theme, i18n, shell, login, shared components.

### S2-01 Tokens and typography
Read: design-system.md#tokens, design-system.md#typography
Do: `styles/tokens.css` (light and dark variables), Tailwind theme mapped to tokens (colors, radius, font families), fonts via `@fontsource-variable/inter` and `@fontsource-variable/jetbrains-mono`, base styles in `globals.css` (body 14/20, tabular-nums utility, focus ring).
Done: a scratch page shows text, surfaces and brand color correctly in both themes.

### S2-02 shadcn/ui setup
Read: design-system.md#components
Do: init shadcn for Vite with CSS variables pointing at our tokens (rename or alias its default variables instead of adding a second palette). Add: button, input, label, textarea, select, checkbox, switch, card, badge, dialog, alert-dialog, dropdown-menu, popover, tooltip, tabs, table, skeleton, sheet, avatar, separator, sonner, form, calendar, command. Adjust Button variants and sizes to the spec.
Done: no hex colors in `components/ui`; `make check` green.

### S2-03 Theme
Read: design-system.md#theme
Do: `ThemeProvider` (light, dark, system), inline no-flash script in `index.html`, `ThemeToggle` dropdown.
Test: choosing a theme sets the `dark` class and persists; system follows `matchMedia`.

### S2-04 i18n
Read: frontend/CLAUDE.md, design-system.md#formatting
Do: react-i18next with `ru` default and fallback; `locales/<lang>/<namespace>.json` (start with `common`, `nav`, `auth`, `errors`; lazy-load namespaces per feature); `LanguageSwitcher` (persists in `localStorage`, and `PATCH /me` when logged in; initial language from `user.locale`); `lib/format.ts` (gpa, score, percent, date, dash for null) using the active locale; error-code → text mapping (`errors.*`).
Test: `format.ts` cases; key parity test: every namespace file has identical keys in ru, kk, en; switcher changes language.

### S2-05 App shell
Read: screens.md#shell, design-system.md#responsive
Do: `AppShell` with sidebar (nav items collected from each feature's `nav.ts`, collapse state persisted), topbar (breadcrumb from route handles, language, theme, user menu with Profile and Sign out), mobile drawer below 1024px, content container.
Test: nav items per role; sign out calls the API and goes to `/login`.

### S2-06 Shared components
Read: design-system.md#components
Do: `PageHeader`, `StatCard`, `DataTable` (columns config, sort, pagination, sticky first column on mobile, built-in loading/empty/error), `EmptyState`, `ErrorState`, `RiskBadge`, `StatusBadge`, `LevelBadge`, `TypeIcon`, `ConfirmDialog`, `QueryBoundary` (renders the four states for a query).
Test: RiskBadge and StatusBadge render icon + label per value; DataTable shows empty and error states and sorts; ConfirmDialog calls back only on confirm.

### S2-07 Login page
Read: screens.md#login
Do: final login screen with zod validation, password visibility toggle, error mapping, demo account chips, language and theme controls.
Test: validation messages; chips fill the fields; 401 shows the credentials error; 429 shows the rate-limit text.

### S2-08 Profile, 404, 403
Read: screens.md#profile, screens.md#shell
Do: profile page with the three cards and the password form; 404 and 403 pages.
Test: password form validation (min length, repeat matches) and success path.
Done: stage demo: log in as each role, switch theme and language, shell looks final on desktop and on a 390px viewport.

### S2-09 Mock mode and Vercel preview
Read: frontend/CLAUDE.md, testing.md#golden
Do:
- Fill `src/mocks/data.ts` with the golden student and small datasets for every role) so tests and the browser use the same mocks.
- `VITE_MOCK=1` starts the MSW browser worker before rendering (`public/mockServiceWorker.js`); a small "Demo data" badge in the topbar shows the mode. Login with the demo accounts works in this mode; cookies are simulated in memory.
- `frontend/vercel.json`: SPA rewrite to `index.html`. Document Vercel settings in `RUN.md`: root directory `frontend`, build `npm run build`, output `dist`, env `VITE_MOCK=1`.
- From now on every frontend task adds MSW handlers for the endpoints it uses, with realistic data, so the preview always shows the current UI.
Test: app renders the login page with `VITE_MOCK=1` in a test; handlers return the golden numbers for `/student/summary`.
Done: `VITE_MOCK=1 npm run build && npm run preview` shows a working login and role homes without the backend.
