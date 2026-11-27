# TASK-170 — НДС-модель: ставка в настройках, вычисляемая цена с НДС, миграция, серверный расчёт

- **Статус:** DONE
- **Этап:** 18
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go 1.27 / Clean Architecture (domain → usecase → repository-порт → postgres/httpapi), pgx, golang-migrate, TDD, деньги в minor units без float (D-003/D-004/D-009).

## Необходимые тесты (§39–40)
- Unit (domain): `Money.WithVATPercent` / `Product.WithVATRate` — 220000 +10 % → 242000; 250000 +10 % → 275000; 260000 +10 % → 286000; ставки 0 % и 100 %; half-up на копейках (5 +10 % → 6, 4 +10 % → 4).
- Unit (domain): валидация `vat_rate_percent` — целое 0…100 (строка/дробное/вне диапазона → ошибка; неизвестный ключ по-прежнему ошибка), настройки читаются/патчатся полным набором 9 ключей.
- Unit (domain): `CalcCartLine` / `OrderItemFromCartLine` — unit/line/снапшот считаются по цене **с НДС** (12,5 м² × 242000 = 3025000; unit = 242000).
- Unit (usecase): `CartUsecase.Recalculate` / `DeliveryUsecase.Quote` / `OrderUsecase` берут ставку из провайдера; смена ставки 10 → 20 меняет суммы (264000/3300000); неактивный товар по-прежнему отклоняется.
- Unit (httpapi): `GET /api/products` и `GET /api/products/{id}` — `price_byn_vat_minor` вычислен (число, не `null`); admin POST/PATCH товара это поле не принимают (значение не влияет на ответ); `GET/PATCH /api/admin/settings` — `vat_rate_percent` (400 на строку/дробное/вне диапазона).
- Integration (postgres): миграция `000003` up/down (колонки `price_byn_vat_minor` нет/есть); seed кладёт `vat_rate_percent = 10`; товары читаются/пишутся без удалённой колонки; настройки round-trip 9 ключей; после смены ставки в БД `Recalculate` отдаёт цену по новой ставке.
- E2E (суммы): `e2e/tests/main-scenario.spec.ts` и `e2e/tests/admin.spec.ts` — `products_total_minor = 3025000`, `delivery_total_minor = 11563`, `total_minor = 3036563`, `unit_price_minor = 242000`, `line_total_minor = 3025000`.
- `make verify`, `make e2e`.

## Цель
Сервер принимает цену без НДС (поле товара `price_byn_minor`), вычисляет цену с НДС по ставке `vat_rate_percent` из настроек и использует **цену с НДС** во всех расчётах (корзина, цитата доставки, заказ, снапшот позиций); ручное поле «цена с НДС» удаляется из БД и API-запросов (D-039).

## Контекст (только релевантное!)
- Запросы владельца (2026-09-17): «Цена за товар должна вводться в админке с бзз НДС а на сайе выводиться цена с НДС. И указана что цена с НДС»; «Мжно чтобы в админке сразу показывалась еще цена с НДС после ввода без ндс».
- Решение **D-039**: `price_byn_minor` — цена без НДС за 1 м²; `price_byn_vat_minor = round_half_up(price_byn_minor × (100 + vat_rate_percent) / 100)` — вычисляется, не хранится; цена покупателя — с НДС; `order_items.unit_price_minor` — снапшот с НДС; ставка — настройка `vat_rate_percent` (целое 0…100), seed = 10 (арифметика §9 ТЗ: 2200→2420, 2600→2860; 2740 для 2500 — опечатка, при 10 % должно быть 2750); старые заказы не пересчитываются.
- Часть D-003 «цена с НДС — отображаемое поле, в расчёт заказа не входит» **отменена** D-039.
- ТЗ §9 (номенклатура): 2200/2420, 2500/2740 (см. выше), 2200/2420, 2600/2860; §11.2 — seed-цены 2200/2500/2200/2600 берутся без пересчёта и трактуются как цены без НДС.
- Контракты к правке: `API.md` §4 (формулы; `unit_price_minor = price_byn_vat_minor`), §5.2 (пример + §5.3), §5.4/§5.5 (примеры: 242000 / 3025000 / 3036563), §6.5–6.8 (`price_byn_vat_minor` — только ответ, в запросах отсутствует/игнорируется), §6.22–6.23 и §9 (`vat_rate_percent`, целое 0…100); `DATABASE.md` §2.3 (колонка удаляется миграцией `000003`), §2.6 (`unit_price_minor` — с НДС), §2.10 (ключ `vat_rate_percent`), §5.1 (seed — без НДС), §6/§7 (миграции/инварианты); `ARCHITECTURE.md` §6 (формула цены с НДС) и устаревший §12 («Планируемое (этап 17)» — заменить актуальным статусом).
- Границы: доставка (тарифы как есть, суммы с НДС), самовывоз (D-030), §5.9 `settings/public` — **не меняются**.

