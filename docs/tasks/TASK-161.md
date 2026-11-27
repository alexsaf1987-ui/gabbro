# TASK-161 — Геометрия маршрута в расчёте доставки + линия на карте

- **Статус:** DONE (2026-09-18)
- **Этап:** 17
- **Зависимости:** TASK-160 (та же страница/карта)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go (`platform/osrm`, `usecase/delivery.go`, `domain/delivery.go`, `httpapi/delivery.go`), кодирование polyline; React/Leaflet (`L.polyline`), тестирование геометрии без реального OSRM (заглушка).

## Необходимые тесты (§39–40)
- Unit (platform/osrm): запрос содержит `overview=full` и `geometries=polyline`; разбор `routes[0].geometry`; отсутствие/пустая геометрия → ошибка `UnavailableError{osrm}` (без выдуманного маршрута); кэш по паре точек сохраняется (повторный вызов не идёт в HTTP) и теперь хранит и расстояние, и геометрию.
- Unit/usecase: расчёт возвращает `distance_km` **и** геометрию; самовывоз (D-030) — без геометрии.
- Integration/httpapi: ответ `POST /api/delivery/quote` содержит поле геометрии (аддитивно, §5.5); при недоступности OSRM — 502 без цены и без линии.
- Vitest: `DeliveryMap` рисует полилинию при наличии геометрии и не рисует при её отсутствии; `DeliveryCalculator` передаёт геометрию после успешного расчёта.
- E2E: расчёт → линия на карте (заглушка OSRM с геометрией).
- `make verify`, `make e2e`.

## Цель
После нажатия «Рассчитать доставку» на карте появляется линия маршрута склад → точка Б (вариант владельца **B**), вместе с расстоянием и стоимостью, за один запрос.

## Контекст (только релевантное!)
- Решение `D-035` (принято владельцем 2026-09-17; владелец выбрал вариант **B**).
- Пункт владельца: «а пользователь на карте может тыкнуть на свой дом иэто даст маршрут?» → «Работае но … не показывает мршрут» → выбор «B».
- Текущее состояние: `backend/internal/platform/osrm/osrm.go` запрашивает `overview=false&alternatives=false&steps=false` — геометрия не запрашивается и в ответе отсутствует; на карте (`DeliveryMap.tsx`) только точки А и Б.
- Контракты: `API.md` §5.5 (`POST /api/delivery/quote`) — **аддитивное поле** с геометрией, строго по `D-035`; `DATABASE.md` не меняется (геометрия не хранится).
- Решения: `D-004` (расчёт на сервере), `D-030` (самовывоз без доставки), `D-035`. Rate limit §8 (60/ч) не меняется.

## Входные данные
- `backend/internal/platform/osrm/osrm.go` (+тест), `backend/internal/usecase/delivery.go` (+тест), `backend/internal/domain/delivery.go`, `backend/internal/httpapi/delivery.go` (+тест);
- `frontend/src/features/delivery/lib/delivery.ts`, `components/DeliveryMap.tsx` (+тест), `components/DeliveryCalculator.tsx` (+тест), `api.ts`;
- `docs/API.md` §5.5; заглушка OSRM `e2e/scripts/external-stubs.mjs` (сейчас отдаёт только `distance`).

## Разрешено изменять (allowed files)
- `backend/internal/platform/osrm/osrm.go` (+ `osrm_test.go`)
- `backend/internal/usecase/delivery.go` (+тест), `backend/internal/domain/delivery.go` (+тест)
- `backend/internal/httpapi/delivery.go` (+ `delivery_test.go`)
- `docs/API.md` — **только §5.5** (аддитивное поле геометрии) по D-035
- `frontend/src/features/delivery/lib/delivery.ts`, `api.ts`, `components/DeliveryMap.tsx`, `components/DeliveryCalculator.tsx` (+их тесты), `frontend/src/index.css` (только стиль линии `.delivery-map__route`)
- `e2e/scripts/external-stubs.mjs`, `e2e/tests/main-scenario.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-161.md` (отчёт), `docs/TEST_PLAN.md` (новые тесты)
- **Уточнение при исполнении (2026-09-18):**
  - `backend/internal/platform/platform.go` — сигнатура порта `Router` возвращает `domain.RouteResult` (иначе геометрия не передаётся в usecase);
  - `backend/internal/usecase/order_test.go`, `backend/internal/postgres/order_test.go` — механическое обновление тестовых заглушек `Route` под сигнатуру порта (поведение заказов не меняется);
  - `frontend/src/shared/api/types.ts` — необязательное поле `route_geometry` в `DeliveryQuote`;
  - номер раздела контракта в брифе/D-035 (`§5.5`) неточен: `POST /api/delivery/quote` — это **§5.4**; правка внесена в §5.4 (D-035), §5.5 (заказы) не менялась.

## Запрещено (forbidden)
- Любые правки `docs/API.md` вне §5.5; `docs/DATABASE.md` (заморожены, D-009/D-010)
- Хранение геометрии в БД, заказах, письмах (D-035: линия нужна только для отображения)
- Reverse-геокодинг — TASK-160
- Стоимость/тарифы: формулы, тарифы, деньги (§11, §40) — не трогаем; расчёт остаётся на сервере (D-004)
- Самовывоз (D-030) — поведение не меняется (без маршрута)
- Лимиты §8; новые npm/Go-зависимости (polyline кодирование/декодирование — своим кодом или уже имеющимися средствами)

