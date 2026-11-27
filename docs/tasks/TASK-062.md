# TASK-062 — Checkout UI (форма заказа, итог с сервера, номер заказа)

- **Статус:** DONE
- **Этап:** 6
- **Зависимости:** TASK-061 (`POST /api/orders`), TASK-053 (DeliveryCalculator/карта), TASK-040 (cartStore)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §16 (перед отправкой — итог: товары/площадь/количество/вес/стоимость товаров/расстояние/транспорт/стоимость доставки/итог; после — backend пересчитывает), API.md §5.5, §26 (ошибки в UI), §40 (без «ложной» цены — суммы только с сервера, D-004), D-012 (Vitest).

## Необходимые тесты (§39–40)
- Unit (api): `createOrder` — корректное тело запроса и парсинг 201/§26 (fetch-моки).
- Component (`CheckoutForm`): валидация полей (имя 2…100, телефон, email, адрес 5…500, комментарий ≤2000); отправка → success с `order_number`; ошибки сервера (VALIDATION/OVERWEIGHT/502/RATE_LIMITED) — сообщение без цены; повторная отправка недоступна во время запроса.
- Component (`CheckoutPage`, `DeliveryCalculator` замокан): пустая корзина — подсказка; без quote — кнопка оформления недоступна; quote получен → итоги с сервера и форма; success → корзина очищена (`clearCart`), показан номер заказа.
- Regression: `npm run lint` + `npm run typecheck` + `npm test -- --run` + `npm run build`; `make verify`.

## Цель
Страница `/checkout`: итог заказа (все числа с сервера через `POST /api/delivery/quote` — D-004), форма покупателя (§16), отправка `POST /api/orders`, экран успеха с номером заказа. Никакого расчёта на клиенте; при ошибке — сообщение без цены (§40).

## Контекст (только релевантное!)
- §16: обязательные поля — имя, телефон, email, адрес доставки; дополнительно — комментарий. Перед отправкой — итог (список §16). Backend пересчитывает всё.
- §18: покупатель видит номер заказа.
- API.md §5.5: `customer{name,phone,email}`, `address`, `destination{lat,lon}`, `comment`, `items[{product_id,area_m2}]`; ответ 201 `{order_number, status, currency, products_total_minor, delivery_total_minor, total_minor, distance_km, total_weight_kg, lines, created_at}`.
- D-004: клиент — только превью; финальные суммы — с сервера. D-013: корзина `{product_id, area_m2}`.

## Входные данные
- `frontend/src/pages/DeliveryPage.tsx` (паттерн загрузки корзины), `features/delivery/components/DeliveryCalculator.tsx` (карта+геокодинг+quote; добавить опциональные колбэки `onQuoteChange`/`onDestinationChange`), `features/delivery/lib/errors.ts`, `shared/api/{client,types}.ts`, `features/cart/api.ts`, `shared/lib/cartStore.ts`, `app/AppRoutes.tsx`, `index.css`, `shared/ui/Header.tsx`.

## Разрешено изменять (allowed files)
- `frontend/src/features/checkout/**` (новые: `api.ts`+test, `components/CheckoutForm.tsx`+test, `lib/validateOrder.ts`+test, `lib/orderError.ts`+test); `frontend/src/pages/CheckoutPage.tsx`+test (новые); `frontend/src/features/delivery/components/DeliveryCalculator.tsx`+test (опциональные колбэки `onQuoteChange`/`onDestinationChange` и CTA `checkoutHref`, без изменения поведения); правки `app/AppRoutes.tsx`+test, `pages/{CartPage,DeliveryPage}.tsx`, `shared/api/types.ts` (аддитивные типы заказа §5.5), `index.css`, `docs/tasks/TASK-062.md`, `docs/TEST_PLAN.md`.

## Запрещено (forbidden)
- Считать стоимость на клиенте; хранить цены в localStorage; менять backend/контракты; TODO/заглушки; секреты.

## Критерии готовности (acceptance criteria)
- [ ] `/checkout` (рост из корзины/доставки): пустая корзина — подсказка; карта/адрес → quote (сервер) → блок итога (§16) + форма обязательно.
- [ ] Форма: name/phone/email/address/comment; клиентская валидация §9; submit → `POST /api/orders` → success: `order_number`, статус, суммы с сервера; корзина очищена.
- [ ] Ошибки: OVERWEIGHT/502/VALIDATION/RATE_LIMITED — понятные сообщения без «ложной» цены.
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; отчёт заполнен.

## Команды проверки
```bash
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
# smoke (WSL): migrate+seed+backend+vite → /catalog → /cart → /checkout → заказ с номером
```

## Ожидаемый результат
- Полный цикл §39 (публичная часть): каталог→корзина→доставка→заказ→номер; TASK-063 строит E2E по этому сценарию.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build`; смоук полного цикла — в E2E (TASK-063)
- Результаты: PASS — `/checkout` (маршрут из корзины «Оформить заказ» и из доставки CTA): карта/адрес → quote с сервера → итог §16 + форма (имя/телефон/email/адрес/комментарий) → `POST /api/orders` → экран «Заказ оформлен» с номером, корзина очищена; ошибки OVERWEIGHT/502/429/VALIDATION — сообщения без «ложной» цены; `DeliveryCalculator` — опциональные `onQuoteChange`/`onDestinationChange`/`checkoutHref`. Итого 134 Vitest-теста (+16 новых), oxlint/tsc/build — PASS.
- Известные проблемы: нет.