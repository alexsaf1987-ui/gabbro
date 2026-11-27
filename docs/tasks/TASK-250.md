# TASK-250 — Яндекс.Метрика + Вебвизор: публичные страницы, SPA-hit, админка вне счётчика (frontend)

- **Статус:** DONE 2026-09-20
- **Этап:** 27
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + react-router v7 (`useLocation`/`useEffect`), Vite-окружение (`import.meta.env`, `MODE`), Vitest + Testing Library, Playwright (перехват сети через `page.route`).
- API Яндекс.Метрики: `ym(id,'init',opts)`, `ym(id,'hit',url,{title})`, опции `webvisor/clickmap/trackLinks/accurateTrackBounce/ecommerce`.

## Необходимые тесты (§39–40)
- **unit (Vitest):** пустой `VITE_YM_COUNTER_ID` → внешний скрипт не загружается и hit'ов нет; тестовый режим (`MODE==='test'`) → no-op; непустой ID → `ym(id,'init')` вызван с `webvisor:true`; `trackPageView` шлёт `hit` с текущим URL и title; путь `/admin*` → ни загрузки скрипта, ни hit'ов.
- **e2e (Playwright, перехват `mc.yandex.ru`, без выхода в сеть):** на публичной странице запрошен `tag.js?id=<ID>`; на `/admin` запросов к `mc.yandex.ru` **нет**; переход `/` → `/catalog` отправляет hit с новым URL.
- **security-проверка (ручная, в отчёте):** поля с ПДн не попадают в записи Вебвизора (см. критерии).

## Цель
Подключить счётчик Яндекс.Метрики со счётчиком **112825339** и работающим **Вебвизором** так, чтобы аналитика собиралась только на публичных страницах (SPA-переходы считаются отдельными страницами), а страницы админки и персональные данные покупателей в Метрику не попадали.

## Контекст (только релевантное!)
- Решение — `DECISIONS.md` **D-048** (весь блок; это единственный источник требований по аналитике). Смежное: `D-049` (демо-стенд), `D-001`/`D-002` (сборка фронтенда в образ, статику отдаёт Go).
- Сниппет Метрики от владельца (2026-09-20): ID `112825339`, опции `{ssr:true, webvisor:true, clickmap:true, ecommerce:"dataLayer", referrer:document.referrer, url:location.href, accurateTrackBounce:true, trackLinks:true}` + `<noscript>`-пиксель.
- Роутинг: `frontend/src/app/AppRoutes.tsx` — публичные маршруты вложены в `<Route element={<Layout />}>`, админка (`/admin/*`) — **отдельная ветка** (`AdminRoot`/`AdminLayout`), `Layout` для неё не рендерится. Это структурная опора для исключения админки.
- Контракты: `API.md`/`DATABASE.md` **не меняются** (ID аналитики — параметр сборки, не настройка в БД). Ошибки §26 не затрагиваются.
- Текущее состояние CSS/JSX: логика — в `shared/lib` (не в JSX, §7); CSS аналитики не касается.

## Входные данные
- `frontend/src/main.tsx` — точка входа (`StrictMode` + `createRoot`).
- `frontend/src/app/Layout.tsx` — оболочка публичных страниц (Header/Footer/Outlet).
- `frontend/src/test/setup.ts` — общий setup Vitest (jsdom).
- `e2e/scripts/run-e2e.sh`, `e2e/playwright.config.ts`, `e2e/tests/public-pages.spec.ts` — контур e2e и образец стиля spec.
- Формы с ПДн: `frontend/src/features/checkout/**`, `frontend/src/features/reviews/**`, `frontend/src/features/contacts/**` (или соответствующие страницы — найти по `name=`/`label` полей «Телефон», «Имя», «Email», «Адрес»).
- Значение ID для сборки/e2e: `112825339`.
- **Проверено 2026-09-20:** Vite подхватывает `VITE_*` из `process.env` при сборке (`VITE_WAREHOUSE_LAT=55.5 npm run build` → `55.5` в бандле), поэтому `vite.config.ts` и дополнительный `define()` **не нужны** — достаточно `import.meta.env.VITE_YM_COUNTER_ID` и build-arg (TASK-251).

