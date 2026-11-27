# TASK-141 — Настройки админки не доходят до подвала + симметрия блоков подвала

- **Статус:** DONE
- **Этап:** 15
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/Vite (`frontend/src/shared/ui/Footer.tsx`, переиспользование `features/contact/api.ts`); CSS подвала в `frontend/src/index.css`; визуальная проверка — скриншоты Playwright (desktop/mobile).

## Необходимые тесты (§39–40)
- Vitest: `frontend/src/shared/ui/Footer.test.tsx` — контакты приходят из `GET /api/settings/public` (§5.9), fallback на seed-контент при недоступности API (D-005).
- E2E `e2e/tests/public-pages.spec.ts` (или `mobile.spec.ts`) — подвал показывает значения из настроек, совпадающие с `/contacts`.
- `make verify`, `make e2e`.

## Цель
Подвал показывает телефон/email/адрес/название компании из настроек админки (те же значения, что на `/contacts`), а блоки подвала выровнены симметрично (без провисания и «пустоты» под колонками).

## Контекст (только релевантное!)
- Пункты владельца (2026-09-17): «Насчет настроек про где телефон адрес и прочие. Они не пременильс в падвале и футоре а https://192.168.100.170/contacts применились на всякий случай!»; «мне не нравиться семетрия расположения блок в падвале!» (скриншот `Downloads/Screenshot 2026-09-17 224132.png`).
- **Корень найден (проверено 2026-09-17):** `Footer.tsx` берёт статические значения из `frontend/src/shared/content/site.ts` (seed-значения `+375 (00) 000-00-00`, `info@example.by`, «г. Борисов, ул. Примерная, 1»), тогда как `ContactsPage.tsx` использует `fetchPublicSettings()` (`features/contact/api.ts`, §5.9) с fallback на `siteContent`.
- Контракты: `API.md` §5.9 (`GET /api/settings/public` — `company_name`, `contact_phone`, `contact_email`, `contact_address`, `messengers`, `warehouse`), §6.22–6.23.
- Важное ограничение: набор ключей настроек **заморожен (8 ключей, D-017)** — «часы работы» (`workHours`) в настройках отсутствуют, поэтому в подвале остаются из `siteContent` до отдельного решения о расширении ключей. Причины в подвале: 3 колонки (бренд+слоган / контакты 4 строки / меню 6 пунктов) — самая длинная колонка задаёт высоту, под короткими колонками остаётся пустое место.

## Входные данные
- Скриншот подвала владельца; `frontend/src/shared/ui/Footer.tsx` (+тест), `frontend/src/shared/content/site.ts`, `frontend/src/features/contact/api.ts`, `frontend/src/pages/ContactsPage.tsx`, стили `.site-footer` в `frontend/src/index.css`.
- Прод https://192.168.100.170 — для проверки «до/после» (значения в настройках на проде заполнены реальные).

## Разрешено изменять (allowed files)
- `frontend/src/shared/ui/Footer.tsx`, `frontend/src/shared/ui/Footer.test.tsx`
- `frontend/src/index.css` (только блоки `.site-footer*`)
- при необходимости переиспользования логики настроек: `frontend/src/features/contact/api.ts` (только добавление/переиспользование, без изменения существующих вызовов)
- `e2e/tests/public-pages.spec.ts`, `e2e/tests/mobile.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-141.md` (отчёт)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010) — набор ключей настроек не расширяем (`workHours` остаётся статичным)
- Стили и компоненты вне блока `.site-footer` (шапка, карточки, каталог, корзина, доставка, админка)
- `backend/**` (в настройках бэкенда менять нечего: значения уже отдаются по §5.9)
- Порядок/состав меню подвала (`shared/content/nav.ts`, D-025)

## Критерии готовности (acceptance criteria)
- [ ] Подвал показывает `company_name`, `contact_phone`, `contact_email`, `contact_address` из `GET /api/settings/public`; при недоступности API — seed-fallback (не пусто, сайт не ломается)
- [ ] Значения в подвале совпадают со значениями на `/contacts` (проверено на проде)
- [ ] Симметрия блоков: колонки выровнены по верхнему краю, одинаковой ширины, без «пустоты» под короткими колонками; замер через Playwright (bounding boxes: верх колонок совпадает, ширина колонок в пределах допуска)
- [ ] Мобильный вид не сломан (скриншоты desktop/mobile приложены в отчёт)
- [ ] `make verify` зелёный, `make e2e` PASS

## Команды проверки
```bash
cd frontend && npm test -- --run src/shared/ui/Footer.test.tsx
make verify
make e2e
# прод-смоук: сравнить контакты подвала и /contacts после смены значения в админке (Playwright, tmp/)
```

## Ожидаемый результат
- Правка настроек в админке видна и на `/contacts`, и в подвале; подвал выровнен.
- `workHours` остаётся статичным — это ожидаемое поведение, зафиксировать в отчёте (ключ настройки не существует, расширение — отдельное решение).

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-17)
- **Причина (подтверждена):** `Footer.tsx` рендерил статические seed-значения из `shared/content/site.ts` и не запрашивал `GET /api/settings/public` (§5.9); `ContactsPage` запрашивала настройки — отсюда расхождение «на `/contacts` применилось, в подвале нет». На проде замером Playwright: подвал показывал `+375 (00) 000-00-00 / info@example.by / г. Борисов, ул. Примерная, 1`, хотя в настройках админки — «Ktan Mah / +375 (29) 120-17-12 / info@promo.by / г. Борисов, ул. Нравица, 1».
- **Фикс:** `Footer` переиспользует `fetchPublicSettings()` (`features/contact/api.ts`) с fallback на `siteContent` при недоступности API (D-005); `company_name`, `contact_phone`, `contact_email`, `contact_address` — из настроек; `workHours` остаётся статичным (ключа в замороженном наборе 8 ключей нет, D-017 — расширение отдельным решением).
- **Симметрия:** `.site-footer__inner` — `repeat(3, minmax(0, 1fr))` (было `1fr auto 1fr`), колонки равной ширины, верх совпадает; меню — сетка 2×3 (6 пунктов), высота колонок выравнивается; на мобильном — одна колонка (прежний стек).
- **Замер (Playwright, bounding boxes):** прод «до» — ширины 397 / 243 / 397, левые края 170 / 599 / 873 (средняя колонка уже и смещена); e2e-тест фиксирует после фикса: 3 колонки, tops совпадают, разница ширин ≤ 2px. Скриншоты «до»: `tmp/design-compare/etap15/footer-before-desktop.png`, `footer-before-mobile.png`; «после» — при выпуске этапа.
- **Команды:** `npm test -- --run src/shared/ui/Footer.test.tsx src/app/AppRoutes.test.tsx` → 12 PASS; `make verify` → PASS (275 Vitest); e2e `public-pages.spec.ts` → 3 passed (в т.ч. новый: PATCH настроек → подвал и `/contacts` показывают одни значения + замер колонок).
- **Результаты:** правка настроек в админке видна в подвале на всех страницах и совпадает с `/contacts`; fallback не ломает сайт без API; подвал выровнен. `workHours` статичен — ожидаемое поведение (ключа нет).
- **Известные проблемы:** нет; прод-проверка 2026-09-17 — PASS (подвал = настройки = `/contacts`: `Ktan Mah` / `+375 (29) 120-17-12` / `info@promo.by` / «Нравица, 1»; колонки 345/345/345; mobile без скролла; скриншоты `footer-after-*.png`).
