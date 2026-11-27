# TASK-012 — Seed: 4 товара, тарифы, settings, admin

- **Статус:** DONE
- **Этап:** 1
- **Зависимости:** TASK-011
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф + `docs/DATABASE.md` §5 (значения seed заморожены).

## Необходимые тесты (§39–40)
- Integration: повторный seed не создаёт дублей (идемпотентность); значения товаров = §11.2; bcrypt-хеш валиден.

## Цель
Команда `backend/cmd/seed` (+ `make seed`): 4 товара (§11.2 — цены как есть, без пересчёта), 3 тарифа-заглушки, набор settings, первоначальный admin из `ADMIN_INITIAL_PASSWORD` (bcrypt cost ≥ 12). Seed идемпотентен, не перезатирает отредактированные админом данные (§38, D-005).

## Контекст (только релевантное!)
- `docs/DATABASE.md` §5.1–5.4 (точные значения), §2.10 (ключи settings).
- §38: seed создаёт товары/тарифы/настройки/admin; без фиктивных заказов и отзывов.
- §22: пароль только из env, bcrypt; §56: никакой конвертации.
- D-009: цена = за м² (в seed — из §11.2).

## Входные данные
- `docs/DATABASE.md`, миграции (TASK-011), `docker-compose.yml`.

## Разрешено изменять (allowed files)
- `backend/cmd/seed/**`, `backend/internal/seed/**` (если вынесено), `backend/go.mod|sum`, `Makefile`, `README.md` (seed), `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/tasks/TASK-012.md`

## Запрещено (forbidden)
- Менять значения товаров/цен; создавать заказы/отзывы; хардкодить пароль; править контракты.

## Критерии готовности (acceptance criteria)
- [ ] `ADMIN_INITIAL_PASSWORD=… make seed` на чистой БД — PASS: `products`=4, `delivery_tariffs`=3, `settings`=8, `admins`=1.
- [ ] Повторный `make seed` — PASS, счётчики не меняются (идемпотентность); изменённая вручную цена товара не перезатирается.
- [ ] `price_byn_minor` = 220000/250000/220000/260000; `pcs_per_m2`/`weight_per_m2` = 121/123, 121/198, 81/130, 81/259; `price_byn_vat_minor` = NULL.
- [ ] `password_hash` — bcrypt ($2a$/$2b$, cost ≥ 12), проверка хеша пароля из env успешна; без env — понятная ошибка.
- [ ] Отчёт заполнен; тестовая БД удалена.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && docker compose up -d postgres && make migrate-up && ADMIN_INITIAL_PASSWORD=TestPassword123 make seed && make seed && docker exec gabbro-postgres-1 psql -U gabbro -d gabbro -c 'SELECT count(*) FROM products; SELECT count(*) FROM delivery_tariffs; SELECT count(*) FROM settings; SELECT count(*) FROM admins; SELECT price_byn_minor FROM products ORDER BY id;' && docker compose down -v"
```

## Ожидаемый результат
- Чистая БД + миграции + seed = рабочее наполнение для каталога (Этап 2).

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `ADMIN_INITIAL_PASSWORD=… make seed` (2×), psql-счётчики/цены/ключи settings/префикс bcrypt, UPDATE цены + повторный seed, `make migrate-down-all` + `up` + seed без пароля/с коротким паролем; `go test ./internal/seed/ -v`; полный цикл на свежем volume
- Результаты: PASS — первый seed: products=4 tariffs=3 settings=8 admins=1; второй: 0/0/0/0 (идемпотентно); цены 220000/250000/220000/260000, `price_byn_vat_minor`=NULL (D-003); settings — 8 замороженных ключей; hash `$2a$12$…` (cost 12); ручная правка цены не перезатирается; без пароля/короткий пароль — понятные ошибки (exit 2), валидный — PASS; unit-тесты bcrypt/валидации (3 теста) зелёные.
- Известные проблемы: нет. Тестовая БД удалена (`down -v`).
