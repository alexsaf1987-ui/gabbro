# TASK-171 — Публичный сайт: цена с НДС в каталоге, калькуляторе, корзине и checkout

- **Статус:** DONE
- **Этап:** 18
- **Зависимости:** TASK-170 (сервер отдаёт вычисленный `price_byn_vat_minor` и считает итоги по цене с НДС)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/TypeScript/Vite (feature-sliced: `shared/lib`, `features/catalog|cart|checkout`), целочисленные превью-расчёты клиента (D-012), Vitest + Testing Library, Playwright.

## Необходимые тесты (§39–40)
- Vitest `CatalogPage.test.tsx`: карточка показывает цену **с НДС** (`2 420,00 BYN`) и пометку «с НДС»; цена без НДС (`2 200,00 BYN`) на публичных страницах не отображается; калькулятор площади считает по цене с НДС (12,5 м² → «30 250,00 BYN»).
- Vitest `cart/lib/summary.test.ts`: итоги Σ по цене с НДС (12,5 м² × 242000 = 3025000; вторая позиция 260000 + НДС).
- Vitest `CartLine.test.tsx` / `CartPage.test.tsx`: в строке и итогах — цена с НДС, пометка; превью сходится с серверными суммами.
- Vitest `CheckoutForm.test.tsx` / `CheckoutPage.test.tsx`: метки «Стоимость товаров (с НДС)», суммы в примерах — с НДС.
- E2E `e2e/tests/main-scenario.spec.ts`: каталог показывает «2 420,00 BYN» с пометкой; итог оформления «30 365,63 BYN» (см. TASK-170 — суммы уже обновлены там).
- `make verify`, `make e2e`.

## Цель
Все цены, которые видит покупатель (каталог, калькулятор, корзина, checkout, экран успеха), — это цена **с НДС** и рядом с ней явно указано «с НДС»; превью-расчёты клиента используют ту же цену, что и сервер (D-039).

## Контекст (только релевантное!)
- Решение **D-039**: цена покупателя — цена с НДС; `price_byn_vat_minor` — вычисленное сервером число (не `null`); `price_byn_minor` (без НДС) на публичный сайт не выводится.
- Запрос владельца: «на сайте выводиться цена с НДС. И указана что цена с НДС».
- Контракты (меняются в TASK-170, здесь только потребляются): `API.md` §5.2/§5.3 — `price_byn_vat_minor` всегда число; §5.4/§5.5 — итоги и `unit_price_minor` по цене с НДС.
- Ограничение D-004: финальные суммы — только с сервера; клиентские превью допустимы, должны совпадать по формуле (`calc.ts` — целочисленно, half-up).
- Текущее состояние: `ProductCard` показывает `price_byn_minor` как основную цену и отдельную строку «Цена с НДС» только если `price_byn_vat_minor !== null`; `AreaCalculator`/`CartLine`/`summary.ts` считают превью по `price_byn_minor`; `CatalogPage` lead: «Цена указана за 1 м²»; SEO `priceRange: '2200–2800 BYN'`.

## Входные данные
- `frontend/src/shared/api/types.ts` — `Product.price_byn_vat_minor: number | null`.
- `frontend/src/shared/lib/calc.ts` (+`calc.test.ts`) — `PreviewInput.priceBynMinor`, `calcLineTotalMinor`.
- `frontend/src/features/catalog/components/ProductCard.tsx`, `AreaCalculator.tsx`; `frontend/src/pages/CatalogPage.tsx` (lead) и `CatalogPage.test.tsx` (фикстуры с `null`).
- `frontend/src/features/cart/components/CartLine.tsx` (+тест), `frontend/src/features/cart/lib/summary.ts` (+тест), `frontend/src/pages/CartPage.tsx` (+тест).
- `frontend/src/features/checkout/components/CheckoutForm.tsx` (+тест), `frontend/src/pages/CheckoutPage.tsx` (+тест).
- `frontend/src/shared/content/seo.ts` (`priceRange`); `e2e/tests/main-scenario.spec.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/shared/api/types.ts` (`price_byn_vat_minor: number`)
- `frontend/src/shared/lib/calc.ts`, `calc.test.ts` (вход превью — цена единицы с НДС)
- `frontend/src/features/catalog/components/ProductCard.tsx`, `AreaCalculator.tsx`
- `frontend/src/features/cart/components/CartLine.tsx`, `CartLine.test.tsx`, `frontend/src/features/cart/lib/summary.ts`, `summary.test.ts`
- `frontend/src/pages/CatalogPage.tsx`, `CatalogPage.test.tsx`, `CartPage.tsx`, `CartPage.test.tsx`, `CheckoutPage.tsx`, `CheckoutPage.test.tsx`
- `frontend/src/features/checkout/components/CheckoutForm.tsx`, `CheckoutForm.test.tsx`
- `frontend/src/shared/content/seo.ts` (только `priceRange` — статичный SEO-текст, D-019)
- `e2e/tests/main-scenario.spec.ts` (проверка отображаемой цены/пометки)
- `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-171.md`, `docs/TEST_PLAN.md`

