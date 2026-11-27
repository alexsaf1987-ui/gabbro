# CHANGELOG.md

## 2026-10-09 — Сессия 73 (TASK-297: статус брифа приведён к реестру — DONE; Этап 34)

### Документация
- **`docs/tasks/TASK-297.md`** — строка «Статус» в шапке брифа: `TODO` → `DONE 2026-10-09 (waiver по D-056 решение 6)`; приведено в соответствие с `docs/TASKS.md`. Код, контракты и объём таска не меняются (waiver уже оформлен в `SECURITY.md`, TASK-296/297).
- Причина: `plan-check` для тасков со статусом `DONE` намеренно не сверяет статус брифа с реестром, поэтому расхождение не блокировало проверки; устранено вручную.

### Результаты
- `make plan-check`/`make docs-check`/`make verify` — PASS.

## 2026-10-09 — Сессия 72 (Этап 34: TASK-296 — документация аудита; TASK-297 — waiver базовых образов; ЭТАП 34 ЗАКРЫТ)

### Документация и закрытие (TASK-296)
- **`docs/SECURITY.md`** — сводка «Итог этапа 34» (таблица проверок: SCA/секреты, образы, DAST, sqlmap, CI, CSP) + раздел «Waiver базовых образов»; разделы SCA/секреты, образы, DAST, sqlmap, CSP уже содержат фактические результаты (версии/команды/вывод).
- **`docs/TEST_PLAN.md`** — этап 34 помечен «ЗАКРЫТ 2026-10-09»; зафиксированы waiver TASK-297 и закрытие TASK-296.
- **`docs/ARCHITECTURE.md`** — уточнён состав `scripts/security/` (security-audit/image-scan/dast/sqlmap); `.github/workflows/` и `scripts/ci/` зафиксированы ранее (TASK-294).
- **`docs/ENVIRONMENT.md`** — строки инструментов аудита (trivy 0.75.0, nmap 7.94, nikto 2.1.5, sqlmap 1.8.4) + раздел «Аудит безопасности: инструменты и запуск».
- **`README.md`** — блок команд `make security-tools`/`security-audit`/`image-scan`/`dast`/`sqlmap`.
- **`docs/TASKS.md`**/**`docs/DEVELOPMENT_PLAN.md`** — TASK-296/TASK-297 DONE 2026-10-09; этап 34 — «✅ ЗАКРЫТ 2026-10-09» + запись о закрытии.

### Waiver базовых образов (TASK-297, D-056 решение 6)
- **`make image-scan`** (trivy 0.75.0, 2026-10-09): `gabbro-prod-backend` — **PASS** (0); `postgres:17-alpine` — **22** (HIGH 21, CRITICAL 1, `gosu`); `nginx:1.27-alpine` — **45** (HIGH 43, CRITICAL 2).
- Проверены доступные апстрим-теги: `nginx:1.29-alpine` 0C/44H, `nginx:alpine` (1.31.1) 0C/43H, `nginx:1.29` 6C/169H, `nginx:stable` 1C/67H; `postgres:18-alpine` 1C/21H, `postgres:17`/`18` 2C/82H — **«зелёного» апстрима нет**; смена тега затрагивает D-022 и документы, вынесена в плановое обновление.
- Находки **не заглушены**: принят **осознанный waiver** с обоснованием в `SECURITY.md`; `make image-scan` остаётся non-zero — намеренный сигнал.

### Результаты
- `make plan-check`/`make docs-check`/`make verify` — **PASS**; ранее в этапе — `make security-audit`/`make dast`/`make sqlmap`/`make ci` — PASS (TASK-290/292/293/294); CSP внедрена (TASK-295).
- `API.md`/`DATABASE.md` не менялись; данные прод-/демо-стендов — read-only.

### Статус
- **TASK-296: DONE 2026-10-09. TASK-297: DONE 2026-10-09 (waiver). Этап 34 закрыт.**

## 2026-10-09 — Сессия 71 (Этап 34: TASK-295 — Content-Security-Policy внедрена; D-056)

### Реализация (TASK-295)
- **`backend/internal/httpapi/middleware.go`** — `ContentSecurityPolicy` в `SecurityHeaders` (все ответы: SPA, `index.html`, API). Источники Метрики выведены из `tag.js` (`mc.yandex.ru`/`mc.yandex.md`, `*.mc.yandex.ru`, `wss://`, `frame-src`, `adstat.yandex.ru`), Leaflet/OSM — `img-src`; `unsafe-inline` только в `style-src`, `unsafe-eval` нет.
- **`frontend/vite.config.ts`** — `DEV_CSP` для dev-сервера (та же политика; `script-src` с nonce только в `serve`: инжект React Refresh/HMR Vite).
- **Тесты:** `middleware_test.go` (`TestSecurityHeadersSetContentSecurityPolicy`); `e2e/tests/csp.spec.ts` (3 теста, включая контроль «инлайн-скрипт блокируется»).
- **Документы:** `SECURITY.md` (раздел «Content-Security-Policy», triage DAST: CSP закрыт), `TEST_PLAN.md`, `DECISIONS.md` (D-056, реализация решения 5).
- Смоук на **реальном** `mc.yandex.ru` (временный спек, удалён): обнаружено и разобрано — пиксель `yandex.ru/an/mapuid` → `cm.g.doubleclick.net` блокируется; рекламный домен осознанно не разрешён (задокументировано, не глушится).

### Результаты
- `make e2e` — PASS (24/24, включая 3 новых CSP-теста); `make verify` — PASS (Go-тесты, frontend 419 vitest, build, docs/plan/security-check); `make plan-check`/`docs-check` — в составе verify.
- Прод-подобный смоук: собранная статика под Go-сервером — `Content-Security-Policy` на `/`, `/catalog`, `/admin`, `/api/products`, `/api/health`; `index.html` без inline-скриптов.
- **TASK-295: DONE 2026-10-09.** Этап 34 остаётся открытым (TASK-296 — документация и закрытие; TASK-297 — TODO).

## 2026-10-08 — Сессия 70 (Этап 34: TASK-294 — CI: `make ci` = verify + e2e + workflow-заготовка; D-056)

### Реализация (TASK-294)
- **`Makefile`** — цель `ci` (вне `verify`, D-056 решение 4) → `bash scripts/ci/ci.sh`.
- **`scripts/ci/ci.sh`** — единый прогон `make verify` → `make e2e`: fail-fast (verify FAIL → e2e не запускается), без ретраев, без секретов; тайминги и итог — `tmp/ci/ci-summary.txt` (gitignored).
- **`.github/workflows/ci.yml`** — GitHub Actions-заготовка (push в `master`, PR, dispatch): setup-go (из `backend/go.mod`) + setup-node 24 → `make hooks` (plan-check требует хуки, D-027) → `playwright install-deps chromium` → `make ci`; `permissions: contents: read`; секреты не используются; артефакт e2e при падении.
- **Документация:** `ARCHITECTURE.md` (структура `.github/`, `scripts/ci/`, `scripts/security/`), `ENVIRONMENT.md` (раздел «CI: make ci и workflow»: локальный прогон, remote-активация), `README.md` (строка `make ci`).

### Результаты `make ci` (WSL, 2026-10-08)
- **PASS.** `verify` PASS 61 с; `e2e` PASS 57 с (Playwright 21/21). **Итого 118 с** (ориентир).
- Флейков не наблюдалось; ретраи не добавлялись.

### Известные ограничения
- **Remote `origin` не настроен** → workflow на GitHub не запускается (заготовка). Активация описана в `docs/ENVIRONMENT.md`; первый прогон на GitHub — отдельно зафиксировать.
- `actionlint` не установлен: workflow проверен YAML-парсингом и вручную; шаг `playwright install-deps` на `ubuntu-latest` не проверен фактически.

### Статус
- **TASK-294: DONE 2026-10-08.** Этап 34 остаётся открытым (TASK-295…297 — TODO; TASK-296 — закрытие).

## 2026-10-08 — Сессия 69 (Этап 34: TASK-293 — SQL-инъекции: read-only sqlmap `make sqlmap`; D-056)

### Реализация (TASK-293)
- **`scripts/security/sqlmap.sh`** — воспроизводимая read-only проверка SQL-инъекций (вне `make verify`, D-056 решение 2): безопасный профиль `sqlmap --batch --risk=1 --level=1 --threads=1`, только чтение (без `--dump`/`--file-*`/`--os-*`/`--sql-query`). Точки: `GET /api/reviews?page=&per_page=` и `GET /api/products/{id}` (полный профиль, БД-параметры), `GET /api/delivery/geocode?q=`, `GET /api/delivery/reverse?lat=&lon=`, `POST /api/admin/login` (`--smart` — из-за app-rate-limit §8). Цель — `SQLMAP_TARGET`/`DAST_TARGET` (дефолт прод `https://192.168.100.170`); опциональный guard `SQLMAP_GUARD_SSH` сверяет `orders`/`reviews`; отчёты в gitignored `tmp/security/sqlmap/`.
- **`scripts/security/install-tools.sh`** — добавлена идемпотентная установка `sqlmap` (apt). **`Makefile`** — цель `sqlmap` (вне `verify`).
- **Документация:** раздел «Динамическая проверка SQL-инъекций (sqlmap)» в `docs/SECURITY.md` (результаты по точкам + read-only + побочная находка XFF), запись в `docs/TEST_PLAN.md`, отчёт в брифе.

### Результаты `make sqlmap` (sqlmap 1.8.4, цель `https://192.168.100.170`, 2026-10-08)
- **Инъекций не обнаружено** по всем пяти точкам. Полный профиль по БД-параметрам: `reviews` (`page`, `per_page`) — 147 запросов, `products/{id}` (URI) — 72 запроса. Профиль `--smart` для `geocode`/`reverse` (внешний Nominatim, не БД; rate limit 60/час/IP) и `admin/login` (bcrypt; username → SQL; rate limit 10/15мин/IP).
- **Read-only (D-056 решение 3):** только GET + неуспешный `POST /api/admin/login` (`401`, данные не создаются); `429` за прогон — 0; guard `orders`/`reviews` **6/6 → 6/6**. Динамически подтверждён статический аудит **D-051/TASK-264** (pgx-параметризация).
- **Побочная находка (вне SQLi):** app-rate-limit обходится подделкой `X-Forwarded-For` (nginx `$proxy_add_x_forwarded_for` + backend `clientIP()` берёт первый XFF) — влияет на защиту от брутфорса `admin/login`. Зафиксирована в `docs/SECURITY.md` с рекомендацией (nginx `$remote_addr`/backend последний элемент XFF); правка prod-кода/nginx — вне границ TASK-293.

### Статус
- **TASK-293: DONE 2026-10-08.** Этап 34 остаётся открытым (TASK-294…297 — TODO).

## 2026-09-21 — Сессия 68 (Этап 34: TASK-292 — DAST: OWASP ZAP baseline + nmap + nikto `make dast`; D-056)

### Реализация (TASK-292)
- **`scripts/security/dast.sh`** — воспроизводимый read-only внешний аудит (вне `make verify`, D-056 решение 2): OWASP ZAP baseline (Docker `ghcr.io/zaproxy/zaproxy:stable`, spider+пассивный анализ), `nmap -sV -Pn -T4 --top-ports 1000 --open`, `nikto -Tuning 12b` (GET-only категории); цель — `DAST_TARGET` (дефолт прод `https://192.168.100.170`); отчёты в gitignored `tmp/security/` (`zap/zap-report.{html,json,md,xml}`, `nmap.{txt,xml}`, `nikto.txt`, `zap-baseline.log`, `dast-summary.txt`); проверяет наличие отчётов и non-zero при ZAP FAIL-правилах/ошибках инструментов.
- **Read-only (D-056 решение 3):** ZAP baseline без логина/подстановки форм; nikto — `-Plugins "@@DEFAULT;-put_del_test"` (PUT/DELETE-загрузка исключена); опциональный guard `DAST_GUARD_SSH` сверяет `orders`/`reviews` до/после; самоподписанный TLS — `DAST_TLS_VERIFY=0` по умолчанию (`=1` — строгая проверка).
- **`scripts/security/install-tools.sh`** — добавлена идемпотентная установка `nmap` и `nikto` (apt, sudo).
- **`Makefile`** — цель `dast` (вне `verify`); `.env.example` — несекретный `DAST_TARGET` (комментарий-пример).
- **Документация:** раздел «Динамический аудит (DAST)» в `docs/SECURITY.md` (результаты + triage findings + подтверждение read-only), запись в `docs/TEST_PLAN.md`, отчёт в брифе.

### Результаты `make dast` (цель `https://192.168.100.170`, 2026-09-21)
- **ZAP baseline** (spider 2 мин): **FAIL-правил 0**, WARN 8, PASS 59. WARN: CSP (Medium → TASK-295), HSTS (Low, принято D-022), COEP/COOP/CORP/Permissions-Policy (Low, принято), suspicious comments/cache (Info, принято).
- **nmap:** открыты только 22/tcp (OpenSSH 10.0p2 Debian 13), 80/tcp и 443/tcp (nginx); остальные 997 — filtered.
- **nikto** (`-Tuning 12b`, без `put_del_test`): 12 записей — «uncommon header» наших security-заголовков и ложные SPA catch-all срабатывания (`/crossdomain.xml`, `robots.txt`); реальных проблем нет.
- **Read-only подтверждено:** по логам прод-nginx/бэкенда — 0 запросов к `/api/orders`, `/api/admin/*`, `/api/reviews`; единственный POST — версионный зонд nmap на несуществующий `/sdk` (SPA catch-all, ничего не сохраняет); guard `orders/reviews` **6/6 → 6/6**; PUT/DELETE от nikto отсутствуют. Значимых новых уязвимостей нет; находки не заглушены (CSP → TASK-295).

### Статус
- **TASK-292: DONE 2026-09-21.** Этап 34 остаётся открытым (TASK-293…297 — TODO).

## 2026-09-21 — Сессия 67 (Этап 34: TASK-291 — скан образов контейнеров `make image-scan`; D-056)

### Реализация (TASK-291)
- **`scripts/security/image-scan.sh`** — скан `trivy` трёх образов прод-стека (вне `make verify`, D-056 решение 2): `postgres:17-alpine`, `nginx:1.27-alpine` (pull при отсутствии/`IMAGE_SCAN_PULL=1`) и собранный `gabbro-prod-backend:latest` (`docker compose -f docker-compose.prod.yml build backend` при отсутствии). Порог `trivy image --scanners vuln --severity CRITICAL,HIGH --exit-code 1` — non-zero при находках; отчёты (table+json) в gitignored `tmp/security/`.
- **`scripts/security/install-tools.sh`** — добавлена идемпотентная установка `trivy` v0.75.0 (GitHub Releases → `~/.local/bin`, без бинарников в репозитории); версия фиксирована `TRIVY_VERSION`.
- **`Makefile`** — цель `image-scan` (вне `verify`); комментарий `security-tools` дополнен trivy.
- **Документация:** раздел «Сканирование образов» в `docs/SECURITY.md` (результаты по каждому образу + политика порога/waiver + дефект TASK-297), запись в `docs/TEST_PLAN.md`, бриф-дефект `docs/tasks/TASK-297.md` и строка в `docs/TASKS.md` (Этап 34).

### Результаты `make image-scan` (trivy 0.75.0, 2026-09-21)
- **`gabbro-prod-backend:latest`** (alpine 3.22.6 + `app/server`): **чисто** — CRITICAL/HIGH нет, exit 0.
- **`postgres:17-alpine`** (свежая база alpine 3.24.2 — 0): `usr/local/bin/gosu` (gobinary) — **22** (HIGH 21 + CRITICAL 1; Go stdlib/x/net). Апстрим официального образа `gosu` не пересобран; база обновлена.
- **`nginx:1.27-alpine`** (alpine 3.21.3): **44** (HIGH 42 + CRITICAL 2) — тег `1.27` EOL, свежий pull базу не обновляет.
- Итог: двойной прогон (обычный и `IMAGE_SCAN_PULL=1`) воспроизводим; `make image-scan` — non-zero (корректное поведение порога); «чистый» образ (backend) даёт exit 0.
- **Находки не заглушены** (D-056 решение 6): оформлены брифом-дефектом **TASK-297** (Этап 34) — правка тегов `docker-compose.prod.yml` запрещена брифом TASK-291 (forbidden).

### Статус
- **TASK-291: DONE 2026-09-21.** Этап 34 остаётся открытым (TASK-292…297 — TODO).

## 2026-09-21 — Сессия 66 (Этап 34: TASK-290 — SCA зависимостей и скан секретов; D-056)

### Реализация (TASK-290)
- **Новый каталог `scripts/security/`:**
  - `security-audit.sh` — SCA + секреты (вне `make verify`, D-056 решение 2): `govulncheck ./...` (backend), `npm audit --audit-level=high` (frontend), `gitleaks dir .` (дерево) и `gitleaks git --log-opts=--all` (история); non-zero при уязвимости кода Go / high-critical npm / найденном секрете; отчёты в gitignored `tmp/security/`.
  - `install-tools.sh` — идемпотентная установка инструментов без записи в репозиторий: `govulncheck` v1.8.0 (GOBIN) и `gitleaks` 8.30.1 (`~/.local/bin`, GitHub Releases); версии фиксированы.
  - `gitleaks.toml` — только точные исключения: каталоги сборки/зависимостей/`tmp` и ложное срабатывание `generic-api-key` на публичном ключе `localStorage` (`gabbro.delivery.v1` / `gabbro.cart.v1`).
- **`Makefile`:** цели `security-tools` (установка) и `security-audit` (прогон); существующие `verify`/`security-check` не изменены по смыслу.
- **Документация:** раздел SCA/секретов в `docs/SECURITY.md` (результаты + политика порогов), запись в `docs/TEST_PLAN.md`, строки инструментов в `docs/ENVIRONMENT.md`.

### Результаты прогона `make security-audit`
- **govulncheck v1.8.0** (Go 1.27.1): 0 уязвимостей, влияющих на код; 1 модульное невызываемое `GO-2026-5932` (`golang.org/x/crypto/openpgp`, `Fixed in: N/A`) — зафиксировано как неблокирующее (не импортируется).
- **npm audit (high+):** найдена и **исправлена** `source-map-js` 1.2.1 → 1.2.2 (`GHSA-68fv-2mgg-jv7q`, транзитивная dev-зависимость `vite`→`postcss` и `jsdom`; `frontend/package-lock.json`, в сборку не попадает) → `found 0 vulnerabilities`.
- **gitleaks 8.30.1:** `dir` по дереву — 0; `git --log-opts=--all` — 0 (136 коммитов, 4,47 МБ). Ложное срабатывание разобрано вручную и исключено точечно (реальные токены по-прежнему детектируются).
- **`make security-audit` — PASS.** `make verify` не замедлен и не изменён (новые цели вне `verify`).
- **Примечание:** в gitleaks v8.30 команда `detect` заменена на `dir`/`git` — использованы актуальные команды (в брифе была старая формулировка).

### Статус
- **TASK-290: DONE 2026-09-21.** Этап 34 остаётся открытым (TASK-291…296 — TODO).

## 2026-09-21 — Сессия 65 (Этап 34: план динамического security-аудита, SCA/образы/DAST/CI/CSP; D-056)

### Запрос и анализ пробелов
- **Вопрос владельца (2026-09-21):** «что ещё у нас не закрыто проверками?» (в контексте проверки своего сайта `192.168.100.170` на взлом/SQL-инъекции).
- **Анализ репозитория (read-only):** статический аудит §27 закрыт (`docs/SECURITY.md`, `scripts/security-check.sh`, `make verify`); непокрытыми остались: внешнее динамическое сканирование (ZAP/nmap/nikto/sqlmap), SCA зависимостей (govulncheck/npm audit), скан образов (trivy), секрет-сканер (gitleaks), CI (`.github` отсутствует; `make e2e` не входит в `verify`), `Content-Security-Policy` (остаточный риск, D-048).

### План этапа (D-056) — новый этап 34
- **D-056:** воспроизводимые security-цели **вне** `make verify` (verify остаётся детерминированным/офлайн): `make security-audit` (SCA+секреты), `make image-scan` (trivy), `make dast` (ZAP baseline+nmap+nikto), `make sqlmap`; CI — `make ci` (verify+e2e) + workflow-заготовка; CSP (или осознанный отказ); все сканы — read-only и безопасные профили, только свой стенд; находки не глушатся.
- **Таски:** TASK-290 (SCA+секреты), TASK-291 (образы), TASK-292 (DAST), TASK-293 (SQL-инъекции sqlmap read-only), TASK-294 (CI), TASK-295 (CSP), TASK-296 (документация и закрытие). Брифы — `docs/tasks/TASK-290…296.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 34); тесты запланированы в `TEST_PLAN.md`.
- **Границы:** `API.md`/`DATABASE.md`, prod-логика (кроме CSP-заголовка TASK-295) и миграции не меняются; данные прод/демо-стендов не изменяются (read-only).

### Статус
- **Этап 34 — ЗАПЛАНИРОВАН 2026-09-21, таски TODO.** Статический аудит §27 без изменений; новых дефектов не выявлено.

## 2026-09-21 — Сессия 64 (Этап 33: дефект мессенджеров на публичной странице; D-055)

### Запрос и диагноз
- **Запрос владельца (2026-09-21):** «информация по телеграмму не отображается на сайте другие я не проверял возможно тоже не работают!».
- **Проверено на живых стендах** (`tmp/t284-probe.mjs`, Playwright, read-only): `GET /api/settings/public` отдаёт `"messengers":[{"type":"telegram","url":"…"}]` (прод и демо), а блок `.contacts-page__messengers` на `/contacts` рендерится как `<li>: <a></a></li>` — подпись и ссылка пустые. Причина: frontend-тип `Messenger` ожидал `{label,value}`, которых API не отдаёт; контракт — массив `{type,url}` (`DATABASE.md` §2.10, `API.md` §5.9/§6.22/§6.23). Макет `PublicPages.test.tsx` использовал ту же неверную форму и маскировал дефект.

### План этапа (D-055)
- **D-055:** источник — контрактная форма `{type,url}` (контракты не меняются); публичная подпись — из `type` (telegram → Telegram, whatsapp → WhatsApp, viber → Viber, неизвестный — с заглавной буквы), ссылка — `url`.
- **Таски:** TASK-284 (frontend: тип/рендер/unit/e2e), TASK-285 (выпуск прод + демо, смоуки, закрытие этапа). Брифы — `docs/tasks/TASK-284.md`, `TASK-285.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 33); тесты запланированы в `TEST_PLAN.md`.

### Реализация (TASK-284)
- **Frontend:** `features/contact/types.ts` — `Messenger {type,url}` (контракт DATABASE.md §2.10); новый `features/contact/lib/messenger.ts` — `messengerLabel` (известные мессенджеры + заглавная буква для остальных); `ContactsPage` — `Подпись: <a href="url">url</a>`; макет `PublicPages.test.tsx` переведён на форму реального API (+ два мессенджера); e2e-сценарий настроек (TASK-141/143) расширен PATCH `messengers` → проверка подписи и `href` на `/contacts` с восстановлением исходного массива.
- **Проверки:** `npm test -- --run src/pages/PublicPages.test.tsx src/features/contact/lib/messenger.test.ts` — 8 PASS; `make verify` — PASS (Vitest **419 passed**, 57 файлов; было 415/56); `make e2e` — **21 passed**; `make plan-check`/`docs-check` — PASS. Контракты `API.md`/`DATABASE.md`, backend и админка не менялись.

### Выпуск и смоук (TASK-285)
- **Перед выпуском:** `make verify` — PASS (Vitest **419 passed**, 57 файлов), `make e2e` — **21 passed**; выпуск с чистого `master` `4cae9e1` (verify-stamp совпал).
- **Прод `proxsmax`:** `deploy.sh` — 11 шагов, миграции `4|false`, seed без изменений, бэкап `gabbro-20260921-221427.dump (44K)`. Смоук `tmp/t285-prod-smoke.sh` (+ `tmp/t285-messengers-check.mjs`) — **PASS**: `/contacts` → `Telegram: http://marsg` (подпись из `type`, `href` = `url`, блок не пустой — прежний `<li>: <a></a></li>` исчез), `/`, `/catalog`, `/contacts`, `/api/health` — 200; 6 прод-заказов и настройки (включая `messengers`) без diff; скриншот `tmp/t285-prod-contacts.png`.
- **Демо `45.144.179.134.sslip.io`:** выпуск с тем же `master` (профиль `moscow`, Метрика 112825339, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-191718.dump (44K)`). Смоук `tmp/t285-demo-smoke.sh` — **PASS**: `/contacts` → `Telegram: https://hddfefew` (`href` = `url`), страницы — 200; 2 демо-заказа и настройки без diff; **регрессия TASK-263 — 82/82 PASS**; скриншот `tmp/t285-demo-contacts.png`.
- Смоуки read-only: `POST /api/orders` не вызывался. Известный артефакт: внешний смоук `deploy.sh` на демо — `000` по `https://45.144.179.134` (сертификат Let's Encrypt на `<ip>.sslip.io`, смоук при `DEPLOY_TLS_INSECURE=0` ходит на IP), публичный sslip.io-адрес — 200; не дефект.

### Статус
- **TASK-284…285: DONE 2026-09-21. ЭТАП 33 ЗАКРЫТ 2026-09-21** (`DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»). На проде и демо `/contacts` показывает мессенджеры из админки (Telegram и любые другие типы) подписью и рабочей ссылкой; контракты `API.md`/`DATABASE.md`, backend и админка не менялись.

## 2026-09-21 — Сессия 63 (Этап 32: контент-заготовки о пилено-колотой брусчатке — на будущее; TASK-283)

### Запрос и сохранение (TASK-283)
- **Запрос владельца (2026-09-21):** готовый блок о пилено-колотой брусчатке из габбро-диабаза (два варианта: «Идеальный баланс формы и текстуры» — две пиленые боковые грани; «Умная геометрия» — 2 грани пиленые, 2 колотые, классический «карандаш») + «просто сохрани гденибудь эту информацию на будущее!».
- **Сохранено:** новый каталог `docs/content/` — `README.md` (назначение: будущие публикации, в UI не подключено) и `pileno-kolotaya-bruschatka.md`: оба варианта дословно, источник/дата, статус «черновик, не опубликован», уточнение про 2 пиленые/2 колотые грани, заметки о форматах (статья/акцент/КП/FAQ). Код, UI, `API.md`/`DATABASE.md`, e2e и деплой не затрагивались.

### Статус
- **TASK-283: DONE 2026-09-21. ЭТАП 32 ЗАКРЫТ 2026-09-21** (`DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»). Тексты доступны для будущего этапа публикации; на сайте не опубликованы.

## 2026-09-21 — Сессия 62 (Этап 31: демо-фото на всех страницах и реальный адрес-пример; D-054)

### План этапа (D-054)
- **Запрос владельца (2026-09-21, после просмотра демо):** «Ты в каталоге только картинки поменял! Адрес не надо делать Тверская 1 а что-то типа адреса бизнес-центра (реальный московский адрес)». Уточняет D-053: (1) единый демо-снимок — на всех изображениях сайта (галерея главной + каталог), а не только в каталоге; (2) пример адреса в подсказке — реальный московский адрес БЦ.
- **D-054:** только демо-профиль: `home.ts` — галерея главной → `gabbro-demo.jpg` (вне профиля — прежние D-047); `AddressAutocomplete` — демо-пример «Москва, Пресненская набережная, 12» (Москва-Сити), BY-пример — дефолт. `API.md`/`DATABASE.md`/миграции/backend/админка/e2e — без изменений; прод `proxsmax` не трогается.
- **Таски:** TASK-280 (frontend: галерея главной), TASK-281 (frontend: подсказка адреса), TASK-282 (деплой демо, смоук, закрытие этапа). Брифы — `docs/tasks/TASK-280…282.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 31).

### Реализация (D-054)
- **TASK-280 (frontend):** `home.ts` — `src` галереи главной через `marketValue(BY-фото, demoCatalogImage)`: в `moscow`-профиле все 3 плитки «Текстура и применение» — `/images/gabbro-demo.jpg`; без профиля — прежние `gabbro-setts/tiles/paving` (D-047). `contentMoscow.test.ts` — +2 кейса (moscow/BY); фактически **415 passed** (56 файлов; было 413/56).
- **TASK-281 (frontend):** `AddressAutocomplete` — демо-пример адреса: «Москва, Пресненская набережная, 12» (Москва-Сити, Башня Федерация) вместо «Тверская 1»; BY-пример «Смолевичи, Комсомольская 39» — дефолт; тест обновлён (+проверка отсутствия «Тверская 1»).

### Демо-выпуск и смоук (TASK-282)
- Перед выпуском: `make verify` — PASS (Vitest **415 passed**, 56 файлов), `make e2e` — **21 passed**. Выпуск `deploy.sh` с чистого `master` `90a80d2`: все 11 шагов, миграции `4|false`, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-160138.dump (44K)`.
- **Смоук `tmp/t282-demo-smoke.sh` (+ `.mjs`) — 23 оболочка + 25 node = 48/48 PASS:** главная — 3/3 фото галереи `/images/gabbro-demo.jpg`, каталог — 4/4 карточки тот же снимок (200 `image/jpeg`), прежние фото не используются; подсказка адреса на `/cart` — «Москва, Пресненская набережная, 12» (без «Тверская 1»/«Смолевичи»); регрессия D-053 (телефоны `+7`, ставки, котировка «До 5 т» — 1 151 900 minor) и D-052 (карта Москвы); `POST /api/orders` не вызывался. **Регрессия TASK-263 — 82/82 PASS.** Прод не изменён: 3 контейнера, health ok, 6 заказов, настройки и BY-ставки без diff. Внешний smoke `deploy.sh` снова показал `000` сразу после пересоздания backend — повторная проверка через 5 с: 200 (та же гонка старта, не дефект).

### Статус
- **TASK-280…282: DONE 2026-09-21. ЭТАП 31 ЗАКРЫТ 2026-09-21** (`DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет). Демо-стенд: присланный снимок — на всех изображениях (главная + каталог), подсказка адреса — реальный московский БЦ; прод `proxsmax` — без изменений.

## 2026-09-21 — Сессия 61 (Этап 30: демо-подсказки, российские ставки транспорта, единое фото каталога; D-053)

### План этапа (D-053)
- **Запрос владельца (2026-09-21):** на демо-стенде `https://45.144.179.134.sslip.io` остались BY-подсказки (плейсхолдеры `+375 (29) 123-45-67`, «Смолевичи, Комсомольская 39»), стоимость транспорта — по seed-заглушкам BY (в «₽» нереалистична), все фото каталога нужно заменить на присланный снимок `Downloads/image (2).jpg`. Владелец: «Расчёт за транспорт ориентируйся на российские ставки!… касается только сайта на …/catalog».
- **D-053:** только демо-профиль (D-050): (1) подсказки форм — через `marketValue` (`+7 …`/«Москва, Тверская 1»; BY — дефолт); (2) ставки доставки — данные демо-БД через новый `SEED_TARIFF_OVERRIDES` (симметрично `SEED_SETTINGS_OVERRIDES`, D-050 решение 3): «До 1.5 т» — 5 000 ₽ + 50 ₽/км, «До 5 т» — 10 000 ₽ + 70 ₽/км, «До 20 т» — 25 000 ₽ + 110 ₽/км; формула §4 и серверный расчёт не меняются; (3) фото карточек каталога — единый ассет `gabbro-demo.jpg`. Галерея главной, `API.md`/`DATABASE.md`/миграции, админка и e2e не меняются; значения демо — только в env хоста (§35); прод `proxsmax` не трогается.
- **Таски:** TASK-270 (frontend: подсказки форм), TASK-271 (backend/seed: `SEED_TARIFF_OVERRIDES` + deploy/docs), TASK-272 (frontend: единое фото каталога), TASK-273 (деплой демо, смоук, закрытие этапа). Брифы — `docs/tasks/TASK-270…273.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 30).

### Реализация (D-053)
- **TASK-270 (frontend):** подсказки форм через `marketValue`: checkout — `+7 (999) 123-45-67`, контакты/отзыв — `+7 (___) ___-__-__`, `AddressAutocomplete` — «Москва, Тверская 1»; BY-варианты сохранены дефолтом; +8 unit-кейсов (BY + moscow); фактически **413 passed** (56 файлов; было 402/56).
- **TASK-271 (backend/seed):** `TariffOverride`/`ParseTariffOverrides`/`Options.TariffOverrides`/`Stats.TariffOverrides`; применение — `UPDATE delivery_tariffs` по имени (`COALESCE` по 4 полям), ненайденное имя — ошибка и откат всей транзакции; `cmd/seed` (переменная + лог `tariff_overrides`); `deploy.sh` (DRY RUN + шаг 9); `.env.example`/`ENVIRONMENT.md`/`DEPLOY.md`; unit — `ParseTariffOverrides` (12 подтестов), integration — `TestSeedTariffOverridesIntegration` (апдейт/идемпотентность/откат/ручная правка) — PASS.
- **TASK-272 (frontend):** ассет `frontend/public/images/gabbro-demo.jpg` — JPEG 1248×832, 277 606 байт, без EXIF/метаданных (ffmpeg `-bitexact`); `productImages.ts` в `moscow`-профиле возвращает его для всех размеров и фолбэка; BY-поведение D-047 не тронуто; тесты — 6 PASS.

### Демо-выпуск и смоук (TASK-273)
- Перед выпуском: `make verify` — PASS (Vitest **413 passed**, 56 файлов), `make e2e` — **21 passed**. Выпуск `deploy.sh` с чистого `master` `98579a3`: все 11 шагов, миграции `4|false`, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-153903.dump (44K)`.
- **Смоук `tmp/t273-demo-smoke.sh` (+ `.mjs`) — 23 оболочка + 22 node = 45/45 PASS:** подсказки `+7 (___) ___-__-__` на `/contacts` и `/reviews`, `+7 (999) 123-45-67` на `/checkout`, «Москва, Тверская 1» на `/cart`; демо-БД — ставки `500 000/5 000`, `1 000 000/7 000`, `2 500 000/11 000` minor; 4 карточки `/catalog` — `/images/gabbro-demo.jpg` (200 `image/jpeg`), прежние фото не используются; `POST /api/delivery/quote` до Мытищ — `distance_km=21,7`, тариф «До 5 т», **1 151 900 minor = 11 519,00 ₽** по формуле `10 000 ₽ + 70 ₽/км` (было 13 255 minor); карта — тайл Москвы `z=12 x=2476 y=1280` (D-052); `POST /api/orders` не вызывался. **Регрессия TASK-263 — 82/82 PASS.** Прод не изменён: 3 контейнера, health ok, 6 заказов, настройки и BY-ставки без diff. Внешний smoke `deploy.sh` показал `000` сразу после пересоздания backend — повторная проверка через 5 с: `/` и `/api/health` — 200 (гонка старта контейнера, не дефект).

### Статус
- **TASK-270…273: DONE 2026-09-21. ЭТАП 30 ЗАКРЫТ 2026-09-21** (`DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет). Демо-стенд: российские подсказки и ставки доставки, единое фото каталога; прод `proxsmax` — без изменений.

## 2026-09-21 — Сессия 60 (Этап 29: дефект склада доставки и карты; D-052; ЭТАП 29 ЗАКРЫТ)

### План этапа (D-052)
- **Запрос владельца (2026-09-21):** «Точка склада на карте осталась Борисов!». Проверено: на демо-профиле «Москва» `GET /api/settings/public` отдаёт московский склад (`warehouse.lat=55.7558`), но `POST /api/delivery/quote` до Мытищ даёт `distance_km=659.7` (Борисов), а карта центрируется на Борисове — и `DeliveryUsecase`, и `DeliveryMap` берут координаты из env-конфига (`WAREHOUSE_LAT/LON`, `VITE_WAREHOUSE_*`), а не из настроек §5.9 (D-005).
- **D-052:** единый источник координат склада для расчёта доставки и карты — настройки §5.9 (D-005); env-конфиг — fallback (прод: настройки = seed = env, видимых изменений нет). `API.md`/`DATABASE.md`/миграции не меняются.
- **Таски:** TASK-266 (backend: `DeliveryUsecase.WithWarehouseSettings`), TASK-267 (frontend: точка А карты из `GET /api/settings/public`), TASK-268 (демо-выпуск, смоук склада/маршрута, закрытие этапа). Брифы — `docs/tasks/TASK-266…268.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 29).

### Реализация (D-052)
- **TASK-266 (backend):** `DeliveryUsecase.WithWarehouseSettings` (тот же интерфейс `WarehouseSettings`, что у самовывоза D-030); `Quote` берёт точку А из `warehouseCoordinates(ctx)` — настройки §5.9, fallback на env-конфиг при недоступных настройках/невалидных координатах; `cmd/server` подключает `adminSettingsUC`. Тесты: Москва из настроек → `router.from` Москва; fallback на ошибке/невалидных координатах; прежние тесты без настроек — без изменений.
- **TASK-267 (frontend):** `warehouseFromSettings` (config); `DeliveryMap` prop `warehouse` — центр/маркер А по настройкам, эффект переносит маркер/центр при асинхронном приходе настроек (точка Б приоритетна); `DeliveryCalculator` пробрасывает prop; `CartPage` берёт координаты из `GET /api/settings/public`, fallback — build-time `WAREHOUSE` (D-005). Тесты: +5 (prop-координаты, асинхронное обновление, «точка Б не сбивается», проброс, координаты из настроек + fallback).

### Демо-выпуск и смоук (TASK-268)
- Перед выпуском: `make verify` — PASS (Vitest **402 passed**, 56 файлов), `make e2e` — **21 passed**. Выпуск с чистого `master` `59d97d5`: все 11 шагов, миграции `4|false`, seed `settings_overrides=6`, бэкап `gabbro-20260921-124949.dump (44K)`.
- **Склад-смоук `tmp/t268-warehouse-smoke.sh` — 13 оболочка + 10 node PASS:** `POST /api/delivery/quote` до Мытищ — **`distance_km=21,7`** (было 659,7), геометрия начинается у Москвы (`55.7564, 37.6170`), доставка **132,55 ₽** (было 108 912 — плечо Борисов→Мытищи); карта на `/cart` запрашивает тайл центра Москвы (`z=12 x=2476 y=1280`), тултип точки А — «Склад (г. Москва)»; «₽», без «Беларус/Борисов», `POST /api/orders` не вызывался. **Регрессия:** полный смоук TASK-263 — **82/82 PASS**. Прод не изменён (3 контейнера, health, заказы и настройки склада — diff пуст).
- Замечание (вне объёма): в прод-БД `settings.warehouse_lat=42.2279` при env `WAREHOUSE_LAT=54.2279` — расхождение с прошлых этапов; после будущего выпуска D-052 на прод расчёт будет использовать настройки. Прод сейчас не трогали.

### Статус
- **TASK-266…268: DONE 2026-09-21. ЭТАП 29 ЗАКРЫТ 2026-09-21** (`DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет). Демо-стенд: точка А карты и серверный маршрут — от московского склада из настроек; прод — по-прежнему без изменений.

## 2026-09-21 — Сессия 59 (Этап 28, TASK-263…265: демо-выпуск «Москва», откат, fail2ban; ЭТАП 28 ЗАКРЫТ)

### Демо-выпуск «Москва» (D-050; прод не менялся)
- Перед выпуском: `make verify` — PASS (Vitest **397 passed**, 56 файлов), `make e2e` — **21 passed** (дважды: до и после TASK-265).
- **Первый прогон TASK-263 — FAILED:** демо-вид работал (₽, тексты, баннер, noindex, подсказки МО, Метрика), но серверный геокодинг `GET /api/delivery/geocode?q=Мытищи` вернул `{"items":[]}` — в Nominatim-клиенте был жёстко зашит `countrycodes=by` (D-032), российские адреса не находились; пустой ответ кэшировался на 24 ч. Дефект вынесен в **TASK-265** (§48.3).
- **TASK-265 (backend):** `NOMINATIM_COUNTRY_CODES` — фильтр стран Nominatim: не задана → `by` (прежнее поведение прода), `ru` → демо, пустая → без фильтра (`os.LookupEnv`); поле `NominatimCountryCodes` в `config`, `WithCountryCodes` в клиенте, проброс в `cmd/server`; unit-тесты (config 3 случая, клиент `ru`/пусто), `.env.example`/`ENVIRONMENT.md`/`DEPLOY.md`; на демо-хосте `NOMINATIM_COUNTRY_CODES=ru` в `.env`.
- **Перезапуск TASK-263 (вторая попытка):** выпуск с чистого `master` `052fa8e` (verify-stamp совпал, обходов guard-ов нет) — все 11 шагов, миграции `4|false`, seed `settings_overrides=6`, бэкап `gabbro-20260921-122135.dump (44K)`; финальное сообщение — «Демо-профиль (D-050): moscow».

### Демо-смоук — 82/82 PASS (`tmp/t263-moscow-demo-smoke.sh`, read-only)
- **60 node + 22 оболочка, 0 FAIL:** HTTP → 308, TLS Let's Encrypt; на 8 публичных страницах нет «Беларус/Борисов/республик», есть «Москв», виден баннер «Тестовый демонстрационный сайт» и `robots noindex, nofollow`; каталог/корзина — «₽» (2 420,00 ₽), «BYN» не отображается; телефон `+7 (495) 000-00-00` и адрес Москвы — из настроек демо-БД (seed-оверрайды); подсказка «Мыти» → «Мытищи» (датасет МО), геокодинг → точка Б, серверный расчёт доставки Москва→Мытищи — **1 089,12 ₽**, итог в «₽», `POST /api/orders` не вызывался; Метрика 112825339: tag.js + SPA-hit (11 → 12); `/admin` — 0 запросов к `mc.yandex.ru`, `window.ym` не определён; прод `proxsmax` — без баннера, «BYN», `index, follow`, аналитика выключена, 6 заказов не изменились.
- **Проверка отката (D-050):** выпуск без `VITE_DEMO_PROFILE`/`VITE_SETTLEMENTS_URL`/`SEED_SETTINGS_OVERRIDES` → смоук `MODE=by` — **30/30 PASS** (11 node + 19 оболочка): «Беларус» на главной, «BYN», без баннера и `noindex`, Метрика остаётся. Затем профиль возвращён — финальное состояние демо «Москва» (повторный смоук 82/82).

### fail2ban (D-051; TASK-263/264)
- **`scripts/ops/install-fail2ban.sh` (новый, идемпотентный):** пакет + `/etc/fail2ban/jail.d/gabbro-sshd.local` (`bantime=1h findtime=10m maxretry=5`, `backend=systemd`), `systemctl enable --now`, печать статуса, режим `--check`.
- **Демо-хост:** fail2ban активен/enabled, sshd-джейл; повторный запуск идемпотентен (конфиг «уже актуален»); `--check` — OK.
- **`proxsmax`:** установлен и активен (`active=active enabled=enabled`), sshd-джейл работает, автозапуск; прод-контейнеры/данные не затронуты.
- **Документация:** `SECURITY.md` — раздел «SQL-инъекции: аудит» (pgx-параметризация; `fmt.Sprintf` только для `$N`/целых в `order_admin.go`/`product_admin.go`; правило для новых запросов) и раздел «fail2ban» (параметры/границы: nginx-джейлы отложены, rate-limit уже есть); `ENVIRONMENT.md`, `DEPLOY.md` — установка/проверка; `scripts/security-check.sh` §27 — PASS без ослабления.

### Статус
- **TASK-260…265: DONE 2026-09-21. ЭТАП 28 ЗАКРЫТ 2026-09-21** (TASK-263: первый прогон FAILED → дефект закрыт TASK-265 → перезапуск PASS; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).
- Демо-стенд: **https://45.144.179.134.sslip.io** — профиль «Москва» (баннер «тестовый сайт», `noindex`), Метрика 112825339; прод — **https://192.168.100.170** (BY, без аналитики). `API.md`/`DATABASE.md`/миграции не менялись; прод-данные не тронуты.

## 2026-09-20 — Сессия 58 (Этап 28, TASK-260…262: демо-профиль «Москва», seed-оверрайды, датасет МО)

### Реализация (D-050; контракты/миграции/прод не менялись)
- **TASK-260 (frontend):** новый `shared/content/market.ts` — build-time профиль `VITE_DEMO_PROFILE` (пусто = BY, `moscow` = демо): `moneySuffix` (« BYN»/« ₽»), `currencyLabel`, `marketText`/`marketValue`/`marketDeep` (перевод географии BY→Москва/МО в §7-модулях `site/seo/about/delivery/home/pageHero`), `robotsContent` (`index, follow`/`noindex, nofollow`), текст баннера. `formatBynFromMinor` — суффикс из модуля (числа/D-003/D-039 не тронуты); `usePageMeta` ставит `noindex, nofollow` в профиле; новый `DemoBanner` подключён в публичный `Layout` (админка — отдельная ветвь маршрутов) + стили `.demo-banner`; `delivery/config` — «Склад (г. Москва)»; `addressHints` — `SETTLEMENTS_URL` из `VITE_SETTLEMENTS_URL` (дефолт прежний, graceful); подписи «BYN» в админке (`AdminProductEditPage`, `AdminTariffsPage`, `form.ts`) — через `currencyLabel()`. Build-time: build-args `VITE_DEMO_PROFILE`/`VITE_SETTLEMENTS_URL` в `docker/Dockerfile.backend` и `docker-compose.prod.yml`, пояснения в `.env.example`. Тесты: `market`, `contentMoscow` (перебор модулей: нет «Беларус/Борисов/республик», есть «Москв»), `DemoBanner`, дополнения `money`/`usePageMeta`/`AppRoutes`/`addressHints`.
- **TASK-261 (backend):** `seed.ParseSettingsOverrides` (JSON-объект по замороженному набору §2.10; типы/диапазоны; мусор/неизвестный ключ → ошибка до транзакции), `seed.Options` + `RunWithOptions` (`Run` — обёртка, существующие вызовы не тронуты), UPSERT оверрайдов после базовых настроек (`Stats.SettingsOverrides`), `cmd/seed` читает `SEED_SETTINGS_OVERRIDES`; `.env.example`/`ENVIRONMENT.md`. Тесты: 11 unit-кейсов + `TestSeedSettingsOverridesIntegration` (апсерт 6 ключей, остальные не тронуты, 9 ключей, идемпотентность, ручная правка не перетирается без переменной).
- **TASK-262 (scripts/data):** генератор `build-settlements.mjs` параметризован (`--bbox`, `--places`, `--ua`, `--out`, `--input`, `--help`; дефолты прежние; валидация bbox/places); сгенерирован `frontend/public/data/settlements-ru-moscow.json` — **2 373 НП, 99 районов, 111 002 байт** (bbox Москва+МО; есть «Москва», «Мытищи», «Химки», «Балашиха»); BY-справочник не пересоздавался. Тесты: параметры/дефолты, Overpass-запрос area/bbox, валидация реального файла и подсказок («Мыти»/«Химк»/«Балаших»).

### Проверки
- `make verify` — PASS (Go vet/test, включая новые integration; Vitest; сборка; docs/plan/security-check); `make e2e` — **21 passed** (без правок сценариев: дефолтный профиль = прежнее поведение); сборка с `VITE_DEMO_PROFILE=moscow` — OK (в статике баннер/noindex/«Москве и Московской области»).

### Статус
- **TASK-260…262: DONE 2026-09-20**; Этап 28 открыт — остаются TASK-263 (демо-выпуск + смоук + откат + fail2ban на демо) и TASK-264 (fail2ban на `proxsmax` + документация).

## 2026-09-20 — Сессия 57 (Этап 28: ПЛАНИРОВАНИЕ — демо-локализация «Москва» + fail2ban)

### План этапа (D-050, D-051)
- **Запрос владельца:** сайт на демо-стенде `https://45.144.179.134.sslip.io` временно ориентировать на рынок РФ/Москвы (деньги, телефоны, город, почта `.ru`, доставка по Москве/области вместо Беларуси) + баннер «тестовый сайт, не реальная продажа»; решение временное — откат обратно; прод не трогать. Отдельно: fail2ban «на постоянку» и вопрос о защите от SQL-инъекций.
- **D-050** — демо-профиль сборки `VITE_DEMO_PROFILE=moscow`: «₽» — только отображение (числа/D-003 не меняются), контакты/склад — настройки демо-БД (`SEED_SETTINGS_OVERRIDES`), тексты Москвы/МО в §7-модулях, справочник Москвы/МО (`VITE_SETTLEMENTS_URL`), баннер «Тестовый демонстрационный сайт» + `noindex`; откат = перевыпуск без профиля. Прод `proxsmax` не меняется.
- **D-051** — fail2ban (sshd-jail) на демо VPS и `proxsmax`, идемпотентный установщик; SQL-инъекции закрыты архитектурно (pgx-параметризация) — аудит-факт в SECURITY.md.
- **Таски (TODO):** TASK-260 (frontend-профиль), TASK-261 (seed-оверрайды), TASK-262 (датасет Москвы/МО), TASK-263 (демо-выпуск + fail2ban на демо + смоук и проверка отката), TASK-264 (fail2ban на проде + документация). Брифы — `docs/tasks/TASK-26*.md`; секция этапа — `DEVELOPMENT_PLAN.md` (Этап 28).
- Реализация — с новой сессии, по брифам (владелец обнулит контекст).

## 2026-09-20 — Сессия 56 (Этап 27, TASK-252: демо-выпуск, смоук 40/40; ЭТАП 27 ЗАКРЫТ)

### Демо-выпуск (D-048, D-049)
- Перед выпуском: `make verify` — PASS (Vitest **379 passed**, 53 файла), `make e2e` — **21 passed**.
- **Первый прогон — FAILED** на шаге `[11/11] cron-бэкап` (`crontab: command not found` на чистом Debian); дефект закрыт таском **TASK-253**, после чего выпуск перезапущен.
- **Второй прогон — успешно:** `deploy.sh` с чистого `master` `19ff4f0` (verify-stamp совпал, обходов guard-ов нет), все 11 шагов; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап демо `gabbro-20260919-222546.dump (40K)`; `VITE_YM_COUNTER_ID=112825339`; итоговое сообщение: «Аналитика (D-048): счётчик 112825339».

### Демо-смоук — 19/19 (оболочка) + 21/21 (node) = 40/40 PASS (`tmp/t252-demo-smoke.sh`, read-only)
- **HTTP/TLS:** HTTP → `308`; `/`, `/catalog`, `/cart`, `/admin`, `/api/health`, `/robots.txt` — `200`; сертификат **Let's Encrypt** (не самоподписанный), `https` без `-k` проходит.
- **Метрика:** ID `112825339` есть в собранной статике демо; браузер запрашивает `https://mc.yandex.ru/metrika/tag.js?id=112825339`; первый просмотр — beacon'ы (2), после клиентского перехода `/` → `/catalog` — дополнительный (**2 → 3**), т.е. SPA-переходы считаются раздельно, а не одной страницей.
- **Админка вне аналитики:** `/admin` — **0** запросов к `mc.yandex.ru`, `typeof window.ym === 'undefined'`.
- **Регрессии (read-only):** каталог — 4 карточки, корзина открывается, `POST /api/orders` не вызывался; демо-БД — seed (4 товара / 3 тарифа, `version=4 dirty=false`).
- **Прод `proxsmax` не затронут:** 3 контейнера работают, `/api/health` — ok, **аналитика выключена** (ID счётчика в статике прода отсутствует), 6 прод-заказов до/после смоука не изменились. Скриншоты — `tmp/t252-home.png`, `t252-catalog.png`, `t252-admin.png`.
- Осталось за владельцем: подтвердить запись **Вебвизора** в панели Метрики (внешняя проверка) и удалить временный стенд после показа.

### Статус
- **TASK-250…253: DONE 2026-09-20. ЭТАП 27 ЗАКРЫТ 2026-09-20** (TASK-252 потребовал второй попытки: дефект `cron` на чистом сервере → TASK-253; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).
- Публичный демо-стенд: **https://45.144.179.134.sslip.io** (админка — `/admin`, пароль на VPS `/root/gabbro-admin-password.txt`); прод остаётся на `https://192.168.100.170`.

## 2026-09-20 — Сессия 55 (Этап 27, TASK-253: cron на чистом сервере — дефект TASK-252)

### Дефект и исправление (D-049)
- **Найден первым прогоном TASK-252** на beget-VPS: в чистом Debian cloud-образе нет пакета `cron`, поэтому шаг `[11/11] cron-бэкап` падал на `crontab: command not found` и скрипт завершался с ошибкой **после уже поднятого стека**, не напечатав итог. На `proxsmax` cron был установлен изначально — поэтому при разработке TASK-251 дефект не проявлялся.
- **Исправление:** шаг подготовки сервера (`1/11`) идемпотентно обеспечивает `cron` (пакет + служба) рядом с Docker; шаг `11/11` при отсутствии `crontab` печатает громкое предупреждение, но не роняет деплой. Попутно исправлен баг вывода: `${YM_ID:+…}${YM_ID:-…}` давал «счётчик 112825339112825339» — заменено на явный `if`.
- **Проверка:** `bash -n`, `DEPLOY_DRY_RUN=1` (дефолты `proxsmax` не изменились), полный повторный деплой на демо-хост — все 11 шагов, задача `5 2 * * * /opt/gabbro/backup.sh` создана, первый бэкап `/opt/gabbro/backups/gabbro-20260919-222137.dump (40K)`, итоговое сообщение напечатано. Прод `proxsmax` не запускался и не менялся (для проверки с рабочей ветки использован `DEPLOY_ALLOW_BRANCH=1` — только демо-хост).
- **Документы:** `DEPLOY.md` — оговорка про cron и поведение шага бэкапа.
- Все шесть задач Этапа 27 спланированы/выполнены; остаётся TASK-252 (демо-выпуск на чистом `master` и смоук).

### Статус
- **TASK-253: DONE 2026-09-20**; Этап 27 открыт до завершения TASK-252 (перезапуск на чистом `master`).

## 2026-09-20 — Сессия 54 (Этап 27, TASK-251: deploy.sh под произвольный хост)

### Реализация (D-049; прод-поведение proxsmax не меняется)
- **`scripts/deploy/deploy.sh` параметризован:** `DEPLOY_HOST`, `DEPLOY_HOST_NAME` (сертификат, User-Agent, смоук), `DEPLOY_CERT_SAN_EXTRA` (доп. SAN, тип `IP`/`DNS` выбирается по имени), `DEPLOY_TLS_INSECURE` (`-k` для самоподписанного / без него для Let's Encrypt), `DEPLOY_SMOKE_URL`, `DEPLOY_NOMINATIM_UA`, `VITE_YM_COUNTER_ID` (build-arg, D-048), `DEPLOY_DRY_RUN`. Все дефолты — прежние значения `proxsmax`.
- **Установка Docker на чистом сервере (шаг 1/11):** идемпотентно — если `docker` есть, шаг пропускается вместе с `/etc/docker/daemon.json`; иначе ставится Docker CE + compose plugin официальным репозиторием Debian и log-ротация `10m×3`.
- **Смоук больше не роняет скрипт:** проверки вынесены в `smoke_get` (предупреждение вместо выхода по `set -e`) — раньше недоступный смоук-адрес не давал дойти до cron-бэкапа.
- **Build-arg счётчика:** `docker-compose.prod.yml` (`build.args`), `docker/Dockerfile.backend` (`ARG`/`ENV` ПОСЛЕ `COPY`, чтобы смена ID не инвалидировала `npm ci`), `.env.example` (пустое значение + пояснение, что в `.env` сервера переменная не нужна).
- **Документы:** `DEPLOY.md` — таблица переменных, команда демо-деплоя, раздел про Let's Encrypt на `<ip>.sslip.io`; `ENVIRONMENT.md` — раздел «Демо-стенд» (хост, SSH только по ключу, swap, ключ хостера, удаление стенда не затрагивает прод).
- **Проверки:** `bash -n` — OK; `DEPLOY_DRY_RUN=1` — дефолты совпадают с `proxsmax`, демо-параметры выводятся без действий; сборка с `VITE_YM_COUNTER_ID=112825339` — ID есть в статике образа, без переменной — нет.

### Статус
- **TASK-251: DONE 2026-09-20**; остаётся TASK-252 (демо-выпуск и смоук); Этап 27 открыт.

## 2026-09-20 — Сессия 53 (Этап 27, TASK-250: Яндекс.Метрика + Вебвизор)

### Реализация (D-048; контракты, backend и админка не менялись)
- **`shared/lib/metrica.ts` (новый):** счётчик Метрики с ID из окружения сборки (`VITE_YM_COUNTER_ID`, **пусто = аналитика выключена**), инициализация из `main.tsx` до первого рендера, загрузчик повторяет официальный сниппет (очередь вызовов до `tag.js`), опции — как в сниппете владельца (`webvisor:true`, `clickmap`, `trackLinks`, `accurateTrackBounce`, `ecommerce`).
- **SPA:** `trackPageView` вызывается на смену маршрута из `Layout.tsx` (он оборачивает только публичные маршруты — админка в `AppRoutes` идёт отдельной ветвой); повторный URL и первый просмотр (его уже учёл `init`) не дублируются — это же снимает двойной вызов эффектов в `StrictMode`.
- **Админка вне аналитики:** `/admin*` проверяется в модуле (`isAdminPath`/`isMetricaEnabled`) — скрипт не загружается, `hit` не отправляется.
- **ПДн в Вебвизоре:** поля форм проверены классами `ym-disable-keys ym-hide-content` — checkout (имя/телефон/e-mail/адрес/комментарий), отзыв (имя/телефон/текст), обратная связь (имя/телефон/e-mail/сообщение).
- **Тесты:** `metrica.test.ts` — **14** unit-тестов (пустой ID, тестовый режим, админка, дубли скрипта/URL, `init` с `webvisor:true`, hit с URL и title); e2e `metrica.spec.ts` — **2** теста с перехватом сети (публичная страница → `tag.js?id=<ID>` + hit при переходе; `/admin` → 0 запросов к `mc.yandex.ru`). Тестовый ID `99999999` передаётся стенду из `e2e/scripts/run-e2e.sh` — реальный счётчик в тестах не используется.
- **Проверки:** `make verify` — PASS (Vitest **379 passed**, 53 файла — было 365/52), `make e2e` — **21 passed** (было 19).
- **Документы:** `ARCHITECTURE.md` §4 (модуль аналитики), `TEST_PLAN.md`, `SECURITY.md` (новый раздел «Аналитика: Яндекс.Метрика + Вебвизор» — ограничения, остаточные риски, заметка про будущий CSP).

### Статус
- **TASK-250: DONE 2026-09-20**; TASK-251/252 остаются TODO (деплой-тулинг и демо-выпуск); Этап 27 открыт.

## 2026-09-20 — Сессия 52 (Этап 27: план — демо-стенд на внешнем VPS + Метрика/Вебвизор; стенд поднят)

### Запросы владельца (2026-09-20)
- Куплен публичный VPS на beget.com («Timely Eris», `45.144.179.134`) — «покрутить сайт пару дней и прибить, надо просто показать его».
- «И потом я хочу чтобы ты туда прикрутил яндекс метрику чтобы работал ВЕБВИЗОР» — ID счётчика **112825339**, `webvisor:true` в выданном сниппете.
- Уточнение владельца: счётчика не было, так как «он привязывается к домену, а домена пока нет» — проверено: Метрика не проверяет владение доменом, счётчик создан и выдан (112825339).

### План (D-048, D-049; Этап 27, TASK-250…252)
- **D-048** (аналитика): счётчик только на публичных страницах, `/admin` полностью вне счётчика (в Вебвизор не должны уходить заказы и ПДн покупателей); ID — **build-time** (`VITE_YM_COUNTER_ID`, пусто = аналитика выключена), runtime-настройка отклонена (не менять контракт `API.md`/`DATABASE.md` ради значения, меняющегося раз в жизни); SPA-hit на смену маршрута (иначе все страницы — одна); no-op в тестах; ПДн-поля вне записей Вебвизора; заметка про будущий CSP (`mc.yandex.ru`).
- **D-049** (демо-стенд): прод **не переезжает** — `proxsmax` работает как есть; внешний VPS — временная площадка со своими секретами и пустой БД; данные прода не переносятся; TLS — Let's Encrypt на бесплатном `<ip>.sslip.io`; `deploy.sh` параметризуется под произвольный хост.
- **Этап 27** в `TASKS.md`/`DEVELOPMENT_PLAN.md`, брифы `TASK-250` (frontend: Метрика/Вебвизор), `TASK-251` (`deploy.sh`: SAN/User-Agent/смоук-URL, установка Docker, build-arg), `TASK-252` (демо-выпуск и смоук). `TEST_PLAN.md`, `ARCHITECTURE.md` (режим Demo, модуль аналитики) обновлены до начала работ.

### Демо-стенд поднят вручную (2026-09-20, вне репозитория)
- VPS beget `45.144.179.134`: Debian 13, 1 vCPU / 966 MB (плюс swap 2 GB), 9.7 GB диск. Развёртывание выполнено скриптами в `tmp/` (gitignored) — в репозиторий ничего не коммитилось, `master` чистый.
- Установлены Docker CE `29.8.1` + Compose `v5.5.1` (как на `proxsmax`) с log-ротацией `10m×3`; ufw 22/80/443.
- Стек из 3 контейнеров: миграции `version=4 dirty=false`, seed (4 товара / 3 тарифа / 9 настроек / 1 админ); страницы `/`, `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/admin`, `/api/products`, `/api/health` — **200**; HTTP → **308**.
- TLS: Let's Encrypt на `45.144.179.134.sslip.io` (бесплатный DNS на IP, выпуск при остановленном nginx, HTTP-01) — браузер без предупреждений; самоподписанный остаётся запасным вариантом.
- Безопасность: SSH **только по ключу** (`id_ed25519_gabbro_demo`); вход по паролю отключён drop-in `10-gabbro-hardening.conf` с меньшим номером, чем cloud-init (в `sshd_config` побеждает первое значение); пароль root ротирован, новый — `/root/gabbro-demo-root-password.txt` (600). В `authorized_keys` остаётся ключ **`beget-access-key`** (доступ поддержки хостера) — оставлен сознательно для временного стенда, для сервера с реальными данными подлежит удалению.
- Прод `proxsmax` (192.168.100.170) не затронут: 3 контейнера живы, данные не менялись.

### Статус
- **TASK-250…252: TODO; Этап 27 открыт** (план зафиксирован, реализация — следующие сессии).

## 2026-09-19 — Сессия 51 (Этап 26, TASK-241: прод-выпуск, смоук 25/25; ЭТАП 26 ЗАКРЫТ)

### Прод-выпуск (D-047)
- Перед выпуском на master `5a258e8` (merge ветки `t240-photos`): `make verify` — PASS (verify-stamp совпал), `make e2e` — **19 passed**.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260919-235735.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 22/22 (node) + 3/3 (оболочка/БД) = 25/25 PASS (`tmp/t241-real-photos-smoke.sh`, read-only)
- **Главная:** блок «Фактура и применение» — 3 реальных фото `/images/gabbro-setts.jpg`, `gabbro-tiles.jpg`, `gabbro-paving.jpg`; каждый файл `200 image/jpeg`; SVG-заглушек нет. Скриншот — `tmp/t241-gallery-desktop.png`.
- **Каталог:** 4 карточки показывают фото-заглушку по типоразмеру (`tiles`/`setts`/`paving`/`setts`), общего `texture.svg` нет, каждый файл `200`; скриншот — `tmp/t241-catalog-desktop.png`.
- **Регрессии (read-only):** калькулятор 12,5 м² → `≈1 513 шт`; карта/«Рассчитать доставку» — доставка **101,76 BYN**, товары **1 622,50 BYN**, итог **1724,26 = 1622,50 + 101,76 BYN**, `POST /api/orders` не вызывался.
- **HTTP:** `/`, `/catalog`, `/cart`, `/checkout`, `/api/health` — 200; HTTP → 308.
- **Mobile 390px:** `/`, `/catalog` — overflow 0 px; скриншот галереи — `tmp/t241-gallery-mobile.png`.
- **Прод-данные:** 6 заказов владельца не изменились (смоук read-only, заказов не создаёт); миграций нет (`version=4 dirty=false`).

### Статус
- **TASK-240/241: DONE 2026-09-19. ЭТАП 26 ЗАКРЫТ 2026-09-19** (TASK-240/241 DONE; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).

## 2026-09-19 — Сессия 50 (Этап 26, TASK-240: реальные фото вместо SVG-заглушек)

### Реализация (D-047; контракты, backend, админка и вёрстка не менялись)
- **Ассеты:** подготовлены сжатые JPEG в `frontend/public/images/` — `gabbro-setts.jpg` (880×586, 206 КБ, фактура колотой брусчатки), `gabbro-tiles.jpg` (880×880, 193 КБ, плитка сверху), `gabbro-paving.jpg` (1000×433, 116 КБ, мощение). Источник — фото владельца; `Привер 3.jpg` и `пример4.jpg` — побайтовые дубликаты, в ассеты попал один файл.
- **`shared/content/home.ts`:** галерея «Фактура и применение» — 3 реальных фото (`gabbro-setts/tiles/paving.jpg`) с подписями; пункт «Облицовка фасада» (реального фото нет) убран.
- **`shared/content/productImages.ts` (новый):** фолбэк изображения карточки товара по `size_mm` (§7 — данные, не JSX): `80x80x50`→`tiles`, `80x80x80`→`setts`, `100x100x50`→`paving`, `100x100x100`→`setts`; неизвестный/пустой размер → `/images/texture.svg`.
- **`ProductCard.tsx`:** `src={image ? image.url : productImagePlaceholder(product.size_mm)}` — загруженное в админке фото (D-018) по-прежнему приоритетнее (§44).
- **Удалены неиспользуемые SVG** `object-paving.svg`/`object-facade.svg`; `texture.svg` остаётся последним фолбэком.
- **Тесты:** `productImages.test.ts` (3 теста: маппинг по размеру, фолбэк, JPEG-ассеты); e2e `public-pages.spec.ts::TASK-240/D-047` — на главной 3 `img` галереи и 4 карточки каталога с `src` `.jpg`, каждый файл — `200 image/jpeg`; SVG-заглушек в галерее нет.
- **Документы:** `ARCHITECTURE.md` §4 — модуль фото-заглушек; `TEST_PLAN.md` — новый unit/e2e.

### Проверки (WSL)
- lint (только прежние warning) / typecheck / Vitest — **365 passed** (52 файла; +3 новых) / build — ok.
- `make verify` — **PASS** (verify-stamp `f2478e1`); `make e2e` — **19 passed** (включая новый TASK-240).

### Статус
- **TASK-240: DONE 2026-09-19.** Этап 26 не закрыт: впереди TASK-241 (прод-выпуск и смоук).

## 2026-09-19 — Сессия 49 (планирование: Этап 26 — реальные фото вместо SVG-заглушек; D-047)

### Решение (запрос владельца, 2026-09-19)
- Владелец прислал фото `Downloads/Привер 3.jpg`, `пример4.jpg`, `Пример5.jpeg`, `пример6.jpg` (1 и 2 — дубликаты, фактически 3 снимка) и указание: «используй эти картинки вместо затычек, которые у нас сейчас указаны как брусчатка габбродиабаза».
- Проверено на проде: SVG-заглушки — блок «Фактура и применение» на главной (`texture.svg`, `object-paving.svg`, `object-facade.svg`) и фолбэк изображения карточки товара в каталоге (все 4 товара показывают `texture.svg`).
- **D-047:** фото — статические ассеты `frontend/public/images/*.jpg` (D-002), сжатые; галерея — 3 реальных фото (пункт «Облицовка фасада» удаляется — реального фото фасада нет); фолбэк каталога — по типоразмеру из нового `shared/content/productImages.ts` (§7), последний фолбэк — `texture.svg`; неиспользуемые SVG удаляются. §44: это seed-иллюстрации, фото из админки (D-018) приоритетнее.
- Границы: только публичный frontend. `API.md`/`DATABASE.md`, миграции, backend, админка, корзина/checkout/расчёты, CSS-вёрстка — не меняются.

### План этапа
- `docs/TASKS.md`: Этап 26 — TASK-240 (frontend), TASK-241 (прод-выпуск и смоук).
- Брифы по шаблону: `docs/tasks/TASK-240.md`, `docs/tasks/TASK-241.md`; `docs/DEVELOPMENT_PLAN.md` — секция Этапа 26 и критерий закрытия.
- Критерий закрытия: `make verify` и `make e2e` зелёные; на главной 3 реальных фото вместо SVG, каталог — фото-фолбэк по типоразмеру, файлы отвечают `200`; прод-смоук без регрессий; прод-заказы не изменились.

## 2026-09-19 — Сессия 48 (Этап 25, TASK-231: прод-выпуск, смоук 25/25; ЭТАП 25 ЗАКРЫТ)

### Прод-выпуск (D-046)
- Перед выпуском на master `cc8ffd4` (merge ветки `t230-area-only`): `make verify` — PASS (verify-stamp совпал; Vitest **362 passed**, 51 файл), `make e2e` — **18 passed**.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260919-232456.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 23/23 (node) + 2/2 (оболочка/БД) = 25/25 PASS (`tmp/t231-area-only-smoke.sh`, read-only)
- **Каталог:** «Количество на 1 м²» — `≈121 шт`; калькулятор 12,5 м² → `≈1 513 шт` / `1 537,5 кг` / **1 622,50 BYN = 12,5 × 129,80 BYN** (сверено с ценой карточки).
- **Корзина:** степпера/кнопок ± нет; meta `≈121 шт/м²`; справочное `≈1 513 шт`; смена площади на 10 м² → `≈1 210 шт`; сводка «Количество плитки» `≈1 210 шт`; store — только `{product_id, area_m2}`. Скриншоты — `tmp/t231-catalog-desktop.png`, `tmp/t231-cart-desktop.png`.
- **Регрессии (read-only):** карта/«Рассчитать доставку» — доставка **51,17 BYN**, товары **1 298,00 BYN**, итог **1 349,17 = 1 298,00 + 51,17 BYN**, `POST /api/orders` не вызывался; checkout без выбора — подсказка/ссылка, самовывоз — форма без карты.
- **HTTP/настройки:** `/`, `/catalog`, `/cart`, `/checkout`, `/delivery`, `/api/health` — 200; `GET /api/settings/public` — контакты непустые.
- **Mobile 390px:** `/catalog`, `/cart`, `/checkout` — overflow 0 px.
- **Прод-данные:** 6 заказов владельца не изменились (смоук read-only, заказов не создаёт); миграций нет (`version=4 dirty=false`).
- Первые прогоны падали из-за дефектов **смоук-скрипта** (обычный пробел вместо NBSP в «1 513»; гонка удаления `gabbro.delivery.v1` с React-эффектом корзины — checkout-проверки перенесены в чистый контекст; захардкоженная цена другого товара) — исправлено в `tmp/` (в git не входит), код продукта между прогонами не менялся; финальный прогон 23/23.

### Статус
- **TASK-231: DONE 2026-09-19. ЭТАП 25 ЗАКРЫТ 2026-09-19** (TASK-230/231 DONE; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).

## 2026-09-19 — Сессия 47 (Этап 25, TASK-230: м² — единица продажи, штуки — справочно ≈)

### Реализация (D-046; контракты, backend и логика расчёта не менялись)
- **`CartLine.tsx`**: степпер «±1 шт» и `areaForQuantity` удалены; единственное редактируемое поле — «Площадь, м²»; справочный блок «Количество (справочно): ≈N шт» пересчитывается от площади (`ceil`); meta — `≈121 шт/м²`; правая колонка — вес и сумма (от площади).
- **`ProductCard.tsx`**: «Количество на 1 м²» → `≈121 шт`; **`AreaCalculator.tsx`**: «Количество» → `≈N шт`; **`CartPage.tsx`**: сводка «Количество плитки» → `≈N шт`.
- **`index.css`**: стили `.cart-line__stepper`/`.cart-line__step` удалены; `.cart-line__qty` — справочный блок без кнопок; палитра/токены не менялись.
- **Тесты**: `CartLine` (нет кнопок ±/группы; `≈121 шт/м²`; `≈N шт` = `ceil`; ввод площади синхронизирует количество/store; `onRemove`), `CartPage` (сценарий степпера → «справочно от площади»; 13 м² → `≈1 573 шт`), `CatalogPage` (`≈121 шт`); e2e (нет кнопок ±, `≈` в каталоге/корзине).
- **Границы**: `shared/lib/calc.ts` (формулы и `areaForQuantity` сохранены), `cartStore` (`{product_id, area_m2}`), backend, `API.md`/`DATABASE.md`, checkout-сводка (quote), админка, полоса D-045 — не менялись.

### Проверки (WSL)
- lint/typecheck — PASS (lint — только прежние warning); Vitest — **362 passed** (51 файл; `CartLine` 6→5 тестов); build — ok.
- `make e2e` — **18 passed** (§39/самовывоз/админ/отзывы без регрессий; отсутствие степпера и `≈` подтверждены).
- `make verify` — PASS.

### Статус
- **TASK-230: DONE 2026-09-19.** Этап 25 не закрыт: впереди TASK-231 (прод-выпуск и смоук).

## 2026-09-19 — Сессия 46 (планирование: Этап 25 — м² — единица продажи, штуки — справочно ≈; D-046)

### Решение (запрос владельца, 2026-09-19; скриншот корзины)
- **D-046** — м² — единица ввода/продажи; штуки — справочная приблизительная величина `≈N шт` от метража; степпер «±1 шт» из строки корзины **удаляется** (UI-часть TASK-116 отменяется; D-009/D-013 без изменений); характеристика — `≈121 шт/м²`. Серверные расчёты/снапшоты (`order_items.quantity`, quote §5.4), `API.md`/`DATABASE.md`, админка, checkout-сводка не меняются; откат допустим.
- Основание — скриншот владельца: в корзине степпер «Количество, шт ±» рядом с «Площадь, м²» выглядит как продажа плиток поштучно; «мы продаём метры, а не отдельные плитки».

### Планирование этапа (по инструкции «Планирование этапа»)
- `TASKS.md`: Этап 25 — **TASK-230** (frontend: `CartLine` без степпера, `ProductCard`/`AreaCalculator`/сводка — `≈`, тесты/e2e) и **TASK-231** (прод-выпуск и смоук) — статус TODO.
- `DEVELOPMENT_PLAN.md`: объём, зависимость 231→230, измеримый критерий закрытия (нет степпера, штуки справочно от площади, `≈` в каталоге/корзине, расчёт/заказ без регрессий).
- Брифы `docs/tasks/TASK-230…231.md` — по шаблону; `docs/TEST_PLAN.md` — запланированные тесты.

### Статус
- Этап 25 спланирован; таски TODO. Следующий шаг — исполнение по брифам (TASK-230 → TASK-231).

## 2026-09-19 — Сессия 45 (Этап 24, TASK-221: прод-выпуск, смоук 48/48; ЭТАП 24 ЗАКРЫТ)

### Прод-выпуск (D-045)
- Перед выпуском на master `b7edb5f` (merge ветки `t220-fixed-band`): `make verify` — PASS (verify-stamp совпал; Vitest **363 passed**, 51 файл), `make e2e` — **18 passed**.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260919-095656.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 46/46 (node) + 2/2 (оболочка/БД) = 48/48 PASS (`tmp/t221-page-band-smoke.sh`, read-only)
- **Полоса:** `.page-hero` — только eyebrow-чип и `h1` (`.page-hero__lead` = 0) на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; высота — **121 px** у всех 7 страниц (spread 0 px, при повторных переходах maxDelta 0 px). Скриншоты — `tmp/t221-band-*.png`.
- **Lead:** `.page-lead` — первый элемент контента, вне полосы и ниже её, на всех 7 страницах (тексты — прежние §7).
- **Главная:** прежний `.hero`, `.page-hero` отсутствует; `/delivery` — без карты/расчёта, CTA → `/cart`.
- **Регрессии:** корзина — карта и «Рассчитать доставку» работают (доставка **101,76 BYN**, итог **1 724,26 = 1 622,50 + 101,76 BYN**), `POST /api/orders` не вызывался; checkout без выбора — подсказка/ссылка, самовывоз — форма без карты; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; `GET /api/settings/public` — контакты непустые.
- **Mobile 390px:** все 7 страниц — overflow 0 px.
- **Прод-данные:** 6 заказов владельца не изменились (смоук read-only, заказов не создаёт); миграций нет (`version=4 dirty=false`).

### Статус
- **TASK-221: DONE 2026-09-19. ЭТАП 24 ЗАКРЫТ 2026-09-19** (TASK-220/221 DONE; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).

## 2026-09-19 — Сессия 44 (Этап 24, TASK-220: фиксированная полоса внутренних страниц)

### Реализация (D-045; контракты, backend и логика не менялись)
- **`shared/ui/PageHero.tsx`**: `lead`-проп удалён — полоса содержит только eyebrow-чип и `h1` (D-045).
- **`shared/ui/PageLead.tsx`** (новый): подзаголовок — первым абзацем контента (`p.page-lead`), тексты по-прежнему из модулей данных §7 (`pageHero.ts`, `about.ts` — `intro`, `delivery.ts` — `lead`), без дублирования.
- **`index.css`**: `.page-hero__inner` — `min-height: 120px` + flex-центрирование (`padding-block: 0.5rem`), «заголовок — одна строка» (`.page-hero__title` без нижнего отступа); удалён `.page-hero__lead`; добавлен контентный `.page-lead` (приглушённый цвет, мера 68ch, отступ 1.25rem).
- **7 страниц** (`/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`): `PageHero` без lead, `PageLead` первым ребёнком контентного контейнера.
- **Тесты**: `PageHero` — полоса без lead (один `p` — чип, один `h1`); новый `PageLead`; страничные тесты — lead первым элементом контента и вне полосы (в т.ч. `aboutContent.intro`, `deliveryContent.lead`). E2E: D-045 — высота `.page-hero` одинакова на 7 страницах (коридор 116–124), заголовок одной строкой, lead ниже полосы, главная — прежний `.hero`; mobile-тест расширен до 7 страниц.
- **Границы**: главная (`/`), админка, 404/500, `DeliveryCalculator`/store, `API.md`/`DATABASE.md`, SEO и палитра D-024/D-025 не менялись.

### Проверки (WSL)
- lint/typecheck — PASS (lint — только прежние warning); Vitest — **363 passed** (51 файл: `PageHero` 2, `PageLead` 1); build — ok.
- `make e2e` — **18 passed**, в т.ч. новый тест D-045 (полоса фиксированной высоты, lead в контенте) и mobile-тест на 7 страниц; §39/самовывоз/админ/отзывы — без регрессий.
- Измерительный прогон (одноразовый spec, удалён): высота `.page-hero` — **121 px** (120 `min-height` + 1 px border) на всех 7 страницах при 1280 и 390 (расхождение 0 px).
- `make verify` — PASS (docs-check/plan-check/security-check, gofmt, `go test ./...`, lint/typecheck/Vitest 363/build, `docker compose config -q`).

### Статус
- **TASK-220: DONE 2026-09-19.** Этап 24 не закрыт: впереди TASK-221 (прод-выпуск и смоук).

## 2026-09-19 — Сессия 43 (планирование: Этап 24 — фиксированная полоса внутренних страниц; D-045)

### Решение (запрос владельца, 2026-09-18; IN-013)
- **D-045** — тёмная полоса внутренних страниц: **только eyebrow-чип и заголовок `h1`**; подзаголовок (lead) переносится **первым абзацем в контент**; высота полосы — **фиксированная** (в образце владельца `tmp/variant-band.html` — `height: 112px`), чтобы при переходах между страницами полоса не «скакала» (в Этапе 23 — 184–206 px и зависимость от страницы). Отступления от образца: `height` → `min-height` ~120 px, вертикальное центрирование, «заголовок — одна строка»; откат к виду D-044 допустим.
- **D-044 частично отменено** в части «lead в полосе»; формулировка D-044 («запрос владельца») поправлена — явного запроса владельца не было, владелец присылал только скриншоты.
- Объём — только frontend (`PageHero`, новый `PageLead`, `index.css`, 7 страниц, тексты lead — данные §7); главная, админка, 404/500, `DeliveryCalculator`, store, контракты и SEO — не меняются.

### Планирование этапа (по инструкции «Планирование этапа»)
- `TASKS.md`: Этап 24 — **TASK-220** (frontend: полоса без lead, `PageLead`, фиксированная высота, перенос lead в контент) и **TASK-221** (прод-выпуск и смоук) — статус TODO.
- `DEVELOPMENT_PLAN.md`: объём, зависимость 221→220, измеримый критерий закрытия (одинаковая высота полосы на 7 страницах, lead в контенте, mobile без горизонтального скролла, функциональные регрессии отсутствуют).
- Брифы `docs/tasks/TASK-220…221.md` — по шаблону; `docs/TEST_PLAN.md` — запланированные тесты.

### Статус
- Этап 24 спланирован; таски TODO. Следующий шаг — исполнение по брифам (TASK-220 → TASK-221).

## 2026-09-18 — Сессия 42 (Этап 23, TASK-211: прод-выпуск, смоук 32/32; ЭТАП 23 ЗАКРЫТ)

### Прод-выпуск (D-044)
- Перед выпуском на master `f092a6e`: `make verify` — PASS (verify-stamp совпал; Vitest **362 passed**, 50 файлов), `make e2e` — **18 passed**.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260918-235319.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 30/30 (node) + 2/2 (оболочка) = 32/32 PASS (`tmp/t211-page-hero-smoke.sh`, read-only)
- **Hero:** `.page-hero` + `h1` на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; главная — прежний `.hero` без `.page-hero`. Скриншоты — `tmp/t211-page-*.png`.
- **`/delivery`:** остаётся информационной (без карты/кнопки расчёта), CTA → `/cart`.
- **Регрессии:** корзина — карта и «Рассчитать доставку» работают (доставка **101,74 BYN**, итог **1 724,24 = 1 622,50 + 101,74 BYN**), `POST /api/orders` = 0; checkout без выбора — подсказка/ссылка, самовывоз — форма без карты; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200.
- **Mobile 390px:** все 7 страниц без горизонтального скролла (overflow 0 px) — подтверждено исправление давних переполнений `/about` (2px), `/contacts` (39px), `/reviews` (12px).
- **Прод-заказы:** 6 заказов владельца не изменились (смоук read-only, заказов не создаёт); миграций нет (`version=4 dirty=false`).
- Первый прогон node-смоука — 29/30 из-за дефекта смоук-скрипта (проверка главной без перехода на `/`) — исправлено, повторный прогон 30/30.

### Статус
- **TASK-211: DONE 2026-09-18. ЭТАП 23 ЗАКРЫТ 2026-09-18** (TASK-210/211 DONE; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).

## 2026-09-18 — Сессия 41 (Этап 23, TASK-210: «каменный» hero внутренних страниц)

### Реализация (D-044; контракты, backend и логика не менялись)
- **`shared/ui/PageHero.tsx`** (новый): компактный «каменный» hero (eyebrow-чип, `h1`, lead) — тот же визуальный язык, что у главной (D-024); тексты передаются страницами из модулей данных (§7).
- **`shared/content/pageHero.ts`** (новый): тексты hero каталога/отзывов/контактов/корзины/оформления — данные, не JSX; у `/about` и `/delivery` — существующие `about.ts`/`delivery.ts`.
- **`index.css`**: `.page-hero` в общих селекторах с `.hero` (шум/тёмный градиент/бронзовый чип/градиентный заголовок), компактные высота и размер заголовка. Попутно исправлены давние мобильные переполнения (§29): `.contacts-page__grid`/`.about-page__facts` сворачивались в каскаде раньше базовых правил и не действовали (`/about` 2px, `/contacts` 39px); native file-input растягивал форму отзыва (`min-width: 0` у `.checkout-form__field`, `max-width: 100%` для `input[type=file]` — `/reviews` 12px).
- **Страницы:** hero добавлен на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; главная, админка, 404/500, `DeliveryCalculator`, store и SEO-тексты не тронуты.

### Проверки (WSL)
- lint/typecheck/build — PASS; Vitest — **362 passed** (50 файлов: `PageHero` — 2 теста, hero-проверки в `CartPage`/`CheckoutPage`/страничных тестах).
- `make e2e` — **18 passed** (новый тест D-044: `.page-hero` + `h1` на 7 страницах, главная — `.hero`; mobile 375 — внутренние страницы без overflow; §39/самовывоз без регрессий).
- `make verify` — PASS.

### Статус
- **TASK-210: DONE 2026-09-18.** Этап 23 не закрыт: впереди TASK-211 (прод-выпуск и смоук).

## 2026-09-18 — Сессия 40 (планирование: Этап 23 — «каменный» hero внутренних страниц; D-044)

### Решение (владелец, 2026-09-18)
- **D-044** — единый «каменный» hero внутренних страниц: главная визуально выигрывает тёмной полосой D-024, внутренние страницы выглядят пустыми (светлый лист + голый `h1`). Компактный `shared/ui/PageHero` + `.page-hero` (тот же язык: шум, тёмный градиент, бронзовый акцент/чип/градиентный заголовок) на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`; тексты — данные (§7, `shared/content/pageHero.ts`). Главная, админка, 404/500, контракты и логика не меняются.

### Планирование этапа (по инструкции «Планирование этапа»)
- `TASKS.md`: Этап 23 — **TASK-210** (frontend: `PageHero` + применение на 7 страницах) и **TASK-211** (прод-выпуск и смоук) — статус TODO.
- `DEVELOPMENT_PLAN.md`: объём, зависимость 211→210, измеримый критерий закрытия (hero на страницах, mobile без горизонтального скролла, функциональные регрессии отсутствуют).
- Брифы `docs/tasks/TASK-210…211.md` — по шаблону; `docs/TEST_PLAN.md` — запланированные тесты.

### Статус
- Этап 23 спланирован; таски TODO. Следующий шаг — исполнение по брифам (TASK-210 → TASK-211).

## 2026-09-18 — Сессия 39 (Этап 22, TASK-202: прод-выпуск, смоук 46/46; ЭТАП 22 ЗАКРЫТ)

### Прод-выпуск (D-042/D-043)
- Перед выпуском на master `363d3cf`: `make verify` — PASS (verify-stamp совпал; Vitest **358 passed**, 49 файлов), `make e2e` — **16 passed**.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений (идемпотентен); бэкап `gabbro-20260918-231140.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 35/35 (node) + 11/11 (оболочка/БД) = 46/46 PASS (`tmp/t202-cart-delivery-smoke.sh`)
- **D-043:** `POST /api/delivery/quote` Борисов→Смолевичи (54.2279,28.505 → 54.03327,28.08744) — **39,87 км** (< 45; быстрейший был 52,24), `route_geometry` непустая (1652 символа).
- **Корзина:** способ получения (доставка/самовывоз), карта расчёта, клик по карте → точка Б и адрес; после «Рассчитать доставку» — серверная доставка **101,76 BYN** > 0, полный итог = товары + доставка (**1 724,26 = 1 622,50 + 101,76 BYN**), «Оформить заказ» заблокирована до расчёта и активна после, линия маршрута на карте.
- **Checkout:** без карты и кнопки расчёта; адрес (`7, улица Папанина, Борисов…`) и стоимость перенесены, стоимость перезапрошена у сервера и совпала с корзиной; форма с предзаполненным адресом; заказ создан — **201** `GBR-20260918-8RAXMK`; корзина и `gabbro.delivery.v1` очищены. В БД: `status=new`, `address` = адрес из корзины, `distance_km=1.17 > 0`, `delivery_total_minor=10176 > 0` (= расчёту корзины), метка `TASK-202 прод-смоук`.
- **Регрессии:** `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; «Доставка» — CTA → `/cart`, без карты; mobile 390px — корзина/checkout без горизонтального скролла (overflow 0 px).
- **Прод-заказы:** прежние 4 не изменились, создан ровно 1 смоук-заказ, удалён каскадом — состав вернулся к исходным 4. Миграций нет (`version=4 dirty=false`).
- Первый прогон node-смоука — 34/35: проверка `address` в ответе 201 (контракт §5.5 поле не отдаёт) — исправлена проверка смоука (`tmp/`, не в git); повторный прогон — 35/35, заказы обоих прогонов удалены.

### Статус
- **TASK-202: DONE 2026-09-18. ЭТАП 22 ЗАКРЫТ 2026-09-18** (TASK-200/201/202 DONE; `DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ»; незакрытых этапов нет).

## 2026-09-18 — Сессия 38 (Этап 22, TASK-201: OSRM — кратчайший маршрут среди альтернатив)

### Реализация (D-043; контракты `API.md`/`DATABASE.md` не менялись)
- **`backend/internal/platform/osrm/osrm.go`**: запрос `GET /route/v1/driving/...` теперь `alternatives=true` (остальное прежнее: `overview=full&geometries=polyline&steps=false`); ответ разбирается в именованный `osrmRoute`; выбирается **минимальный `distance`** среди валидных альтернатив (конечная неотрицательная дистанция, непустая после `TrimSpace` геометрия); нет валидных — `*platform.UnavailableError{osrm}` (502 без «ложной» цены, §15). Кэш хранит выбранный кратчайший маршрут; TTL/лимиты/профиль `driving` не менялись.
- **`backend/internal/platform/osrm/osrm_test.go`**: ожидаемый URI — `alternatives=true`; новые тесты: `TestRouteSelectsShortestAlternative` (длинная 52240,5 м — первой, короткая 10420,34 м — второй → выбраны короткая и её геометрия), `TestRouteSkipsInvalidAlternatives` (отрицательная дистанция / пустая / отсутствующая геометрия первой → выбрана вторая), `TestRouteAllAlternativesInvalid` (все невалидны → `UnavailableError{osrm}`); кэш-тест переведён на две альтернативы (кэшируется короткая, HTTP-вызов один); тесты одного маршрута, ошибок, TTL, таймаута и координат — без изменений.
- **`e2e/scripts/external-stubs.mjs`**: OSRM-заглушка отдаёт **две** альтернативы — длинную 52240 м (первой, геометрия с объездом) и короткую 10420 м (второй); §39 по-прежнему получает `10,42 км` и суммы `11563`/`3036563` — это доказывает выбор короткого маршрута.
- **Границы:** `API.md` §5.4, `DATABASE.md`, миграции, тарифы/weight-usecase, Nominatim, профиль OSRM, таймауты и TTL кэша не менялись.

### Проверки (WSL)
- `gofmt -l internal/platform/osrm` — чисто; `go vet ./... && go test ./...` — PASS (все пакеты ok; `platform/osrm` — 0.374s с новыми тестами; интеграционные на живой БД).
- `make verify` — PASS: docs-check/plan-check/security-check, gofmt, `go test ./...`, frontend lint/typecheck, Vitest **358 passed** (49 файлов), vite build, `docker compose config -q`.
- `make e2e` — **16 passed**: §39 (корзина с расчётом → `10,42 км` → checkout → заказ, суммы в БД `3025000/11563/3036563`), линия `.delivery-map__route`, ошибка внешнего API, самовывоз, mobile, admin/reviews — без регрессий.

### Статус
- **TASK-201: DONE 2026-09-18.** Этап 22 не закрыт: впереди TASK-202 (прод-выпуск и смоук; закрытие этапа).

## 2026-09-18 — Сессия 37 (Этап 22, TASK-200: расчёт доставки в корзине, checkout без карты)

### Реализация (D-042, D-043 не затронут; контракты `API.md`/`DATABASE.md` и бэкенд не менялись)
- **`shared/lib/deliveryStore.ts`** (новый): localStorage `gabbro.delivery.v1` хранит **только** `{method, destination, address}` (доставка — после успешного серверного расчёта; самовывоз — `{method: 'pickup'}`); отбраковка мусора и невалидных координат (NaN/∞/вне диапазона), синхронизация вкладок через `storage`, хук `useDeliverySelection`; **цены/тарифы/расстояния не сохраняются** (§40, D-004).
- **`pages/CartPage.tsx`**: способ получения «Доставка»/«Самовывоз» (D-030) + `DeliveryCalculator` (без изменений логики) + полный итог (товары с НДС + доставка = итого); «Оформить заказ» для доставки заблокирована до успешного `POST /api/delivery/quote` и активна после, для самовывоза — сразу (доставка 0 BYN, адрес склада из `GET /api/settings/public` §5.9 с seed-fallback D-005); изменение площади/состава и смена способа сбрасывают расчёт и store; очистка корзины очищает store. Калькулятор монтируется с `key` по составу корзины — после изменения состава точка/расчёт запрашиваются заново.
- **`pages/CheckoutPage.tsx`**: «короткая форма» — без карты и калькулятора; сводка перенесённой доставки (адрес, расстояние, стоимость, «Изменить» → `/cart`) + `CheckoutForm` (как есть); суммы перезапрашиваются у сервера (`fetchDeliveryQuote`) по сохранённой точке — подмена localStorage не даёт заказ по «клиентской» цене; прямой заход без выбора → подсказка + ссылка в корзину без формы; самовывоз — адрес склада и доставка 0; успешный заказ очищает корзину и store; ошибка перезапроса — сообщение без цены.
- **`pages/DeliveryPage.tsx`**: CTA «Оформить заказ» → `/cart` (D-042 п. 4); страница остаётся информационной (тексты/SEO/меню не менялись). Стили корзины/checkout (`.cart-summary__total-row`, `.checkout-delivery`, `.button:disabled`) — `index.css`, без изменения темы.
- **Границы:** `frontend/src/features/delivery/**`, `CheckoutForm` и бэкенд не изменялись; `API.md`/`DATABASE.md` те же.

### Проверки (WSL)
- `npm run lint && npm run typecheck && npm test -- --run && npm run build` — PASS; Vitest **358 passed** (49 файлов; в т.ч. `deliveryStore` — 10 тестов, `CartPage`/`CheckoutPage` переписаны под D-042).
- `make e2e` — **16 passed**: §39 (каталог → корзина с расчётом → checkout без карты → заказ; суммы в БД 3025000/11563/3036563, адрес перенесён в форму), клик по карте и ошибка внешнего API — в корзине, самовывоз, `/delivery` CTA → `/cart`, mobile — корзина/checkout без горизонтального скролла, admin/reviews без регрессий.
- `make verify` — PASS (см. ниже статус).

### Статус
- **TASK-200: DONE 2026-09-18.** Этап 22 не закрыт: впереди TASK-201 (OSRM — кратчайший маршрут) и TASK-202 (прод-выпуск и смоук; закрытие этапа).

## 2026-09-18 — Сессия 36 (планирование: Этап 22 — корзина: расчёт доставки + кратчайший маршрут; D-042, D-043)

### Решения (владелец, 2026-09-18)
- **D-042** — расчёт доставки — **в корзине**; `/checkout` — короткая форма подтверждения (**вариант 2**): в корзине способ получения (доставка/самовывоз) + `DeliveryCalculator` + полный итог; выбор `{method, destination, address}` переносится в checkout (localStorage `gabbro.delivery.v1`, **без цен** — суммы перезапрашиваются у сервера); `/checkout` без карты/калькулятора (сводка + контакты + `POST /api/orders`); прямой заход без выбора → подсказка/корзина; CTA «Доставка» → корзина. Отменяет часть D-041 («расчёт только в checkout», «ссылка корзины убирается»); страница `/delivery` остаётся информационной.
- **D-043** — OSRM: **кратчайший маршрут** — `alternatives=true`, выбор минимального `distance` среди валидных (цена = `база + км × ставка`). Пример Борисов→Смолевичи: 39,87 км вместо 52,24 (быстрейший). Контракт §5.4 и кэш не меняются.

### Планирование этапа (по инструкции «Планирование этапа»)
- `TASKS.md`: Этап 22 — **TASK-200** (корзина: расчёт + перенос выбора в checkout; frontend), **TASK-201** (OSRM: кратчайший маршрут; backend), **TASK-202** (прод-выпуск и смоук; закрытие этапа) — статус TODO; зависимости 200/201 независимы, 202 — после обих.
- `DEVELOPMENT_PLAN.md`: объём этапа, зависимости и измеримый критерий закрытия (verify/e2e/прод-смоук: корзина считает и переносит расчёт, checkout без карты, маршрут Борисов→Смолевичи < 45 км).
- Брифы `docs/tasks/TASK-200…202.md` — по шаблону (все секции); `docs/TEST_PLAN.md` — запланированные тесты; `docs/ARCHITECTURE.md` — обновлены разделы cart/delivery/checkout и таблица решений.
- `make plan-check` / `make docs-check` / `make verify` — см. отчёт сессии.

### Статус
- Этап 22 спланирован; таски TODO. Следующий шаг — исполнение по брифам (TASK-200 в чистой сессии; можно TASK-201 параллельно), затем TASK-202.

## 2026-09-18 — Сессия 35 (Этап 20, TASK-191: прод-выпуск, смоук 28/28; ЭТАП 20 ЗАКРЫТ)

### Прод-выпуск (D-041)
- Перед выпуском на master `fb667a1`: `make verify` — PASS (verify-stamp совпал), `make e2e` — 16 passed.
- `scripts/deploy/deploy.sh` с чистого `master`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений (идемпотентен); бэкап `gabbro-20260918-212912.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.

### Прод-смоук — 28/28 PASS (`tmp/t191-delivery-page-smoke.sh`)
- `/delivery` (desktop): 200, заголовок «Доставка», «доставка собственным транспортом», классы §14 («До 1,5 т» / «До 5 т» / «До 20 т»), зависимость стоимости от объёма/веса и расстояния, расчёт при оформлении заказа, самовывоз D-030; контакты и склад из `GET /api/settings/public` (телефон `+375 (29) 555-45-55`, адрес склада — из настроек); нет карты (`.delivery-map`), кнопки «Рассчитать доставку» и блока «Состав заказа»; CTA → `/catalog` и `/checkout`.
- `/cart` с позицией (localStorage): карты/калькулятора нет, ссылки «Рассчитать доставку» → `/delivery` нет, «Оформить заказ» → `/checkout`.
- `/checkout`: клик по карте → «Рассчитать доставку» → серверная стоимость **1 745,03 BYN**; `POST /api/orders` не вызывался (заказы не создаём).
- Регрессии: `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; mobile 390px — горизонтального скролла нет (0px), карты нет.
- Прод-заказы (3) до/после смоука не изменились; миграции прод-схемы `version=4 dirty=false` (миграций не добавлялось).

### Закрытие Этапа 20
- TASK-190/191 DONE; критерий закрытия `DEVELOPMENT_PLAN.md` выполнен; отчёты брифов заполнены; `docs/TEST_PLAN.md` — итог смоука; `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ 2026-09-18»; финальный `make verify` — PASS.
- Следствие для владельца: страница «Доставка» — информационный раздел (собственный транспорт, тарифные классы, самовывоз, контакты), расчёт доставки — только при оформлении заказа (checkout); в корзине расчёта больше нет.

### Статус
- **TASK-191: DONE; Этап 20: ✅ ЗАКРЫТ 2026-09-18.** Незакрытых этапов нет (все таски DONE).

## 2026-09-18 — Сессия 34 (Этап 20, TASK-190: страница «Доставка» — информационный контент)

### Реализация (D-041; уточнение владельца 2026-09-18 — расчёт только в checkout)
- `shared/content/delivery.ts` (новый) — контент-данные страницы (§7): собственный транспорт, зависимость стоимости от объёма/веса заказа и расстояния, классы транспорта §14 («До 1,5 т / До 5 т / До 20 т», формула «база + км × ставка»), серверный расчёт при оформлении заказа, самовывоз со склада в Борисове (D-030), контакты.
- `DeliveryPage` — информационный раздел: тексты из данных, контакты и адрес склада из `GET /api/settings/public` (§5.9) с seed-fallback (D-005), CTA «Перейти в каталог» → `/catalog` и «Оформить заказ» → `/checkout`; карты, калькулятора и блока «Состав заказа» нет. `SEOTexts.delivery` обновлён под информационную страницу; стили `.delivery-page__*` в `index.css`.
- `CartPage` — удалена ссылка «Рассчитать доставку» → `/delivery`; расчёт доставки — только в оформлении заказа (существующий `DeliveryCalculator` в checkout не изменялся).

### Проверки
- Frontend: `npm run lint` / `typecheck` / `build` — PASS; Vitest — **340 passed** (48 файлов; `DeliveryPage` переписана — 5 тестов: блоки, настройки/fallback, отсутствие карты/калькулятора/«Состава заказа», CTA/SEO; `CartPage` +1: нет расчёта и ссылки на `/delivery`, «Оформить заказ» → `/checkout`; `AppRoutes` +1: маршрут `/delivery`).
- `make verify` — **PASS** (verify-stamp `5206b50`); `make e2e` — **16 passed** (новый тест `/delivery`: контент, контакты из настроек, нет карты/кнопки расчёта/«Состава заказа», CTA, мобильный viewport без overflow; корзина без расчёта ведёт в checkout; §39 и самовывоз зелёные).

### Статус
- **TASK-190: DONE 2026-09-18.** Следующий — TASK-191 (прод-выпуск и смоук).

## 2026-09-18 — Сессия 33 (планирование: Этап 20 — страница «Доставка», D-041)

### Решение D-041 (запрос владельца 2026-09-17, IN-005; уточнение владельца 2026-09-18: «расчёт достаточно иметь только в оформлении заказа»)
- Страница «Доставка» **остаётся** и становится **информационной** (без карты/калькулятора и блока «Состав заказа»): «доставка собственным транспортом», классы транспорта §14 (`база + км × ставка`), зависимость стоимости от объёма/веса заказа и расстояния, серверный расчёт, самовывоз (D-030), контакты/адрес склада из `GET /api/settings/public` (§5.9) + seed-fallback.
- Расчёт доставки — **только в оформлении заказа** (`/checkout`, существующий `DeliveryCalculator`, как сейчас); новый механизм не создаётся; калькулятор в корзину не добавляется; ссылка корзины «Рассчитать доставку» → `/delivery` убирается (остаётся «Оформить заказ»). Тексты — данные `shared/content/delivery.ts`; SEO обновляется; пункт меню сохраняется.
- Границы: `API.md`/`DATABASE.md` и D-033/D-034/D-035/D-036 не меняются; расчёт в корзине — не делаем (уточнение 2026-09-18).

### Планирование этапа (по инструкции «Планирование этапа»)
- `TASKS.md`: Этап 20 — **TASK-190** (информационный контент страницы; расчёт — в оформлении заказа: страница, контент-модуль, SEO, стили, удаление ссылки из корзины, unit-тесты, e2e) и **TASK-191** (прод-выпуск и смоук) — статус TODO; зависимости 190 → 191.
- `DEVELOPMENT_PLAN.md`: объём этапа, зависимости и измеримый критерий закрытия (verify/e2e/прод-смоук: расчёт только на checkout).
- Брифы `docs/tasks/TASK-190.md`, `docs/tasks/TASK-191.md` — по шаблону (все секции); `docs/TEST_PLAN.md` — запланированные тесты (Vitest/e2e/прод-смоук); `docs/ARCHITECTURE.md` — индекс D-041 и описание фичи delivery; `docs/DECISIONS.md` — D-041 + индекс.
- `make plan-check` / `make docs-check` / `make verify` — см. отчёт сессии.

### Статус
- Этап 20 спланирован с учётом уточнения владельца (2026-09-18): расчёт — только в оформлении заказа. Таски TODO. Следующий шаг — TASK-190.

## 2026-09-18 — Сессия 32 (Этап 19, TASK-182: прод-выпуск и смоук; ЭТАП 19 ЗАКРЫТ)

### Прод-выпуск и смоук (D-040)
- Перед выпуском: `make verify` PASS, `make e2e` — 15 passed (master `008e7fb`).
- `deploy.sh` — verify-stamp `008e7fb`: prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений (идемпотентен); бэкап `gabbro-20260918-202351.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.
- **Прод-смоук `tmp/t182-restore-smoke.sh` — 12/12 PASS**
  (`tmp/t182-restore-smoke.mjs` + diff заказов до/после): не-отменённый реальный заказ (241422) → 400 `not_cancelled` без записи; тестовые заказы (241426/241427, комментарий «TASK-182 прод-смоук»): отмена → БД `cancelled_from='new'` и §6.13 отдаёт `new`; restore → 200 `{status:new, cancelled_from:null}` и БД очищена; старый отменённый (`cancelled_from=NULL`) → restore в `new`; окно (сдвиг `updated_at` на 31 день, триггер отключался на время UPDATE) → 400 `restore_window_expired` без изменения статуса; `completed` → restore 400 `not_cancelled`; несуществующий заказ → 404. Существующие 3 прод-заказа не изменились; тестовые заказы удалены (после смоука в БД снова 3 заказа).

### Закрытие Этапа 19
- Все три таска DONE; критерий закрытия `DEVELOPMENT_PLAN.md` выполнен; отчёты TASK-180…182 заполнены; `docs/TEST_PLAN.md` — итог смоука; финальный `make verify` — PASS.
- Следствие для владельца: отменённый заказ можно вернуть на прежнюю стадию (только админ, окно 30 дней от отмены) кнопкой «Вернуть заказ» в карточке заказа; `completed` терминален; старые отменённые заказы без запомненной стадии возвращаются в «Новый».

### Статус
- **TASK-182: DONE; Этап 19: ✅ ЗАКРЫТ 2026-09-18.** Следующий по реестру — Этап 20 (страница «Доставка», планирование перед стартом).

## 2026-09-18 — Сессия 31 (Этап 19, TASK-181: админка — кнопка возврата, тесты, e2e)

### Реализация (D-040)
- `features/admin/types.ts`: `AdminOrder.cancelled_from: OrderStatus | null`.
- `features/admin/api.ts`: `restoreOrder(id)` → `POST /api/admin/orders/{id}/restore` (§6.14.1) через `shared/api/client`.
- `features/admin/lib/form.ts`: `RESTORE_WINDOW_DAYS=30`, `restoreDeadline` (updated_at + 30 дней, битая дата → null), `canRestoreOrder` (только cancelled в окне; UX-проверка, источник истины — сервер).
- `AdminOrderDetailPage`: кнопка «Вернуть заказ» для cancelled в пределах окна (disabled во время запроса), обновление `status`/`cancelled_from`/`updated_at` и notice «Заказ возвращён в статус «…»»; вне окна — «Срок возврата (30 дней) истёк»; для `completed` — прежний терминальный текст без кнопки; ошибка 400 — сообщение, состояние не меняется. `ORDER_TRANSITIONS` не тронут.

### Проверки
- `npm run typecheck` / `npm run lint` — PASS; Vitest — новые тесты (форма окна/границы/битая дата, restoreOrder с ошибками 400/404, страница: кнопка/подсказка/терминальный/ошибка); `npm run build` — PASS.
- `make verify` — PASS.
- `make e2e` — **15 passed** (новые: отмена → `cancelled_from='new'` в БД → возврат → `status='new'`, `cancelled_from=NULL`; `completed` — кнопки нет).

### Статус
- **TASK-181: DONE 2026-09-18.** Следующий — TASK-182 (прод-выпуск и смоук).

## 2026-09-18 — Сессия 30 (Этап 19, TASK-180: backend — `cancelled_from`, миграция `000004`, restore)

### Реализация (D-040)
- **Миграция `000004_order_cancelled_from`** (up/down): `orders.cancelled_from VARCHAR(20) NULL CHECK IN ('new','confirmed','in_progress')`; down удаляет колонку.
- **Домен:** `OrderRestoreWindowDays = 30`, `CanRestoreFrom` (только new/confirmed/in_progress), `Order.RestoreTarget(now)` (цель — `cancelled_from`, NULL → `new`; не `cancelled`/окно истекло → ok=false; границы включительно: ровно 30 дней — можно, 30 дней + 1 с — нельзя); `Order.CancelledFrom *OrderStatus`.
- **Usecase:** `AdminOrderUsecase.Restore(ctx, id, now)` — только из `cancelled`; не `cancelled` → `400 VALIDATION_ERROR {"reason":"not_cancelled"}`, окно истекло → `{"reason":"restore_window_expired"}` (без записи); успех — целевой статус, `cancelled_from` очищен, новый `updated_at`. `UpdateStatus(cancelled)` заполняет `cancelled_from` прежним статусом.
- **Postgres:** `UpdateStatus` запоминает прежнюю стадию при отмене; `Restore` очищает `cancelled_from` (WHERE `status='cancelled'` — защита от гонки); `GetByID` читает колонку.
- **HTTP:** `GET /api/admin/orders/{id}` (§6.13) — поле `cancelled_from` (`null`/строка); новый `POST /api/admin/orders/{id}/restore` (§6.14.1) → `200 {id,status,cancelled_from:null,updated_at}`; ошибки — единый формат §26.
- **Контракты:** `API.md` §6.13/§6.14/§6.14.1/§7; `DATABASE.md` §2.5/§6/§7.

### Проверки
- `go test -count=1 ./...` — PASS (domain/usecase/httpapi/postgres: `RestoreTarget`, `Restore`, миграция `000004` up/down/up и CHECK, отмена→восстановление, старый отменённый → `new`, окно по `updated_at`).
- `make migrate-up/down/up` — `version=4/3/4 dirty=false`.
- `make verify` — PASS (см. отчёт ниже).

### Отклонение в границах таска (зафиксировано)
- `backend/internal/postgres/product_test.go` (тест миграции `000003`) использовал относительный `MigrateSteps(-1)`; после `000004` шаг стал откатывать не ту миграцию. Заменено на версионный `testhelper.MigrateTo(t, 2/3)` (добавлен в `testhelper/postgres.go`) — тест перестал зависеть от числа последующих миграций.
- Бриф указывает `DATABASE.md §2.4`; в актуальном файле таблица orders — `§2.5` — обновлена она (в §2.4 находятся product_images).

### Статус
- **TASK-180: DONE 2026-09-18.** Следующий — TASK-181 (админка: кнопка возврата, тесты, e2e).

## 2026-09-18 — Сессия 29 (Этап 19: планирование — D-040, брифы TASK-180…182)

### Решение (D-040, владелец 2026-09-18)
- Отменённый заказ можно вернуть на **прежнюю стадию**; возврат — **только админ**; окно — **30 дней**; `completed` остаётся терминальным; старые отменённые без запомненной стадии → `new`; журнал статусов не добавляется.
- Модель: `orders.cancelled_from` (nullable, миграция `000004`), заполняется при отмене, очищается при возврате; возврат — отдельным действием `POST /api/admin/orders/{id}/restore` (обычные переходы §7 не меняются).
- Отзывы: решение «телефон всегда обязателен» **уже реализовано** (Этап 8: `reviews.phone NOT NULL`, `ValidateReviewInput`, поле «Телефон *») — код не меняется.

### Планирование (без изменения кода/контрактов)
- `docs/DECISIONS.md`: индекс + блок D-040.
- `docs/TASKS.md`: Этап 19 — таблица TASK-180/181/182 (TODO), брифы; телефон в отзыве отмечен как выполненный.
- `docs/DEVELOPMENT_PLAN.md`: состав Этапа 19 и измеримый критерий закрытия (миграция `000004` up/down, отмена→возврат, окно 30 дней, `completed` нельзя, `make verify`/`make e2e`, прод-смоук).
- `docs/tasks/TASK-180.md` (backend), `TASK-181.md` (админка + e2e), `TASK-182.md` (прод-выпуск и смоук) — по шаблону §51.
- `docs/TEST_PLAN.md`: раздел «Этап 19» (план проверок).
- Проверки: `make plan-check`, `make docs-check`, `make verify` (WSL) — см. отчёт сессии.

## 2026-09-18 — Сессия 28 (Этап 18, TASK-172: админка НДС + прод-выпуск; ЭТАП 18 ЗАКРЫТ)

### Реализация (D-039)
- `shared/lib/money.ts`: `grossFromNetMinor(net, percent)` — та же целочисленная half-up формула, что `Money.WithVATPercent`; Vitest — 2200→2420, 2500→2750, 2600→2860, 0/100 %, 5→6, 4→4.
- Админ-типы/форма: `ProductInput` без `price_byn_vat_minor`, `AdminSettings` + `vat_rate_percent`; `ProductFormValues` без `vat`; `settingsFormToPatch` валидирует ставку как целое 0…100 (пусто/дробное/вне диапазона → ошибка, PATCH не уходит).
- `AdminProductEditPage`: «Цена за м² без НДС, BYN *» + read-only «Цена с НДС (N %)» с живым расчётом (99,90 → 109,89; пусто/ошибка/нет настроек → «—»); сохранение без поля с НДС.
- `AdminProductsPage`: колонки «Цена без НДС» и «Цена с НДС» (обе — из DTO). `AdminSettingsPage`: «Ставка НДС, %» с подсказкой о пересчёте цен каталога.
- E2E `admin.spec.ts`: новая метка поля, живая цена «109,89 BYN» при вводе 99,90, публичный каталог отдаёт `price_byn_vat_minor=10989`.

### Проверки
- `npm run typecheck` / `npm run lint` — PASS; `npm test -- --run` — **326 passed** (48 файлов; новые — `grossFromNetMinor`, живой расчёт, ставка в настройках, колонки списка).
- `make verify` — PASS; `make e2e` — **13 passed**.

### Прод-выпуск и смоук (2026-09-18)
- `deploy.sh` — verify-stamp `cbcff1e`: prod-образ собран/перенесён, backend пересоздан; миграции `version=3 dirty=false`; seed добавил `settings.vat_rate_percent=10`; health/HTTP→308/страницы — OK; бэкап `gabbro-20260918-164611.dump`.
- **Прод-смоук `tmp/t172-vat-smoke.sh` — 16/16 PASS** (каталог «Цена за 1 м² с НДС» = net владельца 118,00 → 129,80 BYN, цена без НДС не выводится; админка: ввод без НДС + живая цена (10 %), живой пересчёт при вводе; смена ставки 10→20→10 пересчитала цену каталога 129,80→141,60→129,80; заказ `GBR-20260918-8VAGFS`: products 12980 + доставка 6702 = 19682, `order_items.unit_price_minor/line_total_minor=12980`; старые заказы (4) не изменились; тестовые заказы удалены). Формулы проверены на фактических ценах владельца (не seed) — обновления не потребовалось.

### Закрытие Этапа 18
- Все три таска DONE, критерий закрытия `DEVELOPMENT_PLAN.md` выполнен; TASK-170…172 отчёты заполнены; `make verify` и `make e2e` зелёные.

### Статус
- **TASK-172: DONE; Этап 18: ✅ ЗАКРЫТ 2026-09-18.** Следующие — этапы 19–20 (планирование перед стартом).

## 2026-09-18 — Сессия 27 (Этап 18, TASK-171: публичный сайт — цена с НДС)

### Реализация (D-039)
- `shared/api/types.ts`: `Product.price_byn_vat_minor` — `number` (вычисляется сервером, не `null`).
- `shared/lib/calc.ts`: вход превью — `priceBynVatMinor` (цена единицы с НДС); `calcLineTotalMinor(area, unitPriceMinor)`.
- Каталог: карточка — «Цена за 1 м² с НДС» = `price_byn_vat_minor` (цена без НДС не выводится); калькулятор — «Стоимость с НДС» (12,5 м² → 30 250,00 BYN); lead каталога — «Цены указаны за 1 м² с НДС».
- Корзина: строка («… за м² с НДС»), `summary.ts` и `CartPage` — «Стоимость товаров (с НДС)»; checkout — серверный quote и самовывоз (превью) с пометкой «с НДС»; экран успеха — «Стоимость товаров (с НДС)».
- SEO: `priceRange: '2420–2860 BYN'` (seed-цены с НДС при ставке 10 %).
- E2E `main-scenario.spec.ts`: каталог — «2 420,00 BYN» + подпись, итог оформления — «30 365,63 BYN».

### Проверки
- `npm run typecheck` / `npm run lint` (только прежние warning'и) — PASS.
- `npm test -- --run` — **318 passed** (48 файлов; новый тест CartLine: цена с НДС и превью 30 250,00 BYN).
- `make verify` — PASS; `make e2e` — **13 passed**.

### Отклонение в границах таска (зафиксировано)
- Смена типа `Product.price_byn_vat_minor: number` потребовала поправить только значения-фикстуры 5 тестов вне allowed-списка (`DeliveryPage.test.tsx`, `AdminProductEditPage.test.tsx`, `AdminProductsPage.test.tsx`, `admin/lib/form.test.ts` — из-за `AdminProduct extends Product` и общего `summarizeCart`): `null` в фикстурах стал ошибкой typecheck. Админ-функциональность не менялась — ею занимается TASK-172.

### Статус
- **TASK-171: DONE 2026-09-18.** Следующий — TASK-172 (админка: ввод без НДС, живая цена с НДС, ставка в настройках, прод-выпуск и смоук).

## 2026-09-18 — Сессия 26 (Этап 18, TASK-170: НДС-модель backend — исполнение)

### Реализация (D-039)
- **Domain:** `Money.WithVATPercent` (half-up `× (100 + p) / 100`), `Product.WithVATRate`; `Product.PriceBYNVATMinor` — вычисляемое `int64` (не хранится); из `ProductInput`/`ProductPatch` убрано ручное поле цены с НДС; настройка `vat_rate_percent` (целое 0…100) в `domain.Settings`, патче и валидации (строка/дробное/вне диапазона → 400); `CalcCartLine(item, product, vatRate)` считает `unit_price_minor`/`line_total_minor` по цене с НДС.
- **Usecase:** новый `VATRateProvider` (`usecase/settings.go`), реализован `AdminSettingsUsecase`; `CartUsecase`, `ProductUsecase`, `AdminProductUsecase` берут ставку из провайдера; `DeliveryUsecase`/`OrderUsecase` получают цену с НДС через `CartUsecase` (их код не менялся).
- **HTTP/БД:** `price_byn_vat_minor` в ответах §5.2/§5.3/§6.5–6.8 — число (не `null`), в admin POST/PATCH не принимается; `GET/PATCH /api/admin/settings` — 9 ключей; из SQL/seed удалена колонка; миграция `000003_drop_products_vat` (up/down), seed `vat_rate_percent = 10`.
- **Контракты:** `API.md` §4/§5.2/§5.4/§5.5/§6.6/§6.8/§6.13/§6.22/§6.23/§9; `DATABASE.md` §2.3/§2.6/§2.10/§4/§5.1/§6/§7; `ARCHITECTURE.md` §6/§12; `TEST_PLAN.md`; e2e-суммы 3025000/11563/3036563, unit 242000, отображаемый итог 30 365,63 BYN; старые заказы не пересчитываются (снапшоты).

### Проверки
- `go test -count=1 ./...` — PASS (unit + postgres-интеграция: миграция `000003` up/down, seed `vat_rate_percent=10`, смена ставки 10→20 меняет суммы; товары без удалённой колонки).
- `make migrate-up/down/up` — `version=3/2/3 dirty=false`.
- `make verify` — PASS (frontend не менялся: 317 Vitest, lint/typecheck/build зелёные).
- `make e2e` — **13 passed** (суммы заказа и снапшот позиций — с НДС; отображаемый итог checkout — 30 365,63 BYN).

### Статус
- **TASK-170: DONE 2026-09-18.** Следующий — TASK-171 (публичный сайт: показ цены с НДС и пометка).

## 2026-09-18 — Сессия 25 (планирование: Этап 18 — НДС «ввод без НДС, вывод с НДС», D-039)

### Контекст
- Пункты владельца 2026-09-17: «Цена за товар должна вводться в админке с бзз НДС а на сайе выводиться цена с НДС. И указана что цена с НДС»; «Мжно чтобы в админке сразу показывалась еще цена с НДС после ввода без ндс» (этап был зафиксирован в плане без тасков).
- Текущее состояние: колонка `price_byn_vat_minor` в БД есть (seed = NULL), админ-форма вводит «Цену с НДС» вручную, но в расчётах она не участвует (D-003); сайт показывает цену без НДС.

### Решение D-039 (запрос владельца 2026-09-17; реализация — этап 18)
- `price_byn_minor` — цена **без НДС** за 1 м² (ввод в админке); цена с НДС **вычисляется**: `round_half_up(net × (100 + vat_rate_percent) / 100)` — целочисленно (`Money.MultiplyFraction`); она и есть цена покупателя: каталог/корзина/checkout и серверные расчёты §4/§5.4/§5.5 — по ней, `order_items.unit_price_minor` — снапшот с НДС; старые заказы не пересчитываются (снапшоты §17).
- Ставка НДС — настройка `vat_rate_percent` (целое 0…100; seed = 10 по арифметике §9 ТЗ: 2200→2420, 2600→2860; 2740 для 2500 — опечатка, при 10 % 2750); редактируется в админке, при смене цены каталога и будущие расчёты пересчитываются (правка кода не нужна).
- Контракты: `API.md` §4/§5.2/§5.4/§5.5/§6.5–6.8/§6.22–6.23/§9; `DATABASE.md` §2.3 (колонка `price_byn_vat_minor` удаляется миграцией `000003`), §2.6 (`unit_price_minor` — с НДС), §2.10 (ключ `vat_rate_percent`), §5.1 (seed-цены — без НДС). `GET /api/settings/public` (§5.9), доставка (тарифы — суммы с НДС) и самовывоз (D-030) не меняются.

### Планирование (сделано в этой сессии)
- `docs/DECISIONS.md`: **D-039** + индекс решений.
- Брифы: `docs/tasks/TASK-170.md` (backend: ставка, вычисление, миграция `000003`, расчёт/снапшоты, контракты), `TASK-171.md` (публичный сайт: цена с НДС и пометка), `TASK-172.md` (админка: ввод без НДС + живой расчёт, ставка в настройках, прод-смоук) — все по шаблону (§51), статус TODO.
- `docs/TASKS.md` + `docs/DEVELOPMENT_PLAN.md`: состав Этапа 18 и критерий закрытия (суммы заказа с НДС: 3025000/11563/3036563; миграция up/down; прод-смоук: каталог 2420 при 10 %, админка, смена ставки, заказ).
- `docs/TEST_PLAN.md`: запланированные тесты этапа 18 (unit/integration/Vitest/e2e/прод-смоук).
- Зависимости: TASK-170 → TASK-171, TASK-172. Проверки: `make plan-check`, `make docs-check`, `make verify` — зелёные.

### Следствие для владельца
- После выпуска цена на сайте = цена из админки × (1 + ставка/100) (при 10 %: 2200 → 2420). Перед запуском проверить/при необходимости поправить цены товаров в админке.

## 2026-09-18 — Сессия 24 (Этап 21, TASK-163: повторный прогон по D-038 — планирование и исполнение)

### Контекст
- TASK-163 был FAILED по единственному числовому критерию «обязательное чтение ≤ 15 КБ», невыполнимому в границах брифа (только запрещённые к правке разделы дают ≈ 24,5 КБ). Работа при этом выполнена и проверена: архив этапов 0–16, реестры 64 625 → 27 940 Б, старт 73 551 → 36 866 Б, индекс 37 решений, автопроверки зелёные.
- Владелец рассмотрел варианты A/B/C и согласовал **A+** (D-038): принять достигнутое, заменить невыполнимый критерий измеримым (≤ 40 КБ при сокращении ≥ 40 %), а при повторном прогоне дополнительно перенести в архив детали закрытых Этапов 17 и 21 (D-037: закрытый этап — 1–2 строки; иначе реестры снова растут).

### Сделано (этап 1 — решение и планирование)
- `docs/DECISIONS.md`: **D-038** + индекс решений (каждый `D-0NN` — один раз).
- `docs/tasks/TASK-163.md`: статус READY, критерий ≤ 40 КБ + перенос этапов 17/21 в архив, allowed/forbidden/expected result уточнены под повторный прогон; в отчёт добавлен план этапа 2.
- `docs/TASKS.md` и `docs/DEVELOPMENT_PLAN.md`: статус и критерий Этапа 21 приведены к D-038.

### Выполнено (этап 2 — исполнение, 2026-09-18)
- Механический перенос деталей **закрытых Этапов 17 и 21** в `docs/archive/` (append-only, скрипты `tmp/task163r-archive-etap17.sh` / `-etap21.sh`): `TASKS-DETAILS.md` 25 085 Б, `PLAN-CLOSED-STAGES.md` 31 137 Б; шапки архивов уточнены до «0–17 и 21» (метаданные; тексты перенесены как есть).
- Горячий слой ужат: Этап 17/21 — компактные строки «DONE 2026-09-18» и заголовки с «✅ ЗАКРЫТ 2026-09-18». **Обязательное чтение: 38 393 → 32 053 Б** (исходно 73 551 Б; сокращение 56 %) — критерий по D-038 («≤ 40 КБ и ≥ 40 %») выполнен с запасом.
- Сверка `tmp/task163r-check.sh` — PASS: 67 ID тасков сохранены, DONE +1 (TASK-163), каждая удалённая из горячего слоя строка найдена в архиве, «✅ ЗАКРЫТ» — 19 (этапы 0–17 и 21), индекс покрывает все 38 решений; `make plan-check`/`docs-check`/`verify` зелёные; дифф — только allowed files.
- **TASK-163: FAILED → DONE** (с повторным прогоном, как требует правило); **Этап 21 ЗАКРЫТ 2026-09-18**. Далее по плану — этапы 18–20.

## 2026-09-18 — Сессия 23 (Этап 17, TASK-161: геометрия маршрута + линия на карте — исполнение)

### Реализация (D-035)
- **Backend:** порт `platform.Router` возвращает `domain.RouteResult{DistanceMeters, Geometry}`; `platform/osrm` запрашивает `overview=full&geometries=polyline` (precision 5), разбирает `routes[0].geometry`, кэш по паре точек хранит и расстояние, и геометрию (повторный расчёт не идёт в OSRM); пустая/отсутствующая геометрия → `UnavailableError{osrm}` (HTTP 502, без выдуманной линии). `DeliveryQuote.RouteGeometry` → аддитивное поле `route_geometry` в ответе §5.4 (`httpapi/delivery.go`); `API.md` §5.4 обновлён, §5.5 (заказы) не менялся; в БД геометрия не хранится.
- **Frontend:** `decodePolyline` (собственный декодер, без новых зависимостей) в `lib/delivery.ts`; `DeliveryMap` получает `routeGeometry`, рисует `L.polyline` (класс `.delivery-map__route`) и показывает маршрут целиком (`fitBounds`; для вырожденного маршрута, где точки совпали, не вызывается); `DeliveryCalculator` передаёт геометрию после успешного расчёта и сбрасывает её при смене точки; стиль линии — `index.css`.
- **E2E:** заглушка OSRM кодирует геометрию по фактическим точкам запроса; тест «клик по карте → адрес, расчёт → линия маршрута» проверяет отсутствие линии до расчёта, наличие `.delivery-map__route` и команды рисования в `d`.
- **Контрактные уточнения при исполнении:** в брифе/D-035 номер раздела указан как §5.5, фактический раздел `POST /api/delivery/quote` — **§5.4** (правка там); изменён порт `platform.Router` и подключены к нему тестовые заглушки `order_test.go`/`postgres/order_test.go` (поведение заказов не менялось); `frontend/src/shared/api/types.ts` — необязательное поле `route_geometry` (аддитивность).

### Проверки
- Backend: `go vet ./...` + `go test ./...` — PASS (включая интеграционные postgres); unit osrm (URL `overview=full&geometries=polyline`, разбор геометрии, кэш с геометрией, пустая геометрия → `UnavailableError`), usecase/httpapi (`route_geometry` в ответе; при 502 нет ни цены, ни геометрии).
- Frontend: `make verify` — PASS (**317 Vitest**; новые — декодер polyline, отрисовка/неотрисовка линии, вырожденный маршрут, передача геометрии на карту).
- `make e2e` — **13 passed**.
- **Замер веса ответа §5.4 (прод, до выпуска):** 404 байта для маршрута склад→Смолевичи (54.043225, 28.085944); первый расчёт 161 мс, повторный — 13–15 мс (кэш). «После» — в записи о прод-выпуске.

### Прод-выпуск и смоук (2026-09-18)
- `deploy.sh` — verify-stamp `cf1dd78`: prod-образ собран/перенесён, контейнер `gabbro-prod-backend-1` пересоздан; миграции `version=2 dirty=false`; health OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.
- **Вес ответа §5.4 (до/после):** 404 → **2144 Б** (+1740 Б; геометрия 1708 симв./499 точек ≈ 80% ответа) для маршрута склад→Смолевичи.
- **Прод-смоук (`tmp/t17-route-smoke.mjs`, 6/6 PASS):** `route_geometry` есть и декодируется; геометрия стабильна между вызовами; кэш **167 → 8 мс** (повторный расчёт OSRM не вызывает); до расчёта линии на карте нет, после — линия маршрута вместе со стоимостью; скриншот `tmp/design-compare/etap17/route-line.png` (Борисов → выбранная точка, 15,02 км); самовывоз — регресс e2e зелёный.

### Статус
- TASK-161 — DONE; **Этап 17 ЗАКРЫТ 2026-09-18** (все три таска DONE). Далее по плану — этапы 18–20; открытый FAILED-вопрос — TASK-163 (решение владельца по критерию ≤ 15 КБ).

## 2026-09-18 — Сессия 22 (Этап 21, TASK-163: компактная документация — исполнение; критерий ≤15 КБ недостижим → FAILED)

### Сделано (D-037, механический перенос)
- Холодный слой: `docs/archive/TASKS-DETAILS.md` (23 104 Б) и `docs/archive/PLAN-CLOSED-STAGES.md` (25 382 Б) — полные тексты закрытых этапов 0–16; перенос скриптом `tmp/task163-generate.py`, сверка `tmp/task163-verify-transfer.py` (67 строк ID/статусов до/после, 65 DONE; нетронутые секции побайтово идентичны; архив содержит все строки).
- Горячий слой: `docs/TASKS.md` 28 374 → 15 049 Б (DONE-строки «DONE <дата>» без портянок; описания закрытых этапов ушли в архив); `docs/DEVELOPMENT_PLAN.md` 36 251 → 12 891 Б (закрытый этап — одна строка с «✅ ЗАКРЫТ <дата>»). Активные этапы 17–20 и инструкции процесса не тронуты.
- Тёплый слой: в голове `docs/DECISIONS.md` — индекс всех 37 решений; чтение — точечно `grep -n "D-0NN"`.
- Проверки: `make docs-check`/`plan-check`/`security-check`/`verify` — PASS; дифф — только allowed files.

### Критерий «≤ 15 КБ обязательного чтения» — невыполним (причина FAILED)
- Итог: четыре файла старта 73 551 → 36 866 Б (реестры 64 625 → 27 940 Б). Критерий брифа — ≤ 15 360 Б.
- Арифметика: только запрещённые к правке разделы дают ≈ 24,5 КБ (AGENTS.md 5 910 + docs/AGENTS.md 3 016 + TASKS.md: «Отклонённые»/«Отложено»/этапы 17–20 = 5 784 + DEVELOPMENT_PLAN.md: инструкции и активные этапы 17–20 = 9 794); плюс обязательные строки 63 DONE-тасков и заголовки этапов ≈ +5 КБ. В границах брифа цель недостижима.
- Требуется решение владельца: (A) принять достигнутое и пересмотреть числовой критерий (рекомендуется; DECISIONS читается точечно: 2–5 КБ вместо 63 КБ); (B) отдельным этапом вынести процессные инструкции и контекст активного этапа в файлы, читаемые по требованию; (C) дополнительно сжать AGENTS.md/docs/AGENTS.md (≈ −4 КБ, критерий всё равно не достигается).
- Далее по решению владельца: повторный прогон TASK-163 с пересмотренным критерием (FAILED→DONE без изменения кода) либо переход к TASK-161 (этап 17).

## 2026-09-18 — Сессия 21 (планирование: Этап 21 — компактная документация, TASK-163, D-037)

### Контекст
- Владелец попросил оценить расход токенов ИИ-сессий. Замер: обязательное чтение старта сессии ≈ 71 КБ (AGENTS.md 5.5 + TASKS.md 28 + DEVELOPMENT_PLAN.md 35 + docs/AGENTS.md 2.7), DECISIONS.md 63 КБ читается целиком при контрактных тасках; основной вес — подробности DONE-тасков закрытых этапов 0–16. Код/выводы команд в контекст не заливаются (pi читает точечно, edit правит фрагментами) — экономить разумнее всего на обязательных доках.

### Решение D-037 — трёхслойная модель документации
- Горячий слой: компактные реестры (DONE-строка без портянки деталей; закрытый этап — 1–2 строки с «✅ ЗАКРЫТ»); тёплый: индекс D-0NN в голове DECISIONS.md + точечное чтение через grep; холодный: `docs/archive/` с полными перенесёнными текстами.
- Гарантии против деградации: перенос строго механический (никакого пересказа), деталь удаляется только если уже есть в брифе/CHANGELOG, автопроверки НЕ меняются (plan-check требует сохранить все ID/статусы в таблицах TASKS.md — поэтому закрытые этапы ужимаются, а не удаляются), архив — append-only, откат — один `git revert`.

### Планирование (сделано в этой сессии)
- `docs/DECISIONS.md`: D-037. `docs/tasks/TASK-163.md`: бриф по шаблону (§51). `docs/TASKS.md` + `docs/DEVELOPMENT_PLAN.md`: секция «Этап 21» (внеочередной процессный, прецедент — Этап 14/D-028; до закрытия Этапа 17, TASK-161 не затрагивается, без параллели с открытым таском).
- Исполнение — в новой сессии после обнуления контекста (само станет проверкой компактного входа); после TASK-163 — закрытие Этапа 17 (TASK-161), затем этапы 18–20.

## 2026-09-18 — Сессия 20 (Этап 17 частично: TASK-160 reverse-геокодинг + TASK-162 автоподстановка адреса, D-034/D-036)

### Контекст (дефект ручного прогона)
- Владелец на `/checkout` после расчёта доставки: «А дрес автоматом не проставляеться!» (`Downloads/Screenshot 2026-09-18 014532.png`) — поле «Адрес доставки *» в форме заказа пустое (в калькуляторе своё поле, значение в форму не передавалось; для клика по карте адреса не было вообще). Прежнее отложение IN-001 в части адреса отменено владельцем — **D-036**.

### TASK-160 — `GET /api/delivery/reverse` + адрес после клика по карте (DONE)
- **Backend:** `nominatim.Client.Reverse` (`/reverse`, кэш, ошибки; «адреса нет» → пустой `display_name` без выдуманного адреса); `ReverseGeocoder`-порт в `usecase/geocode.go` (замороженный `platform.Geocoder` не менялся); `httpapi` — 200/422/502, регистрация §5.11 с лимитом 60/ч. `API.md` расширен аддитивно (§5.11, D-034).
- **Frontend:** `reverseGeocode`, гаверсинус + порог «далёкого дома» **1 км** (`REVERSE_MAX_DISTANCE_M`), `DeliveryCalculator.handleMapPick`: точка Б ставится сразу, адрес подтягивается; далёкий/недоступный результат → «Адрес не определён — уточните вручную» (точка не теряется).
- **Тесты:** backend unit/httpapi (reverse), frontend unit (клик/порог/ошибка), e2e — новый тест «клик по карте → адрес в поле» (заглушка `/reverse` отдаёт строковые `lat`/`lon`, как реальный Nominatim).

### TASK-162 — адрес в форме заказа предзаполняется (DONE, D-036)
- `DeliveryCalculator` → новый проп `onAddressChange`; `CheckoutPage` → `deliveryAddress`; `CheckoutForm` — поле инициализируется и синхронизируется, остаётся редактируемым. `POST /api/orders` получает актуальный адрес; контракты §5.5/§5.10 без изменений.
- **Тесты:** `CheckoutForm` +2, `CheckoutPage` +1; e2e главного сценария больше не вводит адрес вручную и проверяет `orders.address` в БД.

### Проверки и статус этапа
- `make verify` — PASS (backend-testы + 300+ Vitest, lint/typecheck/build); `make e2e` — **13 passed**. Скриншоты/прод-выпуск — после деплоя (отдельной записью). Этап 17 **остаётся открытым**: TASK-161 (геометрия маршрута + линия) не делался.

## 2026-09-18 — Сессия 19 (Этап 16 ЗАКРЫТ: поиск адреса — TASK-150…153, D-033)

### Итог этапа 16 (все 4 таска DONE)
- **TASK-150 — backend геокодинга (DONE):** `NormalizeGeocodeQuery` (`usecase/geocode.go`) срезает точки и служебные слова (`ул/улица/г/город/д/дом/обл/область/р-н/район/кв/стр`), пустой результат → исходный запрос; валидация длины (3…200) — по исходному. `Client.WithViewbox` (`platform/nominatim`) добавляет `viewbox` ±1° вокруг склада и `bounded=0`, сохраняя `countrycodes=by`/`limit=5`/`accept-language=ru`/`format=jsonv2`; прокинуто в `main.go` из `cfg.WarehouseLat/Lon` (§5.9). Живой Nominatim: `Комсомольская 39, г. Смолевичи` **0 → позиция 1/1**, `г. Смолевичи, ул. Комсомольская, д. 39` → 1/1, `Комсомольская 39` без города → **4/5**; регресс `ул. Комсомольская 39 Смолевичи` и `Борисов, улица Ленина 10` сохранены; `Смолевич` (обрезанное) — 0 (лечится TASK-153). Пробник `tmp/geocode-task150-probe.py`.
- **TASK-151 — поиск по действию пользователя (DONE):** из `AddressAutocomplete` убран debounce-поиск на каждое изменение; запрос — только по «Найти»/Enter (один адрес = один запрос, политика Nominatim соблюдена, лимит 60/ч §8 недостижим). Комбобокс/клавиатура (±↑/↓/Enter/Esc)/AbortController/порог 3 символа сохранены. Тесты: набор длинного адреса = 0 запросов, «Найти»/Enter = 1; e2e считает запросы (0 при наборе, 1 при «Найти»).
- **TASK-152 — поле адреса (DONE):** причина невидимой рамки — неопределённая CSS-переменная `--c-line` → невалидная `border`-декларация; фикс в блоках `.delivery-search*`/`.address-autocomplete*`: рамка `#8c867e` (≥ 3:1), `background:#fff`, `min-height:44px`, явный `:focus-visible`; подсказка «Город, улица, дом — например: Смолевичи, Комсомольская 39. Затем нажмите „Найти“» + `aria-describedby`. Скриншоты «до/после» desktop/mobile — `tmp/design-compare/etap16/`.
- **TASK-153 — локальный справочник НП (DONE):** генератор `scripts/content/build-settlements.mjs` (Overpass `place=city|town|village` в границе Беларуси, `name:ru`, `addr:district`/`addr:region`, дедупликация, детерминированный вывод, лимит 400 КБ) → `frontend/public/data/settlements-by.json` (**2633 НП, ≈ 111 КБ, ODbL 1.0**); клиент `lib/addressHints.ts` — ленивая загрузка/кэш, нормализация (регистр, `ё`/`е`, дефисы), префиксный поиск по последнему слову, до 5 подсказок, сохранение префикса при выборе; ошибка загрузки не ломает поле. Ввод «Смолевич» → подсказка «Смолевичи» **без сетевых запросов**. Процедура обновления — `ARCHITECTURE.md` §11.
- **Проверки:** `make verify` — PASS (backend gofmt/vet/тесты, **300 Vitest**, lint/typecheck/build, compose config); `make e2e` — **12 passed** (в т.ч. счётчик запросов геокодинга); скриншоты `tmp/design-compare/etap16/address-{before,after}-{desktop,mobile}.png`. Контракты `API.md`/`DATABASE.md` не менялись (D-009/D-010): формат §5.10 прежний.
- **Известные ограничения:** `viewbox` использует координаты склада из конфигурации (не из живых настроек §5.9) — при смене склада в админке нужен рестарт; хамлеты (`place=hamlet`) в справочник не вошли (лимит размера); `--c-line` в других блоках CSS остаётся неопределённой — отдельный таск при необходимости.
- **Прод:** выпуск `deploy.sh` 2026-09-18 (verify-stamp `7479dde`, миграции `version=2 dirty=false`, health OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200 https). **Прод-смоук 9/9 PASS** (`tmp/t16-prod-smoke.mjs`, https://192.168.100.170): поле с рамкой `rgb(140,134,126)`/`min-height:44px`; ввод «ул. Комсомольская 39 Смолевич» — 0 запросов к геокодингу, локальная подсказка «Смолевичи, Смалявіцкі раён», выбор дополняет до «ул. Комсомольская 39 Смолевичи», «Найти» — ровно 1 запрос и в списке `39, Комсомольская улица, … Смолевичи`; `Комсомольская 39` (без города) — Смолевичи **позиция 4/5**; поле не выходит за границы desktop (110..1066/1280) и mobile (36..354/390); скриншоты `tmp/design-compare/etap16/prod-address-{desktop,mobile}.png`.

## 2026-09-18 — Сессия 18 (Этап 15 продолжение, TASK-143: шапка и главная из настроек)

### TASK-143 — название/телефон/адрес из настроек в шапке и на главной (DONE)
- **Причина (дефект ручного прогона):** TASK-141 перевёл на настройки только подвал; `Header.tsx` и контактный блок `HomePage.tsx` продолжали брать seed-константы `shared/content/site.ts`. На проде шапка показывала «Габбро-диабаз» / `+375 (00) 000-00-00` при заполненных `Ktan Mah` / `+375 (29) 120-17-12` (скриншот владельца `Downloads/Screenshot 2026-09-18 005949.png`).
- **Фикс:** новый общий хук `frontend/src/features/contact/usePublicSettings.ts` (`GET /api/settings/public` §5.9, при недоступности — null → seed-fallback D-005); на него переведены `Footer`, `Header` и контактный блок `HomePage` (название/адрес/телефон; `PhoneCta` получает телефон пропсом, копирование копирует актуальный номер). `tagline`/`workHours` остаются статичными (ключей нет, D-017); SEO/meta/JSON-LD не трогались.
- **Тесты:** `Header.test.tsx` +4 (настройки/fallback/копирование/tel), `HomePage.test.tsx` +2 (контакты из настроек/копирование) — 283 Vitest всего; `e2e/tests/public-pages.spec.ts` (TASK-141+143): PATCH настроек → шапка, подвал и `/contacts` показывают одни значения; `make verify` — PASS, `make e2e` — **12 passed**.
- **Прод:** выпуск `deploy.sh` (verify-stamp `5f0d4ea`) + смоук 8/8 PASS (`tmp/t143-prod-smoke.mjs`): шапка показывает актуальные настройки (на момент прогона `VONDER`, `+375 (29) 555-55-55`), seed-телефон отсутствует; контактный блок главной (название/адрес/телефон) — из настроек, копирование на десктопе копирует актуальный номер + тост; мобильная шапка — `tel:` на номер из настроек; скриншоты `tmp/design-compare/etap15/header-after-{desktop,mobile}.png`. SEO/schema остаются статичными (известное ограничение).

## 2026-09-17 — Сессия 17 (Этап 15 ЗАКРЫТ: дефекты ручного прогона — TASK-140…142)

### Итог этапа 15 (все 3 таска DONE)
- **TASK-140** — вечный «Загрузка…» при создании товара: причина — маршрут `products/new` без `:id` → `isNew=false`, id=NaN, ранний `return` эффекта без сброса `loading`; фикс — распознавание отсутствующего `:id`, ошибки §26 с «Повторить», разделены загрузка/сохранение; 5+1 Vitest, e2e создание товара.
- **TASK-141** — подвал не получал настройки: `Footer` брал seed-константы; теперь `GET /api/settings/public` (§5.9) + fallback D-005; симметрия — три равные колонки (`repeat(3, minmax(0,1fr))`), меню 2×3; 4 Vitest, e2e с PATCH настроек и замером колонок.
- **TASK-142** — фото оставалось «прикреплённым»: `setPhotos([])` не чистил нативный `input[type=file]`; фикс — ref + `value = ''` только при успехе; 2 Vitest, e2e `value === ''`.
- **Проверки:** `make verify` — PASS (277 Vitest, gofmt/vet/backend integration, compose config; verify-stamp `d068a85`), `make e2e` — **12 passed**; каждый новый тест проверен на падение без фикса (TASK-142) / воспроизведение дефекта на проде Playwright (TASK-140: `/admin/products/new` без запросов к API; TASK-141: подвал с seed-значениями при заполненных настройках).
- **Инфраструктура:** `.gitattributes` (`* text=auto eol=lf`) — устранён CRLF-баг, из-за которого `plan-check` в WSL блокировал verify/хуки; рабочая копия нормализована на LF.
- **Прод-выпуск:** `deploy.sh` из `master` + прод-смоук 3/3 (создание товара, подвал = настройки = `/contacts`, отзыв с фото → форма чистая); результаты — ниже.

### Прод-смоук этапа 15 (2026-09-17, https://192.168.100.170)
- **Выпуск:** `deploy.sh` — verify-stamp `e26217c`, миграции `version=2 dirty=false`, health 200, HTTP→308, `/`, `/api/products`, `/admin`, `/robots.txt` — 200; бэкап БД 44K.
- **Смоук 17/17 PASS** (Playwright `tmp/t15-prod-smoke.mjs`): **TASK-140** — `/admin/products/new` открывает форму (лоадера нет), товар создан (id=5), виден в списке админки и публичном каталоге, удалён через UI; **TASK-141** — подвал показывает настройки (`Ktan Mah`, `+375 (29) 120-17-12`, `info@promo.by`, «г. Борисов, ул. Нравица, 1»), совпадает с `/contacts`, колонки симметричны (`top` общий, ширины 345/345/345), мобильный без горизонтального скролла; скриншоты `tmp/design-compare/etap15/footer-after-desktop.png`, `footer-after-mobile.png`; **TASK-142** — фото прикреплено (счётчик 1), после отправки `#review-photos.value === ''`, счётчик 0, форма чистая; тестовые товар/отзыв из прод-БД удалены (0 остатков).

## 2026-09-17 — Сессия 17 (Этап 15, TASK-142: вложения формы отзыва сбрасываются)

### TASK-142 — после отправки отзыва фото не остаётся «прикреплённым» (DONE)
- **Причина:** `setPhotos([])` сбрасывал React-состояние (счётчик исчезал), но `input[type=file]` неуправляемый — браузер продолжал показывать имя выбранного файла. Рассинхрон состояния и нативного UI.
- **Фикс:** `ReviewForm` — `fileInputRef` и очистка нативного input (`value = ''`) только после успешного `submitReview`, вместе с `setForm(EMPTY_FORM)`/`setPhotos([])`; при ошибке выбранные фото сохраняются.
- **Тесты:** `ReviewForm.test.tsx` +2 (успех: setter `value=''` вызван, счётчик/поля пусты; ошибка: «Выбрано файлов: 1» сохраняется); тест на успех проверен «на падение» без фикса. `e2e/tests/reviews.spec.ts` — после успеха `#review-photos` `value === ''`, счётчика нет. `make verify` — PASS (277 Vitest), `make e2e` — **12 passed**.

## 2026-09-17 — Сессия 17 (Этап 15, TASK-141: настройки → подвал + симметрия колонок)

### TASK-141 — подвал из настроек админки и равные колонки (DONE)
- **Причина:** `Footer.tsx` брал статические seed-значения из `shared/content/site.ts` и не вызывал `GET /api/settings/public` (§5.9), тогда как `ContactsPage` вызывала — отсюда расхождение (на `/contacts` настройки применились, в подвале нет). Прод-замер Playwright: подвал показывал `+375 (00) 000-00-00` / `info@example.by` / «Примерная, 1» при заполненных реальных настройках.
- **Фикс:** `Footer` переиспользует `fetchPublicSettings()` (`features/contact/api.ts`) с fallback на `siteContent` (D-005): `company_name`, `contact_phone`, `contact_email`, `contact_address` — из настроек; `workHours` остаётся статичным (ключа нет в замороженных 8, D-017).
- **Симметрия:** `.site-footer__inner` → `repeat(3, minmax(0, 1fr))` (было `1fr auto 1fr`), все колонки по верхнему краю и равной ширины; меню подвала — сетка 2×3 вместо колонки из 6 строк; мобильный — одна колонка (как было). Замер «до» на проде: ширины 397/243/397, левые края 170/599/873; e2e-тест проверяет tops и разницу ширин ≤ 2px. Скриншоты «до» — `tmp/design-compare/etap15/footer-before-{desktop,mobile}.png`.
- **Тесты:** `Footer.test.tsx` — 4 (настройки §5.9; fallback D-005; меню без «Корзины»; 6 пунктов из nav.ts); `e2e/tests/public-pages.spec.ts` +1 (PATCH настроек в админке → подвал и `/contacts` показывают одни значения + bounding boxes колонок). `make verify` — PASS (275 Vitest).

## 2026-09-17 — Сессия 17 (Этап 15, TASK-140: вечный «Загрузка…» при создании товара — исправлен)

### TASK-140 — админка «Товары»: создание товара + ошибки §26 с повтором (DONE)
- **Причина:** маршрут `products/new` в `AppRoutes.tsx` объявлен без `:id`, поэтому `useParams().id === undefined`; компонент считал `isNew = params.id === 'new'` → `false`, id = `Number(undefined)` = `NaN`, эффект загрузки при `NaN` делал ранний `return`, не сбрасывая статус — начальный `'loading'` оставался навсегда, запрос к API не отправлялся. Воспроизведено на проде Playwright-скриптом (`tmp/t140-repro.mjs`): `/admin/products/new` → только «Загрузка…», ни одного запроса к `/api/admin/products*`.
- **Фикс:** `AdminProductEditPage` — `isNew` учитывает отсутствие `:id`; некорректный id → ошибка с возвратом к списку; ошибка загрузки → сообщение §26 + «Повторить» (reload-токен); ошибки сохранения/изображений — над формой без потери введённых данных (разделены `error`/`message`/`saving`). `AdminProductsPage` — при ошибке кнопка «Повторить», «Товары не найдены.» в состоянии ошибки не показывается.
- **Тесты:** новый `AdminProductEditPage.test.tsx` (5: форма на products/new без :id, создание+переход, сбой загрузки+повтор, некорректный id, сбой создания сохраняет форму); `AdminProductsPage.test.tsx` +1 (сбой → сообщение + повтор); `e2e/tests/admin.spec.ts` +1 (создание из UI → список → публичный каталог → удаление через UI). `make verify` — PASS (274 Vitest), `make e2e` — **11 passed**.
- **Инфраструктура (попутно, отдельный коммит):** добавлен `.gitattributes` (`* text=auto eol=lf`) — Windows-инструменты писали часть документов с CRLF, из-за чего `plan-check` в WSL сравнивал «TODO\r» с «TODO» и блокировал verify/хуки; рабочая копия нормализована на LF.

## 2026-09-17 — Сессия 16 (Планирование этапов 15–17: дефекты, поиск адреса, карта/маршрут)

### Планирование (решения + брифы + план; кода пока нет)
- **Источник:** ручной прогон владельца на https://192.168.100.170 (2026-09-17, скриншоты `Downloads/Screenshot 2026-09-17 214044/224132/225524/230034/230650/234130.png`) + словесные замечания. Собранные пункты и диагностика — в рабочем файле `tmp/inbox-tasks.md` (gitignored).
- **Решения:** `D-033` (стратегия поиска/подсказок адреса: поиск по действию пользователя вместо автодополнения на публичном Nominatim, нормализация запроса, `viewbox`-смещение к складу, локальный справочник НП), `D-034` (новый `GET /api/delivery/reverse` §5.11 — адрес для точки с карты), `D-035` (аддитивная геометрия маршрута в `POST /api/delivery/quote` §5.5 + линия на карте, вариант владельца **B**).
- **Диагностика, на которой основаны решения** (замеры на живом Nominatim/OSRM/OSM, пробники в `tmp/`): адрес `Комсомольская 39, Смолевичи` в OSM есть (`way/1054570619`, правка 2026-01-25) и находится, но без города стоит на 24-й позиции выдачи (при `limit=5` не виден); сокращения `г./ул./д.` дают 0 результатов; обрезанное «Смолевич» не достраивается; публичный Nominatim **запрещает автодополнение** (раздел «Unacceptable Use»), а лимит 60/ч — наша защита (владелец упёрся в 429); Photon не поддерживает русский язык и как замена не годится; обратный геокодинг по координатам даёт корректный адрес дома, но в поле может вернуть дом в километрах; тайлы OSM отдаются из CDN (возраст до ~2 недель), данные при этом живые.
- **Этапы:** `TASKS.md`/`DEVELOPMENT_PLAN.md` — этап 15 (дефекты: TASK-140 товары-лоадер, TASK-141 настройки→футер+симметрия подвала, TASK-142 фото в отзыве), этап 16 (TASK-150 нормализация+bias, TASK-151 поиск по кнопке, TASK-152 рамка/подсказка поля, TASK-153 локальный справочник НП), этап 17 (TASK-160 reverse+подстановка адреса, TASK-161 геометрия маршрута+линия). Брифы созданы по шаблону (все секции).
- **Задел на будущее:** этапы 18 (НДС: ввод без НДС / вывод с НДС), 19 (продуктовые правила заказов и отзывов), 20 (страница «Доставка» — остаётся с текстом) зафиксированы в плане без тасков — расписываются перед стартом. Пункт владельца IN-001 (обязательность контактов и автоподстановка адреса в форму заказа) — **отложен по решению владельца** («001 пока не меняем»).
- **Ожидает решения владельца:** телефон в отзыве — обязателен при оценке ниже 5 или всегда по желанию (нужно для планирования этапа 19).
- **Документы:** `TASKS.md`, `DEVELOPMENT_PLAN.md`, `DECISIONS.md` (D-033…D-035), `TEST_PLAN.md` (запланированные тесты), `ARCHITECTURE.md` (индекс решений + планируемые изменения), брифы `docs/tasks/TASK-140…161.md`.

## 2026-09-17 — Сессия 15 (Этап 11 закрыт: все 7 дефектов ручного прогона исправлены и выпущены на прод)

### Итог этапа 11 (TASK-110…116 — DONE)
- **TASK-112** — прод-баг «отзыв с фото → 500»: идемпотентный `chown` тома `uploads` = `10001:10001` в `deploy.sh` до `up -d` (+ диагностика в DEPLOY.md); прод-смоук: отзыв с фото → 201, файлы 200, 415/413, товарные изображения 201/200. Деплой `deploy.sh` — PASS, смоук повторён — PASS.
- **TASK-110** — меню: подвал по левому краю колонки, шапка — стабильная сетка (бейдж вне потока, замер геометрии PASS); скриншоты `tmp/design-compare/etap11/`.
- **TASK-111** — бейдж корзины: «стеклянная» бронза (фон 16 %, рамка `--c-bronze`, цифра `--c-bronze-light`), контраст 10.15:1/7.22:1 (было 3.64:1).
- **TASK-115** — атрибуция карты: `setPrefix('')` (без «Leaflet»), «© OpenStreetMap» сохранён; снимки до/после.
- **TASK-113** — автодополнение адреса (D-032): `AddressAutocomplete` (debounce 350 мс, 3 символа, `AbortController`, ↑/↓/Enter/Esc, клик вне), индикатор `role=listbox/option`; «Найти» — fallback; Nominatim `countrycodes=by`.
- **TASK-114** — самовывоз (D-030): миграция `000002` (`delivery_method`), №5.5/№2.5/№6.13 обновлены, pickup — без OSRM, доставка 0, адрес/координаты склада из §5.9; UI-radio, админка и письмо показывают способ.
- **TASK-116** — корзина: степпер ±1 шт (`areaForQuantity`, `ceil(area×pcs)==q`), «−» disabled на 1 шт, ручной ввод площади синхронизирован, удаление позиции/очистка; формат `{product_id, area_m2}` не менялся.
- **Проверки этапа:** `make verify` — PASS (gofmt/vet/go tests включая integration + 268 Vitest + build + compose config); `make e2e` — **10 passed** (новый pickup-сценарий); миграция `000002` up/down/up — чисто; прод выпущен `bash scripts/deploy/deploy.sh` (миграция version=2); прод-смоук 7/7 PASS (`tmp/check-prod-etap11.sh` + Playwright): шапка 7/подвал 6 пунктов и `flex-start`, бейдж `rgba(197,168,128,0.16)`/`rgb(223,193,153)`, атрибуция «© OpenStreetMap» без Leaflet, автодополнение вернуло вариант по «Борисов, улица Ленина 10» и закрывается по Esc, корзина «+1 шт» — 1 513→1 514 шт и площадь 12,5→12,512, отзыв с фото 201/файл 200/415/413/товар 201/200, pickup 201 (`delivery_method=pickup`, доставка 0, адрес склада в БД); тестовые заказы/отзывы удалены.
- **Осталось за владельцем:** повторная ручная приёмка 7 пунктов на https://192.168.100.170; при дефектах — новые таски этапа 11 по тому же критерию (DEVELOPMENT_PLAN). Попутно исправлен латентный date-зависимый тест `orders_test.go` (был закэширован Go с 14.09).

## 2026-09-17 — Сессия 15 (Этап 11, TASK-116: количество и удаление позиции в корзине)

### TASK-116 — степпер количества (DONE, D-009/D-013)
- `shared/lib/calc.ts`: `areaForQuantity(pcsPerM2, quantity)` — `floor(q×1000/pcs)/1000`, минимум 0.001 м²; гарантирует `ceil(area×pcs) == q` (seed 121/81 шт/м²), quantity ≤ 0/нецелое → null, выход за 100000 м² → null.
- `CartLine.tsx`: степпер «−/+» (шаг 1 шт, кнопки 44px, `role=group`, `output aria-live`, `aria-label`); «+» пересчитывает площадь через `areaForQuantity`, «−» disabled на 1 шт (площадь > 0); ручной ввод площади синхронизирует количество (ceil); кнопка «Удалить» у позиции — прежняя. Формат `{product_id, area_m2}` и формулы §4 не менялись; бейдж корзины обновляется без перезагрузки.
- Тесты: `calc.test.ts` +5, новый `CartLine.test.tsx` (5), `CartPage.test.tsx` +2 (степпер в store/итогах, бейдж при удалении) — 41 PASS в 4 файлах. Скриншоты: `tmp/design-compare/etap11/cart-lines.png`, `cart-lines-mobile.png`, `cart-summary.png`. `make verify` — PASS.

## 2026-09-17 — Сессия 15 (Этап 11, TASK-114: самовывоз — заказ без доставки)

### TASK-114 — `delivery_method`: delivery | pickup (DONE, D-030)
- **Миграция `000002_orders_delivery_method`**: `delivery_method VARCHAR(20) NOT NULL DEFAULT 'delivery' CHECK IN ('delivery','pickup')` (up/down, идемпотентность проверена на чистой БД: up→2, down-all, up→2).
- **Backend:** domain `DeliveryMethod`/`NormalizeDeliveryMethod` (пусто = delivery), `ValidateCustomerFor` (pickup без адреса); usecase `CreateWithMethod` + `WithWarehouseSettings` — для pickup `CartSummary` без OSRM, адрес «Самовывоз: <склад>», координаты склада из `§5.9`, `delivery_total_minor=0`, `distance_km=0`, `total_minor=products_total_minor`; delivery — прежний поток. Postgres: колонка в INSERT/SELECT; HTTP §5.5: `delivery_method` в запросе/ответе (неизвестное → 400 VALIDATION_ERROR), §6.13 — способ получения. Письмо админу/админ-карточка — способ.
- **Frontend:** радио «Доставка»/«Самовывоз со склада» на `/checkout`; при pickup — адрес склада из `GET /api/settings/public` (fallback `site.ts`), форма без поля адреса, превью итога из каталога; экран успеха показывает способ. `AdminOrderDetailPage` — строка «Способ получения».
- **Контракты:** `API.md` §5.5 (поле/правила/ответ) и §6.13, `DATABASE.md` §2.5 — строго в объёме D-030.
- **Тесты:** backend domain/usecase/httpapi/postgres — PASS (pickup без OSRM, 400 на неизвестный способ, integration pickup-заказ с нулевой доставкой и адресом склада; миграция up/down); frontend 61 PASS (pickup-формы/страница/api); **`make e2e` — 10 passed** (новый сценарий: самовывоз → БД `delivery_method='pickup'`, доставка 0, адрес «Самовывоз: …»). `make verify` — PASS.
- **Попутно:** исправлен латентный баг `httpapi/orders_test.go` (жёсткая дата `GBR-20260914` — из-за Go-кэша тест не перезапускался; теперь `GBR-\d{8}`) и фикстура collision-теста (новый CHECK требовал `DeliveryMethod`).

## 2026-09-17 — Сессия 15 (Этап 11, TASK-113: автодополнение адреса)

### TASK-113 — combobox адреса доставки (DONE, D-032)
- `frontend/src/features/delivery/components/AddressAutocomplete.tsx` (новый): combobox поверх `GET /api/delivery/geocode` (§5.10, контракт не менялся) — debounce 350 мс, минимум 3 символа, отмена устаревших запросов (`AbortController` + id), `role=combobox/listbox/option`, `aria-expanded`/`aria-activedescendant`, клавиатура ↑/↓/Enter/Esc, закрытие по клику вне, выбор — полный `display_name` + координаты точки Б; кнопка «Найти» осталась как fallback (немедленный поиск). Ошибки — `describeDeliveryError` (502 без «залипания»). Выбранный адрес не перезапрашивается.
- `DeliveryCalculator.tsx`: поиск/список кандидатов заменены компонентом; старый `.delivery-candidates` удалён. CSS: `.address-autocomplete*` (dropdown, опции ≥44px). `e2e/tests/main-scenario.spec.ts`: кандидат — `role=option`.
- `backend/internal/platform/nominatim/nominatim.go`: в запрос добавлен `countrycodes=by` (D-032; склад в Борисове); тест `wantPath` проверяет параметр.
- Тесты: 9 новых Vitest (AddressAutocomplete) + обновлённые DeliveryCalculator — 17 PASS; backend nominatim — PASS; `make e2e` — 9 passed; `make verify` — PASS. Скриншот — `tmp/design-compare/etap11/address-autocomplete.png`.

## 2026-09-17 — Сессия 15 (Этап 11, TASK-115: атрибуция карты без префикса Leaflet)

### TASK-115 — убрать «флаг» Leaflet (DONE, D-006/§13.1)
- `DeliveryMap.tsx`: `map.attributionControl.setPrefix('')` — в плашке остаётся только «© OpenStreetMap» со ссылкой на copyright (лицензия ODbL); тайл-сервер, точка А/Б и клики не тронуты.
- Тест `DeliveryMap.test.tsx` — 4 PASS (мок Leaflet: `setPrefix('')` вызван, `tileLayer` получает OSM-атрибуцию).
- Скриншоты «до/после» (крупно): `tmp/design-compare/etap11/map-attribution-before.png` («Leaflet | © OpenStreetMap») → `map-attribution.png` («© OpenStreetMap»); `make e2e` — 9 passed; `make verify` — PASS.

## 2026-09-17 — Сессия 15 (Этап 11, TASK-111: бронзовый бейдж корзины)

### TASK-111 — бейдж корзины в бронзовой шкале (DONE, D-031)
- `frontend/src/index.css`: `.site-nav__badge` — «стеклянная» бронза: фон `rgb(197 168 128 / 0.16)`, рамка `1px solid var(--c-bronze)`, цифра `var(--c-bronze-light)` вместо янтарной плашки `--c-accent` с белой цифрой (3.64:1 — ниже AA). Форма/размер и абсолютное позиционирование (не сдвигает пункты) сохранены (TASK-110).
- Контраст (WCAG 2.1, `tmp/contrast-badge.mjs`): 10.15:1 к `--c-stone` (фон шапки), 9.73:1 к верхнему тону градиента, 7.22:1 к составному фону бейджа — все ≥4.5:1.
- Тесты: `Header.test.tsx` — двузначный случай «50» (лимит корзины), `aria-label="позиций: 50"`; 9 тестов PASS. Скриншот — `tmp/design-compare/etap11/header-badge.png`; `make verify` — PASS.

## 2026-09-17 — Сессия 15 (Этап 11, TASK-110: выравнивание навигации)

### TASK-110 — меню шапки и подвала (DONE, D-031)
- `frontend/src/index.css`: `.site-footer__nav` — `align-items: flex-end` → `flex-start` (пункты по левому краю колонки, как остальные блоки; мобильное правило сохранено); `.site-nav__link` — `position: relative`, `inline-flex`, `min-height: 2.25rem` (одинаковая высота пунктов); `.site-nav__badge` — абсолютное позиционирование в верхнем углу пункта «Корзина» (вне потока: цифра не меняет ширину пункта и не сдвигает соседей), на ≤760px — `static` (в бургер-панели бейдж у правого края строки).
- Тесты: `Header.test.tsx` — все 7 пунктов `nav.ts` в порядке, бейдж вложен в «Корзину» при непустой корзине, при пустой — бейджа нет; `Footer.test.tsx` — 6 пунктов в порядке `nav.ts` без «Корзины». 11 тестов — PASS.
- Визуальная приёмка: `tmp/design-compare/etap11/` (header-no-badge, header-badge, footer, mobile-menu, footer-mobile); замер Playwright (1280px): x/ширина всех пунктов с бейджем «2» и без совпадают — `geometry: PASS` (D-031: стабильность важнее «идеального центра»).
- `make verify` — PASS. Состав/порядок меню не менялся (`nav.ts` не тронут).

## 2026-09-17 — Сессия 15 (Этап 11, TASK-112: прод-баг отзыва с фото — фикс прав uploads)

### TASK-112 — отзыв с фото → 500 (DONE)
- **Причина (подтверждена на проде):** том `gabbro-prod_uploads` создан Docker'ом от `root` и пуст; backend работает под `uid 10001(app)` (`USER app` в `docker/Dockerfile.backend`) → `filestore mkdir: mkdir /app/uploads/reviews: permission denied` → `POST /api/reviews` 500 (отзыв без фото — 201).
- **Фикс:** `scripts/deploy/deploy.sh`, шаг [6/9] — до `docker compose up -d` идемпотентно выравнивается владелец тома: `docker volume create gabbro-prod_uploads && docker run --rm --user root --entrypoint chown -v gabbro-prod_uploads:/app/uploads gabbro-prod-backend:latest -R 10001:10001 /app/uploads` (без `chmod 777` и без снятия `USER app` — §27; повторный запуск безопасен).
- **Документация:** `docs/DEPLOY.md` — команда в шаге «Запуск» + строка диагностики «filestore mkdir ... permission denied»; комментарий к тому в `docker-compose.prod.yml`.
- **Прод-смоук (`tmp/check-prod-uploads.sh`, gitignored):** владелец тома `10001:10001`; отзыв с PNG → **201** + `/uploads/reviews/<uuid>.png` → **200**; отзыв без фото → **201**; вредный файл → **415**; 6 MiB → **413**; админ-загрузка изображения товара → **201**, URL → **200**. Тестовые данные удалены.
- **Проверки:** `bash scripts/deploy/deploy.sh` после коммита — preflight (чистый master + verify-stamp) PASS, шаг chown повторно отработал (идемпотентность), после деплоя смоук повторён — все PASS; `make verify` — PASS.

## 2026-09-17 — Сессия 14 (Планирование: ручное тестирование владельца → Этап 11 / TASK-110…116)

### Запрос владельца
- Ручной прогон https://192.168.100.170; замечания со скриншотами: «выровнить меню» (`Screenshot 2026-09-16 002130.png`); бейдж корзины — цифра бронзой в едином стиле (`…09-17 185204.png`); отзыв с фото → «Внутренняя ошибка» (`…185442.png`); доставка — выпадающий список адреса и выбор «без доставки»; карта — убрать «флаг» Leaflet (`…192725.png`); корзина — менять количество/убирать позицию. «Пока создай таски, код не пиши».

### Заведено (Этап 11 — Ручное тестирование владельцем, идёт с 2026-09-17)
- `docs/TASKS.md`: Этап 11 — таблица TASK-110…116 (все TODO) с брифами; `docs/DEVELOPMENT_PLAN.md`: состав этапа + измеримый критерий закрытия (7 тасков DONE, verify/e2e, деплой, повторная проверка владельцем).
- **TASK-110** — меню: выравнивание навигации (подвал — влево, шапка — стабильная сетка, D-031).
- **TASK-111** — бейдж корзины: бронзовая цифра (D-031; текущая белая на янтаре — 3.65:1, ниже AA).
- **TASK-112** — прод-баг: отзыв с фото → 500; диагностика при планировании: `docker logs gabbro-prod-backend-1` → `filestore mkdir: mkdir /app/uploads/reviews: permission denied`; том `gabbro-prod_uploads` — root:root, backend — uid 10001(app) (фикс — в deploy-процедуре, D-018/§27).
- **TASK-113** — автодополнение адреса (combobox) на существующем §5.10, без изменения контракта; внутри Nominatim — `countrycodes=by` (D-032).
- **TASK-114** — самовывоз: `delivery_method: delivery|pickup` аддитивно в §5.5/§2.5, миграция `000002`, OSRM не вызывается, доставка 0 (D-030).
- **TASK-115** — карта: убрать префикс/логотип Leaflet, сохранить «© OpenStreetMap» (лицензия; D-006).
- **TASK-116** — корзина: stepper количества (шт) → площадь `floor(q×1000/pcs_per_m2)/1000`, удаление позиции; формат `{product_id, area_m2}` без изменений (D-013/D-009).
- Решения: **D-030** (способ получения заказа), **D-031** (выравнивание меню + бронзовый бейдж), **D-032** (автодополнение адреса).
- `docs/TEST_PLAN.md` (unit/integration/e2e по новым таскам) и `docs/ARCHITECTURE.md` (delivery/checkout + индекс решений) обновлены. Контракты меняются только по D-030 — код будет в TASK-114.

### Проверки планирования
- `bash scripts/new-task.sh` (7 брифов по шаблону §51); `make plan-check`, `make docs-check`, `make verify`; коммит planning-документов.

## 2026-09-16 — Заметка владельца: товарные отзывы + страницы товаров (бэклог, без тасков)

- Владелец: «отзывы помогают товару при ранжировании в Google; не правильнее ли писать отзывы на товары, а не вообще?» + «пометь в памяти, что обязательно надо реализовать, но таски пока не заводи».
- Зафиксировано решением **D-029** в `docs/DECISIONS.md`: контекст (сейчас отзывы сайтовые без `product_id`, страниц товаров нет; Google не даёт review-сниппеты для self-serving отзывов компании), цель (отзывы на товар + страницы товара + JSON-LD `Product`/`aggregateRating`), предварительный объём/контракты (`reviews.product_id`, аддитивные `API.md` §5.6/§5.7, UI на `StarRating`), статус «идея/бэклог».
- Таски/этап/брифы не заводятся — планирование только по отдельной команде владельца (как он просил).

## 2026-09-16 — Сессия 13 (Этап 13 закрыт: TASK-125/126/127 — консистентность v1, звёздный рейтинг, тексты)

### Запрос владельца
- «Закрой полностью этап 13!»

### TASK-125 — дизайн-консистентность (DONE, D-025)
- `frontend/src/index.css`: `.button--primary` — единый бронзовый градиент на всех страницах (тёмный текст, свечение); удалены различающие `.hero .button--primary`; `.button--secondary` — прозрачный фон + бронзовая рамка + `color:inherit` (читается на светлых и тёмных блоках); tel/mailto-ссылки в светлом контенте — акцент без подчёркивания, подчёркивание при hover (`.`contacts-page__list/__messengers); капсула hero мягче, без `::before { content:'//' }`; `.section-chip` — спокойная капсула без `//`; `.copy-toast`, `.phone-cta`, `.site-header__phone--copy`.
- `shared/content/nav.ts` (новый) — единый список меню; Header и Footer берут его оттуда, подвал — все разделы кроме «Корзины» (6 пунктов). `shared/content/site.ts` — `telHref()` + `copyPhoneToClipboard()` (Clipboard API + fallback execCommand).
- Header: на мобиле телефон — `tel:`-ссылка, на десктопе — кнопка копирования + тост «Номер скопирован» (`role=status`, 2 с). HomePage: чипы без `//`, tel-кнопка «Контакты» с тем же поведением. Footer: полное меню из `nav.ts`.

### TASK-126 — 5-звёздный рейтинг (DONE, D-025)
- Новый `features/reviews/components/StarRating.tsx`: `role=radiogroup` (`aria-label="Оценка *"`) + 5 × `role=radio` («N из 5», `aria-checked`, roving tabindex); hover слева-направо, клик фиксирует и **можно переставить**, клавиатура ←/→/↑/↓/Home/End; экспорт `StarRow` для списка. Цвета: `--c-gold:#dcaf52` (заполненные ★), `#cfc9c1` (пустые ☆) — различие не только цветом. `ReviewForm` — `<select>` заменён на `StarRating`; `ReviewsList` — те же золотые звёзды + `aria-label="Оценка: N из 5"`.

### TASK-127 — контент (DONE, D-025)
- `about.ts`: intro «Мы продаём и поставляем плитку…», «Наша плитка выпускается» → «Плитка поставляется», «Производство и контроль» → «Поставка и контроль качества» (контроль размеров/внешнего вида поставляемых партий); `seo.about.description` — «продажа и поставка… контроль качества…». `grep -rni "производ" frontend/src` — пусто.

### Проверки
- Vitest **240 passed** (43 files; +11: Header телефон/тост, Footer меню, HomePage чипы/копирование, `StarRating` — клик/повторный клик/hover/клавиатура, список).
- `npm run lint`/`typecheck`/`build` PASS; `make e2e` **9 passed** (13.8s); `make verify` PASS (stamp `af750c2`).
- Скриншоты приёмки — `tmp/design-compare/v1-final/`: home-hero/home-full, footer, catalog-full/catalog-card-hover, contacts-full, reviews-full/reviews-list/reviews-form-hover (hover 3 при выбранной 5 → «★★★☆☆»), header-phone-toast, header-mobile.
- Проверено фактически: `grep -rn '//'` по HomePage/hero — нет; hero-переопределения кнопок удалены (единый источник стиля).

### Закрытие этапа 13 (merge + деплой + прод)
- `TASKS.md`: TASK-125/126/127 → DONE; `DEVELOPMENT_PLAN.md`: этап 13 помечен ✅ ЗАКРЫТ 2026-09-16; брифы с отчётами; TEST_PLAN дополнен строками тестов консистентности и рейтинга.
- **Merge:** `design-v1` → `master` fast-forward `73fd96c..9e561df` (перед этим `master` влит в `design-v1` — af750c2, расхождений нет); `make verify` на `master` — PASS, verify-stamp = `9e561df`.
- **Деплой** `scripts/deploy/deploy.sh` (preflight: чистое дерево, master, штамп): prod-образ собран локально и перенесён, 3 контейнера up; миграции `version=1 dirty=false` (без изменений), seed `0/0/0/0`, cron-бэкап на месте + dump 40K.
- **Прод https://192.168.100.170:** статика `index-Dc1F1d2J.css` / `index-BmrxC4aM.js` (новые хэши); CSS-маркеры `--c-gold:#dcaf52`, `star-rating__star--filled`, `copy-toast`, `site-header__phone--copy`; JS-маркеры «Номер скопирован», «Меню подвала», «из 5», «продаём и поставляем», «Поставка и контроль качества»; страницы `/ /catalog /about /contacts /reviews /admin /robots.txt /sitemap.xml` → 200; `/api/health`, `/api/products`, `/api/settings/public` → 200; HTTP → **308**; TLS **1.3**, HTTP/2; admin: `login=200` → `me=200` → `logout=204`.

## 2026-09-16 — Сессия 12 (TASK-130: скорость проверок — Этап 14 закрыт)

### Запрос владельца
- «Закрой полностью этап 14!»

### Сделано (TASK-130, решение D-028)
- `frontend/vite.config.ts`: `test.pool: 'vmThreads'` — окружение jsdom создаётся один раз на воркер, каждый файл по-прежнему выполняется в свежем VM-контексте (изоляция сохранена). Вариант `isolate: false` отклонён: общий граф модулей между файлами (риск утечек `vi.mock`/синглтонов).
- `Makefile` → `frontend-check`: условный `npm ci` — сверка sha256-штампа `frontend/node_modules/.gabbro-npm-stamp` по `package.json` + `package-lock.json`; нет `node_modules` или манифесты изменились → полная установка.
- `docs/DECISIONS.md` D-028; `docs/TEST_PLAN.md` — политика изоляции тестов и правило двух полных прогонов.

### Замеры (WSL, /mnt/c)
- Vitest: **538.7s → 30.6s / 27.3s** (два полных прогона подряд; 42 файла / 229 тестов — PASS, флейков нет). Причина ускорения: jsdom создавался 42 раза (408.3s, 79 %), теперь ~1 раз на воркер.
- `make e2e`: **9 passed** (14.0s).
- `make verify`: **PASS** (после — **59.3s**, было ≈568s; verify-stamp записан); повторный `frontend-check` — `npm ci` пропущен по штампу.

### Границы
- Сами тесты, покрытие и логика приложения не менялись; бэкенд/БД/контракты/деплой не затронуты. `npm ci` можно форсировать удалением `frontend/node_modules` или штампа.
- Этап 13 (дизайн) остаётся открытым — TASK-125/126/127 без изменений.

## 2026-09-16 — Сессия 11 (Бэклог: скорость проверок — Этап 14 / TASK-130)

### Запрос владельца
- «Не сейчас, пометь себе на сегодня» — зафиксировать оптимизацию скорости проверок, не выполняя её сейчас.

### Заведено
- Новый **Этап 14 — Процесс: скорость проверок**; бриф `docs/tasks/TASK-130.md` (сгенерирован через `scripts/new-task.sh`).
- Замер-диагностика: `make verify` ≈ 568s; `vitest` 538s, из них **408s — создание jsdom 42 раза**; тесты ~1 %. План: `isolate:false`/пулы, условный `npm ci`, замеры «до/после»; при смене политики тестов — отдельное решение в `DECISIONS.md`.
- Реестр `docs/TASKS.md` и `docs/DEVELOPMENT_PLAN.md` обновлены.
- Этап 13 (дизайн) остаётся активным — TASK-125/126/127 без изменений.

## 2026-09-16 — Сессия 10 (Процесс: жёсткие git-хуки и preflight деплоя — D-027)

### Запрос владельца
- «Максимально жёстко»: нарушение инструкций должно блокироваться технически.

### Внедрено (D-027)
- `scripts/hooks/pre-commit`: прямой коммит в `master` запрещён (кроме merge), запрет `.env`, обязательные `docs-check`/`plan-check`/`security-check`, `gofmt`.
- `scripts/hooks/commit-msg`: трассируемость сообщения (`TASK-NNN`/«Этап N»/`D-0NN`), иначе — блок (обход `ALLOW_ANY_MSG=1`).
- `scripts/install-hooks.sh` + `make hooks`: включение `core.hooksPath=scripts/hooks` (версионируемые хуки).
- `plan-check` дополнительно требует установленные хуки (`GABBRO_SKIP_HOOKS_CHECK=1` — обход).
- `scripts/deploy/deploy.sh`: preflight — только чистое дерево и ветка `master` + `docs-check plan-check security-check fmt-check` (обходы `DEPLOY_ALLOW_DIRTY=1`/`DEPLOY_ALLOW_BRANCH=1`).
- **verify-stamp:** `make verify` пишет метку `gabbro-verify-ok` на текущий `HEAD`; `deploy.sh` требует её совпадения — задеплоить непроверенный коммит нельзя (обход `DEPLOY_SKIP_VERIFY_STAMP=1`).
- Документы: `AGENTS.md` (корень), `docs/AGENTS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/DEPLOY.md`.

### Проверки
- Хуки проверены фактически: плохое сообщение → `exit=1`, коммит не создан; хорошее → OK; `pre-commit` — OK.
- `make verify` PASS (вкл. `plan-check` с проверкой хуков).

## 2026-09-16 — Сессия 9 (Процесс: авто-планирование — D-026)

### Запрос владельца
- Планировать новый этап/таск **строго по инструкциям проекта без напоминаний** — правила должны срабатывать сами, а не после фразы «делай по инструкции».

### Внедрено (D-026)
- Корневой `AGENTS.md` — тонкая точка входа, читается автоматически: обязательный порядок сессии + **протокол планирования** + правила + список автопроверок.
- `scripts/plan-check.sh` + цель `make plan-check` (включена в `make verify`): машинно проверяет планирование — бриф под каждый не-`DONE` таск, обязательные секции шаблона, совпадение статусов бриф↔реестр, существование `D-0NN`, отсутствие «осиротевших» брифов, согласованность этапов `TASKS↔DEVELOPMENT_PLAN`.
- `scripts/new-task.sh` — генератор брифа из шаблона (анти-дрейф формата §51).
- `docs/DEVELOPMENT_PLAN.md` — добавлен раздел «Планирование этапа» (симметрично «Закрытию этапа»).
- `docs/AGENTS.md` — планирование без напоминаний закреплено как обязанность оркестратора.

### Проверки
- `make plan-check` OK, `make docs-check` OK, `make verify` PASS (без изменений кода приложения).

## 2026-09-16 — Сессия 8 (Этап 13: решения владельца по v1, план TASK-125…127)

### Решение владельца по дизайну (D-025) — зафиксировано
- Выбрана **v1** (блок «Фактуры камня» / TASK-124 — **ОТКЛОНЁН**; в `master` не мержится, ветка `design-v2` остаётся историей).
- Утверждены правки (ответы на опросник из 14 пунктов): единые бронзовые `.button--primary` на всех страницах; единый «каменный» вид вторичной кнопки; единый стиль ссылок; на ПК телефон копируется в буфер + тост; в подвале — все разделы, кроме «Корзины»; убрать `//` везде; капсула hero спокойнее; чипы-подписи оставить; 5-звёздный рейтинг (hover слева-направо; клик фиксирует, **но выбор можно переставить**), золото `#dcaf52`; убрать «производим/производство» → «продаём и поставляем». Полный текст — `docs/DECISIONS.md` D-025.
- **Порядок:** сначала правки (TASK-125/126/127) → merge `design-v1` в `master` → `deploy.sh`. Отдельного деплоя «как есть» не делаем.

### План правок (Этап 13, продолжение)
- Созданы брифы: `docs/tasks/TASK-125.md` (кнопки/ссылки/меню подвала/`//`/копирование телефона), `docs/tasks/TASK-126.md` (5-звёздный рейтинг), `docs/tasks/TASK-127.md` (тексты «не производители»).
- `docs/TASKS.md`: Этап 13 = TASK-123 (DONE) + TASK-125/126/127 (TODO); TASK-124 вынесен в раздел «Отклонённые / отменённые» (вне таблицы этапа — иначе `docs-check` не даст закрыть этап).
- `docs/DEVELOPMENT_PLAN.md`: блок Этапа 13 переписан (состав, отклонение 124, критерии закрытия).

### Состояние Этапа 13 на конец сессии 8 (актуальное; заменяет состояние из Сессии 7)
- Ветка для работы: **`design-v1`** (`a4ab90f`, база v1 — правки TASK-125/126/127 делать на ней). Ветка `design-v2` (`68bbf42`) — **отклонена, не мержить**. `master`/прод — без изменений.
- Анкеры отката: `pre-stone-design` (`73fd96c` = master/прод, «до») и `design-v0` (`7ae9ef5`, визуальное «до»). Откат: `git checkout <тег>` + `bash scripts/deploy/deploy.sh` (идемпотентен; БД/`.env`/uploads не трогает).
- Прод (https://192.168.100.170) **не обновлялся**: отдаёт старую сборку (`assets/index-Bc11cU-4.css`); SSH/VPS не задействовались.
- Следующий шаг после обнуления контекста: читать `docs/TASKS.md` → бриф `docs/tasks/TASK-125.md` → реализовывать на `design-v1`.
- Локальный просмотр (Windows, Node; сеть WSL↔Windows у владельца недоступна): `node tmp/design-compare/serve-dist.mjs <distDir> <port>`; скриншоты и опросник — в `tmp/design-compare/` (вне git).

## 2026-09-16 — Сессия 7 (Этап 13: TASK-123 P0+P1 и TASK-124 P2 «каменный акцент»)

### Этап 13: TASK-123 — дизайн P0+P1 (DONE, ветка `design-v1`, коммит `34c41ca`)
- Перенос точечного «каменного» стиля из референса (D-024) **только статикой CSS** (~4 КБ в сборке), без логики/бэка/БД/nginx и без новых зависимостей/CDN; сайт остаётся светлым магазином.
- `frontend/src/index.css`: бронзовая шкала `--c-bronze{,-light,-dark}` + `--c-stone-deep`; каменный шум `--stone-noise`/`.stone-noise` (CSS-точки 16×16); тёмный hero «чёрный габбро» (шум+градиент `#262a31→#0a0b0d`), бронзовый чип-eyebrow, градиентный H1; тёмный футер в тон шапке с бронзовыми контактами и границей; бронзовое hover-свечение карточек (`product-card`/`advantage-card`/`gallery__item`/`reviews-list__item`); градиентные H2 (`background-clip:text` под `@supports`); `tabular-nums` для цен/характеристик/номеров; бронзовый тост `.calculator__added` («✓ Добавлено», существующий механизм, без нового).
- `frontend/src/pages/HomePage.tsx`: декоративные чипы `// …` перед H2 секций (моноширинный, бронза); контент/логика не менялись.
- Проверки: `npm run lint`/`typecheck` PASS, `npm test -- --run` **229 passed**, `npm run build` PASS, `make e2e` **9 passed**, `make verify` PASS. Скриншоты сравнения v0/v1 (главная/hero/каталог/карточка-hover/футер) — `tmp/design-compare/` (вне git).
- Ожидает владельца (критерий закрытия Этапа 13): согласование v1, решение по опциональному P2 (TASK-124), merge в `master` + деплой `deploy.sh`.

### Этап 13: TASK-124 — фактуры камня, P2 (реализовано в `design-v2`, ожидает выбора владельца)
- Новый блок «Обработка поверхности» на главной: 4 фактуры (термообработка, бучардирование, колотая «скала», полировка) — название, описание, ТТХ (коэфф. трения/шероховатость/уход), чипы зон применения.
- Статичные лёгкие превью `frontend/public/images/finishes/*.svg` (фиксированный feTurbulence/полигоны/градиент); переключение через `role=tablist/tab/tabpanel` без анимаций фильтра и hover-масштабирования (D-024/P2).
- Контент — в `shared/content/finishes.ts`; компонент — `features/catalog/components/StoneFinishes.tsx`; тёмная панель — CSS (шум+градиент+бронза).
- Проверки: `make frontend-check` PASS (**233** Vitest), `make e2e` **9 passed**, `make verify` PASS. Скриншоты v0/v1/v2 — `tmp/design-compare/`.
- В `master` не мержится до выбора владельцем финальной версии (v1 или v2).

## 2026-09-16 — Сессия 6 (Этап 13 подготовка: артефакты дизайн-переноса, D-024)

### Подготовка Этапа 13 (дизайн «каменный акцент»; таски НЕ исполнялись)
- Владелец дал явное решение (активирует D-021 частично): сайт остаётся, переносим точечный набор из референса; зафиксировано **D-024** (docs/DECISIONS.md): список P0/P1/P2, запреты (без CDN/Tailwind/тёмной темы целиком/чужих данных), методика веток `design-v0` (якорь)/`design-v1`/`design-v2`, откат через git.
- Референс-файл скопирован в репо: `docs/design/reference-karel-diabaz.html` (78 КБ, копия `Downloads/code_artifact.html`) — доступен любой сессии.
- Брифы по шаблону: `docs/tasks/TASK-123.md` (P0+P1, TODO) и `docs/tasks/TASK-124.md` (P2 фактуры, READY по желанию владельца); `docs/DEVELOPMENT_PLAN.md` — Этап 13 с критерием закрытия; `docs/TASKS.md` — реестр Этапа 13.
- Тег-якорь `design-v0` создан на этом коммите; ветки `design-v1`/`design-v2` создаются при старте тасков.

## 2026-09-14 — Сессия 2 (Этап 0–1: TASK-001…013)

### Процесс: автопроверка закрытия этапа (D-011)
- По решению владельца Этап 1 остаётся (не откатывается).
- `scripts/docs-check.sh` + `make docs-check`, включён в `make verify`: FAIL, если все таски этапа DONE, а этап не помечен «✅ ЗАКРЫТ»; если этап помечен, а таски не все DONE; если «Продолжение с новой сессии» содержит номер этапа.
- `TASKS.md` переведён в единый табличный формат всех этапов (машиночитаемость); закрытие отмечается только в `DEVELOPMENT_PLAN.md` («Закрытие этапа» — обязательный порядок); правило добавлено в `AGENTS.md`; решение D-011.

### Этап 1: TASK-013 — CI/checks (`make verify`, DONE)
- `make verify` = `fmt-check` (gofmt -l) + `backend-check` (go vet + go test) + `frontend-check` (npm ci + oxlint + tsc + vite build) + `docker compose config -q`; первый прогон выявил 5 неотформатированных файлов → `gofmt -w` → прогон **exit 0**.
- Go-тесты: `internal/httpapi` (health `{"status":"ok"}`, SPA index.html, /api/* → 404 формата §26) + `internal/seed` (bcrypt cost 12, round-trip, валидация пароля).
- README/TEST_PLAN обновлены фактическими командами.

### Этап 1: TASK-012 — Seed (DONE)
- `backend/internal/seed` + `cmd/seed` (pgx/v5, x/crypto): 4 товара (§11.2, цены без пересчёта, vat=NULL), 3 тарифа-заглушки, 8 settings-ключей (ON CONFLICT DO NOTHING), admin из `ADMIN_INITIAL_PASSWORD` (bcrypt cost 12, только если admins пуст).
- Идемпотентность: повторный seed → 0 добавленных строк; ручная правка данных не перезатирается; без пароля/короче 12 символов — понятные ошибки.
- Проверено на чистой БД: счётчики 4/3/8/1, цены 220000/250000/220000/260000, hash `$2a$12$…`; unit-тесты bcrypt+валидации (3 шт.) — зелёные; БД удалена.

### Этап 1: TASK-011 — Migrations: initial (DONE)
- `migrations/000001_init.up.sql|down.sql`: 11 таблиц + индексы + триггеры `updated_at` — DDL 1:1 с `docs/DATABASE.md` §4 (машинный `diff` пуст, 158 строк).
- Раннер `backend/cmd/migrate` (golang-migrate v4.20.1): `up|down|down-all|version`, `ErrNoChange`/`ErrNilVersion` → понятный лог; Makefile: `migrate-up/down/down-all/version` (DATABASE_URL из `.env` или dev-дефолт localhost:5433).
- Проверки на чистой БД: up → 11+`schema_migrations`, version=1 dirty=false; повторный up — no-op; down/down-all → чисто; после финальной форматной правки — полный цикл повторён (PASS).
- Нюанс: `make` требует login-shell в WSL для `go` в PATH (либо PATH явно); в CI учесть.

### Этап 1: TASK-010 — Скелет монорепо + Docker (DONE)
- Backend (Go 1.27.1, stdlib): `cmd/server`, `internal/config` (env §35), `internal/httpapi` (`GET /api/health` → `{"status":"ok"}`, recover/лог в формате ошибок §26, SPA-статика для prod D-002); `go build` + `go vet` — чисто.
- Frontend: Vite 8.3 + React 19 + TS 7.0.2, минимальная страница, proxy `/api` → backend, `npm ci && npm run build` — PASS (lockfile закоммичен).
- Docker: `docker/Dockerfile.backend` (multi-stage: frontend → Go → alpine, статика внутри), `Dockerfile.frontend` (dev), `docker-compose.yml` (postgres+backend+frontend), `docker-compose.prod.yml` (2 контейнера, mem-limit, restart, log-ротация — D-002).
- Makefile (help/up/down/logs/up-prod/down-prod/build-*/verify), `.env.example` (§35), `migrations/.gitkeep`.
- Проверки: dev-стек up → postgres healthy, health `{"status":"ok"}`, frontend 200; prod-образ → index.html + health + 404 JSON на `/api/*`; всё остановлено/удалено (`down -v`).
- Нюансы: порты 5432/80 на dev-машине заняты чужими контейнерами `aviparts-*` → dev-Postgres проброшен на **5433** (README/ENVIRONMENT); в WSL доустановлен **Node 24.21.0** для `make verify`.

