ALTER TABLE products
    ADD COLUMN pcs_per_dus INT NOT NULL DEFAULT 1,
    ADD CONSTRAINT products_pcs_per_dus_positive CHECK (pcs_per_dus > 0);

ALTER TABLE inbound_details
    ADD COLUMN total_pcs INT NOT NULL DEFAULT 0,
    ADD CONSTRAINT inbound_details_qty_non_negative CHECK (trx_in_d_qty_dus >= 0 AND trx_in_d_qty_pcs >= 0),
    ADD CONSTRAINT inbound_details_total_pcs_non_negative CHECK (total_pcs >= 0);

ALTER TABLE outbound_details
    ADD COLUMN total_pcs INT NOT NULL DEFAULT 0,
    ADD CONSTRAINT outbound_details_qty_non_negative CHECK (trx_out_d_qty_dus >= 0 AND trx_out_d_qty_pcs >= 0),
    ADD CONSTRAINT outbound_details_total_pcs_non_negative CHECK (total_pcs >= 0);

CREATE TABLE stocks (
    product_id   UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    total_pcs    INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stocks_pk PRIMARY KEY (product_id, warehouse_id),
    CONSTRAINT stocks_product_fk FOREIGN KEY (product_id)
        REFERENCES products (product_pk),
    CONSTRAINT stocks_warehouse_fk FOREIGN KEY (warehouse_id)
        REFERENCES warehouses (whs_pk),
    CONSTRAINT stocks_total_pcs_non_negative CHECK (total_pcs >= 0)
);

CREATE TABLE stock_mutations (
    mutation_pk       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mutation_source   VARCHAR(50) NOT NULL,
    reference_id      UUID NOT NULL,
    reference_no      VARCHAR(100) NOT NULL,
    warehouse_id      UUID NOT NULL,
    product_id        UUID NOT NULL,
    qty_pcs           INT NOT NULL,
    balance_after_pcs INT NOT NULL,
    created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT stock_mutations_warehouse_fk FOREIGN KEY (warehouse_id)
        REFERENCES warehouses (whs_pk),
    CONSTRAINT stock_mutations_product_fk FOREIGN KEY (product_id)
        REFERENCES products (product_pk)
);

CREATE INDEX idx_stocks_product_id ON stocks (product_id);
CREATE INDEX idx_stocks_warehouse_id ON stocks (warehouse_id);
CREATE INDEX idx_stock_mutations_product_id ON stock_mutations (product_id);
CREATE INDEX idx_stock_mutations_warehouse_id ON stock_mutations (warehouse_id);
CREATE INDEX idx_stock_mutations_created_at ON stock_mutations (created_at);
