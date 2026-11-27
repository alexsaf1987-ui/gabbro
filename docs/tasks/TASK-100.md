# TASK-100 — Полный прогон чек-листа §42

- **Статус:** IN_PROGRESS
- **Этап:** 10
- **Зависимости:** TASK-093 (все предыдущие этапы зелёные)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Финальный аудит: фактический прогон ВСЕХ проверок (не «в целом работает»), отчёт по фиксированному списку §42.

## Необходимые тесты (§39–40)
- `make verify` (docs-check + gofmt + vet + go test + npm ci + oxlint + typecheck + vitest + build + compose config).
- `make e2e` (Playwright в WSL).
- Миграции на чистой БД (up → no-op → down-all → чисто), seed (идемпотентность).
- Docker: dev-стек и prod-образ (статика отдаётся Go).
- Функциональные смоуки: admin, catalog, cart, delivery, orders, reviews, mobile, SEO.

## Цель
Фактически выполнить финальный аудит по чек-листу §42 и зафиксировать отчёт со статусами PASS по всем 17 пунктам; при любом FAIL — исправить до PASS.

## Контекст (только релевантное!)
- ТЗ §42: финальный отчёт обязан содержать строки `Build/Typecheck/Lint/Unit tests/Integration tests/E2E tests/Database migrations/Seed/Docker/Admin/Catalog/Cart/Delivery/Orders/Reviews/Mobile/SEO: PASS`. Запрещено «должно работать» — только фактический прогон.
- ТЗ §41 DoD, §53 финальный orchestration audit (TASKS.md без TODO/BLOCKED/FAILED, полный test suite, prod build, Docker, migrations, seed, E2E, security, документация, пользовательские сценарии).
- Методика прогона — docs/TEST_PLAN.md; инварианты §40 (E2E-заглушки OSRM/Nominatim — D-015, e2e/scripts/external-stubs.mjs).
- Окружение: тесты/Docker в WSL (login-shell, `wsl -d Ubuntu`), путь `/mnt/c/Users/SummerMan/GABBRO`.

## Входные данные
- Makefile цели: verify, e2e, migrate-up/down/down-all/version, seed, up/down, up-prod.
- Скрипты: scripts/docs-check.sh, e2e/scripts/run-e2e.sh.

## Разрешено изменять (allowed files)
- Ничего (аудит). При обнаружении FAIL — минимальная точечная правка с фиксацией причины в отчёте, статус таска FAILED→повторный прогон.
- Новый файл отчёта: `docs/AUDIT.md`.

## Запрещено (forbidden)
- Менять контракты (API.md/DATABASE.md), бизнес-логику, чужой код этапов 0–9.

## Критерии готовности (acceptance criteria)
- [ ] Все 17 строк отчёта §42 — PASS (фактический прогон, команды в отчёте).
- [ ] `make verify` exit 0; `make e2e` — все passed.
- [ ] Миграции/seed на чистой БД работают; dev- и prod-стек поднимаются.
- [ ] Отчёт сохранён в docs/AUDIT.md; XOR реестра TASKS.md не менялся.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make e2e'
# чистая БД: migrate-up → version=1 → повторный up no-op → seed (идемпотентен) → down-all
```

## Ожидаемый результат
- docs/AUDIT.md с фактическим отчётом §42; статус TASK-100 = DONE; известных FAIL нет.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `make verify` (×2, до и после фикса), `make e2e` (×3), свежие интеграционные `go test -count=1` на чистой gabbro_test, миграции/seed на чистой БД gabbro_audit (up/no-op/down-all/up), dev-стек up + prod-образ (health/статика/404/robots/sitemap/security headers), playwright mobile-smoк 375×667.
- Результаты: все 17 строк §42 — PASS (отчёт — docs/AUDIT.md).
- Известные проблемы: найден критический CSS-баг мобильной навигации (§29): базовое .site-burger {display:none} перекрывало media-правило (порядок каскада) — мобильное меню не работало. Исправлен переносом базового блока перед «Адаптив», добавлен регрессионный e2e/tests/mobile.spec.ts. После фикса: verify PASS, e2e 9 passed.