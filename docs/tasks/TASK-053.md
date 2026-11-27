# TASK-053 — Leaflet UI (карта, точка Б, расчёт доставки)

- **Статус:** DONE
- **Этап:** 5
- **Зависимости:** TASK-051 (`POST /api/delivery/quote`), TASK-052 (`GET /api/delivery/geocode`), TASK-040 (cartStore), TASK-031 (money/calc)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §13 (Leaflet + OSM, точка А — склад из конфигурации, точка Б — клик/адрес, Nominatim), §13.4 (стоимость только с сервера), §15, §40 (ложная цена невозможна), API.md §5.4/§5.10, §26 (коды ошибок в UI), D-004/D-006/D-012.

## Необходимые тесты (§39–40)
- Unit (lib): валидация координат, форматирование расстояния, разбор ошибок quote (OVERWEIGHT/EXTERNAL_SERVICE_UNAVAILABLE/VALIDATION).
- Unit (api): `geocodeAddress`/`fetchDeliveryQuote` — корректные URL/тело и парсинг §26 через api-клиент (fetch-моки).
- Component (DeliveryCalculator, `DeliveryMap` замокан): выбор точки на карте → «Рассчитать доставку» → стоимость/расстояние/транспорт с сервера; поиск адреса → кандидаты → выбор → точка Б; `OVERWEIGHT` — сообщение без цены; `502` — сообщение без цены; пустая корзина — подсказка.
- Component (`DeliveryMap`, `leaflet` замокан): инициализация карты, клик → `onPick(lat,lon)`, очистка при unmount.
- Regression: `npm run lint` + `npm run typecheck` + `npm test -- --run` + `npm run build`, `make verify`.

## Цель
Страница `/delivery` с картой Leaflet/OSM: склад (точка А, из конфигурации), выбор точки Б кликом или через геокодинг адреса, серверный расчёт `POST /api/delivery/quote` и отображение расстояния/транспорта/стоимости доставки/итога. Никакого расчёта стоимости на клиенте; при ошибке внешнего сервиса — понятное сообщение без цены (§13.4, §40).

## Контекст (только релевантное!)
- §13.1 Leaflet + OSM (без Google/Yandex); §13.2 координаты склада — в конфигурации; §13.3 клик по карте ИЛИ текст адреса (Nominatim); §13.4 frontend не определяет стоимость — только backend.
- API.md §5.4 quote request/response; §5.10 geocode; §26 коды ошибок; лимиты (§8).
- D-004: клиент — только превью/отображение, суммы — с сервера. D-012: Vitest + Testing Library.
- Склад (точка А): config `VITE_WAREHOUSE_LAT/LON` (заглушка до `GET /api/settings/public`, §44/D-005).

## Входные данные
- `frontend/src/shared/api/{client,types}.ts`, `shared/lib/{money,calc,cartStore}.ts`, `features/cart/api.ts`, `pages/CartPage.tsx`, `app/{AppRoutes,Layout}.tsx`, `shared/ui/Header.tsx`, `index.css`, `frontend/package.json`.

## Разрешено изменять (allowed files)
- `frontend/package.json` + `package-lock.json` (leaflet, @types/leaflet); `frontend/src/shared/api/{client,types}.ts`; `frontend/src/features/delivery/**` (новые: `api.ts`, `config.ts`, `lib/*.ts`, `components/DeliveryMap.tsx`, `components/DeliveryCalculator.tsx`, тесты); `frontend/src/pages/DeliveryPage.tsx` + `DeliveryPage.test.tsx` (новые); правки `app/AppRoutes.tsx`+test, `pages/CartPage.tsx`, `shared/ui/Header.tsx`, `index.css`, `.env.example`, `docs/tasks/TASK-053.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md`.

## Запрещено (forbidden)
- Считать стоимость доставки на клиенте; хранить цены/тарифы в localStorage; ходить фронтендом напрямую в OSRM/Nominatim; менять backend/контракты; секреты в коде; TODO/заглушки.

## Критерии готовности (acceptance criteria)
- [ ] `leaflet` + `@types/leaflet` в lockfile; `import 'leaflet/dist/leaflet.css'`.
- [ ] `/delivery`: карта OSM, маркер склада (конфиг), клик задаёт точку Б; поиск адреса через `GET /api/delivery/geocode`, выбор кандидата; кнопка «Рассчитать доставку» → `POST /api/delivery/quote`.
- [ ] Отображаются: расстояние, транспорт (название/грузоподъёмность), стоимость доставки, стоимость товаров, итог; ошибки `OVERWEIGHT`/`EXTERNAL_SERVICE_UNAVAILABLE`/`VALIDATION_ERROR` — понятные сообщения, **без** «ложной» цены.
- [ ] Из корзины есть переход на `/delivery`; пустая/недоступная корзина — подсказка.
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS; отчёт заполнен.

## Команды проверки
```bash
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
# smoke (WSL): postgres+migrate+seed+backend → /delivery → выбор точки → стоимость с сервера
```

## Ожидаемый результат
- Рабочий UI доставки; TASK-060+ (checkout) переиспользует `DeliveryCalculator`/`DeliveryMap`.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build`, `make verify`
- Результаты: PASS — leaflet+@types в lockfile; `/delivery` с картой OSM (точка А из `VITE_WAREHOUSE_*`, клик → точка Б); поиск адреса через `GET /api/delivery/geocode` (кандидаты, выбор); «Рассчитать доставку» → `POST /api/delivery/quote`; отображение расстояния/транспорта/стоимости (только с сервера); OVERWEIGHT/502/VALIDATION — сообщения без цены (§40); переход из корзины. Итого 98 Vitest-тестов (в т.ч. 22 новых: карта с моком leaflet, калькулятор, api, DeliveryPage), oxlint/tsc/build — PASS; `make verify` зелёный.
- Известные проблемы: нет.
