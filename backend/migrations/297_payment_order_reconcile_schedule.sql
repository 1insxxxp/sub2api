CREATE TABLE IF NOT EXISTS payment_order_reconcile_schedule (
    order_id BIGINT PRIMARY KEY REFERENCES payment_orders(id) ON DELETE CASCADE,
    last_claimed_at TIMESTAMPTZ NOT NULL,
    next_attempt_at TIMESTAMPTZ NOT NULL,
    lease_until TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_payment_orders_reconcile_unpaid
    ON payment_orders (status, expires_at, id)
    WHERE paid_at IS NULL AND completed_at IS NULL AND refund_at IS NULL
      AND refund_requested_at IS NULL AND refund_amount = 0;

CREATE INDEX IF NOT EXISTS idx_payment_orders_reconcile_paid
    ON payment_orders (paid_at, id)
    WHERE paid_at IS NOT NULL AND completed_at IS NULL
      AND status IN ('PAID', 'RECHARGING', 'FAILED');
