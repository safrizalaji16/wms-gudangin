DROP INDEX IF EXISTS idx_products_sku;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_sku_not_empty,
    DROP COLUMN IF EXISTS sku;
