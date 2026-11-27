# TASK-260 — Демо-профиль «Москва»: рыночный модуль, «₽» в отображении, тексты, баннер «тестовый сайт», noindex, URL справочника (frontend)

- **Статус:** DONE 2026-09-20
- **Этап:** 28
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Frontend React/TS (§7: контент — данные в модулях, не в JSX); build-time env через `import.meta.env` (образец — `shared/lib/metrica.ts`, D-048); Vitest.

## Необходимые тесты (§39–40)
- Unit-тесты: рыночный модуль (дефолт BY / профиль moscow), формат денег (суффикс «BYN»/«₽»), тексты контента (в moscow-профиле нет слов «Беларус»/«Борисов»/«республике», есть «Москв»), баннер (есть на публичных, нет на /admin), noindex-мета.
- Существующие тесты/e2e проходят БЕЗ изменений (профиль по умолчанию — прежнее поведение).

## Цель
Ввести build-time демо-профиль `VITE_DEMO_PROFILE=moscow` (D-050): при активном профиле публичный сайт отображается как рынок Москвы (валюта «₽», тексты «Москва/Московская область», баннер «тестовый сайт», noindex), при пустом — поведение байт-в-байт прежнее. Прод не затрагивается.

## Контекст (только релевантное!)
- D-050 (новое): демо-профиль только для стенда `45.144.179.134.sslip.io`; деньги — только отображение (D-003 не меняется, minor units те же); откат = выпуск без профиля.
- D-048 — образец build-time env (метрика): паттерн «пустое значение = фича выключена», no-op в тестах.
- Контракты API.md/DATABASE.md не меняются; деньги с сервера — minor units (D-003/D-039), суффикс — чистое представление.
- Тексты живут в §7-модулях: `shared/content/site.ts`, `seo.ts`, `about.ts`, `delivery.ts`, `home.ts`, `pageHero.ts`; склад-фолбэк — `features/delivery/config.ts` (VITE_WAREHOUSE_LAT/LON, label «Склад (г. Борисов)»); справочник — `features/delivery/lib/addressHints.ts` (`SETTLEMENTS_URL = '/data/settlements-by.json'`); меты страниц — `shared/lib/usePageMeta.ts`.
- Контакты в шапке/подвале приходят из настроек БД (TASK-143/D-031) — здесь НЕ меняются (их поменяет TASK-261/263).
- Валидация телефона на бэкенде допускает +7 (9–15 цифр) — изменений не нужно.

## Входные данные
- `frontend/src/shared/lib/money.ts` — `formatBynFromMinor` (суффикс « BYN» зашит).
- `frontend/src/shared/content/*.ts` — тексты с упоминаниями «Беларус/Беларусь/Борисов/республике» (см. grep по этим словам).
- `frontend/src/features/delivery/config.ts` — `WAREHOUSE.label = 'Склад (г. Борисов)'`.
- `frontend/src/features/delivery/lib/addressHints.ts` — константа `SETTLEMENTS_URL`.
- `frontend/src/pages/admin/AdminTariffsPage.tsx`, `AdminProductEditPage.tsx` — подписи «BYN».
- Образец env-модуля: `frontend/src/shared/lib/metrica.ts`; e2e-инфраструктура Playwright — `e2e/`.

## Разрешено изменять (allowed files)
- `frontend/src/shared/content/market.ts` (новый) + `market.test.ts`.
- `frontend/src/shared/lib/money.ts` (+ тест), `frontend/src/shared/lib/usePageMeta.ts` (+ тест).
- `frontend/src/shared/content/site.ts`, `seo.ts`, `about.ts`, `delivery.ts`, `home.ts`, `pageHero.ts` — подключение рыночного модуля (BY-тексты остаются дефолтом).
- `frontend/src/features/delivery/config.ts`, `frontend/src/features/delivery/lib/addressHints.ts` (+ тесты).
- `frontend/src/shared/ui/DemoBanner.tsx` (новый) + тест; подключение в публичном layout/роутере (кроме `/admin`) — `frontend/src/app/Layout.tsx`.
- `frontend/src/pages/admin/AdminTariffsPage.tsx`, `AdminProductEditPage.tsx`, `frontend/src/features/admin/lib/form.ts` — подписи/сообщения «BYN» из рыночного модуля.
- `frontend/src/index.css` — стили баннера `.demo-banner` (в объёме правки нет ничего другого).
- `frontend/src/pages/CartPage.tsx`, `CheckoutPage.tsx` — замена жёсткого «0 BYN» в блоке самовывоза на `formatBynFromMinor(0)` (иначе в профиле оставался BYN).
- `frontend/.env.example` (или `.env.example` в корне — как принято в репо): `VITE_DEMO_PROFILE=`, `VITE_SETTLEMENTS_URL=` с пояснениями.
- `docker/Dockerfile.backend`, `docker-compose.prod.yml` — passthrough build-arg `VITE_DEMO_PROFILE`, `VITE_SETTLEMENTS_URL` (по образцу `VITE_YM_COUNTER_ID`, D-048).