## Запрещено (forbidden)
- Backend (`backend/**`), миграции, контракты `docs/API.md`/`docs/DATABASE.md` (D-039 уже зафиксирован в TASK-170).
- Админка (`frontend/src/pages/admin/**`, `frontend/src/features/admin/**`) — TASK-172.
- Доставка/самовывоз (расчёты, карта, §5.4/§5.5 не меняются), самовывоз pickup-суммы, SEO-структура (`usePageMeta`, schema.org кроме `priceRange`).
- Новые зависимости/CDN; денежные `float`-формулы (только целочисленная арифметика, D-003/D-012).

## Критерии готовности (acceptance criteria)
- [ ] В каталоге основная цена — `price_byn_vat_minor`, подпись содержит «с НДС»; цена без НДС на публичном сайте не показывается (ни в карточке, ни в корзине, ни в checkout).
- [ ] Калькулятор площади, корзина (строка и итоги) считают превью по цене с НДС; пример 12,5 м² даёт «30 250,00 BYN» (отображение) — совпадает с серверным `line_total_minor` = 3025000.
- [ ] В корзине и checkout у сумм товаров есть пометка «с НДС»; итог остаётся суммой товаров с НДС и доставки.
- [ ] SEO `priceRange` не противоречит seed-ценам с НДС (диапазон «2 420–2 860 BYN» или нейтральная формулировка).
- [ ] Тип `Product.price_byn_vat_minor` — `number`; фикстуры тестов обновлены; фронтенд собирается (`npm run typecheck`).
- [ ] `make verify` — PASS; `make e2e` — PASS.
- [ ] Отчёт в брифе; запись в `docs/CHANGELOG.md`; статус в `docs/TASKS.md`.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm test -- --run src/pages/CatalogPage.test.tsx src/pages/CartPage.test.tsx src/features/cart src/features/checkout src/pages/CheckoutPage.test.tsx
make verify
make e2e
```

## Ожидаемый результат
- Покупатель везде видит цену с НДС и пометку «с НДС»; расхождения между превью корзины и серверным итогом нет.
- Следующий таск (TASK-172) меняет только админку: ввод без НДС + живой расчёт с НДС.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `npm run typecheck`; `npm test -- --run` (48 файлов / 318 тестов); `npm run lint`; `make verify`; `make e2e`.
- Результаты: PASS. `Product.price_byn_vat_minor` — `number` (D-039); каталог показывает цену с НДС и подпись «Цена за 1 м² с НДС» (2 200 → 2 420,00 BYN); калькулятор/строка и итоги корзины/checkout считают превью по цене с НДС (12,5 м² → 30 250,00 BYN; корзина «Стоимость товаров (с НДС)»); SEO `priceRange` — 2420–2860 BYN; `make verify` — PASS; `make e2e` — 13 passed (каталог «2 420,00 BYN» с пометкой, итог оформления «30 365,63 BYN»).
- Известные проблемы / отклонения: изменение типа `Product.price_byn_vat_minor: number` потребовало синхронно поправить **только фикстуры** 5 тестов вне allowed-списка (`pages/DeliveryPage.test.tsx`, `pages/admin/AdminProductEditPage.test.tsx`, `pages/admin/AdminProductsPage.test.tsx`, `features/admin/lib/form.test.ts` + ожидание формы), т.к. `AdminProduct extends Product` и `summarizeCart` используют общий тип: `null`-значения стали ошибками typecheck. Функциональность админки не менялась (она — предмет TASK-172).
