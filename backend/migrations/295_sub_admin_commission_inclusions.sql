CREATE TABLE sub_admin_commission_inclusions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    ended_at TIMESTAMPTZ,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    CHECK (ended_at IS NULL OR ended_at >= started_at)
);
CREATE UNIQUE INDEX idx_commission_inclusions_active ON sub_admin_commission_inclusions(user_id)
    WHERE ended_at IS NULL;
CREATE INDEX idx_commission_inclusions_period ON sub_admin_commission_inclusions(user_id, started_at)
    INCLUDE (ended_at);

-- Recorded atomically with settlement. Holds, rate-limit-only and subscription
-- operations do not produce a wallet debit for commission purposes.
ALTER TABLE usage_billing_dedup ADD COLUMN wallet_debit NUMERIC(20,8);
ALTER TABLE usage_billing_dedup_archive ADD COLUMN wallet_debit NUMERIC(20,8);

CREATE VIEW commission_report_usage AS
SELECT p.*, CASE WHEN p.billing_type = 0 AND EXISTS (
    SELECT 1 FROM sub_admin_commission_inclusions i
    WHERE i.user_id = p.user_id AND i.started_at <= p.created_at
      AND (i.ended_at IS NULL OR p.created_at < i.ended_at)
) THEN COALESCE(
    (SELECT d.wallet_debit FROM usage_billing_dedup d
     WHERE d.api_key_id = p.api_key_id AND d.request_id = p.request_id),
    (SELECT d.wallet_debit FROM usage_billing_dedup_archive d
     WHERE d.api_key_id = p.api_key_id AND d.request_id = p.request_id),
    p.funded_cost)
ELSE p.funded_cost END AS commission_cost
FROM commission_funded_usage p;
