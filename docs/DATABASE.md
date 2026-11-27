# DATABASE.md — схема PostgreSQL (контракт v1, ЗАМОРОЖЕН)

> **Статус: v1 — заморожено (2026-09-14, TASK-002).**
> Изменения схемы после заморозки — **только** через решение в `docs/DECISIONS.md`, затем правка этого файла и новая миграция.
> Источник: §23–24 ТЗ; решения D-003 (BYN minor), D-005 (seed-настройки), D-009 (цена за м²), D-010 (сессии в БД).

## 1. Общие правила

- СУБД: PostgreSQL 17 (dev/prod — контейнер, D-001/D-002).
- Деньги: `*_minor BIGINT` — целые копейки BYN. Валюта проекта — только BYN (`currency = 'BYN'`). `float` запрещён (§3, §56).
- Площадь: `NUMERIC(12,3)` м²; вес: `NUMERIC(12,3)` кг; расстояние: `NUMERIC(10,2)` км.
- Все `TIMESTAMPTZ` в UTC; `updated_at` обновляется триггером (см. §3).
- Изменения схемы — только миграции (§37): `golang-migrate`, файлы `migrations/NNNNNN_name.up.sql|down.sql` (forward + rollback). Ручное создание таблиц запрещено.
- Seed — отдельная идемпотентная команда (`make seed`, §38), не миграция.
- Все запросы — параметризованные (§27).

## 2. Таблицы (11)

Минимальный список §23 (9) + `admin_sessions` (D-010) + `review_photos` (фотографии отзывов, §19).

### 2.1. admins — администраторы (§22)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| username | VARCHAR(64) | NOT NULL, UNIQUE, CHECK `^[a-zA-Z0-9_.-]{3,64}$` |
| password_hash | VARCHAR(255) | NOT NULL (bcrypt, cost ≥ 12; пароль в открытом виде запрещён) |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

### 2.2. admin_sessions — серверные сессии админа (D-010)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | CHAR(64) | PK — SHA-256 (hex) от случайного токена; сам токен хранится только в cookie |
| admin_id | BIGINT | NOT NULL, FK → admins(id) ON DELETE CASCADE |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| expires_at | TIMESTAMPTZ | NOT NULL (TTL 12 ч; истёкшие удаляются) |
| last_seen_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индексы: `idx_admin_sessions_expires (expires_at)`, `idx_admin_sessions_admin (admin_id)`.

### 2.3. products — товары (§24, D-009)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(200) | NOT NULL |
| size_mm | VARCHAR(50) | NOT NULL (seed-формат: `80x80x50`) |
| pcs_per_m2 | INTEGER | NOT NULL, CHECK > 0 |
| weight_per_m2 | NUMERIC(12,3) | NOT NULL, CHECK > 0 |
| price_byn_minor | BIGINT | NOT NULL, CHECK ≥ 0 — **цена без НДС за 1 м²** (ввод в админке, D-039) |
| description | TEXT | NULL |
| is_active | BOOLEAN | NOT NULL DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индекс: `idx_products_active (is_active)`.

Цена покупателя с НДС **вычисляется и не хранится** (D-039): `price_byn_vat_minor = round_half_up(price_byn_minor × (100 + vat_rate_percent) / 100)`;
колонка `price_byn_vat_minor` удалена миграцией `000003` (историческая схема `000001` сохраняла её как nullable).

### 2.4. product_images — изображения товаров (§21, §32)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| product_id | BIGINT | NOT NULL, FK → products(id) ON DELETE CASCADE |
| file_path | VARCHAR(300) | NOT NULL, UNIQUE (относительный путь: `products/<uuid>.<ext>`) |
| mime_type | VARCHAR(100) | NOT NULL, CHECK IN ('image/jpeg','image/png','image/webp') |
| size_bytes | INTEGER | NOT NULL, CHECK BETWEEN 1 AND 10485760 (10 MiB) |
| alt_text | VARCHAR(200) | NULL |
| sort_order | INTEGER | NOT NULL DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индекс: `idx_product_images_product (product_id, sort_order, id)`.

