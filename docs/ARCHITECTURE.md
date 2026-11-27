# Архитектура (ARCHITECTURE.md)

Статус: v1 (Этап 0). Источник истины — `gabbro_complete_spec_v3.md`; спорные места — `docs/DECISIONS.md`.
Связанные документы: `docs/API.md`, `docs/DATABASE.md` (TASK-002), `docs/TEST_PLAN.md`, `docs/ENVIRONMENT.md`.

## 1. Обзор

Монорепозиторий: React-SPA + Go-бэкенд (Clean Architecture) + PostgreSQL, запуск через Docker Compose.
Деньги — только BYN в минимальных единицах (копейки), сервер — источник истины для всех расчётов (D-003, D-004).

Два режима:

| Режим | Состав | Назначение |
|---|---|---|
| Dev (local, WSL) | `postgres:17` в Docker + `go run` + Vite dev server | разработка и тесты |
| Prod (VPS proxsmax, D-002) | `postgres:17-alpine` + Go-контейнер (backend API + статика frontend) + `nginx` | 1 core / 1 GB / 10 GB |
| Demo (внешний VPS beget, временный, D-049) | тот же стек из 3 контейнеров | показ сайта заказчику; свои секреты, пустая БД (seed), данные прода не переносятся; удаляется после показа |

## 2. Структура репозитория (§4)

```text
project/
├── frontend/              # React + TypeScript + Vite (SPA)
│   ├── src/
│   │   ├── app/           # точка входа, роутинг, провайдеры
│   │   ├── pages/         # страницы (главная, каталог, отзывы, о нас, контакты, admin, 404/500)
│   │   ├── features/      # catalog, cart, delivery, checkout, reviews, admin
│   │   └── shared/        # api-клиент, ui-компоненты, lib (деньги, валидация), типы
│   └── vite.config.ts
├── backend/
│   ├── cmd/server/        # main: сборка зависимостей, запуск HTTP
│   └── internal/
│       ├── domain/        # сущности, value-типы (Money, Area, Weight), чистые расчёты, статусы
│       ├── usecase/       # application services (сценарии), зависит только от интерфейсов
│       ├── repository/    # порты (интерфейсы репозиториев)
│       ├── postgres/      # адаптеры PostgreSQL (pgx), реализуют порты
│       ├── httpapi/       # router, handlers, DTO, middleware, маппинг ошибок §26
│       ├── platform/      # внешние адаптеры: OSRM, Nominatim, mailer, filestore
│       └── config/        # разбор env, никаких секретов в коде
├── migrations/            # golang-migrate: NNNN_name.up.sql / NNNN_name.down.sql (§37)
├── e2e/                   # Playwright (локально, НЕ на VPS)
├── .github/workflows/     # ci.yml — CI-заготовка (make hooks + make ci; активна при remote origin, TASK-294/D-056)
├── scripts/ci/            # ci.sh — make ci = make verify → make e2e, fail-fast, тайминги (TASK-294/D-056)
├── scripts/security/      # security-audit (SCA+секреты) / image-scan (trivy) / dast (ZAP+nmap+nikto) / sqlmap — вне verify (D-056)
├── docker/                # Dockerfile.backend (multi-stage: frontend build → Go static), Dockerfile.frontend (dev)
├── docs/                  # управление проектом (§55) + tasks/ (брифы)
├── docker-compose.yml     # dev: postgres + backend + frontend(dev server)
├── docker-compose.prod.yml# prod: postgres + backend(со статикой frontend) — D-002
├── .env.example           # §35, без реальных секретов
├── Makefile               # make verify: lint + typecheck + test + build
└── README.md              # §43
```

## 3. Backend: Clean Architecture

Правило зависимостей (внутрь, к домену):

```text
cmd/server → httpapi → usecase → domain
                ↓          ↓
           platform   repository (порты) ← postgres (адаптер)
```

