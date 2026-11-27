# TASK-126 — Оценка в форме отзыва: доступный 5-звёздный рейтинг

- **Статус:** DONE (2026-09-16)
- **Этап:** 13
- **Зависимости:** none (можно делать параллельно с TASK-125)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React (контролируемый компонент-радиогруппа), доступность (role/aria, roving tabindex, клавиатура ←/→/Home/End), CSS (состояния hover/focus/checked, различимость не только цветом), Vitest/Testing Library.

## Необходимые тесты (§39–40)
- Vitest: обновить `features/reviews/components/ReviewForm.test.tsx` (сейчас проверяет `<select>` через `getByLabelText('Оценка *')` и `FormData.get('rating') === '5'`).
- Добавить: hover слева-направо; клик фиксирует; **повторный клик меняет** оценку; клавиатура (стрелки); значение уходит в `FormData`.
- `ReviewsList.test.tsx` (проверка `aria-label="Оценка: 5 из 5"`) остаётся зелёным.

## Цель
Заменить системный `<select>` «5 звёзд» на аккуратный 5-звёздный рейтинг: наведение подсвечивает звёзды слева-направо, клик фиксирует оценку, но её всегда можно переставить. Цвет — тёплое золото под сайт.

## Контекст (только релевантное!)
- Владелец (D-025): пункт 10 — «5 звёзд, наводишь — подсвечиваются слева направо, клик фиксирует»; **дополнение владельца:** «кликом фиксируем, но полностью не блокируем, чтобы можно было исправить случайное нажатие».
- Текущий код: `ReviewForm.tsx` → `<select id="review-rating">` с опциями 1..5; дефолт `rating: 5`.
- Показ уже опубликованных отзывов `ReviewsList.tsx` → `ratingStars()` возвращает `'★'.repeat(n) + '☆'.repeat(5-n)`; в списке нет цвета (наследует текст).
- Доступность (ТЗ §33): управление с клавиатуры, различимые состояния не только цветом.
- Цвета сайта: `--c-accent:#b7791f`, `--c-bronze:#c5a880`, `--c-bronze-dark:#a3845c`; целевое золото звёзд — **`#dcaf52`** (можно вынести в `--c-gold`).

## Входные данные
- Ветка `design-v1` (базовый дизайн «каменный акцент»).
- `frontend/src/features/reviews/components/ReviewForm.tsx`, `ReviewsList.tsx`, `frontend/src/index.css`, `frontend/src/features/reviews/lib/validateReview.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/features/reviews/components/ReviewForm.tsx`
- `frontend/src/features/reviews/components/StarRating.tsx` (**новый** — контролируемый виджет)
- `frontend/src/features/reviews/components/ReviewsList.tsx` (цвет/разметка звёзд)
- `frontend/src/features/reviews/components/*.test.tsx`
- `frontend/src/index.css` (стили `.star-rating`, `.reviews-list__rating`, при желании `--c-gold`)
- `docs/TEST_PLAN.md` (дополнить строкой тестов рейтинга)

## Запрещено (forbidden)
- Бэкенд (`rating` уже принимается API), контракты, новая логика валидации, новые зависимости.
- Менять тексты/разметку формы помимо блока «Оценка».

## Критерии готовности (acceptance criteria)
- [x] `<select>` заменён на `div role="radiogroup" aria-label="Оценка *"` c 5 элементами `role="radio"` (`<button type="button">`), у выбранного `aria-checked="true"`; `tabIndex` — «roving» (выбранный 0, остальные −1).
- [x] **Hover:** наведение курсора красит звёзды от 1 до наведённой золотым; уход курсора возвращает отображение к выбранному значению.
- [x] **Клик** фиксирует оценку; **повторный клик по другой звезде меняет** значение (элементы не `disabled`, состояние не «замораживается»).
- [x] **Клавиатура:** ←/→ перемещают и меняют оценку, Home/End — 1/5; видимый focus-ring.
- [x] Доступное имя «Оценка *» сохранено (тесты обновляются под `getByRole('radiogroup', { name: 'Оценка *' })`); каждое значение имеет понятное имя (напр. `aria-label="3 из 5"`).
- [x] Цвет: заполненные звёзды — `#dcaf52`, пустые — контуром/приглушённые (`#cfc9c1`); состояния различаются не только цветом.
- [x] `ReviewsList` использует те же золотые звёзды и `aria-label="Оценка: N из 5"`.
- [x] `FormData` при отправке содержит `rating` (дефолт 5, меняется кликом/клавиатурой).
- [x] `npm run lint`/`typecheck`/`build` PASS, `make frontend-check` PASS, `make e2e` PASS, `make verify` PASS; скриншот формы/списка в `tmp/design-compare/`.
- [x] `docs/TEST_PLAN.md` дополнен строкой о тестах 5-звёздного рейтинга (hover/клик/смена/клавиатура).

## Команды проверки
```bash
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make e2e && make verify
```

## Ожидаемый результат
- Форма отзыва без «сырого» селекта: аккуратные золотые звёзды с наведением и возможностью исправить оценку; список отзывов в той же палитре.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-16)
- Команды: `npm run lint && npm run typecheck && npm test -- --run && npm run build` (WSL); `make e2e`; `make verify`; скриншоты `reviews-list.png`/`reviews-form-hover.png` в `tmp/design-compare/v1-final/`.
- Результаты: новый `StarRating` (`role=radiogroup`, 5 × `role=radio`, roving tabindex, `aria-label="N из 5"`) + статичный `StarRow` для списка; золото `--c-gold:#dcaf52`, пустые — `#cfc9c1`, различие также формой ★/☆; hover/click/повторный клик/клавиатура (←/→/Home/End) под Vitest; `FormData.rating` — '5' по умолчанию, меняется кликом ('3'); `ReviewsList` — те же звёзды + `aria-label="Оценка: N из 5"`. Проверка на живом preview: hover 3 при выбранной 5 → текст «★★★☆☆». Vitest 240 passed, e2e 9 passed, verify PASS (stamp `af750c2`).
- Известные проблемы: —
