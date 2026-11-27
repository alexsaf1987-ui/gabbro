# DEPLOY.md — плейбук деплоя Gabbro (TASK-103/104/121/122; D-049: применим к любому хосту)

Цель: воспроизводимый деплой **Gabbro** на VPS `proxsmax` (192.168.100.170, Debian 13, 1 ядро / 1 GB RAM / 10 GB диск).
Прод = **3 контейнера** (TASK-121, D-022): `postgres:17-alpine` + `gabbro-prod-backend` (Go со встроенной статикой frontend, D-002) + `nginx` (reverse proxy: TLS-терминация, limit_req/limit_conn, client_max_body_size).
Наружу смотрят только порты nginx (80/443); Go снаружи недоступен. Тяжёлые сборки и E2E — только локально (WSL), на VPS образ **переносится готовым** (`docker save | ssh docker load`).

## Требования

- Доступность VPS: `ping 192.168.100.170`, `ssh proxsmax` (root, ключ `~/.ssh/id_ed25519_proxsmax`).
- На dev-машине: Docker в WSL, Go 1.27, `openssl`, `scp`.
- Порт 22 VPS открыт, ~7.7 GB свободно на диске (перед деплоем при желании `docker system prune -f`).

## Быстрый старт (рекомендуется)

```bash
# в WSL2 (docker только там):
cd /mnt/c/Users/SummerMan/GABBRO
bash scripts/deploy/deploy.sh
```

Скрипт идемпотентен: повторный запуск = обновление (пересобирает образ локально, переносит, `up -d` с рестартом backend).
Скрипт сам копирует `docker/nginx.conf` и создаёт самоподписанный TLS-сертификат на VPS, если его ещё нет.
После первого деплоя админ-пароль — в `/root/gabbro-admin-password.txt` на VPS (chmod 600).

## Деплой на произвольный хост (внешний демо-стенд, D-049)

`deploy.sh` не привязан к `proxsmax`: хост и его параметры берутся из переменных окружения. Значения по умолчанию — прод `192.168.100.170`, поэтому прежнее поведение не меняется.

| Переменная | Смысл | По умолчанию |
|---|---|---|
| `DEPLOY_HOST` | ssh-хост/алиас | `proxsmax` |
| `DEPLOY_HOST_NAME` | имя/IP для сертификата, User-Agent Nominatim и смоука | `192.168.100.170` |
| `DEPLOY_CERT_SAN_EXTRA` | доп. SAN самоподписанного сертификата (напр. `DNS:1.2.3.4.sslip.io`) | — |
| `DEPLOY_TLS_INSECURE` | `1` — смоук с `-k` (самоподписанный), `0` — доверенный сертификат | `1` |
| `DEPLOY_SMOKE_URL` | база внешних проверок | `https://$DEPLOY_HOST_NAME` |
| `DEPLOY_NOMINATIM_UA` | User-Agent для Nominatim — сервис требует контакт и блокирует запросы с чужим (D-006) | `gabbro-delivery/1.0 (+https://$DEPLOY_HOST_NAME)` |
| `VITE_YM_COUNTER_ID` | ID счётчика Яндекс.Метрики (build-arg, D-048) | пусто — аналитика выключена |
| `VITE_DEMO_PROFILE` | демо-профиль сборки (build-arg, D-050): `moscow` = демо-вид «Москва» | пусто — обычный сайт (BY) |
| `VITE_SETTLEMENTS_URL` | URL справочника адресов в сборке (D-050) | пусто — `/data/settlements-by.json` |
| `SEED_SETTINGS_OVERRIDES` | JSON-объект «ключ настроек → значение» для сида (D-050/TASK-261); значения — только в `.env` хоста | пусто — прежнее поведение сида |
| `SEED_TARIFF_OVERRIDES` | JSON-объект «имя тарифа доставки → изменяемые поля» для сида (D-053/TASK-271: `max_weight_kg`/`base_rate_minor`/`per_km_rate_minor`/`is_active`), `UPDATE` по имени; значения — только в `.env` хоста | пусто — прежнее поведение сида |
| `DEPLOY_DRY_RUN` | `1` — показать разрешённые параметры и выйти, ничего не выполняя | `0` |

Проверить параметры без действий (работает и без доступа к хосту):

```bash
DEPLOY_DRY_RUN=1 DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 bash scripts/deploy/deploy.sh
```

Деплой демо-стенда с включённой аналитикой:

```bash
DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 \
  DEPLOY_TLS_INSECURE=0 VITE_YM_COUNTER_ID=<ID> bash scripts/deploy/deploy.sh
```