- **domain** — сущности и правила без внешних зависимостей: `Product` (цена за м², шт/м², кг/м²), `Order`/`OrderItem` (snapshot цен), `Review` (статусы), `DeliveryTariff`, `Money` (minor units, округление half-up), расчёт количества/веса/стоимости, выбор минимального подходящего транспорта, допустимые переходы статусов.
- **usecase** — сценарии: каталог, пересчёт корзины (`CartUsecase`, этап 4), цитата доставки, создание заказа, отзывы, контакты, админ-операции. Зависит от интерфейсов `repository`, `platform` (OSRM/Nominatim/mailer). Точка А маршрута — координаты склада из настроек §5.9 (`WarehouseSettings`, D-052), fallback — env-конфиг `WAREHOUSE_LAT/LON` (D-005).
- **repository** — порты (интерфейсы) для каждой агрегатной группы.
- **postgres** — SQL-реализация портов; параметризованные запросы, маппинг ошибок в доменные.
- **httpapi** — REST по `docs/API.md`: роутер, DTO, валидация формы запроса, middleware (recover, request-id, logging, auth, rate limit, size limit, security headers, CORS), единый маппинг ошибок §26.
- **platform** — HTTP-клиенты OSRM/Nominatim с timeout/кэшем/валидацией (D-006), SMTP-mailer (неблокирующая отправка), filestore для uploads (MIME/размер/безопасное имя).
- **config** — env (§35): `DATABASE_URL`, `SERVER_PORT`, `APP_ENV`, `ADMIN_INITIAL_PASSWORD`, `SESSION_SECRET`, `OSRM_URL`, `NOMINATIM_URL`, `WAREHOUSE_LAT/LON` (значения по умолчанию/сиды, D-005), `SMTP_*`.

Наложенные правила: TDD (тест до бизнес-логики), запрет TODO/FIXME/заглушек, никаких `float64` для денег, никакого RUB→BYN (D-003).

## 4. Frontend

Feature-sliced структура (см. §2): `app` (router/entry) → `pages` → `features` → `shared`.

- **app** — `BrowserRouter` (react-router v7) + общий `Layout` (Header/Footer); **pages** — главная, каталог, 404; **features** — по доменам; **shared** — api-клиент, ui, lib (деньги/калькулятор), content (данные страниц).
- Тестовый контур: Vitest + Testing Library (jsdom), `npm test` в `make verify` (D-012).

- **api-клиент** — типизированные вызовы `docs/API.md`, единственный парсер ошибок §26, корзина/деньги — в `shared/lib`.
- **catalog** — товары, калькулятор площади (превью), добавление в корзину; фото-заглушка карточки выбирается по `size_mm` из `shared/content/productImages.ts` (D-047), загруженное в админке фото — приоритетнее (§44).
- **content-фото (D-047, D-053, D-054)** — изображения-заглушки: `shared/content/home.ts` (галерея главной) и `shared/content/productImages.ts` (фото карточки товара) — данные, а не JSX (§7); ассеты — `frontend/public/images/*.jpg`; статика отдаётся Go (D-002). В демо-профиле «Москва» все изображения (галерея главной + карточки каталога) используют единый ассет `gabbro-demo.jpg` (D-053/D-054).
- **analytics (D-048)** — `shared/lib/metrica.ts`: счётчик Яндекс.Метрики (ID приходит из окружения сборки `VITE_YM_COUNTER_ID`; **пусто = аналитика выключена**), инициализация из `main.tsx` до первого рендера, `hit` на смену маршрута (сайт — SPA). Только **публичные** страницы: `/admin` вне счётчика — структурно, hit-хук живёт в `Layout`, который админку не оборачивает (в `AppRoutes` админка — отдельная ветка); поля с ПДн исключены из записей Вебвизора.
- **market (D-050)** — `shared/content/market.ts`: build-time рыночный профиль `VITE_DEMO_PROFILE` (**пусто = BY-дефолт**, `moscow` = временный демо-вид для стенда D-049). В профиле: суффикс денег «₽» (только отображение — minor units/D-003 не меняются), перевод географии BY→Москва/МО в §7-модулях (`marketText`/`marketValue`/`marketDeep`), метка склада, `noindex` в `usePageMeta`; баннер «Тестовый демонстрационный сайт» (`shared/ui/DemoBanner.tsx`) подключён в публичный `Layout`. Контакты/склад — настройки БД (демо задаёт `SEED_SETTINGS_OVERRIDES`, TASK-261), ставки доставки — тарифы БД (демо задаёт `SEED_TARIFF_OVERRIDES`, TASK-271), подсказки форм — `marketValue`, справочник адресов — `VITE_SETTLEMENTS_URL` (датасет МО, TASK-262). Откат — выпуск без профиля.
- **cart** — состояние в `shared/lib/cartStore.ts`: localStorage `gabbro.cart.v1`, хранит **только** `{product_id, area_m2}` (лимит 50, синхронизация вкладок, API.md §5.4); страница `/cart` тянет живые товары `GET /api/products` для превью-расчётов, недоступные позиции не заказываются. С D-042 в корзине — способ получения и калькулятор доставки (расчёт серверный); серверная перепроверка — `usecase.CartUsecase` (этапы 5–6, D-004).
- **delivery** — Leaflet/OSM карта, поле адреса `AddressAutocomplete` (D-033): поиск адреса выполняется **по действию пользователя** (кнопка «Найти»/Enter) через серверный `GET /api/delivery/geocode` (§5.10, TASK-151), плюс мгновенные **локальные** подсказки населённых пунктов из статического справочника (TASK-153) — без обращений к внешним сервисам из браузера; сервер нормализует запрос и смещает поиск к складу (TASK-150); запрос `POST /api/delivery/quote` (стоимость только с сервера). Точка А карты — координаты склада из `GET /api/settings/public` (§5.9, D-052), fallback — build-time `VITE_WAREHOUSE_*` (D-005). Калькулятор `DeliveryCalculator` используется **в корзине** (D-042); `/checkout` — короткая форма с перенесённым выбором (без карты); страница `/delivery` — информационная (текст; без карты и расчёта). Маршрут OSRM — кратчайший по расстоянию (D-043).
- **checkout** — короткая форма заказа с перенесённым из корзины выбором доставки (способ получения, адрес, точка; D-042), серверный итог, номер заказа после успеха; самовывоз (D-030) — карта/OSRM не вызываются, доставка 0.
- **reviews** — список approved + форма (multipart, валидация клиент/сервер).
- **admin** — SPA-раздел под cookie-сессией: `/admin/login`, dashboard, товары (CRUD + изображения), заказы (список/карточка/статусы §7), тарифы, настройки; guard — `GET /api/admin/me`, неавторизованных уводит на login (D-017).
- **admin API** — все `/api/admin/*` за middleware `adminAuth` (§22); мутации — за same-origin `Origin` (CSRF, §1); uploads товаров — `platform/filestore` в `UPLOADS_DIR`, статика `/uploads/` только изображений (D-018). Публичный `GET /api/settings/public` — единый источник контактов/склада для сайта.

