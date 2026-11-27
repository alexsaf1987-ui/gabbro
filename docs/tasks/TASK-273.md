# TASK-273 — Демо-выпуск и смоук: подсказки, ставки, фото; закрытие этапа (D-053)

- **Статус:** DONE
- **Этап:** 30
- **Зависимости:** TASK-270, TASK-271, TASK-272
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- `scripts/deploy/deploy.sh` (демо-профиль «Москва», D-050), SSH к `gabbro-demo`/`proxsmax`, Playwright-смоук (`tmp/`, read-only), закрытие этапа (`DEVELOPMENT_PLAN.md`/`TASKS.md`/`CHANGELOG.md`, автопроверки).

## Необходимые тесты (§39–40)
- `make verify` — PASS; `make e2e` — PASS (сценарии не меняются, профиль по умолчанию BY).
- Демо-смоук (Playwright + curl + psql, read-only, `tmp/t273-demo-smoke.sh`/`.mjs`):
  - подсказки форм: checkout/контакты/отзыв — `+7 …`; подсказка адреса — «Москва, Тверская 1», без «Смолевичи/Комсомольская»;
  - каталог: все `<img>` карточек — `/images/gabbro-demo.jpg`, файл отвечает 200 `image/jpeg`;
  - демо-БД: `delivery_tariffs` — российские значения (5 000/50, 10 000/70, 25 000/110); котировка Москва→Мытищи для 12,5 м² товара 1 считается по тарифу «До 5 т» динамически от расстояния (база 10 000 ₽ + 70 ₽/км), `POST /api/orders` не вызывается;
  - регрессия TASK-263/268: «₽», без «Беларус/Борисов», баннер, `noindex`, телефон/адрес из настроек, Метрика;
  - прод `proxsmax` не затронут (контейнеры/health/заказы/настройки/noindex-режим).

## Цель
Выпустить демо-стенд `https://45.144.179.134.sslip.io` с российскими подсказками, российскими ставками доставки и единым фото каталога — только демо (D-053), проверить смоуком и закрыть Этап 30.

## Контекст (только релевантное!)
- Решения: **D-049** (временный внешний демо-стенд, прод не трогаем), **D-050** (демо-профиль «Москва»), **D-052** (склад из настроек), **D-053** (подсказки/ставки/фото — Этап 30).
- Демо-выпуск выполняется `deploy.sh` с хоста (чистый `master`, verify-stamp совпадает с HEAD):
  `DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 VITE_YM_COUNTER_ID=112825339 VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json SEED_SETTINGS_OVERRIDES='…' SEED_TARIFF_OVERRIDES='…' bash scripts/deploy/deploy.sh`.
  Существующие демо-значения `SEED_SETTINGS_OVERRIDES` — из TASK-263 (Москва/МО, `+7 (495)…`); новые `SEED_TARIFF_OVERRIDES` (предложены в D-053, при необходимости владелец поправит в админке): `{"До 1.5 т":{"base_rate_minor":500000,"per_km_rate_minor":5000},"До 5 т":{"base_rate_minor":1000000,"per_km_rate_minor":7000},"До 20 т":{"base_rate_minor":2500000,"per_km_rate_minor":11000}}`.
- Значения не коммитятся в репозиторий (§35) — передаются окружением демо-выпуска.

## Входные данные
- Смоук-образцы: `tmp/t268-warehouse-smoke.sh`/`.mjs`, `tmp/t263-moscow-demo-smoke.*` (структура отчёта/проверок).
- Демо-БД и прод-БД доступны по SSH (`gabbro-demo`, `proxsmax`), контейнер `gabbro-prod-postgres-1`.
- Ожидаемая котировка при distance_km = D: `1 000 000 + round(7 000 × D)` minor (тариф «До 5 т», вес 12,5 м² × 123 = 1 537,5 кг).

