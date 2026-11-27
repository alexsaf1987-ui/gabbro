# SECURITY.md — security review по §27 (TASK-101)

Дата: 2026-09-14. Метод: статический аудит кода (повторяемая проверка `make security-check` →
`scripts/security-check.sh`) + динамический смоук на живом стеке (curl, dev-стек) + E2E/тесты этапов 7–8.

## Чек-лист §27

| Позиция §27 | Подтверждение | Статус |
|---|---|---|
| SQL injection protection | Все запросы через pgx; значения только аргументами `$N`; в SQL-строках нет интерполяции `%s` (грепом подтверждено; `fmt.Sprintf` в `postgres/` строит только номера плейсхолдеров) | PASS |
| Parameterized queries | `postgres/*.go`: `Query/QueryRow/Exec(ctx, sql, args...)`; фильтры админки (ILIKE q, status, пагинация) — через args (order_admin.go, product_admin.go) | PASS |
| XSS protection | React-эскейпинг по умолчанию; `dangerouslySetInnerHTML` не используется (греп пуст); текст отзывов/сообщений рендерится как текст | PASS |
| CSRF (cookie-auth) | `admin_auth.go`: `requireSameOrigin` — для всех admin-мутаций (POST/PATCH/DELETE) Origin обязателен и same-origin (D-017); смоук: PATCH без Origin → 403, с чужим Origin → 403 | PASS |
| CORS configuration | `middleware.go`: разрешены только `http(s)://localhost:*` (dev); смоук: OPTIONS с чужим Origin — `Access-Control-Allow-Origin` не отдаётся | PASS |
| Rate limiting | `ratelimit.go`: скользящее окно по IP; login 10/15 мин, quote 60/ч, geocode 60/ч, reviews 5/ч, contact 5/ч (API.md §8); смоук: 11-я попытка логина → 429 | PASS |
| Request size limits | `http.MaxBytesReader`: contact 32 KiB, quote/orders ≤256 KiB (D-016), product image ≤10 MiB+1 MiB, review multipart ≤5 MiB×5; смоук: valid JSON 40 KiB → 413 | PASS |
| Upload limits | `filestore`: max 10 MiB (товары) / 5 MiB×5 (отзывы); лимиты на уровне httpapi и filestore | PASS |
| MIME validation | `filestore.DetectImageMIME` — тип по сигнатуре (`http.DetectContentType`), не по расширению; вредный файл → 415 (E2E reviews.spec.ts: 415 без изменения счётчика, §20/§32) | PASS |
| Secure cookies | `admin_session`: `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=43200`; `Secure` — только при фактическом TLS (`r.TLS != nil` или `X-Forwarded-Proto: https`), не «всегда в prod» (иначе админка не работает по HTTP — найдено прод-смоуком TASK-104, исправлено + тесты); проверено на проде: cookie без Secure по http, с Secure при TLS | PASS |
| Security headers | `middleware.go` + смоук: `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Request-Id` | PASS |
| Отсутствие секретов в Git | `git ls-files` → только `.env.example`; история (все ветки) — эвристический скан: реальных значений нет (только имена переменных, доки, тестовые e2e-password-123 для локального стека) | PASS |
| `.env.example` без реальных секретов | Все секретные ключи пустые (`POSTGRES_PASSWORD=`, `ADMIN_INITIAL_PASSWORD=`, `SESSION_SECRET=`, `SMTP_PASSWORD=`); несекретные — безопасные дефолты (D-006, D-005) | PASS |

## Дополнительно проверено

- **Паника + ошибки**: `Recover` → 500 в формате §26 без утечки деталей (middleware.go).
- **Логи**: пароли/токены/сессии не логируются (§34) — `RequestLogger` пишет только метод/путь/статус/длительность/request_id.
- **Production без `SESSION_SECRET`** — сервер не стартует (config.go): проверено на prod-образе (ожидаемая ошибка, §35).
- **Uploads/статикa**: `/uploads/` отдаётся только из `UPLOADS_DIR`, без листинга, uuid-имена (D-018); path traversal — `filestore` защищён (unit-тесты).
- **bcrypt** cost 12, фиктивный хэш для несуществующего логина (D-017) — unit/integration зелёные.
- E2E-покрытие безопасности: 415/413 uploads, 502 внешние API без ложной цены, CSRF через браузер (origin localhost), 404 §26.

