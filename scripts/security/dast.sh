#!/usr/bin/env bash
# dast.sh — динамический внешний аудит веб-приложения (DAST), read-only (TASK-292, D-056).
#
# Цели (D-056 решение 1):
#   1) OWASP ZAP baseline (Docker) — традиционный spider + пассивный анализ (только GET);
#   2) nmap -sV  — открытые порты и версии сервисов;
#   3) nikto      — типовые misconfiguration/находки web-сервера.
#
# Не входит в `make verify` (нужны сеть, Docker и внешние инструменты): `make dast`.
# Read-only (D-056 решение 3): без бизнес-мутаций — `POST /api/orders`, отзывов, admin-мутаций
# и без брутфорса. ZAP baseline не подставляет формы и не логинится; nmap — только детект версий;
# nikto — профиль `-Tuning 12b` (только GET/HEAD-проверки: interesting files, misconfiguration,
# software id) и `-Plugins "@@DEFAULT;-put_del_test"` (без PUT/DELETE-загрузки файлов).
# SQL-инъекции/аутентификация — отдельными проверками (sqlmap/ ZAP), не nikto.
# При `DAST_GUARD_SSH` счётчики заказов/отзывов сверяются до/после.
#
# Цель: DAST_TARGET (по умолчанию — свой прод `https://192.168.100.170`, docs/DEPLOY.md).
#   Переопределение: `DAST_TARGET=https://<host> make dast`.
# Только свой стенд! Сканирование чужих хостов запрещено (D-056 решение 3).
#
# Самоподписанный TLS: по умолчанию DAST_TLS_VERIFY=0 — сертификат принимается осознанно
# (проверка доступности `curl -k`; дефолтная цель — LAN с самоподписанным сертификатом;
# ZAP baseline сканирует его, `-I` не даёт «упасть» из-за предупреждений).
# `DAST_TLS_VERIFY=1` — строгая проверка сертификата (`curl` без `-k`); при самоподписанном
# стенде скрипт честно остановится с понятным сообщением, а не «упадёт» в середине скана.
#
# Отчёты: tmp/security/ (gitignored).
#
# Переменные (все необязательные):
#   DAST_TARGET        цель (дефолт https://192.168.100.170)
#   DAST_TLS_VERIFY    0|1 (дефолт 0 — игнорировать самоподписанный сертификат)
#   DAST_ZAP_IMAGE     образ ZAP (дефолт ghcr.io/zaproxy/zaproxy:stable)
#   DAST_ZAP_MINUTES   минуты spider ZAP (дефолт 2)
#   DAST_NMAP_PORTS    аргумент портов nmap (дефолт «--top-ports 1000»; пример «-p-»)
#   DAST_NIKTO_TUNING  tuning nikto (дефолт 12b — GET-only категории: файлы/misconfig/софт)
#   DAST_NIKTO_PLUGINS список плагинов nikto (дефолт «@@DEFAULT;-put_del_test» — без PUT/DELETE)
#   DAST_NIKTO_PAUSE   пауза nikto между пробами, сек (дефолт 0.1 — уважает limit_req nginx)
#   DAST_NIKTO_MAXTIME лимит времени nikto на хост, сек (дефолт 180)
#   DAST_GUARD_SSH     ssh-хост своего прода для read-only сверки orders/reviews (дефолт пусто)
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

REPORT_DIR="${DAST_REPORT_DIR:-${SECURITY_AUDIT_REPORT_DIR:-tmp/security}}"
mkdir -p "$REPORT_DIR"
REPORT_DIR_ABS="$(cd "$REPORT_DIR" && pwd)"

DEFAULT_TARGET="https://192.168.100.170"
DAST_TARGET="${DAST_TARGET:-}"
[ -z "$DAST_TARGET" ] && DAST_TARGET="$DEFAULT_TARGET"
DAST_TLS_VERIFY="${DAST_TLS_VERIFY:-0}"
DAST_ZAP_IMAGE="${DAST_ZAP_IMAGE:-ghcr.io/zaproxy/zaproxy:stable}"
DAST_ZAP_MINUTES="${DAST_ZAP_MINUTES:-2}"
DAST_NMAP_PORTS="${DAST_NMAP_PORTS:-}"
[ -z "$DAST_NMAP_PORTS" ] && DAST_NMAP_PORTS="--top-ports 1000"
DAST_NIKTO_TUNING="${DAST_NIKTO_TUNING:-12b}"
DAST_NIKTO_PLUGINS="${DAST_NIKTO_PLUGINS:-@@DEFAULT;-put_del_test}"
DAST_NIKTO_PAUSE="${DAST_NIKTO_PAUSE:-0.1}"
DAST_NIKTO_MAXTIME="${DAST_NIKTO_MAXTIME:-180}"
DAST_GUARD_SSH="${DAST_GUARD_SSH:-}"

fail=0
ok() { printf 'dast: OK — %s\n' "$*"; }
err() { printf 'dast: FAIL — %s\n' "$*" >&2; fail=1; }
info() { printf 'dast: %s\n' "$*"; }

