# TASK-160 — Reverse-геокодинг: адрес подставляется после клика по карте

- **Статус:** TODO
- **Этап:** 17
- **Зависимости:** none (этап 16 желателен, но не обязателен)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go Clean Architecture (`platform/nominatim` → `usecase` → `httpapi`), rate limiting (§8), формат ошибок §26; React/Vite (клик по карте, поле адреса).

## Необходимые тесты (§39–40)
- Unit (platform): разбор ответа Nominatim `/reverse`, таймаут/HTTP-ошибка/пустой/битый JSON → `UnavailableError{nominatim}`, невалидные координаты отсекаются до HTTP.
- Unit/httpapi: `GET /api/delivery/reverse` — 200 `{lat,lon,display_name}`; 422 при невалидных координатах; 502 при недоступности; лимит 60/ч/IP (429).
- Vitest: клик по карте → запрос reverse → адрес появляется в поле; «далёкий» дом (расхождение больше порога) → адрес не подменяется, показывается сообщение; ошибка reverse → поле не портится.
- E2E: клик по карте в сценарии доставки → адрес в поле (заглушка Nominatim).
- `make verify`, `make e2e`.

## Цель
При клике по карте адрес подставляется в поле «Адрес доставки» автоматически (через обратный геокодинг), а если рядом с точкой нет адреса — честно сообщается, что адрес не определён.

## Контекст (только релевантное!)
- Решение `D-034` (принято владельцем 2026-09-17) — источник требования и границ.
- Пункт владельца: «Работае но автоматом не подставляет адрес вроде и не показывает мршрут»; ранее: «а пользователь на карте может тыкнуть на свой дом иэто даст маршрут?».
- Замеры (2026-09-17, `tmp/reverse-probe.py`): по координатам дома `54.043225, 28.085944` → `39, Комсомольская улица, Смолевичи` (есть `house_number`, `road`, `city`); **но** клик в поле `54.02, 28.1` → `18, Красная улица` (ближайший дом в километрах) ⇒ нужен порог расстояния.
- Контракты: `API.md` — **добавляется §5.11** (новый endpoint) строго по `D-034`; остальные разделы не меняются. `DATABASE.md` не меняется (координаты уже есть в заказе §2.5).
- Решения: `D-014` (timeout/кэш геокодинга), `D-032`, `D-033`, `D-034`.

## Входные данные
- `backend/internal/platform/nominatim/nominatim.go` (+тест) — клиент прямого геокодинга как образец (URL, заголовки, ошибки, кэш);
- `backend/internal/httpapi/geocode.go`, `delivery.go`, `router.go`, `ratelimit.go`; `backend/internal/usecase/geocode.go`;
- `frontend/src/features/delivery/components/DeliveryMap.tsx`, `DeliveryCalculator.tsx`, `api.ts`, `lib/errors.ts`; стили `.delivery*` в `frontend/src/index.css`;
- `docs/API.md` §5.10 (образец описания endpoint и §26).

## Разрешено изменять (allowed files)
- `backend/internal/platform/nominatim/nominatim.go` (+ `nominatim_test.go`)
- `backend/internal/usecase/geocode.go` (+тест) — метод reverse (или отдельный файл в том же пакете)
- `backend/internal/httpapi/geocode.go` (+ `geocode_test.go`), `backend/internal/httpapi/router.go` (регистрация маршрута)
- `docs/API.md` — **только добавление §5.11** по D-034
- `frontend/src/features/delivery/api.ts`, `lib/delivery.ts`, `lib/errors.ts`, `components/DeliveryMap.tsx`, `components/DeliveryCalculator.tsx` (+их тесты), `frontend/src/index.css` (блоки `.delivery*`)
- `e2e/tests/main-scenario.spec.ts`, `e2e/scripts/external-stubs.mjs` (заглушка reverse)
- `docs/CHANGELOG.md`, `docs/tasks/TASK-160.md` (отчёт), `docs/TEST_PLAN.md` (новые тесты)

## Запрещено (forbidden)
- Любые правки `docs/API.md` вне §5.11; `docs/DATABASE.md` (заморожены, D-009/D-010)
- Геометрия маршрута и линия на карте — задача TASK-161 (D-035)
- Форма checkout и обязательность полей (IN-001 — отложено владельцем)
- Увеличение лимитов §8; отказ от `countrycodes=by`; внешние API из браузера (§13.4)
- Переписывание существующего прямого геокодинга (§5.10) — только аддитивно