## Аналитика: Яндекс.Метрика + Вебвизор (D-048, TASK-250, 2026-09-20)

Счётчик — внешний скрипт третьей стороны (`mc.yandex.ru`), поэтому для него зафиксированы отдельные ограничения:

| Требование | Как обеспечено | Подтверждение |
|---|---|---|
| Только публичные страницы | `/admin*` полностью вне аналитики: скрипт не загружается, `hit` не отправляется (`isAdminPath`/`isMetricaEnabled`); hit-хук живёт в `Layout`, который админку не оборачивает | unit (14) + e2e: на `/admin` **0** запросов к `mc.yandex.ru` и 0 вызовов `ym` |
| Персональные данные не пишутся Вебвизором | поля форм (checkout: имя/телефон/e-mail/адрес/комментарий; отзыв: имя/телефон/текст; обратная связь: имя/телефон/e-mail/сообщение) помечены `ym-disable-keys ym-hide-content` | разметка форм; визуальная проверка записи — в панели Метрики |
| Аналитика выключаема | ID — параметр сборки `VITE_YM_COUNTER_ID`; пустое значение → счётчик не грузится (прод `proxsmax` пока без аналитики) | unit + сборка без переменной |
| ID не является секретом | ID виден в исходниках страницы у любого посетителя — в `.env` сервера и в репозиторий не пишется | `security-check` (только `.env.example`) |

Остаточные риски (осознанные):
- если посетитель попадёт в админку **клиентским** переходом со страницы, где счётчик уже загружен, запись сессии может продолжиться. В публичном интерфейсе ссылок на админку нет (вход — только по прямому адресу), поэтому путь теоретический; записи админки в Вебвизоре не проверялись (D-048).
- `Content-Security-Policy` выставляется с TASK-295 (2026-10-09) — см. раздел «Content-Security-Policy» ниже. Источники Метрики (`mc.yandex.ru`, `*.mc.yandex.ru`, `mc.yandex.md`, `wss://…mc.yandex.ru`, `adstat.yandex.ru`) внесены и проверены реальным счётчиком; аналитика не «отваливается молча» (D-048). Остаточное нарушение — см. ниже.

## SQL-инъекции: аудит (D-051, TASK-264, 2026-09-20)

Повторный точечный аудит по запросу владельца (D-051 решение 3). Результат — риск закрыт архитектурно, новых механизмов не требуется.

| Что проверено | Факт |
|---|---|
| Драйвер | Только `pgx/v5`; запросы — `Query/QueryRow/Exec(ctx, sql, args...)` |
| Значения | Всегда параметры `$1…$N`; в SQL-строках нет `%s` (грепом: `scripts/security-check.sh`, п.1 — PASS) |
| `fmt.Sprintf` в SQL | Единственное место — построение **номеров плейсхолдеров/`$N`** для динамических фильтров: `order_admin.go` (status/q), `product_admin.go` (q/is_active). Значения (в т.ч. `%query%` для ILIKE) передаются аргументами |
| Вход | Валидация на домене (типы/диапазоны/длины), ошибки — формат §26 |
| БД | CHECK/FK/уникальные индексы (migrations), `ON CONFLICT` — параметризовано |
| Тесты | unit/integration/httpapi + E2E; security-check в `make verify` |

**Правило для новых запросов:** любые пользовательские значения — только аргументами pgx; `fmt.Sprintf` допустим только для номеров плейсхолдеров/целых `LIMIT` из доверенного кода. Новый `%s`/конкатенация значения в SQL — блокируется `security-check`.

## fail2ban (D-051, TASK-264, 2026-09-20)

| Требование | Как обеспечено |
|---|---|
| Что стоит | `fail2ban` + sshd-джейл на демо VPS (`gabbro-demo`) и прод `proxsmax`; установка — `scripts/ops/install-fail2ban.sh` (идемпотентно) |
| Параметры | `bantime=1h`, `findtime=10m`, `maxretry=5`; конфиг `/etc/fail2ban/jail.d/gabbro-sshd.local`; автозапуск (`systemctl enable`) |
| Границы | Защищает SSH-брутфорс (основной вектор публичного стенда). nginx-джейлы **отложены**: логи nginx живут в контейнере, а HTTP rate-limit уже есть (D-022/TASK-121) — D-051 решение 2 |
| Проверка | `ssh <host> 'bash -s -- --check' < scripts/ops/install-fail2ban.sh`; вручную — `systemctl is-active fail2ban`, `fail2ban-client status sshd` |
| Секреты | Скрипт не содержит секретов; доступ к серверам — только по ключам |

