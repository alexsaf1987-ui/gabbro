# TASK-070 — Admin auth (сессии, bcrypt)

- **Статус:** READY
- **Этап:** 7
- **Зависимости:** TASK-061 (orders API — контекст main.go), TASK-002 (контракты API.md §2/§6.1–6.3, DATABASE.md §2.1–2.2)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: Clean Architecture (domain → usecase → repository ← postgres; httpapi), pgx/v5, `x/crypto/bcrypt`.
- Security: cookie-сессии (HttpOnly/SameSite/Secure), SHA-256 токена в БД, rate limit, CSRF Origin-проверка, логирование без секретов (§22, §27, §34).

## Необходимые тесты (§39–40)
- unit: usecase login (успех/неверный пароль/несуществующий пользователь), хэш токена, TTL/expiry.
- integration (реальная PostgreSQL): создание сессии, чтение по SHA-256, истёкшая сессия, удаление, каскад FK.
- httpapi: `POST /api/admin/login` → 200 + `Set-Cookie` (HttpOnly/SameSite=Lax/Max-Age=43200), неверные данные → `401 UNAUTHORIZED` c `details {}`; 11-й логин → `429 RATE_LIMITED`; `GET /api/admin/me` без cookie → 401, с cookie → 200; `POST /api/admin/logout` → 204 и сессия недействительна; admin-мутация без/с чужим `Origin` → `403 FORBIDDEN`.

## Цель
Реализовать серверную авторизацию админа (§22, D-010): login/logout/me, серверные сессии в `admin_sessions`, middleware защиты всех `/api/admin/*`, CSRF-проверка Origin для мутаций — строго по API.md §2/§6.1–6.3.

## Контекст (только релевантное!)
- API.md §2 (cookie `admin_session`, TTL 12 ч, SHA-256, `last_seen_at`, `401` для всех admin кроме login), §6.1–6.3 (login/logout/me), §8 (login 10/15 мин/IP), §1 (CSRF: SameSite=Lax + Origin same-origin для admin-мутаций).
- DATABASE.md §2.1/§2.2: `admins(id, username, password_hash)`, `admin_sessions(id CHAR(64) PK = SHA-256 hex, admin_id FK CASCADE, expires_at, last_seen_at)`.
- D-010: серверные сессии; bcrypt cost ≥ 12; пароли/секреты не логируются (§34).
- Config: `APP_ENV` (Secure в production); seed уже создаёт `admin` (TASK-012).

## Входные данные
- `backend/internal/config/config.go`, `backend/internal/seed/seed.go` (AdminUsername, bcrypt cost 12), `backend/internal/httpapi/router.go`, `backend/internal/httpapi/errors.go`, `backend/cmd/server/main.go`.
- `docs/tasks/TASK-002.md` (контракты), CHANGELOG (формат отчётов).

## Разрешено изменять (allowed files)
- `backend/internal/domain/admin.go`, `backend/internal/domain/admin_test.go`
- `backend/internal/repository/admin.go`
- `backend/internal/postgres/admin.go`, `backend/internal/postgres/admin_test.go`
- `backend/internal/usecase/admin_auth.go`, `backend/internal/usecase/admin_auth_test.go`
- `backend/internal/httpapi/admin_auth.go`, `backend/internal/httpapi/admin_auth_test.go`
- `backend/internal/httpapi/router.go` (проводка admin-маршрутов)
- `backend/cmd/server/main.go` (сборка зависимостей)
- `docs/tasks/TASK-070.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`

## Запрещено (forbidden)
- Менять API.md/DATABASE.md (контракты заморожены), миграции (схема уже есть), `seed`, чужие модули (products/orders/delivery).
- Хранить пароль/токен в открытом виде; логировать пароль/токен/cookie.
- Номера этапов в continuation-блоке CHANGELOG.

## Критерии готовности (acceptance criteria)
- [ ] `POST /api/admin/login` по §6.1: 200 `{id,username}` + `Set-Cookie: admin_session=…; HttpOnly; SameSite=Lax; Path=/; Max-Age=43200` (`Secure` при `APP_ENV=production`); неверные данные → 401 (без раскрытия); rate limit 10/15 мин → 429.
- [ ] `POST /api/admin/logout` → 204, сессия удалена из БД, cookie сброшена; `GET /api/admin/me` → 200/401.
- [ ] Любой `/api/admin/*` (кроме login) без/с истёкшей сессией → `401 UNAUTHORIZED`; `last_seen_at` обновляется.
- [ ] Admin-мутации (POST/PATCH/DELETE) требуют same-origin `Origin` (dev — localhost), иначе `403 FORBIDDEN`.
- [ ] В БД хранится только SHA-256 токена; TTL 12 ч; пароль — bcrypt (`CompareHashAndPassword`), в логах секретов нет.
- [ ] Unit + integration + httpapi тесты зелёные; `gofmt`/`go vet`/`go test ./...` — PASS.

## Команды проверки
```bash
cd backend && gofmt -l cmd internal && go vet ./... && go test ./...
# интеграционные требуют gabbro_test на localhost:5433 (docker compose up -d postgres)
```
Плюс ручной smoke (позже, вместе с TASK-071+): `curl -i -X POST localhost:8080/api/admin/login -H 'Origin: http://localhost:8080' -H 'Content-Type: application/json' -d '{"username":"admin","password":"…"}'`.

## Ожидаемый результат
- Пакеты `domain.Admin`, `repository.AdminRepository`, `postgres.adminRepository`, `usecase.AdminAuthUsecase`, middleware `httpapi.adminAuth/requireSameOrigin` + 3 endpoint'а.
- Следующие таски (071–073) вешают свои маршруты за `adminAuth` и используют `adminFromContext`.

## Отчёт (заполняется после исполнения)
- Статус: DONE (backend-часть; admin-shell SPA — TASK-071)
- Команды: `gofmt -w internal cmd`; `go vet ./...`; `go test ./internal/domain/ ./internal/usecase/ ./internal/httpapi/ ./internal/postgres/`.
- Результаты: VET_OK; все пакеты `ok` (domain 0.012s, usecase 1.244s, httpapi 1.591s, postgres 0.859s с интеграцией против `gabbro_test`).
- Известные проблемы: нет. Cookie `Secure` — только при `APP_ENV=production`; в dev Origin ограничен localhost (Vite-прокси меняет Host).
