CREATE TABLE inbound_details (
    trx_in_d_pk         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trx_in_idf          UUID NOT NULL,
    trx_in_d_product_id UUID NOT NULL,
    trx_in_d_qty_dus    INT NOT NULL DEFAULT 0,
    trx_in_d_qty_pcs    INT NOT NULL DEFAULT 0,
    created_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_inbound_detail_header FOREIGN KEY (trx_in_idf)
        REFERENCES inbound_headers (trx_in_pk)
        ON DELETE CASCADE,

    CONSTRAINT fk_inbound_detail_product FOREIGN KEY (trx_in_d_product_id)
        REFERENCES products (product_pk)
);
