# TASK-162 — Форма заказа: адрес доставки предзаполняется из выбранной точки

- **Статус:** TODO
- **Этап:** 17
- **Зависимости:** TASK-160 (обратный геокодинг даёт адрес для клика по карте); после TASK-151
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/Vite (`CheckoutPage.tsx`, `features/checkout/components/CheckoutForm.tsx`, `features/delivery/components/DeliveryCalculator.tsx`), синхронизация controlled-поля с внешним значением, Vitest + Testing Library.

## Необходимые тесты (§39–40)
- Vitest `DeliveryCalculator.test.tsx`: изменение адреса/выбор кандидата/клик по карте вызывает `onAddressChange` с актуальной строкой.
- Vitest `CheckoutForm.test.tsx`: поле «Адрес доставки» предзаполнено переданным адресом; ручная правка сохраняется; новое значение из калькулятора снова подставляется; при пустом адресе (самовывоз) поведение прежнее.
- Vitest `CheckoutPage.test.tsx`: адрес, выбранный в калькуляторе, доходит до формы заказа.
- E2E `e2e/tests/main-scenario.spec.ts`: после выбора адреса/расчёта поле «Адрес доставки» в форме заказа заполнено; заказ создаётся с тем же адресом в БД.
- `make verify`, `make e2e`.

## Цель
Адрес, выбранный в калькуляторе доставки (поиск §5.10 или клик по карте §5.11), автоматически предзаполняет поле `address` формы заказа и при этом остаётся редактируемым — покупатель не вводит адрес дважды.

## Контекст (только релевантное!)
- Решение `D-036` (владелец, 2026-09-18): «А дрес автоматом не проставляеться!» (скриншот `Downloads/Screenshot 2026-09-18 014532.png`). Прежнее отложение IN-001 в части адреса отменено владельцем.
- Текущее состояние: на `/checkout` есть два поля адреса — в `DeliveryCalculator` (`AddressAutocomplete`) и в `CheckoutForm` (`checkout-address`). Значение из калькулятора в форму не передаётся (`CheckoutForm` инициализирует `EMPTY_ORDER_FORM`).
- Контракты: `API.md` §5.5 (`POST /api/orders`, поле `address`) и §5.10/§5.11 — **не меняются**; новый endpoint не добавляется.
- Решения: `D-004` (суммы с сервера), `D-030` (самовывоз — без адреса доставки), `D-033`, `D-034`, `D-036`.

## Входные данные
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx` (+ тест) — уже принимает `onDestinationChange`/`onQuoteChange`; нужно отдавать и строку адреса.
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` — `onSelect`/`onValueChange` уже дают полный `display_name`/введённый текст.
- `frontend/src/features/checkout/components/CheckoutForm.tsx` (+ `CheckoutForm.test.tsx`), `frontend/src/pages/CheckoutPage.tsx` (+ тест), `frontend/src/features/checkout/lib/validateOrder.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx` (+тест) — только новый проп `onAddressChange`
- `frontend/src/features/checkout/components/CheckoutForm.tsx` (+тест), `frontend/src/pages/CheckoutPage.tsx` (+тест)
- `e2e/tests/main-scenario.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-162.md` (отчёт), `docs/TEST_PLAN.md`

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010) — поле `address` уже есть, формат заказа не меняется
- Backend (`backend/**`), геометрия маршрута и линия на карте (TASK-161), reverse-геокодинг (TASK-160)
- Обязательность/валидация контактов (`validateOrder.ts`) — IN-001 в части обязательности не меняется
- Карта (`DeliveryMap.tsx`) и расчёт (`lib/delivery.ts`)
- Автоподстановка адреса в форму заказа при **самовывозе** (там адреса доставки нет)

## Критерии готовности (acceptance criteria)
- [ ] Адрес из калькулятора доставки (поиск/клик по карте) предзаполняет поле «Адрес доставки» формы заказа
- [ ] Поле остаётся редактируемым: ручная правка не сбрасывается сама; новое изменение адреса в калькуляторе снова подставляет актуальное значение
- [ ] `POST /api/orders` уходит тот же адрес, что показан в форме (проверено e2e/БД)
- [ ] Самовывоз: поле адреса доставки не появляется/не предзаполняется, поведение не меняется
- [ ] `make verify` зелёный, `make e2e` PASS

## Команды проверки
```bash
cd frontend && npm test -- --run src/features/checkout src/features/delivery
make verify
make e2e
```

## Ожидаемый результат
- Покупатель видит выбранный адрес уже в форме заказа и при необходимости правит его.
- Следующий таск (TASK-161) не затрагивает эту логику.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE (2026-09-18)
- **Команды:**
  ```bash
  cd frontend && npm test -- --run src/features/checkout src/features/delivery
  make verify
  make e2e
  ```
- **Результаты:**
  - `DeliveryCalculator`: новый проп `onAddressChange`; `updateAddress` вызывается при ручном вводе, выборе локальной подсказки/кандидата и после reverse-геокодинга клика по карте (TASK-160).
  - `CheckoutPage`: хранит `deliveryAddress` (из калькулятора) и передаёт в `CheckoutForm` (`deliveryAddress`); при самовывозе адрес не передаётся.
  - `CheckoutForm`: поле «Адрес доставки» инициализируется адресом из калькулятора и синхронизируется при его изменении (`useEffect`); ручная правка сохраняется, новое значение из калькулятора перекрывает; в `POST /api/orders` уходит текущее содержимое поля. Контракты не менялись.
  - **Тесты:** `CheckoutForm.test.tsx` +2 (предзаполнение и уход в заказ; ручная правка + перезапись новым значением), `CheckoutPage.test.tsx` +1 (адрес из калькулятора → форма → заказ), `DeliveryCalculator` — проверено, что `onAddressChange` получает адрес. E2E главного сценария теперь НЕ заполняет адрес вручную: адрес из калькулятора предзаполнен и именно он записан в `orders.address` (проверка в БД). `make verify` — PASS, `make e2e` — **13 passed**.
- **Известные проблемы:** при смене точки в калькуляторе после начала правки поля адрес перезаписывается актуальным из калькулятора (согласовано с D-036); если точка выбрана только кликом, а reverse не дал адреса — поле остаётся пустым (пользователь вводит вручную).
  - **Прод-смоук (2026-09-18, 7/7 PASS, `tmp/t17-address-smoke.mjs`):** выбор «39, Комсомольская улица… Смолевичи» в калькуляторе → «Рассчитать доставку» → поле «Адрес доставки *» формы заказа уже содержит тот же адрес; ручная правка поля сохраняется; скриншот `tmp/design-compare/etap17/checkout-address-filled.png`.
