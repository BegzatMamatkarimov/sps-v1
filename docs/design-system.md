# Design system

Direction v2 (decision 37): modern, confident and still calm. Content first, numbers as heroes, a soft cool-grey canvas with white cards, one vivid blue brand, soft layered shadows and rounder corners, short purposeful motion. One accent gradient (blue to cyan) is allowed on the hero stat and the brand mark only. No glassmorphism, no decorative illustrations, no emoji in the UI. Every text and UI colour pair must pass WCAG AA in both themes; `tokens.contrast.test.ts` enforces it.

## Tokens
CSS variables in `src/styles/tokens.css` (HSL triplets), mapped into the Tailwind theme. Components use only these names.
| Token | Light | Dark | Use |
|---|---|---|---|
| background | 220 20% 98% | 224 25% 6% | page canvas |
| surface | 0 0% 100% | 224 22% 9% | cards, sidebar, popovers |
| surface-2 | 220 16% 96% | 224 20% 12% | panels inside cards, table headers, inputs on surface |
| muted | 220 14% 94% | 224 18% 15% | hover rows, subtle fills |
| border | 220 13% 88% | 224 16% 20% | 1px hairlines of cards, tables, dividers |
| input | 220 9% 52% | 220 9% 48% | borders of controls (input, select, checkbox): 3:1 on the surface |
| foreground | 224 30% 8% | 220 20% 97% | text |
| muted-foreground | 220 9% 38% | 220 12% 68% | secondary text, labels |
| primary | 221 83% 46% | 217 91% 68% | primary button fill |
| primary-foreground | 0 0% 100% | 224 30% 8% | text on primary |
| brand | 221 83% 46% | 217 91% 68% | links, focus ring, active nav, key chart series |
| success | 142 71% 25% | 142 65% 50% | LOW risk, APPROVED |
| warning | 32 95% 29% | 38 92% 55% | MEDIUM risk, PENDING |
| danger | 0 72% 42% | 0 80% 72% | HIGH risk, REJECTED, destructive |
| gradient-from / gradient-to | 221 83% 46% / 190 90% 31% | 217 91% 68% / 190 90% 55% | `accent-gradient` (135deg): hero stat value, brand mark; never behind small text |
Tinted backgrounds for badges: the same hue at 12% opacity (`bg-success/12 text-success`).
Chart series: brand, `190 90% 35%`, `152 60% 34%`, `32 95% 43%`, `340 75% 55%`; grid lines use `border`; axis text uses `muted-foreground`.

Radius: 10px controls, 16px cards and dialogs (`rounded-lg`), 20px for the brand mark of the login page and the empty-state tile (`rounded-2xl`), full for badges and avatars.
Elevation: `elevation-1` (`0 1px 2px` plus `0 1px 1px`, 5% ink) on cards in addition to the border; `elevation-2` (`0 8px 24px`, 10% ink) on popovers, dialogs, toasts.
Motion: `duration-fast` 120ms (hover, focus), `duration-base` 200ms (menus, dialogs), `duration-slow` 360ms (count-up, page enter); easing `ease-out` = `cubic-bezier(0.22, 1, 0.36, 1)`. Everything animated respects `prefers-reduced-motion` (no animation).
Spacing: 4px grid. Page padding 24px (16px below 640px). Card padding 20px. Gap between cards 16px; between page sections 32px.
Layout: sidebar 240px (64px collapsed), topbar 56px, content max-width 1200px centered.

## Typography
Inter Variable for UI, JetBrains Mono for student numbers and code. Both cover Cyrillic including Kazakh letters. Load through `@fontsource-variable/*`.
| Role | Size / line | Weight |
|---|---|---|
| Page title | 24 / 32 | 600, letter-spacing -0.01em |
| Section title | 16 / 24 | 600 |
| Body | 14 / 20 | 400 |
| Small, table header, label | 13 / 18 | 500 |
| Caption | 12 / 16 | 400, muted-foreground |
| Stat value | 30 / 36 | 600, tabular-nums |
All numbers use `tabular-nums`. Sentence case everywhere; no all-caps.

