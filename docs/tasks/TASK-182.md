# TASK-182 — Снятие отмены заказа: прод-выпуск и смоук

- **Статус:** DONE
- **Этап:** 19
- **Зависимости:** TASK-181 (и TASK-180)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой-плейбук `scripts/deploy/deploy.sh` (D-027: только чистый `master`, verify-stamp, бэкап), Docker/postgres на VPS `proxsmax`, psql, curl, bash-скрипт смоука в `tmp/` (gitignored).

## Необходимые тесты (§39–40)
- Перед выпуском: `make verify` и `make e2e` — зелёные (Этап 19 закрывается только после фактических прогонов).
- Прод-смоук (скрипт `tmp/t182-restore-smoke.sh`, не в git): не-отменённый заказ → `POST .../restore` = 400 `not_cancelled`; заказ отменяется (`PATCH status cancelled`) → в БД `cancelled_from` = прежний статус; `POST .../restore` → 200, статус = прежний, `cancelled_from = NULL`; повторная отмена + `updated_at` сдвинут на 31 день назад → `restore` = 400 `restore_window_expired`; `completed` вернуть нельзя (400/переход недоступен); тестовые заказы удалены после проверки.
- Миграция на прод-БД: `version=4 dirty=false`; health/HTTP/страницы — OK.

## Цель
Выпустить изменение «возврат отменённого заказа» на прод (`proxsmax`), применить миграцию `000004` и подтвердить смоуком, что отменённый заказ возвращается на прежнюю стадию в пределах 30 дней, а вне окна / для `completed` — нельзя (D-040).

## Контекст (только релевантное!)
- Решение **D-040** (выбор владельца): возврат на прежнюю стадию, только админ, окно 30 дней, `completed` терминален, старые без `cancelled_from` → `new`.
- Контракт: `POST /api/admin/orders/{id}/restore` (§6.14.1); `GET /api/admin/orders/{id}` отдаёт `cancelled_from`; отмена через `PATCH /api/admin/orders/{id}/status` заполняет `cancelled_from`.
- Выпуск — только `scripts/deploy/deploy.sh` с чистого `master` (D-027); реализация TASK-180/181 уже в `master` через merge.
- Смоук — скрипт-файлом в `tmp/` (AGENTS §3: сложные проверки не inline-строкой).

## Входные данные
- Ветки `task180-*`, `task181-*`, смёрженные в `master`; зелёные `make verify`/`make e2e`.
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `.env` на VPS (не в git); `ssh proxsmax`.
- Существующие прод-заказы (не удалять); для смоука создаётся отдельный тестовый заказ и удаляется после.
- Образец смоука прошлого этапа: `docs/CHANGELOG.md` (Этап 18, `tmp/t172-vat-smoke.sh`, 16/16).

## Разрешено изменять (allowed files)
- `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-182.md`, `docs/DEVELOPMENT_PLAN.md` (закрытие Этапа 19), `docs/TEST_PLAN.md` (итог смоука)
- `tmp/` (gitignored: `t182-restore-smoke.sh`, логи) — в коммит не попадает

## Запрещено (forbidden)
- Правки кода/миграций (`backend/**`, `frontend/**`, `migrations/**`) — при дефекте статус `FAILED`, исправление отдельным таском с повторным прогоном.
- Правки контрактов `docs/API.md`/`docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `scripts/**`.
- Изменение/удаление существующих прод-заказов; обходы деплой-guard (`DEPLOY_ALLOW_*`) без явной причины в отчёте.
- Секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `make verify` и `make e2e` — PASS перед выпуском.
- [ ] Выпуск выполнен `scripts/deploy/deploy.sh` с чистого `master`; прод-миграции `version=4 dirty=false`; бэкап создан; health/страницы/админка доступны.
- [ ] Смоук: отмена заполняет `cancelled_from`; `restore` возвращает на прежнюю стадию и очищает `cancelled_from`; `not_cancelled` → 400; окно истекло (31 день) → 400 `restore_window_expired`; `completed` вернуть нельзя; тестовые заказы удалены.
- [ ] Существующие прод-заказы не изменены (кроме тестового).
- [ ] Результаты смоука (N/N PASS) — в отчёте брифа и `docs/CHANGELOG.md`; `docs/TEST_PLAN.md` дополнен итогом.
- [ ] Этап 19 закрыт: `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ <дата>»; `docs/TASKS.md` — все три таска DONE; `docs-check` зелёный; финальный `make verify` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
make verify && make e2e
git checkout master && git pull --ff-only
bash scripts/deploy/deploy.sh
# на VPS: docker compose ... exec postgres psql -c 'select version, dirty from schema_migrations'
bash tmp/t182-restore-smoke.sh        # отчёт N/N PASS
make verify                            # финальный, после записей в docs
```

## Ожидаемый результат
- Прод умеет возвращать отменённый заказ на прежнюю стадию (окно 30 дней, только админ, `completed` — нет).
- Этап 19 закрыт; запись в CHANGELOG и отметка в плане; следующий по реестру — Этап 20 (планирование).

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `make verify` / `make e2e` (master 008e7fb) → `bash scripts/deploy/deploy.sh` → проверка `schema_migrations` → `bash tmp/t182-restore-smoke.sh` (node `tmp/t182-restore-smoke.mjs`) → финальный `make verify`.
- Результаты: PASS. До выпуска — `make verify` PASS, `make e2e` 15 passed; деплой с чистого master (verify-stamp 008e7fb), prod-образ собран/перенесён, backend пересоздан, миграции `version=4 dirty=false`, бэкап `gabbro-20260918-202351.dump` (44K), health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200. Прод-смоук — **12/12 PASS**: не-отменённый реальный заказ 241422 → 400 `not_cancelled` (без записи); тестовые заказы (241426/241427, комментарий `TASK-182 прод-смоук`): отмена → БД `cancelled_from='new'`, §6.13 отдаёт `new`, restore → 200 `{status:new, cancelled_from:null}`, БД очищена; `cancelled_from=NULL` (старый) → restore в `new`; `updated_at` сдвинут на 31 день (триггер отключался на время UPDATE) → 400 `restore_window_expired`, статус `cancelled` не изменён; цепочка до `completed` → restore 400 `not_cancelled`; несуществующий id → 404. Диф 3 старых заказов до/после — без изменений; тестовые заказы удалены (в проде снова 3 заказа).
- Известные проблемы: нет.
