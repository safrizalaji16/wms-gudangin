CREATE TABLE inbound_headers (
    trx_in_pk        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trx_in_no        VARCHAR(100) NOT NULL,
    whs_id           UUID NOT NULL,
    trx_in_date      DATE NOT NULL,
    trx_in_suppl_id  UUID NOT NULL,
    trx_in_notes     VARCHAR(255),
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_inbound_whs FOREIGN KEY (whs_id)
        REFERENCES warehouses (whs_pk),

    CONSTRAINT fk_inbound_supplier FOREIGN KEY (trx_in_suppl_id)
        REFERENCES suppliers (supplier_pk)
);