## Разрешено изменять (allowed files)
- `frontend/src/shared/lib/metrica.ts` (новый) и `frontend/src/shared/lib/metrica.test.ts` (новый).
- `frontend/src/main.tsx`.
- `frontend/src/app/Layout.tsx` (только вызов хука hit'ов; разметка не меняется).
- `frontend/src/features/checkout/**`, `frontend/src/features/reviews/**`, `frontend/src/features/contacts/**` — **только** атрибуты/классы исключения ПДн-полей из Вебвизора, без правки логики и вёрстки.
- `e2e/tests/metrica.spec.ts` (новый), `e2e/scripts/run-e2e.sh` (передать `VITE_YM_COUNTER_ID` dev-серверу Vite).
- `docs/ARCHITECTURE.md`, `docs/TEST_PLAN.md`, `docs/SECURITY.md`, `docs/CHANGELOG.md`.

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md`, `migrations/**`, `backend/**`.
- Админка: `frontend/src/features/admin/**`, `frontend/src/pages/admin/**`, `frontend/src/features/admin/session/**`.
- `scripts/deploy/**`, `docker-compose.prod.yml`, `docker/**`, `.env.example` (это TASK-251).
- Домены корзины/расчётов/доставки — кроме ПДн-полей форм (см. allowed).
- Любые секреты в репозитории; хардкод ID счётчика в исходниках (ID приходит из окружения сборки).

## Критерии готовности (acceptance criteria)
- [ ] Новый модуль аналитики: инициализация только при непустом `VITE_YM_COUNTER_ID` и не в тестовом режиме; вне админки; загрузка скрипта Метрики с опциями владельца (`webvisor:true` обязателен).
- [ ] SPA: на смену маршрута отправляется `hit` с новым URL и title (переходы внутри сайта — отдельные страницы в отчётах Метрики).
- [ ] `/admin*` полностью исключён: скрипт не инициализируется, hit'ы не отправляются (unit + e2e).
- [ ] Поля с ПДн (имя, телефон, e-mail, адрес доставки) не записываются Вебвизором — использованный механизм Метрики указан в отчёте.
- [ ] `make verify` зелёный; `make e2e` PASS; в `make verify` нет обращений к `mc.yandex.ru`.
- [ ] `ARCHITECTURE.md` (модуль аналитики, §4), `TEST_PLAN.md` (раздел «Этап 27») и `SECURITY.md` (третья сторона/ПДн/заметка про будущий CSP) обновлены.

## Команды проверки
```bash
# unit-тесты фронтенда (WSL)
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO/frontend && npm test -- src/shared/lib/metrica.test.ts'
# полный verify (lint + typecheck + test + build)
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
# e2e (в WSL; контур run-e2e.sh поднимает стек и заглушки)
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make e2e'
# сборка с реальным ID и проверка, что скрипт попал в статику
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && VITE_YM_COUNTER_ID=112825339 npm --prefix frontend run build && grep -rlo "mc.yandex.ru" frontend/dist/assets | head'
```

## Ожидаемый результат
- Появляется `frontend/src/shared/lib/metrica.ts` (`initMetrica`, `trackPageView`), подключённый из `main.tsx`, и хук hit'ов в `Layout.tsx`; e2e-спека `metrica.spec.ts`; обновлённые `ARCHITECTURE.md`/`TEST_PLAN.md`/`SECURITY.md`.
- Прод-образ, собранный с `VITE_YM_COUNTER_ID=112825339`, содержит счётчик в статике; собранный без переменной — не содержит (аналитика выключена).
- TASK-252 использует это для демо-выпуска.

## Отчёт (заполняется после исполнения)
- Статус: **DONE** (2026-09-20)
- Команды: `npx vitest run src/shared/lib/metrica.test.ts` (14 passed); `make verify` — PASS (Vitest **379 passed**, 53 файла; lint/typecheck/build OK); `make e2e` — **21 passed** (было 19).
- Результаты: PASS
  - `shared/lib/metrica.ts`: ID из `VITE_YM_COUNTER_ID` (пусто = выключено), инициализация из `main.tsx`, `hit` на смену маршрута из `Layout` (дедупликация URL — StrictMode и первый просмотр, который уже учёл `init`), `/admin*` исключён на уровне модуля; в тестовом режиме — no-op.
  - Поля с ПДн помечены `ym-disable-keys ym-hide-content`: checkout (имя/телефон/e-mail/адрес/комментарий), отзыв (имя/телефон/текст), обратная связь (имя/телефон/e-mail/сообщение).
  - e2e `metrica.spec.ts` (2 теста): публичная страница — `tag.js?id=99999999` запрошен, `init` с `webvisor:true`, переход `/` → `/catalog` дал отдельный hit; `/admin` — 0 запросов к `mc.yandex.ru`, 0 вызовов `ym`. Тестовый ID (`99999999`) передаётся стенду из `e2e/scripts/run-e2e.sh`, сеть перехвачена — реальный счётчик в тестах не используется.
  - Документы: `ARCHITECTURE.md` §4 (модуль аналитики), `TEST_PLAN.md` (итог), `SECURITY.md` (раздел «Аналитика: третья сторона» с остаточными рисками и заметкой про будущий CSP).
- Известные проблемы:
  - реальная запись Вебвизора и отсутствие в ней ПДн проверяются только в панели Метрики (внешняя проверка, TASK-252);
  - остаточный риск клиентского перехода в `/admin` со страницы с уже загруженным счётчиком (ссылок на админку в публичном UI нет) — зафиксирован в `SECURITY.md`;
  - пороговое предупреждение Vite о размере чанка 555 KB (было 554 KB) — не связано с таском.
