# TASK-010 — Скелет монорепо + Docker

- **Статус:** DONE
- **Этап:** 1
- **Зависимости:** TASK-001…003 (DONE)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф самодостаточен; контракты — точечно из `docs/ARCHITECTURE.md` §2, `docs/API.md` §5.1 (health), `docs/DATABASE.md` (только env-имена).

## Необходимые тесты (§39–40)
- Unit: `internal/httpapi` — health handler возвращает `{"status":"ok"}` (появится в TASK-013; здесь — ручная проверка curl).

## Цель
Рабочий скелет монорепо по `docs/ARCHITECTURE.md` §2: backend (Go 1.27, stdlib, `/api/health`, конфиг из env, раздача SPA-статики), frontend (Vite+React+TS 7.0.2), Docker (dev-compose: postgres+backend+frontend; prod-compose: postgres+backend по D-002), Makefile, `.env.example`. Всё собирается и запускается одной командой после `.env`.

## Контекст (только релевантное!)
- §4 структура монорепо; §35 переменные `.env`; §36 docker-compose (frontend/backend/postgres) и запуск одной командой; D-002 (prod: 2 контейнера, статику отдаёт Go; dev: 3 сервиса).
- D-001: Go 1.27.1 (WSL), Node 24, TS 7.0.2, Vite 8 (проверено TASK-003), PG 17 (образ `postgres:17-alpine` = 17.11).
- Контракт health: `GET /api/health` → `200 {"status":"ok"}` (API.md §5.1). Формат ошибок §26 — пока только для 500-recover; полноценно в TASK-020.
- Zero-Tolerance §2.3: без TODO/FIXME/заглушек и неиспользуемого кода.

## Входные данные
- `docs/ARCHITECTURE.md`, `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/ENVIRONMENT.md`.

## Разрешено изменять (allowed files)
- `backend/**`, `frontend/**`, `migrations/.gitkeep`, `docker/**`
- `docker-compose.yml`, `docker-compose.prod.yml`, `Makefile`, `.env.example`, `.gitignore`
- `README.md` (раздел запуска), `docs/ENVIRONMENT.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/tasks/TASK-010.md`

## Запрещено (forbidden)
- Менять контракты `docs/API.md`/`docs/DATABASE.md`; реализовывать домен/товары/заказы (этапы 2+); хранить секреты в репозитории; TODO/заглушки.

## Критерии готовности (acceptance criteria)
- [ ] `cd backend && go build ./... && go vet ./...` — PASS (весь код — рабочий).
- [ ] `cd frontend && npm ci && npm run build` — PASS; lockfile закоммичен.
- [ ] `docker compose config -q` — PASS; `docker compose up -d --build` поднимает postgres (healthy) + backend + frontend; `curl :8080/api/health` → `{"status":"ok"}`; frontend отвечает на `:5173`.
- [ ] `docker-compose.prod.yml`: 2 сервиса (postgres + backend со статикой), лимиты памяти, `restart: always`, log-ротация (D-002); `docker compose -f docker-compose.prod.yml config -q` PASS.
- [ ] `.env.example` содержит все переменные §35 (без реальных значений); `.env` в `.gitignore`.
- [ ] `make help` и базовые targets (`up/down/logs/build-backend/build-frontend`) работают в WSL.
- [ ] README: раздел запуска (dev/prod, миграции/seed — появятся в 011/012) без несуществующих команд.
- [ ] Отчёт заполнен; контейнеры после проверки остановлены/удалены.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && go build ./... && go vet ./..."
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/frontend && npm ci && npm run build"
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && docker compose config -q && docker compose up -d --build && sleep 5 && curl -sf localhost:8080/api/health && curl -sf -o /dev/null -w '%{http_code}' localhost:5173 && docker compose down -v"
```

## Ожидаемый результат
- Каркас, на который TASK-011 добавляет миграции, TASK-012 — seed, TASK-013 — `make verify`; структура каталогов соответствует ARCHITECTURE.md.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go build ./... && go vet ./...`; `npm ci && npm run build` (frontend, TS 7.0.2); `docker compose config -q` (dev+prod); `docker compose up -d --build` + `curl :8080/api/health` + `curl :5173`; smoke статики из prod-образа (`docker run -p 8090:8080 gabbro-backend`, `curl /` и `/api/health`); `make help`; `docker compose down -v`
- Результаты: PASS — backend build/vet чистые; frontend build OK (Vite 8.3); dev-стек: postgres healthy, `/api/health` → `{"status":"ok"}`, frontend HTTP 200; prod-образ отдаёт `<title>Габбро-диабаз — плитка</title>`, health OK, неизвестный `/api/*` → 404 JSON; контейнеры и volume удалены.
- Известные проблемы: на dev-машине порты 5432/80 заняты сторонними контейнерами `aviparts-*` → dev-база на 5433 (отражено в README/ENVIRONMENT), проверка prod-compose на 80 — только на VPS (TASK-103/104). Попутно: в WSL доустановлен Node 24.21.0 (для `make verify`).
