# TASK-284 — Мессенджеры из настроек: отображение на публичной странице (frontend)

- **Статус:** DONE
- **Этап:** 33
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/TypeScript (Vite, Vitest): `features/contact`, `pages/ContactsPage`.
- Playwright (e2e): расширение сценария настроек в `e2e/tests/public-pages.spec.ts`.

## Необходимые тесты (§39–40)
- Vitest: `features/contact/lib/messenger.test.ts` (новый) — подпись по типу (telegram → Telegram, whatsapp → WhatsApp, viber → Viber, неизвестный → с заглавной, пустой → пусто).
- Vitest: `pages/PublicPages.test.tsx` — макет публичных настроек **в форме реального API** `{type,url}` (не `label/value`); блок «Мессенджеры» показывает «Telegram: \<url\>» и ссылку; несколько мессенджеров сразу.
- E2E: `e2e/tests/public-pages.spec.ts` — сценарий настроек (TASK-141/143) расширяется: PATCH `messengers` → `/contacts` показывает подпись и ссылку с `href` из настроек; в `finally` — восстановление исходного массива.
- `make verify`, `make e2e`.

## Цель
Публичная страница `/contacts` показывает мессенджеры из настроек (§5.9) так, как они хранятся по контракту (`{type,url}`): человекочитаемая подпись + рабочая ссылка; «другие» мессенджеры (whatsapp/viber/…) отображаются так же.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): «информация по телеграмму не отображается на сайте другие я не проверял возможно тоже не работают!».
- **Проверено на живых стендах** (`tmp/t284-probe.mjs`, Playwright): на демо `GET /api/settings/public` → `"messengers":[{"type":"telegram","url":"https://hddfefew"}]`, на проде — `"messengers":[{"type":"telegram","url":"http://marsg"}]`; блок `.contacts-page__messengers` на обоих рендерится как `<li>: <a></a></li>` (подпись и ссылка пустые).
- **Причина:** `frontend/src/features/contact/types.ts` — `Messenger {type, label, value}`, `ContactsPage` рендерит `messenger.label`/`messenger.value`; API и БД по контракту отдают `{type,url}`. Макет в `PublicPages.test.tsx` использовал несуществующую форму `{label,value}` — тест был зелёным при сломанной странице.
- Контракты (не меняются): `DATABASE.md` §2.10 — `messengers | array of {type,url}`; `API.md` §5.9 (пример `"messengers": []`), §6.22/§6.23 — те же замороженные ключи; валидация типа 1…50, URL — http(s) до 300 символов.
- Решения: D-005 (seed-fallback при недоступном API), D-017 (замороженный набор ключей), **D-055** (источник — `{type,url}`; подпись — из `type`; контракты не меняются).

## Входные данные
- `frontend/src/pages/ContactsPage.tsx` (блок «Мессенджеры», строки ~64–72), `frontend/src/features/contact/types.ts`, `api.ts`, `usePublicSettings.ts`.
- `frontend/src/pages/PublicPages.test.tsx` (макет `PUBLIC_SETTINGS`, ожидания `/Telegram:/`).
- `frontend/src/pages/admin/AdminSettingsPage.tsx` (для справки — админка уже пишет `{type,url}`), `frontend/src/features/admin/types.ts`.
- `e2e/tests/public-pages.spec.ts` (сценарий «этап 15/TASK-141+143» — PATCH настроек + восстановление).
- Живые стенды: `https://45.144.179.134.sslip.io` (демо), `https://192.168.100.170` (прод, самоподписанный TLS).

