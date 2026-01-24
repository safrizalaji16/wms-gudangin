CREATE TABLE outbound_details (
    trx_out_d_pk         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trx_out_idf          UUID NOT NULL,
    trx_out_d_product_id UUID NOT NULL,
    trx_out_d_qty_dus    INT NOT NULL DEFAULT 0,
    trx_out_d_qty_pcs    INT NOT NULL DEFAULT 0,
    created_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_outbound_detail_header FOREIGN KEY (trx_out_idf)
        REFERENCES outbound_headers (trx_out_pk)
        ON DELETE CASCADE,

    CONSTRAINT fk_outbound_detail_product FOREIGN KEY (trx_out_d_product_id)
        REFERENCES products (product_pk)
);
