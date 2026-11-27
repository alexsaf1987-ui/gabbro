#!/usr/bin/env bash
# E2E-стек (TASK-063, TEST_PLAN.md «локально в WSL, НЕ на VPS»):
# postgres → migrate → seed → заглушки OSRM/Nominatim → backend → vite → playwright test.
# Все фоновые процессы живут в рамках этого скрипта и убиваются в trap.
set -u

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

pkill -f "gabbro-e2e-server" 2>/dev/null || true
pkill -f "external-stubs.mjs" 2>/dev/null || true
fuser -k 5173/tcp 2>/dev/null || true
fuser -k 8080/tcp 2>/dev/null || true
sleep 1

cleanup() {
  kill "${VITE_PID:-}" "${SERVER_PID:-}" "${STUB_PID:-}" 2>/dev/null || true
  wait "${VITE_PID:-}" "${SERVER_PID:-}" "${STUB_PID:-}" 2>/dev/null || true
  fuser -k 5173/tcp 8080/tcp 5999/tcp 5998/tcp 2>/dev/null || true
}
trap cleanup EXIT

echo "[e2e] postgres"
docker compose up -d postgres > /dev/null
for i in $(seq 1 30); do
  docker compose exec -T postgres pg_isready -U gabbro -d gabbro > /dev/null 2>&1 && break
  sleep 1
done

echo "[e2e] migrate + seed"
make migrate-up > /dev/null
# Гарантия детерминированного login в админке (§6.1): админ из предыдущих прогонов
# мог быть создан с другим паролем (seed идемпотентен и не перезатирает его).
docker compose exec -T postgres psql -U gabbro -d gabbro -c "TRUNCATE admins CASCADE" > /dev/null
# ВАЖНО: передавать пароль make-аргументом, а не env-переменной — Makefile делает
# `-include .env`, и значение из .env перекрывает экспортированную переменную (найдено
# 2026-09-15, после заполнения .env: ADMIN_INITIAL_PASSWORD=… в .env ломала e2e-login).
make seed ADMIN_INITIAL_PASSWORD=e2e-password-123 > /dev/null

echo "[e2e] stubs OSRM/Nominatim"
node e2e/scripts/external-stubs.mjs > /tmp/gabbro-e2e-stubs.log 2>&1 &
STUB_PID=$!

echo "[e2e] backend"
cd backend
go build -o /tmp/gabbro-e2e-server ./cmd/server || exit 1
DATABASE_URL="postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable" \
SERVER_PORT=8080 \
OSRM_URL="http://127.0.0.1:5999" \
NOMINATIM_URL="http://127.0.0.1:5998" \
/tmp/gabbro-e2e-server > /tmp/gabbro-e2e-server.log 2>&1 &
SERVER_PID=$!
cd "$ROOT"

for i in $(seq 1 40); do
  curl -s --max-time 2 "http://localhost:8080/api/health" > /dev/null 2>&1 && break
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then echo "[e2e] backend died"; tail -10 /tmp/gabbro-e2e-server.log; exit 1; fi
  sleep 1
done

echo "[e2e] frontend (vite)"
# D-048/TASK-250: e2e проверяет, что счётчик Метрики грузится на публичных страницах
# и НЕ грузится в админке. Реальный счётчик в тестах не используется — только тестовый ID;
# запросы к mc.yandex.ru перехватываются в спеке, наружу ничего не уходит.
export VITE_YM_COUNTER_ID="${VITE_YM_COUNTER_ID:-99999999}"
cd frontend
npm run dev > /tmp/gabbro-e2e-vite.log 2>&1 &
VITE_PID=$!
cd "$ROOT"

for i in $(seq 1 60); do
  curl -s --max-time 2 "http://localhost:5173/" > /dev/null 2>&1 && break
  if ! kill -0 "$VITE_PID" 2>/dev/null; then echo "[e2e] vite died"; tail -10 /tmp/gabbro-e2e-vite.log; exit 1; fi
  sleep 1
done

echo "[e2e] playwright"
cd e2e
npm install --no-audit --no-fund > /dev/null 2>&1
npx playwright install chromium --no-shell > /dev/null 2>&1 || npx playwright install chromium > /dev/null
npx playwright test "$@"
STATUS=$?
cd "$ROOT"
exit $STATUS