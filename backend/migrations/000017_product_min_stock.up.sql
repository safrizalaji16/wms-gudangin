-- 0 means no low-stock threshold.
ALTER TABLE products
    ADD COLUMN min_stock_pcs INT NOT NULL DEFAULT 0,
    ADD CONSTRAINT products_min_stock_pcs_non_negative CHECK (min_stock_pcs >= 0);
