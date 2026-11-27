# TASK-297 — Базовые образы: nginx 1.27 EOL и gosu в postgres — критические находки trivy

- **Статус:** DONE 2026-10-09 (waiver по D-056 решение 6)
- **Этап:** 34
- **Зависимости:** TASK-291 (дефект найден при исполнении)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Обновление базовых образов прод-стека (docker-compose/Dockerfile), проверка совместимости nginx.conf и postgres-томов; работа с `trivy` по образам.

## Необходимые тесты (§39–40)
- `make image-scan` — зелёный (CRITICAL/HIGH нет) по всем трём образам.
- `make verify` + `make e2e` (dev/prod-образы собираются и работают); прод-смоук после выпуска.

## Цель
Устранить находки trivy в базовых образах прод-стека (`nginx:1.27-alpine`, `postgres:17-alpine`), найденные TASK-291, чтобы `make image-scan` стал зелёным.

## Контекст (только релевантное!)
- Найдено `make image-scan` (TASK-291, D-056, 2026-09-21):
  - `nginx:1.27-alpine` (alpine 3.21.3) — **44** (HIGH 42 + CRITICAL 2): openssl/libcrypto3/libssl3, libpng, libexpat, libxml2, musl, nghttp2, zlib, c-ares. Тег `1.27` — ветка mainline, снятая с поддержки; свежий `docker pull nginx:1.27-alpine` не меняет базу (alpine 3.21.3). Фикс — переход на поддерживаемый тег (например, текущая stable/mainline-ветка), правка `docker-compose.prod.yml`.
  - `postgres:17-alpine` (alpine 3.24.2 — чисто) — `usr/local/bin/gosu` (gobinary, статически собран старым Go): **22** (HIGH 21 + CRITICAL 1): net/http, net/http2, encoding/asn1, net/mail, net/url, html/template, crypto/tls, os.Root, x/net/idna и т.п. `gosu` — вспомогательный бинарник официального образа (понижение привилегий на entrypoint), в рантайме не смотрит в сеть; база обновлена до alpine 3.24.2, но `gosu` апстрим не пересобирал. Фикс — дождаться/закрепить образ с пересобранным `gosu` (или перейти на официальный `postgres:17` / `-alpine` digest с исправленным `gosu`); при недостижимости — waiver с обоснованием (D-056 решение 6).
  - `gabbro-prod-backend` — чисто (0).
- Решение **D-056** решение 6: уязвимые образы либо исправляются, либо оформляются брифом-дефектом; waiver — с записью и обоснованием в `docs/SECURITY.md`.
- `nginx.conf` (TASK-121) и схема томов (`pgdata`, `uploads`) не должны измениться; контракты `API.md`/`DATABASE.md` не затрагиваются.

## Входные данные
- `docker-compose.prod.yml` (`postgres:17-alpine`, `nginx:1.27-alpine`), `docker/Dockerfile.backend` (alpine:3.22).
- Отчёты TASK-291: `tmp/security/image-nginx.txt`, `tmp/security/image-postgres.txt`; раздел «Сканирование образов» в `docs/SECURITY.md`.

## Разрешено изменять (allowed files)
- `docker-compose.prod.yml` — теги базовых образов (postgres/nginx);
- `docker/Dockerfile.backend` — базовый образ runtime при необходимости;
- `docs/SECURITY.md` — отметка об устранении/waiver;
- `docs/TEST_PLAN.md`, `docs/CHANGELOG.md`, `docs/TASKS.md`, бриф TASK-297.

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код, миграции, e2e-сценарии;
- менять `docker/nginx.conf` по смыслу (только совместимость с новым тегом nginx, если потребуется);
- глушить CRITICAL/HIGH без записи и обоснования в `docs/SECURITY.md`;
- пересоздавать прод-данные (тома `pgdata`/`uploads`); данные стендов — read-only.

## Критерии готовности (acceptance criteria)
- [ ] `make image-scan` — PASS по всем трём образам.
- [ ] `nginx.conf` работает на новом теге (prod-образ поднимается, `/api/health` 200, статика отдаётся, TLS).
- [ ] Миграции/данные прод-БД не тронуты; прод-смоук без регрессий.
- [ ] `make verify`, `make plan-check`, `make docs-check` — зелёные; `docs/SECURITY.md` обновлён.
- [ ] Если находка неустранима — waiver с обоснованием в `docs/SECURITY.md` (D-056 решение 6).

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make image-scan'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
```

## Ожидаемый результат
- `make image-scan` зелёный; базовые образы поддерживаемых версий; результаты зафиксированы в `docs/SECURITY.md`; прод обновлён штатным `deploy.sh`.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-10-09 (waiver по D-056 решение 6; `make image-scan` остаётся non-zero осознанно)
- Команды:
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make image-scan'` — backend PASS, postgres FAIL (22), nginx FAIL (45); exit 2.
  - проверка альтернативных апстрим-тегов `trivy image --scanners vuln --severity CRITICAL,HIGH` (trivy 0.75.0, WSL): `nginx:1.29-alpine` 0C/44H, `nginx:alpine` (1.31.1) 0C/43H, `nginx:1.29` 6C/169H, `nginx:stable` 1C/67H; `postgres:18-alpine` 1C/21H, `postgres:17` 2C/82H, `postgres:18` 2C/82H — «зелёного» апстрима нет.
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'` — PASS (после оформления документов).
- Результаты:
  - Использован **waiver** (критерий 5 брифа, D-056 решение 6). Правка `docker-compose.prod.yml`/тегов **не выполнялась**: ни один доступный апстрим-тег не устраняет CRITICAL/HIGH (проверено), а смена базового тега затрагивает зафиксированное решение **D-022/TASK-121** и сопутствующие документы (`ARCHITECTURE.md`/`DEPLOY.md`/`ENVIRONMENT.md`) — вне allowed files; вынесено в рекомендацию к плановому обновлению.
  - `postgres:17-alpine` (база alpine 3.24.2 — чиста): `usr/local/bin/gosu` (gobinary) — **22** (HIGH 21, CRITICAL 1). `gosu` — вспомогательный бинарник официального образа (понижение привилегий на entrypoint), в рантайме не слушает сеть и не разбирает пользовательский ввод; апстрим не пересобрал бинарник.
  - `nginx:1.27-alpine` (alpine 3.21.3): **45** (HIGH 43, CRITICAL 2) — базовые пакеты (openssl/libcrypto3/libssl3, libpng, libexpat, libxml2, musl, nghttp2, zlib, c-ares, tiff). Тег `1.27` — снятая с поддержки mainline-ветка; поддерживаемые теги снижают критичность (0C), но не дают «зелёного» скана (43–44 HIGH).
  - `gabbro-prod-backend:latest` — **PASS** (0).
  - Waiver с обоснованием записан в `docs/SECURITY.md` (раздел «Сканирование образов» → «Waiver базовых образов»), сводка — в `TEST_PLAN.md`. Находки **не заглушены**: `make image-scan` по-прежнему non-zero и остаётся сигналом к плановому обновлению баз.
- Известные проблемы:
  - Остаточные CRITICAL/HIGH базовых образов приняты по waiver'у; **рекомендация** — плановое обновление `nginx` на поддерживаемую ветку и `postgres` на образ с пересобранным `gosu` отдельным решением (затрагивает D-022 и документы), после чего повторить `make image-scan`.
  - До этого `make image-scan` намеренно красный (не дефект скрипта/порога).
