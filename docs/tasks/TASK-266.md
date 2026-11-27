# TASK-266 — Склад доставки: координаты из настроек §5.9 (backend, D-052)

- **Статус:** DONE 2026-09-21
- **Этап:** 29
- **Зависимости:** none (TASK-267 параллельно; TASK-268 — после обоих)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go (usecase/DI), понимание D-004 (расчёт на сервере), D-005 (настройки — источник склада), D-052.

## Необходимые тесты (§39–40)
- Unit (`usecase`): `Quote` использует координаты склада из `WarehouseSettings` (а не env-конфиг); fallback на env-конфиг, если настройки недоступны (ошибка) или координаты невалидны; существующие тесты без настроек — прежнее поведение (`router.from == testWarehouse`).
- Integration/httpapi не меняются (источник данных — тот же `settings`); `make verify` зелёный.

## Цель
Устранить дефект D-052: `DeliveryUsecase` берёт точку А маршрута из env-конфига (`WAREHOUSE_LAT/LON`, seed Борисов) и игнорирует настройки §5.9 — на демо-профиле «Москва» маршрут считался от Борисова (659,7 км до Мытищ) при московском складе в настройках. Источником сделать настройки (§5.9, D-005), env-конфиг — fallback.

## Контекст (только релевантное!)
- D-005: «Контакты/адрес/координаты склада — настраиваемые в админке»; `GET /api/settings/public` §5.9 уже отдаёт `warehouse.lat/lon` из `settings`.
- D-052 (новое): единый источник точки склада для расчёта доставки и карты — настройки §5.9; env-конфиг — fallback (прод: seed Борисов = env, видимых изменений нет).
- `OrderUsecase` для самовывоза уже читает настройки через интерфейс `WarehouseSettings` (`usecase/order.go`, `pickupWarehouse`); `deliveryUC` в `cmd/server/main.go` собирается с `domain.Coordinates{cfg.WarehouseLat, cfg.WarehouseLon}`.
- Контракты `API.md`/`DATABASE.md` не меняются (те же `settings`, ответ §5.4 прежний).

## Входные данные
- `backend/internal/usecase/delivery.go` — `DeliveryUsecase` (`warehouse`, `Quote`), `NewDeliveryUsecase`.
- `backend/internal/usecase/order.go` — интерфейс `WarehouseSettings` (в том же пакете).
- `backend/cmd/server/main.go` — сборка `deliveryUC` и `adminSettingsUC`.
- `backend/internal/usecase/delivery_test.go` — `fakeRouter` (фиксирует `from`/`to`), `testWarehouse`, `newDeliveryUsecase`.
- `backend/internal/usecase/admin_settings.go` — `AdminSettingsUsecase.Get` (реализует `WarehouseSettings`).

## Разрешено изменять (allowed files)
- `backend/internal/usecase/delivery.go` (+ `delivery_test.go`) — поле/метод `WithWarehouseSettings`, выбор координат склада.
- `backend/cmd/server/main.go` — проброс `adminSettingsUC` в `deliveryUC`.
- `docs/tasks/TASK-266.md`, `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md` — отчёты/реестр.

## Запрещено (forbidden)
- `API.md`/`DATABASE.md`, миграции, httpapi, frontend, Nominatim/viewbox, изменение поведения прода при совпадающих настройках/конфиге.
- Секреты в репо; изменение контракта `POST /api/delivery/quote` §5.4.

## Критерии готовности (acceptance criteria)
- [ ] `Quote` вызывает `router.Route` с координатами из `WarehouseSettings` (тест: настройки Москва → `router.from` = Москва).
- [ ] Настройки недоступны (ошибка `Get`) или координаты невалидны → fallback на env-конфиг, запрос не падает.
- [ ] `WithWarehouseSettings` не задан (существующие вызовы) → прежнее поведение (`testWarehouse`); все существующие unit-тесты зелёные без правок семантики.
- [ ] `make verify` зелёный.

## Команды проверки
```bash
make verify
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && go test ./internal/usecase/... -run TestDelivery -count=1 -v"
```

## Ожидаемый результат
- Маршрут/стоимость доставки считаются от склада из настроек §5.9; смена координат в админке влияет без перезапуска. TASK-267 берёт те же координаты для карты.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-21**
- Команды: `gofmt`, `go vet ./...`, `go test ./internal/usecase/... -run TestDelivery -count=1` — ok; `make verify` — PASS (Vitest 402/56, Go unit+integration); `make e2e` — 21 passed.
- Результаты:
  - `DeliveryUsecase.WithWarehouseSettings(WarehouseSettings)` — интерфейс тот же, что у `OrderUsecase` (D-030); `Quote` вызывает `router.Route` с координатами из `warehouseCoordinates(ctx)`.
  - `warehouseCoordinates`: настройки §5.9 → координаты; fallback на env-конфиг, если источник не подключён, `Get` вернул ошибку или координаты невалидны (`Coordinates.IsValid`) — доставка продолжает считаться (D-005).
  - `cmd/server/main.go`: `deliveryUC.WithWarehouseSettings(adminSettingsUC)` — смена координат склада в админке влияет на маршрут без перезапуска.
  - Тесты: `TestDeliveryQuoteUsesWarehouseFromSettings` (Москва из настроек → `router.from` Москва), `TestDeliveryQuoteFallsBackToConfigWarehouse` (ошибка настроек/невалидные координаты → env-конфиг); `TestDeliveryQuoteExample` без настроек — прежний `testWarehouse`, все существующие тесты зелёные.
- Известные проблемы: нет. Viewbox Nominatim остаётся из env-конфига (клиент создаётся на старте) — вне объёма D-052.
