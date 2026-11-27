#!/usr/bin/env bash
# sqlmap.sh — динамическая read-only проверка SQL-инъекций (TASK-293, D-056).
#
# Динамическое подтверждение статического аудита D-051/TASK-264 (pgx-параметризация):
# безопасный профиль `sqlmap --batch --risk=1 --level=1` по публичным GET-параметрам
# и форме логина администратора. Только чтение — никаких разрушительных/записывающих опций
# (`--os-shell`, `--file-read/write`, `--dump`, `--sql-query`, `--os-*` и т.п. не используются).
#
# Проверяются входные точки (кандидаты из docs/API.md §5/§6):
#   1) GET  /api/reviews?page=&per_page=        — пагинация (БД: limit/offset) — полный профиль;
#   2) GET  /api/products/{id}                  — путь id (БД: WHERE id = $1) — полный профиль;
#   3) GET  /api/delivery/geocode?q=            — внешний Nominatim (не БД) — профиль `--smart`
#                                                 из-за rate limit 60/час/IP (§8);
#   4) GET  /api/delivery/reverse?lat=&lon=     — внешний Nominatim (не БД) — профиль `--smart`
#                                                 из-за rate limit 60/час/IP (§8);
#   5) POST /api/admin/login {username,password} — проверка учётных данных (bcrypt; username → SQL)
#                                                 — профиль `--smart` из-за rate limit 10/15мин/IP.
# Публичные endpoints без параметров (`/api/products`, `/api/settings/public`, `/api/health`)
# входных точек не имеют и sqlmap-прогону не подлежат (покрыты статическим аудитом D-051).
#
# Не входит в `make verify` (нужны сеть и внешний инструмент): `make sqlmap` (D-056 решение 2).
# Только свой стенд! Сканирование чужих хостов запрещено (D-056 решение 3).
# Цель по умолчанию — прод `https://192.168.100.170` (docs/DEPLOY.md); переопределение
# `SQLMAP_TARGET` (или общий `DAST_TARGET`).
#
# Read-only guard: при `SQLMAP_GUARD_SSH=<ssh-хост>` число `orders`/`reviews` сверяется до/после
# (любое изменение — FAIL). Опциональный `SQLMAP_XFF` (по умолчанию TEST-NET-3) подставляется как
# `X-Forwarded-For` для изоляции счётчика rate limit от реальных посетителей стенда; заголовок
# не меняет данные. `SQLMAP_PORT` — порт SSH-guard (по умолчанию пусто).
#
# Переменные (все необязательные):
#   SQLMAP_TARGET     цель (дефолт DAST_TARGET или https://192.168.100.170)
#   SQLMAP_XFF        значение X-Forwarded-For (дефолт — уникальный TEST-NET-3/IP RFC 5737 на
#                     прогон: изолирует счётчик app-rate-limit стенда от реальных клиентов и делает
#                     повторный `make sqlmap` успешным; пусто — не подставлять)
#   SQLMAP_DELAY      пауза между запросами, сек (дефолт 0.3 — под limit_req nginx 20r/s)
#   SQLMAP_TIMEOUT    таймаут соединения, сек (дефолт 15)
#   SQLMAP_GUARD_SSH  ssh-хост своего прода для read-only сверки orders/reviews (дефолт пусто)
#
# Отчёты: tmp/security/sqlmap/ (gitignored): <name>.log, sqlmap-summary.txt.
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

# Инструменты могут лежать вне дефолтного PATH.
for d in "$HOME/.local/bin" /usr/local/bin; do
  case ":$PATH:" in
    *":$d:"*) ;;
    *) [ -d "$d" ] && PATH="$PATH:$d" ;;
  esac
done
export PATH

REPORT_DIR="${SQLMAP_REPORT_DIR:-${SECURITY_AUDIT_REPORT_DIR:-tmp/security}}"
mkdir -p "$REPORT_DIR"
REPORT_DIR_ABS="$(cd "$REPORT_DIR" && pwd)"
SQLMAP_DIR="$REPORT_DIR_ABS/sqlmap"
mkdir -p "$SQLMAP_DIR"

DEFAULT_TARGET="https://192.168.100.170"
SQLMAP_TARGET="${SQLMAP_TARGET:-${DAST_TARGET:-}}"
[ -z "$SQLMAP_TARGET" ] && SQLMAP_TARGET="$DEFAULT_TARGET"
SQLMAP_XFF="${SQLMAP_XFF:-203.0.113.$(((RANDOM % 200) + 40))}"
SQLMAP_DELAY="${SQLMAP_DELAY:-0.3}"
SQLMAP_TIMEOUT="${SQLMAP_TIMEOUT:-15}"
SQLMAP_GUARD_SSH="${SQLMAP_GUARD_SSH:-}"

