# TASK-291 — Скан образов контейнеров (`make image-scan`)

- **Статус:** DONE 2026-09-21
- **Этап:** 34
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Запуск `trivy` по образам из WSL/Docker, сборка прод-образа backend, пороги по severity, отчёт; чтение D-056.

## Необходимые тесты (§39–40)
- `make image-scan` сканирует базовые образы и собранный backend-образ, завершается non-zero при CRITICAL/HIGH (если waiver не оформлен).
- Повторный прогон идемпотентен; `make verify` остаётся зелёным.

## Цель
Дать воспроизводимую проверку образов контейнеров (`postgres:17-alpine`, `nginx:1.27-alpine`, собранный `gabbro-prod-backend`) сканером `trivy` отдельной целью `make image-scan`.

## Контекст (только релевантное!)
- Пробел, найденный в анализе пробелов (2026-09-21): базовые образы и прод-образ никогда не сканировались.
- Решение **D-056**: сканы образов — отдельная цель вне `make verify`; порог severity и политика waiver фиксируются; секретов/токенов не добавляем.
- `docker-compose.prod.yml` и `docker/Dockerfile.backend` — источник имён/тегов образов; трогать их нельзя.
- Контракты `API.md`/`DATABASE.md` и prod-код не затрагиваются.

## Входные данные
- `docker-compose.prod.yml` (`postgres:17-alpine`, `nginx:1.27-alpine`, backend-образ), `docker/Dockerfile.backend`, `docker/nginx.conf`, `Makefile` (`build-backend`).
- WSL Ubuntu с Docker; `trivy` может требовать установки (в системе может отсутствовать).

## Разрешено изменять (allowed files)
- `scripts/security/**` — скрипт сканирования образов и, при необходимости, установщик `trivy`;
- `Makefile` — новая цель `image-scan` (существующие цели не менять по смыслу);
- `.gitignore` — артефакты отчётов;
- `docs/SECURITY.md` — раздел «Сканирование образов» с результатом;
- `docs/TEST_PLAN.md` — запись о новой проверке.

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код, `docker-compose*.yml`, `docker/Dockerfile.*`, миграции;
- коммитить отчёты со внутренними путями/секретами окружения; добавлять бинарники `trivy` в репозиторий;
- глушить CRITICAL/HIGH без записи и обоснования в `docs/SECURITY.md`;
- делать `image-scan` частью `make verify` (verify — детерминированный и быстрый).

## Критерии готовности (acceptance criteria)
- [x] `make image-scan` собирает (при необходимости) и сканирует все три образа; результат воспроизводим.
- [x] При CRITICAL/HIGH скрипт завершается non-zero; «чистые» образы (backend) дают exit 0.
- [x] Версия `trivy`, дата и результат по каждому образу зафиксированы в `docs/SECURITY.md`.
- [x] `make verify`, `make plan-check`, `make docs-check` — зелёные.
- [x] Найденные CRITICAL/HIGH базовых образов оформлены брифом-дефектом TASK-297 (правка `docker-compose.prod.yml`/базовых образов вне границ этого таска).

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make image-scan'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
```

## Ожидаемый результат
- Скрипт `scripts/security/` + цель `make image-scan`; результат по трём образам в `docs/SECURITY.md`; при находках — бриф-дефект. Общий каталог `scripts/security/` согласован с TASK-290/292/293.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE 2026-09-21
- **Команды:**
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-tools'` — идемпотентно (добавлен trivy v0.75.0, `~/.local/bin`).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make image-scan'` — выполнено (non-zero: найдены CRITICAL/HIGH в базовых образах → TASK-297).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && IMAGE_SCAN_PULL=1 make image-scan'` — свежие базовые образы; результат тот же.
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'` — PASS.
- **Результаты:**
  - Добавлен `scripts/security/image-scan.sh` (trivy, `--scanners vuln --severity CRITICAL,HIGH --exit-code 1`, отчёты `tmp/security/image-*.txt|json`, non-zero при находках). `install-tools.sh` расширен идемпотентной установкой `trivy` v0.75.0; `Makefile` — цель `image-scan` (вне `verify`, D-056 решение 2).
  - Образы получены/собраны: `postgres:17-alpine` и `nginx:1.27-alpine` — pull при отсутствии/`IMAGE_SCAN_PULL=1`; `gabbro-prod-backend:latest` — `docker compose -f docker-compose.prod.yml build backend` при отсутствии.
  - Результат (trivy 0.75.0, 2026-09-21; базы после `IMAGE_SCAN_PULL=1`): `gabbro-prod-backend` — **чисто** (alpine 3.22.6 — 0, `app/server` — 0, exit 0); `postgres:17-alpine` (alpine 3.24.2) — чистая база, но `usr/local/bin/gosu` (gobinary): **22** (HIGH 21 + CRITICAL 1); `nginx:1.27-alpine` (alpine 3.21.3) — **44** (HIGH 42 + CRITICAL 2). Итог `make image-scan` — non-zero (корректное поведение порога).
  - Находки базовых образов оформлены брифом-дефектом **TASK-297** (Этап 34): тег nginx `1.27` — EOL (правка `docker-compose.prod.yml`, запрещённая этим брифом); `gosu` — апстрим официального postgres не пересобран. Скрипт/пороги демонстрируют и «чистый» случай (backend — exit 0).
- **Известные проблемы:** `make image-scan` остаётся non-zero до закрытия TASK-297 — это осознанный порог (D-056 решение 6), а не дефект TASK-291; `nginx:1.27-alpine` — известный EOL-тег.
