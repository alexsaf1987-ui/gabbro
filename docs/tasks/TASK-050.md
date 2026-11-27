# TASK-050 — Delivery engine (тарифы, выбор транспорта)

- **Статус:** DONE
- **Этап:** 5
- **Зависимости:** TASK-021 (Money), TASK-041 (`CartUsecase`, `CartSummary`), TASK-012 (seed `delivery_tariffs`)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §13–§15 (доставка, тарифы, лимиты внешних API), §40 (инварианты: внешний API с ошибкой не даёт цену; перегруз → нет стандартной цены), API.md §4 (формулы), §5.4 (`POST /api/delivery/quote` DTO), §6.18–6.21 (тарифы), §26 (errors), DATABASE.md §2.9 (`delivery_tariffs`), D-004/D-005/D-006.

## Необходимые тесты (§39–40)
- Unit (domain): `Coordinates.IsValid` (NaN/Inf/lat>90/lon>180 и границы), `SelectTariff` (только активные, минимальный подходящий по весу, tie → меньший `sort_order`, затем `id`, нет подходящего), `MaxTariffWeight`, `DistanceCentiKm`/`RoundDistanceKm` (half-up 10.42), `CalcDeliveryTotalMinor` (пример §5.4: 10.42 км, база 10000, 150/км → 11563), `OverweightError`.
- Unit (usecase, fakes): валидный quote (тариф/дистанция/итоги), невалидные координаты → `ValidationError`, перегруз → `*OverweightError` (и внешний API НЕ вызывается), ошибка OSRM → пробрасывается (без цены), ошибка БД → пробрасывается.
- Integration (реальный PostgreSQL): `DeliveryTariffRepository.ListActive` — только активные, сортировка; сид-тарифы 3 шт.
- Regression: `go vet` + все Go-тесты, `make verify`.

## Цель
Чистый серверный движок доставки: по позициям корзины и координате точки Б выбрать минимальный подходящий активный тариф, посчитать расстояние (через порт `platform.Router`) и стоимость доставки/итог по формулам API.md §4; перегруз → `422 OVERWEIGHT`, невалидные координаты → `400`. Без HTTP-endpoint'ов (подключение — TASK-051/052) и без прямых вызовов OSRM (только порт).

## Контекст (только релевантное!)
- §14: категории до 1.5/5/20 т; у тарифа max_weight/base_rate/per_km/is_active; формула `база + км × ставка`; выбирается минимальный подходящий; перегруз → сообщение, стандартная цена недоступна.
- API.md §4: `distance_km = round_half_up(osrm_m/1000, 2)`; `delivery_total_minor = round_half_up(base_rate_minor + distance_km × per_km_rate_minor)`; `total_minor = products_total_minor + delivery_total_minor`; транспорт — минимальный `max_weight_kg ≥ total_weight_kg` (tie → меньший `sort_order`, затем `id`).
- API.md §5.4 пример: 12.5 м² → products 2750000, weight 1537.5, tariff id 2 «До 5 т» (base 10000, per_km 150), distance 10.42 → delivery 11563, total 2761563.
- errors §26: `OVERWEIGHT 422 {total_weight_kg, max_weight_kg}`; `VALIDATION_ERROR 400 {поле: …}`.
- D-005/D-006: тарифы — seed + админка; внешние URL — в env, кэш/timeout — в адаптерах (TASK-051/052).

## Входные данные
- `domain/cart.go` (`CartSummary`, `ValidationError`), `domain/money.go` (`Money.MultiplyFraction`, unexported `halfUp`), `domain/product.go`, `usecase/cart.go` (`Recalculate`), `repository/product.go`, `postgres/product.go`, `testhelper/postgres.go`, seed `delivery_tariffs`.

## Разрешено изменять (allowed files)
- `backend/internal/domain/delivery.go` (новый) + `domain/delivery_test.go` (новый); `backend/internal/repository/delivery.go` (новый); `backend/internal/postgres/delivery.go` (новый) + `postgres/delivery_test.go` (новый); `backend/internal/platform/platform.go` (новый — порты `Router`/`Geocoder`, `UnavailableError`); `backend/internal/usecase/delivery.go` (новый) + `usecase/delivery_test.go` (новый); `docs/tasks/TASK-050.md`; `docs/TEST_PLAN.md`; `docs/DECISIONS.md` (D-014, при необходимости).

## Запрещено (forbidden)
- Менять API.md/DATABASE.md (заморожены; аддитивное расширение — только через DECISIONS.md); реализовывать HTTP-вызовы OSRM/Nominatim здесь; добавлять endpoint'ы; `float64` для денег; TODO/заглушки; трогать frontend.

## Критерии готовности (acceptance criteria)
- [ ] `domain.DeliveryTariff`, `Coordinates.IsValid`, `SelectTariff`, `MaxTariffWeight`, `DistanceCentiKm`/`RoundDistanceKm`, `CalcDeliveryTotalMinor`, `DeliveryQuote`, `OverweightError` — реализованы на целочисленной арифметике (деньги).
- [ ] `repository.DeliveryTariffRepository` + `postgres` реализация (`is_active = TRUE`, сортировка `max_weight_kg, sort_order, id`).
- [ ] `usecase.DeliveryUsecase.Quote` — валидация координат → `CartUsecase.Recalculate` → тарифы → overweight (без вызова внешнего API) → маршрут через `platform.Router` → расчёт; ошибки не маскируются.
- [ ] Unit+integration тесты PASS, пример §5.4 (delivery 11563 / total 2761563) сходится; `gofmt`/`go vet`/`go test ./...`/`make verify` — PASS; отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && gofmt -l . && go vet ./... && go test ./..."
# интеграционные — против gabbro_test на localhost:5433 (docker compose up -d postgres)
```

## Ожидаемый результат
- Движок доставки под тестами; TASK-051 подключает OSRM-адаптер и HTTP-endpoint `POST /api/delivery/quote`, TASK-052 — Nominatim, TASK-053 — UI.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt -l`, `go vet ./...`, `go test ./...` (unit + integration против PostgreSQL `gabbro_test`)
- Результаты: PASS — `Coordinates.IsValid` (§9), `SelectTariff` (мин. подходящий по весу, tie → sort_order → id, неактивные исключены), `MaxTariffWeight`, `DistanceCentiKm`/`CalcDeliveryTotalMinor` (half-up целочисленно; пример §5.4: 10.42 км, До 5 т → 11563/2761563), `OverweightError`. `usecase.DeliveryUsecase.Quote`: невалидные координаты → `ValidationError` до БД/API; перегруз → `OVERWEIGHT` без вызова OSRM; ошибка OSRM/БД пробрасывается без цены; точка А — из конфигурации. `postgres.ListActive` — только активные, сортировка `max_weight_kg, sort_order, id` (integration PASS).
- Известные проблемы: нет.