### 2.5. orders — заказы (§16–17)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| order_number | VARCHAR(32) | NOT NULL, UNIQUE, CHECK `^GBR-[0-9]{8}-[A-Z0-9]{6}$` |
| customer_name | VARCHAR(100) | NOT NULL |
| phone | VARCHAR(20) | NOT NULL, CHECK `char_length(phone) BETWEEN 7 AND 20` |
| email | VARCHAR(254) | NOT NULL, CHECK `position('@' in email) > 1` |
| address | VARCHAR(500) | NOT NULL |
| delivery_lat | NUMERIC(9,6) | NOT NULL, CHECK BETWEEN -90 AND 90 |
| delivery_lon | NUMERIC(9,6) | NOT NULL, CHECK BETWEEN -180 AND 180 |
| distance_km | NUMERIC(10,2) | NOT NULL, CHECK ≥ 0 (от OSRM, снапшот) |
| total_weight_kg | NUMERIC(12,3) | NOT NULL, CHECK ≥ 0 |
| products_total_minor | BIGINT | NOT NULL, CHECK ≥ 0 |
| delivery_total_minor | BIGINT | NOT NULL, CHECK ≥ 0 |
| total_minor | BIGINT | NOT NULL, CHECK ≥ 0 (= товары + доставка) |
| currency | CHAR(3) | NOT NULL DEFAULT 'BYN', CHECK = 'BYN' |
| comment | TEXT | NULL |
| status | VARCHAR(20) | NOT NULL DEFAULT 'new', CHECK IN ('new','confirmed','in_progress','completed','cancelled') |
| delivery_method | VARCHAR(20) | NOT NULL DEFAULT 'delivery', CHECK IN ('delivery','pickup') — миграция `000002`, D-030 |
| cancelled_from | VARCHAR(20) | NULL, CHECK IN ('new','confirmed','in_progress') — прежняя стадия отменённого заказа, миграция `000004`, D-040 |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Способ получения (D-030): `delivery` — доставка (прежнее поведение), `pickup` — самовывоз со склада; nullable-схема не вводится: для `pickup` `address = 'Самовывоз: <адрес склада>'`, `delivery_lat/lon` — координаты склада, `distance_km = 0`, `delivery_total_minor = 0`, `total_minor = products_total_minor`.

Индексы: `idx_orders_status_created (status, created_at DESC)`, `idx_orders_created (created_at DESC)`, `idx_orders_phone (phone)`.

Переходы статусов (валидируются в domain, API.md §7): `new→{confirmed,cancelled}`, `confirmed→{in_progress,cancelled}`, `in_progress→{completed,cancelled}`, `completed→{}`, `cancelled→{}`. Отмена заполняет `cancelled_from` прежним статусом; восстановление (API.md §6.14.1, D-040) возвращает `cancelled → cancelled_from` (при NULL — `new`) в течение 30 дней от `updated_at` и очищает колонку.

### 2.6. order_items — состав заказа (снапшот цен, §17)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| order_id | BIGINT | NOT NULL, FK → orders(id) ON DELETE CASCADE |
| product_id | BIGINT | NOT NULL, FK → products(id) ON DELETE RESTRICT |
| product_name | VARCHAR(200) | NOT NULL — снапшот на момент заказа |
| size_mm | VARCHAR(50) | NOT NULL — снапшот |
| pcs_per_m2 | INTEGER | NOT NULL, CHECK > 0 — снапшот |
| weight_per_m2 | NUMERIC(12,3) | NOT NULL, CHECK > 0 — снапшот |
| area_m2 | NUMERIC(12,3) | NOT NULL, CHECK > 0 |
| quantity | INTEGER | NOT NULL, CHECK > 0 — штук, `ceil(area × pcs_per_m2)` |
| unit_price_minor | BIGINT | NOT NULL, CHECK ≥ 0 — цена за м² **с НДС** на момент заказа (снапшот, D-039) |
| line_total_minor | BIGINT | NOT NULL, CHECK ≥ 0 |
| weight_kg | NUMERIC(12,3) | NOT NULL, CHECK ≥ 0 |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индексы: `idx_order_items_order (order_id)`, `idx_order_items_product (product_id)`.
Изменение цены товара после оформления не меняет старые заказы (снапшот).