### TASK-003 — Версии и тулинг (DONE)
- Go 1.27.1 (WSL) — подтверждён; PostgreSQL `postgres:17-alpine` = **17.11**, smoke `SELECT version()` PASS (контейнер удалён).
- TS-тулинг: temp Vite-проект на **TypeScript 7.0.2** + Vite 8.3.0 + @vitejs/plugin-react 6.1.1 + React 19.2.8 — `tsc -b && vite build` PASS; fallback 5.9.x не нужен, D-001 обновлён.
- ENVIRONMENT.md: таблица фактических проверок версий на 2026-09-14.

### TASK-002 — Контракты заморожены (DONE)
- `docs/DATABASE.md`: 11 таблиц (9 §23 + `admin_sessions` + `review_photos`), полный DDL (PK/FK/UNIQUE/NOT NULL/CHECK/индексы/триггер `updated_at`), seed (4 товара §11.2, 3 тарифа-заглушки, settings-ключи, админ из env), правила миграций/отката.
- `docs/API.md`: 33 endpoint-секции (публичные + 24 admin), единый формат ошибок §26 (11 кодов + HTTP + details), замороженные формулы расчёта (D-009), лимиты/валидация/rate limits, cookie-сессия (D-010).
- Новые решения: D-009 (цена за 1 м²; позиция = area × price, quantity = ceil(area×шт/м²)), D-010 (серверные сессии в БД).
- Проверки: 11 CREATE TABLE; `float`/RUB отсутствуют вне запретов; оба файла помечены «заморожено».

