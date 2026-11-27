-- 000002_orders_delivery_method.down.sql — откат способа получения (D-030, TASK-114).

BEGIN;

ALTER TABLE orders DROP COLUMN delivery_method;

COMMIT;
