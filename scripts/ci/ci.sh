#!/usr/bin/env bash
# ci.sh — единый воспроизводимый CI-прогон: `make verify` → `make e2e` (TASK-294, D-056).
#
# Вызывается целью `make ci` и workflow `.github/workflows/ci.yml` (GitHub Actions).
# Локальный эквивалент — `make ci` в WSL (remote у репозитория пока нет).
#
# Правила:
#   - fail-fast: если verify провален, e2e не запускается;
#   - без ретраев: флейк e2e — это сигнал, а не повод перезапускать прогон молча;
#   - без секретов: скрипт и workflow не читают токены/пароли (тестовый пароль e2e не секрет);
#   - `make verify` в `ci` остаётся тем же детерминированным прогоном; `ci` НЕ входит в `verify`.
#
# Тайминги каждого шага и итог пишутся в tmp/ci/ci-summary.txt (gitignored).
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

REPORT_DIR="${CI_REPORT_DIR:-tmp/ci}"
SUMMARY="$REPORT_DIR/ci-summary.txt"
mkdir -p "$REPORT_DIR"
: > "$SUMMARY"

overall=PASS
total_start=$(date +%s)

# step <имя> <команда...>: запускает шаг, пишет PASS/FAIL и длительность; при FAIL прерывает прогон.
step() {
  local name="$1"; shift
  local start end secs status
  echo "ci: >>> $name ($*)"
  start=$(date +%s)
  "$@"
  status=$?
  end=$(date +%s)
  secs=$((end - start))
  if [ "$status" -eq 0 ]; then
    echo "$name PASS ${secs}s" >> "$SUMMARY"
    echo "ci: <<< $name PASS (${secs}s)"
  else
    echo "$name FAIL ${secs}s (exit $status)" >> "$SUMMARY"
    echo "ci: <<< $name FAIL (${secs}s, exit $status) — прогон остановлен"
    overall=FAIL
    finish
  fi
}

finish() {
  local total=$(( $(date +%s) - total_start ))
  echo "total ${overall} ${total}s" >> "$SUMMARY"
  echo "ci: итог $overall, общее время ${total}s (отчёт: $SUMMARY)"
  [ "$overall" = PASS ] && exit 0 || exit 1
}

step verify make verify
step e2e make e2e
finish
