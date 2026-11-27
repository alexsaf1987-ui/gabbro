# Gabbro — интернет-магазин плитки из габбро-диабаза

Production-проект: каталог → расчёт → корзина → доставка → заказ → админка (Go + React + PostgreSQL).
Деплой: http://192.168.100.170 (proxsmax, см. `docs/DEPLOY.md`).

## Статус
Этапы 0–10 закрыты: контракты, инфраструктура+БД, backend API (products/cart/delivery/orders/reviews/contact),
frontend (каталог, корзина, доставка, checkout, отзывы, публичные страницы), **админка**
(auth, товары+изображения, заказы, тарифы, настройки, модерация отзывов), SEO/адаптив,
финальный аудит §42 (docs/AUDIT.md), security review §27 (docs/SECURITY.md), деплой на proxsmax.

## Документация
- ТЗ: `gabbro_complete_spec_v3.md` (источник истины) · Контракты: `docs/API.md`, `docs/DATABASE.md` (заморожены)
- Архитектура: `docs/ARCHITECTURE.md` · Решения: `docs/DECISIONS.md` · План/реестр: `docs/DEVELOPMENT_PLAN.md`, `docs/TASKS.md`
- Окружение: `docs/ENVIRONMENT.md` · Аудит §42: `docs/AUDIT.md` · Безопасность §27: `docs/SECURITY.md` · Деплой: `docs/DEPLOY.md`
- Тест-план: `docs/TEST_PLAN.md` · История: `docs/CHANGELOG.md`

---

## 1. Требования к окружению

| Компонент | Версия (проверено) | Где |
|---|---|---|
| Windows 10/11 + WSL2 | Ubuntu 24.04 | все команды ниже — в WSL2 |
| Docker + Compose | 29.x / v5.x | в WSL2 (`docker`, `docker compose`) |
| Go | 1.27.1 | в WSL2 (`/usr/local/go/bin/go`, login-shell) |
| Node.js + npm | 24.x / 11.x | в WSL2 (для E2E и сборки) |
| PostgreSQL | 17.x (образ `postgres:17-alpine`) | контейнером, не системой |

Dev-машина этого проекта: Docker работает только внутри WSL2 (в Windows PATH нет) —
все команды запускайте через `wsl -d Ubuntu` (login-shell: `wsl -d Ubuntu -- bash -lc '…'`).

## 2. Установка

```bash
git clone <repo> gabbro && cd gabbro
# зависимости подтягиваются автоматически: Go-модули при сборке, npm при make frontend-check/e2e
cp .env.example .env   # затем заполнить .env (см. «Настройка .env»)
make up                # dev-стек: postgres + backend + frontend
```

## 3. Настройка `.env`

Скопируйте `.env.example` в `.env` и заполните обязательные поля (реальные секреты в git не попадают, §27):

| Переменная | Обязательна | Значение |
|---|---|---|
| `POSTGRES_PASSWORD` | да | пароль БД (≥ 12 символов) |
| `ADMIN_INITIAL_PASSWORD` | да | пароль администратора при первом seed (≥ 12 символов) |
| `SESSION_SECRET` | **да в production** | секрет сессий: `openssl rand -hex 32`; в dev не обязателен |
| `DATABASE_URL` | да | `postgres://gabbro:<пароль>@localhost:5433/gabbro?sslmode=disable` (dev) |
| `OSRM_URL`, `NOMINATIM_URL` | нет | URL внешних API (defaults: router.project-osrm.org, nominatim.openstreetmap.org) |
| `SMTP_*` | нет | почтовые уведомления (§18); без них — только лог |
| `WAREHOUSE_LAT/LON`, `VITE_WAREHOUSE_LAT/LON` | нет | точка А склада (правятся и в админке — настройки) |

## 4. Запуск development

```bash
make up        # postgres + backend + frontend (Vite dev)
# frontend: http://localhost:5173 · backend: http://localhost:8080/api/health
# админка: http://localhost:5173/admin (логин admin, пароль из ADMIN_INITIAL_PASSWORD)
make logs      # логи
make down      # остановить (тома БД сохраняются)
make help      # все цели
```

Dev-база на хосте — `localhost:5433` (внутри compose — `postgres:5432`).

## 5. Запуск Docker

```bash
make up       # dev: postgres + backend + frontend (3 контейнера)
make up-prod  # prod: postgres + backend со встроенной статикой frontend (2 контейнера, D-002)
make down-prod
```

Прод-вариант слушает порт 80 (на локальной машине может быть занят — поднимать на VPS, §«Деплой»).

## 6. Миграции

```bash
make migrate-up        # применить все миграции
make migrate-version   # текущая версия (ожидается version=1 dirty=false)
make migrate-down      # откатить последнюю
make migrate-down-all  # откатить все
```

## 7. Seed

```bash
ADMIN_INITIAL_PASSWORD='ваш_пароль' make seed   # идемпотентно; пароль ≥ 12 символов
# 4 товара (§11.2), 3 тарифа-заглушки, 8 настроек, admin (bcrypt cost 12, только если admins пуст)
```

## 8. Запуск тестов