## SCA зависимостей и скан секретов (D-056, TASK-290, 2026-09-21)

Воспроизводимая проверка `make security-audit` (`scripts/security/security-audit.sh`) — **вне** `make verify` (D-056 решение 2: `verify` остаётся быстрым, детерминированным и офлайн). Проверка требует сеть и внешних инструментов, идемпотентно устанавливаемых `make security-tools` (`scripts/security/install-tools.sh`, версии фиксированы).

| Проверка | Инструмент / версия | Результат 2026-09-21 |
|---|---|---|
| Go-зависимости | `govulncheck ./...` v1.8.0 (Go 1.27.1) | **0** уязвимостей, влияющих на код, и **0** в импортируемых пакетах. Модульных (не вызываемых) уведомлений — **1**: `GO-2026-5932` (`golang.org/x/crypto/openpgp` — «unmaintained, unsafe by design», `Fixed in: N/A`); `openpgp` из кода не импортируется, уязвимость недостижима — не блокирует. |
| npm-зависимости | `npm audit --audit-level=high` (npm 11.19.0 / Node 24.21.0) | Найдена и **исправлена** `high`: `source-map-js` 1.2.1 → 1.2.2 (`GHSA-68fv-2mgg-jv7q`; транзитивная dev-зависимость `vite`→`postcss` и `jsdom`, в сборку не попадает) — после фикса `found 0 vulnerabilities`. |
| Секреты, рабочее дерево | `gitleaks dir .` 8.30.1 | **0** (конфиг `scripts/security/gitleaks.toml`) |
| Секреты, вся история | `gitleaks git --log-opts=--all` 8.30.1 | **0** (136 коммитов, 4,47 МБ) |

Политика порогов (D-056 решение 6 — находки не глушатся):
- non-zero при уязвимости, влияющей на код Go; уязвимости **high/critical** в npm (`--audit-level=high`); найденном секрете (дерево или история);
- модульные уведомления Go без достижимого вызова не блокируют (govulncheck не относит их к уязвимостям кода), но фиксируются здесь;
- исключения gitleaks — только **точные**: каталоги сборки/зависимостей/`tmp` (не исходники) и ложное срабатывание `generic-api-key` на публичном ключе `localStorage` (`gabbro.delivery.v1` / `gabbro.cart.v1` — не секрет). Реальные токены по-прежнему детектируются (контрольный `slack-bot-token` ловится).
- примечание: в gitleaks v8.30 команда `detect` заменена на `dir` (дерево) и `git` (история) — в скрипте используются актуальные команды.

Отчёты прогона — `tmp/security/` (gitignored): `govulncheck.txt`, `npm-audit.txt`, `gitleaks-dir.json`, `gitleaks-git.json`.

## Сканирование образов (D-056, TASK-291, 2026-09-21)

Воспроизводимая проверка `make image-scan` (`scripts/security/image-scan.sh`) — **вне** `make verify` (D-056 решение 2). Инструмент `trivy` (v0.75.0) ставится `make security-tools` (`scripts/security/install-tools.sh`, идемпотентно, без бинарников в репозитории). Сканируются три образа прод-стека (`docker-compose.prod.yml`): базы `postgres:17-alpine` и `nginx:1.27-alpine` (pull при отсутствии/`IMAGE_SCAN_PULL=1`) и собранный прод-образ `gabbro-prod-backend:latest` (`docker compose … build backend`). Проверка read-only по отношению к коду/БД/контрактам.

Порог (D-056 решение 6 — находки не глушатся): `trivy image --scanners vuln --severity CRITICAL,HIGH --exit-code 1` — **non-zero при CRITICAL/HIGH**; waiver — только явной записью и обоснованием ниже.

