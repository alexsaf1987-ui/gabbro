-- 000003_drop_products_vat.down.sql — откат удаления колонки (D-039, TASK-170).
-- Восстанавливается только схема (nullable BIGINT, CHECK ≥ 0): данные ручной цены
-- с НДС потеряны при up и не восстанавливаются (значение производное, D-039).

BEGIN;

ALTER TABLE products
    ADD COLUMN price_byn_vat_minor BIGINT
        CHECK (price_byn_vat_minor IS NULL OR price_byn_vat_minor >= 0);

COMMIT;