fail=0
vulnerable=0
RESULTS=""
ok() { printf 'sqlmap: OK — %s\n' "$*"; }
err() { printf 'sqlmap: FAIL — %s\n' "$*" >&2; fail=1; }
info() { printf 'sqlmap: %s\n' "$*"; }

# --- 0. Разбор цели ---------------------------------------------------------
case "$SQLMAP_TARGET" in
  http://*|https://*) ;;
  *)
    echo "sqlmap: FAIL — SQLMAP_TARGET должен начинаться с http:// или https:// (получено: $SQLMAP_TARGET)" >&2
    exit 2
    ;;
esac
rest="${SQLMAP_TARGET#*://}"
host_port="${rest%%/*}"
host="${host_port%%:*}"
if [ -z "$host" ]; then
  echo "sqlmap: FAIL — не удалось выделить хост из SQLMAP_TARGET=$SQLMAP_TARGET" >&2
  exit 2
fi
SQLMAP_TARGET="${SQLMAP_TARGET%/}"
info "цель: $SQLMAP_TARGET (хост: $host)"
info "профиль: --batch --risk=1 --level=1 (только чтение); XFF: ${SQLMAP_XFF:-<нет>}; delay: ${SQLMAP_DELAY}s"
info "отчёты: ${REPORT_DIR}/sqlmap/"

# --- 1. Инструмент ----------------------------------------------------------
if ! command -v sqlmap >/dev/null 2>&1; then
  err "sqlmap не найден (bash scripts/security/install-tools.sh или apt-get install sqlmap)"
  exit 1
fi
sqlmap_version="$(sqlmap --version 2>/dev/null | head -1)"
info "sqlmap: ${sqlmap_version:-unknown}"

# --- 2. Доступность цели ----------------------------------------------------
if command -v curl >/dev/null 2>&1; then
  if curl -ksS -o /dev/null --max-time 10 "$SQLMAP_TARGET/"; then
    ok "цель доступна (curl)"
  else
    err "цель недоступна: $SQLMAP_TARGET"
    exit 1
  fi
else
  info "curl не найден — предварительная проверка доступности пропущена"
fi

# --- 3. read-only guard: счётчики до прогона --------------------------------
guard_fingerprint() {
  ssh -o BatchMode=yes -o ConnectTimeout=8 "$SQLMAP_GUARD_SSH" \
    "docker exec gabbro-prod-postgres-1 psql -U gabbro -d gabbro -tAc \"SELECT (SELECT count(*) FROM orders) || '/' || (SELECT count(*) FROM reviews)\"" 2>/dev/null | tr -d '[:space:]'
}
guard_before=""
if [ -n "$SQLMAP_GUARD_SSH" ]; then
  guard_before="$(guard_fingerprint)"
  if [ -n "$guard_before" ]; then
    info "read-only guard ДО: orders/reviews = $guard_before"
  else
    info "read-only guard: не удалось прочитать счётчики (продолжаю, сверка будет пропущена)"
  fi
fi

# --- 4. Общие аргументы sqlmap ----------------------------------------------
# Базовый безопасный профиль: без техник, требующих записи; без записи данных.
common_args=(
  --batch
  --risk=1
  --level=1
  --threads=1
  --timeout="$SQLMAP_TIMEOUT"
  --retries=1
  --delay="$SQLMAP_DELAY"
  --output-dir="$SQLMAP_DIR/raw"
)

# build_headers [extra] — строка заголовков с XFF (при необходимости) и доп. строкой.
build_headers() {
  local extra="${1:-}"
  local h=""
  [ -n "$SQLMAP_XFF" ] && h="X-Forwarded-For: $SQLMAP_XFF"
  if [ -n "$extra" ]; then
    if [ -n "$h" ]; then h="$h"$'\n'"$extra"; else h="$extra"; fi
  fi
  printf '%s' "$h"
}

