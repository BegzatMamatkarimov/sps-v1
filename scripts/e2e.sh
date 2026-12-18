#!/bin/bash
# The demo scenario in a browser (frontend/e2e/demo.spec.ts) against a running stack (make stack-up).
set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# in CI the browser installed by Playwright is used; locally a system chromium is a fallback
if [ -z "${PLAYWRIGHT_CHROMIUM_PATH:-}" ] && [ -z "${CI:-}" ]; then
  for p in /opt/pw-browsers/chromium /usr/bin/chromium /usr/bin/chromium-browser; do
    if [ -f "$p" ] && [ -x "$p" ]; then export PLAYWRIGHT_CHROMIUM_PATH="$p"; break; fi
  done
fi
cd "$ROOT/frontend" && npx playwright test e2e/demo.spec.ts --project desktop --trace off
