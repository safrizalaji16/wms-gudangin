CREATE TABLE outbound_headers (
    trx_out_pk        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trx_out_no        VARCHAR(100) NOT NULL,
    whs_id            UUID NOT NULL,
    trx_out_date      DATE NOT NULL,
    trx_out_suppl_id  UUID NOT NULL,
    trx_out_notes     VARCHAR(255),
    created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_outbound_whs FOREIGN KEY (whs_id)
        REFERENCES warehouses (whs_pk),

    CONSTRAINT fk_outbound_customer FOREIGN KEY (trx_out_suppl_id)
        REFERENCES customers (customer_pk)
);
