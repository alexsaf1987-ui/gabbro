-- 000001_init.down.sql — откат initial schema (обратный порядок, §37).

BEGIN;

DROP TRIGGER IF EXISTS trg_settings_updated_at         ON settings;
DROP TRIGGER IF EXISTS trg_delivery_tariffs_updated_at ON delivery_tariffs;
DROP TRIGGER IF EXISTS trg_reviews_updated_at          ON reviews;
DROP TRIGGER IF EXISTS trg_orders_updated_at           ON orders;
DROP TRIGGER IF EXISTS trg_products_updated_at         ON products;
DROP TRIGGER IF EXISTS trg_admins_updated_at           ON admins;

DROP TABLE IF EXISTS contact_messages CASCADE;
DROP TABLE IF EXISTS settings         CASCADE;
DROP TABLE IF EXISTS delivery_tariffs CASCADE;
DROP TABLE IF EXISTS review_photos    CASCADE;
DROP TABLE IF EXISTS reviews          CASCADE;
DROP TABLE IF EXISTS order_items      CASCADE;
DROP TABLE IF EXISTS orders           CASCADE;
DROP TABLE IF EXISTS product_images   CASCADE;
DROP TABLE IF EXISTS products         CASCADE;
DROP TABLE IF EXISTS admin_sessions   CASCADE;
DROP TABLE IF EXISTS admins           CASCADE;

DROP FUNCTION IF EXISTS set_updated_at();

COMMIT;
