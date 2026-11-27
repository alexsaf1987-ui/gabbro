# TASK-230 — Корзина и каталог: м² — единица продажи, штуки — справочно (≈), без степпера (frontend)

- **Статус:** DONE 2026-09-19
- **Этап:** 25
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + TypeScript 7 + Vite, feature-sliced (`features/cart`, `features/catalog`, `pages`), «контент — данные, не JSX» (§7).
- Действующие правила расчёта: `shared/lib/calc` (`calcPreview`, `calcQuantity` — `ceil(area × pcs_per_m2)`), §4/§10, D-009/D-013; store корзины хранит только `{product_id, area_m2}`.
- Витринный CSS корзины/каталога (`.cart-line*`, `.product-card__specs`, `.calculator__result`), токены D-024/D-025 не меняются.
- Тесты: Vitest 5 + @testing-library/react (jsdom); Playwright e2e (D-015).

## Необходимые тесты (§39–40)
- Vitest `CartLine.test.tsx` (переписать тесты степпера):
  - в строке **нет** кнопок «Увеличить количество»/«Уменьшить количество» (степпер удалён, D-046);
  - справочное количество `≈N шт` выведено и совпадает с `calcQuantity(area, pcs)` (12,5 м² × 121 → 1 513 шт);
  - изменение поля «Площадь, м²» обновляет справочное количество (без обратного редактирования штук);
  - meta содержит `≈121 шт/м²`; цена/вес/итог по площади — прежние (D-039);
  - «Удалить» удаляет только позицию (`onRemove` с `product_id`).
- Vitest `CatalogPage.test.tsx` (и страничные): карточка товара — «Количество на 1 м²» → `≈121 шт`; калькулятор площади — «Количество» → `≈N шт`; остальные сценарии прежние и зелёные.
- Vitest `CartPage.test.tsx`: сводка «Количество плитки» → `≈N шт`; сценарий «степпер меняет количество» заменяется на «количество — справочно от площади, кнопок ± нет»; изменение площади по-прежнему пересчитывает строку/итоги/store.
- E2E (`make e2e`): в корзине нет кнопок `Увеличить/Уменьшить количество`; `≈` в каталоге/корзине; количество в корзине меняется от введённой площади; §39 (каталог → корзина → расчёт → checkout → заказ) и самовывоз — без регрессий.

## Цель
Сделать м² единственной единицей ввода/продажи в публичном UI (D-046): убрать степпер штук из строки корзины, штуки показывать справочно (`≈N шт`) и пересчитывать только от метража; характеристики `pcs_per_m2` в каталоге/корзине помечать как приблизительные (`≈121 шт/м²`). Логика/контракты/серверные расчёты не меняются.

## Контекст (только релевантное!)
- Решение **D-046** (обязательное): м² — единица продажи; штуки — справочная величина `≈N шт` от метража; степпер «±1 шт» удаляется (UI-часть TASK-116 отменяется); характеристика — `≈121 шт/м²`; серверные снапшоты/quote §5.4 и админка — без изменений.
- D-009/D-013: количество — производное от площади (`ceil`), store хранит `{product_id, area_m2}`; деньги/вес — от площади (D-003/D-004/D-039).
- TASK-116 (частично отменяется в UI): степпер `±1 шт` и `areaForQuantity` больше не используются в `CartLine`; сама функция `areaForQuantity` в `shared/lib/calc` остаётся (не удалять — вне объёма, может использоваться тестами/историей).
- Контракты `docs/API.md`/`docs/DATABASE.md`, backend, checkout-сводка (quote сервера), админка, полоса D-045 — не меняются.

## Входные данные
- `frontend/src/features/cart/components/CartLine.tsx` (+ `CartLine.test.tsx`) — сейчас: meta `121 шт/м²`, поле «Площадь, м²», степпер «Количество, шт ±», значения `121 шт · 198 кг · 2 750,00 BYN`.
- `frontend/src/features/catalog/components/ProductCard.tsx` — «Количество на 1 м²»: `121 шт`.
- `frontend/src/features/catalog/components/AreaCalculator.tsx` — превью «Количество»: `121`.
- `frontend/src/pages/CartPage.tsx` (сводка «Количество плитки») + `CartPage.test.tsx` (сценарий степпера, импорт `areaForQuantity`).
- `frontend/src/pages/CatalogPage.test.tsx` — ожидание `121 шт` в карточке.
- `frontend/src/index.css` — стили `.cart-line__qty`, `.cart-line__qty-label`, `.cart-line__stepper`, `.cart-line__step`, `.cart-line__qty-value`.
- E2E: `e2e/tests/main-scenario.spec.ts` (ожидания `1 513 шт` через `toContainText` — совместимы с `≈1 513 шт`), `e2e/tests/mobile.spec.ts` (работает с полем площади).