### Демо-профиль «Москва» (D-050, TASK-263)

Временная локализация **только демо-стенда** (прод `proxsmax` эти переменные не задаёт): сборка с `VITE_DEMO_PROFILE=moscow` показывает «₽», тексты Москвы/МО, баннер «тестовый сайт» и `noindex`; контакты/склад берутся из настроек демо-БД, которые сид получает через `SEED_SETTINGS_OVERRIDES`; ставки доставки — из `SEED_TARIFF_OVERRIDES` (российские значения, D-053). Значения — в `.env`/окружении демо-хоста, в репозиторий не коммитятся (§35).

```bash
DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 \
  VITE_YM_COUNTER_ID=<ID> \
  VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json \
  SEED_SETTINGS_OVERRIDES='{"contact_phone":"+7 (495) 000-00-00","contact_email":"info@example.ru","contact_address":"г. Москва, ул. Примерная, 1","warehouse_lat":55.7558,"warehouse_lon":37.6173,"warehouse_address":"г. Москва, ул. Примерная, 1"}' \
  SEED_TARIFF_OVERRIDES='{"До 1.5 т":{"base_rate_minor":500000,"per_km_rate_minor":5000},"До 5 т":{"base_rate_minor":1000000,"per_km_rate_minor":7000},"До 20 т":{"base_rate_minor":2500000,"per_km_rate_minor":11000}}' \
  bash scripts/deploy/deploy.sh
```

Откат (D-050): тот же выпуск **без** `VITE_DEMO_PROFILE` (и без `SEED_SETTINGS_OVERRIDES`) возвращает обычный BY-вид — BY-варианты контента остаются дефолтом в коде. Настройки демо-БД при этом не откатываются (стенд временный, D-049), для возврата BY-контактов их можно поменять в админке демо.

Геокодинг демо (TASK-265): в `.env` демо-хоста должно быть `NOMINATIM_COUNTRY_CODES=ru` — иначе серверный поиск адреса остаётся по Беларуси (D-032) и московские адреса не находятся. Переменная читается backend при старте (контейнер перезапускается шагом 8 деплоя):

```bash
ssh gabbro-demo "grep -q '^NOMINATIM_COUNTRY_CODES=' /opt/gabbro/.env || echo 'NOMINATIM_COUNTRY_CODES=ru' >> /opt/gabbro/.env"
```

### fail2ban (D-051, TASK-264)

На демо VPS и `proxsmax` sshd-джейл ставится идемпотентно:

```bash
ssh gabbro-demo 'bash -s' < scripts/ops/install-fail2ban.sh
ssh proxsmax   'bash -s' < scripts/ops/install-fail2ban.sh
ssh proxsmax   'bash -s -- --check' < scripts/ops/install-fail2ban.sh
```

Параметры — `bantime=1h`, `findtime=10m`, `maxretry=5`; конфиг `/etc/fail2ban/jail.d/gabbro-sshd.local`, автозапуск включён. Подробности и границы — `docs/SECURITY.md` («fail2ban»).

На чистом сервере скрипт сам ставит Docker CE + compose plugin и `cron` (шаг 1, идемпотентно — на сервере с Docker/cron эти части шага пропускаются) и log-ротацию `10m×3`, создаёт правила ufw `22/80/443`, самоподписанный сертификат (существующий не перезаписывает), `.env` со свежими секретами, поднимает 3 контейнера, применяет миграции и seed, выполняет смоук и ставит cron-бэкап. Смоук не прерывает деплой: недоступный снаружи адрес — предупреждение, а не отказ. Так же ведёт себя шаг cron-бэкапа: если `crontab` на сервере всё-таки недоступен, печатается предупреждение (бэкапы не настроены), но деплой не считается упавшим — стек к этому моменту уже поднят (TASK-253).

### TLS для внешнего стенда без домена (Let's Encrypt)

Let's Encrypt не выдаёт сертификат на голый IP (D-022), поэтому для демо используется бесплатное публичное имя `<ip>.sslip.io`, резолвящееся в тот же IP (проверено 2026-09-20):

