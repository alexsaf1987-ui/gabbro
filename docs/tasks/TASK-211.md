# TASK-211 — Прод-выпуск и смоук: hero внутренних страниц

- **Статус:** DONE 2026-09-18
- **Этап:** 23
- **Зависимости:** TASK-210
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой-плейбук `scripts/deploy/deploy.sh` (D-027: только чистый `master`, verify-stamp, бэкап), Docker/postgres на VPS `proxsmax`, SSH.
- Браузерный смоук — Playwright из `e2e/node_modules` (`chromium.launch()`, `ignoreHTTPSErrors: true`), скрипт-файл в `tmp/` (AGENTS §3), запуск через WSL.
- Проверка вёрстки: `.page-hero` на страницах, отсутствие горизонтального скролла (mobile 390px).

## Необходимые тесты (§39–40)
- Перед выпуском: `make verify` и `make e2e` — зелёные (этап закрывается только после фактических прогонов).
- Прод-смоук (`tmp/t211-page-hero-smoke.mjs` + `.sh`, не в git):
  1. **Hero на 7 страницах**: `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout` — отрисован `.page-hero`, внутри — один `h1` с ожидаемым текстом; на главной — прежний `.hero` (не `.page-hero`).
  2. **Информационный `/delivery`**: по-прежнему без карты и кнопки «Рассчитать доставку»; CTA «Оформить заказ» → `/cart`.
  3. **Функциональные регрессии (read-only)**: корзина с товаром (localStorage `gabbro.cart.v1`) — карта и «Рассчитать доставку» на месте, клик по карте → расчёт → серверная стоимость > 0 BYN и итог = товары + доставка; `POST /api/orders` не вызывается; checkout без карты (прямой заход — подсказка/форма не сломаны).
  4. **Регрессии HTTP**: `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; `GET /api/settings/public` — контакты непустые; «Доставка» CTA → `/cart`.
  5. **Mobile 390px**: `/catalog`, `/delivery`, `/cart`, `/checkout` — без горизонтального скролла.
  6. **Прод-заказы**: состав заказов до/после смоука не изменился (смоук заказов не создаёт).
- Миграций нет: прод-схема остаётся `version=4 dirty=false`.

## Цель
Выпустить на прод (VPS `proxsmax`) единый «каменный» hero внутренних страниц (TASK-210, D-044) и подтвердить смоуком: страницы выглядят в одном языке с главной, вёрстка на мобиле целая, функциональность (корзина/расчёт/checkout) без регрессий. Закрыть Этап 23.

## Контекст (только релевантное!)
- Решение **D-044** и реализация TASK-210 (в `master` через merge ветки).
- Выпуск — только `scripts/deploy/deploy.sh` с чистого `master` (D-027); миграции не добавляются (`000004` — последняя, `version=4`).
- Прод: https://192.168.100.170 (nginx → Go; SPA-страницы, `/api/*`). Админ-пароль — `/root/gabbro-admin-password.txt` на VPS (внешний смоук — только HTTP/UI, секреты не в репозиторий).
- Прод-заказы существуют — смоук их не создаёт и не меняет (только read-only проверки).
- Образцы смоуков: `tmp/t202-cart-delivery-smoke.mjs` (структура отчёта), `tmp/t191-delivery-page-smoke.mjs` (mobile/HTTP).

## Входные данные
- Ветка `t210-page-hero`, смёрженная в `master`; зелёные `make verify`/`make e2e`.
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `.env` на VPS (не в git); `ssh proxsmax`.
- Браузерный смоук: `e2e/node_modules/playwright`.

## Разрешено изменять (allowed files)
- `docs/tasks/TASK-211.md` (отчёт), `docs/TASKS.md` (статус), `docs/DEVELOPMENT_PLAN.md` (закрытие Этапа 23), `docs/CHANGELOG.md`, `docs/TEST_PLAN.md` (итог смоука)
- `tmp/` (gitignored: `t211-page-hero-smoke.mjs`, `t211-page-hero-smoke.sh`, логи, скриншоты) — в коммит не попадает

## Запрещено (forbidden)
- Правки кода/контента (`backend/**`, `frontend/**`, `migrations/**`) — при дефекте этап `FAILED`, исправление отдельным таском с повторным прогоном.
- Правки контрактов `docs/API.md`/`docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `scripts/**` (кроме дефекта деплоя — тогда отдельным решением).
- Создание/изменение/удаление прод-заказов и других прод-данных; обходы деплой-guard (`DEPLOY_ALLOW_*`) без явной причины в отчёте; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [x] `make verify` и `make e2e` — PASS перед выпуском.
- [x] Выпуск выполнен `scripts/deploy/deploy.sh` с чистого `master`; прод-миграции `version=4 dirty=false`; бэкап создан; health/HTTP→308/страницы — OK.
- [x] Смоук: `.page-hero` с `h1` на 7 внутренних страницах, главная — прежний `.hero`; `/delivery` без карты, CTA → `/cart`; корзина — карта и расчёт работают (стоимость > 0 BYN, итог = товары + доставка), заказ не создаётся; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; mobile 390px без горизонтального скролла; прод-заказы не изменились.
- [x] Результаты смоука (N/N PASS) — в отчёте брифа и `docs/CHANGELOG.md`; `docs/TEST_PLAN.md` дополнен итогом.
- [x] Этап 23 закрыт: `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ <дата>»; `docs/TASKS.md` — TASK-210/211 DONE; `docs-check` зелёный; финальный `make verify` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
make verify && make e2e
git checkout master && git pull --ff-only
bash scripts/deploy/deploy.sh
# на VPS: docker exec gabbro-prod-postgres-1 psql -U gabbro -d gabbro -c 'select version, dirty from schema_migrations'
bash tmp/t211-page-hero-smoke.sh     # отчёт N/N PASS
make verify                           # финальный, после записей в docs
```

## Ожидаемый результат
- Прод: внутренние страницы в едином «каменном» языке с главной; функциональность и вёрстка без регрессий.
- Этап 23 закрыт; запись в CHANGELOG и отметка в плане; незакрытых этапов нет (`TASKS.md` — все DONE).

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-18
- Команды: `make verify` + `make e2e` (WSL, HEAD `f092a6e`, verify-stamp совпал); `bash scripts/deploy/deploy.sh` (лог `tmp/t211-deploy.log`); проверка миграций/заказов по SSH; `bash tmp/t211-page-hero-smoke.sh` (WSL, node + Playwright).
- Результаты:
  - Перед выпуском: `make verify` — PASS (Vitest **362 passed**, 50 файлов), `make e2e` — **18 passed**.
  - Выпуск (`deploy.sh` с чистого `master` `f092a6e`): prod-образ собран и перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260918-235319.dump` (44K); health изнутри/снаружи OK; HTTP→308; `/`, `/api/products`, `/admin`, `robots.txt` — 200.
  - Прод-смоук — **30/30 PASS** (node) + **2/2** (оболочка: миграции `4|false`, прод-заказы не изменились read-only) = **32/32 PASS**: `.page-hero` + `h1` на `/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout` (главная — прежний `.hero`); `/delivery` — без карты/расчёта, CTA → `/cart`; корзина — карта и «Рассчитать доставку» работают (доставка **101,74 BYN**, итог **1 724,24 = 1 622,50 + 101,74 BYN**), `POST /api/orders` = 0; checkout — прямой заход даёт подсказку/ссылку, самовывоз — форма без карты; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; mobile 390px — overflow 0 px на всех 7 страницах; 6 прод-заказов владельца не изменились.
  - Миграций нет — прод-схема осталась `version=4 dirty=false`. Скриншоты страниц — `tmp/t211-page-*.png`.
  - Попутно подтверждено в проде: исправленные в TASK-210 давние мобильные переполнения (`/about` 2px, `/contacts` 39px, `/reviews` 12px) — на 390px их больше нет.
- Известные проблемы: нет. Первый прогон node-смоука дал 29/30 из-за дефекта самого смоук-скрипта (проверка главной выполнялась без перехода на `/`) — исправлено, повторный прогон 30/30; заказы смоук не создаёт.
- Закрытие этапа: TASK-210/211 DONE; `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ 2026-09-18»; `docs/CHANGELOG.md`/`docs/TEST_PLAN.md` дополнены; финальный `make verify` — PASS.
