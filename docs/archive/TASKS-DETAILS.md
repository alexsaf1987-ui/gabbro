# TASKS-DETAILS — архив деталей DONE-тасков этапов 0–17 и 21

> Архив; источник истины — `docs/TASKS.md`.
> Тексты перенесены механически (TASK-163, D-037) — не редактировать;
> горячий слой (реестры) ужат, полная история закрытых этапов 0–17 и 21 хранится здесь.

## Этап 0 — Фундамент (документация, контракты)

| ID | Название | Статус |
|---|---|---|
| TASK-000 | Провижининг: dev-среда + VPS proxsmax + Docker | DONE (2026-09-13; ENVIRONMENT.md, CHANGELOG.md) |
| TASK-001 | Репозиторий, реестр, шаблон брифа | DONE (2026-09-14; ARCHITECTURE.md, 40 ID сверены, шаблон §51) |
| TASK-002 | Контракты: API.md, DATABASE.md, error format (§26) — заморожены | DONE (2026-09-14; 11 таблиц, 33 endpoint-секции, D-009/D-010) |
| TASK-003 | Версии и тулинг (Go/PG/TS 7) | DONE (2026-09-14; Go 1.27.1, PG 17.11, TS 7.0.2+Vite 8.3, fallback не нужен) |


---

## Этап 1 — Инфраструктура и БД

| ID | Название | Статус |
|---|---|---|
| TASK-010 | Скелет монорепо + Docker | DONE (2026-09-14; dev-стек работает, prod-образ со статикой проверен) |
| TASK-011 | Migrations: initial (11 таблиц, FK/index/CHECK) | DONE (2026-09-14; up/down/idempotent, DDL 1:1 с DATABASE.md) |
| TASK-012 | Seed: 4 товара, тарифы, settings, admin | DONE (2026-09-14; идемпотентен, цены §11.2, bcrypt cost 12) |
| TASK-013 | CI/checks: make verify (lint/typecheck/test/build) | DONE (2026-09-14; verify exit 0, 6 Go-тестов, oxlint/tsc/vite/compose PASS) |


---

## Этап 2 — Backend: обвязка + Products

| ID | Название | Статус |
|---|---|---|
| TASK-020 | config/log/error/middleware | DONE (2026-09-14; validation, slog, requestID, CORS, security headers, api 404) |
| TASK-021 | money-тип (minor units, округления) | DONE (2026-09-14; domain.Money, half-up, unit tests) |
| TASK-022 | products API + интеграционные тесты | DONE (2026-09-14; GET /api/products, GET /api/products/{id}, postgres integration tests green) |


---

## Этап 3 — Frontend: каркас + каталог

| ID | Название | Статус |
|---|---|---|
| TASK-030 | Каркас Vite+React, Header/Footer, роутинг | DONE (2026-09-14; react-router v7, feature-sliced, Vitest/Testing Library, D-012) |
| TASK-031 | Каталог + калькулятор площади | DONE (2026-09-14; GET /api/products, превью-расчёты §4, инварианты §40) |
| TASK-032 | Главная страница (контент из данных) | DONE (2026-09-14; все блоки §7 из типизированного модуля данных, CTA в каталог) |


---

## Этап 4 — Корзина

| ID | Название | Статус |
|---|---|---|
| TASK-040 | Store корзины (localStorage) | DONE (2026-09-14; `{product_id, area_m2}` в localStorage, `/cart`, кнопка «В корзину», бейдж, 76 frontend-тестов) |
| TASK-041 | Серверная валидация/пересчёт корзины | DONE (2026-09-14; CartUsecase+GetByIDs, инварианты §40 в integration, D-013) |


---

## Этап 5 — Доставка