### 2.7. reviews — отзывы (§19)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL |
| phone | VARCHAR(20) | NOT NULL, CHECK `char_length BETWEEN 7 AND 20` |
| rating | SMALLINT | NOT NULL, CHECK BETWEEN 1 AND 5 |
| text | TEXT | NOT NULL, CHECK `char_length(text) BETWEEN 10 AND 2000` |
| status | VARCHAR(20) | NOT NULL DEFAULT 'pending', CHECK IN ('pending','approved','rejected') |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| moderated_at | TIMESTAMPTZ | NULL |

Индекс: `idx_reviews_status_created (status, created_at DESC)`.

### 2.8. review_photos — фотографии отзывов (§19, §32)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| review_id | BIGINT | NOT NULL, FK → reviews(id) ON DELETE CASCADE |
| file_path | VARCHAR(300) | NOT NULL, UNIQUE (относительный путь: `reviews/<uuid>.<ext>`) |
| mime_type | VARCHAR(100) | NOT NULL, CHECK IN ('image/jpeg','image/png','image/webp') |
| size_bytes | INTEGER | NOT NULL, CHECK BETWEEN 1 AND 5242880 (5 MiB) |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индекс: `idx_review_photos_review (review_id)`.

### 2.9. delivery_tariffs — тарифы доставки (§14, D-005)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL |
| max_weight_kg | NUMERIC(10,1) | NOT NULL, CHECK > 0 |
| base_rate_minor | BIGINT | NOT NULL, CHECK ≥ 0 |
| per_km_rate_minor | BIGINT | NOT NULL, CHECK ≥ 0 |
| is_active | BOOLEAN | NOT NULL DEFAULT TRUE |
| sort_order | INTEGER | NOT NULL DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индекс: `idx_delivery_tariffs_active (is_active, max_weight_kg)`.

### 2.10. settings — бизнес-настройки (key-value, §21, D-005)

| Колонка | Тип | Ограничения |
|---|---|---|
| key | VARCHAR(100) | PK, CHECK `^[a-z][a-z0-9_]*$` |
| value | JSONB | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

**Замороженный набор ключей** (значения — seed-заглушки, заменяются в админке, §44):

| key | Тип JSON | Seed |
|---|---|---|
| company_name | string | `"Габбро-диабаз"` |
| contact_phone | string | `"+375 (00) 000-00-00"` |
| contact_email | string | `"info@example.by"` |
| contact_address | string | `"г. Борисов, ул. Примерная, 1"` |
| messengers | array of `{type,url}` | `[]` |
| warehouse_lat | number | `54.2279` |
| warehouse_lon | number | `28.5050` |
| warehouse_address | string | `"г. Борисов (координаты — центр города, заглушка)"` |
| vat_rate_percent | number (целое) | `10` — ставка НДС 0…100 (D-039) |

Инфраструктурные URL (OSRM/Nominatim/SMTP) — **в `.env`**, не в БД (D-006).

### 2.11. contact_messages — сообщения формы обратной связи (§5.1, §20)

| Колонка | Тип | Ограничения |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL |
| phone | VARCHAR(20) | NOT NULL, CHECK `char_length BETWEEN 7 AND 20` |
| email | VARCHAR(254) | NULL, CHECK IS NULL OR `position('@' in email) > 1` |
| message | TEXT | NOT NULL, CHECK `char_length(message) BETWEEN 10 AND 5000` |
| created_at | TIMESTAMPTZ | NOT NULL DEFAULT NOW() |

Индекс: `idx_contact_messages_created (created_at DESC)`.

