CREATE TABLE suppliers (
    supplier_pk      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    supplier_name    VARCHAR(255) NOT NULL,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