## Критерии готовности (acceptance criteria)
- [ ] `GET /api/delivery/reverse?lat&lon` реализован и описан в `API.md` §5.11 (200/422/502, лимит 60/ч/IP); покрыт unit/httpapi-тестами
- [ ] Клик по карте подставляет адрес в поле; проверено на реальных координатах дома в Смолевичах (`54.043225, 28.085944` → «39, Комсомольская улица…»)
- [ ] Порог «далёкого дома» работает: клик в поле не подменяет адрес, показывается «адрес не определён, уточните вручную» (порог выбран и обоснован в отчёте)
- [ ] При недоступности Nominatim пользователь видит ошибку §26, поле и уже выбранная точка Б не теряются
- [ ] `make verify` зелёный, `make e2e` PASS; прод-смоук: клик по дому → адрес в поле (Playwright-скрипт в `tmp/`)

## Команды проверки
```bash
cd backend && go test ./internal/platform/nominatim/... ./internal/usecase/... ./internal/httpapi/...
curl -sk "https://192.168.100.170/api/delivery/reverse?lat=54.043225&lon=28.085944"
cd frontend && npm test -- --run src/features/delivery
make verify
make e2e
```

## Ожидаемый результат
- Точка, выбранная на карте, сопровождается адресом-строкой (или честным сообщением, что адрес не определён).
- Контракт расширен аддитивно; следующий таск (TASK-161) переиспользует ту же страницу.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE (2026-09-18)
- **Команды:**
  ```bash
  cd backend && go test ./internal/platform/nominatim/... ./internal/usecase/... ./internal/httpapi/...
  cd frontend && npm test -- --run src/features/delivery
  make verify
  make e2e
  ```
- **Результаты:**
  - **Backend:** `nominatim.Client.Reverse` (`GET /reverse?lat&lon&format=jsonv2&accept-language=ru&zoom=18&addressdetails=1`), кэш по паре координат (ключ `reverse:lat,lon`), «рядом адреса нет» (`{"error":"Unable to geocode"}`) — честный результат `200` с пустым `display_name` и координатами запроса. Порт `ReverseGeocoder` объявлен в `usecase/geocode.go` (тип-ассерция в `NewGeocodeUsecase`), поэтому замороженный `platform.Geocoder` (D-009/D-010) не менялся. `handleReverse` (`httpapi/geocode.go`) — 200 `{lat,lon,display_name}`, 422 `VALIDATION_ERROR` для невалидных/вне диапазона координат до Nominatim; маршрут зарегистрирован в `router.go` с лимитом 60/ч (как §5.10). `API.md` §5.11 добавлен аддитивно.
  - **Frontend:** `reverseGeocode` (`api.ts`); `distanceMeters`/`isReverseResultUsable` и порог `REVERSE_MAX_DISTANCE_M = 1000` м (`lib/delivery.ts`); `DeliveryCalculator.handleMapPick` ставит точку Б сразу и подтягивает адрес; недоступность/далёкий результат → «Адрес не определён — уточните вручную», поле и точка не теряются.
  - **Порог обоснование:** реальная точка — дом (расхождение метры), «далёкий» случай из D-034 (`54.02, 28.1` → `18, Красная улица`) — километры; 1 км разделяет эти случаи с запасом на центр дороги/квартала.
  - **Тесты:** backend — reverse (успех/пусто/кэш/HTTP-ошибка/невалидные координаты) + httpapi 200/422/502; frontend — клик по карте (адрес/дальний результат/ошибка) + гаверсинус/порог; e2e — новый тест «клик по карте → адрес в поле» (заглушка `/reverse` отдаёт строковые `lat`/`lon`, как Nominatim). `make verify` — PASS, `make e2e` — **13 passed**.
- **Известные проблемы:** при «нет адреса» выбран вариант `200` с пустым `display_name` (а не `404`) — фронт показывает то же сообщение, что и для далёкого результата; при необходимости можно выделить отдельный код отдельным решением.
  - **Уточнение по порогу (прод-замер 2026-09-18):** Nominatim `/reverse` возвращает `lat`/`lon` **найденного объекта**, а не точки запроса; для контрольной точки из D-034 (`54.02, 28.1`) он вернул адрес в ~4 м, т.е. сценарий «далёкого дома» на ней не воспроизводится. Порог 1 км остаётся страховкой для случаев, когда ближайший объект действительно далеко (крупная дорога/граница/квартал) — покрыт unit-тестом `isReverseResultUsable`; сообщение «Адрес не определён» показывается только при реальном превышении порога или ошибке/пустом `display_name`.
  - **Прод-смоук (2026-09-18, 7/7 PASS, `tmp/t17-address-smoke.mjs`):** `reverse` для дома `54.043225,28.085944` → «39, Комсомольская улица… Смолевичи»; невалидные координаты → 422; клик по карте в Борисове → «2, улица 1 Мая, Борисов…» в поле; точка Б установлена; скриншот `tmp/design-compare/etap17/map-click-address.png`.