Правила: превью-расчёты на клиенте допустимы, но финальные суммы всегда приходят с сервера (§10, §16, D-004); никаких секретов и «курсов» в коде.

## 5. Потоки данных

**Каталог:** browser → `GET /api/products` → usecase → postgres → DTO (BYN minor).
**Корзина:** localStorage; при действиях, требующих цены/доставки, — запросы на сервер (`/api/delivery/quote`), локальные расчёты — только превью.
**Оформление заказа:** POST `/api/orders` → usecase: перечитать товары из БД → пересчитать количество/вес/стоимость → маршрут OSRM (timeout/ошибка → 502, без ложной цены) → выбрать минимальный транспорт → сохранить `orders` + `order_items` (snapshot цен и характеристик) в одной транзакции → вернуть номер; email-уведомление админу — асинхронно, не блокирует сохранение (§18).
**Админ:** cookie `admin_session` (HttpOnly/Secure/SameSite, серверная проверка по `admin_sessions`) → middleware auth → usecase → postgres; все admin endpoints под авторизацией (§22).

## 6. Данные и деньги

- Схема и seed — `docs/DATABASE.md`; деньги — `*_minor BIGINT` (копейки BYN), валюта `BYN` явно.
- Цена товара — за м²: `price_byn_minor` — **цена без НДС** (ввод в админке); цена покупателя с НДС вычисляется: `price_byn_vat_minor = round_half_up(price_byn_minor × (100 + vat_rate_percent) / 100)` (D-039, ставка — настройка). Позиция = `area_m2 × price_byn_vat_minor`, округление half-up до копейки; количество = `ceil(area × pcs_per_m2)` (информационно/логистика); вес = `area × weight_per_m2`. Доставка (тарифы) — суммы с НДС и не меняется.
- Доставка = `базовая ставка + расстояние_км × ставка_за_км`; транспорт — минимальный подходящий по весу среди активных; перегруз → ошибка `OVERWEIGHT` без цены.
- Кэширование повторяющихся маршрутов/геокодинга — допустимо и приветствуется (§15).

## 7. Ошибки, логирование, наблюдаемость

- Единый формат ошибок §26 (`{error:{code,message,details}}`) и замороженный список кодов — в `docs/API.md`.
- Логи (§34): ошибки, внешние API, email, значимые админ-действия; без паролей/секретов/платёжных данных.
- `/api/health` — для healthcheck compose/деплоя.

## 8. Деплой (D-002)

