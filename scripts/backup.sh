#!/bin/bash
# Dumps the production database to backups/sps-<UTC time>.sql.gz (owner-only: it holds password hashes and
# student data). Old dumps are NOT deleted: prune them by hand. A failed dump leaves a *.partial file and exits 1.
# Cron (every night at 03:10), after `mkdir -p -m 700 backups`:
#   10 3 * * * cd /path/to/sps && scripts/backup.sh >> backups/backup.log 2>&1
# The dump is restorable with --clean (see docs/deploy.md). Uploaded files live in the sps-uploads volume.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
mkdir -p -m 700 backups
chmod 700 backups
file="backups/sps-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"
docker compose -f docker-compose.yml -f docker-compose.prod.yml exec -T db pg_dump -U sps -d sps --clean --if-exists | gzip > "$file.partial"
gzip -t "$file.partial"
test "$(wc -c < "$file.partial")" -gt 200
mv "$file.partial" "$file"
echo "backup written: $file"
