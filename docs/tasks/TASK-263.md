# TASK-263 — Демо-выпуск «Москва» на 45.144.179.134.sslip.io: build-args, настройки, fail2ban на демо, смоук + проверка отката

- **Статус:** DONE 2026-09-21 (вторая попытка: первый прогон FAILED — дефект геокодинга, закрыт TASK-265)
- **Этап:** 28
- **Зависимости:** TASK-260, TASK-261, TASK-262
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Деплой по `docs/DEPLOY.md` (`scripts/deploy/deploy.sh`, D-049), SSH (`ssh proxsmax`-стиль доступ к демо-хосту), bash; Playwright-смоук (образец `tmp/t252-demo-smoke.sh`).

## Необходимые тесты (§39–40)
- `make verify` перед выпуском; `make e2e`.
- Смоук демо (read-only + контрольные проверки, см. критерии); проверка отката (перевыпуск без профиля → прежний BY-вид); проверка fail2ban на демо-хосте.

## Цель
Выпустить демо-стенд `https://45.144.179.134.sslip.io` в профиле «Москва» (D-050): «₽», московские контакты/склад, тексты Москвы/МО, справочник Москвы, баннер «тестовый сайт», noindex — и установить fail2ban на демо-хост (D-051). Прод `proxsmax` не трогать. Доказать работоспособность отката.

## Контекст (только релевантное!)
- D-050 (профиль, откат), D-049 (демо-хост, `deploy.sh` параметризован), D-048 (Метрика остаётся), D-051 (fail2ban).
- `deploy.sh` уже параметризован: `DEPLOY_HOST`, `DEPLOY_HOST_NAME`, `DEPLOY_SMOKE_URL`, `VITE_YM_COUNTER_ID` (образец passthrough build-arg).
- Значения демо (в `.env` демо-хоста, НЕ в репо, §35): `VITE_DEMO_PROFILE=moscow`, `VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json`, `SEED_SETTINGS_OVERRIDES={"contact_phone":"+7 (495) 000-00-00","contact_email":"info@example.ru","contact_address":"г. Москва, ул. Примерная, 1","warehouse_lat":55.7558,"warehouse_lon":37.6173,"warehouse_address":"г. Москва, ул. Примерная, 1"}`. Контакты-заглушки; владелец может заменить их в админке демо.
- Откат по D-050: перевыпуск с `VITE_DEMO_PROFILE=` (пусто).

## Входные данные
- Результаты TASK-260 (env-профиль, баннер, noindex, `VITE_SETTLEMENTS_URL`), TASK-261 (`SEED_SETTINGS_OVERRIDES`), TASK-262 (`settlements-ru-moscow.json`).
- `scripts/deploy/deploy.sh`, `docker-compose.prod.yml`, `scripts/ops/install-fail2ban.sh` (создаётся здесь или в TASK-264 — согласовать в отчёте; допустимо написать здесь и переиспользовать в TASK-264).
- `docs/DEPLOY.md`, смоук-образец `tmp/t252-demo-smoke.sh`.

## Разрешено изменять (allowed files)
- `scripts/deploy/deploy.sh` — passthrough/документирование новых env (`VITE_DEMO_PROFILE`, `VITE_SETTLEMENTS_URL`, `SEED_SETTINGS_OVERRIDES`); дефолты пустые (прод-поведение прежнее).
- `docker-compose.prod.yml` — env для сервиса seed / build-args (если не закрыто в TASK-260/261).
- `scripts/ops/install-fail2ban.sh` (новый, идемпотентный: apt install fail2ban, jail.local sshd `bantime=1h findtime=10m maxretry=5`, `systemctl enable --now`, печать `fail2ban-client status sshd`).
- `docs/DEPLOY.md` — короткий раздел «Демо-профиль Москва» (env-переменные, откат).
- `tmp/t263-moscow-demo-smoke.sh` (новый смоук; `tmp/` gitignored).
- `.env.example` — если переменные ещё не описаны TASK-260/261.

## Запрещено (forbidden)
- Деплой/конфигурация прода `proxsmax` (кроме TASK-264 — отдельно), `API.md`/`DATABASE.md`, миграции, backend/frontend-логика (правки только в рамках passthrough).
- Реальные ПДн/пароли в репо; изменение прод-справочника `settlements-by.json`.
- Секреты/значения профиля в git (только `.env` демо-хоста).