- Prod-образ backend — multi-stage: сборка frontend → статика в Go-бинарник/образ; отдельного Node-процесса на VPS нет.
- `docker-compose.prod.yml`: `postgres:17-alpine` + backend, лимиты памяти, `restart: always`, logrotate 10m×3, периодический `docker prune` в деплой-процедуре (TASK-103/104).
- E2E и тяжёлые сборки — только локально (WSL), не на VPS.
- Хосто-независимый `scripts/deploy/deploy.sh` (D-049): параметры `DEPLOY_HOST`/`DEPLOY_HOST_NAME`/`DEPLOY_SMOKE_URL`/…, build-args `VITE_YM_COUNTER_ID`/`VITE_DEMO_PROFILE`/`VITE_SETTLEMENTS_URL`, демо-данные `SEED_SETTINGS_OVERRIDES` (TASK-263) и `SEED_TARIFF_OVERRIDES` (D-053, TASK-271).
- fail2ban (D-051): идемпотентный `scripts/ops/install-fail2ban.sh` (sshd-джейл, автозапуск, `--check`) на демо и `proxsmax`.

## 9. Тестирование

Слои и обязательные инварианты — `docs/TEST_PLAN.md` (§39–40): unit (расчёты/деньги/статусы), integration (репозитории против реального PostgreSQL, инварианты подмены цены/тарифа), E2E Playwright (главный сценарий §39), security-проверки, `make verify`.

## 10. Индекс решений

| Решение | Тема |
|---|---|
| D-001 | Версии стека (Go 1.27.1 / PG 17 / TS — см. TASK-003) |
| D-002 | Прод-архитектура (2 контейнера, статика от Go) |
| D-003 | Деньги BYN, minor units, seed-цены |
| D-004 | Расчёт на сервере |
| D-005 | Тарифы/настройки — seed + админка |
| D-006 | Внешние API (OSRM/Nominatim/OSM) |
| D-007 | Оркестрация и бюджет контекста |
| D-008 | Разрешённые противоречия ТЗ |
| D-009 | Цена за м² и формула стоимости позиции (TASK-002) |
| D-010 | Сессии администратора в БД (TASK-002) |
| D-011 | Автопроверка закрытия этапа (docs-check) |
| D-012 | Frontend: react-router + Vitest/Testing Library (Этап 3) |
| D-013 | Корзина: клиентский store `{product_id, area_m2}` + серверный пересчёт (`CartUsecase`) |
| D-014 | Доставка: серверный движок, OSRM/Nominatim через backend, `GET /api/delivery/geocode` (Этап 5) |
| D-015 | E2E §39: публичная часть на этапе 6, admin-часть — этап 7; внешние API — заглушки |
| D-016 | Оформление заказа: транзакция, retry номера, асинхронный mailer (Этап 6) |
| D-017 | Admin-авторизация и CSRF (cookie-сессия, Origin, rate limit, настройки) |
| D-018 | Uploads (`UPLOADS_DIR`, сигнатура, uuid) и E2E админки |
| D-019 | SEO-базис SPA (usePageMeta, статические robots/sitemap) |
| D-020 | Форма обратной связи и контакты страниц |
| D-021 | Палитра-референс (возврат возможен, не обязателен) |
| D-022 | Прод: nginx reverse proxy перед Go-бэкендом |
| D-023 | http.Server: ReadTimeout/WriteTimeout/IdleTimeout |
| D-024 | Дизайн: точечный перенос «каменного акцента» |
| D-025 | Дизайн v1: консистентность и приёмка |
| D-026 | Авто-планирование: корневой AGENTS.md + plan-check |
| D-027 | Жёсткий контроль: git-хуки и preflight деплоя |
| D-028 | Скорость проверок: vmThreads + условный npm ci |
| D-029 | Товарные отзывы и страницы товаров (бэклог; без тасков) |
| D-030 | Самовывоз: `delivery_method` в §5.5/§2.5, миграция `000002` (Этап 11) |
| D-031 | Шапка/подвал: выравнивание меню и бронзовый бейдж корзины (Этап 11) |
| D-032 | Автодополнение адреса доставки на §5.10, `countrycodes=by` (Этап 11) |
| D-033 | Поиск адреса: по действию пользователя, нормализация запроса, viewbox-смещение, локальный справочник НП (Этапы 15–17) |
| D-034 | Reverse-геокодинг: `GET /api/delivery/reverse` §5.11 — адрес для точки с карты (Этап 17) |
| D-035 | Геометрия маршрута в `POST /api/delivery/quote` §5.5 + линия на карте (Этап 17) |
| D-036 | Адрес из выбранной точки предзаполняет форму заказа (Этап 17) |
| D-037 | Компактная документация: архив DONE-деталей (Этап 21) |
| D-038 | Пересмотр критерия TASK-163 (архив деталей закрытых этапов 17 и 21) |
| D-039 | НДС: ввод без НДС, вывод и расчёт с НДС; ставка в настройках; миграция `000003` (Этап 18) |
| D-040 | Снятие отмены заказа: `cancelled_from`, окно 30 дней, миграция `000004` (Этап 19) |
| D-041 | Страница «Доставка» — информационный контент; расчёт — только в оформлении заказа (Этап 20; в части «расчёт только в checkout» отменена D-042) |
| D-042 | Расчёт доставки — в корзине; `/checkout` — короткая форма подтверждения (вариант 2) (Этап 22) |
| D-043 | OSRM: кратчайший маршрут — минимальное расстояние среди альтернатив (Этап 22) |
| D-044 | Единый «каменный» hero внутренних страниц (Этап 23; частично отменён D-045) |
| D-045 | Фиксированная полоса внутренних страниц: чип + заголовок, lead — в контенте (Этап 24) |
| D-046 | М² — единица продажи; штуки — справочно (≈), без степпера (Этап 25) |
| D-047 | Реальные фото вместо SVG-заглушек (Этап 26) |
| D-048 | Яндекс.Метрика + Вебвизор: публичные страницы, build-time ID, SPA-hit (Этап 27) |
| D-049 | Демо-стенд на внешнем VPS (beget), TLS на `<ip>.sslip.io`, прод не трогаем (Этап 27) |
| D-050 | Демо-локализация «Москва»: профиль сборки `VITE_DEMO_PROFILE`, только демо-стенд (Этап 28) |
| D-051 | fail2ban на серверах (sshd-jail) + аудит SQL-инъекций (Этап 28) |
| D-052 | Точка склада для расчёта доставки и карты — из настроек §5.9; env — fallback (Этап 29) |
| D-053 | Демо-стенд: подсказки форм по РФ (`marketValue`), российские ставки (`SEED_TARIFF_OVERRIDES`), единое фото каталога (Этап 30) |
| D-054 | Демо-стенд: единое фото на всех страницах (и галерея главной) и реальный московский адрес-пример (Этап 31) |