```bash
HOST=gabbro-demo; IP=45.144.179.134
ssh $HOST "docker compose -f /opt/gabbro/docker-compose.prod.yml stop nginx"
ssh $HOST "apt-get install -y certbot && certbot certonly --standalone --non-interactive \
  --agree-tos --register-unsafely-without-email --preferred-challenges http -d $IP.sslip.io"
ssh $HOST "install -m 644 /etc/letsencrypt/live/$IP.sslip.io/fullchain.pem /opt/gabbro/certs/fullchain.pem && \
  install -m 600 /etc/letsencrypt/live/$IP.sslip.io/privkey.pem /opt/gabbro/certs/privkey.pem && \
  docker compose -f /opt/gabbro/docker-compose.prod.yml start nginx"
```

Порт 80 на время challenge должен быть свободен (поэтому nginx останавливается). Продление (`certbot renew`) требует того же — для временного стенда не автоматизируется; `deploy.sh` существующий сертификат не трогает.

## Шаги вручную (для понимания; скрипт делает то же самое)

### 1. Образ (строим локально)
```bash
docker compose -f docker-compose.prod.yml build
docker save gabbro-prod-backend:latest | ssh proxsmax 'docker load'
```

### 2. Файлы на VPS
```bash
ssh proxsmax 'mkdir -p /opt/gabbro/{migrations,backups,certs}'
scp docker-compose.prod.yml proxsmax:/opt/gabbro/
scp docker/nginx.conf proxsmax:/opt/gabbro/nginx.conf
scp migrations/*.sql proxsmax:/opt/gabbro/migrations/
scp scripts/deploy/backup.sh proxsmax:/opt/gabbro/backup.sh
```

### 2a. TLS-сертификат для nginx (самоподписанный, LAN; D-022)
```bash
ssh proxsmax "openssl req -x509 -nodes -newkey rsa:2048 -sha256 -days 3650 \
  -keyout /opt/gabbro/certs/privkey.pem -out /opt/gabbro/certs/fullchain.pem \
  -subj '/CN=192.168.100.170' \
  -addext 'subjectAltName=IP:192.168.100.170,IP:127.0.0.1,DNS:localhost' && \
  chmod 600 /opt/gabbro/certs/privkey.pem && chmod 644 /opt/gabbro/certs/fullchain.pem"
```
Закрытый ключ — только на VPS (в git не попадает). Self-signed: браузер покажет предупреждение — это ожидаемо для IP без домена; Let's Encrypt для IP не выдаётся.
Продление (сертификат на 10 лет — почти не требуется): повторить команду и `docker restart gabbro-prod-nginx-1`.

### 3. Firewall (SSH остаётся открытым!)
```bash
ssh proxsmax 'apt-get update -qq && apt-get install -y -qq ufw && \
  ufw allow 22/tcp && ufw allow 80/tcp && ufw allow 443/tcp && ufw --force enable && ufw status'
```
Примечание: публикацию портов 80/443 делает Docker (DOCKER-цепь), ufw защищает host-сервисы и SSH.

### 4. `.env` с секретами (генерация, chmod 600)
```bash
openssl rand -hex 24   # POSTGRES_PASSWORD
openssl rand -hex 32   # SESSION_SECRET
openssl rand -base64 18 | tr '/+' '_-'   # ADMIN_INITIAL_PASSWORD
# заполнить /opt/gabbro/.env по аналогии с .env.example + APP_ENV=production, UPLOADS_DIR=/app/uploads,
# NOMINATIM_USER_AGENT=gabbro-delivery/1.0 (+https://192.168.100.170)
ssh proxsmax 'chmod 600 /opt/gabbro/.env'
```

### 5. Запуск
```bash
# TASK-112: выровнять владельца тома uploads ДО старта backend (backend — uid 10001(app),
# а Docker создаёт том от root → запись в /app/uploads падала бы с permission denied):
ssh proxsmax 'docker volume create gabbro-prod_uploads >/dev/null && \
  docker run --rm --user root --entrypoint chown -v gabbro-prod_uploads:/app/uploads \
  gabbro-prod-backend:latest -R 10001:10001 /app/uploads'
ssh proxsmax 'cd /opt/gabbro && docker compose -f docker-compose.prod.yml up -d'
ssh proxsmax 'docker compose -f /opt/gabbro/docker-compose.prod.yml exec -T postgres pg_isready -U gabbro -d gabbro'
```

### 6. Миграции и seed (через SSH-туннель к loopback-порту postgres)
```bash
ssh -N -f -L 15433:127.0.0.1:5432 proxsmax
cd backend
DATABASE_URL='postgres://gabbro:<POSTGRES_PASSWORD>@localhost:15433/gabbro?sslmode=disable' go run ./cmd/migrate up
ADMIN_INITIAL_PASSWORD='<ADMIN_PASSWORD>' DATABASE_URL='...' go run ./cmd/seed
# выйти из туннеля: ssh -O exit proxsmax
```

