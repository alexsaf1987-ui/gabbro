# TASK-270 — Демо-подсказки форм: телефон +7 и пример адреса «Москва…» (frontend)

- **Статус:** DONE
- **Этап:** 30
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React-компоненты публичных форм (`features/checkout`, `features/contact`, `features/reviews`, `features/delivery`) + рыночный модуль `shared/content/market.ts` (D-050).

## Необходимые тесты (§39–40)
- Vitest (unit): плейсхолдеры телефона и подсказка адреса — BY-дефолт без профиля и `+7`/«Москва…» при `VITE_DEMO_PROFILE=moscow` (существующие тесты компонентов + новые кейсы профиля).

## Цель
В демо-профиле «Москва» убрать BY-подсказки: плейсхолдеры телефона в формах checkout/контактов/отзыва показывают `+7 …`, подсказка адреса — пример «Москва, Тверская 1». Вне профиля (прод/локально) тексты остаются прежними BY.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): «В подсказках до сих пор белорусский телефон `+375 (29) 123-45-67`… Подсказка как вводить адрес тоже старая и Белоруссии Смолевичи, Комсомольская 39».
- Решения: **D-050** решение 4 (география — профиль сборки `VITE_DEMO_PROFILE`, BY = дефолт), **D-053** решение 1 (подсказки — `marketValue`: BY-вариант дефолт, moscow-вариант — только демо); новый код в DECISIONS.md не требуется.
- Контракты: `API.md`/`DATABASE.md` не меняются; валидация телефона — 9–15 цифр (`ValidateOrderInput`/`ValidateContactInput`/`ValidateReviewInput`), `+7…` уже проходит.

## Входные данные
- `frontend/src/shared/content/market.ts` — `marketValue(byValue, moscowValue)` (читает env при каждом вызове, тестируется через `vi.stubEnv`).
- Текущие BY-тексты: `CheckoutForm.tsx` (`placeholder="+375 (29) 123-45-67"`), `ContactForm.tsx`/`ReviewForm.tsx` (`placeholder="+375 (__) ___-__-__"`), `AddressAutocomplete.tsx` (текст «…например: Смолевичи, Комсомольская 39…»).
- Образцы тестов профиля: `frontend/src/shared/content/contentMoscow.test.ts`, `market.test.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/features/checkout/components/CheckoutForm.tsx`
- `frontend/src/features/contact/components/ContactForm.tsx`
- `frontend/src/features/reviews/components/ReviewForm.tsx`
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx`
- `frontend/src/features/checkout/components/CheckoutForm.test.tsx`
- `frontend/src/features/contact/components/ContactForm.test.tsx`
- `frontend/src/features/reviews/components/ReviewForm.test.tsx`
- `frontend/src/features/delivery/components/AddressAutocomplete.test.tsx`
- `docs/TEST_PLAN.md` (попутно — новые unit-кейсы)

## Запрещено (forbidden)
- `API.md`, `DATABASE.md`, миграции, backend, админка — не трогать.
- Контентные модули §7 и их тексты (кроме указанных компонентов), другие компоненты/страницы.
- Менять валидацию телефона, e2e-сценарии, prod-настройки и демо-БД (это TASK-273).

## Критерии готовности (acceptance criteria)
- [ ] Без `VITE_DEMO_PROFILE` тексты — прежние BY (регресс-тесты существующих компонентов зелёные, ничего не изменилось).
- [ ] При `VITE_DEMO_PROFILE=moscow`: checkout — `+7 (999) 123-45-67`; контакты/отзыв — `+7 (___) ___-__-__`; подсказка адреса содержит «Москва, Тверская 1» и не содержит «Смолевичи/Комсомольская».
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS.
- [ ] `API.md`/`DATABASE.md` не изменялись.

## Команды проверки
```bash
cd frontend && npm test -- --run src/features/checkout/components/CheckoutForm.test.tsx \
  src/features/contact/components/ContactForm.test.tsx \
  src/features/reviews/components/ReviewForm.test.tsx \
  src/features/delivery/components/AddressAutocomplete.test.tsx
cd frontend && npm run lint && npm run typecheck && npm run build
make verify   # WSL: make verify
```

## Ожидаемый результат
- Публичные формы в демо-профиле показывают российские подсказки; BY-варианты сохранены как дефолт (откат = выпуск без профиля).
- TASK-273 проверяет подсказки на демо-стенде.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `npm test -- --run` по 4 компонентам (48 тестов), полный Vitest (413/56 файлов), `npm run lint`, `npm run typecheck`, `make verify` (WSL); демо-выпуск и смоук — TASK-273.
- Результаты: PASS. В профиле `moscow`: checkout — `+7 (999) 123-45-67`, контакты/отзыв — `+7 (___) ___-__-__`, подсказка адреса — «Москва, Тверская 1» без «Смолевичи»; без профиля — прежние BY-тексты (регресс-тесты зелёные). На демо-стенде подтверждено смоуком TASK-273 (`/contacts`, `/reviews`, `/checkout`, `/cart`).
- Известные проблемы: нет.
