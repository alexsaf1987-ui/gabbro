# TASK-060 — Order domain (статусы, снапшоты цен, номер заказа)

- **Статус:** DONE
- **Этап:** 6
- **Зависимости:** TASK-041 (CartUsecase/domain cart), TASK-050 (DeliveryTariff), TASK-053 (DeliveryQuote)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §16 (оформление: обязательные поля, пересчёт на сервере), §17 (заказы: статусы, состав заказа отдельно, снапшот цен), API.md §5.5/§7/§9, DATABASE.md §2.5/§2.6, §39 (unit: статусы заказов), §40.

## Необходимые тесты (§39–40)
- Unit (domain): валидные переходы статусов (`new→confirmed→in_progress→completed`, отмены) и невалидные (completed/cancelled — терминальные); валидация полей заказчика (name 2…100, phone → `+`9–15 цифр, email ≤254 с `@`, address 5…500, comment ≤2000); нормализация телефона; генерация `order_number` `^GBR-[0-9]{8}-[A-Z0-9]{6}$` (crypto/rand, уникальность).

## Цель
Доменные сущности заказа: `Order`/`OrderItem` (снапшот цен §17), статусы с валидацией переходов (§7 API.md), валидация полей §9, генерация номера заказа `GBR-YYYYMMDD-XXXXXX`. Чистый domain без БД/HTTP.

## Контекст (только релевантное!)
- §16: обязательные поля — имя, телефон, email, адрес; доп. — комментарий. Сервер пересчитывает цены/количество/вес/доставку/итог; данным клиента не доверяем.
- §17: статусы `new/confirmed/in_progress/completed/cancelled`; состав заказа хранится отдельно (`order_items`); цена позиции фиксируется на момент оформления (снапшот).
- API.md §5.5: `name` 2…100; `phone` нормализуется к `+` + 9–15 цифр; `email` ≤254 с `@`; `address` 5…500; `comment` ≤2000; `order_number` — `crypto/rand`, retry при коллизии. §7: переходы `new→{confirmed,cancelled}`, `confirmed→{in_progress,cancelled}`, `in_progress→{completed,cancelled}`, `completed→{}`, `cancelled→{}`. §9: телефон — допускаются `+`, пробелы, `-`, `(`, `)`.
- DATABASE.md §2.5/§2.6: колонки orders/order_items, CHECK `^GBR-[0-9]{8}-[A-Z0-9]{6}$`; `unit_price_minor` — цена за м² на момент заказа; `quantity = ceil(area × pcs_per_m2)`.
- D-009: `line_total_minor = round_half_up(area × price_byn_minor)`.

## Входные данные
- `backend/internal/domain/{cart,delivery,money,product}.go`, `backend/internal/usecase/cart.go` (CartLine уже несёт снапшот-поля: Name/SizeMM/PcsPerM2/WeightPerM2/UnitPriceMinor).

## Разрешено изменять (allowed files)
- `backend/internal/domain/order.go` (новый), `backend/internal/domain/order_test.go` (новый), `docs/tasks/TASK-060.md`, `docs/TEST_PLAN.md`.

## Запрещено (forbidden)
- Менять контракты (API.md/DATABASE.md), существующие domain-файлы, БД-слой, HTTP, frontend.

## Критерии готовности (acceptance criteria)
- [ ] `domain.OrderStatus` + `ValidTransitions`/`CanTransitionTo`: все переходы §7; терминальные статусы не меняются.
- [ ] `domain.ValidateCustomer(name, phone, email, address, comment)`/`NormalizePhone`: правила §9, ошибки — `*ValidationError` с полями.
- [ ] `domain.NewOrder(...)`/`OrderItem` из `CartLine` (снапшот: name/size_mm/pcs_per_m2/weight_per_m2/unit_price_minor).
- [ ] `domain.GenerateOrderNumber(now)` — `crypto/rand`, формат `GBR-YYYYMMDD-XXXXXX` (6 символов A-Z0-9), не менее 1000 генераций уникальны в тесте.
- [ ] `go test ./internal/domain/` — PASS; `go vet ./...`, `gofmt` — PASS.

## Команды проверки
```bash
cd backend && go test ./internal/domain/ -run 'TestOrder|TestGenerateOrderNumber|TestValidateCustomer|TestNormalizePhone' -v
cd backend && go vet ./... && test -z "$(gofmt -l internal/domain)"
```

## Ожидаемый результат
- TASK-061 строит usecase заказа на домене: валидация → пересчёт (CartUsecase/DeliveryUsecase) → снапшот → персистенция; статус-переходы затем использует админка (этап 7).

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go test ./internal/domain/`, `go vet ./...`, `gofmt -l`
- Результаты: PASS — `domain/order.go`: `OrderStatus` + переходы §7 (`CanTransitionTo`/`IsTerminal`), `ValidateCustomer`/`NormalizePhone` (§9), `OrderItemFromCartLine` (снапшот §17), `GenerateOrderNumber` (crypto/rand, `GBR-YYYYMMDD-XXXXXX`, 1000 уникальных); unit-тесты зелёные, gofmt/vet чистые.
- Известные проблемы: нет.