| ID | Название | Статус |
|---|---|---|
| TASK-050 | Delivery engine (тарифы, выбор транспорта) | DONE (2026-09-14; domain/usecase/репозиторий тарифов, пример §5.4 11563/2761563, OVERWEIGHT без вызова OSRM, integration ListActive) |
| TASK-051 | OSRM-клиент (маршрут, timeout/кэш) | DONE (2026-09-14; platform/osrm, POST /api/delivery/quote, 502 без цены, rate limit 60/ч; smoke на реальном OSRM 17.02 км) |
| TASK-052 | Nominatim-клиент (геокодинг) | DONE (2026-09-14; platform/nominatim, GET /api/delivery/geocode §5.10 (D-014), 502 {service:nominatim}, кэш/User-Agent) |
| TASK-053 | Leaflet UI (карта, точка Б) | DONE (2026-09-14; /delivery, Leaflet+OSM, точка А из конфигурации, адрес→геокодинг, стоимость только с сервера, 98 frontend-тестов) |


---

## Этап 6 — Заказы

| ID | Название | Статус |
|---|---|---|
| TASK-060 | Order domain (статусы, снапшоты цен) | DONE (2026-09-14; OrderStatus §7, ValidateCustomer/NormalizePhone §9, GenOrderNumber + 1000 уник., снапшот §17) |
| TASK-061 | POST /api/orders + персистенция | DONE (2026-09-14; 201 по §5.5, одна транзакция, retry номера, mailer async §18, integration снапшот/каскад/коллизия) |
| TASK-062 | Checkout UI | DONE (2026-09-14; /checkout: quote→форма→номер, корзина очищается, ошибки без ложной цены; 134 Vitest) |
| TASK-063 | E2E-инфраструктура + главный сценарий §39 | DONE (2026-09-14; make e2e: stubs→стек→2 passed (сценарий §39 публичная часть + 502 без заказа/цены), D-015) |


---

## Этап 7 — Admin

| ID | Название | Статус |
|---|---|---|
| TASK-070 | Admin auth (сессии, bcrypt) | DONE (2026-09-14; login/logout/me §6.1–6.3, серверные сессии SHA-256/TTL 12 ч, bcrypt, rate limit 10/15мин, CSRF Origin, unit+integration+httpapi тесты) |
| TASK-071 | Dashboard + товары CRUD + изображения | DONE (2026-09-14; dashboard §6.4, CRUD §6.5–6.9 (+409 при заказе), изображения §6.10–6.11 (10 MiB, сигнатура, uuid, `/uploads/`), filestore + admin-shell SPA, 178 Vitest) |
| TASK-072 | Заказы (список/фильтр/статусы) | DONE (2026-09-14; список/фильтр/q/пагинация §6.12, карточка со снапшотом §6.13, переходы §7 в §6.14; unit+integration+httpapi+SPA) |
| TASK-073 | Тарифы доставки + настройки | DONE (2026-09-14; CRUD тарифов §6.18–6.21, настройки §6.22–6.23 (8 ключей, JSONB), публичный `GET /api/settings/public` §5.9, SPA) |


---

## Этап 8 — Отзывы и uploads

| ID | Название | Статус |
|---|---|---|
| TASK-080 | Reviews API (создание, публичный список) | DONE (2026-09-14; GET /api/reviews только approved §5.6, POST /api/reviews multipart §5.7: 201 pending, 400/413/415/429, photos[] 0…5×5MiB по сигнатуре, rate 5/ч) |
| TASK-081 | Модерация (approve/reject/delete) | DONE (2026-09-14; admin list §6.15 default pending/all, PATCH §6.16 approve/reject из pending + 409 already_moderated, DELETE §6.17 204 + каскад photos + best-effort файлы; SPA /admin/reviews) |
| TASK-082 | Uploads (MIME/размер/безопасные имена) | DONE (2026-09-14; filestore-тесты reviews/ uuid.ext по сигнатуре, вредные файлы → 415 без создания, >5MiB → 413, E2E 415/413 без изменения счётчика) |


---

## Этап 9 — Публичные страницы + SEO + адаптив