## Входные данные
- `backend/internal/domain/`: `product.go` (`Product.PriceBYNVATMinor *int64`), `admin_product.go` (`ProductInput/ProductPatch` c vat), `admin_settings.go` (8 ключей), `money.go` (`MultiplyFraction`), `cart.go` (`CalcCartLine` использует `PriceBYNMinor`), `order.go` (`OrderItemFromCartLine`).
- `backend/internal/usecase/`: `product.go`, `cart.go`, `admin_product.go`, `admin_settings.go` (`Get`/`Update`/`parseSettings`/`settingValueJSON`), `order.go` (`WarehouseSettings`), тесты с заглушками.
- `backend/internal/httpapi/`: `handlers.go` (`productDTO`), `admin_products.go` (`adminProductDTO`, `adminProductRequest/Patch`), `admin_settings.go` (`settingsDTO`, `publicSettingsDTO`).
- `backend/internal/postgres/`: `product.go`, `product_admin.go` (SELECT/scan `price_byn_vat_minor`), `settings.go`; `backend/internal/seed/seed.go` (INSERT с `price_byn_vat_minor`, карта settings).
- `backend/cmd/server/main.go` (порядок сборки зависимостей), `migrations/` (000001 init, 000002 delivery_method), `backend/internal/testhelper/postgres.go`.
- `e2e/tests/main-scenario.spec.ts`, `e2e/tests/admin.spec.ts` (суммы 2750000/2761563/220000).

## Разрешено изменять (allowed files)
- `migrations/000003_drop_products_vat.up.sql`, `migrations/000003_drop_products_vat.down.sql` (новые)
- `backend/internal/domain/money.go`, `money_test.go`, `product.go`, `admin_product.go`, `admin_product_test.go`, `admin_settings.go`, `admin_settings_test.go`, `cart.go`, `cart_test.go`, `order.go`, `order_test.go`, `delivery.go`, `delivery_test.go`
- `backend/internal/usecase/settings.go` (новый — интерфейс `VATRateProvider`), `product.go`, `cart.go`, `cart_test.go`, `admin_product.go`, `admin_settings.go`, `delivery_test.go`, `order_test.go`, `admin_test.go`
- `backend/internal/httpapi/handlers.go`, `handlers_test.go`, `admin_products.go`, `admin_products_test.go`, `admin_settings.go`, `admin_settings_test.go`, `delivery_test.go`, `orders_test.go`
- `backend/internal/postgres/product.go`, `product_test.go`, `product_admin.go`, `product_admin_test.go`, `cart_test.go`, `order_test.go`
- `backend/internal/seed/seed.go`, `seed_test.go`
- `backend/internal/testhelper/postgres.go`, `backend/cmd/server/main.go`
- `docs/API.md`, `docs/DATABASE.md`, `docs/ARCHITECTURE.md`, `docs/TEST_PLAN.md`, `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-170.md`
- `e2e/tests/main-scenario.spec.ts`, `e2e/tests/admin.spec.ts`

