# TASK-200 — Корзина: расчёт доставки + перенос выбора в checkout (frontend)

- **Статус:** DONE
- **Этап:** 22
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + TypeScript 7 + Vite, react-router v7, feature-sliced (`pages`/`features`/`shared`), «контент — данные, не JSX» (§7).
- localStorage-store с `useSyncExternalStore` и синхронизацией вкладок — образец `frontend/src/shared/lib/cartStore.ts`.
- Действующий `features/delivery/components/DeliveryCalculator` (Leaflet-карта, `AddressAutocomplete`, `GET /api/delivery/geocode` §5.10, `GET /api/delivery/reverse` §5.11, `POST /api/delivery/quote` §5.4) — **переиспользуется как есть**, логика расчёта не переписывается.
- Публичные настройки: `usePublicSettings` / `GET /api/settings/public` (§5.9) + seed-fallback (D-005) — как в `CheckoutPage`/`ContactsPage`.
- Тесты: Vitest 5 + @testing-library/react (jsdom); Playwright e2e (локально в WSL, заглушки внешних API, D-015).

## Необходимые тесты (§39–40)
- Vitest `deliveryStore.test.ts` (новый): запись/чтение/очистка `{method, destination, address}`; отбраковка мусора/невалидных координат; цены в хранилище не попадают; синхронизация вкладок (`storage`).
- Vitest `CartPage.test.tsx`: способ получения (доставка/самовывоз, D-030); для доставки — `DeliveryCalculator` (мок) и кнопка «Рассчитать доставку»; полный итог (товары + доставка = итого); «Оформить заказ» для доставки заблокирована до расчёта и активна после; самовывоз — расчёта/карты нет, кнопка активна, доставка 0 BYN; изменение площади сбрасывает расчёт; существующие проверки (позиции/итоги/удаление/пустая корзина) зелёные.
- Vitest `CheckoutPage.test.tsx` (переписать под новый поток): нет `.delivery-map` и кнопки «Рассчитать доставку»; сводка доставки (адрес/расстояние/сумма) + форма; адрес из store предзаполнен; прямой заход без выбора → подсказка + ссылка в корзину, формы нет; самовывоз — адрес склада, доставка 0; расчёт повторно запрашивается у сервера (`fetchDeliveryQuote`); успешный заказ очищает корзину и store доставки.
- Vitest `DeliveryPage.test.tsx`: CTA ведёт в корзину (`/cart`) — при смене подписи проверить новую.
- Vitest `AppRoutes.test.tsx`: `/cart`, `/checkout`, `/delivery` разрешаются (стаб настроек при необходимости).
- E2E `main-scenario.spec.ts`: корзина — расчёт доставки и полный итог, «Оформить заказ» → `/checkout`; на checkout карты/кнопки расчёта нет, адрес и суммы перенесены, заказ оформляется, суммы в БД те же; `public-pages.spec.ts` — CTA страницы «Доставка» ведёт в корзину; mobile — корзина/checkout без горизонтального скролла.

## Цель
Перенести расчёт доставки в корзину (вариант 2, D-042): `/cart` — способ получения + `DeliveryCalculator` + полный итог; `/checkout` — короткая форма с перенесённым выбором (без карты и калькулятора); заказ создаётся с серверной стоимостью доставки.

## Контекст (только релевантное!)
- Решение **D-042** (Этап 22, обязательное к исполнению): п. 1–3 — модель корзины/checkout; п. 4 — CTA «Доставка» → корзина; п. 5 — отмена части D-041 («расчёт только в checkout», «ссылка корзины убирается»). Остальное D-041 (информационная `/delivery`, тексты, SEO) сохраняется.
- ТЗ §12 (корзина: позиции, превью), §13–14 (доставка: карта, OSRM/Nominatim только через backend, `база + км × ставка`), §16 (оформление: серверный пересчёт, номер заказа), §7 (контент — данные), §40 (клиент не считает деньги; подмена цен структурно невозможна).
- Контракты (не меняются): `API.md` §5.4 `POST /api/delivery/quote`, §5.5 `POST /api/orders`, §5.9 `GET /api/settings/public`, §5.10 geocode, §5.11 reverse. `DATABASE.md` не затрагивается.
- Ранее принятое не трогаем: D-030 (самовывоз), D-033/D-034/D-035/D-036 (поиск адреса, карта, геометрия маршрута, автоподстановка адреса в форму), D-025 (меню), D-039 (НДС).

