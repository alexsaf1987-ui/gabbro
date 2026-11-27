-- 000003_drop_products_vat.up.sql — НДС: цена с НДС вычисляется, не хранится (D-039, TASK-170).
-- price_byn_minor — цена без НДС (ввод в админке); price_byn_vat_minor = round_half_up(net × (100 + vat_rate_percent) / 100)
-- по ставке настройки settings.vat_rate_percent. Ручная колонка удаляется (DATABASE.md §2.3).

BEGIN;

ALTER TABLE products DROP COLUMN price_byn_vat_minor;

COMMIT;
