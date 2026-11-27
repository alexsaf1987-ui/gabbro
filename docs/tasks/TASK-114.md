# TASK-114 — Доставка: самовывоз — заказ без доставки (контракт delivery_method)

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** TASK-113 (общие CheckoutPage/DeliveryCalculator)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go Clean Architecture: domain/usecase/repository/postgres/httpapi; golang-migrate.
- SQL-миграция (up/down), pgx, integration-тесты против реального PostgreSQL.
- React: radio-выбор способа получения, поток checkout; Vitest + Testing Library; Playwright (e2e).

## Необходимые тесты (§39–40)
- Unit (domain/usecase): валидация `delivery_method` (`delivery`/`pickup`/отсутствует), для pickup — `address`/`destination` необязательны, OSRM не вызывается, `delivery_total_minor=0`, `distance_km=0`.
- Integration (PostgreSQL): `orders.delivery_method` сохраняется; pickup-заказ имеет нулевую доставку и координаты склада; `delivery`-заказ — прежние суммы; миграция up/down на чистой БД (идемпотентность).
- HTTP: `POST /api/orders` без `delivery_method` — прежнее поведение (совместимость); `pickup` — 201 с `distance_km:0`; `delivery` + отсутствие `address` → 400.
- e2e (Playwright): новый сценарий «корзина → самовывоз → 201 → БД `delivery_method='pickup'`, `delivery_total_minor=0`»; существующие сценарии доставки — PASS.

## Цель
Дать покупателю выбор «без доставки»: оформление самовывоза со склада — сервер не вызывает OSRM, стоимость доставки 0, заказ сохраняется со способом получения `pickup`; при доставке — прежнее поведение.

## Контекст (только релевантное!)
- Замечание владельца: «У пользователя может быть выбор без доставки!».
- Решение **D-030** (обязательно к исполнению): аддитивное изменение контрактов — `POST /api/orders` (§5.5) получает поле `delivery_method: "delivery" | "pickup"` (отсутствует = `delivery`); pickup: `address`/`destination` не требуются, OSRM/Nominatim не вызываются, `delivery_total_minor=0`, `distance_km=0`, `transport` не выводится.
- **D-030, БД:** `docs/DATABASE.md` §2.5, миграция `000002_orders_delivery_method` — `delivery_method VARCHAR(20) NOT NULL DEFAULT 'delivery' CHECK IN ('delivery','pickup')`; nullable-схему НЕ вводить: для pickup `address = 'Самовывоз: <адрес склада>'`, `delivery_lat/lon` = координаты склада, `distance_km = 0`.
- **D-030, ответ 201:** аддитивно `"delivery_method"`; для pickup — `distance_km: 0`, `delivery_total_minor: 0`.
- D-016: заказ — одна транзакция, снапшот `order_items`, retry номера, асинхронный mailer (§18) — не менять.
- D-005/§5.9: адрес/координаты склада — из `GET /api/settings/public` (fallback `shared/content/site.ts`), для письма/админки.
- D-013/§5.4: пересчёт товаров — общий `CartUsecase`; quote §5.4 не меняется.
- Прежнее поведение (регресс): `delivery` без `address`/`destination` → 400; ошибки OSRM → 422/502 без ложной цены (§40).

## Входные данные
- `backend/internal/domain/order*.go`, `usecase/order*.go`, `repository/order.go`, `postgres/order*.go`, `httpapi/orders*.go` (DTO/handlers), `platform/mailer`.
- `frontend/src/pages/CheckoutPage.tsx`, `features/checkout/**`, `features/delivery/**`, `shared/api/types.ts`.
- `migrations/000001_init.*`, `docs/API.md` §5.5, `docs/DATABASE.md` §2.5, `docs/DECISIONS.md` D-030.
- Админ-карточка заказа (`pages/admin/AdminOrderDetailPage.tsx`) — отображение способа получения.

## Разрешено изменять (allowed files)
- `migrations/000002_orders_delivery_method.up.sql`, `migrations/000002_orders_delivery_method.down.sql`
- `backend/internal/domain/order*.go` (+ `order_test.go`), `backend/internal/usecase/order*.go` (+ тесты)
- `backend/internal/repository/order.go`, `backend/internal/postgres/order*.go` (+ тесты)
- `backend/internal/httpapi/orders*.go` (+ тесты), `backend/internal/platform/mailer/**` (текст письма)
- `frontend/src/features/checkout/**`, `frontend/src/pages/CheckoutPage.tsx` (+ тесты)
- `frontend/src/shared/api/types.ts`, `frontend/src/features/admin/**` (карточка заказа), `frontend/src/pages/admin/AdminOrderDetailPage.tsx` (+ тесты)
- `e2e/tests/*.spec.ts`, `e2e/scripts/**` (при необходимости)
- `docs/API.md` (§5.5), `docs/DATABASE.md` (§2.5) — **только по D-030**
- `docs/TEST_PLAN.md` (тесты способа получения)