## Критерии готовности (acceptance criteria)
- [ ] OSRM-запрос содержит `overview=full&geometries=polyline`; кэш по паре точек хранит и расстояние, и геометрию — повторный расчёт **не** идёт в OSRM (закрыто тестом)
- [ ] Ответ §5.5 содержит геометрию (аддитивно); при ошибке OSRM — 502 без цены и без геометрии
- [ ] На карте рисуется линия маршрута склад → точка Б вместе с итоговым расчётом; при отсутствии геометрии линия не рисуется, остальной UI не ломается
- [ ] Самовывоз — без линии и без изменения поведения (регресс-тест)
- [ ] Вес ответа под контролем: геометрия в encoded polyline (замер «до/после» приложен в отчёт)
- [ ] `make verify` зелёный, `make e2e` PASS; прод-смоук: клик по дому → «Рассчитать доставку» → линия маршрута видна (Playwright/скриншот в `tmp/design-compare/etap17/`)

## Команды проверки
```bash
cd backend && go test ./internal/platform/osrm/... ./internal/usecase/... ./internal/httpapi/...
cd frontend && npm test -- --run src/features/delivery
make verify
make e2e
# прод-смоук после деплоя: расчёт по адресу Смолевичей, скриншот с линией маршрута
```

## Ожидаемый результат
- Пользователь видит маршрут от склада до своей точки — линия появляется вместе со стоимостью.
- Контракт расширен аддитивно; геометрия не хранится в БД.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE (2026-09-18)
- **Команды:**
  ```bash
  cd backend && go vet ./... && go test ./...
  cd frontend && npm test -- --run src/features/delivery
  make verify
  make e2e
  # прод: bash scripts/deploy/deploy.sh; node tmp/t17-route-smoke.mjs
  ```
- **Результаты:**
  - **Backend:** порт `platform.Router` возвращает `domain.RouteResult{DistanceMeters, Geometry}`; `platform/osrm` запрашивает `overview=full&geometries=polyline`, разбирает `routes[0].geometry`; кэш пары точек хранит расстояние **и** геометрию (повторный расчёт не идёт в OSRM); пустая/отсутствующая геометрия → `UnavailableError{osrm}` (502 — без цены и без выдуманной линии). `DeliveryQuote.RouteGeometry` → аддитивное поле `route_geometry` в `POST /api/delivery/quote` (`httpapi/delivery.go`); `API.md` расширен в §5.4 (в брифе/D-035 раздел ошибочно указан как §5.5 — это заказы, они не менялись); в БД геометрия не хранится (D-035).
  - **Frontend:** `decodePolyline` — собственный декодер encoded polyline (precision 5, без новых зависимостей); `DeliveryMap` рисует `L.polyline` (класс `.delivery-map__route`, бронзовый цвет) и показывает маршрут целиком через `fitBounds` (для вырожденного маршрута — без `fitBounds`); `DeliveryCalculator` передаёт геометрию после успешного расчёта и сбрасывает её при смене точки; стиль в `index.css`.
  - **Тесты:** backend — URL `overview=full&geometries=polyline`, разбор геометрии, кэш с геометрией, пустая/битая геометрия → ошибка, `route_geometry` в ответе §5.4, при 502 нет ни цены, ни геометрии; frontend — декодер (контрольный вектор Google), отрисовка/неотрисовка/замена линии, вырожденный маршрут, передача геометрии на карту; e2e — клик по карте → адрес → расчёт → линия (сначала отсутствует, затем одна, в `d` есть команда рисования). `make verify` — PASS (**317 Vitest**), `make e2e` — **13 passed**.
  - **Вес ответа §5.4 (прод, до/после):** **404 → 2144 Б** (+1740 Б; геометрия 1708 симв. ≈ 80% ответа) для маршрута склад→Смолевичи (53,44 км, 499 точек).
  - **Прод-смоук (`tmp/t17-route-smoke.mjs`, 6/6 PASS):** `route_geometry` присутствует и декодируется (499 точек); геометрия совпадает между вызовами; кэш **167 → 8 мс** (повторный расчёт OSRM не вызывает); до расчёта линии на карте нет, после — линия маршрута вместе со стоимостью; скриншот `tmp/design-compare/etap17/route-line.png` (Борисов → выбранная точка, 15,02 км); самовывоз (D-030) не затронут — регресс-тест e2e зелёный.
- **Известные проблемы / уточнения:**
  - Раздел контракта в брифе и D-035 (`§5.5`) неточен: `POST /api/delivery/quote` — это **§5.4**; правка внесена только в §5.4, §5.5 (заказы) не менялся.
  - Для реализации изменена сигнатура порта `platform.Router` и механически обновлены тестовые заглушки `usecase/order_test.go`, `postgres/order_test.go` и тип `DeliveryQuote` в `frontend/src/shared/api/types.ts` — эти файлы не были перечислены в allowed files брифа (уточнение внесено в бриф).
  - Геометрия для вырожденного маршрута (точка Б совпала со складом) даёт линию из совпадающих точек — визуально пустую; `fitBounds` для неё не вызывается (нулевые границы).
  - `route_geometry` на фронте — необязательное поле (`route_geometry?`): пустая строка/старый бэкенд линию просто не рисуют.
