# TASK-191 — Страница «Доставка»: прод-выпуск и смоук

- **Статус:** DONE 2026-09-18
- **Этап:** 20
- **Зависимости:** TASK-190
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой-плейбук `scripts/deploy/deploy.sh` (D-027: только чистый `master`, verify-stamp, бэкап), Docker/postgres на VPS `proxsmax`, SSH, psql.
- Прод-смоук — скрипт-файлом в `tmp/` (AGENTS §3), браузерный смоук — Playwright из `e2e/node_modules` (как в `tmp/t16-prod-smoke.mjs`), запуск через WSL.

## Необходимые тесты (§39–40)
- Перед выпуском: `make verify` и `make e2e` — зелёные (этап закрывается только после фактических прогонов).
- Прод-смоук (`tmp/t191-delivery-page-smoke.mjs` + оболочка `.sh`, не в git): `/delivery` — 200, заголовок «Доставка», текст «доставка собственным транспортом», контакты/адрес склада из настроек, **нет** карты/кнопки «Рассчитать доставку»/блока «Состав заказа»; `/cart` с позицией (localStorage `gabbro.cart.v1`) — калькулятора/карты нет, ссылки «Рассчитать доставку» → `/delivery` нет, «Оформить заказ» → `/checkout`; на `/checkout` расчёт доставки работает (адрес → «Рассчитать доставку») и даёт серверную стоимость (число BYN > 0); регресс: `/`, `/catalog`, `/checkout` — 200; заказы в БД до/после не изменились; мобильный viewport `/delivery` — без горизонтального скролла.
- Миграций нет: прод-схема остаётся `version=4 dirty=false`.

## Цель
Выпустить на прод (VPS `proxsmax`) информационную страницу «Доставка» и удаление расчёта доставки из корзины (расчёт — только на checkout), подтвердить смоуком, что страница отдаёт контент, checkout/заказ работают без регрессий (D-041).

## Контекст (только релевантное!)
- Решение **D-041** (Этап 20) и реализация TASK-190 (в `master` через merge ветки).
- Выпуск — только `scripts/deploy/deploy.sh` с чистого `master` (D-027); миграции не добавляются (`000004` — последняя, `version=4`).
- Прод: https://192.168.100.170 (nginx → Go; страницы SPA, `/api/*`), админ-пароль — `/root/gabbro-admin-password.txt` на VPS (внешний смоук — только HTTP/UI, секреты не в репозиторий).
- Прод-заказы существуют (3 шт. на 2026-09-18) — в смоуке не создаём/не удаляем; проверяем дифом до/после. Создание заказа на прод-смоуке не требуется (сценарий §39 закрыт e2e): проверяем расчёт цитаты в корзине (без `POST /api/orders`).
- Образцы смоуков прошлых этапов: `tmp/t16-prod-smoke.mjs`, `tmp/t172-vat-smoke.sh` (структура отчёта/очистка).

## Входные данные
- Ветка `t190-delivery-page`, смёрженная в `master`; зелёные `make verify`/`make e2e`.
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `.env` на VPS (не в git); `ssh proxsmax`.
- Браузерный смоук: `e2e/node_modules/playwright` (`chromium.launch()`, `ignoreHTTPSErrors: true`).

## Разрешено изменять (allowed files)
- `docs/tasks/TASK-191.md` (отчёт), `docs/TASKS.md` (статус), `docs/DEVELOPMENT_PLAN.md` (закрытие Этапа 20), `docs/CHANGELOG.md`, `docs/TEST_PLAN.md` (итог смоука)
- `tmp/` (gitignored: `t191-delivery-page-smoke.mjs`, `t191-delivery-page-smoke.sh`, логи, скриншоты) — в коммит не попадает

