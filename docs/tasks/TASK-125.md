# TASK-125 — Дизайн-консистентность v1: единые кнопки/ссылки, меню подвала, отказ от `//`, копирование телефона

- **Статус:** DONE (2026-09-16)
- **Этап:** 13
- **Зависимости:** TASK-123 (ветка `design-v1`)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- CSS (custom properties, единый стиль кнопок/ссылок, состояния hover/focus/active, контраст), React (минимальные правки разметки Header/Footer/HomePage/ContactsPage), Clipboard API (`navigator.clipboard` + fallback), доступность (role=status для тоста), Vitest/Testing Library.

## Необходимые тесты (§39–40)
- Vitest: обновить/добавить тесты Header (телефон на десктопе копирует номер + тост), Footer (полный список меню без «Корзины»), HomePage (чипы без `//`).
- Существующие наборы (`npm test -- --run`) остаются зелёными; `make e2e` (9 passed) — без регрессий.

## Цель
Убрать «двухдизайновость»: на главной/внутри сайта кнопки и ссылки выглядят по-разному. Сделать единый «каменный» стиль по всему светлому сайту, полное меню в подвале и убрать декоративные `//`.

## Контекст (только релевантное!)
- Решения: **D-024** (точечный «каменный акцент», сайт остаётся светлым; бронзовая шкала `--c-bronze/-light/-dark`, шум) и **D-025** (ответы владельца 2026-09-16: единые кнопки/ссылки, меню подвала, отказ от `//`, копирование телефона на ПК).
- **Ключевая проблема (подтверждена владельцем):** `.button--primary` глобально = янтарь `--c-accent:#b7791f`, но `.hero .button--primary` переопределён в бронзовый градиент. Из-за этого **на одной главной** кнопка «Перейти в каталог» (hero) бронзовая, а «кнопка с телефоном» в секции «Контакты» (`HomePage.tsx:90`) — янтарная. На внутренних страницах все primary — янтарные.
- Телефон/e-mail на «Контактах» (`ContactsPage.tsx`) — обычные ссылки браузера (синие подчёркнутые), т.к. глобального стиля ссылок нет.
- Подвал (`shared/ui/Footer.tsx`) содержит **жёстко 2 ссылки** (Каталог, Главная), а шапка — список из 7 (дублирование).
- `//` встречается в: `index.css` → `.hero__eyebrow::before { content:'//' }`; `HomePage.tsx` → 4 чипа `<p className="section-chip">// …</p>`.

## Входные данные
- Ветка `design-v1` (коммит `a4ab90f`), якоря: теги `design-v0`, `pre-stone-design`.
- `frontend/src/index.css` (блоки `:root`, `.button*`, `.hero*`, `.section-chip`, `.site-footer*`, `.site-header__phone`).
- `frontend/src/shared/ui/Header.tsx`, `shared/ui/Footer.tsx`, `frontend/src/pages/HomePage.tsx`, `frontend/src/pages/ContactsPage.tsx`.

## Разрешено изменять (allowed files)
- `frontend/src/index.css`
- `frontend/src/shared/ui/Header.tsx`, `frontend/src/shared/ui/Footer.tsx`
- `frontend/src/shared/content/nav.ts` (**новый**, единый список меню)
- `frontend/src/shared/content/site.ts` (только если понадобится хелпер tel-href)
- `frontend/src/pages/HomePage.tsx` (чипы, поведение tel-кнопки)
- `frontend/src/pages/ContactsPage.tsx` (стилевые классы ссылок)
- соответствующие `*.test.tsx` этих компонентов
- `docs/TEST_PLAN.md` (дополнить строками новых frontend-тестов — как делалось для корзины/отзывов ранее)

## Запрещено (forbidden)
- Бэкенд/БД/nginx/деплой-скрипты, контракты API.md/DATABASE.md, новые зависимости/CDN.
- Менять тексты контента (кроме удаления `//`), логику корзины/каталога/форм.
- Тёмная тема целиком; смена основной разметки страниц.

