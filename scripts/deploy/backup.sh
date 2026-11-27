#!/usr/bin/env bash
# backup.sh — бэкап БД Gabbro на VPS (cron: 5 2 * * * в DEPLOY.md).
# Снимает pg_dump (custom) в /opt/gabbro/backups, хранит 7 последних копий.
set -euo pipefail
APP_DIR="${APP_DIR:-/opt/gabbro}"
STAMP=$(date +%Y%m%d-%H%M%S)
OUT="$APP_DIR/backups/gabbro-$STAMP.dump"
cd "$APP_DIR"
docker compose -f docker-compose.prod.yml exec -T postgres pg_dump -U gabbro -d gabbro --format=custom > "$OUT"
# retention: 7 дней
find "$APP_DIR/backups" -name 'gabbro-*.dump' -mtime +7 -delete
echo "backup: $OUT ($(du -h "$OUT" | cut -f1))"