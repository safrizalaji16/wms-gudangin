CREATE TABLE customers (
    customer_pk      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_name    VARCHAR(255) NOT NULL,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
