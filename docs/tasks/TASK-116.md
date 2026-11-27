# TASK-116 — Корзина: изменение количества позиции и удаление позиции

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React (контролируемые поля, stepper), CSS (grid/mobile ≥44px), чистые функции `shared/lib/calc.ts`.
- Vitest + Testing Library (store/useSyncExternalStore, CartLine, CartPage).

## Необходимые тесты (§39–40)
- Unit `shared/lib/calc.test.ts`: `areaForQuantity(pcsPerM2, quantity)` — preview-количество совпадает с заданным (`ceil(area×pcs) == quantity`), границы (1 шт, seed-значения 121/81 шт/м², площадь ≤100000 м²), запрет quantity ≤0.
- Component: stepper меняет количество и площадь; ручной ввод площади синхронизирует количество; «Удалить» у позиции удаляет только её; «Очистить корзину» очищает всё; бейдж в шапке обновляется.
- Регресс: `cartStore.test.ts`, `CartPage.test.tsx`, `summary.test.ts` — зелёные.

## Цель
Дать покупателю управление позициями в корзине: менять количество плитки (шт) пошагово и убирать отдельную позицию, сохранив кнопку «Очистить корзину». Хранилище остаётся `{product_id, area_m2}` (§12, D-013) — количество только производное от площади.

## Контекст (только релевантное!)
- Замечание владельца: «Есть кнопка очистить корзину в корзине, но может там же быть возможность изменить количество либо убрать отдельную категорию».
- Текущее: `features/cart/components/CartLine.tsx` — ввод «Площадь, м²» + кнопка «Удалить» (позиция); `pages/CartPage.tsx` — «Очистить корзину», недоступные позиции с «Удалить»; `cartStore.ts` — `setArea`/`removeItem`/`clearCart`.
- D-009: `quantity = ceil(area_m2 × pcs_per_m2)`; площадь — до 3 знаков (валидация `isValidAreaWithPrecision`); лимит позиций 1…50.
- D-013: клиент хранит **только** `{product_id, area_m2}`; цены/названия не хранятся; лимит 50; синхронизация вкладок.
- Алгоритм шага (зафиксирован, чтобы quantity не «перескакивал» из-за округления): `area_m2 = floor(quantity × 1000 / pcs_per_m2) / 1000` (округление вниз до 3 знаков гарантирует `ceil(area×pcs) == quantity` при `pcs ≤ 1000`). При quantity = 1 площадь не должна становиться 0 — если `floor` даёт 0, использовать минимальные 0.001 м² (`calcPreview` даст 1 шт).
- Текущее отображение количества — из `calcPreview` (pb-превью §4), менять формулу нельзя.

## Входные данные
- `frontend/src/features/cart/components/CartLine.tsx`, `frontend/src/pages/CartPage.tsx`, `frontend/src/shared/lib/cartStore.ts`, `frontend/src/shared/lib/calc.ts` (+ их тесты).
- `frontend/src/features/cart/lib/summary.ts`, `shared/lib/money.ts` (формат количества/площади).
- ТЗ §12 (корзина), D-009/D-013; `docs/TEST_PLAN.md` (раздел unit-корзины).

## Разрешено изменять (allowed files)
- `frontend/src/shared/lib/calc.ts`, `frontend/src/shared/lib/calc.test.ts`
- `frontend/src/features/cart/components/CartLine.tsx` (+ новый `CartLine.test.tsx`)
- `frontend/src/pages/CartPage.tsx`, `frontend/src/pages/CartPage.test.tsx`
- `frontend/src/shared/lib/cartStore.ts` (только если правка не меняет формат хранения), `cartStore.test.ts`
- `frontend/src/index.css` (секция `cart-line`/адаптив)
- `docs/TEST_PLAN.md` (тесты корзины)
- `tmp/` — скриншоты приёмки

## Запрещено (forbidden)
- Менять формат localStorage `gabbro.cart.v1` и состав `CartItem` (остаётся `{product_id, area_m2}`, D-013/§12).
- Хранить/показывать цены на клиенте как источник истины (D-004), менять формулы §4/D-009.
- Бэкенд, API/DATABASE, checkout-поток, админку.
- Новые зависимости/CDN.

## Критерии готовности (acceptance criteria)
- [ ] У каждой доступной позиции — stepper «−/+» (количество в шт; шаг 1 шт) и поле «Площадь, м²»; изменение количества пересчитывает площадь (алгоритм выше), превью количества/веса/стоимости обновляется.
- [ ] После «+1 шт» отображаемое количество (`calcPreview`) увеличивается ровно на 1; после «−» при количестве 1 позиция не уходит в 0 (кнопка «−» disabled, площадь > 0).
- [ ] Ручной ввод площади синхронизирует отображаемое количество (ceil) — прежнее поведение сохранено.
- [ ] Кнопка «Удалить» у позиции убирает только эту позицию; «Очистить корзину» — все; бейдж в шапке и итоги обновляются без перезагрузки.
- [ ] ≤760px контролы не ломают layout, зоны нажатия ≥44px.
- [ ] Скриншоты корзины (desktop/mobile) — `tmp/design-compare/etap11/cart-lines.png`.
- [ ] `npm test -- --run` — PASS; `make verify` — PASS.

## Команды проверки
```bash
cd frontend && npm test -- --run
cd .. && make verify
# ручная проверка: /cart — stepper/ввод площади/удаление/очистка; товары seed 121 и 81 шт/м²
```

## Ожидаемый результат
- В корзине понятное управление количеством и удалением каждой позиции; формат хранения и серверный пересчёт (D-004/D-013) не затронуты.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `cd frontend && npm run typecheck && npx vitest run src/shared/lib/calc.test.ts src/features/cart src/pages/CartPage.test.tsx`; `bash tmp/design-compare/shot-etap11.sh` (скриншоты корзины desktop/mobile); `make verify`.
- Результаты: `shared/lib/calc.ts` — `areaForQuantity(pcsPerM2, quantity) = floor(q×1000/pcs)/1000` (минимум 0.001 м²; `ceil(area×pcs) == q` для pcs ≤ 1000, seed 121/81; quantity ≤ 0/нецелые/pcs < 1 → null; выход за 100000 м² → null). `CartLine` — степпер «−/+» (шаг 1 шт, кнопки 44px, `aria-label`, `role=group`, `output aria-live`): «+1 шт» увеличивает отображаемое количество (`calcPreview`) ровно на 1 и пересчитывает площадь; на 1 шт «−» disabled, площадь > 0; ручной ввод площади по-прежнему синхронизирует количество (ceil). Удаление позиции и «Очистить корзину» — прежние; бейдж в шапке обновляется через store без перезагрузки. Формат хранения `{product_id, area_m2}` и формулы §4/D-009/D-013 не менялись. Тесты: calc +5, CartLine +5 (новый файл), CartPage +2 — 41 PASS в 4 файлах; скриншоты `tmp/design-compare/etap11/cart-lines.png`, `cart-lines-mobile.png`, `cart-summary.png`; `make verify` — PASS.
- Известные проблемы: нет.
