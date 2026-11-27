# TASK-041 — Серверная валидация/пересчёт корзины

- **Статус:** IN_PROGRESS
- **Этап:** 4
- **Зависимости:** TASK-040 (формат items `{product_id, area_m2}`), TASK-021 (Money), TASK-022 (ProductRepository)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §12, §16 (сервер пересчитывает всё по БД), §40 (инварианты: подмена цены/тарифа невозможна, несуществующий/неактивный товар не может попасть в заказ), API.md §3–4 (errors §26, формулы §4), D-004.

## Необходимые тесты (§39–40)
- Unit (domain): валидация items (пусто, >50, дубли, `product_id` ≤ 0, площадь ≤0/NaN/Infinity/>100000/более 3 знаков) → `ValidationError` с полем-контекстом; формулы §4 для строки (quantity=ceil, weight=round_half_up(…,3), line_total=round_half_up(area×price)) на целочисленной арифметике; суммы (products_total=Σ lines, total_weight=Σ, total_area=Σ).
- Unit (usecase, fake repository): пересчёт по данным из «БД»; отсутствующий в БД товар → ошибка; неактивный товар → ошибка (без раскрытия причин); ввод клиента не содержит ценовых полей (структурно, §40).
- Integration (реальный PostgreSQL): `GetByIDs` (все статусы, пустой срез); пересчёт корзины против БД: изменение цены в БД между вызовами меняет результат (цена берётся из БД, не от клиента — §40 «подмена цены невозможна»); неактивный/несуществующий товар → ошибка; пример §5.4 (12.5 м² → quantity 1513, weight 1537.5, line 2750000).
- Regression: `go vet` + все Go-тесты, `make verify`.

## Цель
Серверный сервис пересчёта корзины: принимает ТОЛЬКО `items: [{product_id, area_m2}]` (API.md §5.4), валидирует по §9, читает товары из БД, считает строки/итоги по формулам §4. Используется на этапах 5–6 в `POST /api/delivery/quote` и `POST /api/orders` (без изменения замороженного контракта). Подмена цены/тарифа клиентом невозможна: полей цены/тарифа в запросе нет, а расчёт — только по БД.

## Контекст (только релевантное!)
- §12/§16: при оформлении сервер обязан повторно проверить все цены и характеристики по БД; значения клиента игнорируются/отсутствуют в запросах (API.md §4).
- API.md §4 формулы: `quantity=ceil(area×pcs_per_m2)`, `weight_kg=round_half_up(area×weight_per_m2, 3)`, `line_total_minor=round_half_up(area×price_byn_minor)`, `products_total_minor=Σ line_total_minor`, `total_weight_kg=Σ weight_kg`; `items` 1…50 без дублей; `area_m2` > 0, ≤ 100000, ≤3 знаков; неактивный/несуществующий товар — ошибка 400 **без раскрытия** (§5.4).
- errors §26: `400 VALIDATION_ERROR` с `details {поле: сообщение}`; для не-полевых — `{"reason": "..."}` — применимо к items.
- D-004, D-009: деньги — целые копейки, half-up; сервер — источник истины.
- Тарифы/доставка (заказ, quote) — этапы 5–6; здесь только пересчёт корзины (товары+вес+сумма), чтобы этап 4 был зелёным и инварианты §40 были покрыты тестами.

## Входные данные
- `backend/internal/domain/money.go` (Money, half-up), `domain/product.go`, `repository/product.go` (порт), `postgres/product.go` (scanProducts), `usecase/product.go` (стиль usecase), `testhelper/postgres.go` (интеграционные тесты), `postgres/product_test.go` (паттерн).

## Разрешено изменять (allowed files)
- `backend/**` (новые: `domain/cart.go`, `usecase/cart.go`, тесты; правки: `domain/money.go`+test, `repository/product.go`, `postgres/product.go`+test), `docs/TEST_PLAN.md`, `docs/ARCHITECTURE.md` (D-013), `docs/DECISIONS.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/tasks/TASK-041.md`

## Запрещено (forbidden)
- Менять контракты (API.md/DATABASE.md заморожены), frontend; добавлять endpoint'ы (quote/orders — этапы 5–6); float64 для денег; принимать от клиента цены/веса/тарифы (полей в DTO нет); заглушки/TODO.

## Критерии готовности (acceptance criteria)
- [ ] `domain.CartItemInput` содержит только `ProductID`+`AreaM2`; `domain.ValidateCartItems` возвращает `ValidationError` (details §26) по всем правилам §9 (пусто/≥50/дубли/id/площадь/знаки).
- [ ] `domain.CartSummary`: строки (product_id, name, size, pcs, weight_per_m2, area, quantity, weight_kg, unit_price_minor, line_total_minor) + `products_total_minor`, `total_weight_kg`, `total_area_m2`; формулы §4 на целочисленной арифметике (милли-площадь/милли-вес), пример §5.4 сходится.
- [ ] `usecase.CartUsecase.Recalculate`: валидация → `GetByIDs` → маппинг; отсутствующий/неактивный товар → `ValidationError` без раскрытия; итоги = Σ строк.
- [ ] `repository.ProductRepository.GetByIDs` + реализации: один запрос `id = ANY($1)`, включает неактивные (проверка в usecase).
- [ ] Unit+integration тесты — PASS; инварианты §40 (подмена цены, неактивный/несуществующий товар) покрыты фактически.
- [ ] `go vet ./... && go test ./...`, `gofmt -l`, `make verify` — PASS; отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && gofmt -l . && go vet ./... && go test ./..."
# интеграционные тесты — против gabbro_test на localhost:5433 (docker compose up -d db; см. README/TEST_PLAN)
```

## Ожидаемый результат
- Сервис пересчёта корзины готов и под тестами; этапы 5–6 подключают его в `/api/delivery/quote` и `/api/orders` без изменения контрактов.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt -l`, `go vet ./...`, `go test ./...` (unit + integration против PostgreSQL `gabbro_test` на localhost:5433)
- Результаты: PASS — `domain.ValidateCartItems` (1…50, дубли, product_id, площадь: 0/отрицательная/NaN/Inf/>100000/4 знака; границы 0.001/100000/12.345), `domain.CalcCartLine` на целочисленной арифметике (пример §5.4: 1513 шт / 1537.5 кг / 2750000 коп; half-up веса 0.3705→0.371; ceil количества), `domain.SummarizeCart` (суммы без float-шума), `Money.MultiplyFraction`. `usecase.CartUsecase.Recalculate`: читает цену из репозитория на каждом вызове (изменение цены в «БД» меняет итог), неактивный/несуществующий товар → `ValidationError` без раскрытия, валидация отсекает до БД, ошибки БД не маскируются. `GetByIDs` — один запрос `= ANY($1::bigint[])`, включает неактивные, пустой вход → nil. Integration: цена из БД (UPDATE 220000→100000 → итог 1250000); неактивный/несуществующий товар — ошибка; две позиции — итоги 5 350 000 коп / 4127.5 кг. Инварианты §40 (подмена цены/тарифа — полей нет структурно; неактивный/несуществующий товар) покрыты фактически. Endpoint'ы не добавлялись (quote/orders — этапы 5–6, контракт заморожен; решение D-013).
- Известные проблемы: нет.