#!/usr/bin/env bash
# deploy.sh — полный деплой Gabbro (запускать В WSL, где есть docker).
# Следует docs/DEPLOY.md шаг за шагом; идемпотентен (повторный запуск безопасен).
# Обновление: достаточно повторно выполнить этот скрипт (image строится локально, D-002).
#
# Хост и его параметры задаются переменными окружения (D-049). Значения по умолчанию —
# прод proxsmax (192.168.100.170), поэтому прежнее поведение не меняется:
#   DEPLOY_HOST           ssh-хост/алиас (proxsmax)
#   DEPLOY_HOST_NAME      имя/IP для сертификата, User-Agent и смоука (192.168.100.170)
#   DEPLOY_CERT_SAN_EXTRA доп. SAN самоподписанного сертификата (напр. DNS:1.2.3.4.sslip.io)
#   DEPLOY_TLS_INSECURE   1 — смоук с -k (самоподписанный TLS), 0 — доверенный (Let's Encrypt)
#   DEPLOY_SMOKE_URL      база внешних смоук-проверок (по умолчанию https://$DEPLOY_HOST_NAME)
#   DEPLOY_NOMINATIM_UA   User-Agent для Nominatim — обязан содержать контакт (D-006), иначе
#                         сервис блокирует запросы геокодинга
#   VITE_YM_COUNTER_ID    ID счётчика Яндекс.Метрики (build-arg, D-048); ПУСТО = аналитика выключена
#   VITE_DEMO_PROFILE     демо-профиль сборки (build-arg, D-050): moscow = демо-вид «Москва»,
#                         ПУСТО = обычный сайт (BY); прод не задаёт
#   VITE_SETTLEMENTS_URL  URL справочника адресов в сборке (build-arg, D-050); пусто = BY-файл
#   SEED_SETTINGS_OVERRIDES  JSON-объект «ключ настроек → значение» для сида (D-050/TASK-261);
#                         пусто = прежнее поведение; значения — только в .env хоста, не в репо (§35)
#   SEED_TARIFF_OVERRIDES JSON-объект «имя тарифа доставки → изменяемые поля» для сида
#                         (D-053/TASK-271: base_rate_minor, per_km_rate_minor, max_weight_kg,
#                         is_active); пусто = прежнее поведение; значения — только в .env хоста (§35)
#   DEPLOY_DRY_RUN        1 — показать разрешённые параметры и выйти, ничего не делая
set -euo pipefail

cd "$(dirname "$0")/../.."

# --- параметры хоста (D-049) ---
HOST="${DEPLOY_HOST:-proxsmax}"
HOST_NAME="${DEPLOY_HOST_NAME:-192.168.100.170}"
CERT_SAN_EXTRA="${DEPLOY_CERT_SAN_EXTRA:-}"
TLS_INSECURE="${DEPLOY_TLS_INSECURE:-1}"
SMOKE_URL="${DEPLOY_SMOKE_URL:-https://$HOST_NAME}"
SMOKE_HTTP="${SMOKE_URL/#https:/http:}"
NOMINATIM_UA="${DEPLOY_NOMINATIM_UA:-gabbro-delivery/1.0 (+https://$HOST_NAME)}"
YM_ID="${VITE_YM_COUNTER_ID:-}"
DEMO_PROFILE="${VITE_DEMO_PROFILE:-}"
SETTLEMENTS_URL="${VITE_SETTLEMENTS_URL:-}"
SEED_OVERRIDES="${SEED_SETTINGS_OVERRIDES:-}"
TARIFF_OVERRIDES="${SEED_TARIFF_OVERRIDES:-}"

APP_DIR=/opt/gabbro
IMG=gabbro-prod-backend:latest
TUN_PORT=15433

# SAN: IP и DNS — разные типы записей, поэтому имя хоста проверяем, а не угадываем.
if printf '%s' "$HOST_NAME" | grep -qE '^[0-9]+(\.[0-9]+){3}$'; then
  CERT_SAN="IP:$HOST_NAME"
else
  CERT_SAN="DNS:$HOST_NAME"