| ID | Название | Статус |
|---|---|---|
| TASK-090 | О нас / Контакты / форма обратной связи | DONE (2026-09-14; POST /api/contact §5.8 (валидация §9, 5/час, 32KiB), GET /api/admin/contact-messages §6.24, страницы /about + /contacts с формой, контакты из settings/public с fallback, admin-страница сообщений) |
| TASK-091 | SEO (title/meta/canonical/OG/sitemap/robots/schema.org) | DONE (2026-09-14; usePageMeta на всех публичных страницах, JSON-LD LocalBusiness на главной, robots.txt + sitemap.xml в public/, alt/lazy у изображений, D-019) |
| TASK-092 | Адаптив + доступность (a11y) | DONE (2026-09-14; бургер-меню §29 (aria-expanded, Esc, закрытие по маршруту), skip-link, :focus-visible, min-height 44px на mobile, формы/карта не ломают layout) |
| TASK-093 | Страницы 404/500 + обработка ошибок API в UI | DONE (2026-09-14; 404 с действиями, /error + ErrorBoundary без белого экрана, API-ошибки §26 во всех публичных UI с retry) |


---

## Этап 10 — Аудит и деплой

| ID | Название | Статус |
|---|---|---|
| TASK-100 | Полный прогон чек-листа §42 | DONE (2026-09-14; AUDIT.md: 17/17 PASS; найден и исправлен CSS-баг мобильного бургера, добавлен mobile.spec.ts, e2e 9 passed) |
| TASK-101 | Security review (§27) | DONE (2026-09-14; scripts/security-check.sh + make security-check в verify, SECURITY.md: 13/13 PASS, смоук 429/403/413/CORS/headers, секретов в git нет) |
| TASK-102 | README + финальная документация | DONE (2026-09-14; README по §43: 16/16 секций, backup/restore проверены pg_dump/restore на dev-БД) |
| TASK-103 | Деплой-плейбук на proxsmax | DONE (2026-09-14; docs/DEPLOY.md + scripts/deploy/deploy.sh + backup.sh; prod-compose: volume uploads + loopback 5432) |
| TASK-104 | Фактический деплой на proxsmax | DONE (2026-09-14; сайт на http://192.168.100.170: health/products/админка/роботы+карта OK, ufw 22/80/443, cron-бэкап, restart жив; найдено+исправлено: Secure-cookie при HTTP, volume uploads) |


---

## Этап 11 — Ручное тестирование владельцем (дефекты TASK-110…116 — все DONE 2026-09-17)

[2026-09-17] Владелец начал ручной прогон https://192.168.100.170 и передал замечания (скриншоты от 2026-09-16/17). Замечания заведены тасками TASK-110…116 и исправлены в этом этапе. Все 7 тасков DONE: `make verify` PASS, `make e2e` 10 passed, прод выпущен `deploy.sh` и проверен прод-смоуком. Повторная ручная приёмка владельцем — на https://192.168.100.170 (при дефектах — новые таски этапа 11 / переоткрытие). Идея возврата к палитре-референсу — в DECISIONS.md (D-021), не обязательна.

| ID | Название | Статус |
|---|---|---|
| TASK-110 | Меню: выравнивание навигации (шапка и подвал) | DONE (2026-09-17; подвал — по левому краю колонки; шапка — единая высота пунктов, бейдж вне потока (замер: позиции совпадают), скриншоты tmp/design-compare/etap11/) |
| TASK-111 | Бейдж корзины: бронзовая цифра в едином стиле | DONE (2026-09-17; стеклянная бронза rgb(197 168 128/0.16) + рамка --c-bronze + цифра --c-bronze-light; контраст 10.15:1 (фон шапки) / 7.22:1 (фон бейджа); скриншот etap11/header-badge.png) |
| TASK-112 | Прод-баг: отзыв с фото — 500 (права uploads-тома) | DONE (2026-09-17; deploy.sh: идемпотентный chown тома uploads 10001:10001 до up -d; прод-смоук: отзыв с фото → 201 + файл 200, товар → 201/200, без фото → 201, 415/413; DEPLOY.md) |
| TASK-113 | Доставка: автодополнение адреса (выпадающий список) | DONE (2026-09-17; AddressAutocomplete: combobox role=listbox/option, debounce 350мс, 3 символа, AbortController, ↑/↓/Enter/Esc, клик вне; «Найти» — fallback; Nominatim `countrycodes=by`; 8 новых Vitest + backend-тест, e2e 9 passed) |
| TASK-114 | Доставка: самовывоз — заказ без доставки (контракт delivery_method) | DONE (2026-09-17; D-030: миграция 000002, `delivery_method` в §5.5/§2.5/§6.13, pickup без OSRM/доставка 0/склад, UI-radio + адрес склада, админка/письмо; e2e 10 passed) |
| TASK-115 | Карта: убрать логотип Leaflet из атрибуции | DONE (2026-09-17; `attributionControl.setPrefix('')`, «© OpenStreetMap» сохранён; скриншоты «до/после», тест DeliveryMap, e2e 9 passed) |
| TASK-116 | Корзина: изменение количества позиции и удаление позиции | DONE (2026-09-17; `areaForQuantity` + степпер ±1 шт (44px, «−» disabled на 1 шт), ручной ввод синхронизирует количество, удаление позиции/очистка; формат `{product_id, area_m2}` не менялся; скриншоты desktop/mobile) |


---

## Этап 12 — Нагрузочное тестирование + защита прод-инфраструктуры

| ID | Название | Статус |
|---|---|---|
| TASK-120 | Нагрузочное тестирование http://192.168.100.170 (baseline, read-only GET) | DONE (2026-09-15; генератор tmp/loadtest/ на Go (ramp/burst/session-режимы), отчёт tmp/loadtest/REPORT.md; итоги: комфортно ~200–300 активных юзеров, потолок ~1700 RPS, первые таймауты ~1000–1200 соединений, посетителей с паузами 10–20с — ~3000 комфортно / ~5000 на пределе; 5xx=0, восстановление мгновенно) |
| TASK-121 | nginx reverse proxy перед бэкендом: TLS (Let's Encrypt/самоподписанный), limit_req/limit_conn, client_max_body_size, X-Forwarded-Proto | DONE (2026-09-15; прод = 3 контейнера: nginx:1.27-alpine + backend + postgres, D-022; HTTPS (самоподписанный, TLS 1.3/HTTP2), HTTP→308, limit_req 20r/s+burst60/limit_conn 40 → 429, client_max_body_size 12m, X-Forwarded-Proto→Secure-cookie админки, upstream keepalive; Go снаружи недоступен; смоуки + A/B-нагрузка — REPORT.md) |
| TASK-122 | http.Server: добавить WriteTimeout/IdleTimeout (сейчас только ReadHeaderTimeout=5s — тело запроса/keep-alive без таймаутов, slowloris) | DONE (2026-09-15; ReadTimeout 15s / WriteTimeout 15s / IdleTimeout 60s с обоснованием — D-023; gofmt/vet/тесты зелёные, e2e 9 passed) |


---

## Этап 13 — Дизайн: «каменный акцент» + консистентность v1 (D-024, D-025)

| ID | Название | Статус |
|---|---|---|
| TASK-123 | Дизайн P0+P1: «каменный» hero, бронзовая шкала, шум, моноцифры, свечения, градиенты, чипы, тёмный футер, тост | DONE (2026-09-16; ветка design-v1, коммит 34c41ca: бронза+шум, тёмный hero, градиентные заголовки, чипы `// …`, tabular-nums, hover-свечение карточек, тёмный футер, бронзовый тост; 229 Vitest, e2e 9 passed; скриншоты v0/v1 в tmp/design-compare/) |
| TASK-125 | Дизайн-консистентность: единые кнопки/ссылки, полное меню подвала, отказ от `//`, копирование телефона на ПК | DONE (2026-09-16; бронзовые primary + каменные secondary, ссылки tel/mailto, меню подвала из `nav.ts` без «Корзины», чипы без `//`, копирование телефона + тост `role=status`; 240 Vitest, e2e 9 passed, verify PASS; скриншоты `tmp/design-compare/v1-final/`) |
| TASK-126 | Оценка в форме отзыва: доступный 5-звёздный рейтинг (hover-подсветка, смена выбора, золото #dcaf52) | DONE (2026-09-16; `StarRating` role=radiogroup/radio, roving tabindex, hover/клик/повторный клик/клавиатура, золото `#dcaf52`, `StarRow` в списке; FormData.rating меняется; 240 Vitest, verify PASS) |
| TASK-127 | Контент: убрать «производим/производство» → «продаём и поставляем» | DONE (2026-09-16; about.ts intro/«Поставка и контроль качества», seo about.description; `grep -rni "производ" frontend/src` пусто) |


---

## Этап 14 — Процесс: скорость проверок

| ID | Название | Статус |
|---|---|---|
| TASK-130 | Скорость `make verify`: изоляция тестов, условный `npm ci`, файловая система | DONE (2026-09-16; `pool: vmThreads` — jsdom 1×/воркер, vitest 538.7s → 25.8–30.6s, 229×2 без флейков, e2e 9 passed, verify PASS; условный `npm ci` по sha256-штампу; D-028) |


---

## Этап 15 — Дефекты ручного прогона (владелец, 2026-09-17)

[2026-09-17] Владелец продолжил ручной прогон https://192.168.100.170 и передал новые замечания (скриншоты `Downloads/Screenshot 2026-09-17 230034.png`, `…230650.png`, + словами про форму отзыва). Замечания заведены тасками TASK-140…142.
[2026-09-18] Продолжение прогона: шапка и контактный блок главной всё ещё показывают seed-значения (название/телефон) — TASK-143 (`Downloads/Screenshot 2026-09-18 005949.png`).

| ID | Название | Статус |
|---|---|---|
| TASK-140 | Админка «Товары»: вечный «Загрузка…» вместо формы создания товара | DONE (2026-09-17; причина: `products/new` без `:id` → NaN и вечный `loading`; форма/ошибка+повтор, 5+1 Vitest, e2e создание товара) |
| TASK-141 | Настройки админки не доходят до футера + симметрия блоков подвала | DONE (2026-09-17; Footer ← GET /api/settings/public §5.9 + fallback D-005; колонки `repeat(3,1fr)`, меню 2×3; 4 Vitest + e2e замер) |
| TASK-142 | Отзыв: после отправки остаётся прикреплённое фото | DONE (2026-09-17; сброс нативного `input[type=file]` через ref только при успехе; 2 Vitest + e2e `value==''`) |
| TASK-143 | Шапка и контактный блок главной: название, телефон, адрес из настроек админки | DONE (2026-09-18; общий хук `usePublicSettings` §5.9 + fallback D-005 для шапки/подвала/главной; 6 Vitest, e2e PATCH → шапка = подвал = /contacts) |


---

## Этап 16 — Поиск адреса: релевантность и лимиты (D-033)

> **РЕШЕНО (2026-09-17): вариант A — одно поле** «Город, улица, дом» + локальные подсказки. Владелец: «Хорошо давай А». Отдельные окна (город / улица / дом / корпус) отклонены:
> - у Nominatim нет отдельного параметра «номер дома» — номер всё равно входит в поле `street=` (окна «дом»/«корпус» — только наша склейка строки);
> - корпус/литера в OSM Беларуси хранится внутри номера дома (данные: `23/1`, `66А`, `2А`, `150А`), а дословная склейка «Комсомольская 39 корпус 1» даёт 0 результатов;
> - обрезанное название города структурный поиск тоже не лечит (`city=Смолевич` → 0) — спасает только справочник НП (TASK-153);
> - 4 поля тесны на мобильном, «корпус» нужен редко.
> Брифы TASK-150/151/152/153 менять не нужно — они уже написаны под одно поле. Полная локальная адресная база (вариант C в D-033) и структурные поля остаются возможными будущими этапами. Замеры — `D-033` и `tmp/address-fields-probe.py`.

| ID | Название | Статус |
|---|---|---|
| TASK-150 | Backend геокодинга: нормализация запроса + viewbox-смещение к складу | DONE (2026-09-18; `NormalizeGeocodeQuery` (точки+служебные слова) + `WithViewbox` ±1° вокруг склада, `bounded=0`; живой Nominatim: `Комсомольская 39, г. Смолевичи` 0 → позиция 1, `Комсомольская 39` без города → позиция 4/5; unit/URL-тесты) |
| TASK-151 | Форма адреса: поиск по действию пользователя вместо автодополнения по каждой букве | DONE (2026-09-18; debounce убран, запрос только по «Найти»/Enter; combobox/клавиатура сохранены; набор адреса = 0 запросов, «Найти» = 1 (Vitest + e2e), 48 delivery-тестов, e2e 12 passed) |
| TASK-152 | Поле «Адрес доставки»: видимая рамка и понятная подсказка по формату | DONE (2026-09-18; причина — неопределённая `--c-line`; рамка `#8c867e` ≥3:1, `min-height:44px`, `:focus-visible`; подсказка «Город, улица, дом — например: Смолевичи, Комсомольская 39»; скриншоты `tmp/design-compare/etap16/`) |
| TASK-153 | Локальный справочник подсказок адреса (населённые пункты Беларуси) | DONE (2026-09-18; генератор `scripts/content/build-settlements.mjs`, ресурс 2633 НП/111 КБ (≤400 КБ, ODbL), ленивая загрузка + кэш; «Смолевич»→«Смолевичи» без внешних запросов; ARCHITECTURE.md §11, 300 Vitest) |

---

## Этап 17 — Карта: точка и маршрут (D-034, D-035, D-036)

| ID | Название | Статус |
|---|---|---|
| TASK-160 | Reverse-геокодинг: адрес подставляется после клика по карте | DONE (2026-09-18; `GET /api/delivery/reverse` §5.11 + `nominatim.Reverse` (кэш/ошибки), порог «далёкого дома» 1 км, `DeliveryCalculator.handleMapPick`; e2e клик по карте → адрес, 13 passed) |
| TASK-161 | Геометрия маршрута в расчёте доставки + линия на карте | DONE (2026-09-18; OSRM `overview=full&geometries=polyline`, кэш хранит расстояние+геометрию, `route_geometry` в §5.4, `L.polyline` на карте; вес ответа 404→2144 Б, кэш 167→8 мс, прод-смоук 6/6) |
| TASK-162 | Форма заказа: адрес доставки предзаполняется из выбранной точки (D-036) | DONE (2026-09-18; `onAddressChange` калькулятора → `CheckoutPage.deliveryAddress` → `CheckoutForm` (предзаполнение + sync, поле редактируемо); e2e: адрес в форме и в `orders.address`) |


---

## Этап 21 — Процесс: компактная документация (D-037; внеочередной, до закрытия Этапа 17 — TASK-161 не затрагивается)

| ID | Название | Статус |
|---|---|---|
| TASK-163 | Компактная документация: архив DONE-деталей (экономия контекста ИИ-сессий) | DONE (2026-09-18; D-038: критерий ≤15 КБ заменён на ≤40 КБ + сокращение ≥40%; повторный прогон — архив деталей Этапов 17/21, реестры ужаты, индекс D-0NN, сверки и `make verify` зелёные) |