# --- 0. Разбор цели ---------------------------------------------------------
case "$DAST_TARGET" in
  http://*|https://*) ;;
  *)
    echo "dast: FAIL — DAST_TARGET должен начинаться с http:// или https:// (получено: $DAST_TARGET)" >&2
    exit 2
    ;;
esac
scheme="${DAST_TARGET%%://*}"
rest="${DAST_TARGET#*://}"
host_port="${rest%%/*}"
host="${host_port%%:*}"
if [ -z "$host" ]; then
  echo "dast: FAIL — не удалось выделить хост из DAST_TARGET=$DAST_TARGET" >&2
  exit 2
fi
info "цель: $DAST_TARGET (хост: $host)"
info "TLS verify: $([ "$DAST_TLS_VERIFY" = "1" ] && echo "строгая" || echo "осознанно отключена (самоподписанный сертификат)")"
info "отчёты: $REPORT_DIR/"

# --- 1. Инструменты ---------------------------------------------------------
need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    err "$1 не найден (bash scripts/security/install-tools.sh или apt-get install $1)"
    return 1
  fi
  return 0
}
have_docker=1
command -v docker >/dev/null 2>&1 || { err "docker не найден (нужен для OWASP ZAP)"; have_docker=0; }
if [ "$have_docker" = 1 ] && ! docker info >/dev/null 2>&1; then
  err "Docker-демон недоступен"
  have_docker=0
fi
need nmap
need nikto
if [ "$fail" != 0 ]; then
  echo "dast: FAIL — нет обязательных инструментов; см. make security-tools" >&2
  exit 1
fi

# --- 1b. Доступность цели и осознанная обработка TLS -------------------------
if command -v curl >/dev/null 2>&1; then
  curl_args=(-sS -o /dev/null --max-time 10)
  if [ "$DAST_TLS_VERIFY" = "1" ]; then
    : # строгая проверка сертификата — без -k
  else
    curl_args+=(-k)
  fi
  if curl "${curl_args[@]}" "$DAST_TARGET"; then
    ok "цель доступна (curl)"
  elif [ "$DAST_TLS_VERIFY" = "1" ]; then
    err "цель недоступна/сертификат не подтверждён: $DAST_TARGET (для самоподписанного стенда: DAST_TLS_VERIFY=0)"
  else
    err "цель недоступна: $DAST_TARGET"
  fi
  if [ "$fail" != 0 ]; then
    echo "dast: FAIL — цель недоступна, сканирование не запущено" >&2
    exit 1
  fi
else
  info "curl не найден — предварительная проверка доступности пропущена"
fi

# --- 2. read-only guard: счётчики до скана (если задан DAST_GUARD_SSH) --------
guard_fingerprint() {
  ssh -o BatchMode=yes -o ConnectTimeout=8 "$DAST_GUARD_SSH" \
    "docker exec gabbro-prod-postgres-1 psql -U gabbro -d gabbro -tAc \"SELECT (SELECT count(*) FROM orders) || '/' || (SELECT count(*) FROM reviews)\"" 2>/dev/null | tr -d '[:space:]'
}
guard_before=""
if [ -n "$DAST_GUARD_SSH" ]; then
  guard_before="$(guard_fingerprint)"
  if [ -n "$guard_before" ]; then
    info "read-only guard ДО: orders/reviews = $guard_before"
  else
    info "read-only guard: не удалось прочитать счётчики (продолжаю, сверка будет пропущена)"
  fi
fi

# --- 3. OWASP ZAP baseline --------------------------------------------------
zap_dir="$REPORT_DIR_ABS/zap"
mkdir -p "$zap_dir"
zap_log="$REPORT_DIR_ABS/zap-baseline.log"
info "ZAP baseline: образ $DAST_ZAP_IMAGE, spider ${DAST_ZAP_MINUTES} мин"
if ! docker image inspect "$DAST_ZAP_IMAGE" >/dev/null 2>&1; then
  info "скачиваю образ $DAST_ZAP_IMAGE (один раз)"
fi
zap_args=(
  -t "$DAST_TARGET"
  -m "$DAST_ZAP_MINUTES"
  -I
  # Пути — относительные: zap-baseline.py пишет их в рабочий каталог образа /zap/wrk
  # (абсолютный /zap/wrk/... он склеивает повторно → /zap/wrk/zap/wrk/...).
  -r zap-report.html
  -J zap-report.json
  -w zap-report.md
  -x zap-report.xml
)
docker run --rm --network host -v "$zap_dir:/zap/wrk:rw" \
  "$DAST_ZAP_IMAGE" zap-baseline.py "${zap_args[@]}" >"$zap_log" 2>&1
zap_rc=$?
zap_summary="$(grep -E '^FAIL-NEW:' "$zap_log" | tail -1)"
zap_fail="$(printf '%s' "$zap_summary" | sed -n 's/.*FAIL-NEW: *\([0-9][0-9]*\).*/\1/p')"
zap_warn="$(printf '%s' "$zap_summary" | sed -n 's/.*WARN-NEW: *\([0-9][0-9]*\).*/\1/p')"
zap_fail="${zap_fail:-0}"
zap_warn="${zap_warn:-0}"
if grep -q 'failed to generate report' "$zap_log"; then
  err "ZAP baseline — ошибка генерации отчёта (лог: $zap_log)"
