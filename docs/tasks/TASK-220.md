# TASK-220 — Фиксированная полоса внутренних страниц: чип + заголовок, lead в контенте (frontend)

- **Статус:** DONE 2026-09-19
- **Этап:** 24
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + TypeScript 7 + Vite, feature-sliced (`pages`/`shared`), «контент — данные, не JSX» (§7).
- CSS: действующий «каменный» язык D-024/D-025 (`.hero`/`.page-hero`, `--stone-noise`, `--c-bronze*`, тёмный градиент, градиентный заголовок, `.eyebrow`, `.container`).
- Тесты: Vitest 5 + @testing-library/react (jsdom); Playwright e2e (D-015); сравнение геометрии через `boundingBox()` (jsdom не считает layout).

## Необходимые тесты (§39–40)
- Vitest `PageHero.test.tsx` (обновить): полоса содержит **только** eyebrow-чип и `h1`; `lead` в полосе не рендерится (`lead`-проп удалён); один `h1` на страницу.
- Vitest нового `PageLead.test.tsx`: рендерит текст подзаголовка как обычный абзац (не в полосе), класс контентного лида.
- Vitest страниц (`CatalogPage`, `ReviewsPage`, `ContactsPage`, `CartPage`, `CheckoutPage`, `DeliveryPage`, `AboutPage`): текст прежнего lead присутствует как **первый абзац контента** (вне `.page-hero`), `.page-hero` содержит только `h1`/чип; остальные сценарии — прежние и зелёные.
- E2E (`make e2e`): `.page-hero` на 7 страницах (`/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`) имеет **одинаковую высоту** (`boundingBox().height`, допустимое расхождение ≤1 px) на desktop 1280 и mobile 390; lead-абзац находится ниже полосы; главная — прежний `.hero` (не `.page-hero`); mobile — без горизонтального скролла; §39 (корзина → расчёт → checkout → заказ) и самовывоз — без регрессий.

## Цель
Сделать тёмную полосу внутренних страниц компактной и предсказуемой (D-045): только чип и заголовок, фиксированная высота — при переходах между страницами полоса не «скачет»; подзаголовок (lead) становится первым абзацем контента, логика/контракты/SEO не меняются.

## Контекст (только релевантное!)
- Решение **D-045** (обязательное): полоса — только eyebrow-чип и `h1`; lead переносится первым абзацем в контент; фиксированная высота (в образце владельца `height: 112px`) с рекомендованными отступлениями — `min-height` ~120 px (коридор 116–124), вертикальное центрирование, «заголовок — одна строка»; допустимый откат к виду D-044.
- D-044/D-024/D-025 (стиль v1): тот же визуальный язык (шум, тёмный градиент, бронзовый акцент/чип/градиентный заголовок); новые цвета/токены не вводятся. D-045 **частично отменяет** D-044 в части «lead в полосе» и поправляет формулировку D-044.
- Контракты `docs/API.md`/`docs/DATABASE.md`, backend, SEO-тексты (`SEOTexts`), логика корзины/checkout/карты — не меняются.
- Lead-тексты остаются данными (§7): `shared/content/pageHero.ts` (`catalog`, `reviews`, `contacts`, `cart`, `checkout`), `about.ts` (`intro`), `delivery.ts` (`lead`) — без дублирования в компонентах.

## Входные данные
- `frontend/src/shared/ui/PageHero.tsx` (+ `PageHero.test.tsx`) — сейчас рендерит `eyebrow`/`title`/`lead` в `.page-hero`.
- `frontend/src/shared/content/pageHero.ts`, `about.ts`, `delivery.ts` — тексты hero/lead.
- `frontend/src/index.css` — общие селекторы `.hero, .page-hero` (фон/бордер), `.page-hero__inner` (`padding-block: 2.75rem 2.5rem`), `.page-hero__title`, `.page-hero__lead`.
- 7 страниц с вызовом `PageHero`: `CatalogPage.tsx`, `DeliveryPage.tsx`, `ReviewsPage.tsx`, `AboutPage.tsx`, `ContactsPage.tsx`, `CartPage.tsx`, `CheckoutPage.tsx`; контентные контейнеры: `.container.catalog`, `.container.section.delivery-page`, `.container.reviews-page`, `.container.section.about-page`, `.container.section.contacts-page`, `.container.cart`, `.container.checkout-page`.
- Образец владельца: `tmp/variant-band.html` (gitignored; `height: 112px`, чип + `h1`, `.content-lead` первым абзацем).
- Тесты: `frontend/src/pages/*.test.tsx`, e2e `e2e/tests/public-pages.spec.ts` (тест D-044, ~строка 165), `e2e/tests/mobile.spec.ts`.

