# TASK-151 — Форма адреса: поиск по действию пользователя вместо автодополнения

- **Статус:** TODO
- **Этап:** 16
- **Зависимости:** TASK-150
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/Vite (`features/delivery/components/AddressAutocomplete.tsx`), ARIA-паттерн combobox/listbox (уже реализован в D-032), тестирование «сколько запросов ушло» через мок `fetch`.

## Необходимые тесты (§39–40)
- Vitest `AddressAutocomplete.test.tsx`: **набор длинного адреса не делает ни одного запроса** (счётчик вызовов мока); нажатие «Найти»/Enter делает **ровно один** запрос; список вариантов рендерится, ↑/↓/Enter/Esc и выбор работают; сообщение «не найдено» показывается.
- E2E `e2e/tests/main-scenario.spec.ts` — адрес вводится и подтверждается кнопкой «Найти» (сценарий не должен опираться на появление списка по мере ввода).
- `make verify`, `make e2e`.

## Цель
Адрес ищется по явному действию пользователя (кнопка «Найти»/Enter): один адрес — один запрос к серверу, лимит 60/ч перестаёт мешать, а использование Nominatim перестаёт нарушать его политику (автодополнение запрещено — D-033).

## Контекст (только релевантное!)
- Решение `D-033` (принято владельцем): автодополнение по внешнему Nominatim прекращаем; поиск — по действию пользователя.
- Пункты владельца: «вот еще один косяк слишком много запросов!» (скриншот `Downloads/Screenshot 2026-09-17 234130.png` — «Слишком много запросов, попробуйте позже», при этом «Точка Б» уже выбрана); «А можно чтобы вместо авто дополнения покупатель вводит ул. Комсомольская 39 Смолевич а сайт выдавал правильные адреса или наиболее релевантные чтобы не спамить запросами?».
- Текущая механика: `useEffect` в `AddressAutocomplete.tsx` запускает `runSearch` после `debounce` на каждое изменение `value` — именно это даёт 10–40 запросов на один адрес. Кнопка «Найти» (`handleSubmit`) уже делает одиночный поиск и показывает список — её поведение сохраняется.
- Контракты: `API.md` §5.10 — **не меняется** (запрос `q`, до 5 кандидатов).
- Решения: `D-032` (автодополнение — пересматривается настоящим таском), `D-033`, §8 (лимит 60/ч остаётся как защита).

## Входные данные
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` (+ `AddressAutocomplete.test.tsx`), `features/delivery/api.ts`, `components/DeliveryCalculator.tsx` (передаёт `onSelect`), стили `.delivery-search`/`.address-autocomplete` в `frontend/src/index.css`.
- `e2e/tests/main-scenario.spec.ts`, заглушки `e2e/scripts/external-stubs.mjs`.

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` (+тест), `features/delivery/components/DeliveryCalculator.tsx` (+тест) — только в части подсказки/подтверждения ввода
- `frontend/src/index.css` — только блоки `.delivery-search*`, `.address-autocomplete*`
- `e2e/tests/main-scenario.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-151.md` (отчёт)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010)
- Backend (`backend/**`) — нормализация и bias делает TASK-150
- Лимиты/rate limit (§8) — не поднимаем и не отключаем
- Карта (`DeliveryMap.tsx`) и расчёт (`lib/delivery.ts`) — вне объёма (этап 17)
- Внешние API напрямую с фронта (§13.4): любые подсказки — только через backend или локальный справочник (TASK-153)

## Критерии готовности (acceptance criteria)
- [ ] Ввод/правка текста в поле **не порождает** запросов к `/api/delivery/geocode` (закрыто тестом со счётчиком)
- [ ] «Найти» и Enter выполняют один поиск и показывают список до 5 вариантов; выбор подставляет адрес и координаты точки Б (как сейчас)
- [ ] Клавиатурная доступность сохранена (↑/↓/Enter/Esc, `role=listbox/option`), пустой/короткий запрос — кнопка недоступна (порог 3 символа сохраняется)
- [ ] Пользователю понятно, что нужно нажать «Найти»: подсказка/подпись обновлены (совместно с TASK-152)
- [ ] E2E обновлён и PASS; `make verify` зелёный
- [ ] Прод-смоук: набор длинного адреса не увеличивает счётчик 429/число запросов (проверено логом/скриптом), адрес находится по «Найти»

## Команды проверки
```bash
cd frontend && npm test -- --run src/features/delivery/components/AddressAutocomplete.test.tsx
cd frontend && npm test -- --run src/features/delivery
make verify
make e2e
```

## Ожидаемый результат
- Один адрес = один запрос; лимит 60/ч практически недостижим при обычной работе.
- Политика Nominatim (запрет автодополнения) больше не нарушается.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE (2026-09-18)
- **Команды:**
  ```bash
  cd frontend && npm test -- --run src/features/delivery/components/AddressAutocomplete.test.tsx
  cd frontend && npm test -- --run src/features/delivery
  make verify
  make e2e
  ```
- **Результаты:** из `AddressAutocomplete` убран `useEffect`-debounce по `value` и экспорт `AUTOCOMPLETE_DEBOUNCE_MS`; ввод/правка текста больше не вызывает `/api/delivery/geocode`. Запрос к серверу — только по submit формы (кнопка «Найти») или Enter (явно в `onKeyDown`). Сохранены: combobox `role=listbox/option`, `aria-expanded/activedescendant`, клавиатура ↑/↓/Enter/Esc, закрытие по клику вне поля, `AbortController` (отмена устаревших/при размонтировании), порог 3 символа и блокировка кнопки. Тесты переписаны под новый контракт: набор длинного адреса = 0 вызовов; «Найти»/Enter = ровно 1; выбор варианта не запрашивает повторно; «не найдено»/502/клик вне/Esc — как раньше. E2E `main-scenario.spec.ts` теперь считает запросы: `pressSequentially` = 0, клик «Найти» = 1 (до этого уже использовал явную кнопку). Vitest по delivery — 35→(с TASK-152/153) 48 passed; `make e2e` — **12 passed**; `make verify` — PASS.
  - **Прод-смоук (2026-09-18, 9/9 PASS):** набор адреса = **0** запросов к `/api/delivery/geocode`, «Найти» = **1** (в т.ч. для `ул. Комсомольская 39 Смолевичи` и `Комсомольская 39`).
- **Известные проблемы:** нет. Локальные подсказки НП (TASK-153) появляются при вводе, но это не запросы к Nominatim — политика D-033 соблюдена.