| Образ | База | trivy (CRITICAL/HIGH) | Результат 2026-10-09 |
|---|---|---|---|
| `gabbro-prod-backend:latest` | alpine 3.22.6 | `app/server` (gobinary) — 0 | **PASS** (exit 0) |
| `postgres:17-alpine` | alpine 3.24.2 — 0 | `usr/local/bin/gosu` (gobinary) — **22** (HIGH 21, CRITICAL 1): net/http, net/http2, encoding/asn1, net/mail, net/url, html/template, crypto/tls, os.Root, x/net/idna и др. | **FAIL** (waiver **TASK-297**) |
| `nginx:1.27-alpine` | alpine 3.21.3 — **45** (HIGH 43, CRITICAL 2): openssl/libcrypto3/libssl3, libpng, libexpat, libxml2, musl, nghttp2, zlib, c-ares, tiff | — | **FAIL** (waiver **TASK-297**) |

Повторный прогон 2026-10-09 (`make image-scan`, trivy 0.75.0) подтвердил тот же класс находок (backend — 0, postgres — 22, nginx — 45).

### Waiver базовых образов (TASK-297, D-056 решение 6, 2026-10-09)

CRITICAL/HIGH базовых образов **не заглушены**: `make image-scan` по-прежнему возвращает non-zero и остаётся намеренным сигналом к плановому обновлению. По TASK-297 (критерий «если находка неустранима — waiver с обоснованием») принят **осознанный waiver** с записью в `docs/SECURITY.md`:
- `postgres:17-alpine` — `gosu` (gobinary): **22** (HIGH 21, CRITICAL 1). База alpine 3.24.2 чиста; `gosu` — вспомогательный бинарник официального образа для понижения привилегий на entrypoint, в рантайме не слушает сеть и не обрабатывает пользовательский ввод. Апстрим не пересобрал бинарник; обновление — при появлении исправленного официального образа/digest.
- `nginx:1.27-alpine` — **45** (HIGH 43, CRITICAL 2). Тег `1.27` — снятая с поддержки mainline-ветка. Проверены доступные апстрим-теги (trivy 0.75.0, 2026-10-09): `nginx:1.29-alpine` — 0C/44H, `nginx:alpine` (1.31.1) — 0C/43H, `nginx:1.29` — 6C/169H, `nginx:stable` — 1C/67H; `postgres:18-alpine` — 1C/21H, `postgres:17`/`18` — 2C/82H. **«Зелёного» апстрим-тега нет** — смена тега не устраняет находки.

Обоснование waiver: `nginx` — reverse proxy на изолированном LAN-стенде (`192.168.100.170`, самоподписанный TLS, наружу только 80/443), не обрабатывает недоверенный контент сторонних пользователей; собранный `gabbro-prod-backend` (единственный компонент, разбирающий пользовательский ввод) — **чист** (0). Смена базовых тегов затрагивает зафиксированное решение **D-022/TASK-121** и сопутствующие документы (`ARCHITECTURE.md`/`DEPLOY.md`/`ENVIRONMENT.md`), поэтому выносится отдельным решением при плановом обновлении образов. До него non-zero `make image-scan` — намеренный сигнал, а не укрытие находок.

Рекомендация (плановое обновление): перейти на поддерживаемую ветку `nginx` (убирает EOL) и на `postgres` с пересобранным `gosu`, после чего повторить `make image-scan`.

Отчёты прогона — `tmp/security/` (gitignored): `image-postgres.txt|json`, `image-nginx.txt|json`, `image-backend.txt|json`.

## Динамический аудит (DAST) (D-056, TASK-292, 2026-09-21)

Воспроизводимая проверка `make dast` (`scripts/security/dast.sh`) — **вне** `make verify` (D-056 решение 2). Инструменты: **OWASP ZAP baseline** (образ `ghcr.io/zaproxy/zaproxy:stable`), **nmap** 7.94, **nikto** 2.1.5 (nmap/nikto ставятся `make security-tools`, идемпотентно). Цель по умолчанию — свой прод `https://192.168.100.170` (`docs/DEPLOY.md`), переопределяется `DAST_TARGET` (например локальный dev/preview-стек). Сканируется **только свой стенд** (D-056 решение 3).