### TASK-001 — Репозиторий/реестр/шаблон (DONE)
- Создан `docs/ARCHITECTURE.md` (структура монорепо §4, слои Clean Architecture, потоки данных, деплой D-002, индекс решений).
- README: добавлена ссылка на ARCHITECTURE.md; `_TEMPLATE.md` дополнен секциями §51 (skills/тесты).
- Сверка реестра: 40 ID TASKS.md == DEVELOPMENT_PLAN.md (diff пуст).

## 2026-09-13 — Сессия 1 (планирование + среда)

### Сделано
- Изучено ТЗ `gabbro_complete_spec_v3.md`, согласована оркестрация и бюджет контекста ≤ 200–250k токенов (D-007).
- Создан план этапов/тасков (TASKS.md, DEVELOPMENT_PLAN.md), шаблон брифа, TEST_PLAN.md, AGENTS.md, SKILLS.md.
- Решения зафиксированы в DECISIONS.md (D-001…D-008): BYN-only, money minor, seed-дефолты тарифов/контактов с правкой в админке, адаптация оркестрации, разрешение противоречий ТЗ.
- Окружение: Docker найден в WSL2 (29.5.3/comp v5.1.4), среда задокументирована (ENVIRONMENT.md).
- SSH: создан ключ `~/.ssh/id_ed25519_proxsmax`, добавлен alias `proxsmax` в `~/.ssh/config`.

