# TASK-072 — Заказы (список/фильтр/статусы)

- **Статус:** READY
- **Этап:** 7
- **Зависимости:** TASK-070 (adminAuth), TASK-061 (orders), TASK-071 (admin-shell)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: usecase поверх `OrderRepository`, пагинация/фильтры pgx, валидация переходов §17.
- React: список с фильтрами, карточка заказа, кнопки переходов.

## Необходимые тесты (§39–40)
- unit: допустимые/запрещённые переходы через usecase (400 вместо записи), фильтр статуса, пагинация.
- integration (PostgreSQL): list с `status`+`q` (номер/имя/телефон/email), сортировка `created_at DESC`, total; `UpdateStatus` меняет `updated_at`.
- httpapi: §6.12 (фильтры/q/пагинация), §6.13 полный DTO (items со снапшотом), §6.14 (200 `{id,status,updated_at}`, 400 при недопустимом переходе, 404), 401 без сессии.
- frontend: список (фильтр/поиск), карточка, доступные переходы (кнопки) и вызов PATCH.

## Цель
Реализовать admin-раздел заказов: список с фильтрацией/поиском/пагинацией, полный просмотр и смену статуса по замороженным переходам (§17, API.md §6.12–6.14).

## Контекст (только релевантное!)
- API.md §6.12 (items: id/order_number/customer_name/phone/total_minor/status/created_at; сортировка created_at DESC), §6.13 (полный заказ: customer, delivery, суммы, items-снапшот), §6.14 + §7 (переходы).
- DATABASE.md §2.5/§2.6 (orders/order_items, снапшоты), §7 (исторические данные не меняются).
- domain/order.go: `OrderStatus.CanTransitionTo`, `IsTerminal` — использовать как единственный источник правил.

## Входные данные
- `backend/internal/postgres/order.go`, `repository/order.go`, `usecase/order.go` (Quote/снапшот уже есть), `httpapi/orders.go` (DTO-маппинг), admin-shell из TASK-071.

## Разрешено изменять (allowed files)
- `backend/internal/repository/order.go` (добавить порт `AdminOrderRepository`)
- `backend/internal/postgres/order_admin.go`, `backend/internal/postgres/order_admin_test.go`
- `backend/internal/usecase/admin_order.go`, `backend/internal/usecase/admin_order_test.go`
- `backend/internal/httpapi/admin_orders.go`, `backend/internal/httpapi/admin_orders_test.go`
- `backend/internal/httpapi/router.go`, `backend/cmd/server/main.go`
- `frontend/src/features/admin/**`, `frontend/src/pages/admin/**`, `frontend/src/app/AppRoutes.tsx`, `frontend/src/index.css`
- `docs/tasks/TASK-072.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`

## Запрещено (forbidden)
- Менять схему/контракты; менять публичный POST /api/orders и его DTO; менять переходы §7.
- Удалять заказы (не предусмотрено контрактом).

## Критерии готовности (acceptance criteria)
- [ ] `GET /api/admin/orders?status=&q=&page=&per_page=` по §6.12 (400 на невалидный статус/пагинацию).
- [ ] `GET /api/admin/orders/{id}` по §6.13 (включая снапшот items), 404.
- [ ] `PATCH /api/admin/orders/{id}/status` по §6.14: только переходы §7; иначе 400 `VALIDATION_ERROR {"status": "..."}`; 404.
- [ ] Admin SPA: `/admin/orders` (фильтр по статусу, поиск, пагинация), `/admin/orders/:id` (полные данные, кнопки только допустимых переходов).
- [ ] Все Go/Frontend тесты зелёные; `make verify` — PASS.

## Команды проверки
```bash
cd backend && gofmt -l cmd internal && go vet ./... && go test ./...
cd frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build
```
Ручной smoke: создать заказ → admin list/detail → сменить статус new→confirmed → повторный переход отклонён.

## Ожидаемый результат
- Admin-заказы готовы для E2E этапа (TASK-073/закрытие этапа): «открыть admin → увидеть заказ → изменить статус».

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt`/`go vet`; `go test ./internal/domain/ ./internal/usecase/ ./internal/httpapi/ ./internal/postgres/`; Vitest/typecheck/build; E2E `make e2e` (admin-сценарий: login → поиск заказа → смена статуса → проверка в БД → logout).
- Результаты: все пакеты `ok`; список/фильтры/пагинация §6.12, карточка §6.13 со снапшотом и переходы §7 в §6.14 — под тестами; E2E 3 passed.
- Известные проблемы: нет.
