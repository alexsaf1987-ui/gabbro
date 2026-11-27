# TASK-221 — Прод-выпуск и смоук: фиксированная полоса

- **Статус:** DONE 2026-09-19
- **Этап:** 24
- **Зависимости:** TASK-220
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой-плейбук `scripts/deploy/deploy.sh` (D-027: только чистый `master`, verify-stamp, бэкап), Docker/postgres на VPS `proxsmax`, SSH.
- Браузерный смоук — Playwright из `e2e/node_modules` (`chromium.launch()`, `ignoreHTTPSErrors: true`), скрипт-файл в `tmp/` (AGENTS §3), запуск через WSL.
- Проверка вёрстки: `boundingBox()` полосы на 7 страницах (равная высота), lead в контенте, отсутствие горизонтального скролла (mobile 390 px).

## Необходимые тесты (§39–40)
- Перед выпуском: `make verify` и `make e2e` — зелёные (этап закрывается только после фактических прогонов).
- Прод-смоук (`tmp/t221-page-band-smoke.mjs` + `.sh`, не в git):
  1. **Полоса на 7 страницах** (`/catalog`, `/delivery`, `/reviews`, `/about`, `/contacts`, `/cart`, `/checkout`): `.page-hero` отрисован, содержит только чип и `h1`; **высота полосы одинакова** на всех страницах (расхождение ≤1 px); на главной — прежний `.hero` без `.page-hero`.
  2. **Lead в контенте**: текст подзаголовка — первым абзацем контента (вне `.page-hero`) на каждой странице.
  3. **Переходы без скачков**: высота полосы при последовательных переходах между 7 страницами не меняется.
  4. **Функциональные регрессии (read-only)**: корзина с товаром (localStorage `gabbro.cart.v1`) — карта и «Рассчитать доставку» работают, серверная стоимость > 0 BYN и итог = товары + доставка; `POST /api/orders` не вызывается; checkout без выбора — подсказка/форма не сломаны.
  5. **Регрессии HTTP**: `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; `GET /api/settings/public` — контакты непустые.
  6. **Mobile 390px**: 7 внутренних страниц — без горизонтального скролла.
  7. **Прод-заказы**: состав заказов до/после смоука не изменился (смоук заказов не создаёт).
- Миграций нет: прод-схема остаётся `version=4 dirty=false`.

## Цель
Выпустить на прод (VPS `proxsmax`) фиксированную полосу внутренних страниц (TASK-220, D-045) и подтвердить смоуком: полоса не меняет высоту при переходах, подзаголовок — в контенте, вёрстка на мобиле целая, функциональность (корзина/расчёт/checkout) без регрессий. Закрыть Этап 24.

## Контекст (только релевантное!)
- Решение **D-045** и реализация TASK-220 (в `master` через merge ветки); D-044 частично отменено в части «lead в полосе».
- Выпуск — только `scripts/deploy/deploy.sh` с чистого `master` (D-027); миграции не добавляются (`000004` — последняя, `version=4`).
- Прод: https://192.168.100.170 (nginx → Go; SPA-страницы, `/api/*`). Админ-пароль — `/root/gabbro-admin-password.txt` на VPS (внешний смоук — только HTTP/UI, секреты не в репозиторий).
- Прод-заказы существуют (6) — смоук их не создаёт и не меняет (только read-only проверки).
- Образцы смоуков: `tmp/t211-page-hero-smoke.mjs/.sh` (структура отчёта, проверки полосы/mobile/HTTP), `tmp/t202-cart-delivery-smoke.mjs` (корзина/расчёт).

## Входные данные
- Ветка `t220-page-band`, смёрженная в `master`; зелёные `make verify`/`make e2e`.
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `.env` на VPS (не в git); `ssh proxsmax`.
- Браузерный смоук: `e2e/node_modules/playwright`.

## Разрешено изменять (allowed files)
- `docs/tasks/TASK-221.md` (отчёт), `docs/TASKS.md` (статус), `docs/DEVELOPMENT_PLAN.md` (закрытие Этапа 24), `docs/CHANGELOG.md`, `docs/TEST_PLAN.md` (итог смоука)
- `tmp/` (gitignored: `t221-page-band-smoke.mjs`, `t221-page-band-smoke.sh`, логи, скриншоты) — в коммит не попадает

## Запрещено (forbidden)
- Правки кода/контента (`backend/**`, `frontend/**`, `migrations/**`) — при дефекте этап `FAILED`, исправление отдельным таском с повторным прогоном.
- Правки контрактов `docs/API.md`/`docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `scripts/**` (кроме дефекта деплоя — тогда отдельным решением).
- Создание/изменение/удаление прод-заказов и других прод-данных; обходы деплой-guard (`DEPLOY_ALLOW_*`) без явной причины в отчёте; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `make verify` и `make e2e` — PASS перед выпуском.
- [ ] Выпуск выполнен `scripts/deploy/deploy.sh` с чистого `master`; прод-миграции `version=4 dirty=false`; бэкап создан; health/HTTP→308/страницы — OK.
- [ ] Смоук: `.page-hero` с чипом и `h1` на 7 внутренних страницах, высота полосы одинакова (≤1 px) и не меняется при переходах; главная — прежний `.hero`; lead — первым абзацем контента; корзина — карта и расчёт работают (стоимость > 0 BYN, итог = товары + доставка), заказ не создаётся; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; mobile 390px без горизонтального скролла; прод-заказы не изменились.
- [ ] Результаты смоука (N/N PASS) — в отчёте брифа и `docs/CHANGELOG.md`; `docs/TEST_PLAN.md` дополнен итогом.
- [ ] Этап 24 закрыт: `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ <дата>»; `docs/TASKS.md` — TASK-220/221 DONE; `docs-check` зелёный; финальный `make verify` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
make verify && make e2e
git checkout master && git pull --ff-only
bash scripts/deploy/deploy.sh
# на VPS: docker exec gabbro-prod-postgres-1 psql -U gabbro -d gabbro -c 'select version, dirty from schema_migrations'
bash tmp/t221-page-band-smoke.sh     # отчёт N/N PASS
make verify                           # финальный, после записей в docs
```

## Ожидаемый результат
- Прод: полоса внутренних страниц фиксированной высоты (чип + заголовок), подзаголовок — первым абзацем контента; переходы без скачков, вёрстка/функциональность без регрессий.
- Этап 24 закрыт; запись в CHANGELOG и отметка в плане; незакрытых этапов нет (`TASKS.md` — все DONE).

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-19**
- Команды:
  - `make verify` — PASS (verify-stamp совпал с HEAD `b7edb5f`); `make e2e` — **18 passed** (перед выпуском на master).
  - `bash scripts/deploy/deploy.sh` — с чистого `master` `b7edb5f` (ветка TASK-220 фактически `t220-fixed-band`; в брифе была указана как `t220-page-band`).
  - `bash tmp/t221-page-band-smoke.sh` — **46/46 node + 2/2 оболочка/БД = 48/48 PASS**.
- Результаты:
  - **Деплой:** prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260919-095656.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.
  - **Полоса (7 страниц):** `.page-hero` — только eyebrow-чип и `h1` (`.page-hero__lead` = 0); высота **121 px** на всех страницах (spread 0 px, коридор 116–124), при повторных переходах maxDelta 0 px; заголовки и чипы совпали с ожидаемыми.
  - **Lead:** на всех 7 страницах `.page-lead` — первый элемент контента, вне `.page-hero`, ниже полосы (тексты — прежние из §7-модулей).
  - **Главная:** прежний `.hero`, `.page-hero` отсутствует; `/delivery` — без карты/расчёта, CTA → `/cart`.
  - **Регрессии (read-only):** корзина — карта и «Рассчитать доставку» работают, доставка **101,76 BYN**, итог **1 724,26 = 1 622,50 + 101,76 BYN**, `POST /api/orders` не вызывался (0); checkout без выбора — подсказка/ссылка, самовывоз — форма без карты; `/`, `/catalog`, `/checkout`, `/delivery`, `/api/health` — 200; `GET /api/settings/public` — контакты непустые.
  - **Mobile 390px:** 7 внутренних страниц — overflow 0 px.
  - **Прод-заказы:** 6 заказов владельца не изменились (смоук read-only); миграций нет (`version=4 dirty=false`).
  - Скриншоты — `tmp/t221-band-*.png`; машинный отчёт — `tmp/t221-page-band-smoke-result.json`.
- Известные проблемы: нет; откат к виду D-044 допустим (решение D-045).
