# TASK-285 — Выпуск и смоук: мессенджеры на публичной странице (прод + демо)

- **Статус:** DONE
- **Этап:** 33
- **Зависимости:** TASK-284
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой `scripts/deploy/deploy.sh` (прод `proxsmax` — параметры по умолчанию; демо — параметры профиля «Москва» по образцу `tmp/t282-deploy-demo.sh`).
- Playwright-смоук (read-only, `tmp/`), проверки БД/API, закрытие этапа (TASKS/DEVELOPMENT_PLAN/CHANGELOG/TEST_PLAN + автопроверки).

## Необходимые тесты (§39–40)
- Прод-смоук `tmp/t285-prod-smoke.mjs` (+ `.sh`): `GET /api/settings/public` → каждый мессенджер виден на `/contacts` как `Подпись: <a href="url">url</a>` (не пустая строка); `href` = `url` из ответа API; остальные страницы (`/`, `/catalog`, `/api/health`) — 200; заказы и настройки до/после не изменились (read-only).
- Демо-смоук `tmp/t285-demo-smoke.mjs` (+ `.sh`): то же на `https://45.144.179.134.sslip.io`; плюс регрессия **TASK-263** (`MODE=moscow bash tmp/t263-moscow-demo-smoke.sh` — не ниже прежних 82/82).
- `make verify` и `make e2e` — зелёные (без правок сценариев).
- `make plan-check`, `make docs-check` — зелёные (закрытие этапа 33).

## Цель
Выпустить исправление TASK-284 на прод `proxsmax` и временный демо-стенд, смоуком подтвердить, что мессенджеры из настроек отображаются на `/contacts` на обоих стендах, и закрыть этап 33.

## Контекст (только релевантное!)
- Дефект владельца (2026-09-21): мессенджеры (Telegram) не отображались; причина — расхождение формы `{label,value}` во фронтенде с контрактным `{type,url}` (TASK-284/D-055). После TASK-284 страница исправлена; выпуск — этот таск.
- Текущие данные стендов (значения могут поменяться — смоук читает их из API, а не хардкодит): прод — `[{"type":"telegram","url":"http://marsg"}]`, демо — `[{"type":"telegram","url":"https://hddfefew"}]`. Настройки владельца смоуком не менять.
- Прод: `scripts/deploy/deploy.sh` с дефолтными параметрами (`proxsmax`, самоподписанный TLS); демо: `DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 VITE_YM_COUNTER_ID=112825339 VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json SEED_SETTINGS_OVERRIDES='…' SEED_TARIFF_OVERRIDES='…'` — значения только в env/tmp-скрипте хоста (§35), в репозиторий не коммитятся.
- Выпуск — только с чистого `master` и зелёного verify-stamp (D-027); бэкап БД выполняет `deploy.sh`; миграций в этом этапе нет (`version=4 dirty=false`).
- Контракты `API.md`/`DATABASE.md` не меняются; данные прода (заказы, настройки) смоук не меняет.

## Входные данные
- Исправление TASK-284 (commit с зелёными `make verify`/`make e2e`).
- `scripts/deploy/deploy.sh`, `docs/DEPLOY.md`; образец демо-выпуска — `tmp/t282-deploy-demo.sh` (значения демо уже на хосте), образец смоука — `tmp/t282-demo-smoke.mjs`/`.sh`, регрессия — `tmp/t263-moscow-demo-smoke.sh`.
- Живые стенды: прод `https://192.168.100.170`, демо `https://45.144.179.134.sslip.io`; предпроверка дефекта — `tmp/t284-probe.mjs` (`<li>: <a></a></li>` до фикса).

