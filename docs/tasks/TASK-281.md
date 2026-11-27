# TASK-281 — Подсказка адреса демо: реальный московский адрес БЦ (frontend)

- **Статус:** DONE
- **Этап:** 31
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Компонент `AddressAutocomplete` + рыночный профиль `shared/content/market.ts` (D-050).

## Необходимые тесты (§39–40)
- Vitest (unit): в `moscow`-профиле подсказка содержит «Москва, Пресненская набережная, 12» и не содержит «Тверская 1»/«Смолевичи»; без профиля — прежний BY-пример «Смолевичи, Комсомольская 39».

## Цель
Заменить демо-пример адреса в подсказке на реальный московский адрес бизнес-центра: «Москва, Пресненская набережная, 12» (Москва-Сити, Башня Федерация). Вне профиля остаётся BY-пример.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): «Адрес не надо делать Тверская 1 а что-то типа адреса бизнес-центра (реальный московский адрес)».
- Решения: **D-053** решение 1 (подсказки — `marketValue`, BY-дефолт), **D-054** решение 2 (пример — реальный адрес московского БЦ; справочник и геокодинг не меняются).
- Контракты: `API.md`/`DATABASE.md` не меняются; `VITE_SETTLEMENTS_URL`/датасет МО не затрагиваются.

## Входные данные
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` — `marketValue('Город, улица, дом — например: Смолевичи, Комсомольская 39…', '…Москва, Тверская 1…')`.
- `frontend/src/features/delivery/components/AddressAutocomplete.test.tsx` — кейсы профиля (строка ~268: ожидает «Москва, Тверская 1»).

## Разрешено изменять (allowed files)
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx`
- `frontend/src/features/delivery/components/AddressAutocomplete.test.tsx`
- `docs/TEST_PLAN.md` (попутно)

## Запрещено (forbidden)
- Справочник `addressHints.ts`/датасет МО, backend/геокодинг, другие компоненты.
- Backend, админка, `API.md`/`DATABASE.md`, миграции, e2e-сценарии, прод-деплой.
- Менять BY-пример (должен остаться дефолтом).

## Критерии готовности (acceptance criteria)
- [ ] При `VITE_DEMO_PROFILE=moscow` подсказка: «Город, улица, дом — например: Москва, Пресненская набережная, 12. Затем нажмите «Найти».»; «Тверская 1» и «Смолевичи/Комсомольская» отсутствуют.
- [ ] Без профиля подсказка — прежняя BY (регресс-тест зелёный).
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS.
- [ ] `API.md`/`DATABASE.md` не изменялись.

## Команды проверки
```bash
cd frontend && npm test -- --run src/features/delivery/components/AddressAutocomplete.test.tsx
cd frontend && npm run lint && npm run typecheck && npm run build
make verify
```

## Ожидаемый результат
- Демо-подсказка адреса показывает реальный московский адрес БЦ; TASK-282 проверяет на демо-стенде.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `npm test -- --run src/features/delivery/components/AddressAutocomplete.test.tsx`, полный Vitest (415/56), `npm run lint`, `npm run typecheck`, `npm run build`, `make verify`; демо-смоук TASK-282.
- Результаты: PASS. В профиле `moscow` подсказка — «Город, улица, дом — например: Москва, Пресненская набережная, 12. Затем нажмите «Найти».»; «Тверская 1» и «Смолевичи» отсутствуют; без профиля — прежний BY-пример. На демо подтверждено смоуком (`/cart`).
- Известные проблемы: нет.
