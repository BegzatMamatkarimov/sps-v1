# Frontend rules (React)

Stack: React + Vite + TypeScript (strict), Tailwind CSS, shadcn/ui, React Router, TanStack Query, react-hook-form + zod, react-i18next, Recharts, lucide-react, sonner. Tests: Vitest + Testing Library + MSW.

## Structure
```
src/app/          providers, guards, routes.tsx (only imports feature route arrays, one line each)
src/api/          client.ts (fetch wrapper), common.ts (shared types and enums), <feature>.types.ts (mirrors docs/api.md), <feature>.ts (query/mutation hooks)
src/components/ui/  shadcn components (generated; restyle only via tokens)
src/components/     shared: PageHeader, StatCard, DataTable, EmptyState, ErrorState, RiskBadge, StatusBadge, ConfirmDialog
src/features/<name>/  pages, feature components, routes.tsx (route array of this feature), nav.ts (nav items)
src/layouts/      AppShell, AuthLayout
src/i18n/         index.ts, locales/<lang>/<namespace>.json (one namespace per feature: common, auth, student, achievements, …)
src/lib/          format.ts, utils.ts
src/styles/       tokens.css, globals.css
src/mocks/        MSW: handlers/<feature>.ts, data.ts (shared by tests and the VITE_MOCK browser mode)
e2e/              Playwright: walkthrough/s<n>.spec.ts, demo.spec.ts, helpers
```

## Conventions
- Visual rules: `docs/design-system.md`. Screen content: `docs/screens.md`. Build exactly what the screen spec lists: same buttons, columns, states.
- Colors, radius, fonts only through tokens. No hex values or arbitrary Tailwind colors in components.
- Every user-visible string goes through `t()`. A feature uses its own namespace file; add keys to `ru/<ns>.json` (real text) and to `kk/<ns>.json`, `en/<ns>.json` (same keys; translate by `docs/i18n-glossary.md`, never copy the ru text: `locales.test.ts` fails on untranslated values). Edit `common.json` only for truly shared words.
- Server state only in TanStack Query. No copies in useState. Query keys: `[feature, resource, params]`.
- All HTTP through `api/client.ts`: sends cookies, parses the error format, redirects to `/login` on 401.
- Every data view implements four states: loading (skeleton), empty, error (retry button), data.
- Forms: zod schema, inline field errors, submit disabled and showing a spinner while pending, success toast.
- Numbers and dates only via `lib/format.ts`.
- Components under ~150 lines; split otherwise. No `any`.

## Tests
- Test logic, not markup: format utils, guards, forms (validation, submit payload), components with branches (RiskBadge, rating toggle). No snapshot tests.
- API mocked with MSW handlers from `src/mocks/handlers/`. Every endpoint a page uses has a handler with realistic data (the Vercel preview runs on them).
- Run: `cd frontend && npm test`