## Разрешено изменять (allowed files)
- `tmp/` — смоук-скрипты TASK-285 и логи (gitignored)
- `docs/tasks/TASK-285.md` (отчёт), `docs/CHANGELOG.md`
- `docs/TEST_PLAN.md` (запись о прод-/демо-смоуке этапа 33)
- `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md` (статусы DONE + «✅ ЗАКРЫТ»)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md`, backend, миграции, seed, админка.
- Изменение настроек, заказов и других данных прода и демо (смоук — read-only; `POST /api/orders` не вызывать).
- Значения демо-конфигурации в репозиторий (§35) — только env хоста/`tmp/`.
- Выпуск при красном `make verify`/`make e2e` или с грязного дерева (обходы guard-ов `deploy.sh` не использовать).

## Критерии готовности (acceptance criteria)
- [x] Перед выпуском: `make verify` и `make e2e` — PASS; дерево чистое, `master` (verify-stamp совпадает).
- [x] Прод-выпуск `deploy.sh` — успешен; в логе миграции `4|false`, seed без изменений, бэкап создан.
- [x] Прод-смоук: на `/contacts` каждый мессенджер из `GET /api/settings/public` отображается подписью и рабочей ссылкой (`href` = `url`), блок не пустой; `/`, `/catalog`, `/api/health` — 200; число и данные заказов/настроек до и после совпадают.
- [x] Демо-выпуск с профилем «Москва» — успешен (11 шагов, миграции `4|false`, seed `settings_overrides=6 tariff_overrides=3`).
- [x] Демо-смоук: мессенджеры на `/contacts` отображаются (подпись + ссылка из настроек демо-БД); регрессия TASK-263 — не ниже 82/82.
- [x] Все смоуки read-only: `POST /api/orders` не вызывался, настройки/заказы стендов не изменились.
- [x] Этап 33 закрыт: TASKS.md (DONE), DEVELOPMENT_PLAN.md («✅ ЗАКРЫТ»), CHANGELOG.md (план/реализация/выпуск), TEST_PLAN.md; `make docs-check`/`plan-check`/`verify` — PASS.

## Команды проверки
```bash
make verify && make e2e
# прод (proxsmax; параметры deploy.sh по умолчанию)
bash scripts/deploy/deploy.sh
# демо (профиль «Москва»; параметры — по образцу tmp/t282-deploy-demo.sh)
bash tmp/t285-deploy-demo.sh
# смоуки (read-only)
bash tmp/t285-prod-smoke.sh
bash tmp/t285-demo-smoke.sh
MODE=moscow bash tmp/t263-moscow-demo-smoke.sh
# закрытие этапа и автопроверки
make plan-check && make docs-check && make verify
```

## Ожидаемый результат
- На проде и демо `/contacts` показывает мессенджеры из админки (Telegram и любые другие типы) подписью и ссылкой; дефект владельца закрыт на обоих стендах.
- Этап 33 закрыт; отчёты — в CHANGELOG.md и TEST_PLAN.md.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-21)
- **Команды:** `make verify` (PASS, Vitest 419/57), `make e2e` (21 passed) — перед выпуском; `bash scripts/deploy/deploy.sh` (прод); `bash tmp/t285-prod-smoke.sh`; `bash tmp/t285-deploy-demo.sh` (демо, профиль moscow); `bash tmp/t285-demo-smoke.sh`; `MODE=moscow bash tmp/t263-moscow-demo-smoke.sh`; `make plan-check`/`docs-check`/`verify` после закрытия.
- **Результаты:**
  - **Прод `proxsmax`:** выпуск с чистого `master` `4cae9e1` (verify-stamp совпал), 11 шагов, миграции `4|false`, seed без изменений, бэкап `gabbro-20260921-221427.dump (44K)`. Прод-смоук `tmp/t285-prod-smoke.sh` — **PASS**: 3 контейнера, `/contacts` → `Telegram: http://marsg` (подпись из `type`, `href` = `url` из настроек, блок не пустой — прежний `<li>: <a></a></li>` исчез), `/`, `/catalog`, `/contacts`, `/api/health` — 200; 6 прод-заказов и настройки (включая `messengers`) без diff. Скриншот — `tmp/t285-prod-contacts.png`.
  - **Демо `45.144.179.134.sslip.io`:** выпуск с тем же `master` (профиль `moscow`, Метрика 112825339, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-191718.dump (44K)`). Демо-смоук `tmp/t285-demo-smoke.sh` — **PASS**: `/contacts` → `Telegram: https://hddfefew` (`href` = `url`, блок не пустой), страницы — 200; 2 демо-заказа и настройки без diff; **регрессия TASK-263 — 82/82 PASS** (22 оболочка + 60 node). Скриншот — `tmp/t285-demo-contacts.png`.
  - Смоуки read-only: `POST /api/orders` не вызывался, данные стендов не менялись.
- **Известные проблемы:** внешний смоук `deploy.sh` на демо дал `000` по `https://45.144.179.134` — известный артефакт: сертификат Let's Encrypt выдан на `<ip>.sslip.io`, а смоук деплоя (при `DEPLOY_TLS_INSECURE=0`) ходит на IP без `-k`; публичный адрес `https://45.144.179.134.sslip.io` — 200 (проверено). Не дефект задачи (та же картина в отчётах TASK-273/282). Значения мессенджеров на стендах оставлены как в настройках владельца (`http://marsg` на проде, `https://hddfefew` на демо) — смоуком ничего не правилось.
