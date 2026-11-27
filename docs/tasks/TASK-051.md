# TASK-051 — OSRM-клиент (маршрут, timeout/кэш) + endpoint quote

- **Статус:** DONE
- **Этап:** 5
- **Зависимости:** TASK-050 (`DeliveryUsecase`, `platform.Router`), TASK-041 (`CartUsecase`), TASK-020 (middleware)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §13.4 (маршрут считает backend), §15 (timeout/HTTP errors/пустой ответ/валидация/не доверять клиенту/кэш/секреты), API.md §5.4 (DTO quote), §3/§26 (502 `EXTERNAL_SERVICE_UNAVAILABLE {service:"osrm"}`, 429), §8 (rate limit 60/ч), D-006.

## Необходимые тесты (§39–40)
- Unit (`platform/osrm`, httptest): успех (разбор `distance`, корректный путь `/route/v1/driving/lon,lat;lon,lat?overview=false…`), HTTP 5xx/4xx → `*platform.UnavailableError{Service:"osrm"}`, `code != "Ok"` → ошибка, пустой `routes` → ошибка, битый JSON → ошибка, таймаут → ошибка, невалидные координаты → ошибка; **кэш**: повторный одинаковый маршрут не делает второй HTTP-запрос.
- Unit (`httpapi`, rate limit): 60/час/IP, 61-й → `429 RATE_LIMITED` с `retry_after_sec`; отдельные окна ключей.
- HTTP (`httpapi`): `POST /api/delivery/quote` — успех (JSON §5.4, пример 11563/2761563), `400` items/координаты, `422 OVERWEIGHT`, `502` OSRM, `429`; неверный JSON → `400`.
- Regression: `go vet` + все Go-тесты, `make verify`.

## Цель
HTTP-адаптер OSRM (`platform/osrm`) с timeout/кэшем/валидацией и публичный `POST /api/delivery/quote`, который возвращает серверный расчёт корзины и доставки (стоимость только с сервера, §13.4). При ошибке/таймауте OSRM — `502`, никакой цены.

## Контекст (только релевантное!)
- API.md §5.4: запрос `{items:[{product_id,area_m2}], destination:{lat,lon}}`; ответ `{currency, lines[…], products_total_minor, total_weight_kg, distance_km, transport:{tariff_id,name,max_weight_kg}, delivery_total_minor, total_minor}`; ошибки `400/422/429/502/500`.
- §15: обрабатывать timeout, HTTP errors, пустой ответ; валидировать координаты; не доверять данным клиента; не падать при недоступности; кэшировать повторные запросы.
- §8: `POST /api/delivery/quote` — 60/час/IP → `429 {retry_after_sec}`.
- D-006: `OSRM_URL` в env, без ключей в исходниках.

## Входные данные
- `platform/platform.go` (`Router`, `UnavailableError`), `usecase/delivery.go`, `usecase/cart.go`, `postgres/product.go`, `postgres/delivery.go`, `httpapi/{router,handlers,errors,middleware}.go`, `config/config.go`, `cmd/server/main.go`, `httpapi/handlers_test.go` (паттерн fake-репозиториев).

## Разрешено изменять (allowed files)
- `backend/internal/platform/osrm/osrm.go` (новый) + `osrm_test.go` (новый); `backend/internal/httpapi/ratelimit.go` (новый) + `ratelimit_test.go` (новый); `backend/internal/httpapi/delivery.go` (новый) + `delivery_test.go` (новый); правки `httpapi/router.go`, `config/config.go`+`config_test.go`, `cmd/server/main.go`, `.env.example`, `docs/tasks/TASK-051.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md` (D-014).

## Запрещено (forbidden)
- Менять формулы/DTO контракта; менять OSRM-URL в коде (только env); принимать от клиента цены/тарифы; `float64` для денег; TODO/заглушки; трогать frontend (TASK-053) и Nominatim (TASK-052).

## Критерии готовности (acceptance criteria)
- [ ] `platform/osrm.Client` реализует `platform.Router`: timeout (env), кэш по паре координат (TTL), разбор `routes[0].distance`, все сбои → `*platform.UnavailableError{Service:"osrm"}`; невалидные координаты отклоняются до HTTP.
- [ ] `POST /api/delivery/quote` возвращает DTO §5.4 (пример 11563/2761563), ошибки §26 (`VALIDATION_ERROR`/`OVERWEIGHT`/`EXTERNAL_SERVICE_UNAVAILABLE`/`RATE_LIMITED`); при 502 нет поля цены.
- [ ] In-memory rate limit 60/ч/IP на quote (и geocode в TASK-052) — тест 429.
- [ ] `go vet`, `gofmt`, все Go-тесты, `make verify` — PASS; отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && gofmt -l . && go vet ./... && go test ./..."
# curl smoke: POST /api/delivery/quote (после up postgres+migrate+seed)
```

## Ожидаемый результат
- Рабочий публичный расчёт доставки; TASK-052 добавляет геокодинг, TASK-053 — Leaflet UI.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt -l`, `go vet ./...`, `go test ./...`; smoke на реальном OSRM (curl POST /api/delivery/quote)
- Результаты: PASS — `platform/osrm` (timeout 5c, кэш TTL 10 мин по паре координат, `HTTP≠200`/битый JSON/`code≠Ok`/пустые routes/таймаут → `UnavailableError{osrm}` с `Cause`; невалидные координаты до HTTP; кэш-тест: 5 запросов = 1 HTTP). `POST /api/delivery/quote` — DTO §5.4, тело ≤256 KiB, ошибки §26 (400/422/502/429); rate limit 60/ч/IP (тест 61-й → 429 + `Retry-After`). Smoke: 12.5 м² → 17.02 км (реальный OSRM), «До 5 т», доставка 12553, итог 2762553; перегруз → 422; координаты 91 → 400.
- Известные проблемы: нет.
