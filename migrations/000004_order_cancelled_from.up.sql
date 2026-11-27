-- 000004_order_cancelled_from.up.sql — снятие отмены заказа (D-040, TASK-180):
-- запоминаем, из какого статуса заказ был отменён, чтобы админ мог вернуть его
-- на прежнюю стадию (POST /api/admin/orders/{id}/restore, API.md §6.14.1).
-- Обычные переходы §7 не меняются: cancelled остаётся терминальным в DAG,
-- восстановление — отдельное действие. Старые отменённые заказы получают NULL
-- (восстанавливаются в new). Аддитивно к DATABASE.md §2.5.

BEGIN;

ALTER TABLE orders
    ADD COLUMN cancelled_from VARCHAR(20)
        CHECK (cancelled_from IS NULL OR cancelled_from IN ('new', 'confirmed', 'in_progress'));

COMMIT;
