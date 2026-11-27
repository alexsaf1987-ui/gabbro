# TASK-282 — Демо-выпуск и смоук: фото на всех страницах и адрес; закрытие этапа (D-054)

- **Статус:** DONE
- **Этап:** 31
- **Зависимости:** TASK-280, TASK-281
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- `scripts/deploy/deploy.sh` (демо-профиль «Москва», D-050), SSH `gabbro-demo`/`proxsmax`, Playwright-смоук (`tmp/`, read-only), закрытие этапа.

## Необходимые тесты (§39–40)
- `make verify` — PASS; `make e2e` — PASS (сценарии не меняются, профиль по умолчанию BY).
- Демо-смоук (Playwright + curl + psql, read-only, `tmp/t282-demo-smoke.sh`/`.mjs`):
  - главная: все `<img>` галереи «Текстура и применение» — `/images/gabbro-demo.jpg` (3 из 3), прежние `gabbro-setts/tiles/paving` не используются;
  - каталог: 4 карточки — тот же ассет; файл отвечает 200 `image/jpeg`;
  - подсказка адреса на `/cart` — «Москва, Пресненская набережная, 12», без «Тверская 1»/«Смолевичи»;
  - регрессия D-053: подсказки телефона `+7`, российские ставки (котировка по «До 5 т»), `POST /api/orders` не вызывается;
  - регрессия TASK-263 (D-050): «₽», баннер, `noindex`, Метрика, склад/контакты из настроек;
  - прод `proxsmax` не затронут (контейнеры/health/заказы/настройки/тарифы).

## Цель
Выпустить демо-стенд с единым снимком на всех изображениях (главная + каталог) и реальным московским адресом-примером в подсказке; проверить смоуком и закрыть Этап 31.

## Контекст (только релевантное!)
- Решения: **D-049** (временный демо-стенд), **D-050** (профиль «Москва»), **D-053** (подсказки/ставки/фото каталога, Этап 30), **D-054** (все изображения + реальный адрес, Этап 31).
- Выпуск: `DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 VITE_YM_COUNTER_ID=112825339 VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json SEED_SETTINGS_OVERRIDES='…' SEED_TARIFF_OVERRIDES='…' bash scripts/deploy/deploy.sh` (значения — как в выпуске TASK-273: московские контакты/склад и ставки 5 000/50, 10 000/70, 25 000/110; в репозиторий не коммитятся, §35).

## Входные данные
- Смоук-образцы: `tmp/t273-demo-smoke.sh`/`.mjs` (оболочка + node), `tmp/t263-moscow-demo-smoke.*` (регрессия D-050).
- Демо-БД — тарифы уже российские (TASK-273); выпуск применяет те же env-значения повторно (идемпотентно).

## Разрешено изменять (allowed files)
- `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md`, `docs/TEST_PLAN.md`
- `docs/tasks/TASK-280.md`…`TASK-282.md` (отчёты)
- `tmp/*` (не коммитится, gitignored)
- Значения env демо-выпуска (вне репозитория)

## Запрещено (forbidden)
- Любые изменения кода продукта — дефект оформляется новым таском (§48.3).
- Деплой/изменения на `proxsmax`; `API.md`/`DATABASE.md`/миграции; e2e-сценарии; секреты в репозитории.

## Критерии готовности (acceptance criteria)
- [ ] Перед выпуском: `make verify` PASS, `make e2e` PASS; выпуск с чистого `master` (verify-stamp = HEAD), 11 шагов, миграции `4|false`.
- [ ] Демо-смоук PASS: 3 фото галереи главной + 4 карточки каталога — `gabbro-demo.jpg` (200 `image/jpeg`); подсказка адреса — «Москва, Пресненская набережная, 12»; регрессия D-053 (телефоны `+7`, ставки, котировка) и TASK-263 PASS; `POST /api/orders` не вызывается.
- [ ] Прод `proxsmax` не изменён (3 контейнера, health ok, заказы/настройки/тарифы без diff).
- [ ] Закрытие этапа: отчёты в брифах, `TASKS.md` (все DONE), `DEVELOPMENT_PLAN.md` («✅ ЗАКРЫТ»), `CHANGELOG.md`, `TEST_PLAN.md`; `make docs-check`/`make plan-check` — PASS.

## Команды проверки
```bash
make verify && make e2e
DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 \
  VITE_YM_COUNTER_ID=112825339 VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json \
  SEED_SETTINGS_OVERRIDES='…' SEED_TARIFF_OVERRIDES='…' bash scripts/deploy/deploy.sh
bash tmp/t282-demo-smoke.sh
make docs-check && make plan-check
```

## Ожидаемый результат
- На демо-стенде все изображения — присланный снимок, подсказка адреса — реальный адрес московского БЦ; прод не затронут; Этап 31 закрыт.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `make verify` (PASS, Vitest 415/56), `make e2e` (21 passed); `bash tmp/t282-deploy-demo.sh`; `bash tmp/t282-demo-smoke.sh` (+ `tmp/t282-demo-smoke.mjs`); регрессия `MODE=moscow bash tmp/t263-moscow-demo-smoke.sh`; `make docs-check`, `make plan-check`.
- Результаты: PASS. Выпуск с чистого `master` `90a80d2` — 11 шагов, миграции `4|false`, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-160138.dump (44K)`. Смоук — **23 оболочка + 25 node = 48/48 PASS**: главная — 3/3 фото галереи `/images/gabbro-demo.jpg`; каталог — 4/4 карточки тот же снимок (200 `image/jpeg`); подсказка адреса — «Москва, Пресненская набережная, 12»; карта — тайл Москвы; котировка (21,7 км, 12,5 м², «До 5 т») — 1 151 900 minor; `POST /api/orders` не вызывался; **регрессия TASK-263 — 82/82 PASS**; прод не затронут (3 контейнера, health ok, 6 заказов, настройки и BY-ставки без diff). Этап 31 закрыт.
- Известные проблемы: внешний смоук `deploy.sh` снова показал `000` сразу после пересоздания backend (та же гонка старта контейнера, что в TASK-273) — повторная проверка через 5 с: 200; не дефект.
