CREATE TABLE products (
    product_pk       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_name     VARCHAR(255) NOT NULL,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
