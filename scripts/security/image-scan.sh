#!/usr/bin/env bash
# image-scan.sh — скан образов контейнеров (TASK-291, D-056).
#
# Сканирует trivy три образа прод-стека (docker-compose.prod.yml):
#   * postgres:17-alpine      (базовый);
#   * nginx:1.27-alpine       (базовый, reverse proxy);
#   * gabbro-prod-backend     (собранный прод-образ backend со статикой).
#
# Не входит в `make verify` (нужны сеть, Docker и trivy): `make image-scan`.
# Read-only по отношению к коду/контрактам/БД: только pull/build образов и скан.
#
# Порог (D-056 решение 6 — находки не глушатся): non-zero при CRITICAL/HIGH.
# Waiver — только явной записью и обоснованием в docs/SECURITY.md.
# Инструмент ставит scripts/security/install-tools.sh (trivy, версия фиксирована).
#
# Отчёты: tmp/security/ (gitignored).
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

# trivy может лежать вне дефолтного PATH (см. install-tools.sh).
for d in "$HOME/.local/bin" /usr/local/bin; do
  case ":$PATH:" in
    *":$d:"*) ;;
    *) [ -d "$d" ] && PATH="$PATH:$d" ;;
  esac
done
export PATH

REPORT_DIR="${SECURITY_AUDIT_REPORT_DIR:-tmp/security}"
mkdir -p "$REPORT_DIR"

# Имена/теги образов — из docker-compose.prod.yml (трогать их нельзя); переопределяемы env'ом.
POSTGRES_IMAGE="${IMAGE_SCAN_POSTGRES_IMAGE:-postgres:17-alpine}"
NGINX_IMAGE="${IMAGE_SCAN_NGINX_IMAGE:-nginx:1.27-alpine}"
BACKEND_IMAGE="${IMAGE_SCAN_BACKEND_IMAGE:-gabbro-prod-backend:latest}"
SEVERITY="${IMAGE_SCAN_SEVERITY:-CRITICAL,HIGH}"
FORCE_PULL="${IMAGE_SCAN_PULL:-0}"

fail=0
ok() { printf 'image-scan: OK — %s\n' "$*"; }
err() { printf 'image-scan: FAIL — %s\n' "$*" >&2; fail=1; }
info() { printf 'image-scan: %s\n' "$*"; }

# --- 0. trivy ---------------------------------------------------------------
if ! command -v trivy >/dev/null 2>&1; then
  echo "image-scan: FAIL — trivy не найден (bash scripts/security/install-tools.sh)" >&2
  exit 1
fi
TRIVY_VERSION="$(trivy --version 2>/dev/null | sed -n 's/^Version: *//p' | head -1)"
info "trivy: ${TRIVY_VERSION:-unknown}"

# --- 1. Docker --------------------------------------------------------------
if ! command -v docker >/dev/null 2>&1; then
  echo "image-scan: FAIL — docker не найден" >&2
  exit 1
fi
if ! docker info >/dev/null 2>&1; then
  echo "image-scan: FAIL — Docker-демон недоступен" >&2
  exit 1
fi

ensure_image() {
  local image="$1"
  if docker image inspect "$image" >/dev/null 2>&1 && [ "$FORCE_PULL" != "1" ]; then
    info "образ $image уже есть локально (образы баз обновляются через IMAGE_SCAN_PULL=1)"
    return 0
  fi
  info "скачиваю $image"
  docker pull "$image"
}

ensure_backend_image() {
  if docker image inspect "$BACKEND_IMAGE" >/dev/null 2>&1 && [ "$FORCE_PULL" != "1" ]; then
    info "образ $BACKEND_IMAGE уже есть локально"
    return 0
  fi
  info "собираю прод-образ backend ($BACKEND_IMAGE) через docker-compose.prod.yml"
  docker compose -f docker-compose.prod.yml build backend
}

# --- 2. Наличие/сборка образов ---------------------------------------------
ensure_image "$POSTGRES_IMAGE" || err "не удалось получить $POSTGRES_IMAGE"
ensure_image "$NGINX_IMAGE" || err "не удалось получить $NGINX_IMAGE"
ensure_backend_image || err "не удалось собрать $BACKEND_IMAGE"

scan_image() {
  local image="$1" slug="$2"
  local out="$REPORT_DIR/image-${slug}.txt"
  local json="$REPORT_DIR/image-${slug}.json"
  info "trivy image --severity $SEVERITY — $image"
  if trivy image --scanners vuln --severity "$SEVERITY" --exit-code 1 --no-progress \
      --format table -o "$out" "$image" >/dev/null 2>"$REPORT_DIR/image-${slug}.err"; then
    ok "$image — CRITICAL/HIGH не найдены"
  else
    err "$image — найдены CRITICAL/HIGH (отчёт: $out)"
  fi
  # JSON-отчёт — для разбора/архива (не является условием прохождения).
  trivy image --scanners vuln --severity "$SEVERITY" --no-progress \
    --format json -o "$json" "$image" >/dev/null 2>&1 || true
}

if [ "$fail" = 0 ]; then
  scan_image "$POSTGRES_IMAGE" "postgres"
  scan_image "$NGINX_IMAGE" "nginx"
  scan_image "$BACKEND_IMAGE" "backend"
fi

if [ "$fail" != 0 ]; then
  echo "image-scan: FAIL — см. отчёты в $REPORT_DIR/ (image-*.txt)" >&2
  exit 1
fi
echo "image-scan: PASS — postgres/nginx/backend: CRITICAL/HIGH не найдены"
