-- Keep worker scheduling separate from the immutable payment audit timestamp.
CREATE TABLE IF NOT EXISTS payment_refund_reconcile_schedule (
    audit_id BIGINT PRIMARY KEY REFERENCES payment_audit_logs(id) ON DELETE CASCADE,
    last_claimed_at TIMESTAMPTZ NOT NULL,
    lease_until TIMESTAMPTZ NOT NULL
);