fi
if [ ! -s "$zap_dir/zap-report.json" ] || [ ! -s "$zap_dir/zap-report.html" ]; then
  err "ZAP baseline — отчёты не созданы (ожидались $zap_dir/zap-report.{html,json})"
elif [ -z "$zap_summary" ]; then
  err "ZAP baseline — не получена итоговая сводка (rc=$zap_rc, лог: $zap_log)"
elif [ "$zap_fail" -gt 0 ]; then
  err "ZAP baseline — FAIL-правил: $zap_fail (отчёт: $zap_dir/zap-report.html)"
else
  ok "ZAP baseline — FAIL-правил нет ($zap_summary)"
fi

# --- 4. nmap ----------------------------------------------------------------
nmap_out="$REPORT_DIR_ABS/nmap.txt"
nmap_xml="$REPORT_DIR_ABS/nmap.xml"
info "nmap -sV: $DAST_NMAP_PORTS $host"
# shellcheck disable=SC2086  # DAST_NMAP_PORTS — набор аргументов, splitting намеренный
if nmap -sV -Pn -T4 $DAST_NMAP_PORTS --open "$host" -oN "$nmap_out" -oX "$nmap_xml" \
    >/dev/null 2>"$REPORT_DIR_ABS/nmap.err"; then
  if [ ! -s "$nmap_out" ]; then
    err "nmap — отчёт пуст ($nmap_out)"
  else
    nmap_open="$(grep -c '/tcp *open' "$nmap_out" 2>/dev/null || echo 0)"
    ok "nmap — открытых портов: $nmap_open (отчёт: $nmap_out)"
  fi
else
  err "nmap — ошибка (см. $REPORT_DIR_ABS/nmap.err)"
fi

# --- 5. nikto ---------------------------------------------------------------
nikto_out="$REPORT_DIR_ABS/nikto.txt"
nikto_log="$REPORT_DIR_ABS/nikto.log"
rm -f "$nikto_out"  # nikto дописывает -output, а не перезаписывает
nikto_args=(
  -h "$host"
  -nointeractive -ask no
  -Pause "$DAST_NIKTO_PAUSE"
  -maxtime "$DAST_NIKTO_MAXTIME"
  -Tuning "$DAST_NIKTO_TUNING"
  -Plugins "$DAST_NIKTO_PLUGINS"
  -output "$nikto_out" -Format txt
)
[ "$scheme" = "https" ] && nikto_args+=(-ssl)
info "nikto: tuning=$DAST_NIKTO_TUNING, plugins=$DAST_NIKTO_PLUGINS, pause=${DAST_NIKTO_PAUSE}s, maxtime=${DAST_NIKTO_MAXTIME}s"
if nikto "${nikto_args[@]}" >"$nikto_log" 2>&1; then
  if [ ! -s "$nikto_out" ]; then
    err "nikto — отчёт пуст ($nikto_out)"
  else
    nikto_items="$(grep -c '^+ ' "$nikto_out" 2>/dev/null || echo 0)"
    ok "nikto — записей: $nikto_items (отчёт: $nikto_out)"
  fi
else
  err "nikto — ошибка (лог: $nikto_log)"
fi

# --- 6. read-only guard: счётчики после скана --------------------------------
guard_after=""
if [ -n "$DAST_GUARD_SSH" ]; then
  guard_after="$(guard_fingerprint)"
  if [ -z "$guard_before" ] || [ -z "$guard_after" ]; then
    err "read-only guard — не удалось получить счётчики (DAST_GUARD_SSH=$DAST_GUARD_SSH)"
  elif [ "$guard_before" != "$guard_after" ]; then
    err "read-only guard — счётчики изменились: $guard_before → $guard_after (скан не read-only!)"
  else
    ok "read-only guard — orders/reviews без изменений ($guard_after)"
  fi
else
  info "read-only guard не задан (DAST_GUARD_SSH пусто) — сверка данных пропущена"
fi

# --- 7. Сводка ----------------------------------------------------------------
{
  echo "target=$DAST_TARGET"
  echo "date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "zap=$zap_summary"
  echo "nmap_open=${nmap_open:-?}"
  echo "nikto_items=${nikto_items:-?}"
  echo "guard_before=${guard_before:-n/a}"
  echo "guard_after=${guard_after:-n/a}"
} >"$REPORT_DIR_ABS/dast-summary.txt"

if [ "$fail" != 0 ]; then
  echo "dast: FAIL — см. отчёты в $REPORT_DIR/ (zap/, nmap.txt, nikto.txt)" >&2
  exit 1
fi
echo "dast: PASS — ZAP baseline (FAIL 0, WARN $zap_warn), nmap (${nmap_open:-?} open), nikto (${nikto_items:-?} items)"