## Разрешено изменять (allowed files)
- `frontend/src/features/cart/components/CartLine.tsx`, `frontend/src/features/cart/components/CartLine.test.tsx`
- `frontend/src/features/catalog/components/ProductCard.tsx`
- `frontend/src/features/catalog/components/AreaCalculator.tsx`
- `frontend/src/pages/CartPage.tsx`, `frontend/src/pages/CartPage.test.tsx`
- `frontend/src/pages/CatalogPage.test.tsx` (точечно: `≈121 шт`), при необходимости — другие страничные тесты с точной подписью штук
- `frontend/src/index.css` (только стили блока количества степпера/справочной подписи)
- `e2e/tests/main-scenario.spec.ts` (точечно: отсутствие кнопок ±/`≈`; сценарии §39 не переписывать)
- `docs/tasks/TASK-230.md` (отчёт), `docs/TASKS.md` (статус), `docs/TEST_PLAN.md` (итог), `docs/CHANGELOG.md`
- `tmp/` (gitignored: логи, скриншоты)

## Запрещено (forbidden)
- `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`.
- `frontend/src/shared/lib/calc.ts` (формулы/`areaForQuantity` оставить как есть), `shared/lib/cartStore.ts`/`deliveryStore.ts` (формат хранения), `shared/api/**`.
- `frontend/src/features/checkout/**` (серверная quote-сводка), `features/delivery/**` (`DeliveryCalculator`), `pages/admin/**`, `HomePage`/`shared/content/home.ts`, полоса D-045 (`PageHero`/`PageLead`), SEO (`SEOTexts`).
- Точные штучные подписи в checkout-сводке/админке не менять (там серверные снапшоты — D-046).
- Новые зависимости/CDN; изменение токенов/палитры D-024/D-025; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] В строке корзины нет степпера/кнопок «±» штук; ввод — только «Площадь, м²»; количество `≈N шт` пересчитывается от площади (и только от неё).
- [ ] Характеристика товара в каталоге/корзине — `≈121 шт/м²`; штуки в карточке/калькуляторе/сводке — `≈N шт` (справочно).
- [ ] Store корзины по-прежнему хранит только `{product_id, area_m2}`; серверные расчёты/quote/заказ, `API.md`/`DATABASE.md`, админка и checkout-сводка не тронуты.
- [ ] `areaForQuantity` больше не используется в `CartLine`; импорт удалён из `CartLine.tsx`/`CartPage.test.tsx`.
- [ ] Vitest — PASS (включая обновлённые `CartLine`/`CartPage`/`CatalogPage`); `npm run lint`, `npm run typecheck`, `npm run build` — PASS.
- [ ] `make e2e` — PASS (§39/самовывоз без регрессий; нет кнопок ±; `≈` на месте).
- [ ] `make verify` — PASS.
- [ ] Отчёт в брифе заполнен; `docs/CHANGELOG.md` и `docs/TEST_PLAN.md` дополнены.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make e2e
make verify
```

## Ожидаемый результат
- Публичный UI трактует м² как единицу продажи, штуки — справочно (`≈`); степпер штук удалён; функциональность корзины/расчёта/заказа без изменений. TASK-231 выпускает это на прод и проверяет смоуком.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-19**
- Команды:
  - `cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build` — PASS (lint — только прежние warning; Vitest **362 passed**, 51 файл; build ok).
  - `make e2e` — **18 passed** (§39/самовывоз/админ/отзывы — без регрессий; в корзине нет кнопок ±, `≈121 шт/м²` и `≈1 513 шт` на месте).
  - `make verify` — PASS.
- Результаты:
  - `CartLine`: степпер «±1 шт» и `areaForQuantity` удалены; единственное редактируемое поле — «Площадь, м²»; справочный блок «Количество (справочно): ≈N шт» обновляется от площади; meta — `≈121 шт/м²`; правая колонка — вес и сумма от площади.
  - `ProductCard` — «Количество на 1 м²: ≈121 шт»; `AreaCalculator` — «Количество: ≈N шт»; сводка `CartPage` — «Количество плитки: ≈N шт».
  - `index.css`: стили `.cart-line__stepper`/`.cart-line__step` удалены; блок `.cart-line__qty` — справочный (baseline, без кнопок).
  - Тесты: `CartLine` — нет кнопок ±/группы, `≈121 шт/м²`, `≈N шт` из `ceil`, ввод площади синхронизирует количество и store, «Удалить»; `CartPage` — сценарий степпера заменён на «справочно от площади»; `CatalogPage` — `≈121 шт`; e2e — проверки отсутствия степпера и `≈` в корзине/каталоге.
  - Границы соблюдены: `calc.ts` (формулы/`areaForQuantity` сохранены), store (`{product_id, area_m2}`), backend, контракты, checkout-сводка, админка, полоса D-045 — не менялись.
- Известные проблемы: нет (откат D-046 допустим: вернуть степпер/точную подпись правкой `CartLine`/`index.css`/`ProductCard`).