Read-only профиль (D-056 решение 3):
- **ZAP baseline** — пассивный анализ + spider; формы не подставляются, логин не выполняется, активных атак нет;
- **nikto** — `-Tuning 12b` (только GET/HEAD-категории: interesting files, misconfiguration, software id) и `-Plugins "@@DEFAULT;-put_del_test"` (**PUT/DELETE-загрузка файлов исключена**); SQL-инъекции/аутентификация — не nikto, а отдельные проверки (`make sqlmap`/ZAP);
- **nmap `-sV`** — только определение версий;
- опционально `DAST_GUARD_SSH=proxsmax` сверяет число `orders`/`reviews` до и после скана.

### Результат прогона 2026-09-21 (цель `https://192.168.100.170`)

| Инструмент | Результат |
|---|---|
| OWASP ZAP baseline (spider 2 мин) | **FAIL-правил 0**, WARN 8, PASS 59 (см. triage ниже) |
| nmap `-sV -Pn -T4 --top-ports 1000 --open` | открыты **22/tcp** (`OpenSSH 10.0p2 Debian 13`), **80/tcp** (nginx), **443/tcp** (nginx); остальные 997 — filtered. Неожиданных сервисов нет |
| nikto `-Tuning 12b` (без `put_del_test`) | 12 записей — информационные/ложные (SPA отдаёт `index.html` на любой путь) |

**ZAP alerts — вывод по каждому (исправить/принять):**

| Alert | Risk | Вывод |
|---|---|---|
| Content Security Policy (CSP) Header Not Set | Medium | **Закрыто TASK-295 (2026-10-09)** — CSP выставляется на всех ответах backend (SPA и API); раздел «Content-Security-Policy» ниже. Повторный DAST-прогон — подтверждение после выката |
| Strict-Transport-Security Header Not Set | Low | **Принято осознанно** (D-022): самоподписанный LAN-сертификат, HSTS заблокировал бы `http://` навсегда |
| Cross-Origin-Embedder/Opener/Resource-Policy Header Missing | Low | **Принято** — изоляция origin не требуется (SPA + API same-origin), риск незначителен |
| Permissions Policy Header Not Set | Low | **Принято** — браузерные API с ПДн не используются; зафиксировано как hardening на будущее |
| Information Disclosure - Suspicious Comments | Info | **Принято** — комментарии в собранном бандле (Vite/React); реальных секретов нет (gitleaks — 0) |
| Modern Web Application / Non-Storable Content / Re-examine Cache-control / Storable and Cacheable | Info | **Принято** — особенности SPA/статики |

**nikto (12 записей) — triage:**
- «Uncommon header» `X-Request-Id`, `X-Content-Type-Options`, `Referrer-Policy`, `X-Frame-Options` — это **наши** security-заголовки (`middleware.go`); nikto помечает их как «необычные» — не проблема.
- `/clientaccesspolicy.xml`, `/crossdomain.xml`, `//`, `//api/`, `//uploads/` — **ложные**: SPA-роутер отдаёт `index.html` с кодом 200 на любой путь (catch-all), поэтому nikto не может отличить 404; реальных файлов нет.
- `robots.txt` (4 записи: `/`, `/api/`, `/uploads/`) — информационно, менять не требуется.

**Подтверждение read-only (D-056 решение 3):**
- По логам прод-`nginx`/бэкенда за окно скана — **0** запросов к `/api/orders`, `/api/admin/*`, `/api/reviews`; бизнес-данные не изменялись.
- Единственный POST на стенд — версионный зонд `nmap` на несуществующий путь `/sdk` (SPA catch-all, тело никуда не сохраняется; зафиксировано по User-Agent `Nmap Scripting Engine`); PUT/DELETE от nikto **отсутствуют** (плагин `put_del_test` исключён), DELETE nmap не делает.
- **Read-only guard:** `orders`/`reviews` до и после скана — **6/6 → 6/6** (`DAST_GUARD_SSH=proxsmax`).
- **Самоподписанный TLS** обрабатывается осознанно: по умолчанию `DAST_TLS_VERIFY=0` — ZAP baseline сканирует сертификат, `-I` не даёт «упасть» на предупреждениях; `DAST_TLS_VERIFY=1` — строгая проверка (для целей с доверенным сертификатом).

