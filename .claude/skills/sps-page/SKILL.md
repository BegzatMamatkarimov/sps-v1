---
name: sps-page
description: Step-by-step recipe for building an SPS React page from docs/screens.md (route, nav, data hooks, four states, i18n namespace, tests). Use whenever a task adds or changes a page.
---
# Build a page

1. Spec: read only the screen section named in the task (`docs/screens.md#...`). Build exactly its blocks, columns, buttons, states. Missing detail → ask.
2. Data: hooks in `src/api/<feature>.ts` using `request()` from `client.ts`; types from `<feature>.types.ts`. Query key `[feature, resource, params]`. Mutations invalidate the affected keys and show a sonner toast.
3. Route: add to `src/features/<feature>/routes.tsx` with the role guard; nav item in `src/features/<feature>/nav.ts` if the screen spec lists it in the sidebar.
4. Layout: `PageHeader` → content; cards from shared components (`StatCard`, `DataTable`, `EmptyState`, `RiskBadge`, `StatusBadge`). Wrap every query view in `QueryBoundary` (skeleton, empty, error with retry, data).
5. Filters, tabs, semester selects that the spec says are shareable live in the URL query (`useSearchParams`).
6. Text: namespace `src/i18n/locales/<lang>/<feature>.json`; real Russian text in `ru`, same keys in `kk` and `en`. Numbers and dates only via `lib/format.ts`.
7. Style: tokens only (`bg-surface`, `text-muted-foreground`, `border-border`…); spacing and sizes from `docs/design-system.md`. No hex, no arbitrary colors.
8. Tests (`*.test.tsx` next to the page): MSW handler in `src/mocks/handlers/<feature>.ts` (realistic data; the Vercel preview uses it); test branches and user actions from the task's `Test:` line, by role and label queries.
9. `make check`.