## Запрещено (forbidden)
- Правки кода/контента (`backend/**`, `frontend/**`, `migrations/**`) — при дефекте этап `FAILED`, исправление отдельным таском с повторным прогоном.
- Правки контрактов `docs/API.md`/`docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `scripts/**` (кроме дефекта деплоя — тогда отдельным решением).
- Изменение/удаление прод-заказов; создание тестовых заказов без необходимости (сценарий закрыт e2e).
- Обходы деплой-guard (`DEPLOY_ALLOW_*`) без явной причины в отчёте; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `make verify` и `make e2e` — PASS перед выпуском.
- [ ] Выпуск выполнен `scripts/deploy/deploy.sh` с чистого `master`; прод-миграции `version=4 dirty=false`; бэкап создан; health/HTTP→308/страницы — OK.
- [ ] Смоук: `/delivery` — контент (в т.ч. «доставка собственным транспортом», тарифы/самовывоз, контакты из настроек), без карты/калькулятора/«Состава заказа»; `/cart` — без карты/«Рассчитать доставку» и без ссылки на `/delivery`, «Оформить заказ» → `/checkout`; на `/checkout` серверная стоимость доставки > 0; `/`, `/catalog`, `/checkout` — 200; мобильная версия без горизонтального скролла.
- [ ] Существующие прод-заказы не изменены (диф до/после).
- [ ] Результаты смоука (N/N PASS) — в отчёте брифа и `docs/CHANGELOG.md`; `docs/TEST_PLAN.md` дополнен итогом.
- [ ] Этап 20 закрыт: `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ <дата>»; `docs/TASKS.md` — TASK-190/191 DONE; `docs-check` зелёный; финальный `make verify` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
make verify && make e2e
git checkout master && git pull --ff-only
bash scripts/deploy/deploy.sh
# на VPS: docker compose ... exec postgres psql -c 'select version, dirty from schema_migrations'
bash tmp/t191-delivery-page-smoke.sh     # отчёт N/N PASS
make verify                               # финальный, после записей в docs
```

## Ожидаемый результат
- Прод: страница «Доставка» — информационный раздел; расчёт доставки — по-прежнему в оформлении заказа (checkout); регрессий нет.
- Этап 20 закрыт; запись в CHANGELOG и отметка в плане; незакрытых этапов нет (`TASKS.md` — все DONE).

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-18
- Команды: `make verify` (master `fb667a1`, verify-stamp совпал), `make e2e` (16 passed); `bash scripts/deploy/deploy.sh` (лог `tmp/t191-deploy.log`) из WSL; проверка миграций по SSH; `bash tmp/t191-delivery-page-smoke.sh` (WSL, node + Playwright из `e2e/node_modules`).
- Результаты:
  - Выпуск: prod-образ собран и перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений (идемпотентен); бэкап `gabbro-20260918-212912.dump` (44K); health изнутри/снаружи OK; HTTP→308; `/`, `/api/products`, `/admin`, `robots.txt` — 200.
  - Прод-смоук — **28/28 PASS** (`tmp/t191-delivery-page-smoke.mjs`) + миграции (`4|false`) + прод-заказы не изменились (3 строки) — суммарно **30 PASS / 0 FAIL**: `/delivery` — контент (собственный транспорт, классы §14, зависимость стоимости, расчёт при оформлении, самовывоз), контакты и склад из `GET /api/settings/public` (телефон `+375 (29) 555-45-55`), нет карты/кнопки расчёта/«Состава заказа», CTA → `/catalog`/`/checkout`; `/cart` — без карты/расчёта и без ссылки на `/delivery`, «Оформить заказ» → `/checkout`; `/checkout` — клик по карте → «Рассчитать доставку» → серверная стоимость **1 745,03 BYN**, `POST /api/orders` = 0; mobile 390px — overflow 0/карты нет; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200.
  - Миграций не добавлялось; прод-схема осталась `version=4 dirty=false`.
- Известные проблемы: нет.
- Закрытие этапа: TASK-190/191 DONE; `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ 2026-09-18»; `docs/CHANGELOG.md`/`docs/TEST_PLAN.md` дополнены; финальный `make verify` — PASS.