### VPS (TASK-000, DONE)
- На Proxmox (pve, 192.168.100.21) создана **VM 170 proxsmax** (НЕ LXC): Debian 13 (trixie) из cloud-образа, 1 core / 1024 MB / 10 GB thin (динамический), статический IP 192.168.100.170.
- Исправлены две проблемы первого бутa: `--nameserver` списком ломал netplan (фикс: одно значение 1.1.1.1), `size=10G` не применялся на импортированном диске (фикс: `qm resize 170 scsi0 10G`); после reboot cloud-init done, диск 10G.
- Установлено на VPS: Docker 29.8.0 + Compose v5.5.1 (daemon.json: лог-ротация 10m×3), git, curl, ca-certificates; TZ Europe/Minsk; hello-world OK.

### Установлен Go 1.27.1 (2026-09-13, дополнение к сессии)
- Скачан с go.dev (sha256 сверен с официальным), распакован в `/usr/local/go`.
- Нюанс: default user WSL — `riper`, не root → установка через `sudo` (первая попытка упала с Permission denied для `/usr/local/go`).
- PATH: `/etc/profile.d/go.sh` (`export PATH="$PATH:/usr/local/go/bin"`); проверено `go version go1.27.1 linux/amd64`, GOROOT/GOPATH корректны, hello-world компилируется и запускается.

