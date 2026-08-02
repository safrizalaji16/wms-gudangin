CREATE INDEX IF NOT EXISTS idx_stock_mutations_product_warehouse_created_at
    ON stock_mutations (product_id, warehouse_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_stock_mutations_warehouse_created_at
    ON stock_mutations (warehouse_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at
    ON audit_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_created_at
    ON audit_logs (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_stock_adjustments_warehouse_created_at
    ON stock_adjustments (warehouse_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_stock_opnames_warehouse_created_at
    ON stock_opnames (warehouse_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_inbound_headers_created_at
    ON inbound_headers (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_inbound_headers_status_created_at
    ON inbound_headers (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_outbound_headers_created_at
    ON outbound_headers (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_outbound_headers_status_created_at
    ON outbound_headers (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_inbound_details_header_id
    ON inbound_details (trx_in_idf);

CREATE INDEX IF NOT EXISTS idx_outbound_details_header_id
    ON outbound_details (trx_out_idf);