## Разрешено изменять (allowed files)
- `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md`, `docs/TEST_PLAN.md`
- `docs/tasks/TASK-270.md`…`TASK-273.md` (отчёты)
- `tmp/*` (не коммитится, gitignored)
- Значения env демо-выпуска (вне репозитория)

## Запрещено (forbidden)
- Любые изменения кода продукта — дефект оформляется новым таском (§48.3), а не правкой здесь.
- Деплой/изменения на `proxsmax` (прод); `API.md`/`DATABASE.md`/миграции; e2e-сценарии; секреты в репозитории.

## Критерии готовности (acceptance criteria)
- [ ] Перед выпуском: `make verify` PASS, `make e2e` PASS; выпуск с чистого `master` (verify-stamp = HEAD), 11 шагов, миграции `4|false`.
- [ ] Демо-смоук PASS: подсказки `+7`/«Москва…»; все карточки `/catalog` — `gabbro-demo.jpg` (200 `image/jpeg`); в демо-БД российские ставки; котировка по «До 5 т» сходится с формулой; `POST /api/orders` не вызывался.
- [ ] Регрессия TASK-263/268 — PASS (профиль «Москва», склад, Метрика, баннер, `noindex`).
- [ ] Прод `proxsmax` не изменён (3 контейнера, health ok, заказы/настройки без diff, аналитика выключена).
- [ ] Закрытие этапа: отчёты в брифах, `TASKS.md` (все DONE), `DEVELOPMENT_PLAN.md` («✅ ЗАКРЫТ»), `CHANGELOG.md`; `make docs-check`/`make plan-check` — PASS.

## Команды проверки
```bash
make verify && make e2e
DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_TLS_INSECURE=0 \
  VITE_YM_COUNTER_ID=112825339 VITE_DEMO_PROFILE=moscow VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json \
  SEED_SETTINGS_OVERRIDES='…' SEED_TARIFF_OVERRIDES='…' bash scripts/deploy/deploy.sh
bash tmp/t273-demo-smoke.sh
make docs-check && make plan-check
```

## Ожидаемый результат
- Демо-стенд: российские подсказки, российские ставки транспорта, единый снимок каталога; прод не затронут; Этап 30 закрыт.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `make verify` (PASS, Vitest 413/56), `make e2e` (21 passed); `bash tmp/t273-deploy-demo.sh` (демо-выпуск с `SEED_TARIFF_OVERRIDES`); `bash tmp/t273-demo-smoke.sh` (+ `tmp/t273-demo-smoke.mjs`); регрессия `MODE=moscow bash tmp/t263-moscow-demo-smoke.sh`; `make docs-check`, `make plan-check`.
- Результаты: PASS. Выпуск с чистого `master` `98579a3` — 11 шагов, миграции `4|false`, seed `settings_overrides=6 tariff_overrides=3`, бэкап `gabbro-20260921-153903.dump (44K)`. Смоук — **23 оболочка + 22 node = 45/45 PASS**: подсказки `+7` (checkout `+7 (999) 123-45-67`, контакты/отзыв `+7 (___) ___-__-__`), адрес «Москва, Тверская 1»; 4 карточки `/catalog` — `/images/gabbro-demo.jpg` (200 `image/jpeg`); демо-БД — российские ставки; котировка Москва→Мытищи (21,7 км, 12,5 м², «До 5 т») — **1 151 900 minor = 11 519,00 ₽**; карта — тайл Москвы; `POST /api/orders` не вызывался; **регрессия TASK-263 — 82/82 PASS**; прод не затронут (3 контейнера, health ok, 6 заказов, настройки и BY-ставки без diff). Этап 30 закрыт (TASKS/DEVELOPMENT_PLAN/CHANGELOG/TEST_PLAN).
- Известные проблемы: внешний смоук `deploy.sh` показал `000` сразу после пересоздания backend (гонка старта контейнера) — повторная проверка через 5 с: `/` и `/api/health` — 200; не дефект.