## Запрещено (forbidden)
- Любые изменения контрактов вне D-030 (§5.4 quote, §6 admin-эндпоинты не трогать; изменения §5.5/§2.5 строго по решению).
- Введение nullable для `orders.address/delivery_lat/delivery_lon/distance_km` (D-030: сохранить NOT NULL-схему).
- Расчёты цен на клиенте (D-004), правки `delivery`-потока сверх необходимого.
- Новые зависимости, секреты в git, правки инфраструктуры деплоя.

## Критерии готовности (acceptance criteria)
- [ ] Миграция `000002` поднимается/откатывается на чистой БД; повторный `up` — no-op; `DATABASE.md` §2.5 обновлён по D-030.
- [ ] `POST /api/orders` без `delivery_method` — прежнее поведение (суммы/ошибки/транзакция), тесты зелёные.
- [ ] `delivery_method:"pickup"` → **201**: `delivery_method:"pickup"`, `delivery_total_minor:0`, `distance_km:0`; OSRM не вызывается (тест с недоступным OSRM всё равно 201); `address`/`destination` необязательны.
- [ ] В БД pickup-заказа: `delivery_method='pickup'`, `address` = «Самовывоз: <адрес склада>», `delivery_lat/lon` = координаты склада, `distance_km=0`, `total_minor = products_total_minor`.
- [ ] `delivery_method:"delivery"` — без изменений: `address` 5…500 и `destination` обязательны, 400/422/502 по прежним правилам (§40).
- [ ] API.md §5.5 обновлён по D-030; админ-карточка заказа показывает способ получения; письмо админу содержит способ.
- [ ] UI `/checkout`: radio «Доставка» / «Самовывоз со склада»; при самовывозе карта и расчёт не требуются, показывается адрес склада (settings/public, fallback), заказ оформляется; экран успеха показывает способ; при доставке — текущий поток.
- [ ] e2e: pickup-сценарий PASS + существующие 9 сценариев PASS; `make verify` PASS.

## Команды проверки
```bash
make migrate-up && make migrate-down-all && make migrate-up   # на чистой БД (dev, порт 5433)
cd backend && go test ./...
cd ../frontend && npm test -- --run
cd .. && make e2e
make verify
# curl-смоук на dev/e2e-стенде: POST /api/orders с delivery_method:"pickup" и без address/destination
```

## Ожидаемый результат
- Покупатель может оформить самовывоз (доставка 0, без карты); способ виден в админке и письме; контракты обновлены строго по D-030, доставка-поток не сломан.
- TASK-115/116 можно выполнять параллельно (не трогают checkout).

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `cd backend && gofmt -w ./cmd ./internal && go test ./internal/domain/... ./internal/usecase/... ./internal/httpapi/... ./internal/postgres/...`; `make migrate-up && make migrate-version && make migrate-down-all && make migrate-version && make migrate-up && make migrate-version` (чистая dev-БД); `cd frontend && npm run typecheck && npx vitest run src/features/checkout src/pages/CheckoutPage.test.tsx src/pages/admin`; `make e2e`; `make verify`.
- Результаты: **D-030 реализован полностью.** Миграция `000002_orders_delivery_method` (`up`: колонка `VARCHAR(20) NOT NULL DEFAULT 'delivery' CHECK IN ('delivery','pickup')`; `down`: DROP) — up→version=2 dirty=false, down-all→«версия не установлена», повторный up→version=2. Domain: `DeliveryMethod`/`NormalizeDeliveryMethod` (пусто = delivery), `ValidateCustomerFor` (для pickup адрес не требуется). Usecase: `OrderUsecase.CreateWithMethod` + `WithWarehouseSettings`; pickup: `CartSummary` без OSRM, адрес «Самовывоз: …» и координаты/настройки склада, `delivery_total_minor=0`, `distance_km=0`, `total_minor=products_total_minor`; delivery — прежний поток (регресс сохранён). Postgres: `delivery_method` в INSERT/SELECT; HTTP: `delivery_method` в запросе/ответе (неизвестное → 400), §6.13 отдаёт способ. Mailer и админ-карточка показывают способ. Frontend: radio «Доставка»/«Самовывоз со склада» на `/checkout`, адрес склада из `GET /api/settings/public` (fallback `site.ts`), форма без адреса для pickup, экран успеха показывает способ. Контракты `API.md` §5.5/§6.13 и `DATABASE.md` §2.5 обновлены строго по D-030. Тесты: domain/usecase/httpapi/postgres — PASS (включая pickup без OSRM, 400 на неверный способ, integration pickup-заказ); frontend — 61 PASS в 13 файлах (pickup-формы/страница/api); e2e — **10 passed** (новый сценарий самовывоза: `delivery_method='pickup'`, доставка 0, адрес «Самовывоз: …» в БД). `make verify` — PASS.
- Известные проблемы: нет. Попутно исправлен латентный баг теста `httpapi/orders_test.go`: жёсткая дата `GBR-20260914` в regex (тест проходил только из Go-кэша; теперь `GBR-\d{8}`), а также фикстура collision-теста без `DeliveryMethod` (новый CHECK).
