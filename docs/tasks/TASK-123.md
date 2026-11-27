# TASK-123 — Дизайн: «каменный акцент» P0+P1 (перенос из референса)

- **Статус:** DONE (2026-09-16; ветка `design-v1`, коммит 34c41ca)
- **Этап:** 13
- **Зависимости:** none (решение D-024; референс docs/design/reference-karel-diabaz.html)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- CSS (custom properties, градиенты, background-clip:text, box-shadow-эффекты, tabular-nums), React-компоненты (точечные правки разметки при необходимости), Vitest/Testing Library.

## Необходимые тесты (§39–40)
- `make frontend-check` (tsc typecheck + oxlint + Vitest — сейчас 229+ тестов) — PASS;
- `make e2e` (сейчас 9 passed) — прошлые сценарии не деградируют;
- визуальная проверка: сравнение с веткой design-v0 (скриншоты главной/каталога/футера).

## Цель
Перенести на наш светлый магазин точечный набор «каменных» элементов из референса (тёмный hero главной, бронзовая шкала, каменный шум, моноцифры, свечение карточек — P0; градиентные заголовки, чипы, тёмный футер, бронзовый тост — P1) **только статикой CSS**, не меняя логику, страницы каталога/заказа и не трогая бэкенд/БД/nginx.

## Контекст (только релевантное!)
- Решение **D-024** (docs/DECISIONS.md) — полный список P0/P1/P2, запреты, методика веток (читать полностью!).
- Референс: `docs/design/reference-karel-diabaz.html` (копия `Downloads/code_artifact.html`). Ключевые значения из него:
  - палитра stone: `#0a0b0d` (950), `#121417` (900), `#181b20` (850), `#21252d` (800), `#323742` (700), `#484e5c` (600);
  - палитра bronze: `#dfc199` (400), `#c5a880` (500), `#a3845c` (600), `#755c3c` (700);
  - каменный шум: `background-image: radial-gradient(rgba(255,255,255,0.035) 1px, transparent 0); background-size: 16px 16px;` (.stone-noise);
  - свечение: `box-shadow: 0 0 25px -5px rgba(197,168,128,0.15)` + `border-color: rgba(197,168,128,0.5)` (.border-glow:hover);
  - бронзовое свечение крупных кнопок: `box-shadow: 0 0 35px -8px rgba(197,168,128,0.25)` (.bronze-glow).
- Наш текущий дизайн-токен — `frontend/src/index.css` `:root`: `--c-bg:#f6f4f0`, `--c-surface:#ffffff`, `--c-text:#211d1a`, `--c-text-soft:#5c554e`, `--c-accent:#b7791f`, `--c-accent-dark:#8f5c14`, `--c-stone:#181a1d`, `--c-stone-soft:#2c3138`, `--c-border:#e3ddd3`, `--c-error:#b3261e`.
- Главная — `frontend/src/pages/HomePage.tsx`, BEM-разметка УЖЕ есть: `.hero`, `.hero__inner`, `.hero__eyebrow`, `.hero__title`, `.hero__subtitle`, `.hero__actions`, `.advantage-list`, `.advantage-card`, `.container`, `.section` — **перекрашиваем существующие классы, структуру не ломаем**.
- Шапка — `frontend/src/app/Layout.tsx`: `.site-header` УЖЕ тёмный (`--c-stone #181a1d`); там же футер (найти класс футера в Layout.tsx).
- Тесты главной — `frontend/src/pages/HomePage.test.tsx` (не ломать; при добавлении новых классов/блоков — дополнить).

## Входные данные
- `docs/design/reference-karel-diabaz.html` (референс);
- `frontend/src/index.css` (все переменные и стили);
- `frontend/src/pages/HomePage.tsx`, `frontend/src/app/Layout.tsx`.

## Разрешено изменять (allowed files)
- `frontend/src/index.css` (основная работа);
- `frontend/src/app/Layout.tsx` (только футер и шапка: классы/разметка для тёмного футера и чипов, если нужно);
- `frontend/src/pages/HomePage.tsx` (только hero-блок: добавление текстуры/градиентов класссами, без изменения текстов/контента);
- `frontend/src/pages/HomePage.test.tsx` (только при фактическом изменении разметки, с объяснением);
- `docs/tasks/TASK-123.md` (отчёт), `docs/CHANGELOG.md` (краткий отчёт), `docs/TASKS.md` (статус).

## Запрещено (forbidden)
- Бэкенд, БД, миграции, nginx, docker, контракты (API.md/DATABASE.md), админка, каталог/карточка/корзина/checkout/отзывы/контакты/доставка (их страницы и логика), роуты;
- любые новые npm-зависимости (Tailwind, шрифты, CSS-фреймворки);
- внешние CDN/Google Fonts; SVG `feTurbulence` в большом масштабе; тёмная тема целиком;
- чужие данные из референса (названия, телефоны, реквизиты, цены) — только стилевые приёмы и палитра.

