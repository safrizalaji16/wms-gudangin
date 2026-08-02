ALTER TABLE products
    ADD COLUMN sku VARCHAR(100);

UPDATE products
SET sku = 'SKU-' || product_pk::text
WHERE sku IS NULL OR btrim(sku) = '';

ALTER TABLE products
    ALTER COLUMN sku SET NOT NULL,
    ADD CONSTRAINT products_sku_not_empty CHECK (btrim(sku) <> '');

CREATE UNIQUE INDEX idx_products_sku ON products (sku);
