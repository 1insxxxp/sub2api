-- Verified EasyPay receipts are acknowledged only after durable storage.
-- Keep normalized identifiers and amounts, never signatures or gateway keys.
CREATE TABLE IF NOT EXISTS payment_notification_inbox (
    order_id BIGINT NOT NULL REFERENCES payment_orders(id) ON DELETE CASCADE,
    trade_no VARCHAR(128) NOT NULL,
    notification TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    lease_until TIMESTAMPTZ,
    lease_token TEXT NOT NULL DEFAULT '',
    last_error VARCHAR(100) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (order_id, trade_no)
);

CREATE INDEX IF NOT EXISTS idx_payment_notification_inbox_ready
    ON payment_notification_inbox (next_attempt_at, order_id);
