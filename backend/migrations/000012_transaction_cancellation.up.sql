ALTER TABLE inbound_headers
    ADD COLUMN status              VARCHAR(20)  NOT NULL DEFAULT 'ACTIVE',
    ADD COLUMN cancelled_at        TIMESTAMP,
    ADD COLUMN cancelled_by        UUID,
    ADD COLUMN cancellation_reason TEXT,
    ADD CONSTRAINT inbound_headers_status_check CHECK (status IN ('ACTIVE', 'CANCELLED')),
    ADD CONSTRAINT inbound_headers_cancelled_by_fk FOREIGN KEY (cancelled_by)
        REFERENCES users (user_pk);

ALTER TABLE outbound_headers
    ADD COLUMN status              VARCHAR(20)  NOT NULL DEFAULT 'ACTIVE',
    ADD COLUMN cancelled_at        TIMESTAMP,
    ADD COLUMN cancelled_by        UUID,
    ADD COLUMN cancellation_reason TEXT,
    ADD CONSTRAINT outbound_headers_status_check CHECK (status IN ('ACTIVE', 'CANCELLED')),
    ADD CONSTRAINT outbound_headers_cancelled_by_fk FOREIGN KEY (cancelled_by)
        REFERENCES users (user_pk);

CREATE INDEX idx_inbound_headers_status ON inbound_headers (status);
CREATE INDEX idx_outbound_headers_status ON outbound_headers (status);
