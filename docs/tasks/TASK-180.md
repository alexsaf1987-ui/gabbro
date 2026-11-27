# TASK-180 — Снятие отмены заказа: backend (cancelled_from, миграция 000004, restore endpoint)

- **Статус:** DONE
- **Этап:** 19
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go 1.27 / Clean Architecture (domain → usecase → repository-порт → postgres/httpapi), pgx, golang-migrate, TDD.
- Время в domain (`time.Time`, окно 30 дней), nullable-колонка, идемпотентная миграция up/down.

## Необходимые тесты (§39–40)
- Unit (domain): `Order.RestoreTarget(now)` — из `cancelled` с `cancelled_from='confirmed'` → `confirmed`; `cancelled_from` пусто (NULL) → `new`; не `cancelled` → `ok=false`; окно: `updated_at` ровно 30 дней назад → ещё можно, 30 дней + 1 секунда → нельзя (граничные значения).
- Unit (usecase, `admin_order_test.go`): `Restore` — не `cancelled` → `*ValidationError{"reason":"not_cancelled"}` без записи; истёкшее окно → `*ValidationError{"reason":"restore_window_expired"}` без записи; успех → статус = прежний (или `new`), `cancelled_from` очищен; `ErrOrderNotFound` → `404`-сценарий.
- Unit (httpapi): `GET /api/admin/orders/{id}` — поле `cancelled_from` (`null` для не-отменённого, `"confirmed"` для отменённого); `POST /api/admin/orders/{id}/restore` — 200 `{id,status,cancelled_from:null,updated_at}`; не `cancelled` → 400 `VALIDATION_ERROR`; окно истекло → 400; нет заказа → 404; без сессии → 401.
- Integration (postgres): миграция `000004` up/down (колонка есть/нет, CHECK по значениям); `UpdateStatus(nil→cancelled)` заполняет `cancelled_from` прежним статусом; `Restore` очищает `cancelled_from`; `GetByID` читает `cancelled_from`; обычные переходы §7 не сломаны (в т.ч. `completed` терминален); окно считается по `updated_at`.
- Регрессы: существующие тесты переходов/статусов зелёные (`go test ./...`); `make verify` — PASS.

## Цель
Сервер запоминает, из какого статуса заказ был отменён (`orders.cancelled_from`), и позволяет админу вернуть отменённый заказ на прежнюю стадию отдельным действием `POST /api/admin/orders/{id}/restore` (при `cancelled_from IS NULL` → `new`), только в течение 30 дней от отмены; `completed` остаётся терминальным (D-040).

## Контекст (только релевантное!)
- Запрос владельца (2026-09-17): «Если заказ отменен он уже все безвозвратный? Правильно ли это с точки зрения бизнес логики? Может нужна возможность его вернуть если клиент передумает?»
- Решение **D-040** (выбор владельца 2026-09-18): возврат на прежнюю стадию; **только админ**; окно **30 дней**; `completed` терминален; старые отменённые без `cancelled_from` → `new`; журнал смен статуса не добавляется; возврат средств вне объёма (оплат нет).
- Контракт §7 сейчас (заморожен, менять только по D-040): `new→{confirmed,cancelled}`, `confirmed→{in_progress,cancelled}`, `in_progress→{completed,cancelled}`, `completed→{}`, `cancelled→{}`. **Обычные переходы не меняются** — восстановление вынесено в отдельный endpoint.
- Контракты к правке: `API.md` §6.13 (поле `cancelled_from` в ответе), новый `§6.14.1 POST /api/admin/orders/{id}/restore`, §7 (дополнение про восстановление); `DATABASE.md` §2.4 (колонка `cancelled_from`, миграция `000004`, строка переходов); `TEST_PLAN.md` (новые проверки).
- Триггер `trg_orders_updated_at` (`migrations/000001_init.up.sql`) уже обновляет `updated_at` при любом UPDATE — окно 30 дней считается от `updated_at` (момент отмены; заказ в `cancelled` до восстановления не редактируется).
- Формат ошибок §26: `400 VALIDATION_ERROR`, details = поля/`{"reason": "..."}`; `404 NOT_FOUND`.

## Входные данные
- `migrations/` — `000001_init.up.sql` (триггер), `000002_orders_delivery_method.*`, `000003_drop_products_vat.*` (образец нумерации up/down).
- `backend/internal/domain/order.go` — `OrderStatus`, `orderTransitions`, `Order`, `OrderItemFromCartLine`; `order_test.go` — существующие тесты переходов.
- `backend/internal/repository/order.go` — интерфейсы `AdminOrderRepository` (`UpdateStatus`), `OrderRepository` (`GetByID`).
- `backend/internal/postgres/order.go` (`GetByID` — SELECT/Scan), `order_admin.go` (`UpdateStatus`), `order_admin_test.go` (интеграция).
- `backend/internal/usecase/admin_order.go` (`Get`, `UpdateStatus`).
- `backend/internal/httpapi/admin_orders.go` (`adminOrderDTO`, `mapAdminOrderToDTO`, `handleAdminOrderStatus`, `writeAdminOrderError`), `admin_router.go` (маршруты `GET/PATCH /api/admin/orders…`), `admin_orders_test.go` (`stubAdminOrderRepo`, `stubOrderReads`).
- `docs/API.md` §6.12–6.14, §7; `docs/DATABASE.md` §2.4; формат ошибок §26 (API.md §3).