### 7. Проверки
```bash
ssh proxsmax 'curl -sfk https://localhost/api/health'          # {"status":"ok"} через nginx
curl -sfk https://192.168.100.170/api/health                    # с любой машины сети
curl -s -o /dev/null -w '%{http_code}\n' http://192.168.100.170/    # 308 (редирект на https)
curl -s -o /dev/null -w '%{http_code}\n' -k https://192.168.100.170/        # 200 (SPA)
curl -s -o /dev/null -w '%{http_code}\n' -k https://192.168.100.170/admin
curl -s -k https://192.168.100.170/api/products | head -c 200
# лимиты: быстрый флуд с одного IP → 429 (rate limit), большие тела → 413
```

### 8. Бэкап-крон
```bash
ssh proxsmax 'chmod +x /opt/gabbro/backup.sh && \
  (crontab -l 2>/dev/null | grep -v gabbro/backup.sh; echo "5 2 * * * /opt/gabbro/backup.sh >> /opt/gabbro/backups/backup.log 2>&1") | crontab -'
ssh proxsmax '/opt/gabbro/backup.sh'   # первый прогон сразу
```
Бэкапы: `/opt/gabbro/backups/gabbro-<дата-время>.dump` (pg_dump custom), retention 7 дней.

## nginx: лимиты, TLS, X-Forwarded (TASK-121, D-022)

Конфиг — `docker/nginx.conf` (на VPS — `/opt/gabbro/nginx.conf`), монтируется в контейнер read-only. Что настроено:

| Настройка | Значение | Зачем |
|---|---|---|
| HTTP → HTTPS | `308` на `https://$host$request_uri` | 308 сохраняет метод/тело (POST API) |
| TLS | самоподписанный (RSA-2048, 10 лет, SAN IP), TLS 1.2/1.3 | LAN без домена; HSTS сознательно НЕ включён |
| `limit_req` | 20 r/s + burst 60 nodelay, 429 | прикладной флуд с одного IP |
| `limit_conn` | 40 соединений на IP, 429 | защита от исчерпания соединений |
| `client_max_body_size` | 12m | загрузки товаров 10 MiB / отзывов 5 MiB + запас (§32) |
| `proxy_set_header X-Forwarded-Proto` | `$scheme` | Go ставит `Secure` на cookie админки (D-010) |
| upstream keepalive | 32 соединения | без него nginx открывал бы новый TCP к Go на каждый запрос |

Проверка Secure-cookie после смены схемы:
```bash
ssh proxsmax 'PW=$(cat /root/gabbro-admin-password.txt); curl -sk -D - -o /dev/null -X POST https://192.168.100.170/api/admin/login \
  -H "Content-Type: application/json" -H "Origin: https://192.168.100.170" \
  -d "{\"username\":\"admin\",\"password\":\"$PW\"}" | grep -i set-cookie'
# ожидается: admin_session=...; HttpOnly; Secure; SameSite=Lax
```
Важно: `Origin` обязателен (CSRF, D-017) и должен совпадать с `Host`; через `https://localhost` будет 403 — это не ошибка nginx.

## Обновление (новый релиз)

```bash
bash scripts/deploy/deploy.sh   # пересборка → docker load → up -d (backend пересоздаётся, БД/nginx не трогаются)
```
Пользовательские данные (БД, uploads) — в именованных томах; сертификаты — в `/opt/gabbro/certs` — переживают пересоздание контейнеров.

## Резервное копирование и восстановление

```bash
# бэкап (вручную)
ssh proxsmax 'cd /opt/gabbro && docker compose -f docker-compose.prod.yml exec -T postgres pg_dump -U gabbro -d gabbro --format=custom > /opt/gabbro/backups/manual.dump'

# восстановление НА VPS (из файла на VPS)
ssh proxsmax 'cd /opt/gabbro && docker compose -f docker-compose.prod.yml exec -T postgres pg_restore -U gabbro -d gabbro --clean --if-exists < /opt/gabbro/backups/gabbro-<дата>.dump'
# проверка
ssh proxsmax 'cd /opt/gabbro && docker compose -f docker-compose.prod.yml exec -T postgres psql -U gabbro -d gabbro -tAc "select count(*) from products"'
```
Полный цикл dump→разрушение→restore проверен на dev-БД (TASK-102).

## Откат

