-- Fails if duplicate numbers already exist. Resolve them first: renumbering
-- documents automatically would break their paper trail.
CREATE UNIQUE INDEX idx_inbound_headers_trx_in_no ON inbound_headers (trx_in_no);
CREATE UNIQUE INDEX idx_outbound_headers_trx_out_no ON outbound_headers (trx_out_no);