### Проблемы / на заметку
- 192.168.100.170 была недоступна из Windows-сети до создания VM; теперь проверено — `ssh proxsmax` работает.
- Docker/Postgres в Windows PATH отсутствуют — работа через WSL.
- На VPS не настроен firewall (ufw) — задача деплоя (TASK-103).

## 2026-09-14 — Сессия 3 (Этап 2: TASK-020…022)

### Этап 2: TASK-020 — config/log/error/middleware (DONE)
- `config.Load()`: валидация обязательных полей (`DATABASE_URL`, `SESSION_SECRET` в production), `LOG_LEVEL` (debug/info/warn/error).
- Логирование: `setupLogger` в `cmd/server` — JSON в production, text в dev, уровень из `LOG_LEVEL`; slog с `request_id` во всех middleware.
- Middleware: `RequestID` (12 bytes base64url), `SecurityHeaders` (nosniff, DENY, referrer-policy), `CORS` (dev-only, localhost), `Recover` (паника → 500 JSON §26), `RequestLogger` (method/path/status/duration/request_id).
- Router: `GET /api/products`, `GET /api/products/{id}`, catch-all `/api/` → 404 JSON §26; `NotFoundAPI` middleware удалён в пользу явного handler в ServeMux (избежание двойной записи тела).
- Unit-тесты: `config_test.go` (defaults, missing DATABASE_URL, production без SESSION_SECRET); `handlers_test.go` обновлён под новую сигнатуру `Dependencies`.

