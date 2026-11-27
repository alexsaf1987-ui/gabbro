# TASK-290 — SCA зависимостей и скан секретов (`make security-audit`)

- **Статус:** DONE 2026-09-21
- **Этап:** 34
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Воспроизводимый security-скрипт в `scripts/security/`, идемпотентная установка инструментов, новая цель Makefile вне `make verify`; чтение D-056.

## Необходимые тесты (§39–40)
- `make security-audit` на текущем репозитории — PASS (нет критичных уязвимых зависимостей и утечек секретов); при находке скрипт завершается non-zero.
- `make verify` остаётся зелёным (новая цель его не ломает и не замедляет).

## Цель
Дать воспроизводимую проверку уязвимых зависимостей (`govulncheck` — Go, `npm audit` — frontend) и утечек секретов (`gitleaks` по рабочему дереву и всей истории git) отдельной целью `make security-audit`.

## Контекст (только релевантное!)
- Пробел, найденный в анализе пробелов (сессия 2026-09-21): SCA- и секрет-сканеры в репозитории отсутствуют; `scripts/security-check.sh` проверяет секреты только эвристическим grep по истории.
- Решение **D-056**: новые динамические/внешние сканы — **отдельные цели, не в `make verify`** (verify остаётся детерминированным и офлайн); инструменты/пороги фиксируются; находки не глушатся, а исправляются или выносятся в бриф-дефект.
- §27/§35: реальных секретов в git нет; `.env.example` — только плейсхолдеры. gitleaks — строгая машинная проверка вместо эвристики.
- Контракты `API.md`/`DATABASE.md`, prod-код и схема БД не затрагиваются.

## Входные данные
- `backend/go.mod`/`go.sum`, `frontend/package.json`/`package-lock.json`, `scripts/security-check.sh` (образец стиля скриптов), `.env.example`, полная история git (`git log --all`).
- Среда WSL Ubuntu: Go 1.27.1, Node 24 / npm; `govulncheck` и `gitleaks` могут требовать установки (в системе могут отсутствовать).

## Разрешено изменять (allowed files)
- `Makefile` — новая цель `security-audit` (существующие цели `verify`/`security-check` не менять по смыслу);
- `scripts/security/**` — новый каталог: скрипт аудита и, при необходимости, идемпотентный установщик инструментов;
- `.gitignore` — артефакты отчётов (если пишутся в репозиторий);
- `docs/SECURITY.md` — раздел «SCA зависимостей и скан секретов» с результатом;
- `docs/TEST_PLAN.md` — запись о новой проверке;
- `docs/ENVIRONMENT.md` — как установить инструменты (если не автоматизируется скриптом).

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код (`backend/`, `frontend/src/`), `docker-compose*.yml`, миграции;
- ослаблять `scripts/security-check.sh`, `make verify` или правила §27;
- коммитить реальные секреты/токены, добавлять в репозиторий вендорные бинарники инструментов;
- глушить находки (waiver) без явной записи и обоснования в `docs/SECURITY.md`.

## Критерии готовности (acceptance criteria)
- [x] `make security-audit` существует, воспроизводим и при уязвимости high/critical (Go/NPM) или найденном секрете завершается non-zero.
- [x] Выполнены и зафиксированы в `docs/SECURITY.md`: `govulncheck ./...` (backend), `npm audit` (frontend), `gitleaks` по дереву и `--log-opts=--all` по истории (в v8.30 — команды `dir`/`git`).
- [x] Установка инструментов идемпотентна/документирована; версии не «плавают» молча (фиксируются в отчёте: govulncheck v1.8.0, gitleaks 8.30.1).
- [x] `make verify`, `make plan-check`, `make docs-check` — зелёные.
- [x] Каждая реальная находка либо исправлена, либо оформлена отдельным брифом-дефектом (не заглушена).

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-audit'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
```

## Ожидаемый результат
- Каталог `scripts/security/` и цель `make security-audit`; отчёт SCA/секретов в `docs/SECURITY.md`; при находках — бриф-дефект. Следующие таски (291–296) используют тот же каталог `scripts/security/`.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE 2026-09-21
- **Команды:**
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-tools'` — идемпотентная установка govulncheck v1.8.0 + gitleaks 8.30.1 (повторный запуск: «уже установлен»).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-audit'` — PASS.
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'` — PASS.
- **Результаты:**
  - Добавлен каталог `scripts/security/`: `security-audit.sh` (SCA + секреты), `install-tools.sh` (идемпотентный установщик), `gitleaks.toml` (точные исключения). В `Makefile` — цели `security-audit` и `security-tools` (вне `verify`).
  - `govulncheck ./...` (v1.8.0, Go 1.27.1): 0 уязвимостей, влияющих на код; 1 модульное невызываемое `GO-2026-5932` (`x/crypto/openpgp`, `Fixed in: N/A`) — задокументировано как неблокирующее.
  - `npm audit --audit-level=high`: найдена `source-map-js` 1.2.1 (high, `GHSA-68fv-2mgg-jv7q`); **исправлено** обновлением lockfile до 1.2.2 (`frontend/package-lock.json`, транзитивная dev-зависимость) → `found 0 vulnerabilities`.
  - `gitleaks dir .` и `gitleaks git --log-opts=--all` (8.30.1, 136 коммитов): 0 секретов. Ложное срабатывание `generic-api-key` на ключе `localStorage` (`gabbro.delivery.v1`) исключено точным regex в `scripts/security/gitleaks.toml` после ручного разбора значения.
  - Отчёты — `tmp/security/` (gitignored).
- **Известные проблемы:** gitleaks v8.30 переименовал `detect` → `dir`/`git` (в брифе было `gitleaks detect`); отклонений от критериев нет — использованы актуальные команды. `package-lock.json` изменён (локфайл, не прод-код) в рамках исправления реальной находки (D-056 решение 6: уязвимые зависимости исправляются).
