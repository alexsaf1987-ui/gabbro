# TASK-115 — Карта: убрать логотип Leaflet из атрибуции

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Leaflet API (`attributionControl.setPrefix`), React-обёртка карты.
- Vitest + Testing Library (jsdom, мок Leaflet не требуется для простой проверки конфигурации — использовать существующий подход теста `DeliveryMap.test.tsx`).

## Необходимые тесты (§39–40)
- `frontend/src/features/delivery/components/DeliveryMap.test.tsx`: карта создаётся, атрибуция OSM присутствует; префикс Leaflet отключён.
- e2e: существующий сценарий с картой (выбор точки) — PASS, карта не ломается.

## Цель
Убрать из плашки атрибуции в правом нижнем углу карты логотип/иконку Leaflet (владелец называет его «флаг»), сохранив обязательную атрибуцию карт «© OpenStreetMap».

## Контекст (только релевантное!)
- Замечание владельца: скриншот `Downloads/Screenshot 2026-09-17 192725.png`, обведена плашка «Leaflet | © OpenStreetMap» — «отсюда надо убрать флаг!».
- Текущее: `frontend/src/features/delivery/components/DeliveryMap.tsx` — `L.tileLayer(OSM_TILE_URL, { attribution: OSM_ATTRIBUTION, maxZoom: 19 })`; `OSM_ATTRIBUTION` (`config.ts`) = ссылка «© OpenStreetMap»; к «© OpenStreetMap» Leaflet добавляет свой префикс `Leaflet` (логотип) в `attributionControl`.
- D-006/§13.1: тайлы — OSM; атрибуция OpenStreetMap обязательна (лицензия ODbL), убирать её нельзя; собственный префикс библиотеки — не обязателен.
- D-024: стилистика карты не меняется; никаких новых зависимостей.

## Входные данные
- `frontend/src/features/delivery/components/DeliveryMap.tsx`, `DeliveryMap.test.tsx`, `config.ts`.
- `frontend/src/index.css` — стили `.leaflet-control-attribution` (если требуются точечные правки).

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/DeliveryMap.tsx`, `DeliveryMap.test.tsx`
- `frontend/src/features/delivery/config.ts` (только `OSM_ATTRIBUTION`, если нужно)
- `frontend/src/index.css` (точечно `.leaflet-control-attribution`, при необходимости)
- `tmp/` — скриншоты приёмки

## Запрещено (forbidden)
- Убирать/скрывать ссылку «© OpenStreetMap» (нарушение лицензии и §13.1).
- Менять тайл-сервер, координаты склада, стоимость доставки, бэкенд/контракты.
- Новые зависимости/CDN, тёмная тема карты, кастомные контролы.

## Критерии готовности (acceptance criteria)
- [ ] В плашке атрибуции карты нет текста/логотипа/иконки Leaflet; остаётся «© OpenStreetMap» со ссылкой на copyright.
- [ ] Атрибуция не перекрывает кнопки зума и не мешает клику по карте (точка Б выбирается).
- [ ] Тест `DeliveryMap.test.tsx` проверяет: префикс Leaflet отключён (`setPrefix('')` или эквивалент), OSM-атрибуция присутствует; PASS.
- [ ] Скриншоты карты до/после — `tmp/design-compare/etap11/map-attribution.png` (правый нижний угол крупно).
- [ ] `npm test -- --run`, `make e2e`, `make verify` — PASS.

## Команды проверки
```bash
cd frontend && npm test -- --run
cd .. && make e2e
make verify
# визуально: /delivery — плашка в правом нижнем углу карты
```

## Ожидаемый результат
- Плашка содержит только «© OpenStreetMap»; владелец подтверждает отсутствие «флага»; лицензионная атрибуция сохранена.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `cd frontend && npx vitest run src/features/delivery/components/DeliveryMap.test.tsx`; `bash tmp/design-compare/shot-map.sh` (снимки «до/после»); `make e2e`; `make verify`.
- Результаты: `DeliveryMap.tsx` — `map.attributionControl.setPrefix('')` (префикс/логотип Leaflet убран); плитки по-прежнему с `OSM_ATTRIBUTION` («© OpenStreetMap» со ссылкой на copyright, лицензия ODbL). Скриншоты: до — «Leaflet | © OpenStreetMap» (`map-attribution-before.png`), после — «© OpenStreetMap» (`map-attribution.png`); `map-before.png`/`map-after.png`. Тест DeliveryMap — 4 PASS (проверяет `setPrefix('')` и OSM-атрибуцию); `npm test -- --run` в составе verify — PASS; `make e2e` — 9 passed.
- Известные проблемы: нет (клик по карте/выбор точки Б и кнопки зума не затронуты).
