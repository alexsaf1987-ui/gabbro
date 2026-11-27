# TASK-294 — CI: единый прогон `verify` + `e2e` (`make ci` + workflow)

- **Статус:** DONE 2026-10-08
- **Этап:** 34
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Оформление воспроизводимого CI-прогона (verify + e2e) одной командой; GitHub Actions workflow с тестовыми env и без секретов; чтение D-056.

## Необходимые тесты (§39–40)
- `make ci` локально в WSL — зелёный (включает `make verify` и `make e2e`).
- Workflow-файл синтаксически валиден; при наличии remote запускается на push/PR; секретов в нём нет.

## Цель
Сделать единый воспроизводимый CI-прогон `make ci` (`make verify` + `make e2e`) и workflow-файл (GitHub Actions), который его вызывает, — чтобы проверки запускались автоматически, а не только вручную.

## Контекст (только релевантное!)
- Пробел, найденный в анализе пробелов (2026-09-21): `.github` отсутствует, авто-прогона на push нет; `make e2e` не входит в `make verify` и может быть пропущен.
- Решение **D-056**: `make verify` остаётся быстрым/детерминированным; полный CI (`verify` + `e2e`) — единая команда `make ci`; e2e поднимает dev-стек сам (`e2e/scripts/run-e2e.sh`).
- **Remote у репозитория сейчас нет** — workflow создаётся как готовая заготовка (запустится при появлении remote `origin` на GitHub); локальный эквивалент — `make ci`.
- Секреты — только из env; e2e использует тестовый пароль `e2e-password-123` (не секрет).
- Контракты `API.md`/`DATABASE.md` и prod-код не затрагиваются.

## Входные данные
- `Makefile` (`verify`, `e2e`), `e2e/scripts/run-e2e.sh`, `docker-compose.yml`, `docs/DEPLOY.md`, `docs/ENVIRONMENT.md`, `AGENTS.md` (правила среды WSL).

## Разрешено изменять (allowed files)
- `Makefile` — новая цель `ci` (verify + e2e; существующие цели не менять по смыслу);
- `scripts/ci/**` — обёртка прогона (если нужна);
- `.github/workflows/**` — новый workflow (заготовка);
- `docs/ARCHITECTURE.md` — структура CI (`scripts/ci/`, `.github/`);
- `docs/ENVIRONMENT.md` — как запускать `make ci` / CI;
- `README.md` — краткая секция/бейдж CI (при наличии).

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код, миграции, `docker-compose*.yml`, `scripts/hooks/**`;
- добавлять реальные секреты/токены в workflow; отключать проверки ради «зелёного» CI;
- делать `make ci` частью `make verify` (иначе рекурсия и потеря детерминизма verify).

## Критерии готовности (acceptance criteria)
- [x] `make ci` существует и локально в WSL проходит: `make verify` и `make e2e` — PASS.
- [x] Workflow `.github/workflows/*` вызывает `make ci` (или шаги verify+e2e), синтаксически валиден, не содержит секретов.
- [x] Поведение при отсутствии remote задокументировано (`make ci` — локальный эквивалент; workflow активируется при появлении remote).
- [x] `make verify`, `make plan-check`, `make docs-check` — зелёные; `docs/ARCHITECTURE.md`/`ENVIRONMENT.md` обновлены.
- [x] Время `make ci` зафиксировано в отчёте (ориентир), флейки не «замазаны» ретраями без причины.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make ci'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
# синтаксис workflow (при наличии yamllint/actionlint — иначе визуальная проверка + notes)
```

## Ожидаемый результат
- Цель `make ci` и workflow-заготовка; описание CI в `ARCHITECTURE.md`/`ENVIRONMENT.md`; следующий таск/владелец может подключить remote и получить авто-прогон.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-10-08. Все acceptance criteria выполнены фактически; remote отсутствует → workflow — заготовка, на GitHub не запускался.
- Команды:
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make ci'` → **PASS** (лог: tmp/ci-run-1.log, отчёт: tmp/ci/ci-summary.txt);
  - `bash -n scripts/ci/ci.sh`, `make -n ci` → OK; валидация YAML `.github/workflows/ci.yml` (PyYAML, WSL) → OK; `grep secrets .github/workflows/ci.yml` → нет совпадений;
  - `make verify` / `make plan-check` / `make docs-check` — см. прогон после оформления документов (ниже).
- Результаты:
  - `make ci` PASS: `verify` PASS 61 с (docs/plan/security-check, gofmt, go vet+test, frontend lint/typecheck/vitest/build, compose config); `e2e` PASS 57 с (Playwright 21/21). **Итого 118 с** (ориентир, dev-машина WSL, холодный кэш Playwright не учитывался).
  - Флейков не наблюдалось; ретраи не добавлялись.
  - Созданы: `Makefile` (цель `ci`), `scripts/ci/ci.sh` (fail-fast verify→e2e, тайминги), `.github/workflows/ci.yml` (push master / PR / dispatch; `make hooks` → `playwright install-deps` → `make ci`; `permissions: contents: read`; без секретов; артефакт e2e при падении). Документы: `ARCHITECTURE.md` (структура `.github/`, `scripts/ci/`, `scripts/security/`), `ENVIRONMENT.md` (раздел «CI: make ci и workflow»), `README.md` (строка `make ci`).
  - Хуки на раннере: `plan-check` требует `core.hooksPath` (D-027) → в workflow штатный шаг `make hooks`; обход `GABBRO_SKIP_HOOKS_CHECK` НЕ используется.
- Известные проблемы:
  - remote `origin` не настроен → GitHub Actions не запускался; активация — по `docs/ENVIRONMENT.md` (раздел CI). Первый прогон на GitHub — отдельно зафиксировать.
  - `actionlint` в окружении не установлен → проверка workflow: YAML-парсинг + визуальная; полноценная линтовка — при первом запуске на GitHub.
  - Шаг `npx playwright install-deps chromium` на `ubuntu-latest` не проверен фактически (ожидаемо работает; при падении — первый кандидат на правку).
  - `docs/TEST_PLAN.md` не менялся (вне allowed files брифа).
