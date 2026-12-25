ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_min_stock_pcs_non_negative,
    DROP COLUMN IF EXISTS min_stock_pcs;
