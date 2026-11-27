-- 000001_init.up.sql — initial schema: 11 таблиц + индексы + триггер updated_at.
-- Источник: docs/DATABASE.md §2/§4 (контракт заморожен, TASK-002).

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
    price_byn_vat_minor BIGINT        CHECK (price_byn_vat_minor IS NULL OR price_byn_vat_minor >= 0),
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