fi
CERT_SAN="$CERT_SAN,IP:127.0.0.1,DNS:localhost"
if [ -n "$CERT_SAN_EXTRA" ]; then CERT_SAN="$CERT_SAN,$CERT_SAN_EXTRA"; fi

CURL_TLS=()
if [ "$TLS_INSECURE" = "1" ]; then CURL_TLS=(-k); fi

# Проверка параметров без действий: доступна и на грязном дереве, и без хоста.
if [ "${DEPLOY_DRY_RUN:-0}" = "1" ]; then
  echo "deploy: DRY RUN — действий не выполняем"
  echo "  хост                  = $HOST"
  echo "  имя хоста             = $HOST_NAME"
  echo "  сертификат (CN/SAN)   = $HOST_NAME / $CERT_SAN"
  echo "  NOMINATIM_USER_AGENT  = $NOMINATIM_UA"
  echo "  смоук                 = $SMOKE_URL (TLS: $([ "$TLS_INSECURE" = "1" ] && echo 'самоподписанный, -k' || echo 'доверенный'))"
  echo "  VITE_YM_COUNTER_ID    = ${YM_ID:-<пусто — аналитика выключена>}"
  echo "  VITE_DEMO_PROFILE     = ${DEMO_PROFILE:-<пусто — обычный сайт (BY)>}"
  echo "  VITE_SETTLEMENTS_URL  = ${SETTLEMENTS_URL:-<пусто — /data/settlements-by.json>}"
  echo "  SEED_SETTINGS_OVERRIDES = ${SEED_OVERRIDES:-<пусто — прежнее поведение сида>}"
  echo "  SEED_TARIFF_OVERRIDES   = ${TARIFF_OVERRIDES:-<пусто — прежнее поведение сида>}"
  exit 0
fi

# --- preflight (D-027): релиз только проверенного master с чистым деревом ---
if [ "${DEPLOY_ALLOW_DIRTY:-0}" != "1" ]; then
  if ! git diff --quiet || ! git diff --cached --quiet; then
    echo "deploy: FAIL — рабочее дерево грязное. Зафиксируйте или задайте DEPLOY_ALLOW_DIRTY=1" >&2
    exit 1
  fi
  branch=$(git rev-parse --abbrev-ref HEAD)
  if [ "$branch" != "master" ] && [ "${DEPLOY_ALLOW_BRANCH:-0}" != "1" ]; then
    echo "deploy: FAIL — деплой только с ветки master (сейчас '$branch'). Обход: DEPLOY_ALLOW_BRANCH=1" >&2
    exit 1
  fi
  echo "[preflight] проверки процесса: docs-check, plan-check, security-check, fmt-check"
  make docs-check plan-check security-check fmt-check

  # --- verify-stamp (D-027): деплоим только проверенный HEAD ---
  if [ "${DEPLOY_SKIP_VERIFY_STAMP:-0}" != "1" ]; then
    stamp_file="$(git rev-parse --git-dir)/gabbro-verify-ok"
    head=$(git rev-parse HEAD)
    if [ ! -f "$stamp_file" ] || [ "$(cat "$stamp_file")" != "$head" ]; then
      echo "deploy: FAIL — нет отметки успешного 'make verify' для HEAD ($head)." >&2
      echo "        Выполните 'make verify' (или задайте DEPLOY_SKIP_VERIFY_STAMP=1 для обхода)." >&2
      exit 1
    fi
    echo "[preflight] verify-stamp совпадает с HEAD: $head"
  fi
fi

echo "[1/11] подготовка $HOST: Docker + cron (идемпотентно)"
# Чистый сервер (D-049): Docker CE ставится официальным репозиторием, cron — из репозитория Debian
# (без него падает шаг 11/11 — бэкапы). Существующие установки и их /etc/docker/daemon.json не трогаются.
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" 'bash -s' <<'REMOTE'
set -euo pipefail
if command -v docker >/dev/null 2>&1; then
  echo "  docker уже установлен: $(docker --version)"