## Входные данные
- `frontend/src/pages/CartPage.tsx` + `CartPage.test.tsx` — сейчас: позиции, «Предварительный итог», кнопки «Оформить заказ» / «Очистить корзину»; без расчёта доставки.
- `frontend/src/pages/CheckoutPage.tsx` + `CheckoutPage.test.tsx` — сейчас: способ получения + `DeliveryCalculator` + `CheckoutForm`; будет: сводка + форма.
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx` — пропсы `items`, `onQuoteChange`, `onDestinationChange`, `onAddressChange`, `checkoutHref` (не задавать — своей кнопки на checkout больше нет); компонент **не менять**.
- `frontend/src/features/checkout/components/CheckoutForm.tsx` — пропсы `method`, `quote?`, `destination?`, `deliveryAddress?`, `items`, `pickupSummary?`, `onSuccess`; **не менять** (при необходимости — только если без этого не выполнить бриф, с записью в отчёте).
- `frontend/src/features/delivery/api.ts` — `fetchDeliveryQuote(items, destination)` для тихого перезапроса на checkout.
- `frontend/src/shared/lib/cartStore.ts` — образец store (версионный ключ, валидация, `storage`).
- `frontend/src/features/contact/usePublicSettings.ts`, `frontend/src/shared/content/site.ts` — адрес склада с fallback.
- `frontend/src/index.css` — блоки `.cart*`, `.delivery*`, `.checkout*`.
- `e2e/tests/main-scenario.spec.ts`, `e2e/tests/public-pages.spec.ts`, `e2e/tests/mobile.spec.ts`, `e2e/scripts/external-stubs.mjs` (заглушка OSRM/Nominatim).

## Разрешено изменять (allowed files)
- `frontend/src/shared/lib/deliveryStore.ts` (новый), `frontend/src/shared/lib/deliveryStore.test.ts` (новый)
- `frontend/src/pages/CartPage.tsx`, `frontend/src/pages/CartPage.test.tsx`
- `frontend/src/pages/CheckoutPage.tsx`, `frontend/src/pages/CheckoutPage.test.tsx`
- `frontend/src/pages/DeliveryPage.tsx` (только CTA), `frontend/src/pages/DeliveryPage.test.tsx` (CTA)
- `frontend/src/shared/content/delivery.ts` (только подписи CTA, если меняются)
- `frontend/src/app/AppRoutes.test.tsx` (только если требуется стаб)
- `frontend/src/index.css` (стили корзины/checkout, без переписывания тем)
- `e2e/tests/main-scenario.spec.ts`, `e2e/tests/public-pages.spec.ts`, `e2e/tests/mobile.spec.ts` (минимальные правки под новый поток)
- `docs/tasks/TASK-200.md` (отчёт), `docs/TASKS.md` (статус), `docs/TEST_PLAN.md` (итоговые тесты), `docs/CHANGELOG.md`
- `tmp/` (gitignored: логи прогонов)

## Запрещено (forbidden)
- `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md` — контракты и сервер не меняются.
- `frontend/src/features/delivery/**` — калькулятор, поиск адреса и карта не переписываются (только переиспользование).
- `frontend/src/features/checkout/components/CheckoutForm.tsx` — форма переиспользуется как есть.
- `frontend/src/features/admin/**`, `frontend/src/pages/admin/**` — админка не затрагивается.
- Страница `/delivery` — остаётся информационной (кроме CTA): карту/калькулятор туда не возвращать.
- Изменение поведения D-030/D-033/D-034/D-035/D-036; новые зависимости/CDN; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `/cart` (товары есть): способ получения; для «Доставки» — карта/поиск адреса/«Рассчитать доставку» и серверная стоимость; полный итог (товары + доставка = итого); «Оформить заказ» заблокирована до успешного расчёта и активна после; изменение состава сбрасывает расчёт.
- [ ] `/cart` (самовывоз): карты/расчёта нет, «Оформить заказ» активна, доставка 0 BYN, показан адрес склада (из настроек §5.9 с fallback).
- [ ] `{method, destination, address}` сохраняются в `gabbro.delivery.v1` и переживают перезагрузку; цены в хранилище отсутствуют; очистка корзины/успешный заказ очищают store.
- [ ] `/checkout`: карты и калькулятора нет; сводка доставки (адрес/расстояние/стоимость, «Изменить» → `/cart`) + форма; суммы перезапрашиваются у сервера; прямой заход без выбора → подсказка + ссылка в корзину; заказ уходит с перенесёнными `destination`/`address`; успех очищает корзину и store.
- [ ] CTA страницы «Доставка» ведёт в корзину; `/delivery` остаётся информационной.
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS.
- [ ] `make e2e` — PASS (корзина с расчётом → checkout без карты → заказ с серверной стоимостью; §39/самовывоз/мобильный без регрессий).
- [ ] Отчёт в брифе заполнен; `docs/CHANGELOG.md` и `docs/TEST_PLAN.md` дополнены.

## Команды проверки
```bash
# в WSL, login-shell; UI-проверки — скриптом в tmp/ (AGENTS §3)
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make verify
make e2e
```

## Ожидаемый результат
- Покупатель видит доставку и полный итог прямо в корзине; на checkout — короткая форма с уже посчитанной доставкой (без карты).
- Следующий таск (TASK-202) выпускает это на прод и проверяет смоуком; TASK-201 (маршрут) независим.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-18
- Команды: `npm run lint && npm run typecheck && npm test -- --run && npm run build` (frontend, WSL); `make e2e`; `make verify` (WSL).
- Результаты: lint — PASS (только существующие warning-и); typecheck/build — PASS; Vitest — **358 passed** (49 файлов; новые `deliveryStore.test.ts` — 10 тестов, обновлены `CartPage`/`CheckoutPage`/`DeliveryPage`/`AppRoutes`); `make e2e` — **16 passed** (§39: корзина → расчёт → checkout без карты → заказ, суммы в БД 3025000/11563/3036563; карта/ошибка внешнего API/самовывоз — в корзине; CTA `/delivery` → `/cart`; mobile без горизонтального скролла). `make verify` — см. CHANGELOG (сессия 37).
- Известные проблемы: нет. Дальше по этапу: TASK-201 (OSRM — кратчайший маршрут) и TASK-202 (прод-выпуск и смоук).