```bash
make verify   # docs-check + security-check + gofmt + go vet + go test + npm ci + lint + typecheck + vitest + build + compose config
make backend-check    # go vet + go test (включая интеграционные против БД — поднимите postgres: make up-postgres)
make frontend-check   # npm ci + oxlint + tsc + vitest + vite build
```
Интеграционные тесты используют БД `gabbro_test` на `localhost:5433` (авто-миграции).

## 9. Запуск E2E

```bash
make e2e   # Playwright в WSL: postgres → migrate → seed → заглушки OSRM/Nominatim → backend → vite → тесты
make ci    # verify + e2e одной командой (локальный эквивалент CI; workflow .github/workflows/ci.yml — при remote, см. docs/ENVIRONMENT.md)
# Текущий набор: 9 spec-сценариев (главный §39, ошибка внешнего API, админка, публичные страницы+SEO, отзывы×3, мобильный layout)
```

Аудит безопасности (вне `make verify`, требуют сеть/Docker; результаты и waiver — `docs/SECURITY.md`, D-056):
```bash
make security-tools  # один раз, идемпотентно: govulncheck, gitleaks, trivy, nmap, nikto, sqlmap
make security-audit  # SCA зависимостей (govulncheck/npm audit) + скан секретов (gitleaks: дерево+история)
make image-scan      # trivy по postgres/nginx/backend (порог CRITICAL,HIGH; находки баз не заглушены — waiver TASK-297)
make dast            # OWASP ZAP baseline + nmap + nikto (read-only; цель DAST_TARGET)
make sqlmap          # sqlmap read-only по публичным GET-параметрам и форме логина
```

## 10. Production build

```bash
make build-frontend   # npm ci + vite build (статику отдаёт Go-образ, отдельный Node-процесс не нужен, D-002)
docker compose -f docker-compose.prod.yml build   # multi-stage образ gabbro-prod-backend
make up-prod          # поднять прод-стек локально (если порт 80 свободен)
```

## 11. Создание администратора

Администратор создаётся автоматически первым `make seed` из `ADMIN_INITIAL_PASSWORD`
(только если таблица `admins` пуста; повторный seed пароль не перезатирает).
Сменить пароль (seed идемпотентен и не перезатирает существующего админа):
```bash
# 1) сбросить таблицу админов (вместе с сессиями)
docker compose exec -T postgres psql -U gabbro -d gabbro -c "TRUNCATE admins CASCADE"
# 2) новый пароль применяется следующим seed
ADMIN_INITIAL_PASSWORD='новый_пароль_12+' make seed
```

## 12. Резервное копирование БД

```bash
docker compose exec -T postgres pg_dump -U gabbro -d gabbro --format=custom --file=/tmp/gabbro-$(date +%F).dump
docker compose cp postgres:/tmp/gabbro-$(date +%F).dump ./backups/   # скопировать к себе
```
Прод (плейбук, docs/DEPLOY.md): скрипт `scripts/deploy/backup.sh` + cron (daily, retention 7 дней).

## 13. Восстановление БД

```bash
docker compose exec -T postgres pg_restore -U gabbro -d gabbro --clean --if-exists /tmp/gabbro-<дата>.dump
make migrate-version   # проверить, что миграции на месте
```
Полный цикл проверен на dev-БД (TASK-102): dump → DROP TABLE → restore → данные и миграции на месте.

## 14. Архитектура

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): монорепо (backend Go / frontend React+TS), Clean Architecture
  (domain → usecase → repository/platform → httpapi), потоки данных, деплой (D-002: статику отдаёт Go).
- БД: [docs/DATABASE.md](docs/DATABASE.md) — 11 таблиц, миграции `migrations/000001_init`.
- Решения и их обоснование: [docs/DECISIONS.md](docs/DECISIONS.md) (D-001…D-020).

## 15. API

- [docs/API.md](docs/API.md) — замороженный контракт: 33 endpoint-секции (публичные + admin), единый формат ошибок §26.
- Базовый URL: `http://localhost:8080/api` (dev). Безопасность: `make security-check` + [docs/SECURITY.md](docs/SECURITY.md).

## 16. Внешние сервисы

| Сервис | Назначение | Конфигурация | Поведение при сбое |
|---|---|---|---|
| OSRM (`router.project-osrm.org`) | маршрут/расстояние (§13.4) | `OSRM_URL`, `OSRM_TIMEOUT_SEC` | 502 `{service:"osrm"}`, без ложной цены (§15, §40) |
| Nominatim (`nominatim.openstreetmap.org`) | геокодинг адреса (§13.3) | `NOMINATIM_URL`, `NOMINATIM_TIMEOUT_SEC`, `NOMINATIM_USER_AGENT` | 502 `{service:"nominatim"}` |
| OSM tiles (Leaflet) | карта на `/delivery` | публичные tiles (в UI, только отображение) | карта не грузится, форма/расчёт работают |
| SMTP | уведомления о заказах (§18) | `SMTP_HOST/PORT/USER/PASSWORD/FROM` | заказ сохраняется, письмо логируется |
| PostgreSQL | БД | контейнер `postgres:17-alpine` | — |

Все запросы к OSRM/Nominatim идут **только через backend** (таймауты, кэш, rate limits; D-014).