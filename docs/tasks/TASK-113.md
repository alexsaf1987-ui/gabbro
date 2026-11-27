# TASK-113 — Доставка: автодополнение адреса (выпадающий список)

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** none (выполнять после TASK-112; перед TASK-114)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React-компонент combobox: `role=combobox/listbox/option`, `aria-expanded`, `aria-activedescendant`, roving-навигация.
- Debounce/AbortController, отмена устаревших запросов; Vitest + Testing Library (моки API).
- Go: параметры запроса Nominatim (`net/url`), тесты `httptest`.

## Необходимые тесты (§39–40)
- Unit (Vitest, mock `../api`): debounce (не более 1 запроса за паузу), минимум 3 символа, отмена предыдущего запроса, клавиатура ↑/↓/Enter/Esc, выбор → полный `display_name` в поле + `onSelect(lat, lon)`, ошибка 502 → сообщение без «залипания» списка.
- Backend: тест `platform/nominatim` — запрос содержит `countrycodes=by`, `limit=5`, `accept-language=ru`, `format=jsonv2`; пустой ответ → `[]`.
- Регресс: существующие `DeliveryCalculator.test.tsx` и 98 delivery-тестов — зелёные; `make e2e` (сценарий доставки с заглушкой) — PASS.

## Цель
Заменить ручной поиск адреса (кнопка «Найти» + список под полем) на автодополнение: пользователь вводит улицу с домом — под полем выпадает список кандидатов (город/улица/дом), выбор подставляет полный адрес и координаты точки Б.

## Контекст (только релевантное!)
- Замечание владельца: «идеально, чтобы было выпадающее окно: вводишь улицу с домом → выпадает список этой улицы с городами → пользователь выбирает свой адрес полностью».
- Контракт уже есть (менять НЕ нужно): `docs/API.md` §5.10 `GET /api/delivery/geocode?q=` — `q` 3…200, ответ `{items:[{lat,lon,display_name}]}`, до 5 кандидатов, 400/429/502.
- Текущий UI: `frontend/src/features/delivery/components/DeliveryCalculator.tsx` (форма + кнопка «Найти» + `<ul className="delivery-candidates">`). Используется на `/delivery` и на `/checkout`.
- D-032 (решение): UI-комбобокс поверх существующего §5.10; внутри backend Nominatim добавить `countrycodes=by` (склад в Борисове, работаем по Беларуси), API-контракт не меняется.
- D-006/§13.4/§15: фронтенд не ходит во внешние API напрямую; timeout/кэш/TTL Nominatim не меняются.

## Входные данные
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx`, `DeliveryCalculator.test.tsx`, `frontend/src/features/delivery/api.ts`, `config.ts`, `index.css` (секции delivery).
- `backend/internal/platform/nominatim/nominatim.go`, `nominatim_test.go`.
- `docs/API.md` §5.10, `docs/DECISIONS.md` D-006/D-014/D-032.

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` (новый) и `AddressAutocomplete.test.tsx` (новый)
- `frontend/src/features/delivery/components/DeliveryCalculator.tsx`, `DeliveryCalculator.test.tsx`
- `frontend/src/features/delivery/lib/**` (при необходимости: чистые помощники)
- `frontend/src/index.css` (стили `.delivery-search`/`.delivery-candidates` → вариант combobox)
- `backend/internal/platform/nominatim/nominatim.go`, `backend/internal/platform/nominatim/nominatim_test.go`
- `docs/TEST_PLAN.md` (дополнить тесты, если требуется)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` — контракт §5.10 не меняется (только поведение внутри backend).
- Форма checkout (`CheckoutForm.tsx`) и её поле адреса — вне объёма; адрес вводится через блок «Расчёт доставки».
- OSRM/цены/итоги, бэкенд-движок доставки, новые зависимости/CDN, секреты.
- Прямые запросы фронтенда к Nominatim/OSM (только свой backend).

## Критерии готовности (acceptance criteria)
- [ ] Ввод «Борисов, Ленина 10» (или аналогичного реального адреса) → после паузы (~350 мс) под полем появляется dropdown с ≥1 кандидатом; состав — читаемый `display_name` (город/улица/дом).
- [ ] Список закрывается по Esc, выбору, клику вне поля, очистке ввода; повторный ввод отменяет устаревший запрос (AbortController).
- [ ] Клавиатура: ↓/↑ — перемещение по вариантам, Enter — выбор, Esc — закрытие; `aria-expanded`/`aria-activedescendant`/`role=option` корректны; фокус остаётся в поле.
- [ ] Выбор подставляет полный адрес в поле, обновляет «Точка Б» (маркер/подпись), сбрасывает прежний расчёт (как сейчас `chooseDestination`); «Рассчитать доставку» работает по-прежнему.
- [ ] Кнопка «Найти» сохранена как fallback (можно оставить рядом) либо её поведение явно заменено с сохранением доступности; при ошибке 502 — понятное сообщение `describeDeliveryError`.
- [ ] Backend Nominatim шлёт `countrycodes=by`; тесты параметров запроса и пустого ответа — PASS.
- [ ] `npm test -- --run`, `go test ./...`, `make verify`, `make e2e` — PASS; скриншот dropdown — `tmp/design-compare/etap11/address-autocomplete.png`.

## Команды проверки
```bash
cd frontend && npm test -- --run
cd ../backend && go test ./internal/platform/nominatim/...
cd .. && make e2e
make verify
# ручная проверка на dev-стеке: /delivery и /checkout, ввод реального адреса, клавиатура
```

## Ожидаемый результат
- Новый переиспользуемый `AddressAutocomplete` (delivery), стилизованный dropdown; DeliveryCalculator обновлён без изменения серверных сумм.
- TASK-114 (самовывоз) строится поверх этого блока: при «Самовывоз» блок доставки не требуется.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `cd frontend && npx vitest run src/features/delivery/components/AddressAutocomplete.test.tsx src/features/delivery/components/DeliveryCalculator.test.tsx`; `cd backend && go test ./internal/platform/nominatim/...`; `make e2e`; `bash tmp/design-compare/shot-address.sh`; `make verify`.
- Результаты: новый `frontend/src/features/delivery/components/AddressAutocomplete.tsx` — combobox (`role=combobox/listbox/option`, `aria-expanded`, `aria-activedescendant`): debounce 350 мс, минимум 3 символа, отмена устаревших запросов (`AbortController` + id запроса), ↑/↓/Enter/Esc, закрытие по клику вне, выбор ставит полный `display_name` и координаты; кнопка «Найти» — fallback (немедленный поиск, отменяет debounce), ошибки — через `describeDeliveryError`. Выбранный адрес не перезапрашивается. `DeliveryCalculator` использует новый компонент; старый список `.delivery-candidates` удалён (CSS → `.address-autocomplete*`, опции ≥44px). Backend: `nominatim.Geocode` добавляет `countrycodes=by` (контракт §5.10 не менялся). Тесты: 9 новых Vitest (debounce/3 символа/отмена/клавиатура/Esc/клик вне/выбор/502/fallback) + обновлённые DeliveryCalculator — 17 PASS в двух файлах; backend nominatim — PASS (`wantPath` проверяет `countrycodes=by`); `make e2e` — 9 passed (обновлён селектор кандидата на `role=option`); `make verify` — PASS. Скриншот dropdown — `tmp/design-compare/etap11/address-autocomplete.png` (3 кандидата, `aria-activedescendant` после `↓`).
- Известные проблемы: нет (форма checkout `CheckoutForm` вне объёма — адрес вводится через блок расчёта доставки).