else
  export DEBIAN_FRONTEND=noninteractive
  . /etc/os-release
  install -m 0755 -d /etc/apt/keyrings
  curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
  chmod a+r /etc/apt/keyrings/docker.asc
  echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian ${VERSION_CODENAME} stable" \
    > /etc/apt/sources.list.d/docker.list
  apt-get update -qq
  apt-get install -y -qq --no-install-recommends \
    docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
  systemctl enable --now docker >/dev/null 2>&1
  echo "  установлено: $(docker --version) / $(docker compose version)"
fi
if [ ! -f /etc/docker/daemon.json ]; then
  mkdir -p /etc/docker
  cat > /etc/docker/daemon.json <<'JSON'
{
  "log-driver": "json-file",
  "log-opts": { "max-size": "10m", "max-file": "3" }
}
JSON
  systemctl restart docker
  echo "  log-ротация 10m×3 настроена (D-002: диск 10 GB)"
else
  echo "  /etc/docker/daemon.json уже есть — не трогаем"
fi
if command -v crontab >/dev/null 2>&1; then
  echo "  cron уже установлен"
else
  # TASK-253: на чистом Debian cloud-образе пакета cron нет — без него шаг 11/11 (бэкапы) падал.
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y -qq --no-install-recommends cron
  systemctl enable --now cron >/dev/null 2>&1 || true
  echo "  установлен cron (для шага 11: ежедневный бэкап БД)"
fi
REMOTE

echo "[2/11] сборка prod-образа (локально, тяжёлые билды — не на VPS, D-002)"
echo "  аналитика (D-048): ${YM_ID:-выключена (VITE_YM_COUNTER_ID пуст)}"
if [ -n "$DEMO_PROFILE" ]; then
  echo "  демо-профиль (D-050): $DEMO_PROFILE, справочник: ${SETTLEMENTS_URL:-/data/settlements-by.json}"
else
  echo "  демо-профиль (D-050): выключен (обычный сайт)"
fi
VITE_YM_COUNTER_ID="$YM_ID" VITE_DEMO_PROFILE="$DEMO_PROFILE" VITE_SETTLEMENTS_URL="$SETTLEMENTS_URL" \
  docker compose -f docker-compose.prod.yml build

echo "[3/11] перенос образа на $HOST (docker save|load)"
docker save "$IMG" | ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "docker load"

