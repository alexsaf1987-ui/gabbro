# TASK-172 — Админка: ввод цены без НДС, живой расчёт цены с НДС, ставка в настройках

- **Статус:** DONE
- **Этап:** 18
- **Зависимости:** TASK-170 (сервер вычисляет `price_byn_vat_minor` и принимает `vat_rate_percent` в настройках)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/TypeScript/Vite (admin SPA: `pages/admin`, `features/admin`), controlled-формы, целочисленная арифметика денег на клиенте (D-003/D-012), Vitest + Testing Library, Playwright.

## Необходимые тесты (§39–40)
- Vitest `shared/lib/money.test.ts`: `grossFromNetMinor` — 220000 +10 % → 242000; 250000 +10 % → 275000; 260000 +10 % → 286000; 0 %/100 %; half-up на копейках (5 → 6, 4 → 4); совпадает с серверной формулой (те же значения, что в backend `Money.WithVATPercent`).
- Vitest `features/admin/lib/form.test.ts`: `ProductFormValues`/`ProductInput` без `vat`; `settingsFormToPatch` — `vat_rate_percent` целое 0…100 (пусто/дробное/вне диапазона/не число → ошибка, PATCH не уходит).
- Vitest `pages/admin/AdminProductEditPage.test.tsx`: поле «Цена за м² без НДС, BYN» и рядом вычисленное «Цена с НДС (10 %)» = 2 420,00 (ввод 2200); меняется при вводе; пустая/невалидная цена → «—»; недоступные настройки ставки → «—», но сохранение работает; сохранение отправляет `price_byn_minor` без `price_byn_vat_minor`.
- Vitest `pages/admin/AdminProductsPage.test.tsx`: в списке две колонки — «Цена без НДС» и «Цена с НДС» (значения из DTO).
- Vitest `pages/admin/AdminSettingsPage.test.tsx`: поле «Ставка НДС, %» — загрузка 10, валидация 0…100, сохранение в PATCH; подпись о пересчёте цен.
- E2E `e2e/tests/admin.spec.ts`: метка поля изменена; создание товара с ценой без НДС (99,90) — форма показывает «109,89 BYN» (с НДС); публичный каталог отдаёт вычисленную цену с НДС.
- `make verify`, `make e2e`.
- Прод-выпуск и смоук (после DONE всех тасков этапа): каталог показывает цену с НДС и пометку; админка — ввод без НДС + живая цена с НДС; смена ставки в настройках пересчитывает цены каталога; заказ в БД — с суммами по цене с НДС; старые заказы не изменились.

## Цель
В админке цена товара вводится **без НДС**, рядом сразу показывается вычисленная цена **с НДС** (только для чтения), а ставка НДС видна и редактируется на странице «Настройки» (D-039).

## Контекст (только релевантное!)
- Решение **D-039**: `price_byn_minor` — ввод без НДС; `price_byn_vat_minor` — вычисляется сервером (в запросах не принимается); ставка `vat_rate_percent` — настройка (целое 0…100, seed 10). Запрос владельца: «Мжно чтобы в админке сразу показывалась еще цена с НДС после ввода без ндс».
- Текущее состояние админки: форма товара (`AdminProductEditPage`) имеет ручное поле «Цена с НДС, BYN» (`form.vat`), список (`AdminProductsPage`) показывает `price_byn_minor`, настройки (`AdminSettingsPage`) — 8 полей без ставки.
- Контракты (меняются в TASK-170): `API.md` §6.5–6.8 (`price_byn_vat_minor` — только ответ), §6.22/§6.23 и §9 (`vat_rate_percent`); `GET /api/admin/settings` возвращает все ключи, включая ставку. `GET /api/settings/public` (§5.9) ставку **не** содержит.
- Формула на клиенте — только превью; источник истины — сервер (D-004): сохранённое значение с НДС всегда приходит с сервера из `price_byn_vat_minor`.

## Входные данные
- `frontend/src/features/admin/types.ts` — `ProductInput.price_byn_vat_minor`, `AdminSettings` (8 полей).
- `frontend/src/features/admin/lib/form.ts` (+`form.test.ts`) — `ProductFormValues.vat`, `productToForm`/`productFormToInput`, `SettingsFormValues`/`settingsToForm`/`settingsFormToPatch`.
- `frontend/src/pages/admin/AdminProductEditPage.tsx` (+тест) — поле `product-vat`, label «Цена с НДС, BYN»; `AdminProductsPage.tsx` (+тест) — таблица; `AdminSettingsPage.tsx` (+тест) — форма настроек; `frontend/src/features/admin/api.ts` — `fetchSettings`/`updateSettings` уже есть; `api.test.ts` (фикстуры с `price_byn_vat_minor: null`).
- `frontend/src/shared/lib/money.ts` (+`money.test.ts`) — `formatBynFromMinor`, `formatMoneyInput`, `parseMoneyMinor` — уже есть в `features/admin/lib/form.ts`; для общего helper'а см. allowed.
- `e2e/tests/admin.spec.ts` (label «Цена за м², BYN *»).