## Критерии готовности (acceptance criteria)
- [ ] В `index.css` добавлена бронзовая шкала (`--c-bronze{,-light,-dark}`) и она реально используется.
- [ ] Hero главной — тёмный «чёрный габбро» (фон-градиент тёмный, текст светлый, бронзовые акценты на заголовке/бейдже/кнопке), разметка hero__* не сломана (тесты HomePage проходят).
- [ ] Каменный шум применён минимум к hero и футеру (CSS-точки).
- [ ] Цены/артикулы/характеристики — `tabular-nums` (без прыжков ширины).
- [ ] Карточки каталога при hover — бронзовое свечение (без изменения их вёрстки, только общие стили селекторами).
- [ ] Градиентные заголовки на главной (H1 hero + H2 секций) — `background-clip:text`.
- [ ] Чипы-надзаголовки «// …» перед H2 минимум на главной (моноширинный, бронза).
- [ ] Футер — тёмный (в тон шапке), контакты бронзой.
- [ ] Бронзовый тост: уведомление корзины/форм выглядит в новом стиле (найти существующий тост/при «добавлено в корзину»; если общего тоста нет — не создавать новый механизм, пропустить с пометкой в отчёте).
- [ ] `make frontend-check` PASS; `make e2e` PASS (9 passed); `make verify` PASS (docs-check/security-check).
- [ ] Визуально сравнено с design-v0: скриншоты главной/каталога/футера обеих версий сохранены в `tmp/design-compare/` (вне git).

## Команды проверки
```bash
cd frontend && npx tsc -b && npx oxlint && npx vitest run   # или make frontend-check (WSL)
make e2e
make verify
# визуально: сборка + сравнение с веткой design-v0 (git checkout)
npm run build && npm run preview   # смотреть главную/каталог локально
```

## Ожидаемый результат
- Сайт остаётся тем же по логике (все страницы/функции нетронуты), но «каменный» внешне: тёмный hero и футер, бронза и шум, моноцифры, свечения, градиенты, чипы. Стиль в одной ветке `design-v1`; откат — `git checkout design-v0` + deploy.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE (2026-09-16)
- **Ветка:** `design-v1` (от `design-v0`), коммит `34c41ca`.
- **Команды:**
  - `npm run lint` — PASS (только pre-existing warning'и) · `npm run typecheck` — PASS · `npm test -- --run` — **229 passed**;
  - `npm run build` — PASS (CSS 39.96 КБ / gzip 11.58 КБ);
  - `make e2e` — **9 passed** (сценарии этапов 6–9 не деградировали);
  - `make verify` — PASS;
  - скриншоты: `npx vite preview` + Playwright (`tmp/design-compare/shot.mjs`, вне git) → `tmp/design-compare/v0/` и `tmp/design-compare/v1/` (`home-hero/full`, `catalog-full/card-hover`, `footer`).
- **Результаты по критериям:**
  - бронзовая шкала `--c-bronze/-light/-dark` добавлена и используется (hero, чипы, карточки, футер, тост) — PASS;
  - тёмный hero «чёрный габбро» (градиент `#262a31→#0a0b0d`, шум, бронзовый чип-надзаголовок, градиентный H1, бронзовые кнопки), разметка `hero__*` и `HomePage.test.tsx` не сломаны — PASS;
  - каменный шум (CSS `radial-gradient`-точки, `--stone-noise`) применён к hero и футеру — PASS;
  - `tabular-nums` для цен/характеристик/номеров (каталог, калькулятор, корзина, checkout, доставка, админка) — PASS;
  - бронзовое свечение карточек при hover (`product-card`/`advantage-card`/`gallery__item`/`reviews-list__item`, только CSS-селекторы) — PASS;
  - градиентные H2 секций и H1 hero (`background-clip:text` под `@supports`, fallback — сплошной цвет) — PASS;
  - чипы-надзаголовки `// …` перед H2 главной (моноширинный, бронза) — PASS;
  - футер тёмный в тон шапке (градиент + шум + бронзовая граница), контакты бронзой — PASS;
  - бронзовый тост «✓ Добавлено» (существующий `.calculator__added`, `role=status`, механизм не создавался) — PASS.
- **Отклонения от брифа (осознанные):**
  - `HomePage.tsx` изменён не только в hero: добавлены декоративные `<p class="section-chip">// …</p>` перед H2 (критерий готовности «чипы перед H2 на главной» требовал разметки; тексты — свои, тесты не затронуты). Стилевой остальной объём — только CSS.
  - `vite.config.ts`/зависимости не трогались; ни одного нового пакета/CDN.
- **Известные проблемы / ожидает владельца:** выбор финальной версии (v1 обязательна; v2 — опциональный TASK-124) и merge в master + деплой `deploy.sh` — за владельцем (критерий закрытия Этапа 13).