# TASK-190 — Страница «Доставка»: информационный контент; расчёт — в оформлении заказа

- **Статус:** DONE 2026-09-18
- **Этап:** 20
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Frontend: React 19 + TypeScript 7 + Vite, react-router v7, feature-sliced (`pages`/`features`/`shared`), принцип «контент — данные, не JSX» (§7).
- Тесты: Vitest 5 + @testing-library/react (jsdom) — unit/RTL; Playwright — e2e (локально в WSL, заглушки внешних API, D-015).
- Публичные настройки: `usePublicSettings` / `GET /api/settings/public` (§5.9) + seed-fallback (D-005) — как в `Footer`/`HomePage`/`ContactsPage`.
- Действующий калькулятор доставки (`features/delivery/components/DeliveryCalculator`) остаётся в checkout без изменений (D-041, уточнение владельца 2026-09-18).

## Необходимые тесты (§39–40)
- Vitest `DeliveryPage.test.tsx` (переписать): информационные блоки (доставка собственным транспортом, классы транспорта §14, самовывоз D-030, зависимость стоимости от объёма/веса и расстояния, расчёт при оформлении заказа), контакты/склад из `GET /api/settings/public` и fallback на `siteContent`; **нет** карты/калькулятора (`.delivery-map`, кнопка «Рассчитать доставку») и **нет** блока «Состав заказа»; ссылки «Перейти в каталог» → `/catalog` и «Оформить заказ» → `/checkout`; title страницы (`usePageMeta`).
- Vitest `CartPage.test.tsx` (дополнить): ссылки «Рассчитать доставку» → `/delivery` нет; калькулятора/карты (`.delivery-map`) в корзине нет; ссылка «Оформить заказ» → `/checkout` остаётся; существующие проверки корзины (позиции/итоги/удаление/пустая корзина) зелёные.
- Vitest `AppRoutes.test.tsx`: маршрут `/delivery` по-прежнему разрешается (заголовок «Доставка») — при необходимости обновить стаб fetch под настройки.
- E2E (Playwright): `public-pages.spec.ts` — переход из меню на `/delivery`, виден заголовок и текст «доставка собственным транспортом», кнопки «Рассчитать доставку» нет; `main-scenario.spec.ts` — корзина ведёт в оформление заказа (кнопки «Рассчитать доставку» в корзине нет), расчёт доставки и основной сценарий §39 остаются зелёными.

## Цель
Сделать страницу `/delivery` информационной (контент, в т.ч. «доставка собственным транспортом», без калькулятора и состава заказа) и убрать из корзины ссылку на расчёт: расчёт доставки остаётся только в оформлении заказа (`/checkout`, существующий `DeliveryCalculator`), новый механизм не создаётся (D-041; уточнение владельца 2026-09-18).

## Контекст (только релевантное!)
- Решение **D-041** (Этап 20): страница «Доставка» остаётся в меню и содержит текст; расчёт доставки — только в оформлении заказа (checkout); в корзине калькулятора нет; новый механизм расчёта не создаётся; ссылка корзины «Рассчитать доставку» → `/delivery` убирается.
- ТЗ §13 (доставка: Leaflet/OSM, точка А — склад в Борисове из конфигурации, точка Б — карта/адрес, маршрут OSRM, frontend не определяет стоимость), §14 (тарифы: до 1,5 т / до 5 т / до 20 т; формула `база + км × ставка`), §15 (ошибки внешних сервисов — понятное сообщение без ложной цены), §7 (контент — данные, не JSX).
- Контракты (не меняются): `API.md` §5.4 `POST /api/delivery/quote`, §5.9 `GET /api/settings/public` (состав полей), §5.10 geocode, §5.11 reverse. `DATABASE.md` не затрагивается.
- Ранее принятое не трогаем: D-025 (пункт меню/подвала «Доставка» сохраняется), D-030 (самовывоз), D-033/D-034/D-035/D-036 (поиск адреса, карта, маршрут, автоподстановка адреса в форму заказа).

## Входные данные
- `frontend/src/pages/DeliveryPage.tsx` + `DeliveryPage.test.tsx` — сейчас: состав заказа из корзины + `DeliveryCalculator`.
- `frontend/src/pages/CartPage.tsx` + `CartPage.test.tsx` — корзина с предварительным итогом и ссылкой «Рассчитать доставку» → `/delivery`.
- `frontend/src/pages/CheckoutPage.tsx` — расчёт доставки уже здесь (`DeliveryCalculator`); файл не меняется.
- `frontend/src/features/contact/usePublicSettings.ts`, `frontend/src/features/contact/types.ts` (`PublicSettings`: `contact_phone`, `contact_email`, `contact_address`, `warehouse.address`).
- `frontend/src/shared/content/about.ts` — образец структуры контента-данных; `site.ts` (seed-fallback), `seo.ts` (`SEOTexts.delivery`).
- `frontend/src/index.css` (блоки `.delivery-page*`, `.delivery*`), `frontend/src/app/AppRoutes.tsx` (маршрут `/delivery`).
- `e2e/tests/public-pages.spec.ts`, `e2e/tests/main-scenario.spec.ts` (сценарий §39, заглушки внешних API).

