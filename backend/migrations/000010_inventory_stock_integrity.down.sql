DROP INDEX IF EXISTS idx_stock_mutations_created_at;
DROP INDEX IF EXISTS idx_stock_mutations_warehouse_id;
DROP INDEX IF EXISTS idx_stock_mutations_product_id;
DROP INDEX IF EXISTS idx_stocks_warehouse_id;
DROP INDEX IF EXISTS idx_stocks_product_id;

DROP TABLE IF EXISTS stock_mutations;
DROP TABLE IF EXISTS stocks;

ALTER TABLE outbound_details
    DROP CONSTRAINT IF EXISTS outbound_details_total_pcs_non_negative,
    DROP CONSTRAINT IF EXISTS outbound_details_qty_non_negative,
    DROP COLUMN IF EXISTS total_pcs;

ALTER TABLE inbound_details
    DROP CONSTRAINT IF EXISTS inbound_details_total_pcs_non_negative,
    DROP CONSTRAINT IF EXISTS inbound_details_qty_non_negative,
    DROP COLUMN IF EXISTS total_pcs;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_pcs_per_dus_positive,
    DROP COLUMN IF EXISTS pcs_per_dus;