## Запрещено (forbidden)
- Frontend (`frontend/**`) — публичный показ цены с НДС и админ-форма — TASK-171/TASK-172 (тип `price_byn_vat_minor` меняется в 171; admin-форма временно отправляет игнорируемое поле — это допустимо).
- Контракты вне объёма D-039: §5.9 (`settings/public`), §5.6–5.8, §6.9–6.11, §6.12–6.21; поведение доставки/самовывоза (D-030), отзывы, uploads, SEO.
- Новые ключи настроек, кроме `vat_rate_percent`; хранение цены с НДС в БД; раздельная строка НДС в заказе.
- `scripts/**`, `docs/DEVELOPMENT_PLAN.md` (этап уже спланирован), `docs/DECISIONS.md` (решение D-039 принято; при необходимости уточнения — отдельной правкой с записью в отчёт), `docs/archive/**`, deploy/прод.

## Критерии готовности (acceptance criteria)
- [ ] `price_byn_vat_minor` вычисляется как half-up `price_byn_minor × (100 + vat_rate_percent) / 100` (целочисленно) и отдаётся в ответах §5.2/§5.3/§6.5–6.8 как число (не `null`); в запросах POST/PATCH товара поля нет.
- [ ] Ставка `vat_rate_percent` — настройка: валидация целое 0…100 (§6.23/§9), чтение/запись через `GET/PATCH /api/admin/settings`, seed = 10; `settings/public` не изменился.
- [ ] Все серверные расчёты (корзина, §5.4, §5.5, самовывоз) используют цену с НДС; `order_items.unit_price_minor`/`line_total_minor` — с НДС; старые заказы не меняются.
- [ ] Миграция `000003` up/down работает на чистой БД; после up колонки `price_byn_vat_minor` нет; в `backend/internal/postgres` и `seed` нет ссылок на неё.
- [ ] `API.md`, `DATABASE.md`, `ARCHITECTURE.md` обновлены по D-039; примеры §5.4/§5.5 пересчитаны (242000/3025000/3036563).
- [ ] Backend unit + integration зелёные; фронтенд-тесты и сборка не сломаны (frontend не менялся); `make verify` — PASS.
- [ ] `make e2e` — PASS с новыми суммами (обновлены два spec-файла).
- [ ] Отчёт в брифе заполнен; краткая запись в `docs/CHANGELOG.md`; `docs/TASKS.md` — статус TASK-170.

## Команды проверки
```bash
# в WSL, login-shell
cd backend && gofmt -l . && go vet ./... && go test ./internal/domain/... ./internal/usecase/... ./internal/httpapi/... ./internal/postgres/... ./internal/seed/...
make migrate-up && make migrate-version      # version=3 dirty=false
make migrate-down && make migrate-version    # version=2
make migrate-up
make verify
make e2e
# точечно (пример): go test ./internal/domain/ -run 'VAT|Cart|Money'
```

## Ожидаемый результат
- В БД нет колонки `price_byn_vat_minor`; есть настройка `vat_rate_percent=10`.
- API отдаёт вычисленную цену с НДС; серверный пересчёт и снапшоты заказа — по цене с НДС; примеры контрактов пересчитаны.
- TASK-171 может показывать `price_byn_vat_minor` как цену покупателя (число, не `null`); TASK-172 — вводить цену без НДС и показывать вычисленную с НДС.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `gofmt -l .` / `go vet ./...` / `go test -count=1 ./...` (WSL, включая postgres-интеграцию); `make migrate-up` → `make migrate-version` (3) → `make migrate-down` (2) → `make migrate-up` (3); `make verify`; `make e2e`.
- Результаты: PASS. Backend unit+integration зелёные (в т.ч. новые: `Money.WithVATPercent`/`Product.WithVATRate`, `vat_rate_percent` 0…100, `CalcCartLine`/снапшот с НДС, миграция `000003` up/down, seed `vat_rate_percent=10`, смена ставки 10→20 в БД); `make verify` — PASS (frontend не менялся: 317 Vitest, lint/typecheck/build); `make e2e` — 13 passed (суммы 3025000/11563/3036563, unit 242000, отображаемый итог 30 365,63 BYN); миграции dev-БД: 2→3→2→3 dirty=false.
- Известные проблемы: frontend продолжает показывать цену без НДС/превью по `price_byn_minor` — устранение в TASK-171/TASK-172 (по плану этапа); `make e2e` проверяет серверный итог, пометка «с НДС» появляется в TASK-171.