## Разрешено изменять (allowed files)
- `frontend/src/pages/DeliveryPage.tsx`, `frontend/src/pages/DeliveryPage.test.tsx`
- `frontend/src/pages/CartPage.tsx`, `frontend/src/pages/CartPage.test.tsx` (только удаление ссылки на расчёт и тесты; логика корзины не меняется)
- `frontend/src/shared/content/delivery.ts` (новый), `frontend/src/shared/content/seo.ts` (только `SEOTexts.delivery`)
- `frontend/src/index.css` (стили страницы/корзины, без переписывания тем)
- `frontend/src/app/AppRoutes.test.tsx` (только если требуется обновить стаб для `/delivery`)
- `e2e/tests/public-pages.spec.ts`, `e2e/tests/main-scenario.spec.ts` (минимальные правки под новый экран)
- `docs/tasks/TASK-190.md` (отчёт), `docs/TASKS.md` (статус), `docs/TEST_PLAN.md` (итоговые тесты), `docs/CHANGELOG.md`
- `tmp/` (gitignored: логи прогонов)

## Запрещено (forbidden)
- `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md` — контракты и сервер не меняются.
- `frontend/src/features/delivery/**` — компонент/логика расчёта, поиск адреса и карта не переписываются (только переиспользование).
- `frontend/src/features/checkout/**`, `frontend/src/pages/CheckoutPage.tsx` — checkout (расчёт доставки там) остаётся как есть: файлы не меняются.
- `frontend/src/shared/content/nav.ts` — пункт «Доставка» сохраняется (D-025).
- Добавление калькулятора/карты в корзину — расчёт в корзине не делаем (уточнение владельца 2026-09-18).
- Изменение `D-033`/`D-034`/`D-035`/`D-036` поведения (запросы геокодинга только по действию пользователя, линия маршрута, автоподстановка адреса).
- Новые зависимости/CDN; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `/delivery` — информационная страница: тексты (в т.ч. «доставка собственным транспортом», классы транспорта §14, зависимость стоимости от объёма/веса и расстояния, самовывоз D-030, расчёт при оформлении заказа); контакты и адрес склада — из `GET /api/settings/public` с fallback на seed; карты, кнопки «Рассчитать доставку» и блока «Состав заказа» на странице нет.
- [ ] Тексты страницы вынесены в данные `shared/content/delivery.ts` (не JSX); SEO `SEOTexts.delivery` обновлён под информационную страницу.
- [ ] В корзине (`/cart`) ссылки «Рассчитать доставку» → `/delivery` и калькулятора/карты нет; «Оформить заказ» → `/checkout` остаётся; checkout и его расчёт не изменены.
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS.
- [ ] `make e2e` — PASS (страница-контент, расчёт только на checkout, основной сценарий §39 с серверной стоимостью доставки зелёный).
- [ ] Отчёт в брифе заполнен; `docs/CHANGELOG.md` и `docs/TEST_PLAN.md` дополнены.

## Команды проверки
```bash
# в WSL, login-shell; UI-проверки — скриптом в tmp/ (AGENTS §3)
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make verify
make e2e
```

## Ожидаемый результат
- Страница «Доставка» — текстовый раздел сайта (own transport, тарифы, самовывоз, контакты, CTA), без дублирующего расчёта.
- Корзина — только позиции и итог; расчёт доставки выполняется при оформлении заказа (checkout, без изменений).
- Следующий таск (TASK-191) выпускает это на прод и проверяет смоуком.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-18
- Команды: `npm run lint && npm run typecheck && npm test -- --run && npm run build` (frontend, WSL); `make verify`; `make e2e` (WSL).
- Результаты: lint/typecheck/build — PASS; Vitest — **340 passed** (48 файлов; новые/обновлённые: `DeliveryPage` — 5 тестов, `CartPage` +1, `AppRoutes` +1); `make verify` — **PASS** (verify-stamp `5206b50`); `make e2e` — **16 passed** (новый `/delivery`-сценарий: контент, контакты из настроек, нет карты/расчёта/«Состава заказа», мобильный viewport без overflow; корзина ведёт в checkout без расчёта; §39 и самовывоз зелёные).
- Известные проблемы: нет. Прод-выпуск и смоук — TASK-191.
