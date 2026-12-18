#!/bin/bash
# Playwright walkthrough with screenshots. Usage: scripts/shots.sh <STAGE>   (e.g. S3)
set -u
STAGE="${1:-}"
if [ -z "$STAGE" ]; then echo "usage: make shots STAGE=S<N>"; exit 2; fi
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
spec="walkthrough/$(echo "$STAGE" | tr '[:upper:]' '[:lower:]').spec.ts"

if [ -z "${PLAYWRIGHT_CHROMIUM_PATH:-}" ]; then
  for p in /opt/pw-browsers/chromium /usr/bin/chromium /usr/bin/chromium-browser; do
    if [ -f "$p" ] && [ -x "$p" ]; then export PLAYWRIGHT_CHROMIUM_PATH="$p"; break; fi
  done
fi
if [ -z "${PLAYWRIGHT_CHROMIUM_PATH:-}" ] && [ ! -d "$HOME/.cache/ms-playwright" ]; then
  echo "SKIP shots: no browser found. Run 'npx playwright install --with-deps chromium' or set PLAYWRIGHT_CHROMIUM_PATH."
  exit 0
fi
if [ ! -f "$ROOT/frontend/e2e/$spec" ]; then echo "SKIP shots: frontend/e2e/$spec does not exist"; exit 0; fi

cd "$ROOT/frontend" && STAGE="$STAGE" npx playwright test "e2e/$spec" --trace off