echo "[4/11] файлы: compose + nginx.conf + миграции + скрипты"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "mkdir -p $APP_DIR/migrations $APP_DIR/backups $APP_DIR/certs"
scp -q -o BatchMode=yes docker-compose.prod.yml "$HOST:$APP_DIR/docker-compose.prod.yml"
scp -q -o BatchMode=yes docker/nginx.conf "$HOST:$APP_DIR/nginx.conf"
scp -q -o BatchMode=yes migrations/*.sql "$HOST:$APP_DIR/migrations/"
scp -q -o BatchMode=yes scripts/deploy/backup.sh "$HOST:$APP_DIR/backup.sh"

# Сертификат TLS для nginx (TASK-121): самоподписанный, ключ только на VPS, 3650 дней.
# Если сертификат уже есть (в т.ч. выпущенный Let's Encrypt, D-049) — не трогаем.
echo "[5/11] TLS-сертификат ($HOST_NAME; существующий не перезаписывается)"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "if [ ! -f $APP_DIR/certs/fullchain.pem ]; then openssl req -x509 -nodes -newkey rsa:2048 -sha256 -days 3650 -keyout $APP_DIR/certs/privkey.pem -out $APP_DIR/certs/fullchain.pem -subj '/CN=$HOST_NAME' -addext 'subjectAltName=$CERT_SAN' && chmod 600 $APP_DIR/certs/privkey.pem && chmod 644 $APP_DIR/certs/fullchain.pem && echo '  сертификат создан'; else echo '  сертификат уже есть'; fi"

echo "[6/11] firewall (ufw: 22/80/443; SSH-сессия остаётся живой)"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" 'command -v ufw >/dev/null || (apt-get update -qq && apt-get install -y -qq ufw) ; ufw allow 22/tcp >/dev/null ; ufw allow 80/tcp >/dev/null ; ufw allow 443/tcp >/dev/null ; ufw --force enable >/dev/null ; ufw status | head -1'

echo "[7/11] .env (при первом деплое — новые секреты; при обновлении — сохраняется!)"
if ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "test -f $APP_DIR/.env"; then
  echo "  найден существующий .env — НЕ перезаписываю (обновление без смены секретов)"
  ADMIN_PASSWORD=$(ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" 'cat /root/gabbro-admin-password.txt' 2>/dev/null || true)
  POSTGRES_PASSWORD=$(ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "grep '^POSTGRES_PASSWORD=' $APP_DIR/.env | cut -d= -f2")
else
  POSTGRES_PASSWORD=$(openssl rand -hex 24)
  SESSION_SECRET=$(openssl rand -hex 32)
  ADMIN_PASSWORD=$(openssl rand -base64 18 | tr '/+' '_-')
  TMPENV=$(mktemp)
  cat > "$TMPENV" <<EOF
# Gabbro (.env создан deploy.sh $(date +%F) на $HOST_NAME; секреты только на VPS)
APP_ENV=production
SERVER_PORT=8080
UPLOADS_DIR=/app/uploads
POSTGRES_USER=gabbro
POSTGRES_PASSWORD=$POSTGRES_PASSWORD
POSTGRES_DB=gabbro
DATABASE_URL=postgres://gabbro:$POSTGRES_PASSWORD@postgres:5432/gabbro?sslmode=disable
ADMIN_INITIAL_PASSWORD=$ADMIN_PASSWORD
SESSION_SECRET=$SESSION_SECRET
OSRM_URL=https://router.project-osrm.org
NOMINATIM_URL=https://nominatim.openstreetmap.org
OSRM_TIMEOUT_SEC=5
NOMINATIM_TIMEOUT_SEC=5
NOMINATIM_USER_AGENT=$NOMINATIM_UA
WAREHOUSE_LAT=54.2279
WAREHOUSE_LON=28.5050
VITE_WAREHOUSE_LAT=54.2279
VITE_WAREHOUSE_LON=28.5050
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=
SMTP_FROM=
EOF
  scp -q -o BatchMode=yes "$TMPENV" "$HOST:$APP_DIR/.env"
  rm -f "$TMPENV"
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "chmod 600 $APP_DIR/.env && echo '$ADMIN_PASSWORD' > /root/gabbro-admin-password.txt && chmod 600 /root/gabbro-admin-password.txt"
fi

echo "[8/11] docker compose up -d (postgres → backend → nginx)"
# TASK-112: том uploads создаётся Docker'ом от root, а backend работает под uid 10001(app) —
# без выравнивания владельца mkdir /app/uploads/{products,reviews} падает с 'permission denied' (500).
# Шаг идемпотентен: повторный chown -R безопасен; выполняется ДО старта backend,
# чтобы первый же запрос на загрузку писал в том.
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "docker volume create gabbro-prod_uploads >/dev/null && docker run --rm --user root --entrypoint chown -v gabbro-prod_uploads:/app/uploads $IMG -R 10001:10001 /app/uploads"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "cd $APP_DIR && docker compose -f docker-compose.prod.yml up -d"
for i in $(seq 1 30); do
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "cd $APP_DIR && docker compose -f docker-compose.prod.yml exec -T postgres pg_isready -U gabbro -d gabbro" >/dev/null 2>&1 && break
  sleep 2
done

echo "[9/11] миграции + seed (локальный тулинг через SSH-туннель к 127.0.0.1:5432)"
ssh -o BatchMode=yes -o ConnectTimeout=10 -N -f -L "$TUN_PORT:127.0.0.1:5432" "$HOST" || true
TUNNEL_PID="$(pgrep -f "L $TUN_PORT:127.0.0.1:5432" | head -1 || true)"
trap 'ssh -O exit "$HOST" 2>/dev/null || true; [ -n "${TUNNEL_PID:-}" ] && kill "$TUNNEL_PID" 2>/dev/null || true' EXIT
sleep 1
export DATABASE_URL="postgres://gabbro:$POSTGRES_PASSWORD@localhost:$TUN_PORT/gabbro?sslmode=disable"
cd "$(dirname "$0")/../.."
(cd backend && go run ./cmd/migrate up)
# SEED_SETTINGS_OVERRIDES (D-050/TASK-261): демо-значения настроек поверх базового seed;
# SEED_TARIFF_OVERRIDES (D-053/TASK-271): демо-значения тарифов доставки по имени;
# пусто — прежнее поведение (ручные правки админки не перетираются).
(cd backend && ADMIN_INITIAL_PASSWORD="$ADMIN_PASSWORD" SEED_SETTINGS_OVERRIDES="$SEED_OVERRIDES" SEED_TARIFF_OVERRIDES="$TARIFF_OVERRIDES" go run ./cmd/seed)
echo "миграции: version=$(cd backend && go run ./cmd/migrate version 2>&1 | tail -1)"

# Смоук-проверки: недоступность внешнего адреса (закрытый порт, чужой DNS) — предупреждение,
# а не отказ: деплой к этому моменту уже выполнен, и шаг cron не должен теряться.
smoke_get() { # $1 — описание, $2 — URL, $3 — ожидаемый код
  local code
  code=$(curl -s -o /dev/null -w '%{http_code}' "${CURL_TLS[@]}" --max-time 15 "$2" 2>/dev/null || echo 000)
  if [ "$code" = "$3" ]; then
    echo "  OK             $1 → $code"
  else
    echo "  ПРЕДУПРЕЖДЕНИЕ $1 → $code (ожидался $3)"
  fi
}

echo "[10/11] смоук-проверки"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "cd $APP_DIR && docker compose -f docker-compose.prod.yml ps --format '{{.Name}} {{.Status}}'" \
  || echo "  ПРЕДУПРЕЖДЕНИЕ не удалось прочитать статус контейнеров"
ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "curl -sfk https://localhost/api/health" >/dev/null 2>&1 \
  && echo "  OK             health изнутри сервера (через nginx)" \
  || echo "  ПРЕДУПРЕЖДЕНИЕ health изнутри сервера не ответил"
echo "--- снаружи (dev-машина): $SMOKE_URL ---"
smoke_get "GET / (http, редирект)" "$SMOKE_HTTP/" 308
smoke_get "GET / (https)" "$SMOKE_URL/" 200
smoke_get "GET /api/health" "$SMOKE_URL/api/health" 200
smoke_get "GET /api/products" "$SMOKE_URL/api/products" 200
smoke_get "GET /admin" "$SMOKE_URL/admin" 200
smoke_get "GET /robots.txt" "$SMOKE_URL/robots.txt" 200

echo "[11/11] cron-бэкап (ежедневно 02:05, retention 7)"
# TASK-253: отсутствие crontab — предупреждение, а не падение: стек к этому моменту уже поднят
# и деплой считается выполненным, но об отсутствии бэкапов надо сказать громко.
if ! ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" 'command -v crontab >/dev/null 2>&1'; then
  echo "  ПРЕДУПРЕЖДЕНИЕ: crontab на $HOST недоступен — ежедневный бэкап НЕ настроен (нужен пакет cron)" >&2
else
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "chmod +x $APP_DIR/backup.sh && (crontab -l 2>/dev/null | grep -v 'gabbro/backup.sh' ; echo '5 2 * * * $APP_DIR/backup.sh >> $APP_DIR/backups/backup.log 2>&1') | crontab - && crontab -l | grep gabbro"
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$HOST" "$APP_DIR/backup.sh"
fi

echo
echo "ДЕПЛОЙ ЗАВЕРШЁН: $SMOKE_URL (http:// — редирект 308)"
if [ -n "$YM_ID" ]; then
  echo "Аналитика (D-048): счётчик $YM_ID"
else
  echo "Аналитика (D-048): выключена (VITE_YM_COUNTER_ID пуст)"
fi
if [ -n "$DEMO_PROFILE" ]; then
  echo "Демо-профиль (D-050): $DEMO_PROFILE (справочник: ${SETTLEMENTS_URL:-/data/settlements-by.json})"
else
  echo "Демо-профиль (D-050): выключен (обычный сайт)"
fi
echo "Админ-пароль сохранён на VPS: /root/gabbro-admin-password.txt"