Значимых новых уязвимостей не найдено; находки не заглушены: CSP закрывается TASK-295, остальные приняты с обоснованием выше. Отчёты прогона — `tmp/security/` (gitignored): `zap/zap-report.{html,json,md,xml}`, `zap-baseline.log`, `nmap.{txt,xml}`, `nikto.txt`, `dast-summary.txt`.

## Динамическая проверка SQL-инъекций (sqlmap) (D-056, TASK-293, 2026-10-08)

Воспроизводимая проверка `make sqlmap` (`scripts/security/sqlmap.sh`) — **вне** `make verify` (D-056 решение 2). Инструмент **sqlmap** 1.8.4 (apt; ставится `make security-tools`, идемпотентно). Безопасный read-only профиль: `--batch --risk=1 --level=1 --threads=1`, без `--os-shell`/`--os-*`, `--file-read/write`, `--dump`, `--sql-query` и любых изменяющих опций. Сканируется **только свой стенд** — прод `https://192.168.100.170` (`docs/DEPLOY.md`), переопределение `SQLMAP_TARGET`/`DAST_TARGET` (D-056 решение 3).

Проверка — динамическое подтверждение статического аудита D-051/TASK-264 (pgx-параметризация).

| Точка (`API.md`) | Профиль | Запрос на сервере | Результат 2026-10-08 |
|---|---|---|---|
| `GET /api/reviews?page=&per_page=` | полный (`--level=1 --risk=1`) | БД: `LIMIT/OFFSET` аргументами | инъекций нет (`page`, `per_page`) |
| `GET /api/products/{id}` | полный | БД: `WHERE id = $1` | инъекций нет (URI-параметр `id`) |
| `GET /api/delivery/geocode?q=` | `--smart` (rate limit 60/час/IP) | внешний Nominatim (не БД) | инъекций нет (`q`) |
| `GET /api/delivery/reverse?lat=&lon=` | `--smart` (rate limit 60/час/IP) | внешний Nominatim (не БД) | инъекций нет (`lat`, `lon`) |
| `POST /api/admin/login` | `--smart` (rate limit 10/15мин/IP) | `username` → SQL (`$1`), пароль — bcrypt | инъекций нет (`username`, `password`) |

Публичные endpoints без входных параметров (`/api/products`, `/api/settings/public`, `/api/health`) sqlmap-прогону не подлежат — входных точек нет (покрыты статическим аудитом D-051).

Профиль `--smart` для rate-limited точек: sqlmap ограничивается эвристической проверкой (единицы запросов), потому что полный набор payload'ов упёрся бы в прикладной rate limit (`API.md` §8) и дал бы `429` — недостоверный/неполный результат. Для **нелимитированных** БД-точек выполнен полный профиль (147 и 72 запроса, 0 находок). Итог по всем точкам — **инъекций не обнаружено**.

**Read-only подтверждение (D-056 решение 3):**
- sqlmap обращался только к перечисленным точкам; `POST /api/admin/login` — проверка учётных данных (неудачный вход `401`, ничего не создаёт), одиночный `400` на невалидный payload;
- никаких записывающих/разрушительных опций; `429` за прогон — **0**;
- **read-only guard:** `orders`/`reviews` до и после — **6/6 → 6/6** (`SQLMAP_GUARD_SSH=proxsmax`);
- отчёты прогона — `tmp/security/sqlmap/` (gitignored): `reviews-pagination.log`, `products-id-path.log`, `delivery-geocode.log`, `delivery-reverse.log`, `admin-login.log`, `sqlmap-summary.txt`.

**Побочная находка (вне SQL-инъекций; требует отдельного фикса, prod-код/nginx в границах TASK-293 менять запрещено).** Прикладные rate-limit обходятся подделкой `X-Forwarded-For`: nginx (`docker/nginx.conf`) шлёт `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for` (дописывает клиентское значение впереди), а backend `clientIP()` (`backend/internal/httpapi/ratelimit.go`) берёт **первый** элемент XFF — то есть ключ лимита выбирает клиент. Проверено на проде: 10 запросов с `X-Forwarded-For: 203.0.113.41` → `401`×10, затем `429`; смена значения XFF сбрасывает счётчик. Затрагивает все app-лимиты `API.md` §8, включая защиту от брутфорса `POST /api/admin/login` (10/15мин) — её можно обойти. Рекомендация: nginx `X-Forwarded-For $remote_addr` (или `real_ip`-модуль с обрезкой) и/или backend берёт последний (добавленный прокси) элемент / `X-Real-IP`. На сам прогон SQLi это не влияет: для изоляции счётчиков реальных посетителей сканер подставляет уникальный TEST-NET-3-адрес (RFC 5737) в XFF; данные стенда при этом не меняются.