## Критерии готовности (acceptance criteria)
- [ ] `make verify` и `make e2e` зелёные; деплой с чистого `master` проходит все шаги.
- [ ] Демо-смоук PASS: `https://45.144.179.134.sslip.io` — 200; на публичных страницах «₽» (каталог/корзина), нет «Беларус/Борисов», есть «Москв»; шапка/подвал — телефон `+7 (495)…` и адрес Москва (из настроек); баннер «тестовый сайт» виден, на `/admin` отсутствует; `<meta robots noindex>` присутствует; подсказка адреса «Мыти» → «Мытищи» (справочник МО); Метрика (beacon `mc.yandex.ru`) работает; `/api/health` ok.
- [ ] Расчёт доставки на демо работает (склад — Москва, маршрут/сумма приходят с сервера); `POST /api/orders` смоуком не вызывается (read-only) либо тестовый заказ удалён.
- [ ] fail2ban активен на демо-хосте: `systemctl is-active fail2ban` = active, `fail2ban-client status sshd` печатает jail.
- [ ] Откат проверен: перевыпуск с пустым профилем → публичный сайт в прежнем BY-виде (BYN, «Беларусь», без баннера/noindex); затем возврат профиля (финальное состояние демо — «Москва»).
- [ ] Прод `proxsmax` не изменён (контейнеры/health/данные — как до работ).

## Команды проверки
```bash
make verify && make e2e
# выпуск (значения env — на демо-хосте, см. D-050/D-049):
bash scripts/deploy/deploy.sh   # с DEPLOY_* демо-хоста
bash tmp/t263-moscow-demo-smoke.sh
ssh <demo-host> 'systemctl is-active fail2ban && fail2ban-client status sshd'
```

## Ожидаемый результат
- Демо-стенд показывает сайт «для Москвы» с пометкой «тестовый», Метрика работает, откат доказан; fail2ban на демо активен; прод нетронут. Этап готов к закрытию (TASK-264 — fail2ban на проде + документация).

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-21** (вторая попытка; первый прогон — FAILED из-за `countrycodes=by`, дефект закрыт TASK-265)
- Команды: `make verify` + `make e2e` — PASS (на чистом `master` c3c4cdb и повторно на 052fa8e после TASK-265); демо-выпуск `deploy.sh` (DEPLOY_HOST=gabbro-demo, DEPLOY_HOST_NAME=45.144.179.134, `VITE_YM_COUNTER_ID=112825339`, moscow-профиль + `SEED_SETTINGS_OVERRIDES`) — все 11 шагов, миграции `4|false`, seed `settings_overrides=6`; смоук `tmp/t263-moscow-demo-smoke.sh`; проверка отката — выпуск без профиля + `MODE=by`; финальный возврат moscow-профиля.
- Результаты:
  - **Финальное состояние демо — профиль «Москва»**: смоук **82/82 PASS** (60 node + 22 оболочка), 0 FAIL: HTTP→308, TLS Let's Encrypt; на 8 публичных страницах нет «Беларус/Борисов/республик», есть «Москв», баннер «Тестовый демонстрационный сайт» и `robots noindex, nofollow`; каталог/корзина — «₽», «BYN» не отображается; телефон `+7 (495) 000-00-00` и адрес Москвы из настроек демо-БД; подсказка «Мыти» → «Мытищи» (датасет МО, `/data/settlements-ru-moscow.json`); геокодинг и серверный расчёт доставки (Москва → Мытищи) — **1 089,12 ₽**, `POST /api/orders` не вызывался (read-only); Метрика 112825339 работает (SPA-hit 11→12), в `/admin` — 0 запросов и `window.ym` не определён; прод `proxsmax` — без баннера, «BYN», `index, follow`, аналитика выключена.
  - **Откат проверен:** выпуск без `VITE_DEMO_PROFILE`/`VITE_SETTLEMENTS_URL`/`SEED_SETTINGS_OVERRIDES` → смоук `MODE=by` **30/30 PASS** (11 node + 19 оболочка): «Беларус» на главной, «BYN», без баннера и `noindex`, Метрика остаётся. Затем профиль возвращён (финальный выпуск — `master` `052fa8e`, `Демо-профиль: moscow`).
  - **fail2ban на демо:** `scripts/ops/install-fail2ban.sh` (по ssh stdin) — установлен/активен, sshd-джейл; `--check` — OK; повторный запуск идемпотентен (конфиг «уже актуален», без дублей).
  - **Прод не затронут:** 3 контейнера живы, health ok, настройки (адрес Борисов), аналитика выключена, 6 прод-заказов до/после не изменились (diff пуст).
  - Геокодинг демо закреплён в `.env` хоста: `NOMINATIM_COUNTRY_CODES=ru` (TASK-265).
- Известные проблемы: нет. Бэкапы демо в процессе работы: `gabbro-20260921-121806/122014/122135.dump` (44K).