## Разрешено изменять (allowed files)
- `frontend/src/shared/lib/money.ts`, `money.test.ts` (экспорт `grossFromNetMinor`; шаблон `/api/products` не затрагивать)
- `frontend/src/features/admin/types.ts`, `lib/form.ts`, `lib/form.test.ts`, `api.test.ts`
- `frontend/src/pages/admin/AdminProductEditPage.tsx`, `AdminProductEditPage.test.tsx`, `AdminProductsPage.tsx`, `AdminProductsPage.test.tsx`, `AdminSettingsPage.tsx`, `AdminSettingsPage.test.tsx`
- `e2e/tests/admin.spec.ts`
- `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-172.md`, `docs/TEST_PLAN.md`

## Запрещено (forbidden)
- Backend (`backend/**`), миграции, контракты `docs/API.md`/`docs/DATABASE.md` (D-039 уже реализован в TASK-170).
- Публичный сайт (`frontend/src/features/catalog/**`, `cart/**`, `checkout/**`, `pages/CatalogPage*`, `pages/CartPage*`, `pages/CheckoutPage*`) — TASK-171.
- Новые настройки/ключи API, кроме `vat_rate_percent`; хранение цены с НДС в БД; раздельная строка НДС в заказе; доставка/самовывоз.
- Новые зависимости/CDN; денежные `float`-формулы (целочисленная арифметика, D-003/D-012).

## Критерии готовности (acceptance criteria)
- [ ] Форма товара: ввод «Цена за м² без НДС, BYN *»; рядом read-only «Цена с НДС (N %)» — обновляется по мере ввода (2200 → 2 420,00 при ставке 10 %); пусто/ошибка/нет ставки → «—»; сохранение отправляет только `price_byn_minor`.
- [ ] Список товаров показывает обе цены: «Цена без НДС» и «Цена с НДС» (из DTO, без вычислений).
- [ ] Настройки: поле «Ставка НДС, %» (целое 0…100, подсказка о пересчёте цен на сайте), сохраняется через PATCH, показывается после сохранения.
- [ ] Ручное поле «Цена с НДС» из админки удалено; `ProductInput` не содержит `price_byn_vat_minor`; typecheck/lint зелёные.
- [ ] `make verify` — PASS; `make e2e` — PASS (обновлённая метка поля и проверка вычисленной цены).
- [ ] Прод-выпуск `deploy.sh` (из чистого `master`, verify-stamp) и прод-смоук; результаты — в отчёте и `docs/CHANGELOG.md`.
- [ ] Отчёт в брифе; статус в `docs/TASKS.md`.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm test -- --run src/features/admin src/pages/admin src/shared/lib/money.test.ts
make verify
make e2e
# прод (после DONE всех тасков этапа): bash scripts/deploy/deploy.sh + смоук-скрипт в tmp/
```

## Ожидаемый результат
- Владелец вводит цену без НДС и сразу видит цену с НДС; ставка редактируется в настройках; сайт и заказы используют цену с НДС (TASK-170/171).
- Этап 18 готов к закрытию: все критерии закрытия в `docs/DEVELOPMENT_PLAN.md` подтверждены (в т.ч. прод-смоук).

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `npm run typecheck`; `npm test -- --run` (48 файлов / 326 тестов); `npm run lint`; `make verify`; `make e2e` (13 passed); `bash scripts/deploy/deploy.sh`; прод-смоук `tmp/t172-vat-smoke.sh` (16/16).
- Результаты: PASS. Админка: ввод «Цена за м² без НДС» + живая read-only «Цена с НДС (N %)» (99,90 → 109,89; пусто/ошибка/нет ставки → «—»; сохранение без поля с НДС); список — колонки «Цена без НДС»/«Цена с НДС»; настройки — «Ставка НДС, %» (целое 0…100, подсказка о пересчёте). Прод-выпуск: `deploy.sh` с verify-stamp `cbcff1e`, миграции `version=3 dirty=false`, seed добавил `vat_rate_percent=10`; health/редиректы/страницы — OK. Прод-смоук 16/16: каталог показывает цену с НДС и пометку (фактические цены владельца: 118,00 → 129,80 BYN), админка — ввод без НДС и мгновенный расчёт, смена ставки 10→20→10 пересчитывает каталог, заказ 12980+6702=19682 с `unit_price_minor=12980`, старые заказы (4) не изменились; тестовые заказы смоука удалены после проверки.
- Известные проблемы: в прод-БД цены уже отредактированы владельцем (не seed) — смоук проверяет формулы на фактических значениях, а не на 2200/2420; эффект смены ставки на отображении и заказах подтверждён.
