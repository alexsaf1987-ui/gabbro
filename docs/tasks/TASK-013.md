# TASK-013 — CI/checks: `make verify`

- **Статус:** DONE
- **Этап:** 1
- **Зависимости:** TASK-010…012
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; стандарты — §2.4 (install/build/test/lint/format/migrations/prod build).

## Необходимые тесты (§39–40)
- Unit: `internal/httpapi` — health-хендлер (`{"status":"ok"}`, `Content-Type: application/json`).
- Regression: `make verify` на чистом состоянии — зелёный.

## Цель
Единая команда `make verify` (WSL): backend `go vet` + `go test ./...`, frontend `npm ci` + `oxlint` + `tsc` + `vite build`, Docker `docker compose config`; плюс `make fmt-check`. CI-стандарт: любая ошибка = FAIL (§2.4, §41).

## Контекст (только релевантное!)
- §2.3 (Zero-Tolerance), §2.4 (11 шагов качества), §41 (DoD), TEST_PLAN.md «Build/regression».
- TASK-010: Makefile, скелет; TASK-011/012: миграции/seed (verify их не мутирует).
- Node 24 в WSL установлен (для make verify); Go 1.27.1; Docker в WSL.

## Входные данные
- `backend/`, `frontend/`, `Makefile`, `docker-compose.yml`.

## Разрешено изменять (allowed files)
- `Makefile`, `backend/**` (тест health), `frontend/package.json` (скрипты lint/typecheck при необходимости), `README.md` (проверки), `docs/TEST_PLAN.md` (фактические команды), `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/tasks/TASK-013.md`

## Запрещено (forbidden)
- Отключать/ослаблять линтеры и тесты; менять контракты; добавлять зависимости ради «зелёности».

## Критерии готовности (acceptance criteria)
- [ ] `make verify` — PASS на чистом состоянии (после `npm ci`), вывод без warnings/errors.
- [ ] `go test ./...` содержит и проходит тест health-хендлера; `go vet` чистый.
- [ ] `oxlint` и `tsc` (typecheck) — PASS; `vite build` — PASS.
- [ ] `docker compose config -q` — PASS.
- [ ] `README.md` описывает `make verify` и что он проверяет; TEST_PLAN обновлён фактическими командами.
- [ ] Отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && make verify"
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && make verify 2>&1 | tail -20"
```

## Ожидаемый результат
- Критерий этапа 1 («make verify + миграции/seed на чистой БД») выполнен; Этап 2 стартует с зелёным CI-контуром.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `make verify` (WSL) дважды (первый — выявил неотформатированные файлы → `gofmt -w` → повторный прогон exit 0); `go test ./...` (httpapi 3 теста: health/SPA/404-формат; seed 3 теста)
- Результаты: PASS — gofmt OK; go vet чистый; тесты ok (httpapi 0.009s, seed 0.714s); oxlint+typecheck+vite build OK; `docker compose config -q` OK; `VERIFY: PASS`, exit=0.
- Известные проблемы: нет. NOTE: `make verify` нужно запускать в login-shell WSL (PATH с go/node), см. ENVIRONMENT.md.