### Этап 2: TASK-021 — money-тип (DONE)
- `backend/internal/domain/money.go`: `Money` как value-object над `int64` (minor units), `NewFromMinor`, `Add`, `Equal`.
- `HalfUpMultiply(factor float64) Money` — округление half-up (0.5 от нуля) для `area × price_byn_minor` (§4); реализовано через `math.Floor/Ceil`, не `float64` для хранения.
- Unit-тесты `money_test.go`: сложение, half-up (1.5→2, 1.49→1, 1.51→2, пример §5.4 220000×12.5=2750000), равенство, отрицательные (полнота).

### Этап 2: TASK-022 — products API + интеграционные тесты (DONE)
- Domain: `Product`, `ProductImage` в `domain/product.go`.
- Repository (порт): `repository/product.go` (`ListActive`, `GetByID`).
- Postgres-адаптер: `postgres/product.go` — JOIN с `product_images`, сканинг в срез с группировкой по product_id.
- Usecase: `usecase/product.go` — `ListActive` (публичный каталог), `GetPublic` (только active).
- Handlers: `GET /api/products` (список, DTO с `/uploads/` prefix), `GET /api/products/{id}` (404 для неактивного/несуществующего, 400 для нечислового id).
- Интеграционные тесты: `postgres/product_test.go` против реальной PostgreSQL (test DB `gabbro_test` на localhost:5433); миграции up/down через `testhelper/postgres.go`, `TRUNCATE` между тестами; проверены `ListActive` (только active + images), `GetByID` (включая inactive), missing → nil.
- `cmd/server` обновлён: pgxpool, wire dependencies → router.
- Все тесты зелёные: `config`, `domain`, `httpapi`, `postgres`, `seed` (9 тестов total); `go vet` чисто; `gofmt` чисто; `make verify` PASS.

