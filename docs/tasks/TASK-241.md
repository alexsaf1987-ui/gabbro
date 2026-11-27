# TASK-241 — Прод-выпуск и смоук: реальные фото вместо заглушек

- **Статус:** DONE 2026-09-19
- **Этап:** 26
- **Зависимости:** TASK-240
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой-плейбук `scripts/deploy/deploy.sh` (D-027: только чистый `master`, verify-stamp, бэкап), Docker/postgres на VPS `proxsmax`, SSH.
- Браузерный смоук — Playwright из `e2e/node_modules` (`chromium.launch()`, `ignoreHTTPSErrors: true`), скрипт-файл в `tmp/` (AGENTS §3), запуск через WSL.
- Проверка UI/сети: `img.src` галереи и карточек каталога, ответы `200` на файлы изображений, отсутствие SVG-заглушек, отсутствие горизонтального скролла (390 px).

## Необходимые тесты (§39–40)
- Перед выпуском: `make verify` и `make e2e` — зелёные (этап закрывается только после фактических прогонов).
- Прод-смоук (`tmp/t241-real-photos-smoke.mjs` + `.sh`, не в git):
  1. **HTTP (с сервера и снаружи):** `/`, `/catalog`, `/cart`, `/checkout`, `/api/health` — 200; HTTP → 308 HTTPS.
  2. **Главная, блок «Фактура и применение»:** 3 `figure.gallery__item`, у каждого `img.src` — `/images/gabbro-*.jpg`; прямые GET этих файлов — `200` и `content-type: image/jpeg`; в DOM нет `object-paving.svg`/`object-facade.svg`/`texture.svg`.
  3. **Каталог:** 4 карточки товара, `img.src` — не `/images/texture.svg`, а фото-заглушка (`.jpg`); каждый файл — `200`; загруженных админ-фото у seed-товаров нет, поэтому проверяется именно фолбэк.
  4. **Регрессии (read-only):** корзина считает доставку (стоимость > 0, итог = товары + доставка), `POST /api/orders` не вызывается; калькулятор каталога и цены с НДС — прежние; наличие фото не ломает ввод площади.
  5. **Mobile 390px:** `/` и `/catalog` — без горизонтального скролла.
  6. **Прод-данные:** 6 заказов владельца до/после не изменились; миграций нет — `version=4 dirty=false`.
- Скриншоты главной (галерея) и каталога — в `tmp/t241-*.png` (для владельца).

## Цель
Выпустить на прод (VPS `proxsmax`) D-047/TASK-240 и подтвердить смоуком: галерея главной и карточки каталога показывают реальные фото габбро-диабаза вместо SVG-заглушек, файлы отвечают 200, функциональных регрессий нет. Закрыть Этап 26.

## Контекст (только релевантное!)
- Решение **D-047** и реализация TASK-240 (в `master` через merge ветки).
- Выпуск — только `scripts/deploy/deploy.sh` с чистого `master` (D-027); миграции не добавляются (`000004` — последняя, `version=4`).
- Прод: https://192.168.100.170 (nginx → Go; статика frontend собирается в prod-образ, D-002). Админ-пароль — `/root/gabbro-admin-password.txt` на VPS (внешний смоук — только HTTP/UI, секреты не в репозиторий).
- Прод-заказы существуют (6) — смоук их не создаёт и не меняет (только read-only проверки).
- Образцы смоуков: `tmp/t231-area-only-smoke.mjs/.sh` (структура отчёта, HTTP/мобильные проверки), `tmp/t221-page-band-smoke.mjs` (скриншоты страниц).

## Входные данные
- Ветка TASK-240, смёрженная в `master`; зелёные `make verify`/`make e2e`.
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `.env` на VPS (не в git); `ssh proxsmax`.
- Браузерный смоук: `e2e/node_modules/playwright`; URL прод-главной и каталога, `product_id=1`.

## Разрешено изменять (allowed files)
- `docs/tasks/TASK-241.md` (отчёт), `docs/TASKS.md` (статус), `docs/DEVELOPMENT_PLAN.md` (закрытие Этапа 26), `docs/CHANGELOG.md`, `docs/TEST_PLAN.md` (итог смоука)
- `tmp/` (gitignored: `t241-real-photos-smoke.mjs`, `t241-real-photos-smoke.sh`, логи, скриншоты) — в коммит не попадает

