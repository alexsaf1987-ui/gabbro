# TASK-002 — Контракты: API.md, DATABASE.md, формат ошибок (§26) — заморозка

- **Статус:** DONE
- **Этап:** 0
- **Зависимости:** TASK-001
- **Владелец:** текущая сессия (см. AGENTS.md)

## Цель
Создать **замороженные** контракты: `docs/DATABASE.md` (полная схема PostgreSQL + seed-значения + правила целостности) и `docs/API.md` (все endpoints, DTO, единый формат ошибок §26, правила расчётов). Все последующие таски работают только с этими контрактами; изменения — только через DECISIONS.md.

## Контекст (только релевантное!)
- §23–24: минимальный список таблиц (admins, products, product_images, orders, order_items, reviews, delivery_tariffs, settings, contact_messages), PK/FK/index/unique/NOT NULL/CHECK, схема products (цитата DDL).
- §25–26: перечень endpoints; единый формат ошибок `{error:{code,message,details}}`.
- §10–19: quantity = ceil(area × pcs_per_m2); weight = area × weight_per_m2; деньги minor units; доставка = база + км × ставка, минимальный подходящий транспорт, перегруз → ошибка; статусы заказа new→confirmed→in_progress→completed|cancelled, отзывы pending/approved/rejected; заказ snapshot-ит цену позиции.
- §21–22: admin CRUD товаров (+изображения), заказы (фильтр/поиск/статус), отзывы (approve/reject/delete), тарифы CRUD, настройки; сессии HttpOnly/Secure/SameSite, все admin API под авторизацией.
- §27, §35: rate limiting, лимиты запросов/upload, MIME; env-переменные (URL внешних API — в .env, бизнес-настройки — в БД).
- Решения: D-003 (BYN minor, цены §11.2), D-004 (серверный расчёт), D-005 (settings/seed-тарифы), D-006 (OSRM/Nominatim); **новые: D-009 — цена за м² и формула позиции; D-010 — сессии в БД (admin_sessions)**.
- Спорное место, фиксируемое D-009: цена из §11.2 — за м² (структура цен подтверждает: 80×80×50 и 100×100×50 = 2200 независимо от формата плитки, зависит от толщины). Стоимость позиции = area_m2 × price_byn_minor.

## Входные данные
- `gabbro_complete_spec_v3.md` (§10–26 — уже прочитан), `docs/DECISIONS.md`, `docs/ARCHITECTURE.md` (TASK-001).

## Разрешено изменять (allowed files)
- `docs/DATABASE.md`, `docs/API.md` (новые)
- `docs/DECISIONS.md` (добавить D-009, D-010)
- `docs/TASKS.md`, `docs/tasks/TASK-002.md`

## Запрещено (forbidden)
- Писать код, миграции, DTO-структуры Go/TS (это таски этапов 1+); менять ТЗ; менять уже замороженные решения D-001…D-008.

## Критерии готовности (acceptance criteria)
- [ ] `DATABASE.md`: DDL всех таблиц (9 из §23 + admin_sessions + review_photos) с PK/FK/UNIQUE/NOT NULL/CHECK, индексами, ON DELETE-политиками, триггером updated_at; seed-значения (4 товара, 3 тарифа, settings-ключи, admin — безопасно); правила миграций/отката.
- [ ] `API.md`: все endpoints §25 + обязательные по §21 (products CRUD, dashboard, images, orders list/detail/status, reviews list/moderate/delete, tariffs CRUD, settings admin, contact-messages) + `POST /api/delivery/quote` + `GET /api/health`; для каждого — auth, request, response, коды ошибок.
- [ ] Формат ошибок §26 заморожен: полный список кодов + HTTP-статусы + примеры `details`.
- [ ] Формулы расчёта (quantity/weight/line/total/delivery/выбор транспорта) и правила округления (half-up) описаны в API.md явно, со ссылкой на D-003/D-004/D-009.
- [ ] Деньги: только целые minor-единицы (`*_minor`), валюта `BYN` явная; `float` отсутствует в контрактах.
- [ ] Оба документа помечены «v1 — заморожено; изменения только через DECISIONS.md».
- [ ] D-009/D-010 внесены в DECISIONS.md; отчёт заполнен.

## Команды проверки
```bash
ls -la docs/API.md docs/DATABASE.md
grep -c "CREATE TABLE" docs/DATABASE.md          # ожидается 11
grep -c "^### " docs/API.md                      # перечень endpoints
grep -n "float\|RUB\|price_rub" docs/API.md docs/DATABASE.md   # не должно быть (кроме пояснения запрета)
grep -n "заморожен" docs/API.md docs/DATABASE.md
```

## Ожидаемый результат
- Этапы 1+ (TASK-010…012, TASK-020…022) реализуются строго по контрактам; расхождения запрещены без записи в DECISIONS.md.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `ls docs/API.md docs/DATABASE.md`; `grep -c "CREATE TABLE" docs/DATABASE.md`; `grep -cE '^### [0-9]' docs/API.md`; `grep -n "float|RUB|price_rub"`; `grep -c "заморожен"`; `grep -n "^## D-" docs/DECISIONS.md`
- Результаты: PASS — DATABASE.md: 11 таблиц (9 §23 + admin_sessions + review_photos), полный DDL/CHECK/FK/индексы/триггеры, seed §11.2; API.md: 33 endpoint-секции, формат ошибок §26 (11 кодов + HTTP), замороженные формулы (D-009) и лимиты; `float`/RUB — только в запретах; заморозка отмечена в обоих файлах; D-009/D-010 внесены.
- Известные проблемы: нет. TASK-010+ работают только по этим контрактам.
