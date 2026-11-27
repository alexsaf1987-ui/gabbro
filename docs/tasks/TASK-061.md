# TASK-061 — POST /api/orders + персистенция

- **Статус:** DONE
- **Этап:** 6
- **Зависимости:** TASK-060 (order domain), TASK-051 (quote/OSRM), TASK-052 (geocode — не нужен здесь), TASK-041 (CartUsecase)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §16 (пересчёт на сервере), §18 (уведомление админу: асинхронно, не блокирует сохранение, работает без SMTP в dev, ошибки логируются), API.md §5.5/§8 (§26 ошибки), DATABASE.md §2.5/§2.6, §39 (integration: создание/чтение заказа, фиксация цены), §40 (клиент не может подменить цену/тариф; внешний API с ошибкой не даёт цену).

## Необходимые тесты (§39–40)
- Unit (domain/usecase): генерация `order_number` + retry при коллизии (репозиторий-стаб: 1-й вызов — коллизия, 2-й — успех); валидация полей §9 → 400; комментарий > 2000 → 400.
- Integration (postgres, реальная БД): создание заказа с позициями в одной транзакции; чтение по номеру; снапшот (после UPDATE price товара старый заказ не меняется); коллизия order_number → retry; каскад order_items при удалении заказа.
- Handler (httpapi): 201 по контракту §5.5; 400 (поля/items), 422 OVERWEIGHT, 502 EXTERNAL_SERVICE_UNAVAILABLE без цены, 429 (лимит 20/час/IP), 413 PAYLOAD_TOO_LARGE для тела > 256 KiB.
- Неблокирующее уведомление: mailer-стаб вызывается асинхронно, ошибка mailer не влияет на ответ 201.
- Regression: `go vet ./...`, `gofmt`, полный `go test ./...`, `make verify`.

## Цель
`POST /api/orders`: валидация §9 → пересчёт по БД (корзина + доставка через `DeliveryUsecase.Quote`) → снапшот цен в `orders`+`order_items` одной транзакцией → `order_number` с retry при коллизии → 201 по API.md §5.5; уведомление админу — асинхронно, без SMTP в dev — только лог (§18). Никакой «ложной» цены при ошибках (§40).

## Контекст (только релевантное!)
- API.md §5.5: правила полей, сервер пересчитывает всё, одна транзакция, `GRB…` = `GBR-YYYYMMDD-XXXXXX`, `crypto/rand`, retry. Ответ 201 с полями `order_number/status/currency/products_total_minor/delivery_total_minor/total_minor/distance_km/total_weight_kg/lines/created_at`. Ошибки: 400, 413, 422 OVERWEIGHT, 429, 502, 500.
- §18: уведомление асинхронно, не блокирует сохранение; ошибки логируются; без SMTP — корректная работа.
- §8: `POST /api/orders` — 20/час/IP.
- DATABASE.md §2.5/§2.6: DDL orders/order_items; уникальный `order_number` (pgcode 23505 → retry в usecase); `orders.id` BIGSERIAL.
- Order domain (TASK-060): `domain.Order/OrderItem/OrderStatus`, `ValidateCustomer`, `NormalizePhone`, `GenerateOrderNumber`.

## Входные данные
- `backend/internal/{domain/order.go (TASK-060), usecase/delivery.go, httpapi/delivery.go (DTO/декодеры/rateLimit), postgres/delivery.go (паттерн SQL), testhelper/postgres.go, config/config.go (SMTP_* уже есть), platform/platform.go}`.

## Разрешено изменять (allowed files)
- `backend/internal/domain/order.go` (дополнить статус-переходом для usecase при необходимости); `backend/internal/platform/mailer/mailer.go` (новый: SMTP/noop-mailer); `backend/internal/repository/order.go` (новый: порт); `backend/internal/postgres/order.go` (новый) + `order_test.go` (новый); `backend/internal/usecase/order.go` (новый) + `order_test.go` (новый); `backend/internal/usecase/delivery.go` (выделить `CalcQuote` для переиспользования, без изменения контракта); `backend/internal/httpapi/orders.go` (новый) + `orders_test.go` (новый); `backend/internal/httpapi/router.go`; `backend/internal/httpapi/delivery.go` (при необходимости — `ErrTooLarge`); `backend/cmd/server/main.go`; `docs/tasks/TASK-061.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md` (D-016).

## Запрещено (forbidden)
- Менять API.md/DATABASE.md и замороженные DTO §5.4; менять frontend; секреты в коде; TODO/заглушки; синхронная отправка email, блокирующая ответ.

## Критерии готовности (acceptance criteria)
- [ ] `POST /api/orders` → 201 по контракту §5.5 (все поля); заказ и позиции сохранены в одной транзакции; `order_number` формата `GBR-…` уникален (retry при коллизии).
- [ ] Подмена цены/тарифа невозможна: сервер берёт цены из БД и тарифы из БД (§40).
- [ ] OVERWEIGHT → 422 без цены; OSRM недоступен → 502 без цены; невалидные поля → 400 с details; тело > 256 KiB → 413 PAYLOAD_TOO_LARGE; лимит 20/час/IP → 429.
- [ ] Уведомление админу асинхронно (объект-нотификатор вызывается из горутины; ошибка не влияет на 201); без SMTP — лог, не ошибка.
- [ ] Integration: создание/чтение/снапшот/каскад — PASS против реального PostgreSQL.
- [ ] `go vet ./...`, `gofmt -l` пусто, `go test ./...` PASS; `make verify` — PASS.

## Команды проверки
```bash
cd backend && go vet ./... && go test ./... 
# integration (WSL): docker compose up -d postgres; создание gabbro_test; go test ./internal/postgres/ ./internal/usecase/
# smoke: migrate+seed, запуск сервера, curl POST /api/orders (пример §5.5) → 201 + строка в БД
```

## Ожидаемый результат
- Рабочий `POST /api/orders`; TASK-062 (checkout UI) отправляет форму на этот endpoint.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go vet ./...`, `go test ./...` (incl. integration против реального PostgreSQL), смоук: migrate+seed+сервер+curl `POST /api/orders` + проверка строк в БД
- Результаты: PASS — `POST /api/orders` 201 по §5.5 (пример: 2750000/11563/2761563, `GBR-20260914-8ZVTFP`); заказ+позиции одной транзакцией; retry при коллизии номера (unit: 2 коллизии → успех); 400/413/422/429/502(без цены)/500 под тестами; уведомление админу — асинхронно (`platform/mailer`: SMTP или лог в dev, ошибка не влияет на 201); integration: снапшот цены (UPDATE price → старый заказ не меняется, новый — по новой цене), каскад order_items, коллизия → откат транзакции. `make verify`-шаги (go) — PASS.
- Известные проблемы: нет.