## Разрешено изменять (allowed files)
- `frontend/src/features/contact/types.ts`
- `frontend/src/features/contact/lib/messenger.ts` (новый), `frontend/src/features/contact/lib/messenger.test.ts` (новый)
- `frontend/src/pages/ContactsPage.tsx`
- `frontend/src/pages/PublicPages.test.tsx`
- `e2e/tests/public-pages.spec.ts`
- `docs/TEST_PLAN.md`, `docs/CHANGELOG.md`, `docs/tasks/TASK-284.md`

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010): форма `{type,url}` — контракт, менять API/БД нельзя.
- Backend, админка, миграции, seed.
- Прочие страницы/компоненты (шапка, подвал, главная), CSS/вёрстка — внешний вид не меняется, только содержимое строки мессенджера.
- `docs/tasks/TASK-285.md` (отчёт выпуска — в TASK-285).

## Критерии готовности (acceptance criteria)
- [x] Публичный тип `Messenger` — `{type: string; url: string}`; в публичном коде нет обращений к `label`/`value`.
- [x] `/contacts` для каждого мессенджера: `Подпись: <a href="url">url</a>`; подпись — из типа (telegram → Telegram, whatsapp → WhatsApp, viber → Viber, instagram → Instagram; неизвестный — первая буква заглавная); `href` — ровно `url` из настроек.
- [x] Unit-макет `PUBLIC_SETTINGS` приведён к форме реального API (`{type,url}`) — старый макет, маскировавший дефект, удалён.
- [x] Vitest: подписи и рендер нескольких мессенджеров (в т.ч. неизвестный тип) — PASS; `make verify` — PASS.
- [x] E2E: PATCH настроек с мессенджерами → на `/contacts` видимы подпись и ссылка (href из настроек); исходные настройки восстановлены; `make e2e` — PASS.
- [x] `make plan-check` и `make docs-check` — PASS.

## Команды проверки
```bash
cd frontend && npm test -- --run src/pages/PublicPages.test.tsx src/features/contact/lib/messenger.test.ts
make verify
make e2e
make plan-check && make docs-check
```

## Ожидаемый результат
- На `/contacts` блок «Мессенджеры» выводит данные из админки (телеграм и любые другие типы), а не пустую строку.
- TASK-285 выпускает исправление на прод и демо и смоуком подтверждает отображение на живых стендах.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-21)
- **Причина:** `features/contact/types.ts` объявлял `Messenger {type,label,value}` и `ContactsPage` рендерил `label/value`, тогда как API (§5.9) и БД (DATABASE.md §2.10) по контракту отдают `{type,url}`; единицы макет `PublicPages.test.tsx` использовал ту же неверную форму — тест был зелёным, а на проде/демо блок «Мессенджеры» рендерился как `<li>: <a></a></li>` (подтверждено `tmp/t284-probe.mjs`, D-055).
- **Фикс:** тип `Messenger` — `{type,url}`; новый helper `features/contact/lib/messenger.ts` (`messengerLabel`: telegram → Telegram, whatsapp → WhatsApp, viber → Viber, instagram → Instagram, неизвестный — с заглавной буквы); `ContactsPage` рендерит `{messengerLabel(type)}: <a href={url}>{url}</a>`; макет `PUBLIC_SETTINGS` приведён к форме реального API (+ два мессенджера); e2e-сценарий настроек расширен PATCH `messengers` → проверка подписи/ссылки в регионе «Контактная информация» с восстановлением исходного массива.
- **Команды:** `npm test -- --run src/pages/PublicPages.test.tsx src/features/contact/lib/messenger.test.ts` → 8 PASS; `make verify` → PASS (Vitest **419 passed**, 57 файлов — было 415/56); `make e2e` → **21 passed** (сценарий TASK-141/143 с мессенджерами); `make plan-check`, `make docs-check` → PASS.
- **Результаты:** `/contacts` выводит `Telegram: <url>` и любые другие типы из настроек; `href` = `url` из `GET /api/settings/public`; контракты, backend, админка, CSS не тронуты. Контрактные тесты теперь используют форму реального API — регресс этого расхождения будет пойман тестом.
- **Известные проблемы:** до выпуска (TASK-285) живые стенды показывают старую сборку (дефект остаётся на проде/демо).
