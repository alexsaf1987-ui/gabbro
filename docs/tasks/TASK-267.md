# TASK-267 — Карта: точка А склада из настроек §5.9 (frontend, D-052)

- **Статус:** DONE 2026-09-21
- **Этап:** 29
- **Зависимости:** none (TASK-266 параллельно; TASK-268 — после обоих)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/TS (props/эффекты Leaflet), Vitest + Testing Library; понимание D-005/D-031 (§5.9), D-042 (карта — в корзине), D-052.

## Необходимые тесты (§39–40)
- Unit: `DeliveryMap` — центр/маркер точки А из prop `warehouse`, а не из build-time `WAREHOUSE`; обновление координат после асинхронной загрузки настроек (setView/setLatLng); fallback на `WAREHOUSE` без prop.
- Unit: `DeliveryCalculator` пробрасывает `warehouse` в карту; `CartPage` передаёт координаты из `GET /api/settings/public`, при ошибке API — fallback.
- Существующие тесты/e2e зелёные (дефолт без настроек — прежнее поведение).

## Цель
Устранить дефект D-052: карта в корзине показывала точку А в Борисове (build-time `VITE_WAREHOUSE_LAT/LON`), хотя `GET /api/settings/public` отдаёт московский склад. Точку А брать из настроек §5.9 (как backend в TASK-266), fallback — конфиг.

## Контекст (только релевантное!)
- D-005/D-031: контакты/адрес/координаты склада — настройки админки, UI берёт их из `GET /api/settings/public` §5.9 (TASK-143); `CartPage` уже так получает `warehouse.address`.
- D-052 (новое): карта и расчёт используют один источник — настройки §5.9; `VITE_WAREHOUSE_*` — fallback.
- `DeliveryMap` сейчас: `L.map(center: [WAREHOUSE.lat, WAREHOUSE.lon])`, маркер А и стартовый маркер Б — `WAREHOUSE` из `features/delivery/config.ts`; `DeliveryCalculator` рендерит карту (`CartPage` — единственная точка использования).
- Контракты не меняются; ответ §5.9 прежний (`warehouse.lat/lon/address`).

## Входные данные
- `frontend/src/features/delivery/components/DeliveryMap.tsx` (+ `DeliveryMap.test.tsx` — mock Leaflet, `leafletState`).
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx` (+ тест).
- `frontend/src/pages/CartPage.tsx` (+ тест) — уже грузит `fetchPublicSettings` для адреса склада.
- `frontend/src/features/delivery/config.ts` — `WAREHOUSE` (fallback, метка из рыночного профиля D-050).
- `frontend/src/features/contact/types.ts` — `PublicSettings.warehouse {lat, lon, address}`.

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/DeliveryMap.tsx` (+ `DeliveryMap.test.tsx`).
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx` (+ `DeliveryCalculator.test.tsx`).
- `frontend/src/pages/CartPage.tsx` (+ `CartPage.test.tsx`).
- `frontend/src/features/delivery/config.ts` — только если нужен хелпер fallback (координаты/метка).
- `docs/tasks/TASK-267.md`, `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md` — отчёты/реестр.

## Запрещено (forbidden)
- Backend (TASK-266), `API.md`/`DATABASE.md`, админка, checkout (карты там нет), удаление fallback-конфига (нужен для недоступного API/D-005).
- Секреты в репо; изменение e2e-сценариев.

## Критерии готовности (acceptance criteria)
- [ ] `DeliveryMap` с prop `warehouse` центрируется и ставит точку А по этим координатам; без prop — по `WAREHOUSE` (прежнее поведение).
- [ ] При изменении prop (настройки пришли после монтирования) маркер А/центр (пока точка Б не выбрана) обновляются.
- [ ] `CartPage` передаёт в калькулятор координаты из `GET /api/settings/public`; при ошибке API — fallback `WAREHOUSE` (страница не ломается).
- [ ] `make verify` зелёный; `make e2e` без правок сценариев — PASS.

## Команды проверки
```bash
make verify
make e2e
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/frontend && npx vitest run src/features/delivery/components/DeliveryMap.test.tsx src/features/delivery/components/DeliveryCalculator.test.tsx src/pages/CartPage.test.tsx"
```

## Ожидаемый результат
- На демо карта показывает точку А в Москве (после TASK-268); на проде — Борисов, как и настройки. Fallback сохраняет работоспособность без API.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-21**
- Команды: `tsc -b`; `vitest run DeliveryMap/DeliveryCalculator/CartPage` — 44 passed; `make verify` — PASS (Vitest **402 passed**, 56 файлов — было 397/56); `make e2e` — **21 passed** без правок сценариев.
- Результаты:
  - `features/delivery/config.ts`: `warehouseFromSettings({lat,lon})` — координаты из настроек §5.9 (D-052), при невалидных/NaN — `WAREHOUSE` (fallback D-005), метка — из рыночного профиля (D-050).
  - `DeliveryMap`: prop `warehouse?: WarehouseConfig` (default `WAREHOUSE`); центр карты и маркер точки А создаются по этим координатам; эффект переносит маркер А и центр (пока точка Б не выбрана) при асинхронном приходе настроек; если точка Б уже выбрана — вид не сбивается; `appliedWarehouseRef` не дублирует `setView` на старте.
  - `DeliveryCalculator`: prop `warehouse` пробрасывается в карту; `CartPage` кладёт координаты из `GET /api/settings/public` (§5.9) в состояние и передаёт в калькулятор; при ошибке API — fallback `WAREHOUSE`.
  - Тесты: `DeliveryMap` (+3: prop-координаты, асинхронное обновление, «точка Б не сбивается»), `DeliveryCalculator` (+1: проброс), `CartPage` (+1 и расширен fallback-тест: координаты из настроек и fallback-конфиг).
- Известные проблемы: нет.