1. Старый образ: держите предыдущий `docker save` (или пересоберите из git-тега) и выполните `docker load` + `up -d`.
2. Откат на схему без nginx (до TASK-121): в `docker-compose.prod.yml` вернуть `ports: ["80:8080"]` у backend, удалить сервис nginx; либо остановить nginx и поднять временный `socat` (`docker run -d --rm --network gabbro-prod_default -p 80:8080 alpine/socat tcp-listen:8080,fork,reuseaddr tcp:backend:8080`). После отката Secure-cookie отключится автоматически (D-010) — админка останется работоспособной по HTTP.
3. Данные не страдают (тома). Для отката схемы БД: `go run ./cmd/migrate down` через туннель (шаг 6) до нужной версии.

## Диагностика

| Симптом | Действие |
|---|---|
| `SESSION_SECRET` ошибка при старте | в `/opt/gabbro/.env` нет/пустой SESSION_SECRET — сгенерировать и `up -d` |
| Нет статики/404 на `/` | проверить `STATIC_DIR=/app/public`, `docker compose ps` |
| 502 Bad Gateway | backend не поднялся: `docker logs gabbro-prod-backend-1`, `docker compose ps` |
| Массовые 429 | сработал limit_req/limit_conn: смотреть `docker logs gabbro-prod-nginx-1` (excess by zone), при ложных срабатываниях поднять rate/burst в `/opt/gabbro/nginx.conf` + `docker restart gabbro-prod-nginx-1` |
| 500 на загрузке фото/изображения, в логах `filestore mkdir ... permission denied` | TASK-112: том `uploads` принадлежит root, backend — uid 10001. Выровнять владельца (идемпотентно; делает `deploy.sh` перед `up -d`): `ssh proxsmax "docker run --rm --user root --entrypoint chown -v gabbro-prod_uploads:/app/uploads gabbro-prod-backend:latest -R 10001:10001 /app/uploads"`, затем `docker restart gabbro-prod-backend-1`. Проверка: `docker exec gabbro-prod-backend-1 ls -la /app/uploads` → владелец `10001:10001` |
| Предупреждение сертификата в браузере | ожидаемо (self-signed, D-022); принять исключение или подложить доверенный сертификат в `/opt/gabbro/certs` и рестарт nginx |
| nginx не стартует (`nginx: configuration file ... test failed`) | `docker exec gabbro-prod-nginx-1 nginx -t`, сверить `/opt/gabbro/nginx.conf` с `docker/nginx.conf` |
| Не хватает RAM на сборку | сборка всегда локальная (D-002); на VPS только `docker load` |
| Порт 80 занят | `ss -tlnp` на VPS; не конфликтует с aviparts (другой хост/контейнеры) |

## Статус прод-окружения (факт, TASK-104/121/122)

- Стек: 3 контейнера `gabbro-prod-*`, `restart: always`, mem_limit (320m postgres / 448m backend / **512m nginx**) + ulimits nofile 65535 (потолки найдены нагрузкой: OOM-киллы при 1000+ conns, EMFILE при ~1024 FD), log-rotacja 10m×3.
- HTTPS: https://192.168.100.170 (самоподписанный сертификат, срок 10 лет), HTTP 80 → 308; наружу открыты только nginx (80/443).
- Лимиты: 20 r/s + burst 60, 40 соединений/IP, тело ≤ 12 MiB (проверено: 429).
- ufw: active, 22/80/443. Секреты: `/opt/gabbro/.env` (600), админ — `/root/gabbro-admin-password.txt` (600), TLS-ключ — `/opt/gabbro/certs/privkey.pem` (600).
- Бэкапы: cron 02:05 ежедневно, retention 7 дней, первый прогон выполнен.
- URL: https://192.168.100.170 (предупреждение самоподписанного сертификата — ожидаемо)

## Preflight (D-027)

`scripts/deploy/deploy.sh` перед деплоем проверяет:
- рабочее дерево **чистое** (иначе `DEPLOY_ALLOW_DIRTY=1`);
- текущая ветка — **`master`** (иначе `DEPLOY_ALLOW_BRANCH=1`);
- проходят `docs-check`, `plan-check`, `security-check`, `fmt-check` (`make`).

Коммиты дополнительно защищены git-хуками (`scripts/hooks`, установка `make hooks`): прямой коммит в `master`, `.env`, несоответствие документов и нетрассируемые сообщения блокируются.
- наличие **verify-stamp**: `make verify` пишет метку на текущий `HEAD`; деплой без совпадающей метки запрещён (обход `DEPLOY_SKIP_VERIFY_STAMP=1`).
