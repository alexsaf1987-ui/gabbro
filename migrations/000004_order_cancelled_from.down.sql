-- 000004_order_cancelled_from.down.sql — откат снятия отмены заказа (D-040, TASK-180):
-- колонка удаляется; данные о прежней стадии теряются (up/down необратимы по данным).

BEGIN;

ALTER TABLE orders DROP COLUMN cancelled_from;

COMMIT;