## Запрещено (forbidden)
- Backend (кроме двух build-файлов выше — только passthrough env), миграции, `API.md`/`DATABASE.md`, контракты.
- Настройки seed/админ-логика (это TASK-261), `deploy.sh` (TASK-263), справочник-генератор (TASK-262).
- Прод-деплой, смена расчётов денег (D-003/D-004/D-039), тексты e2e-сценариев.
- Удаление/искажение BY-вариантов контента (нужны для отката).

## Критерии готовности (acceptance criteria)
- [ ] `VITE_DEMO_PROFILE=` (пусто): все строки контента/денег идентичны текущим; `make verify` и `make e2e` зелёные без правок e2e.
- [ ] `VITE_DEMO_PROFILE=moscow`: во всех публичных отображениях денег суффикс «₽» (каталог, калькулятор, корзина, checkout); в админке подписи полей — «₽».
- [ ] В moscow-профиле публичные тексты не содержат «Беларус»/«Беларусь»/«Борисов»/«республике» (unit-тест перебором контентных модулей); метки на «Москв…» присутствуют.
- [ ] Баннер «Тестовый демонстрационный сайт: заказы не выполняются, оплата не принимается» виден на публичных страницах и отсутствует на `/admin`; в тестовом режиме и без профиля не рендерится.
- [ ] В moscow-профиле `usePageMeta` ставит `<meta name="robots" content="noindex, nofollow">` на всех публичных страницах.
- [ ] `SETTLEMENTS_URL` берётся из `VITE_SETTLEMENTS_URL` (дефолт прежний `/data/settlements-by.json`); при недоступном файле подсказки просто не работают, форма адреса не ломается (graceful).
- [ ] `WAREHOUSE.label` в moscow-профиле — «Склад (г. Москва)» (координаты придут из настроек БД; фолбэк-числа менять не обязательно).
- [ ] `make verify` зелёный; unit-тесты новых модулей проходят в обоих режимах.

## Команды проверки
```bash
make verify
# точечно:
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/frontend && npx vitest run src/shared/content/market.test.ts src/shared/lib/money.test.ts"
VITE_DEMO_PROFILE=moscow npm --prefix frontend run build   # сборка с профилем не падает
```

## Ожидаемый результат
- Появился переключаемый рыночный профиль: `moscow` → сайт «как для Москвы» (₽, тексты, баннер, noindex, подсказки-URL), пусто → прежний сайт. TASK-261/262/263 используют эти env; откат — выпуск без профиля.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-20**
- Команды: `make verify` — PASS (Vitest **397 passed**, 56 файлов — было 379/53; Go unit+integration; сборка); `make e2e` — **21 passed** (без правок e2e, дефолтный профиль = прежнее поведение); точечно — `vitest run` новых тестов (43 passed); `VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=... npm run build` — OK (в статике есть «Тестовый демонстрационный сайт», «noindex, nofollow», «Москве и Московской области»).
- Результаты:
  - Новый `shared/content/market.ts`: профиль `VITE_DEMO_PROFILE` (пусто = BY), `moneySuffix`/`currencyLabel`, `marketText`/`marketValue`/`marketDeep`, `robotsContent`, текст баннера; значение читается при каждом вызове (тестируется `vi.stubEnv`).
  - Деньги: `formatBynFromMinor` — суффикс из рыночного модуля (числа те же, D-003/D-039 не тронуты).
  - Тексты §7 (`site`, `seo`, `about`, `delivery`, `home`, `pageHero`) прогнаны через `marketDeep`; BY-варианты остались дефолтом. `delivery/config` — метка «Склад (г. Москва)»; `addressHints` — `SETTLEMENTS_URL` из `VITE_SETTLEMENTS_URL` (дефолт прежний, ошибка загрузки graceful).
  - `usePageMeta` — `noindex, nofollow` в профиле; `DemoBanner` + подключение в `Layout` (публичные маршруты; `/admin` — отдельная ветвь) + стили `.demo-banner`.
  - Админка: подписи «BYN» → `currencyLabel()` в `AdminProductEditPage`/`AdminTariffsPage`/`form.ts`.
  - Довесок после ревью: жёсткий текст «0 BYN» в блоках самовывоза `CartPage`/`CheckoutPage` заменён на `formatBynFromMinor(0)` — иначе в профиле оставался единственный BYN (нашёл смоук-сценарий).
  - Build-time: `docker/Dockerfile.backend` и `docker-compose.prod.yml` — build-args `VITE_DEMO_PROFILE`, `VITE_SETTLEMENTS_URL`; `.env.example` — пустые значения с пояснениями.
  - Тесты: `market.test.ts` (5), `contentMoscow.test.ts` (3 — перебор всех контентных модулей на отсутствие «Беларус/Борисов/республик»), `DemoBanner.test.tsx` (2), дополнения `money`/`usePageMeta`/`AppRoutes`/`addressHints`.
- Известные проблемы: `noindex` и тексты меты ставятся `usePageMeta` при монтировании (SPA, D-019) — в сыром HTML `index.html` до JS остаётся BY-дефолт; смоук TASK-263 проверяет отрендеренный DOM (Playwright). Не блокирует: демо-стенд — SPA, для ботов SEO-режим демо не важен (`noindex`).