## 3. Триггер updated_at

```sql
CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Для каждой таблицы с updated_at:
-- admins, products, orders, reviews, delivery_tariffs, settings
CREATE TRIGGER trg_<table>_updated_at BEFORE UPDATE ON <table>
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

## 4. Полный DDL (миграция `000001_init`)

```sql
BEGIN;

CREATE TABLE admins (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL UNIQUE
                  CHECK (username ~ '^[a-zA-Z0-9_.-]{3,64}$'),
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE admin_sessions (
    id           CHAR(64)    PRIMARY KEY,
    admin_id     BIGINT      NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_admin_sessions_expires ON admin_sessions (expires_at);
CREATE INDEX idx_admin_sessions_admin   ON admin_sessions (admin_id);

CREATE TABLE products (
    id                  BIGSERIAL PRIMARY KEY,
    name                VARCHAR(200)  NOT NULL,
    size_mm             VARCHAR(50)   NOT NULL,
    pcs_per_m2          INTEGER       NOT NULL CHECK (pcs_per_m2 > 0),
    weight_per_m2       NUMERIC(12,3) NOT NULL CHECK (weight_per_m2 > 0),
    price_byn_minor     BIGINT        NOT NULL CHECK (price_byn_minor >= 0),
    -- price_byn_vat_minor удалена миграцией 000003 (D-039): цена с НДС вычисляется, не хранится
    description         TEXT,
    is_active           BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_products_active ON products (is_active);

CREATE TABLE product_images (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT       NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    file_path  VARCHAR(300) NOT NULL UNIQUE,
    mime_type  VARCHAR(100) NOT NULL CHECK (mime_type IN ('image/jpeg','image/png','image/webp')),
    size_bytes INTEGER      NOT NULL CHECK (size_bytes BETWEEN 1 AND 10485760),
    alt_text   VARCHAR(200),
    sort_order INTEGER      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_product_images_product ON product_images (product_id, sort_order, id);

CREATE TABLE orders (
    id                   BIGSERIAL PRIMARY KEY,
    order_number         VARCHAR(32)   NOT NULL UNIQUE
                         CHECK (order_number ~ '^GBR-[0-9]{8}-[A-Z0-9]{6}$'),
    customer_name        VARCHAR(100)  NOT NULL,
    phone                VARCHAR(20)   NOT NULL CHECK (char_length(phone) BETWEEN 7 AND 20),
    email                VARCHAR(254)  NOT NULL CHECK (position('@' in email) > 1),
    address              VARCHAR(500)  NOT NULL,
    delivery_lat         NUMERIC(9,6)  NOT NULL CHECK (delivery_lat BETWEEN -90 AND 90),
    delivery_lon         NUMERIC(9,6)  NOT NULL CHECK (delivery_lon BETWEEN -180 AND 180),
    distance_km          NUMERIC(10,2) NOT NULL CHECK (distance_km >= 0),
    total_weight_kg      NUMERIC(12,3) NOT NULL CHECK (total_weight_kg >= 0),
    products_total_minor BIGINT        NOT NULL CHECK (products_total_minor >= 0),
    delivery_total_minor BIGINT        NOT NULL CHECK (delivery_total_minor >= 0),
    total_minor          BIGINT        NOT NULL CHECK (total_minor >= 0),
    currency             CHAR(3)       NOT NULL DEFAULT 'BYN' CHECK (currency = 'BYN'),
    comment              TEXT,
    status               VARCHAR(20)   NOT NULL DEFAULT 'new'
                         CHECK (status IN ('new','confirmed','in_progress','completed','cancelled')),
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_orders_status_created ON orders (status, created_at DESC);
CREATE INDEX idx_orders_created        ON orders (created_at DESC);
CREATE INDEX idx_orders_phone          ON orders (phone);

CREATE TABLE order_items (
    id               BIGSERIAL PRIMARY KEY,
    order_id         BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id       BIGINT        NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    product_name     VARCHAR(200)  NOT NULL,
    size_mm          VARCHAR(50)   NOT NULL,
    pcs_per_m2       INTEGER       NOT NULL CHECK (pcs_per_m2 > 0),
    weight_per_m2    NUMERIC(12,3) NOT NULL CHECK (weight_per_m2 > 0),
    area_m2          NUMERIC(12,3) NOT NULL CHECK (area_m2 > 0),
    quantity         INTEGER       NOT NULL CHECK (quantity > 0),
    unit_price_minor BIGINT        NOT NULL CHECK (unit_price_minor >= 0),
    line_total_minor BIGINT        NOT NULL CHECK (line_total_minor >= 0),
    weight_kg        NUMERIC(12,3) NOT NULL CHECK (weight_kg >= 0),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_order_items_order   ON order_items (order_id);
CREATE INDEX idx_order_items_product ON order_items (product_id);

CREATE TABLE reviews (
    id           BIGSERIAL PRIMARY KEY,
    name         VARCHAR(100) NOT NULL,
    phone        VARCHAR(20)  NOT NULL CHECK (char_length(phone) BETWEEN 7 AND 20),
    rating       SMALLINT     NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text         TEXT         NOT NULL CHECK (char_length(text) BETWEEN 10 AND 2000),
    status       VARCHAR(20)  NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','approved','rejected')),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    moderated_at TIMESTAMPTZ
);
CREATE INDEX idx_reviews_status_created ON reviews (status, created_at DESC);

CREATE TABLE review_photos (
    id         BIGSERIAL PRIMARY KEY,
    review_id  BIGINT       NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    file_path  VARCHAR(300) NOT NULL UNIQUE,
    mime_type  VARCHAR(100) NOT NULL CHECK (mime_type IN ('image/jpeg','image/png','image/webp')),
    size_bytes INTEGER      NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_review_photos_review ON review_photos (review_id);

CREATE TABLE delivery_tariffs (
    id                BIGSERIAL PRIMARY KEY,
    name              VARCHAR(100)  NOT NULL,
    max_weight_kg     NUMERIC(10,1) NOT NULL CHECK (max_weight_kg > 0),
    base_rate_minor   BIGINT        NOT NULL CHECK (base_rate_minor >= 0),
    per_km_rate_minor BIGINT        NOT NULL CHECK (per_km_rate_minor >= 0),
    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,
    sort_order        INTEGER       NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_delivery_tariffs_active ON delivery_tariffs (is_active, max_weight_kg);

CREATE TABLE settings (
    key        VARCHAR(100) PRIMARY KEY CHECK (key ~ '^[a-z][a-z0-9_]*$'),
    value      JSONB        NOT NULL,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE contact_messages (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    phone      VARCHAR(20)  NOT NULL CHECK (char_length(phone) BETWEEN 7 AND 20),
    email      VARCHAR(254) CHECK (email IS NULL OR position('@' in email) > 1),
    message    TEXT         NOT NULL CHECK (char_length(message) BETWEEN 10 AND 5000),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_contact_messages_created ON contact_messages (created_at DESC);

CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_admins_updated_at            BEFORE UPDATE ON admins            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_products_updated_at          BEFORE UPDATE ON products          FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_orders_updated_at            BEFORE UPDATE ON orders            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_reviews_updated_at           BEFORE UPDATE ON reviews           FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_delivery_tariffs_updated_at  BEFORE UPDATE ON delivery_tariffs  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_settings_updated_at          BEFORE UPDATE ON settings          FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMIT;
```

## 5. Seed (`make seed`, идемпотентный, §38)

Идемпотентность: upsert по естественному ключу (`products.name` + `size_mm`, `delivery_tariffs.name`, `settings.key`; админ — по `username`, при существовании пропуск). Повторный запуск не создаёт дублей и не меняет уже отредактированные админом значения товаров/тарифов/настроек (только отсутствующие строки).

### 5.1. Товары (цены §11.2 — цена за 1 м² **без НДС**, без пересчёта, D-039/§56)

| # | name | size_mm | pcs_per_m2 | weight_per_m2 | price_byn_minor |
|---|---|---|---|---|---|---|
| 1 | Плитка габбро-диабаз 80×80×50 мм | `80x80x50` | 121 | 123.000 | 220000 (2200 BYN) |
| 2 | Плитка габбро-диабаз 80×80×80 мм | `80x80x80` | 121 | 198.000 | 250000 (2500 BYN) |
| 3 | Плитка габбро-диабаз 100×100×50 мм | `100x100x50` | 81 | 130.000 | 220000 (2200 BYN) |
| 4 | Плитка габбро-диабаз 100×100×100 мм | `100x100x100` | 81 | 259.000 | 260000 (2600 BYN) |

Цена на сайте = цена с НДС: при `vat_rate_percent = 10` — 2420/2750/2420/2860 BYN (D-039).

`description` — краткий seed-текст (заменяется в админке): «Плитка из габбро-диабаза, размер <size_mm>. Цена указана за 1 м².»
`is_active = TRUE`. Эти же данные используются в автотестах (§9).

### 5.2. Тарифы доставки (seed-заглушки, редактируются в админке — D-005)

| # | name | max_weight_kg | base_rate_minor | per_km_rate_minor | sort_order |
|---|---|---|---|---|---|
| 1 | До 1.5 т | 1500.0 | 5000 (50 BYN) | 100 (1.00 BYN/км) | 10 |
| 2 | До 5 т | 5000.0 | 10000 (100 BYN) | 150 (1.50 BYN/км) | 20 |
| 3 | До 20 т | 20000.0 | 20000 (200 BYN) | 250 (2.50 BYN/км) | 30 |

### 5.3. Настройки
См. замороженный набор ключей в §2.10 (все значения — заменяемые заглушки, D-005/§44).

### 5.4. Администратор (§22)
- `username = 'admin'`; `password_hash = bcrypt(ADMIN_INITIAL_PASSWORD, cost 12)`.
- Пароль берётся **только** из env; в git не попадает. Если переменная не задана при первом seed — команда завершается с понятной ошибкой. Если админ с таким username уже есть — пропуск (идемпотентность).

## 6. Миграции и откат (§37)

- Инструмент: `golang-migrate`; каталог `migrations/`; имена `NNNNNN_<snake_name>.up.sql` / `.down.sql`.
- `make migrate-up` / `make migrate-down` / `make migrate-version`; в Docker — запуск перед стартом backend.
- Rollback обязателен для каждой миграции (`DROP TABLE ... CASCADE / DROP FUNCTION`); данные не удаляются необратимо без явного решения.
- Прод: миграции только вперёд; перед деплоем — `pg_dump` (бэкап, README §43).
- История: `000001_init` (базовая схема), `000002_orders_delivery_method` (D-030), `000003_drop_products_vat` (удаляет `products.price_byn_vat_minor`, D-039; down восстанавливает nullable-колонку без старых значений), `000004_order_cancelled_from` (добавляет `orders.cancelled_from`, D-040; down удаляет колонку — данные о прежней стадии теряются).

## 7. Инварианты целостности (§40)

- Отрицательные площадь/цена/вес/расстояние невозможны (CHECK).
- `rating` вне 1–5 невозможен (CHECK).
- Несуществующий товар не может попасть в `order_items` (FK).
- Неактивный товар не может быть заказан — проверка usecase-слоя при создании заказа (не схема).
- Удаление товара, попавшего в заказы, запрещено (ON DELETE RESTRICT → API 409); товар деактивируется (`is_active=false`).
- Позиция заказа хранит снапшот цены/характеристик (цена — **с НДС**, D-039); изменение `products`/ставки не влияет на старые заказы.
- `orders.cancelled_from` заполнен только у отменённых заказов (NULL — «не отменён»/старый заказ); `completed` и `cancelled` не могут быть целью восстановления (CHECK, D-040).
- `currency` заказа всегда `'BYN'`.
