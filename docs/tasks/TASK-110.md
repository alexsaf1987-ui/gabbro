# TASK-110 — Меню: выравнивание навигации (шапка и подвал)

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- CSS (grid/flex, BEM-модификаторы `frontend/src/index.css`), React-разметка `Header.tsx`/`Footer.tsx`.
- Vitest + @testing-library/react (jsdom) для структуры меню.

## Необходимые тесты (§39–40)
- `frontend/src/shared/ui/Header.test.tsx`: меню из `navItems`, бейдж корзины, без изменения состава.
- `frontend/src/shared/ui/Footer.test.tsx`: полное меню подвала (6 пунктов, без «Корзины»), порядок пунктов.
- Визуальная приёмка (скриншоты) — обязательна: jsdom не проверяет геометрию (D-031).

## Цель
Выровнять навигационные меню: в подвале пункты встают по левому краю своей колонки (как остальные блоки), в шапке — стабильная сетка: одинаковые отступы/высота пунктов, бейдж корзины и активное состояние не сдвигают пункты, телефон/логотип выровнены по контейнеру.

## Контекст (только релевантное!)
- Замечание владельца (ручной прогон 2026-09-17, скриншот `Downloads/Screenshot 2026-09-16 002130.png`, страница «Контакты»): «выровнить меню».
- Факт: `.site-footer__nav { align-items: flex-end; }` — пункты подвала прижаты вправо, тогда как «Габбро-диабаз», контакты и все страницы выровнены по левому краю контейнера (`frontend/src/index.css`, секции `/* ---------- Footer ---------- */` и `/* ---------- Header ---------- */`).
- Шапка: `.site-nav { margin-inline: auto; }` — меню центрируется в остатке ширины между логотипом и телефоном; при появлении бейджа «Корзина N» и разной ширине телефона пункты сдвигаются.
- D-025: единый список меню — `frontend/src/shared/content/nav.ts` (состав НЕ меняется); подвал без «Корзины».
- D-031: решение по выравниванию и бронзовому бейджу корзины (TASK-111).
- Связанные: TASK-111 (стиль бейджа) — выполнять после TASK-110.

## Входные данные
- `frontend/src/shared/ui/Header.tsx`, `Footer.tsx`, `frontend/src/index.css` (правила `.site-header*`, `.site-nav*`, `.site-footer*`, медиа ≤760px).
- `frontend/src/shared/content/nav.ts` (источник пунктов), тесты Header/Footer.
- Скриншоты текущего дизайна: `tmp/design-compare/v1-final/` (footer.png, header-mobile.png).

## Разрешено изменять (allowed files)
- `frontend/src/shared/ui/Header.tsx`, `frontend/src/shared/ui/Footer.tsx`
- `frontend/src/shared/ui/Header.test.tsx`, `frontend/src/shared/ui/Footer.test.tsx`
- `frontend/src/index.css` (только секции Header/Footer/адаптив)
- `tmp/` — скриншоты приёмки (gitignored)

## Запрещено (forbidden)
- `frontend/src/shared/content/nav.ts` — состав/порядок пунктов меню не менять.
- Бэкенд, БД, контракты `docs/API.md`/`docs/DATABASE.md`, роутинг страниц.
- Новые зависимости и внешние CDN; изменение бренд-палитры (только выравнивание/геометрия).

## Критерии готовности (acceptance criteria)
- [ ] ≥761px: пункты подвала выровнены по **левому** краю колонки (совпадают по x с «Габбро-диабаз» и контактами), шаг между пунктами одинаковый.
- [ ] ≥761px: пункты шапки имеют одинаковые `padding`/высоту; активное состояние не меняет ширину пункта и положение соседей; бейдж «Корзина N» не сдвигает пункты (проверено с товаром в корзине и без).
- [ ] ≤760px: бургер-панель и подвал без «пляшущих» отступов, кликабельные зоны ≥44px, бейдж корзины читается.
- [ ] Состав/порядок меню не изменился (`nav.ts` не тронут): шапка 7 пунктов, подвал 6.
- [ ] Скриншоты приёмки (header с бейджем/без, footer, mobile-меню) сложены в `tmp/design-compare/etap11/` и согласованы с владельцем.
- [ ] `npm test -- --run` (Header/Footer и весь набор) — PASS; `make verify` — PASS.

## Команды проверки
```bash
# в WSL, из корня репозитория; сложные проверки — скрипт-файлом в tmp/ (AGENTS.md)
cd frontend && npm test -- --run
cd .. && make verify
# скриншоты: vite dev/preview + npm run build (tmp/design-compare/serve-dist.mjs), desktop 1280 и mobile 390
```

## Ожидаемый результат
- Подвал: меню визуально выровнено с остальными колонками; шапка: геометрия пунктов стабильна при любом состоянии корзины.
- CSS-правки только в секциях Header/Footer; TASK-111 добавляет бронзовый бейдж поверх стабильной сетки.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `cd frontend && npx vitest run src/shared/ui/Header.test.tsx src/shared/ui/Footer.test.tsx`; `bash tmp/design-compare/shot-etap11.sh` (сборка dist + preview + Playwright: скриншоты и замер геометрии); `make verify`.
- Результаты: `.site-footer__nav` — пункты по левому краю колонки (flex-start). Шапка: `.site-nav__link` — inline-flex, единая `min-height: 2.25rem`; `.site-nav__badge` — вне потока (absolute в углу пункта «Корзина»), на ≤760px — static (у правого края строки бургер-панели). Замер Playwright (1280px): x/ширина всех 7 пунктов с бейджем «2» и без — совпадают (`geometry: PASS`). Скриншоты: `tmp/design-compare/etap11/` — header-no-badge, header-badge, footer, mobile-menu, footer-mobile. Тесты Header/Footer — 11 PASS; `make verify` — PASS. Состав/порядок меню не менялись (`nav.ts` не тронут).
- Известные проблемы: нет. Визуальная приёмка владельцем — в рамках итоговой проверки этапа (скриншоты подготовлены).