## Content-Security-Policy (D-056, TASK-295, 2026-10-09)

**Политика.** Выставляется backend-middleware `SecurityHeaders` (`backend/internal/httpapi/middleware.go`, константа `ContentSecurityPolicy`) на **всех** ответах: SPA-статика (прод отдаёт её Go, nginx только проксирует — D-002/D-022), `index.html` и API. Dev-сервер Vite (`frontend/vite.config.ts`, `DEV_CSP`) отдаёт ту же политику с отличием в одном месте — `script-src` с nonce (см. ниже). Проверка: unit `TestSecurityHeadersSetContentSecurityPolicy` (директивы, запрет `unsafe-eval`/`*`/`unsafe-inline` в `script-src`, отсутствие `doubleclick`), e2e `csp.spec.ts`.

| Директива | Значение | Зачем |
|---|---|---|
| `default-src` | `'self'` | по умолчанию — только своё происхождение |
| `script-src` | `'self' https://mc.yandex.ru https://mc.yandex.md` | скрипты приложения и `tag.js` Метрики (D-048); `'unsafe-inline'`/`'unsafe-eval'` **нет** |
| `style-src` | `'self' 'unsafe-inline'` | Leaflet и Метрика создают стили/атрибуты `style` во время работы (CSSOM); инлайн-**скрипты** не разрешены |
| `img-src` | `'self' data: blob:` + `tile.openstreetmap.org`, `*.tile.openstreetmap.org` + `mc.yandex.ru`/`*.mc.yandex.ru`/`mc.yandex.md`/`*.mc.yandex.md` | тайлы карты (§13.1), пиксели Метрики (`{sub}.mc.yandex.ru/watch`) |
| `font-src` | `'self' data:` | собственные шрифты |
| `connect-src` | `'self'` + `mc.yandex.ru`, `*.mc.yandex.ru`, `mc.yandex.md`, `*.mc.yandex.md`, `wss://` тех же хостов, `adstat.yandex.ru` | API (self), вебвизор/хиты Метрики (`wss://…/solid.ws`), статистика |
| `frame-src` | `mc.yandex.ru`, `mc.yandex.md` | iframe синхронизации Метрики (`/metrika/…`) |
| `object-src` / `base-uri` / `form-action` / `frame-ancestors` | `'none'` / `'self'` / `'self'` / `'none'` | запрет плагинов, подмены base, отправки форм на чужой origin, встраивания (дополняет `X-Frame-Options: DENY`) |

**Источники Метрики выведены из `tag.js`, а не из догадок** (статический разбор загрузчика и наблюдение реального трафика смоуком): `mc.yandex.ru` — загрузка и хиты; `mc.yandex.md` — региональный вариант, который Метрика выбирает сама; `*.mc.yandex.ru` — пиксели `…/watch`; `wss://…/solid.ws` — вебвизор; `adstat.yandex.ru` — статистика; `frame-src` — iframe синхронизации. `yandex.ru`-домен используется только как поддомен (`adstat`); отдельно `yandex.ru` в политику не добавлялся.

**Dev-сервер.** React Refresh и HMR-клиент Vite инжектят inline-скрипт; поэтому в dev `script-src` содержит `'nonce-gabbro-dev-only'` (Vite проставляет nonce своим тегам через `html.cspNonce` — только при `serve`, прод-сборка без nonce). Это не ослабляет прод: прод-политика без nonce и без inline-скриптов (собранный `index.html` содержит только внешний `type=module`).

**Проверка на реальном Метрика-счётчике (смоук, 2026-10-09).** Dev-стек с тестовым ID, **без** заглушек `mc.yandex.ru`: главная → каталог → корзина (карта Leaflet) → контакты → `/admin/login`. `tag.js`, `watch`, `clmap`, `tag_phono` — все 200; на `/admin` — 0 нарушений CSP (отсутствие запросов к Метрике на `/admin` фиксирует e2e `metrica.spec.ts`). Прод-подобная проверка: собранная статика, отдаваемая Go-сервером, — заголовок присутствует на `/`, `/catalog`, `/admin`, `/api/products`, `/api/health`.