# run_sqlmap <name> <smart 0|1> [extra headers] -- <sqlmap args...>
# Результат: writes <name>.log; sets LAST_VERDICT (clean|vulnerable|error|limited).
run_sqlmap() {
  local name="$1"; shift
  local smart="$1"; shift
  local extra_headers="$1"; shift
  local log="$SQLMAP_DIR/$name.log"

  local args=("${common_args[@]}")
  [ "$smart" = "1" ] && args+=(--smart)
  local hdr
  hdr="$(build_headers "$extra_headers")"
  [ -n "$hdr" ] && args+=(--headers="$hdr")
  args+=("$@")

  info "sqlmap [$name]: $*"
  printf '# sqlmap %s\n# cmd: sqlmap %s\n\n' "$sqlmap_version" "${args[*]}" >"$log"
  sqlmap "${args[@]}" >>"$log" 2>&1
  local rc=$?

  LAST_VERDICT="clean"
  if grep -qE 'identified the following injection point|is vulnerable|^Parameter: ' "$log"; then
    LAST_VERDICT="vulnerable"
  elif grep -qE 'Too Many Requests|429 \(Too Many Requests\)' "$log"; then
    LAST_VERDICT="limited"
  elif [ "$rc" -ne 0 ] && ! grep -qE 'do not appear to be injectable|does not seem to be injectable|skipping .* parameter|not injectable' "$log"; then
    LAST_VERDICT="error"
  fi

  case "$LAST_VERDICT" in
    clean)      ok "[$name] инъекций не обнаружено" ;;
    limited)    err "[$name] прогон упёрся в rate limit (429) — результат неполный (см. $log)" ;;
    error)      err "[$name] ошибка sqlmap (rc=$rc, см. $log)" ;;
    vulnerable)
      vulnerable=1
      err "[$name] ОБНАРУЖЕНА SQL-инъекция — см. $log и docs/SECURITY.md (требуется бриф-дефект)"
      ;;
  esac
  RESULTS+="${name}=${LAST_VERDICT}"$'\n'
}

# --- 5. Точки проверки ------------------------------------------------------
# 5.1. Пагинация отзывов (БД) — полный профиль.
run_sqlmap "reviews-pagination" 0 "" \
  -u "$SQLMAP_TARGET/api/reviews?page=1&per_page=20"

# 5.2. Путь id товара (БД) — полный профиль; `*` — маркер точки инъекции sqlmap.
run_sqlmap "products-id-path" 0 "" \
  -u "$SQLMAP_TARGET/api/products/1*"

# 5.3. Геокодинг (внешний Nominatim, не БД) — `--smart` из-за rate limit 60/час/IP.
run_sqlmap "delivery-geocode" 1 "" \
  --ignore-code=400 \
  -u "$SQLMAP_TARGET/api/delivery/geocode?q=Minsk"

# 5.4. Обратный геокодинг (внешний Nominatim, не БД) — `--smart` из-за rate limit 60/час/IP.
run_sqlmap "delivery-reverse" 1 "" \
  --ignore-code=422 \
  -u "$SQLMAP_TARGET/api/delivery/reverse?lat=54.2279&lon=28.5050"

# 5.5. Форма логина админки (JSON POST; username → SQL, пароль — bcrypt) — `--smart` из-за
#      rate limit 10/15мин/IP; Origin обязателен (same-origin, API.md §6).
run_sqlmap "admin-login" 1 "Origin: $SQLMAP_TARGET" \
  --ignore-code=401 \
  -u "$SQLMAP_TARGET/api/admin/login" \
  --data='{"username":"admin","password":"redacted-for-public"}' \
  --method=POST

# --- 6. read-only guard: счётчики после прогона -----------------------------
guard_after=""
if [ -n "$SQLMAP_GUARD_SSH" ]; then
  guard_after="$(guard_fingerprint)"
  if [ -z "$guard_before" ] || [ -z "$guard_after" ]; then
    err "read-only guard — не удалось получить счётчики (SQLMAP_GUARD_SSH=$SQLMAP_GUARD_SSH)"
  elif [ "$guard_before" != "$guard_after" ]; then
    err "read-only guard — счётчики изменились: $guard_before → $guard_after (скан не read-only!)"
  else
    ok "read-only guard — orders/reviews без изменений ($guard_after)"
  fi
else
  info "read-only guard не задан (SQLMAP_GUARD_SSH пусто) — сверка данных пропущена"
fi

# --- 7. Сводка --------------------------------------------------------------
{
  echo "target=$SQLMAP_TARGET"
  echo "date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "sqlmap=$sqlmap_version"
  echo "profile=--batch --risk=1 --level=1"
  echo "guard_before=${guard_before:-n/a}"
  echo "guard_after=${guard_after:-n/a}"
  printf '%s' "$RESULTS"
} >"$SQLMAP_DIR/sqlmap-summary.txt"

if [ "$vulnerable" != 0 ]; then
  echo "sqlmap: FAIL — обнаружена SQL-инъекция (см. $SQLMAP_DIR/, требуется бриф-дефект)" >&2
  exit 1
fi
if [ "$fail" != 0 ]; then
  echo "sqlmap: FAIL — см. отчёты в ${REPORT_DIR}/sqlmap/" >&2
  exit 1
fi
echo "sqlmap: PASS — SQL-инъекций не обнаружено (профиль --risk=1 --level=1, read-only)"
