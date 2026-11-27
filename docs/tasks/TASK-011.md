# TASK-011 — Migrations: initial (11 таблиц)

- **Статус:** DONE
- **Этап:** 1
- **Зависимости:** TASK-010
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф + `docs/DATABASE.md` §2/§4 (DDL заморожен — переносится 1:1).

## Необходимые тесты (§39–40)
- Integration: миграция up/down на чистой БД (проверка списка таблиц); идемпотентность повторного up.

## Цель
Миграции `migrations/000001_init.up.sql|down.sql` ровно по DDL из `docs/DATABASE.md` §4 (11 таблиц + индексы + триггер `updated_at`), раннер `backend/cmd/migrate` (golang-migrate v4) и Makefile-таргеты `migrate-up/down/version`. Изменения схемы — только через миграции (§37).

## Контекст (только релевантное!)
- `docs/DATABASE.md` §2 (таблицы), §4 (полный DDL — источник), §6 (правила миграций: имена, up/down, rollback).
- §37: initial migration, rollback; ручное создание таблиц запрещено.
- TASK-010: структура backend/cmd, Makefile.

## Входные данные
- `docs/DATABASE.md`, `backend/` (скелет), `docker-compose.yml` (postgres).

## Разрешено изменять (allowed files)
- `migrations/**`, `backend/cmd/migrate/**`, `backend/go.mod`, `backend/go.sum`, `Makefile`, `docker-compose.prod.yml` (сервис migrate), `README.md` (миграции), `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/tasks/TASK-011.md`

## Запрещено (forbidden)
- Менять DDL относительно DATABASE.md §4; править API-контракт; seed (TASK-012).

## Критерии готовности (acceptance criteria)
- [ ] `000001_init.up.sql` создаёт 11 таблиц, индексы, FK/CHECK/UNIQUE, функцию и триггеры `set_updated_at`; `down.sql` удаляет всё в обратном порядке (`DROP FUNCTION` включительно).
- [ ] `make migrate-up` на чистой БД — PASS; `\dt` = 11 таблиц (+`schema_migrations`); повторный `migrate-up` — без ошибок.
- [ ] `make migrate-down` — PASS (0 таблиц приложения, `schema_migrations` может остаться с version dirty=false/… — зафиксировать фактическое поведение).
- [ ] Весь DDL — параметры/типы 1:1 с DATABASE.md (отличия недопустимы).
- [ ] Отчёт заполнен; тестовая БД удалена.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && docker compose up -d postgres && sleep 3 && make migrate-up && docker exec gabbro-postgres-1 psql -U gabbro -d gabbro -c '\dt' && make migrate-down && docker exec gabbro-postgres-1 psql -U gabbro -d gabbro -c '\dt' && docker compose down -v"
```

## Ожидаемый результат
- БД поднимается и откатывается миграциями; TASK-012 выполняет seed на этой схеме.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `make migrate-up|down|down-all|version` на чистой БД (`docker compose up -d postgres`); `\dt` после up/down; `diff` DDL-блока `DATABASE.md` §4 ⇄ `000001_init.up.sql`; повторный полный цикл после финальной правки файла
- Результаты: PASS — up: 11 таблиц приложения + `schema_migrations` (version=1 dirty=false); повторный up: «нет изменений»; down(-1): версия снята; down-all: только `schema_migrations`; DDL 1:1 (158 строк, diff пуст); после финального форматного изменения миграции повторный up/down снова зелёный. БД/volume удалены.
- Известные проблемы: нет. `down-all` оставляет служебную `schema_migrations` — штатное поведение golang-migrate. Прод-обвязка (migrate-сервис в compose.prod) отложена в TASK-103.