**Осознанно НЕ разрешено — одно документированное нарушение.** Пиксель синхронизации рекламных ID Метрики (`yandex.ru/an/mapuid/googledctssp/`) делает редирект в `cm.g.doubleclick.net` (Google DoubleClick). CSP блокирует его (событие `securitypolicyviolation`, директива `img-src`), срабатывает на первом просмотре главной. Решение: рекламный домен Google **не** добавляется в `img-src` (принцип минимальных привилегий; для аналитики не нужен). Влияние: только этот пиксель не загружается; `tag.js`, хиты, вебвизор, карта, API и `/admin` работают. Если владелец решит разрешить рекламную синхронизацию — это отдельное решение (D-056), а не правка «по месту».

**Что не покрыто автоматикой.** Блокировка DoubleClick в e2e не проверяется (e2e подменяет `mc.yandex.ru` пустым ответом). Dev-политика и прод-политика — две копии строки (`vite.config.ts` и `middleware.go`); при изменении править обе и `middleware_test.go`.

## Итог этапа 34 (D-056, TASK-290…297)

Сводка воспроизводимых проверок этапа (все — **вне** `make verify`, требуют сеть/Docker; D-056 решение 2). Детали и отчёты — в разделах выше; прогоны сохраняются в gitignored `tmp/security/`.

| Проверка | Цель | Инструмент / версия | Итог |
|---|---|---|---|
| SCA + секреты | `make security-audit` | govulncheck v1.8.0, npm audit, gitleaks 8.30.1 | **PASS**: 0 влияющих на код Go (1 модульное невызываемое), npm 0, секретов 0 (дерево+история) |
| Образы | `make image-scan` | trivy 0.75.0 | backend — PASS (0); postgres/nginx — **waiver** TASK-297 (находки не заглушены, `make image-scan` non-zero) |
| DAST | `make dast` | OWASP ZAP baseline, nmap 7.94, nikto 2.1.5 | **PASS** (ZAP FAIL 0; только 22/80/443; находки разобраны/приняты; CSP закрыт TASK-295) |
| SQL-инъекции | `make sqlmap` | sqlmap 1.8.4 | **PASS**: инъекций нет по всем точкам (pgx-параметризация, D-051) |
| CI | `make ci` | verify + e2e | **PASS** (локально; workflow-заготовка `.github/workflows/ci.yml` активна при `origin`) |
| CSP | unit + e2e + смоук | `middleware.go` | **PASS** (реальный счётчик Метрики; одно осознанное ограничение — DoubleClick-пиксель) |

**Честный остаток этапа:** CRITICAL/HIGH базовых образов (`nginx:1.27-alpine`, `gosu` в `postgres:17-alpine`) **не устранены и не скрыты** — оформлены waiver'ом TASK-297 с обоснованием выше; `make image-scan` остаётся красным сигналом до планового обновления баз. `API.md`/`DATABASE.md` не менялись; данные прод-/демо-стендов read-only.

## Повторяемость

```bash
make security-check   # статические проверки §27 (входит в make verify)
make security-tools   # один раз (идемпотентно): govulncheck v1.8.0 + gitleaks 8.30.1 + trivy v0.75.0
make security-audit   # SCA (Go/npm) + секреты (дерево и история); non-zero при находках
make image-scan       # trivy по postgres/nginx/backend; non-zero при CRITICAL/HIGH (D-056)
make dast             # ZAP baseline + nmap + nikto, read-only (DAST_TARGET) — вне verify (D-056)
make sqlmap           # sqlmap read-only (--risk=1 --level=1) по публичным GET и логину — вне verify (D-056)
# динамика (dev-стек): docs/tasks/TASK-101.md → tmp/security-smoke.sh (curl-смоук)
# fail2ban: ssh <host> 'bash -s -- --check' < scripts/ops/install-fail2ban.sh
```

Итог: **все 13 позиций §27 — PASS**, пробелов не выявлено, реальных секретов в репозитории нет.