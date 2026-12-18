# Stage F-A — Platform: public deployment and design refresh
Goal: the app runs on a public domain behind Caddy with safe defaults, and looks modern (design direction v2) before new screens are built.
Depends on: MVP (S0–S7). Lanes: B (ops, FA-01…FA-04), F (design, FA-05…FA-08), then join FA-09. Lanes share no files.
Decisions: public deployment = compose prod override + Caddy; client IP from `X-Forwarded-For` only through `TRUSTED_PROXIES`; design direction v2 replaces the "no gradients" rule with one accent gradient token, AA contrast enforced by a test.

### FA-01 Trusted proxy
Read: architecture.md#auth, decisions.md (16)
Do: env `TRUSTED_PROXIES` (comma-separated CIDRs, default empty). `httpx.ClientIP(r)` returns the peer address; when the peer is inside a trusted CIDR it walks `X-Forwarded-For` from the right and returns the first hop that is not trusted. The login limiter and every other per-IP limiter use it.
Test: a spoofed `X-Forwarded-For` from an untrusted peer is ignored; a trusted chain resolves to the right client IP; empty list keeps today's behaviour.

### FA-02 Production bootstrap
Read: data-model.md#seed, decisions.md (13, 15)
Do: `api seed --reference` (grade scale, settings, achievement points, semesters; idempotent; allowed with `APP_ENV=production`). `api create-dean --email --name` (password from `SPS_ADMIN_PASSWORD` or stdin, never argv). The demo seed in production needs `ALLOW_DEMO_SEED=true`; without it the command refuses.
Test: seed tests for the three paths (reference twice = no duplicates; demo refused in production; demo allowed with the flag).

### FA-03 Demo chips flag
Read: screens.md#login
Do: build arg and env `VITE_DEMO_ACCOUNTS` (default `true`); the production compose sets `false`. When false the demo-account chips are not rendered.
Test: LoginPage with both values.

### FA-04 Public compose and deploy guide
Read: architecture.md#overview
Do: `docker-compose.prod.yml` (override: db and web are not published, `caddy:2` with `Caddyfile` on `{$SPS_DOMAIN}`, automatic HTTPS, `APP_ENV=production`, `TRUSTED_PROXIES` set to the compose network); nginx forwards `$proxy_add_x_forwarded_for`; `make deploy`; `docs/deploy.md` (DNS, `.env`, first bootstrap with FA-02, nightly `pg_dump`, update procedure, rollback). New env vars are added to `.env.example` and `architecture.md`.
Test: `docker compose -f docker-compose.yml -f docker-compose.prod.yml config`; `make stack-up && make smoke` still green.

### FA-05 Tokens v2
Read: design-system.md#tokens
Do: rewrite the Direction and Tokens sections, then `styles/tokens.css`: new brand colour, `surface-2`, `elevation-1/2`, radius 10/16, one `accent-gradient` (hero stat and brand mark only), motion tokens (durations, easing), chart series colours. Light and dark themes.
Test: `tokens.contrast.test.ts` parses `tokens.css` and asserts AA (4.5:1 text, 3:1 UI) for every text/fill pair in both themes.

### FA-06 Shell refresh
Read: design-system.md#shell
Do: sidebar with nav sections and group labels, brand mark, topbar, AuthLayout. Use tokens only; no new strings without i18n keys.
Test: shell tests; `e2e/audit` stays green.

### FA-07 Components
Read: design-system.md#components
Do: `StatCard` (trend delta, count-up animation disabled under `prefers-reduced-motion`), `EmptyState` (lucide icon composites, no image files), level-coloured achievement badges, `DataTable` density option. Existing components keep their props.
Test: reduced-motion branch; badge level mapping.

### FA-08 Page pass
Read: frontend/CLAUDE.md
Do: open every route at 390, 768 and 1280 px in both themes, fix regressions of the refresh, `make shots STAGE=FA`.
Done: `e2e/audit` green, no horizontal scroll.

### FA-09 Join
Read: verification.md
Do: `e2e/walkthrough/fa.spec.ts`; L2 (`make stack-up && make smoke`); dry run of `docs/deploy.md` against the prod compose locally if Docker is available.
