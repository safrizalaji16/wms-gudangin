CREATE INDEX idx_inbound_headers_trx_in_date ON inbound_headers (trx_in_date DESC);
CREATE INDEX idx_outbound_headers_trx_out_date ON outbound_headers (trx_out_date DESC);