## Разрешено изменять (allowed files)
- `migrations/000004_order_cancelled_from.up.sql`, `migrations/000004_order_cancelled_from.down.sql` (новые)
- `backend/internal/domain/order.go`, `backend/internal/domain/order_test.go`
- `backend/internal/repository/order.go`
- `backend/internal/postgres/order.go`, `backend/internal/postgres/order_admin.go`, `backend/internal/postgres/order_admin_test.go`
- `backend/internal/usecase/admin_order.go`, `backend/internal/usecase/admin_order_test.go` (новый, при необходимости), `backend/internal/usecase/order_test.go`
- `backend/internal/httpapi/admin_orders.go`, `backend/internal/httpapi/admin_orders_test.go`, `backend/internal/httpapi/admin_router.go`
- `docs/API.md`, `docs/DATABASE.md`, `docs/TEST_PLAN.md`, `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-180.md`

## Запрещено (forbidden)
- Frontend (`frontend/**`) — кнопка/клиент возврата — TASK-181.
- Изменение обычных переходов §7 (в т.ч. `cancelled→{}` в `orderTransitions`) и терминальности `completed`.
- Прод-выпуск/деплой (`scripts/deploy/**`), `e2e/**` (e2e сценарий — TASK-181).
- Контракты вне D-040: публичные endpoints, отзывы, uploads, доставка, §5.9, настройки.
- Журнал `order_status_history`, клиентский доступ к заказам, возврат средств.
- `scripts/**`, `docs/DEVELOPMENT_PLAN.md`, `docs/DECISIONS.md` (D-040 принято), `docs/archive/**`.

## Критерии готовности (acceptance criteria)
- [ ] Миграция `000004` (up/down) добавляет/удаляет `orders.cancelled_from VARCHAR(20) NULL` c CHECK `IN ('new','confirmed','in_progress')`; up/down на чистой БД работает, повторный up — no-op.
- [ ] При `PATCH /api/admin/orders/{id}/status {"status":"cancelled"}` колонка `cancelled_from` получает прежний статус; при остальных переходах остаётся `NULL`; обычные переходы §7 и `completed`-терминальность не изменены.
- [ ] `GET /api/admin/orders/{id}` (§6.13) отдаёт `cancelled_from` (`null`/строка).
- [ ] `POST /api/admin/orders/{id}/restore` (§6.14.1): только из `cancelled`; цель — `cancelled_from`, при `NULL` → `new`; окно 30 дней от `updated_at`; успех → `200 {id,status,cancelled_from:null,updated_at}` и `cancelled_from` очищен; не `cancelled` → `400 VALIDATION_ERROR {"reason":"not_cancelled"}`; окно истекло → `400 VALIDATION_ERROR {"reason":"restore_window_expired"}`; нет заказа → `404`; без сессии → `401`.
- [ ] `API.md` (§6.13, §6.14.1, §7), `DATABASE.md` (§2.4), `TEST_PLAN.md` обновлены по D-040; имена/форматы совпадают с кодом.
- [ ] Backend unit + integration зелёные; `make verify` — PASS; миграции dev-БД 3→4→3→4 (`dirty=false`).
- [ ] Отчёт в брифе заполнен; запись в `docs/CHANGELOG.md`; `docs/TASKS.md` — статус TASK-180.

## Команды проверки
```bash
# в WSL, login-shell
cd backend && gofmt -l . && go vet ./... && go test ./internal/domain/... ./internal/usecase/... ./internal/httpapi/... ./internal/postgres/...
make migrate-up && make migrate-version      # version=4 dirty=false
make migrate-down && make migrate-version    # version=3
make migrate-up
make verify
# точечно: go test ./internal/domain/ -run 'Restore'; go test ./internal/httpapi/ -run 'Restore'
# curl (dev-стек, админ-cookie): POST /api/admin/orders/{id}/restore → 200/400/404
```

## Ожидаемый результат
- В БД есть колонка `orders.cancelled_from`; отмена её заполняет, восстановление — очищает.
- API умеет `POST /api/admin/orders/{id}/restore`; §6.13 отдаёт `cancelled_from`; контракты и TEST_PLAN обновлены.
- TASK-181 может показать кнопку «Вернуть заказ» и вызвать endpoint; TASK-182 — выпустить и смоукнуть.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `gofmt -l .` / `go vet ./...` / `go test -count=1 ./...` (WSL, включая postgres-интеграцию); `make migrate-up` → `migrate-version` (4 dirty=false) → `make migrate-down` (3) → `make migrate-up` (4); `make verify`.
- Результаты: PASS. Домен — `OrderRestoreWindowDays=30`, `CanRestoreFrom`, `Order.RestoreTarget(now)` (цель `cancelled_from`, NULL → `new`, границы окна включительно, не `cancelled` → ok=false); usecase — `AdminOrderUsecase.Restore` (не `cancelled` → `{"reason":"not_cancelled"}`, истёкшее окно → `{"reason":"restore_window_expired"}`, без записи; успех — целевой статус, `cancelled_from` очищен; `ErrOrderNotFound`), `UpdateStatus(cancelled)` заполняет `cancelled_from`; postgres — `UpdateStatus` запоминает прежний статус, `Restore` очищает (WHERE `status='cancelled'` — защита от гонки), `GetByID` читает колонку; миграция `000004` up/down/up и CHECK; httpapi — `cancelled_from` в §6.13, `POST /api/admin/orders/{id}/restore` §6.14.1 (200/400 reason/404/401/403).
- Известные проблемы: `product_test.go` (миграция `000003`) использовал относительный шаг `MigrateSteps(-1)`, который после добавления `000004` стал откатывать не ту миграцию — заменено на версионный `testhelper.MigrateTo(t, 2/3)` (добавлен в `testhelper`); интерпретация `DATABASE.md §2.4` из брифа — фактически секция orders в текущем файле — `§2.5` (обновлена она).