## Запрещено (forbidden)
- Правки кода/контента (`backend/**`, `frontend/**`, `migrations/**`) — при дефекте этап `FAILED`, исправление отдельным таском с повторным прогоном.
- Правки контрактов `docs/API.md`/`docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `scripts/**` (кроме дефекта деплоя — тогда отдельным решением).
- Создание/изменение/удаление прод-заказов и других прод-данных; обходы деплой-guard (`DEPLOY_ALLOW_*`) без явной причины в отчёте; секреты в репозиторий (§27/§35).

## Критерии готовности (acceptance criteria)
- [ ] `make verify` и `make e2e` — PASS перед выпуском.
- [ ] Выпуск выполнен `scripts/deploy/deploy.sh` с чистого `master`; прод-миграции `version=4 dirty=false`; бэкап создан; health/HTTP→308/страницы — OK.
- [ ] Смоук: главная — 3 реальных фото (`.jpg`) вместо SVG, каждое `200 image/jpeg`; каталог — карточки с фото-заглушкой (не `texture.svg`), файлы `200`; регрессии отсутствуют (корзина/расчёт read-only, заказ не создаётся, калькулятор/цены прежние); `/`, `/catalog`, `/cart`, `/checkout`, `/api/health` — 200; mobile 390px без горизонтального скролла; прод-заказы не изменились.
- [ ] Результаты смоука (N/N PASS) — в отчёте брифа и `docs/CHANGELOG.md`; `docs/TEST_PLAN.md` дополнен итогом.
- [ ] Этап 26 закрыт: `docs/DEVELOPMENT_PLAN.md` — «✅ ЗАКРЫТ <дата>»; `docs/TASKS.md` — TASK-240/241 DONE; `docs-check` зелёный; финальный `make verify` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
make verify && make e2e
git checkout master && git pull --ff-only
bash scripts/deploy/deploy.sh
# на VPS: docker exec gabbro-prod-postgres-1 psql -U gabbro -d gabbro -c 'select version, dirty from schema_migrations'
bash tmp/t241-real-photos-smoke.sh     # отчёт N/N PASS
make verify                             # финальный, после записей в docs
```

## Ожидаемый результат
- Прод: галерея главной и каталог показывают реальные фото габбро-диабаза; SVG-заглушки в UI отсутствуют; корзина/расчёт/checkout без регрессий.
- Этап 26 закрыт; запись в CHANGELOG и отметка в плане; незакрытых этапов нет (`TASKS.md` — все DONE).

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-19**
- Команды:
  - `make verify` — PASS (verify-stamp совпал с HEAD `5a258e8`); `make e2e` — **19 passed** (перед выпуском).
  - `bash scripts/deploy/deploy.sh` — с чистого `master` `5a258e8`.
  - `bash tmp/t241-real-photos-smoke.sh` — **22/22 node + 3/3 оболочка/БД = 25/25 PASS**.
- Результаты:
  - **Деплой:** prod-образ собран/перенесён, backend пересоздан; миграции `version=4 dirty=false`; seed — 0 изменений; бэкап `gabbro-20260919-235735.dump` (44K); health изнутри/снаружи OK, HTTP→308, `/`, `/api/products`, `/admin`, `robots.txt` — 200.
  - **Главная:** галерея — 3 реальных фото (`/images/gabbro-setts.jpg`, `gabbro-tiles.jpg`, `gabbro-paving.jpg`), каждое `200 image/jpeg`, `naturalWidth > 0`; SVG-заглушек нет. Скриншот — `tmp/t241-gallery-desktop.png`.
  - **Каталог:** 4 карточки — `src` = `tiles`/`setts`/`paving`/`setts` (`.jpg`), общего `texture.svg` нет, каждый файл `200`; скриншот — `tmp/t241-catalog-desktop.png`.
  - **Регрессии (read-only):** калькулятор 12,5 м² — `≈1 513 шт`; карта/«Рассчитать доставку» — доставка **101,76 BYN**, товары **1 622,50 BYN**, итог **1 724,26 = 1 622,50 + 101,76 BYN**, `POST /api/orders` не вызывался.
  - **HTTP/mobile:** `/`, `/catalog`, `/cart`, `/checkout`, `/api/health` — 200; mobile 390px — overflow 0 px на `/` и `/catalog`.
  - **Прод-данные:** 6 заказов не изменились; миграций нет (`version=4 dirty=false`).
- Известные проблемы: нет. Товары 80×80×80 и 100×100×100 показывают один и тот же снимок — источник владельца (`Привер 3.jpg` = `пример4.jpg`) содержит дубликат; после загрузки реальных фото товаров в админке (D-018) фолбэк перестанет отображаться.