## Components
- **Button**: variants `primary` (one per view), `secondary` (border), `ghost`, `destructive`. Sizes: 36px default, 32px small, 40px on forms below 640px. Icon 16px left of the label. Pending: spinner replaces the icon, label stays, button disabled.
- **Input, Select, Textarea**: 36px high, label above (13px/500), hint below in caption style, error text below in `danger` and a danger border. Required fields marked with `*` in the label.
- **Card**: `surface` + border + `elevation-1` + 16px radius (`rounded-lg`); dialogs and sheets use `elevation-2`. Header: section title left, optional action (ghost button or link) right.
- **StatCard**: caption label, stat value, optional delta or sub-line (caption). Whole card clickable when it leads to a detail page.
- **DataTable**: header row 40px (13px/500 muted), rows 44px (`density="compact"`: 36px for long lists), hairline separators, row hover `muted`. Numeric columns right-aligned. Sortable headers show a chevron. Pagination below right: "1–20 of 57", Prev, Next. Below 640px the table scrolls horizontally with the first column sticky.
- **Badge**: 22px high, 12px/500, tinted background. Status and risk badges always include an icon and a text label (never color alone).
  - Risk: LOW `ShieldCheck` success, MEDIUM `AlertTriangle` warning, HIGH `AlertOctagon` danger.
  - Achievement status: PENDING `Clock` warning, APPROVED `CheckCircle2` success, REJECTED `XCircle` danger.
- **Dialog**: max-width 480px (forms 560px), title, body, footer with Cancel (secondary) left of the confirming action. Destructive actions always go through `ConfirmDialog`.
- **Toast** (sonner): bottom-right, 4 s, success and error variants, one line.
- **Tabs**: underline style, 14px/500.
- **EmptyState**: 40px muted icon, title (16px/600), one line of help text, optional primary action. Centered in the card.
- **ErrorState**: `AlertCircle`, "Could not load data", Retry button (secondary).
- **Skeleton**: shapes that match the final layout; used for every initial load. Spinners only inside buttons.
- **Avatar**: initials on `muted`, 32px.

## Icons
lucide-react, 16px, stroke 1.5 (20px in the sidebar and empty states). Icon-only buttons need `aria-label` and a tooltip.

## Motion
`duration-fast` (120 ms) ease-out for hover and focus, `duration-base` (200 ms) for dialog, sheet and sidebar transitions. No decorative animation. Respect `prefers-reduced-motion`.

## Theme
Light, dark and system. Class `dark` on `<html>`, stored in `localStorage` (`sps-theme`), applied by an inline script in `index.html` before first paint to avoid a flash.

## Responsive
Breakpoints: 640, 1024, 1280. Below 1024 the sidebar becomes a drawer opened from a menu button in the topbar. Stat grids: 4 columns ≥1024, 2 columns ≥640, 1 column below. Touch targets ≥40px.

## Accessibility
Contrast AA. Visible focus ring: 2px `brand` with 2px offset. Full keyboard navigation; dialogs trap focus; forms announce errors (`aria-invalid`, `aria-describedby`). Charts have a text summary or table alternative via `aria-label`.

## Formatting
Implemented in `lib/format.ts`.
- GPA: 2 decimals (`3.33`). Scores: integers. Percent: integer with `%`. Missing value: `—`.
- Dates: ru and kk `dd.MM.yyyy`; en `MMM d, yyyy`. Via `Intl.DateTimeFormat` with the active locale.
- Names: full name in tables; initials in avatars.

## Charts
Recharts.
Line for trends (2px stroke, dots on points, no area fill), bar for distributions (radius 4 on top), stacked horizontal bar for risk split. Tooltip in a `surface` popover with border. No legends when a chart has one series; direct labels where possible. Height 240px in cards.