## 2026-09-14 — Сессия 4 (Этап 3: TASK-030…032, frontend: каркас + каталог + главная)

### Процесс/инфраструктура тестов (D-012)
- Роутинг: `react-router-dom` v7 (BrowserRouter + Routes, общий `Layout` с Header/Footer, NotFound-страница).
- Тестовый контур frontend: **Vitest 5 + @testing-library/react 16 + jsdom 30** (+ jest-dom), `npm test -- --run` добавлен в `make frontend-check`/`verify`. Итого **47 тестов**.
- Решение D-012 зафиксировано; ARCHITECTURE/TEST_PLAN/README обновлены.

### Этап 3: TASK-030 — Каркас SPA (DONE)
- Структура feature-sliced: `src/app` (App/AppRoutes/Layout), `src/pages` (Home/Catalog/NotFound), `src/features/catalog`, `src/shared` (api, ui, lib, content).
- `shared/api/client.ts` — типизированный fetch + единый парсер ошибок §26 (ApiError, коды, details; NETWORK_ERROR для транспортных сбоев); типы DTO продуктов §5.2.
- Header (навигация Главная/Каталог, телефон), Footer (контакты из данных), стайл-гайд в `index.css` (адаптив, focus-visible, prefers-reduced-motion).

### Этап 3: TASK-031 — Каталог + калькулятор площади (DONE)
- `CatalogPage`: states loading/error/empty/ready; `GET /api/products` через api-клиент; повтор при ошибке.
- `ProductCard` §8: размер/толщина (парсер `size_mm`), шт/м², кг/м², цена BYN за м² (формат из minor-копеек, целочисленно), описание, фото (фолбэк — seed-иллюстрация).
- `AreaCalculator`: превью `quantity=ceil(area×pcs)`, `weight=round_half_up(area×w,3)`, `line_total=round_half_up(area×price,коп.)` — `shared/lib/calc.ts` на целочисленной арифметике; валидация ввода (0/отрицательная/NaN/Infinity/>100000/≤3 знаков).

### Этап 3: TASK-032 — Главная (контент из данных, DONE)
- Все блоки §7 из типизированных модулей данных `shared/content/{site,home}.ts` (hero, преимущества, физ-мех свойства, галерея, CTA), контакты — seed-значения §44.
- CTA «Перейти в каталог» → `/catalog`; CTA связи → телефон/`#contact`; 3 seed-иллюстрации SVG (`public/images/*.svg`) как заменяемые артефакты.

### Проверки этапа 3
- Vitest 47/47 зелёные (расчёты §4/пример §5.4, инварианты §40, api-клиент §26, роутинг, каталог с моками fetch, главная из данных); oxlint/tsc/vite build — PASS.
- Реальный smoke: postgres fresh → migrate → seed → backend → `GET /api/products` = 4 товара с полями, совпадающими с типами frontend (220000/250000/220000/260000); `product/1` → 200, `product/999` → 404; стек остановлен и удалён (`down -v`).
- Контракты API/DATABASE не менялись; backend не менялся.

## 2026-09-14 — Сессия 5 (Этап 4: TASK-040…041, корзина + серверный пересчёт)

### Этап 4: TASK-040 — Store корзины (localStorage, DONE)
- `shared/lib/cartStore.ts`: состояние `{product_id, area_m2}` (формат items API.md §5.4) + localStorage `gabbro.cart.v1`, лимит 50, addItem/setArea/removeItem/clearCart, отбраковка невалидных записей (0/отрицательная/NaN/Infinity/>100000/4 знака), синхронизация вкладок (storage event), React-хук `useCartItems` (useSyncExternalStore). Цены/веса/названия/тарифы в хранилище **не** записываются — подмена цены структурно невозможна (§40, D-004, D-013).
- `pages/CartPage.tsx` + `features/cart/**` (api, CartLine, summarizeCart): `/cart` states loading/error/empty/ready, живой `GET /api/products`, редактирование площади с валидацией, превью кол-во/вес/стоимость по §4, удаление/очистка, итоги Σ площадь/штуки/вес/сумма, пометка недоступных позиций (в итоги не входят).
- Каталог: кнопка «Добавить в корзину» (только при валидной площади) в AreaCalculator; Header — ссылка «Корзина» с бейджем числа позиций; роут `/cart`; `parseSizeMm` перенесён в `shared/lib` (общий для каталога и корзины); CSS корзины + мобильная раскладка.
- Тесты: store 13, итоги 5, CartPage 7, add-to-cart в каталоге, роут/бейдж; итого **76 фронтенд-тестов**, oxlint/tsc/vite build — PASS.

### Этап 4: TASK-041 — Серверная валидация/пересчёт корзины (DONE)
- `domain/cart.go`: `CartItemInput` (только product_id+area_m2), `ValidateCartItems` (1…50, дубли, площадь §9: 0/отрицательная/NaN/Inf/>100000/4 знака), `CalcCartLine` (формулы §4 целочисленно после валидации), `SummarizeCart` (суммы в тысячных без float-шума), `ValidationError` (details §26).
- `domain/money.go`: `Money.MultiplyFraction(num, den)` — целочисленное half-up умножение (аналог клиентского divRoundHalfUp).
- `usecase/cart.go`: `CartUsecase.Recalculate` — валидация → `GetByIDs` → проверка `is_active` → пересчёт; несуществующий/неактивный товар → `ValidationError` без раскрытия (§5.4).
- `repository`/`postgres`: `GetByIDs` — один запрос `id = ANY($1::bigint[])` (включая неактивные, пустой вход → nil).
- Тесты: domain (валидация/формулы/суммы, пример §5.4 1513 шт/1537.5 кг/2750000 коп), usecase на fake-репозитории (цена всегда из «БД» — повторный пересчёт после UPDATE меняет итог; ошибки не маскируются), integration против реальной PostgreSQL `gabbro_test` (цена из БД, неактивный/несуществующий товар, две позиции 5 350 000 коп/4127.5 кг). Публичные endpoints не добавлялись: quote/orders подключат сервис на этапах 5–6 без изменения замороженного API.md (D-013).
- `go vet`, `gofmt`, `go test ./...` — PASS (все пакеты, включая postgres integration).

### Проверки этапа 4
- Frontend: 76/76 Vitest, lint/typecheck/build — PASS; backend: gofmt/vet/все Go-тесты (unit+integration) — PASS; `make verify` — PASS (docs-check, gofmt, vet+tests, npm ci/lint/typecheck/test/build, compose config).
- Контракты API.md/DATABASE.md не менялись; решение D-013 (корзина: клиентский store + серверный CartUsecase) и индекс ARCHITECTURE обновлены; TEST_PLAN дополнен unit/integration-строками корзины.
## 2026-09-14 — Сессия 6 (Этап 5: TASK-050…053, доставка)

### Решение D-014 — доставка через backend (подтверждение D-006/D-013)
- Маршрут (OSRM) и геокодинг (Nominatim) — только с сервера; фронтенд не ходит во внешние API (§13.4/§15). Контракт дополнен аддитивно §5.10 `GET /api/delivery/geocode` (API.md v1.1, D-014); quote/orders — без изменений.
- Rate limit 60/ч/IP для quote и geocode (§8) — in-memory `httpapi/ratelimit.go` (single instance, D-002).

### Этап 5: TASK-050 — Delivery engine (DONE)
- `domain/delivery.go`: `Coordinates.IsValid` (§9), `DeliveryTariff`, `SelectTariff` (активный, min `max_weight_kg`, tie → `sort_order`, затем `id`), `MaxTariffWeight`, `DistanceCentiKm` (half-up, 10425 м → 10.43), `CalcDeliveryTotalMinor` (`Money.MultiplyFraction`, целочисленно), `OverweightError`.
- `repository/delivery.go` + `postgres/delivery.go` (`ListActive`, сортировка `max_weight_kg, sort_order, id`; integration против реальной PostgreSQL, неактивные исключены).
- `usecase/delivery.go`: `Quote` — валидация координат → пересчёт корзины → тарифы → проверка веса (перегруз → `OVERWEIGHT` без вызова OSRM) → маршрут через `platform.Router` → расчёт. `platform/platform.go`: порты `Router`/`Geocoder`, `UnavailableError{Cause}`.
- Тесты: пример §5.4 сходится (До 5 т, 10.42 км → 11563/2761563); OVERWEIGHT не вызывает внешний API; ошибка OSRM пробрасывается без цены.

### Этап 5: TASK-051 — OSRM-клиент + POST /api/delivery/quote (DONE)
- `platform/osrm`: GET `{OSRM_URL}/route/v1/driving/lon,lat;lon,lat?overview=false…`, timeout из env (default 5 c), in-memory кэш по паре координат (TTL 10 мин, cap 2048), валидация координат; `HTTP ≠200`/битый JSON/`code≠Ok`/пустые routes/таймаут → `EXTERNAL_SERVICE_UNAVAILABLE {service:"osrm"}`.
- `httpapi/delivery.go`: `POST /api/delivery/quote` — DTO §5.4 (currency BYN, lines, products_total_minor, total_weight_kg, distance_km, transport, delivery_total_minor, total_minor), тело до 256 KiB, маппинг ошибок §26 (VALIDATION_ERROR/OVERWEIGHT 422/EXTERNAL_SERVICE_UNAVAILABLE 502/RATE_LIMITED 429).
- `httpapi/ratelimit.go`: скользящее окно по IP, `Retry-After`, тест 61-й запрос → 429.
- Smoke на реальном OSRM: quote 12.5 м², Борисов→точка Б 17.02 км, «До 5 т», доставка 12553, итог 2762553; 422 (перегруз) и 400 (координаты) — по контракту.

### Этап 5: TASK-052 — Nominatim-клиент + GET /api/delivery/geocode (DONE)
- `platform/nominatim`: `search?q=…&format=jsonv2&limit=5&accept-language=ru`, обязательный `User-Agent` (env), timeout, кэш (TTL 24 ч), пустой ответ → `[]`, битые записи отбрасываются; сбой → `502 {service:"nominatim"}`.
- `usecase/geocode.go`: валидация `q` 3…200 → `ValidationError`; `httpapi/geocode.go`: `GET /api/delivery/geocode` (API.md §5.10), пустой список → `200 {items:[]}`, rate limit 60/ч.
- Smoke на реальном Nominatim: «Борисов» → 5 кандидатов с display_name.

### Этап 5: TASK-053 — Leaflet UI (DONE)
- `npm i leaflet@1.9.4 @types/leaflet@1.9.20` (в lockfile); страница `/delivery` + пункт меню «Доставка», ссылка «Рассчитать доставку» в корзине.
- `features/delivery/**`: `config.ts` (склад — точка А из `VITE_WAREHOUSE_LAT/LON` + тайлы OSM, §13.2), `DeliveryMap` (Leaflet+OSM: клик → точка Б, склад-маркер), `DeliveryCalculator` (поиск адреса → `geocode`, кандидаты; «Рассчитать доставку» → `quote`; отображение расстояния/транспорта/стоимости; OVERWEIGHT/502/VALIDATION — понятные сообщения без цены, §40).
- `shared/api`: `apiPost`, типы `DeliveryQuote`/`GeocodeResult`/`CartQuoteItem`/`Destination`.
- Корзина → `/delivery` (доступные позиции `{product_id, area_m2}`; недоступные не передаются, D-013).
- Тесты: 22 новых (карта с моком leaflet — инициализация/клик/очистка; калькулятор — точка/адрес/OVERWEIGHT/502; api; DeliveryPage; ошибки без цены); итого **98 frontend-тестов**, oxlint/tsc/vite build — PASS.

### Проверки этапа 5
- Backend: `gofmt -l`, `go vet ./...`, `go test ./...` (unit + integration `gabbro_test`) — PASS; smoke на реальных внешних API — PASS (quote/geocode/422/400).
- Frontend: lint/typecheck/98 Vitest/build — PASS; `make verify` — PASS (docs-check согласовал DONE-таски и пометку «ЗАКРЫТ»).
- Контракты: API.md дополнен аддитивно (§5.10, D-014); существующие DTO/формулы/endpoint'ы не менялись.

## 2026-09-14 — Сессия 7 (Этап 6: TASK-060…063, заказы + checkout + E2E)

### Решения D-015/D-016
- D-015: E2E главного сценария §39 на этапе 6 покрывает публичную часть (каталог→заказ→номер→БД); admin-часть — E2E этапа 7. Внешние API в E2E — локальные заглушки (детерминизм).
- D-016: `POST /api/orders` — одна транзакция orders+order_items, снапшот из Quote, retry коллизии `order_number` (до 5), уведомление админу асинхронно (`platform/mailer`: SMTP из env; без `SMTP_HOST` — лог), 413 для тела > 256 KiB.

### Этап 6: TASK-060 — Order domain (DONE)
- `domain/order.go`: `OrderStatus` + замороженные переходы §7 (`CanTransitionTo`/`IsTerminal`), `OrderCustomer`/`ValidateCustomer`/`NormalizePhone` (§9: имя 2…100, телефон → «+»9–15 цифр, email ≤254 с @, адрес 5…500, комментарий ≤2000), `Order`/`OrderItem`/`OrderItemFromCartLine` (снапшот §17), `GenerateOrderNumber` (crypto/rand, `GBR-YYYYMMDD-XXXXXX`, `IsValidOrderNumber`).
- Unit: все переходы/терминальные/невалидные, нормализация телефона (5 валидных/5 невалидных), валидация полей (12 кейсов), 1000 уникальных номеров, снапшот позиции §5.4 (1513 шт/1537.5 кг/2750000).

### Этап 6: TASK-061 — POST /api/orders + персистенция (DONE)
- `repository/order.go` (`Create` — одна транзакция, `GetByID`/`GetByNumber`, `ErrOrderNumberCollision`); `postgres/order.go` (INSERT с явными кастами numeric, pgcode 23505 → коллизия, RETURNING id/created_at/updated_at).
- `usecase/order.go`: валидация §9 → `DeliveryUsecase.Quote` (один пересчёт: цены из БД + тариф из БД + OSRM) → снапшот → retry номера → асинхронное уведомление (§18); `platform.Notifier` + `platform/mailer`.
- `httpapi/orders.go`: `POST /api/orders` (лимит 20/ч/IP), DTO 201 по §5.5, 400/413/422/429/502/500 через единый маппинг §26; роутер/main обновлены.
- Тесты: usecase (контракт §5.5, 2 коллизии→успех, валидация без записи, 502 без заказа, ответ < 200 мс при медленном mailer), httpapi (201-контракт, 400 с details, OVERWEIGHT 422, 502 без цены, 413, 429 на 21-м), integration против реальной PostgreSQL (создание/чтение по id и номеру, снапшот после UPDATE цены — старый заказ неизменен, новый по новой цене, коллизия → откат, каскад order_items).
- Smoke: migrate+seed+сервер+curl → 201 `GBR-20260914-8ZVTFP` (2750000/11563/2761563, 10.42 км, 1537.5 кг); строки orders/order_items в БД; при недоступном OSRM — 502 без заказа.

### Этап 6: TASK-062 — Checkout UI (DONE)
- `shared/api/types.ts` (аддитивно: `OrderRequest`/`OrderResponse`/`OrderLine`), `features/checkout/api.ts` (`createOrder`), `lib/validateOrder.ts` (зеркало §9), `lib/orderError.ts` (OVERWEIGHT/502/429/VALIDATION без «ложной» цены), `components/CheckoutForm.tsx` (итог §16 + форма + submit + success).
- `pages/CheckoutPage.tsx`: загрузка товаров, карта/адрес → quote (сервер) → форма → экран «Заказ оформлен» с номером, очистка корзины; `DeliveryCalculator` — опциональные `onQuoteChange`/`onDestinationChange`/`checkoutHref` (CTA «Перейти к оформлению»); маршрут `/checkout`; ссылки из корзины и доставки.
- Тесты: +16 (api, валидация, ошибки, форма: валидация/успех/502/OVERWEIGHT/блокировка, страница: пустая корзина/без quote/полный цикл/недоступная позиция), всего **134 Vitest** — PASS; oxlint/tsc/build — PASS.

### Этап 6: TASK-063 — E2E-инфраструктура + главный сценарий §39 (DONE)
- `e2e/`: Playwright 1.63 (chromium в WSL) + `pg`; конфиг (baseURL :5173); `scripts/external-stubs.mjs` (OSRM 10.42 км; Nominatim кандидаты; lat<53 → 500); `scripts/run-e2e.sh` (postgres→migrate→seed→stubs→backend-бинарник→vite→playwright, trap-уборка); цель `make e2e`.
- Тесты: (1) главный сценарий §39 публичная часть — каталог→12,5 м²→корзина (1 513 шт/1 537,5 кг)→Борисов→маршрут→27 615,63 BYN→оформление→номер `GBR-…`→проверка orders/order_items в БД; (2) ошибка OSRM→502 без цены, заказ не создан (§40). Прогон `make e2e` — 2 passed.

### Проверки этапа 6
- Backend: gofmt/vet/`go test ./...` (unit+integration) — PASS; смоук заказа — PASS. Frontend: lint/typecheck/134 Vitest/build — PASS. E2E: 2 passed. `make verify` — PASS.
- Контракты API.md/DATABASE.md не менялись (реализация строго по §5.5/§7/§9 и DATABASE §2.5/§2.6).

## 2026-09-14 — Сессия 8 (Этап 7: TASK-070…073, admin: auth, товары, заказы, тарифы/настройки)

### Решения D-017/D-018
- D-017: admin-auth — bcrypt + фиктивный хэш для несуществующего логина, токен 32 байта → SHA-256 в `admin_sessions`, TTL 12 ч, cookie HttpOnly/SameSite=Lax/Secure в prod; CSRF — обязательный same-origin `Origin` для admin-мутаций (в dev — localhost, т.к. Vite-прокси меняет Host); rate limit login 10/15 мин/IP; настройки — замороженные 8 ключей с валидацией типов, публичный `GET /api/settings/public`.
- D-018: uploads — `UPLOADS_DIR` (default `./uploads`), UUID-имена, MIME по сигнатуре (jpeg/png/webp), лимиты 10/5 MiB, статика `/uploads/` только изображений; E2E админки дополняет §39 (D-015) и сбрасывает admins перед seed для детерминированного login.

### Этап 7: TASK-070 — Admin auth (DONE)
- `domain.Admin`/сессии (токен, SHA-256, TTL 12 ч), `repository.AdminRepository` + `postgres` (create/get/touch/delete/expired, каскад), `usecase.AdminAuthUsecase` (login/logout/authenticate, timing-защита, очистка истёкших).
- `httpapi`: `POST /api/admin/login` (§6.1, cookie по §2, 401 единым сообщением, 429), `POST /api/admin/logout` (§6.2), `GET /api/admin/me` (§6.3), middleware `adminAuth` (401 для всех admin кроме login), `requireSameOrigin` (403), `registerAdminRoutes`.
- Тесты: domain-валидация/токены; usecase (успех/неверный пароль/несуществующий логин/expiry/logout); integration (сессии в `gabbro_test`, каскад); httpapi (cookie-флаги Lax/HttpOnly/Max-Age, Secure в prod, 401/403/429, rate limit).

### Этап 7: TASK-071 — Dashboard + товары CRUD + изображения (DONE)
- `domain.ProductInput/Patch` + валидация §24; `repository.AdminProductRepository` + `DashboardRepository`; postgres-адаптеры (пагинация/q/is_active, 409 по 23503, images, dashboard-счётчики + 5 последних).
- `platform/filestore`: сигнатурная проверка, uuid-имена, best-effort delete с защитой от traversal; `UPLOADS_DIR` в config/.env.example; статика `/uploads/` (только изображения, без листинга).
- `httpapi/admin_products.go`: dashboard §6.4, CRUD §6.5–6.9, upload/delete изображений §6.10–6.11 (413/415/404); SPA-shell (`/admin`, guard, layout), dashboard, список товаров (поиск/фильтр/деактивация/удаление), форма create/edit с деньгами в minor, загрузка изображений.
- Смоук выявил баг: `/uploads/` без `StripPrefix` → 404; исправлено + тест `uploads_test.go` (отдача картинки, отказ txt/листинга/traversal).

### Этап 7: TASK-072 — Заказы (DONE)
- `repository.AdminOrderRepository` + postgres (фильтр status/q по номеру/имени/телефону/email, `created_at DESC`, total; `UpdateStatus` → updated_at); `usecase.AdminOrderUsecase` (валидация статуса, переходы §7).
- `httpapi/admin_orders.go`: §6.12 (список/фильтры/пагинация), §6.13 (полный DTO со снапшотом), §6.14 (200 {id,status,updated_at}, 400 c details, 404); SPA `/admin/orders` (фильтр/поиск/пагинация) и `/admin/orders/:id` (кнопки только допустимых переходов).

### Этап 7: TASK-073 — Тарифы + настройки (DONE)
- `domain.DeliveryTariffInput/Patch` и `domain.Settings` (8 ключей, типы/диапазоны, messengers http(s)); `AdminDeliveryTariffRepository` + `SettingsRepository` + postgres-адаптеры; `usecase.AdminTariffUsecase`/`AdminSettingsUsecase`.
- `httpapi/admin_settings.go`: CRUD тарифов §6.18–6.21, настройки §6.22–6.23 (partial, неизвестный ключ → 400, ответ — полный набор), публичный `GET /api/settings/public` §5.9; SPA `/admin/tariffs` (CRUD + активность) и `/admin/settings` (контакты/склад/мессенджеры).

### Этап 7: TASK-070…073 — E2E админки (DONE в составе этапа)
- `e2e/tests/admin.spec.ts`: заказ через API заглушечного стека → `/admin` (guard→login) → dashboard → поиск заказа → карточка → new→confirmed → проверка БД → logout. `make e2e` — **3 passed** (2 публичных + admin).
- `run-e2e.sh`: `TRUNCATE admins CASCADE` перед seed — детерминированный пароль для login (seed идемпотентен и не перезатирает существующего админа).
- Реальный смоук `tmp/smoke-admin.sh` (curl): 17/17 PASS — login/401/CSRF 403/dashboard/товары CRUD/upload 415-и-статика/тарифы CRUD/settings+public/logout.
- Попутно: `e2e` добавлен в `.PHONY` (иначе `make e2e` пропускается из-за одноимённого каталога).

### Проверки этапа 7
- Backend: `gofmt`/`go vet`/`go test ./...` (unit + integration `gabbro_test`: sessions, admin products/orders/tariffs/settings, dashboard) — PASS.
- Frontend: lint/typecheck/**178 Vitest**/build — PASS (admin shell/guard/login/dashboard/products/orders/tariffs/settings + money-ввод, всего +44 теста к этапу 6).
- E2E: `make e2e` — 3 passed; смоук admin — 17/17 PASS. `make verify` — PASS.
- Контракты API.md/DATABASE.md не менялись (реализация строго по §2/§5.9/§6/§7). `GET /api/admin/contact-messages` §6.24 — на этап 9 вместе с формой обратной связи.

## 2026-09-14 — Сессия 9 (Этап 8: TASK-080…082, отзывы + uploads)

### Этап 8: TASK-080 — Reviews API (DONE)
- `domain/review.go`: `ReviewStatus` (pending/approved/rejected §19), `Review`/`ReviewPhoto`, `ValidateReviewInput` (name 2…100, телефон «+»9–15 цифр через `NormalizePhone`, rating 1…5, text 10…2000 — API.md §9, зеркало CHECK DATABASE §2.7).
- `repository/review.go` + `postgres/review.go`: `ListApproved` (только approved, created_at DESC, пагинация + total), `Create` (всегда pending), `AddPhotos` (batch, UNIQUE file_path), `GetByID`/`List`/`Moderate`/`Delete`; сканирование с группировкой фото по review_id.
- `usecase/review.go`: `Create` — валидация → max 5 фото → сохранение через filestore (`reviews/<uuid>.<ext>`) → БД; при ошибке БД файлы удаляются best-effort (без сирот); `ListApproved`.
- `httpapi/reviews.go`: `GET /api/reviews` (DTO §5.6 без телефона), `POST /api/reviews` (multipart name/phone/rating/text/photos[]; MaxBytesReader 5×5 MiB + поля; per-file LimitReader 5 MiB+1 → 413; `DetectImageMIME` → 415; rate limit 5/час/IP → 429), ответ 201 `{id, status:"pending"}`. Роутер/main обновлены.
- Frontend: `features/reviews/**` (types/api/lib validateReview §9 + errors §26), `ReviewsPage` (`/reviews` — список approved + форма), `ReviewForm` (клиентская валидация, до 5 фото jpeg/png/webp ≤5 MiB, success «отправлен на модерацию»), `ReviewsList` (текст как текст — XSS-safe §20, фото lazy), навигация «Отзывы»; в `shared/api/client.ts` добавлен `apiUploadFiles` (несколько файлов в `photos[]`, единый парсер §26).

### Этап 8: TASK-081 — Модерация (DONE)
- `usecase/admin_review.go`: `List` (pending|approved|rejected|all|«» ; неизвестный статус → 400), `Moderate` (approve/reject только из pending; повтор → `ErrReviewAlreadyModerated` → 409 `{"reason":"already_moderated"}`), `Delete` (best-effort удаление файлов фото).
- `httpapi/admin_reviews.go`: `GET /api/admin/reviews` (default pending, status=all без фильтра; DTO §6.15 с phone/moderated_at), `PATCH /api/admin/reviews/{id}` (200 `{id,status,moderated_at}`, 400/404/409), `DELETE /api/admin/reviews/{id}` → 204 (каскад photos). Все под adminAuth + requireSameOrigin (401/403).
- Frontend: `AdminReviewsPage` (`/admin/reviews`) — фильтр по статусу, approve/reject (409 → сообщение + reload), удаление; пункт «Отзывы» в админ-навигации; `features/admin` api/types дополнены.

