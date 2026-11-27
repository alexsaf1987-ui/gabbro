-- 000002_orders_delivery_method.up.sql — способ получения заказа (D-030, TASK-114):
-- delivery (по умолчанию, прежнее поведение) или pickup (самовывоз со склада).
-- Аддитивно к DATABASE.md §2.5; nullable-схему не вводим: для pickup адрес/координаты
-- заполняются адресом склада, distance_km = 0 (см. D-030).

BEGIN;

ALTER TABLE orders
    ADD COLUMN delivery_method VARCHAR(20) NOT NULL DEFAULT 'delivery'
        CHECK (delivery_method IN ('delivery', 'pickup'));

COMMIT;
