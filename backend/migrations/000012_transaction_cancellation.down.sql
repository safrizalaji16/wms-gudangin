DROP INDEX IF EXISTS idx_outbound_headers_status;
DROP INDEX IF EXISTS idx_inbound_headers_status;

ALTER TABLE outbound_headers
    DROP CONSTRAINT IF EXISTS outbound_headers_cancelled_by_fk,
    DROP CONSTRAINT IF EXISTS outbound_headers_status_check,
    DROP COLUMN IF EXISTS cancellation_reason,
    DROP COLUMN IF EXISTS cancelled_by,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS status;

ALTER TABLE inbound_headers
    DROP CONSTRAINT IF EXISTS inbound_headers_cancelled_by_fk,
    DROP CONSTRAINT IF EXISTS inbound_headers_status_check,
    DROP COLUMN IF EXISTS cancellation_reason,
    DROP COLUMN IF EXISTS cancelled_by,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS status;