## 11. Справочник населённых пунктов (TASK-153)

- **Ресурс:** `frontend/public/data/settlements-by.json` — статический файл, отдаётся как `/data/settlements-by.json`; в прод-сборке попадает в `dist/data/` (каталог `public/` копируется Vite как есть).
- **Формат (компактный, ≤ 400 КБ):** `{ source, license, regions[], districts[], settlements[[имя, districtIdx, regionIdx, lat, lon]] }`; `-1` — адресных данных нет. Дубликаты (по нормализованному `имя+район+область`) устранены, порядок — по код-поинтам (детерминирован).
- **Источник:** OpenStreetMap через Overpass API, объекты `place=city|town|village` в границе Беларуси; атрибуция — **ODbL 1.0** (указана в самом файле). Хамлеты (десятки тысяч) в объём не входят — лимит размера.
- **Демо-датасет Москвы/МО (D-050, TASK-262):** `frontend/public/data/settlements-ru-moscow.json` (2 373 НП, 111 КБ) — генерируется тем же скриптом с `--bbox=54.2,35.1,56.97,40.2`; подключается через `VITE_SETTLEMENTS_URL` (в профиле `moscow`), BY-файл остаётся дефолтом.
- **Клиент:** `frontend/src/features/delivery/lib/addressHints.ts` — ленивая загрузка (один запрос при первом фокусе поля), кэш в памяти, при ошибке — `null` и поле работает без подсказок; поиск по последнему слову адреса (регистр, `ё`/`е`, дефисы).
- **Обновление (одноразовая выгрузка):** `node scripts/content/build-settlements.mjs` (по умолчанию читает Overpass и пишет ресурс). Параметры (TASK-262): `--bbox=south,west,north,east`, `--places=city,town,village`, `--ua=`, `--input=<overpass.json>` (офлайн), `--out=<путь>`. Скрипт бросает ошибку, если результат превышает 400 КБ. После обновления — пересобрать frontend и закоммитить новый JSON.

## 12. Текущий статус

Источник истины о состоянии работ и этапах — `docs/TASKS.md` (реестр тасков, D-011) и `docs/DEVELOPMENT_PLAN.md` (закрытие этапов); статус здесь не дублируется. Детали реализованного — в `docs/CHANGELOG.md`.