## Разрешено изменять (allowed files)
- `frontend/src/shared/ui/PageHero.tsx`, `frontend/src/shared/ui/PageHero.test.tsx`
- `frontend/src/shared/ui/PageLead.tsx` (новый) и `frontend/src/shared/ui/PageLead.test.tsx` (новый)
- `frontend/src/pages/CatalogPage.tsx`, `DeliveryPage.tsx`, `ReviewsPage.tsx`, `AboutPage.tsx`, `ContactsPage.tsx`, `CartPage.tsx`, `CheckoutPage.tsx`
- `frontend/src/pages/*.test.tsx` (точечные проверки полосы/лида; сценарии не переписывать)
- `frontend/src/index.css` (правила `.page-hero*`, добавление контентного класса лида; палитру/тему не переписывать)
- `e2e/tests/public-pages.spec.ts`, `e2e/tests/mobile.spec.ts` (проверки высоты полосы/лида/mobile)
- `docs/tasks/TASK-220.md` (отчёт), `docs/TASKS.md` (статус), `docs/TEST_PLAN.md` (итог), `docs/CHANGELOG.md`
- `tmp/` (gitignored: логи, скриншоты)

## Запрещено (forbidden)
- `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`.
- `frontend/src/features/**` — `DeliveryCalculator`, `CheckoutForm`, `cartStore`, `deliveryStore`, admin и др. не менять.
- `HomePage.tsx` и `shared/content/home.ts`; 404/500 (`ErrorPages`); админка (`pages/admin/**`); `SEOTexts`; логика корзины/checkout/карты/геокодинга.
- Новые зависимости/CDN; изменение токенов/палитры D-024/D-025; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `.page-hero` на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout` содержит **только** eyebrow-чип и `h1` (lead в полосе отсутствует); тексты заголовков прежние.
- [ ] Подзаголовок (lead) отрисован **первым абзацем контента** на каждой из 7 страниц; текст берётся из существующих модулей данных (§7), без дублирования.
- [ ] Высота `.page-hero` одинакова на всех 7 страницах (расхождение ≤1 px) на desktop 1280 и mobile 390 — полоса не «скачет» при переходах; реализовано через `min-height` ~120 px + вертикальное центрирование (коридор 116–124); заголовок помещается в одну строку на 390 px.
- [ ] Главная (`/`) не изменилась (`.hero`, без `.page-hero`); backend/контракты/SEO/логика (карта, расчёт, формы, store) не тронуты.
- [ ] Vitest: `PageHero`/`PageLead` + обновлённые страничные — PASS; `npm run lint`, `npm run typecheck`, `npm run build` — PASS.
- [ ] `make e2e` — PASS (равная высота полосы на 7 страницах, lead под полосой, mobile без горизонтального скролла, §39/самовывоз без регрессий).
- [ ] `make verify` — PASS.
- [ ] Отчёт в брифе заполнен; `docs/CHANGELOG.md` и `docs/TEST_PLAN.md` дополнены.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make e2e
make verify
```

## Ожидаемый результат
- Внутренние страницы: полоса фиксированной высоты (чип + заголовок), подзаголовок — первым абзацем контента; переходы между страницами без скачков полосы, функциональность без изменений. TASK-221 выпускает это на прод и проверяет смоуком.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-19**
- Команды:
  - `cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build` — PASS (lint — только прежние warning; Vitest **363 passed**, 51 файл; build ok).
  - `make e2e` — **18 passed**, в т.ч. новый `этап 24/D-045: полоса фиксированной высоты на 7 страницах, lead — первым абзацем контента` и обновлённый mobile-тест (7 страниц без горизонтального скролла).
  - `make verify` — PASS (docs-check, plan-check, security-check, gofmt, go test, lint/typecheck/Vitest 363/build, docker compose config).
  - измерительный прогон (одноразовый spec, удалён): высота `.page-hero` — **121 px** (120 `min-height` + 1 px border) на всех 7 страницах при 1280 и 390.
- Результаты:
  - `PageHero`: `lead`-проп удалён — в полосе только eyebrow-чип и `h1`; новый `PageLead` (`p.page-lead`) — подзаголовок первым абзацем контента (тексты — из `pageHero.ts`/`about.ts`/`delivery.ts`, §7).
  - `index.css`: `.page-hero__inner` — `min-height: 120px` + flex-центрирование, `padding-block: 0.5rem`; `.page-hero__title` без нижнего отступа; удалён `.page-hero__lead`; добавлен `.page-lead` (приглушённый цвет, мера 68ch).
  - 7 страниц (`/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`): `PageHero` без lead, `PageLead` первым ребёнком контентного контейнера.
  - Тесты: `PageHero` (полоса без lead, один `h1`, один `p`), новый `PageLead`, страничные проверки «lead — первый элемент контента и вне полосы».
  - E2E: одинаковая высота полосы (расхождение ≤1 px, коридор 116–124), заголовок — одна строка, lead ниже полосы, главная — прежний `.hero`, mobile 375/390 без horizontal scroll; §39/самовывоз/корзина — без регрессий.
  - Границы соблюдены: backend, миграции, `API.md`/`DATABASE.md`, `DECISIONS.md`, главная, админка, 404/500, `DeliveryCalculator`, store, SEO не менялись.
- Известные проблемы: нет (откат к виду D-044 допустим решением D-045).
