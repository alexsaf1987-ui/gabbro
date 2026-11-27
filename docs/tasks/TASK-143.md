# TASK-143 — Шапка и контактный блок главной: название, телефон, адрес из настроек админки

- **Статус:** DONE
- **Этап:** 15
- **Зависимости:** TASK-141 (паттерн `fetchPublicSettings` + fallback D-005)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/Vite (`shared/ui/Header.tsx`, `pages/HomePage.tsx`, общий хук настроек); Playwright (e2e + прод-смоук).

## Необходимые тесты (§39–40)
- Vitest: `Header.test.tsx` — название компании и телефон из `GET /api/settings/public` (§5.9); fallback на `siteContent` (D-005); копирование на десктопе копирует номер из настроек.
- Vitest: `HomePage.test.tsx` — контактный блок главной (название, адрес, телефон) из настроек; fallback.
- E2E `e2e/tests/public-pages.spec.ts` — в сценарии TASK-141 (PATCH настроек) добавить проверки шапки: название и телефон совпадают с настройками/`/contacts`.
- `make verify`, `make e2e`.

## Цель
Шапка и контактный блок главной показывают `company_name`, `contact_phone`, `contact_address` из настроек админки — те же значения, что подвал и `/contacts`; при недоступности API — seed-fallback (D-005).

## Контекст (только релевантное!)
- Пункт владельца (2026-09-18, скриншот `Downloads/Screenshot 2026-09-18 005949.png`): на `/contacts` в шапке остались «Габбро-диабаз» и `+375 (00) 000-00-00`, хотя настройки заполнены (`Ktan Mah`, `+375 (29) 120-17-12`). TASK-141 исправил только подвал; `Header.tsx` и контактный блок `HomePage.tsx` берут статические значения из `shared/content/site.ts`.
- Контракты: `API.md` §5.9 (`GET /api/settings/public`) — **не меняются**; набор ключей заморожен (8, D-017): `tagline` и `workHours` — не настройки, остаются статичными.
- Решения: D-005 (fallback на seed-контент), D-025 (телефон: mobile — `tel:`, desktop — копирование в буфер с тостом).

## Входные данные
- `frontend/src/shared/ui/Header.tsx`, `frontend/src/pages/HomePage.tsx`, `frontend/src/shared/ui/Footer.tsx` (готовый паттерн TASK-141), `frontend/src/features/contact/api.ts`, `types.ts`.
- Прод https://192.168.100.170 — проверка «шапка = подвал = `/contacts`».

## Разрешено изменять (allowed files)
- `frontend/src/features/contact/usePublicSettings.ts` (новый общий хук)
- `frontend/src/shared/ui/Header.tsx`, `frontend/src/shared/ui/Header.test.tsx`
- `frontend/src/pages/HomePage.tsx`, `frontend/src/pages/HomePage.test.tsx`
- `frontend/src/shared/ui/Footer.tsx` (перевод на общий хук; поведение не меняется)
- `e2e/tests/public-pages.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-143.md` (отчёт)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010); набор ключей настроек не расширяем
- `seo.ts` / JSON-LD / meta (динамический SEO — отдельная задача, здесь не трогаем)
- Backend, админка, корзина, доставка, заказы, отзывы, uploads
- CSS/вёрстка (визуально ничего не меняется)

## Критерии готовности (acceptance criteria)
- [ ] Шапка: название компании и телефон — из `GET /api/settings/public`; при недоступности API — fallback `siteContent` (не пусто)
- [ ] Контактный блок главной: название, адрес, телефон — из настроек; `tagline`/`workHours` — статичны (ожидаемо, ключей нет)
- [ ] Копирование телефона на десктопе копирует актуальный (из настроек) номер
- [ ] Значения шапки совпадают с подвалом и `/contacts` (проверено на проде)
- [ ] `make verify` зелёный, `make e2e` PASS
- [ ] Прод-смоук: шапка = настройки (после выпуска `deploy.sh`)

## Команды проверки
```bash
cd frontend && npm test -- --run src/shared/ui/Header.test.tsx src/pages/HomePage.test.tsx
make verify
make e2e
# прод-смоук после деплоя: Playwright tmp/t143-prod-smoke.mjs (шапка = настройки = подвал = /contacts)
```

## Ожидаемый результат
- Смена названия/телефона/адреса в админке видна и в шапке, и на главной (и совпадает с подвалом/`/contacts`).
- SEO/schema остаются статичными — зафиксировать в отчёте как известное ограничение (отдельная задача при необходимости).

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- **Причина:** `Header.tsx` (название/телефон) и контактный блок `HomePage.tsx` (название/адрес/телефон) брали статические `shared/content/site.ts`; TASK-141 перевёл на настройки только подвал. На проде шапка показывала «Габбро-диабаз» / `+375 (00) 000-00-00` при заполненных `Ktan Mah` / `+375 (29) 120-17-12`.
- **Фикс:** новый общий хук `features/contact/usePublicSettings.ts` (`GET /api/settings/public` §5.9, null → seed-fallback D-005); на него переведены `Footer`, `Header`, контактный блок `HomePage` (`PhoneCta` получает телефон пропсом; копирование на десктопе копирует актуальный номер). `tagline`/`workHours` остались статичными (ключей нет, D-017). SEO/meta/JSON-LD — не тронуты (остаются статичными, отдельная задача).
- **Команды:** `npm test -- --run src/shared/ui/Header.test.tsx src/pages/HomePage.test.tsx src/shared/ui/Footer.test.tsx src/app/AppRoutes.test.tsx` → 35 PASS; `make verify` → PASS (283 Vitest); `make e2e` → **12 passed** (в сценарии TASK-141+143 после PATCH настроек проверяются шапка, подвал и `/contacts`).
- **Результаты:** название/телефон в шапке и главной — из настроек (проверено Vitest: настройки/fallback/копирование/tel; e2e: PATCH настроек → шапка = подвал = `/contacts`).
- **Известные проблемы:** SEO/schema (`seo.ts`) остаются статичными — известное ограничение (вынесено из объёма); прод-смоук 2026-09-18 — PASS 8/8 (шапка/главная = настройки: `VONDER` / `+375 (29) 555-55-55`, seed-телефон отсутствует, копирование актуального номера, мобильный `tel:`; скриншоты `header-after-*.png`).