### Этап 8: TASK-082 — Uploads (DONE)
- Filestore-тесты `TestStoreSaveReviewPhotos`: подкаталог `reviews/`, имя `uuid.ext`, mime по сигнатуре (не по заголовку), исполняемый скрипт → `ErrUnsupportedType`, изоляция products/reviews.
- POST /api/reviews: вредный файл → 415 и отзыв НЕ создаётся; >5 MiB → 413; 6 файлов → 400; лимиты из DATABASE §2.8 (CHECK mime/size) подтверждены integration-тестом.

### Проверки этапа 8
- Backend: `gofmt`/`go vet`/`go test ./...` (unit + integration `gabbro_test`: reviews create/photos/list/moderate/delete/cascade/CHECK) — PASS.
- Frontend: lint/typecheck/**206 Vitest**/build — PASS (+28 тестов к этапу 7: форма, валидация §9, фото-ограничения, api-клиент §5.7, список/XSS, страница, админ-модерация).
- E2E: `make e2e` — **6 passed** (+3 новых `reviews.spec.ts`: pending→не публикуется→approve→виден+статус в БД; вредный файл 415/413 без изменения счётчика; rejected не публикуется). `make verify` — PASS (docs-check согласовал закрытие).
- Контракты API.md/DATABASE.md не менялись (реализация строго по §2.7/§2.8/§5.6–5.7/§6.15–6.17/§8/§9/§19–20/§32, D-018).

## 2026-09-14 — Сессия 10 (Этап 9: TASK-090…093, публичные страницы + SEO + адаптив)

### Этап 9: TASK-090 — О нас / Контакты / форма обратной связи (DONE)
- Backend: `domain/contact.go` (`ValidateContactInput` §9: name 2…100, phone NormalizePhone «+»9–15, email ≤254 опционален с `position('@')>1` — зеркало CHECK §2.11, message 10…5000), `repository/contact.go` + `postgres/contact.go` (Create с RETURNING id/created_at, List DESC+пагинация+total), `usecase/contact.go`, `httpapi/contact.go`: `POST /api/contact` (§5.8: JSON ≤ 32 KiB → 413 с max_bytes, валидация → 400 details, rate limit 5/час/IP → 429, 201 `{id}`) и `GET /api/admin/contact-messages` (§6.24, за adminAuth + requireSameOrigin). Роутер/main собраны.
- Frontend: `features/contact/**` (types/api/validateContact §9/errors §26), `ContactForm` (клиентская валидация, пустой email → null, 429 → «Повторите через N с», success без ложного успеха), страницы `AboutPage` (`/about`, контент-модуль `shared/content/about.ts` §7) и `ContactsPage` (`/contacts`: телефон/email/адрес/склад из `GET /api/settings/public` §5.9 с **fallback на site-content**, форма §5.8), навигация §31 (+ «О нас»/«Контакты» в шапке и футере), админка `AdminContactsPage` (`/admin/contacts` §6.24: таблица DESC + пагинация + «—» для email null, пункт меню «Сообщения»).
- D-020.

### Этап 9: TASK-091 — SEO (DONE)
- `usePageMeta` (shared/lib): title/description/robots/canonical (абсолютный URL текущего маршрута)/OG (title/description/type/url/locale)/JSON-LD на каждой публичной странице; очистка при размонтировании, дублей нет. Главная — schema.org `LocalBusiness` + `makesOffer` (константа `homeJsonLd`).
- `frontend/public/robots.txt` (Allow, Disallow /admin|/api|/uploads, Sitemap) + `sitemap.xml` (6 URL, changefreq/priority; origin — dev-заглушка localhost:5173, замена одной строкой перед продом) — отдаются Vite и prod-статикой Go (проверено в dist).
- index.html: базовые meta description/robots/OG; все изображения уже с alt + loading=lazy (проверено: ProductCard/ReviewsList/галерея).
- Нюанс: `<link rel="canonical" href="/">` в index.html ломал `vite build` (EISDIR — vite:build-html трактует "/" как каталог-ассет) → canonical живёт только на страницах (D-019).

### Этап 9: TASK-092 — Адаптив + доступность (DONE)
- Бургер-меню на ≤760px (useMediaQuery + matchMedia): кнопка 44×44 с aria-label/aria-expanded/aria-controls, меню вертикальным столбцом, закрытие по Esc, клику по ссылке и смене маршрута; на desktop — обычный ряд (как раньше).
- Skip-link «Перейти к содержанию» (первый focus-элемент, ведёт на `#content`), глобальные `:focus-visible` (акцент-цвет; в шапке — светлый), `min-height: 44px` для навигации/телефона/инпутов форм на mobile, формы/карта/корзина не ломают layout (media ≤760px, карта 260px).

### Этап 9: TASK-093 — 404/500 + ошибки API в UI (DONE)
- 404 (`*`): код 404, текст, кнопки «На главную»/«В каталог», SEO-title с 404. 500: маршрут `/error` (ServerErrorPage) + `AppErrorBoundary` (ошибка рендера → страница 500 вместо белого экрана, сброс по смене маршрута).
- Аудит ошибок API §26: все публичные страницы показывают человекочитаемое сообщение + retry (было с этапов 3–8), добавлено единообразие для контакта; ложных данных нет (§40).

### Проверки этапа 9
- Backend: `gofmt`/`go vet`/`go test ./...` (unit: ValidateContactInput; httpapi: 201/400 details/413 max_bytes/429 ×5+1, §6.24 401/DESC/pagination/email null; integration: Create+List против PG, CHECK §2.11 — «телефон», «сообщение», «имя», «email с @ первым символом» отклоняются) — PASS.
- Frontend: lint (0 ошибок)/typecheck/**229 Vitest**/build — PASS (+23 теста: форма контакта, страницы about/contacts + fallback, usePageMeta (в т.ч. без дублей JSON-LD), бургер-меню, 404/500/ErrorBoundary, админ-сообщения).
- E2E: `make e2e` — **8 passed** (+2 новых `public-pages.spec.ts`: навигация §31 → /about → /contacts → форма → запись в `contact_messages` (телефон нормализован) ; 404 + title каталога + robots.txt/sitemap.xml). В `reviews.spec.ts` добавлена очистка отзыва по имени — прогоны идемпотентны. `make verify` — PASS (docs-check согласовал закрытие).
- Контракты API.md/DATABASE.md не менялись (реализация строго по §5.8/§6.24/§8/§9/§20/§28/§29/§31/§33, D-019/D-020).

## 2026-09-14 — Сессия 11 (Этап 10: TASK-100…104, аудит + security + документация + деплой)

### Этап 10: TASK-100 — Полный прогон чек-листа §42 (DONE)
- Прогон всех позиций: `make verify` (docs-check + gofmt + vet + go test + npm ci + oxlint + tsc + 229 Vitest + vite build + compose config) exit 0; интеграционные `go test -count=1` на свежей `gabbro_test` (9 пакетов ok, реальная БД); миграции на чистой `gabbro_audit` (up→version=1→no-op→12 таблиц→down-all→1→up), seed идемпотентен (4/3/8/1 → 0/0/0/0); dev-стек up (backend health, frontend/admin SPA 200); prod-образ (статика Go: / , /admin, robots, sitemap 200, /api/nope → JSON §26, security headers). E2E `make e2e` — **9 passed** (+1 мобильный регрессионный). Отчёт — **docs/AUDIT.md: 17/17 PASS**.
- **Найден и исправлен критический CSS-баг мобильной навигации (§29)**: базовое `.site-burger {display:none}` шло после `@media (max-width:760px)`, перекрывая его (равная специфичность, каскад) — на мобильных бургер был невидим, меню недоступно; jsdom/E2E-desktop этого не ловили. Базовый блок перенесён до media-запросов; добавлен `e2e/tests/mobile.spec.ts` (viewport 375×667: бургер виден, aria-expanded, Esc, нет горизонтального скролла).

### Этап 10: TASK-101 — Security review §27 (DONE)
- `scripts/security-check.sh` + `make security-check` (входит в `make verify`): 13 позиций §27 статически (SQL-параметризация — только $N и args, XSS — нет dangerouslySetInnerHTML, CSRF requireSameOrigin, CORS, rate limiting, MaxBytesReader, uploads/MIME по сигнатуре, HttpOnly/SameSite/Secure, headers, git-файлы/история/`.env.example`). Динамический смоук на dev-стеке: headers, 11-й login → 429, PATCH без/чужого Origin → 403, valid JSON 40 KiB → 413, CORS чужому Origin не отдаётся, /api/nope → §26. Отчёт — **docs/SECURITY.md: 13/13 PASS**, реальных секретов в git (включая историю) нет.

### Этап 10: TASK-102 — README + финальная документация (DONE)
- README переписан по §43: все 16 пунктов отдельными секциями (окружение/установка/.env/dev/Docker/миграции/seed/тесты/E2E/prod build/админ/бэкап/восстановление/архитектура/API/внешние сервисы) с фактическими командами; ссылки на AUDIT/SECURITY/DEPLOY.
- Бэкап/восстановление проверены на dev-БД: `pg_dump --format=custom` → DROP TABLE → `pg_restore --clean --if-exists` → 4/3/1 + version=1 на месте.

### Этап 10: TASK-103 — Деплой-плейбук (DONE)
- **docs/DEPLOY.md** — воспроизводимый плейбук (первичный деплой/обновление/бэкап/восстановление/откат/диагностика); **scripts/deploy/deploy.sh** (идемпотентен, режим обновления сохраняет .env; образ строится локально и переносится `docker save|ssh docker load` — тяжёлые билды не на VPS, D-002) + **scripts/deploy/backup.sh** (pg_dump custom, retention 7).
- Доработка `docker-compose.prod.yml` (прод-пробелы): volume `uploads:/app/uploads` (картинки переживают пересоздание) и loopback-порт postgres `127.0.0.1:5432` (миграции/seed с dev-машины через SSH-туннель).

### Этап 10: TASK-104 — Фактический деплой на proxsmax (DONE; сеть до 192.168.100.170 доступна с 2026-09-14)
- Сайт работает: http://192.168.100.170 — health ok, каталог (4 товара из БД), /admin 200, robots/sitemap 200, security headers; 2 контейнера `gabbro-prod-*` (postgres healthy), после `docker compose restart` сайт жив; миграции version=1, seed 4/3/8/1.
- Админка на проде проверена целиком: login → dashboard (счётчики) → admin products → me; CSRF 403 без Origin; cookie `admin_session` — HttpOnly/SameSite=Lax.
- ufw active (22/80/443); секреты — `/opt/gabbro/.env` (600) + админ-пароль `/root/gabbro-admin-password.txt` (600); cron-бэкап 02:05 (retention 7) + первый dump 40K; ENVIRONMENT.md обновлён (включая SSH-ключи WSL).
- **Прод-блокер найден и исправлен (админка не работала бы по HTTP)**: cookie `admin_session` имел `Secure` при `APP_ENV=production`, а сайт отдаётся по http — браузер не отправляет Secure-cookie через http. Исправлено: Secure только при фактическом TLS (`r.TLS != nil` или `X-Forwarded-Proto: https`, `isSecureRequest`) — по HTTP cookie без Secure, при подключении HTTPS-терминала Secure включится автоматически. Тесты: по HTTP без Secure, при TLS Secure, за терминатором Secure; контракт API.md и D-010 уточнены. Дополнительно: WSL не имел SSH-ключей для proxsmax — скопированы из Windows (~/.ssh).

### Проверки этапа 10
- Backend: gofmt/vet/`go test ./...` (включая интеграционные на живой БД) — PASS; frontend: oxlint (0 ошибок, 3 неблокирующих warning set-state-in-effect)/tsc/229 Vitest/build — PASS; `make verify` (включая docs-check и **security-check**) — PASS; `make e2e` — **9 passed**.
- Контракты: API.md уточнён только формулировкой Secure-cookie («при TLS»); DATABASE.md не менялся; решение D-010 дополнено; решение по палитре-референсу — отдельно, D-021.

## 2026-09-14 — Заметки после этапа 10
- **Ручное тестирование**: владелец проводит его 2026-09-15 на http://192.168.100.170; найденные дефекты заводятся в TASKS.md (Этап 11, TASK-11x) и исправляются после тестирования.
- **Палитра-референс**: владелец прислал лендинг конкурента `Downloads/code_artifact.html` (тёмная тема stone+bronze); анализ в чате; зафиксировано решение D-021 — дизайн сейчас не меняем, возврат к референсу возможен/не обязателен.

## 2026-09-15 — Нагрузочное тестирование прод (baseline, TASK-120)
- Проведено нагрузочное тестирование http://192.168.100.170 (read-only GET, без записи в БД). Инструмент: собственный генератор `tmp/loadtest/` на Go (ramp/burst/session-режимы, gitignored); полный отчёт — `tmp/loadtest/REPORT.md`.
- Итоги: активные юзеры (think=1s) — 200 → p95 204ms, 400 → p95 727ms, ошибок 0; burst-потолок ~1700 RPS (5xx = 0); первые единичные таймауты ~1000–1200 соединений; при моделе «посетитель действует раз в 10–20с» — ~3000 одновременных посетителей комфортно, ~5000 на пределе (0.3%), 8000 — 6.6% таймаутов; восстановление после пиков мгновенное (без перезапуска).
- План усиления заведён как Этап 12 (TASKS.md): TASK-122 (таймауты http.Server, anti-slowloris — сделать первым) и TASK-121 (nginx reverse proxy: TLS, limit_req/limit_conn, client_max_body_size; код готов к TLS — Secure-cookie по X-Forwarded-Proto, D-010).

## 2026-09-16 2ч — 100 000 ЗАКАЗОВ: rate 200/с × 500с, 0 ошибок + проверка гипотезы роста БД (TASK-121 follow-up)
- **Прогон 200/s × 500с: 99 951 заказ + 99 953 отзыва (99.95%), 0 ошибок из 499 755 запросов, p95 25.1ms, EMFILE/OOM=0.** Темп по минутам из БД: 12018/12009/11969/11991/12011/12002/11992/11997 — ровно 200/с все 8 минут (±0.3%).
- **Гипотеза владельца «скорость зависит от разрастания БД» ОПРОВЕРГНУТА данными**: база выросла с 0 до ~300k строк (orders+items+reviews), а темп и p95 не изменились ни на йоту. Настоящий лимит 1 ядра — суммарный HTTP-поток ≈1000 req/s (999 req/s в прогоне = ровно потолок): 200 заказов/с × 5 запросов = 1000 request/s; выше запросишь — сервер отдаёт те же ~1000 req/s, излишек превращается в 504.
- Итоговая лестница: 200/с → 100k за 8м20с, 0 ошибок; 300/с → 72k за 5м33с, 5.9% ошибок; 500/с → 36k за 3м20с, 7%: 1000/с → 23k за 1м40с, 5.7%.**Чем меньше скорость, тем ближе к 100 000 — верно, но не из-за базы, а из-за потолка запросов/с.** Очищено 99 952+99 952, лимиты возвращены (66×200/34×429).

## 2026-09-16 1ч (2) — k6 rate 300/с × 333с (запрошено 100 000 заказов) — рекорд 228/с (TASK-121 follow-up)
- rate=300 iters/s на 1 vCPU: **рекордный фактический темп 228 заказов/с** (76 049 итераций, 23.6 тыс dropped), 72 266 заказов + 70 738 отзывов в БД, ошибки 5.93% (nginx 3 593×504), p95 4.97s, максимальный HTTP-трафик за все прогоны — 380 725 запросов (1049 req/s), EMFILE/OOM=0.
- **Финал по потолку (4 rate-прогона, 1 vCPU): 200/с → 199/с 0% ошибок p95 20ms; 300/с → 228/с 5.9% p95 5.0s; 500/с → 183/с 7.0%; 1000/с → 179/с 5.7%.** Комфортный предел 200/с, жёсткий ~230/с; выше — только ошибки. Очищено 72 267/70 737, лимиты возвращены (67×200/33×429).

## 2026-09-16 1ч — k6 rate 500/с × 200с (запрошено 100 000 заказов) — потолок подтверждён (TASK-121 follow-up)
- rate=500 iters/s на 1 vCPU: фактически **183 заказа/с** (36 652 итерации, 61 тыс dropped — не хватило VU при iteration avg 14s), 35 808 заказов + 34 210 отзывов в БД за 200с, ошибки 6.97% (nginx 4 357×504), p95 5.07s, VU 2 315–3 000, EMFILE/OOM=0. Из стартованных итераций 97.7% доведены до заказа.
- **Три rate-прогона на 1 vCPU: 200/с → 199.1/с 0% ошибок p95 20ms; 500/с → 183/с 7% p95 5.1s; 1000/с → 179/с 5.7% p95 5.0s.** Потолок ~180–200 заказов+отзывов/с; запрос большего rate не ускоряет, только добавляет 504. Очищено 35 809/34 209, лимиты возвращены (67×200/33×429).

## 2026-09-16 0ч (3) — k6 rate 1000/с: попытка 100 000 заказов — ПРЕДЕЛ НАЙДЕН (TASK-121 follow-up)
- rate=1000 iters/s на 1 vCPU: запрошено 100 000 заказов+отзывов, фактически **179 заказов/с** (23 288 итераций, 76 тыс dropped — k6 не хватило VU), 22 270 заказов + 21 772 отзыва в БД, **ошибки 5.7%** (nginx 3 986×504 — connect-timeout 5s на перегруженном 1 ядре), p95 5.02s (было 20ms на 200/с), VU упёрлись в 3 000, EMFILE/OOM=0.
- **Потолок 1 vCPU: ~200 заказов+отзывов/с** (на 200/с — 0 ошибок; 1000/с недостижимо, ~5-6 ядер нужно). Очищено 22 271 заказ/21 771 отзыв, лимиты возвращены (67×200/33×429).

## 2026-09-16 0ч (2) — k6 rate-прогон: 200 заказов/с, 10 000 заказов (TASK-121 follow-up)
- Executor constant-arrival-rate (rate=200 iters/s, 50s), на 1 vCPU, лимиты сняты/возвращены (68×200/32×429).
- **Результат: 9997 заказов + 9999 отзывов за 50с (темп 199.1/с), 49 985 запросов (~1000 req/s), 0 ошибок, p95 20.1ms, max 305ms.** nginx: только 200/201, EMFILE=0, OOM=0; БД приняла ~20 000 строк (~400 вставок/с).
- Вывод: 1 vCPU тянет 200 оформлений+отзывов/с на дистанции 10 000 без ошибок — потолок выше, не достигнут. Очищено 9998 заказов/9998 отзывов.
- Технически: rate-режим с минимальными паузами (темп задаёт k6, не имитация человека); XFF-пул расширен до 10.x.x.x (миллионы IP — иначе анти-спам: 20 заказов/час, 5 отзывов/час на IP).

## 2026-09-16 0ч — k6 с отзывами: супер-прогон 500 заказов (TASK-121 follow-up)
- Сценарий расширен до 5 шагов: главная → каталог → карточка → оформление → **отзыв** (multipart POST /api/reviews, статус pending). Лимит отзывов анти-спама — 5/час/IP (крыто XFF-ротацией, как и 20 заказов/час).
- **Результаты (1 ядро):** лёгкий 30 VU × 100 — 500 запросов, 0 ошибок, 100/100 заказов и отзывов, p95 20.5ms; тяжёлый 100 × 150 — 750 запросов, 0 ошибок, p95 6.9ms; **супер 250 VU × 500 — 2500 запросов, 0 ошибок, 500/500 заказов, 500/500 отзывов, p95 6.3ms, max 74ms** (146 RPS). Очистка: удалено 851 заказ и 751 отзыв (остались 2 настоящих), лимиты возвращены (67×200/33×429).
- Найден баг в k6-скрипте (не сервера): заголовки в k6 живут ТОЛЬКО в params.headers — развёртка `{...headers}` мимо params молча теряет XFF → первый прогон отзывов упёрся в анти-спам (95% 429); фикс — `{headers: rb.headers}`.

## 2026-09-15 ночь (3) — k6: сквозной сценарий покупки на 1 vCPU (TASK-121 follow-up)
- Поставлен k6 0.57 (бинарник с GitHub — deb-ключ не скачивался). Сценарий: главная → каталог → карточка → POST /api/orders (запись в БД), паузы 0.5–2с («посетитель»).
- **Результаты (1 ядро):** лёгкий 30 VU × 100 итер — 400 запросов, **0 ошибок**, 100/100 заказов, p95 18ms; тяжёлый 100 VU × 150 итер — 600 запросов, **0 ошибок**, 150/150 заказов, p95 100ms, max 128ms. 100 одновременных оформлений без единой ошибки.
- Найдено при тесте: внутренний анти-спам бэкенда — **20 заказов/час на IP** (orderRateLimitPerHour=20, §8) — один генератор с одного IP давал 80% 429; для замера эмулировали клиентов ротацией X-Forwarded-For (как раньше снимали nginx-лимиты — вернули после). Валидация заказа строгая (line_total = unit_price×quantity → иначе 400). Тестовые заказы удалены (271, order_items каскадом; прод был чист).
- Три новых факта от k6: (1) путь с записью в БД так же быстр, как чтение (p95 ≤ 100ms); (2) метрики по шагам сценария + пороги pass/fail; (3) оба защитных контура магазина (nginx 20 r/s и анти-спам 20 заказов/час) работают.

## 2026-09-15 ночь (2) — h2load на 2 vCPU: тот же браузерный профиль (TASK-121 follow-up)
- Владелец вернул 2 ядра. Прогон той же методики (m=6, TLS 1.3, серт доверен, лимиты сняты/возвращены). Итог: **2 vCPU ≈ 4–7k RPS h2 в рабочей зоне** (p95 28–94ms, ошибки ≤1.9%), пик **8812 RPS** при c=500 (шторм; 5.1% 504); главная 7204 RPS; H1-контроль ~7500 RPS. Ошибки — только 504 `upstream timed out while connecting` (proxy_connect_timeout 5s при всплеске соединений; в проде недостижимо — лимиты 20 r/s). EMFILE=0, OOM=0.
- Нюансы h2load 1.59 (записаны в отчёт): нет -k (доверие через CA); `-r` несовместим с `-D` (выход без лога); плавный вход только `--warm-up-time`; docker-log nginx ротируется 10MB×3 и при >300k строк не годится для счёта статусов.
- **Сводка по нагрузке (все прогоны 2026-09-15):** 1 ядро: h2-путь 3.7–4.4k RPS, h1-путь (Go-генератор с think) потолок ~520 RPS / ~765 burst; 2 ядра: h2-путь ~7–8.8k RPS, h1 ~663 RPS / 1468 burst. Люди не «насос» (2–5 req/s с паузами): комфорт ~200–400 активных (1 ядро) / ~400–600 (2 ядра), предел ~1000–1200 (1 ядро) / ~1600–2000 активных (2 ядра); посетители ~2000–3000 (1 ядро) / 3000–4000 (2 ядра).

## 2026-09-15 ночь — Перекрёстный замер h2load на 1 vCPU (TASK-121 follow-up)
- Владелец вернул VM на 1 ядро («проверь h2load»). Установлен h2load 1.59 (nghttp2) в WSL; самоподписанный сертификат добавлен в доверенные CA WSL (в этой сборке нет флагов -k/--insecure). Замер: HTTP/2 по реальному браузерному пути (TLS 1.3, 6 потоков/соединение), лимиты сняты на время прогона и возвращены (проверка: 66×200+34×429).
- **Результаты (1 vCPU, h2 «насос», 25с на точку):** 100 соединений (~600 потоков) → 3697 RPS, p95 171ms, 1.4% 504; 500 conns → 4352 RPS, p95 90ms, 3.5%; 1000 conns → 4832 RPS, p95 5s, 8.1% (перегруз); главная / → 4110 RPS, p95 85ms, 3.8%; H1-контроль c=1000 → 3898 RPS, p95 368ms, 3.0%. Ошибки — только 504 `upstream timed out while connecting` (1 nginx-воркер не успевает под штормом), EMFILE=0, OOM=0.
- **Вывод:** транспорт HTTP/2 у нас не узкое место (4.3–4.8k RPS при «все одновременно») — браузерный путь эффективнее H1-замера Go-генератора в разы; лимитирует по-прежнему 1 ядро CPU (nginx+Go). Ограничения «пользователей» остаются: комфортно ~200–400 активных / ~1000 посетителей, предел ~1000–1200 активных / ~2000–3000 посетителей (измерения Go-генератора с think-time, см. tmp/loadtest/REPORT.md).

## 2026-09-15 вечер — Апгрейд VM 1→2 vCPU: повторный замер (TASK-121 follow-up)
- Владелец дал VM 2-е ядро; повтор полной методики. Вскрыт третий скрытый потолок: при 2 воркерах nginx память растёт ~125KB/соединение (TLS-буферы) — пик 253MB при лимите 256m → **mem_limit nginx 256m→512m** (пик 375MB, OOM=0).
- Итог 2 vCPU (весь стек: nginx+TLS+Go+pg на 2 ядрах): потолок ramp **788 RPS при 1600 активных** (было 523 при 1 ядре), burst-пик **1468 RPS** (было 765; baseline без TLS: 936/1405–1690) — т.е. TLS+прокси теперь стоят ~16% к прямой Go-схеме, burst даже выше baseline; p50 на 1600 юзерах 7ms, p95 2.1s. Session 3000: 631 RPS, p95 4.4s. Комфортно по-прежнему ~200–400 активных / ~1000 посетителей.
- Прод-конфиг (лимиты 20 r/s + 40 conns) восстанавливается после каждого замера и проверен; OOM/EMFILE=0 в финальном прогоне; скрипты s19–s21 в tmp/nginx-setup/, отчёт — tmp/loadtest/REPORT.md.

## 2026-09-15 — Follow-up TASK-121: расследование «деградации» и поиск максимума пользователей
- «Деградация» против baseline объяснена измерителем: dev-машина сидит на Wi-Fi (TP-Link USB, 802.11n, 2.4 ГГц, канал 5, 86.7 Mbps), WSL добавляет слой NAT; VPS при всех прогонах чист (upstream Go p95 1–6ms, CPU <15%). Подключение по проводу (Ethernet 3) восстановило baseline-качество: WSL по проводу через nginx+TLS — 200 юзеров p95 152–225ms, RPS 191–194 (baseline: 204ms / 175); односессионный A/B: p95 +3% на 200 юзерах. Генератор пересобран под Windows (GOOS=windows) — Windows-native показывает свой артефакт хвостов (Defender/TCP-стек) при отличной медиане.
- **Поиск максимума вскрыл два скрытых лимита конфигурации, оба исправлены в репо и на проде:** 1) nginx mem_limit 64m→128m (OOM-киллы воркеров при тысячах TLS-соединений, signal 9 в логах; пик RAM 76MB); 2) ulimits nofile 1024→65535 + worker_rlimit_nofile (на ~1000 соединений nginx: `socket() failed (24: No file descriptors available)` → 500 — это и был «коллапс»).
- **Максимум (WSL по проводу, лимиты сняты на замер, потом возвращены):** комфортно ~200–400 активных / ~1000 посетителей; рабочая зона ~1000–1200 активных / ~2000 посетителей (p95 2.4–4.5s, таймауты ≤1%); потолок ~1600 активных / ~3000 посетителей ≈ 520 RPS (1 ядро CPU, nginx ~90%, 5xx=0, 0 429). Цена TLS+прокси против baseline: потолок RPS 936→~520 (ramp), 720→536 (сессии). Полные цифры — tmp/loadtest/REPORT.md.

## 2026-09-15 — Этап 12: защита прод-инфраструктуры (TASK-121/122 DONE; см. Также TASK-120 ниже)
- **TASK-122 (anti-slowloris)**: `http.Server` — добавлены `ReadTimeout: 15s` (тело до 5 MiB на медленном канале), `WriteTimeout: 15s` (внешние OSRM/Nominatim до 5s + обработка, >10s чтобы не резать delivery/quote), `IdleTimeout: 60s`, сохранён `ReadHeaderTimeout: 5s`; обоснование — D-023. gofmt/vet/тесты зелёные; e2e 9 passed.
- **TASK-121 (nginx reverse proxy; D-022)**: прод = 3 контейнера (`nginx:1.27-alpine` + backend + postgres), наружу только 80/443 nginx, Go ушёл с :80 во внутреннюю compose-сеть. `docker/nginx.conf`: TLS-терминация (самоподписанный сертификат RSA-2048/10 лет/SAN IP на VPS, ключ только на сервере), HTTP→308, `limit_req` 20 r/s + burst 60 nodelay и `limit_conn` 40 (429), `client_max_body_size 12m`, X-Forwarded-Proto/Host/For, upstream `keepalive 32`. Хостится `https://192.168.100.170`.
- **Проверки TASK-121**: HTTPS 200 (HTTP/2, TLS 1.3), http→308; флуд с одного IP → 429 (120/200); admin login по HTTPS → cookie `admin_session` **Secure** (X-Forwarded-Proto дошёл до Go, CSRF-Origin соблюдён); `ss`: на 80/443 только nginx; security-заголовки (X-Frame-Options/X-Content-Type-Options/Referrer-Policy) не потеряны; deploy.sh обновлён (nginx.conf + генерация сертификата, проверки https/-k) — повторный деплой идемпотентен.
- **Нагрузочное сравнение (в отчёте tmp/loadtest/REPORT.md)**: baseline TASK-120 снят ночью (прямой Go :80); в момент прогонов клиентский путь WSL→VPS деградирован (прямой Go сегодня p50 45–143ms против 20ms в baseline — историческое сравнение некорректно). Честный A/B в одном окружении: старая схема (Go :80) vs новая (nginx+TLS): при 200 юзерах p95 1.409s→1.448s (**+3%**, RPS 100.0→100.6), p99 4.4s→1.9s и max 10s→5.3s — лучше; при 100 юзерах разброс прогонов 2–3x (старая схема p95 210–359ms, новая 341–711ms). Оверхед nginx (upstream_response_time p95 6ms) минимален; лимиты отключались только на время замеров (методика в REPORT).
- **Найден и исправлен баг e2e-скрипта** (не связан с этапом, вскрыт заполненным .env): `ADMIN_INITIAL_PASSWORD=… make seed` не работает — Makefile `-include .env` перекрывает env-переменную; теперь `make seed ADMIN_INITIAL_PASSWORD=e2e-password-123` (комментарий в `e2e/scripts/run-e2e.sh`).
- Решения: D-022 (nginx: self-signed для LAN, без HSTS, 308, лимиты 20r/s+60, keepalive upstream), D-023 (таймауты http.Server). Плейбук docs/DEPLOY.md переписан под 3-контейнерный стек + HTTPS (+ раздел nginx/диагностика/откат).

## Продолжение с новой сессии
- **Источник истины о состоянии — `docs/TASKS.md` (первый таск не в статусе DONE) и `docs/DEVELOPMENT_PLAN.md` (критерии этапа, пометка «✅ ЗАКРЫТ»).** Этот блок намеренно не содержит номеров этапов и не может устареть.
- Читать: docs/TASKS.md, docs/DEVELOPMENT_PLAN.md, docs/ARCHITECTURE.md, docs/ENVIRONMENT.md, docs/DECISIONS.md, docs/API.md, docs/DATABASE.md; шаблон брифа — docs/tasks/_TEMPLATE.md; обязательный порядок закрытия этапа — DEVELOPMENT_PLAN «Закрытие этапа» (автопроверка: `make verify` → docs-check).
- Правила среды (важно!): все команды WSL напрямую ломаются на кавычках/$(...) — сложные проверки делать скрипт-файлом в `tmp/` (gitignored) и запускать `wsl -d Ubuntu -- bash <path>`; `make verify`/`go run` требуют login-shell или PATH с `/usr/local/go/bin`; порты 5432/80 на dev-машине заняты чужими контейнерами `aviparts-*` → dev-Postgres на 5433; SSH-ключи для `proxsmax`/`proxmox` продублированы в WSL `~/.ssh/` (иначе ssh из WSL не работает); прод-стек живёт на 192.168.100.170 по плейбуку docs/DEPLOY.md (`scripts/deploy/deploy.sh`).
- Контракты заморожены: API.md / DATABASE.md, изменения — только через DECISIONS.md. Версии: Go 1.27.1, PG 17.11, TS 7.0.2, Vite 8.3, Node 24 (Windows и WSL).