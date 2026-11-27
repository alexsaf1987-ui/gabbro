# TASK-001 — Репозиторий, реестр, шаблон брифа

- **Статус:** DONE
- **Этап:** 0
- **Зависимости:** TASK-000 (DONE)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Цель
Управленческая структура репозитория соответствует §55 ТЗ: все обязательные файлы docs/ на месте (включая ARCHITECTURE.md), реестр TASKS.md полон и актуален, README отражает фактическое состояние, шаблон брифа покрывает поля §51.

## Контекст (только релевантное!)
- §55: минимальная структура `docs/` — PRD, **ARCHITECTURE**, API, DATABASE, DEVELOPMENT_PLAN, TASKS, AGENTS, SKILLS, TEST_PLAN, DECISIONS, CHANGELOG. Сейчас отсутствует только ARCHITECTURE.md; API.md/DATABASE.md — TASK-002.
- §4: структура монорепо (`frontend/`, `backend/`, `migrations/`, `e2e/`, `docs/`, `docker/`, `docker-compose.yml`, `.env.example`, `README.md`, `Makefile`).
- §50–51: жизненный цикл таска и поля брифа (Task ID, Goal, Context, Dependencies, Allowed/Forbidden, Required skills, Required tests, Acceptance, Expected output).
- Решения: D-002 (прод = 2 контейнера, статика от Go), D-007 (оркестрация, брифы = skills). Новых решений не требуется.
- Контракты: пока нет (TASK-002) — в ARCHITECTURE.md только заготовки ссылок, без фиксации DTO.

## Входные данные
- `docs/*.md` (10 файлов), `README.md`, `.gitignore`, `docs/tasks/_TEMPLATE.md`, `gabbro_complete_spec_v3.md`.

## Разрешено изменять (allowed files)
- `docs/ARCHITECTURE.md` (новый)
- `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`
- `docs/tasks/_TEMPLATE.md`, `docs/tasks/TASK-001.md`
- `README.md`

## Запрещено (forbidden)
- Менять `gabbro_complete_spec_v3.md`; переписывать существующие решения в DECISIONS.md; создавать код проекта (этапы 1+); трогать контракты (TASK-002).

## Критерии готовности (acceptance criteria)
- [ ] `docs/ARCHITECTURE.md` создан: структура монорепо (§4), слои backend (Clean Architecture), структура frontend, потоки данных (каталог → корзина → доставка → заказ; admin), правила денег/округлений (ссылка на D-003), схема деплоя по D-002, ссылки на TEST_PLAN/API/DATABASE.
- [ ] `docs/TASKS.md`: все ID из DEVELOPMENT_PLAN присутствуют, статусы актуальны (TASK-001 → IN_PROGRESS/DONE), у этапов 0–2 указаны зависимости.
- [ ] `README.md` содержит ссылку на ARCHITECTURE.md.
- [ ] `_TEMPLATE.md` содержит поля Required skills / Required tests (§51).
- [ ] Отчёт заполнен в этом файле.

## Команды проверки
```bash
ls docs/ARCHITECTURE.md docs/API.md 2>&1
grep -n "ARCHITECTURE" README.md docs/TASKS.md docs/DEVELOPMENT_PLAN.md
grep -c "TASK-" docs/TASKS.md
# сверка ID реестра с планом
grep -o "TASK-[0-9]*" docs/DEVELOPMENT_PLAN.md | sort -u > /tmp/plan_ids.txt
grep -o "TASK-[0-9]*" docs/TASKS.md | sort -u > /tmp/tasks_ids.txt
diff /tmp/plan_ids.txt /tmp/tasks_ids.txt && echo "IDs MATCH"
```

## Ожидаемый результат
- Полная §55-структура docs/ (кроме API.md/DATABASE.md — появятся в TASK-002), на которую опираются последующие таски.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `ls docs/*.md`; `grep -n ARCHITECTURE README.md`; сверка ID реестра с планом (`grep -oE` + `diff`); `grep -n skills docs/tasks/_TEMPLATE.md`
- Результаты: PASS — 11 файлов docs/ (вкл. ARCHITECTURE.md); 40 ID в TASKS.md и DEVELOPMENT_PLAN.md совпадают; README ссылается на ARCHITECTURE.md; шаблон дополнен секциями §51 (skills/тесты)
- Известные проблемы: нет (API.md/DATABASE.md создаются в TASK-002)