## Критерии готовности (acceptance criteria)
- [x] Все `.button--primary` (в т.ч. tel-кнопка на главной и на внутренних страницах) — единый бронзовый градиент с тёмным текстом и штатным hover; удалить различающее переопределение `.hero .button--primary` (стиль задаётся один раз).
- [x] `.button--secondary` — единый «каменный» вид (тёмная/бронзовая рамка), читаемый и на светлых, и на тёмных блоках; проверить использования: `CartPage`, `DeliveryCalculator`, `NotFoundPage`, `ServerErrorPage`, `CartLine`.
- [x] Единый стиль ссылок (акцент/бронза, подчёркивание только при hover) как минимум для `a[href^="tel:"]`/`a[href^="mailto:"]` и ссылок в `.contacts-page__list`; шапка/подвал сохраняют свои тёмные стили.
- [x] Телефон в шапке: на **мобиле** (`≤760px`) — ссылка `tel:`; на **десктопе** — по клику копирует номер в буфер (`navigator.clipboard.writeText` + fallback `execCommand`) и показывает тост «Номер скопирован» (`role="status"`). Для консистентности то же поведение у tel-кнопки в секции «Контакты» на главной.
- [x] Подвал: вертикальный список всех разделов **кроме «Корзины»** (Главная, Каталог, Отзывы, О нас, Контакты, Доставка); список берётся из единого `shared/content/nav.ts` (шапка и подвал — один источник).
- [x] `//` убрано везде: удалён `content:'//'` у `.hero__eyebrow::before`; 4 чипа в `HomePage.tsx` без `//`.
- [x] Капсула-подпись в hero сохранена, но спокойнее (мягче фон/рамка). Подписи-чипы перед H2 сохранены (без `//`).
- [x] `npm run lint`/`typecheck`/`build` PASS, `make frontend-check` PASS, `make e2e` PASS, `make verify` PASS.
- [x] `docs/TEST_PLAN.md` дополнен строками новых frontend-тестов (кнопки/ссылки/меню подвала/копирование телефона) — единый источник тест-плана.
- [x] Новые скриншоты (главная, каталог, карточка, футер, контакты, отзывы) в `tmp/design-compare/` для приёмки владельцем.

## Команды проверки
```bash
cd frontend && npm run lint && npm run typecheck && npm test -- --run && npm run build
cd .. && make e2e && make verify
```

## Ожидаемый результат
- Кнопки/ссылки выглядят одинаково на всех страницах; в подвале — полное меню; `//` нет; телефон на ПК копируется с подсказкой. Готово к приёмке владельцем и merge `design-v1` → `master`.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-16)
- Команды: `npm run lint && npm run typecheck && npm test -- --run && npm run build` (WSL); `make e2e`; `make verify`; скриншоты `tmp/design-compare/shot-125.sh` → `v1-final/`.
- Результаты: lint/typecheck/build PASS; Vitest **240 passed** (43 файла; +11 к этапу: Header телефон/tost, Footer меню, HomePage чипы+копирование, рейтинг); `make e2e` **9 passed**; `make verify` PASS (stamp `af750c2`). Скриншоты: home-hero/home-full/footer/catalog-full/catalog-card-hover/contacts-full/reviews-full/reviews-list/reviews-form-hover (hover 3 → «★★★☆☆» при выбранной 5), header-phone-toast (тост «Номер скопирован»), header-mobile. Проверено: `.button--primary` — единый бронзовый градиент (hero-переопределения удалены), `.button--secondary` — прозрачный фон + бронзовая рамка + `color:inherit`; tel/mailto в светлом контенте — акцент без подчёркивания + hover; подвал — 6 пунктов из `nav.ts` без «Корзины»; `grep -rn '//'` по HomePage/hero — нет.
- Известные проблемы: —
