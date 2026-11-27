# TASK-210 — Единый «каменный» hero внутренних страниц (frontend)

- **Статус:** DONE 2026-09-18
- **Этап:** 23
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + TypeScript 7 + Vite, feature-sliced (`pages`/`features`/`shared`), «контент — данные, не JSX» (§7).
- Действующий «каменный» язык D-024/D-025: `.hero` в `index.css` (токены `--stone-noise`, `--c-bronze*`, тёмный градиент, градиентный заголовок), eyebrow-чипы, `.lead`, `.container`.
- Тесты: Vitest 5 + @testing-library/react (jsdom); Playwright e2e (D-015).

## Необходимые тесты (§39–40)
- Vitest `PageHero.test.tsx` (новый): eyebrow/title/lead рендерятся; необязательные eyebrow/lead не выводятся; заголовок — единственный `h1` страницы.
- Vitest страниц (точечно): `CatalogPage`, `ReviewsPage`, `PublicPages` (about/contacts), `DeliveryPage`, `CartPage`, `CheckoutPage` — есть `.page-hero` с прежним текстом `h1`; остальные сценарии (выбор способа получения, карта, формы, расчёты) — прежние и зелёные.
- E2E (`make e2e`): `.page-hero` + `h1` на внутренних страницах (`public-pages.spec.ts`); `mobile.spec.ts` — внутренние страницы без горизонтального скролла; §39 (корзина → расчёт → checkout без карты → заказ) и самовывоз — без регрессий.

## Цель
Убрать визуальный разрыв с главной: дать внутренним публичным страницам компактный «каменный» hero в языке D-024 (D-044), не меняя логику, контракты и SEO.

## Контекст (только релевантное!)
- Решение **D-044** (обязательное): `shared/ui/PageHero` + класс `.page-hero`; применение на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; главная (`/`), админка и 404/500 — вне объёма.
- D-024/D-025 (стиль v1): тёмный «чёрный габбро», бронзовая шкала, шум, бронзовый градиент заголовка; контент — данные (§7). Новые цвета/токены не вводятся.
- Контракты `docs/API.md`/`docs/DATABASE.md` не меняются; backend не трогается; `SEOTexts` (title/description/canonical) не меняются.

## Входные данные
- `frontend/src/index.css` — `.hero`/`.hero__inner/__eyebrow/__title/__subtitle/__actions` (D-024), `.container`, `.lead`, `.eyebrow`, страничные классы (`.catalog`, `.delivery-page`, `.reviews-page`, `.about-page`, `.contacts-page`, `.cart`, `.checkout-page`).
- `frontend/src/pages/`: `CatalogPage.tsx`, `DeliveryPage.tsx`, `ReviewsPage.tsx`, `AboutPage.tsx`, `ContactsPage.tsx`, `CartPage.tsx`, `CheckoutPage.tsx` — текущие `h1`/`eyebrow`/`lead`.
- `frontend/src/shared/content/`: `about.ts` (eyebrow/title/intro), `delivery.ts` (eyebrow/title/lead) — образец «контент — данные» (§7).
- `frontend/src/shared/ui/` — место общего компонента (там же Header/Footer).
- Тесты: `frontend/src/pages/*.test.tsx`, e2e `public-pages.spec.ts`, `mobile.spec.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/shared/ui/PageHero.tsx` (новый), `frontend/src/shared/ui/PageHero.test.tsx` (новый)
- `frontend/src/shared/content/pageHero.ts` (новый)
- `frontend/src/pages/CatalogPage.tsx`, `DeliveryPage.tsx`, `ReviewsPage.tsx`, `AboutPage.tsx`, `ContactsPage.tsx`, `CartPage.tsx`, `CheckoutPage.tsx`
- `frontend/src/pages/*.test.tsx` (точечные проверки `.page-hero`; сценарии не переписывать)
- `frontend/src/index.css` (добавление `.page-hero*` и расширение селекторов `.hero*`; палитру/тему не переписывать)
- `e2e/tests/public-pages.spec.ts`, `e2e/tests/mobile.spec.ts` (минимальные проверки hero/mobile)
- `docs/tasks/TASK-210.md` (отчёт), `docs/TASKS.md` (статус), `docs/TEST_PLAN.md` (итог), `docs/CHANGELOG.md`
- `tmp/` (gitignored: логи прогонов, скриншоты)

## Запрещено (forbidden)
- `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`.
- `frontend/src/features/**` — `DeliveryCalculator`, `CheckoutForm`, `cartStore`, `deliveryStore`, admin и др. не менять.
- Логика корзины/checkout/карты/геокодинга; `SEOTexts`; `HomePage.tsx` и `shared/content/home.ts`; 404/500 (`ErrorPages`); админка (`pages/admin/**`).
- Новые зависимости/CDN; изменение токенов/палитры D-024/D-025; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [x] `.page-hero` (шум + тёмный градиент + бронзовый акцент, eyebrow-чип, градиентный `h1`, lead) отрисован на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; тексты заголовков прежние (about/delivery — из своих модулей, остальные — `shared/content/pageHero.ts`).
- [x] Главная не изменилась; backend/контракты/поведение (карта, расчёт, формы, store) не тронуты.
- [x] Vitest: `PageHero` + обновлённые страничные — PASS; `npm run lint`, `npm run typecheck`, `npm run build` — PASS.
- [x] `make e2e` — PASS (hero на внутренних страницах, mobile без горизонтального скролла, §39/самовывоз без регрессий).
- [x] `make verify` — PASS.
- [x] Отчёт в брифе заполнен; `docs/CHANGELOG.md` и `docs/TEST_PLAN.md` дополнены.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make e2e
make verify
```

## Ожидаемый результат
- Внутренние страницы визуально в одном языке с главной (компактный каменный hero), функциональность без изменений. TASK-211 выпускает это на прод и проверяет смоуком.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-18
- Команды: `npm run lint && npm run typecheck && npm test -- --run && npm run build` (frontend, WSL); `make e2e`; `make verify` (WSL).
- Результаты:
  - lint/typecheck/build — PASS; Vitest — **362 passed** (50 файлов; `PageHero.test.tsx` — 2 теста, hero-проверки в `CartPage`/`CheckoutPage`/`CatalogPage`/`ReviewsPage`/`DeliveryPage`/`PublicPages`).
  - `make e2e` — **18 passed**: новый тест D-044 (`.page-hero` + `h1` на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; главная — прежний `.hero`), mobile 375 — внутренние страницы без горизонтального скролла; §39, самовывоз, отзывы — без регрессий.
  - `make verify` — PASS.
  - **Попутно (в рамках allowed `index.css`, найдено новым mobile-тестом):** исправлены давние переполнения на мобиле — мобильное сворачивание `.contacts-page__grid`/`.about-page__facts` стояло в каскаде раньше базовых правил и не действовало (`/about` 2px, `/contacts` 39px), форма отзыва вылезала из-за native file-input (`min-width: 0` у `.checkout-form__field` + `max-width: 100%` для `input[type=file]`, `/reviews` 12px).
- Известные проблемы: нет. Дальше по этапу: TASK-211 (прод-выпуск и смоук).
