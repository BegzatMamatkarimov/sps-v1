#!/bin/bash
# SessionStart hook. Prepares a Claude Code cloud session: PostgreSQL, env vars, dependencies.
# Does nothing on a local machine. Never fails the session: problems are printed for Claude to see.

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

ROOT="${CLAUDE_PROJECT_DIR:-$(cd "$(dirname "$0")/.." && pwd)}"
log() { echo "[cloud-setup] $1"; }

as_postgres() {
  if command -v runuser >/dev/null 2>&1; then runuser -u postgres -- "$@"
  elif command -v sudo >/dev/null 2>&1; then sudo -u postgres "$@"
  else su postgres -c "$(printf '%q ' "$@")"
  fi
}

# 1. PostgreSQL: the environment snapshot keeps files, not running processes.
if command -v psql >/dev/null 2>&1; then
  if ! pg_isready -q 2>/dev/null; then
    service postgresql start >/dev/null 2>&1 || sudo service postgresql start >/dev/null 2>&1
    for _ in 1 2 3 4 5 6 7 8 9 10; do pg_isready -q 2>/dev/null && break; sleep 1; done
  fi
  if pg_isready -q 2>/dev/null; then
    as_postgres psql -qtc "select 1 from pg_roles where rolname='sps'" | grep -q 1 \
      || as_postgres psql -qc "create role sps login superuser password 'sps'"
    for db in sps sps_test; do
      as_postgres psql -qtc "select 1 from pg_database where datname='$db'" | grep -q 1 \
        || as_postgres psql -qc "create database $db owner sps"
    done
    log "PostgreSQL ready (databases: sps, sps_test)"
  else
    log "WARNING: PostgreSQL did not start. Run 'service postgresql start' and check its log."
  fi
else
  log "WARNING: psql not found. Install PostgreSQL in the environment setup script (apt-get install -y postgresql)."
fi

# 2. Environment variables for this session (values set in the cloud environment settings win).
if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  {
    echo "export APP_ENV=\${APP_ENV:-development}"
    echo "export DATABASE_URL=\${DATABASE_URL:-postgres://sps:sps@localhost:5432/sps?sslmode=disable}"
    echo "export TEST_DATABASE_URL=\${TEST_DATABASE_URL:-postgres://sps:sps@localhost:5432/sps_test?sslmode=disable}"
    echo "export JWT_SECRET=\${JWT_SECRET:-dev-secret-not-for-production}"
    echo "export UPLOAD_DIR=\${UPLOAD_DIR:-$ROOT/uploads}"
    echo "export AI_PROVIDERS=\${AI_PROVIDERS:-gemini,groq,openrouter,mock}"
  } >> "$CLAUDE_ENV_FILE"
fi

# 3. Dependencies (fast when already cached in the snapshot).
if [ -f "$ROOT/backend/go.mod" ]; then
  (cd "$ROOT/backend" && go mod download >/dev/null 2>&1) && log "Go modules ready" || log "WARNING: go mod download failed"
fi
if [ -f "$ROOT/frontend/package-lock.json" ]; then
  (cd "$ROOT/frontend" && npm ci --no-audit --no-fund >/dev/null 2>&1) && log "npm packages ready" || log "WARNING: npm ci failed"
fi

exit 0
