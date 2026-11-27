# TASK-293 — SQL-инъекции: read-only прогон sqlmap + фиксация результата

- **Статус:** DONE 2026-10-08
- **Этап:** 34
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Безопасный запуск `sqlmap` (низкий риск/уровень, только чтение), выбор публичных параметров из `API.md`, фиксация результата; чтение D-056 и аудита D-051.

## Необходимые тесты (§39–40)
- `make dast` (или отдельная цель `sqlmap`) на публичных GET-параметрах — read-only; результат «инъекций нет» либо конкретный finding.
- Данные стенда не изменяются (`POST`/мутации не выполняются); повтор прогона не ломает стенд.

## Цель
Проверить публичные и admin-входные точки на SQL-инъекции безопасным профилем `sqlmap` (`--batch --risk=1 --level=1`, только чтение) и зафиксировать результат в `docs/SECURITY.md`.

## Контекст (только релевантное!)
- Пробел, найденный в анализе пробелов (2026-09-21): `sqlmap` не запускался; статический аудит (D-051, TASK-264) доказал параметризацию pgx, но внешней динамической проверки не было.
- Решение **D-056**: sqlmap — только read-only и безопасные настройки, только свой стенд; находки не глушатся.
- `docs/SECURITY.md` раздел «SQL-инъекции: аудит (D-051, TASK-264)» — архитектурная база; этот таск добавляет динамическое подтверждение.
- Кандидаты-параметры из `API.md`: публичные `GET` (`/api/products` фильтры/пагинация, `/api/reviews` пагинация, `/api/delivery/...` параметры, `/api/settings/public`), форма логина админки. Тела `POST` и загрузки — вне объёма (создание данных).
- Контракты `API.md`/`DATABASE.md` и prod-код не меняются.

## Входные данные
- `docs/API.md` (публичные endpoints и параметры), `docs/SECURITY.md` (D-051-аудит), `backend/internal/postgres/*` (для понимания запросов), `docs/DEPLOY.md` (хост).
- WSL Ubuntu; `sqlmap` может требовать установки (`apt`/`pip`/`pipx`).

## Разрешено изменять (allowed files)
- `scripts/security/**` — скрипт sqlmap-проверки/установщик;
- `Makefile` — цель `sqlmap` (или встраивание в `dast`, согласованно с TASK-292);
- `.gitignore` — артефакты отчётов;
- `docs/SECURITY.md` — раздел «Динамическая проверка SQL-инъекций (sqlmap)»;
- `docs/TEST_PLAN.md` — запись о проверке.

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код, миграции, `docker-compose*.yml`;
- `--risk`/`--level` выше 1, `--os-shell`, `--file-read/write`, `--dump`, любые записывающие/разрушительные опции;
- сканировать чужие хосты; брутфорс/DoS;
- глушить найденную инъекцию — обязателен бриф-дефект.

## Критерии готовности (acceptance criteria)
- [ ] sqlmap-прогон охватывает выбранные публичные `GET`-параметры и форму логина безопасным профилем (`--risk=1 --level=1 --batch`, только чтение).
- [ ] Результат по каждому параметру (инъекция есть/нет, тип) зафиксирован в `docs/SECURITY.md`.
- [ ] Доказано, что данные стенда не изменялись (read-only; число заказов/отзывов до/после).
- [ ] При находке — оформлен бриф-дефект с воспроизведением и приоритетом; критичная инъекция не остаётся без записи.
- [ ] `make verify`, `make plan-check`, `make docs-check` — зелёные.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make sqlmap'
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
```

## Ожидаемый результат
- Скрипт `scripts/security/` + цель проверки SQL-инъекций; раздел в `docs/SECURITY.md`: динамическое подтверждение параметризации pgx (или конкретный дефект с брифом).

## Отчёт (заполняется после исполнения)
- **Статус:** DONE 2026-10-08
- **Команды:**
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && sudo -n apt-get install -y -qq sqlmap'` — sqlmap 1.8.4 (добавлен в `make security-tools`).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && SQLMAP_GUARD_SSH=proxsmax make sqlmap'` — PASS (инъекций нет по всем точкам, guard 6/6 → 6/6).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'` — PASS.
- **Результаты:**
  - `scripts/security/sqlmap.sh` + цель `make sqlmap` (вне `verify`; D-056 решение 2): `sqlmap --batch --risk=1 --level=1 --threads=1`, только чтение (без `--dump`/`--file-*`/`--os-*`/`--sql-query`). `install-tools.sh` расширен идемпотентной установкой `sqlmap` (apt). Отчёты — gitignored `tmp/security/sqlmap/` (`reviews-pagination.log`, `products-id-path.log`, `delivery-geocode.log`, `delivery-reverse.log`, `admin-login.log`, `sqlmap-summary.txt`).
  - Точки: `GET /api/reviews?page=&per_page=` и `GET /api/products/{id}` — **полный профиль** (БД: `LIMIT/OFFSET`, `WHERE id=$1`; 147 и 72 запроса), инъекций нет; `GET /api/delivery/geocode?q=`, `GET /api/delivery/reverse?lat=&lon=`, `POST /api/admin/login` — профиль `--smart` (Nominatim/логин ограничены rate limit §8), инъекций нет. Публичные endpoints без параметров (`/api/products`, `/api/settings/public`, `/api/health`) входных точек не имеют.
  - **Read-only:** только GET + `POST /api/admin/login` (неудачный вход `401`, данные не создаются/не меняются); `429` за прогон — 0; guard `orders`/`reviews` 6/6 → 6/6 (`SQLMAP_GUARD_SSH=proxsmax`); отчёты в gitignored `tmp/`.
  - Динамически подтверждён статический аудит **D-051/TASK-264** (pgx-параметризация) — SQL-инъекций не обнаружено.
  - **Побочная находка** (вне SQL-инъекций): app-rate-limit обходится подделкой `X-Forwarded-For` (nginx `$proxy_add_x_forwarded_for` + backend берёт первый элемент XFF) — опасна для защиты от брутфорса `POST /api/admin/login`. Зафиксирована в `docs/SECURITY.md` с рекомендацией; правка prod-кода/nginx — вне границ TASK-293.
- **Известные проблемы:** находок SQL-инъекций нет, бриф-дефект по SQLi не требуется. Профиль `--smart` для rate-limited точек — осознанное ограничение (полный перебор упёрся бы в `429`/брутфорс-запрет); покрытие БД-параметров выполнено полным профилем. Побочная находка XFF требует отдельного фикса (prod-код/`docker/nginx.conf` в этом таске запрещены).
