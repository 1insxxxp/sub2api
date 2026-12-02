-- Original wallet credits are registered in the same transaction as the credit.
-- Historical credits are deliberately not backfilled: an unlinked rebate cannot
-- safely be attributed using an amount or timestamp.
CREATE TABLE IF NOT EXISTS balance_recharge_records (
    redeem_code_id BIGINT PRIMARY KEY REFERENCES redeem_codes(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    rebate_state TEXT NOT NULL CHECK (rebate_state IN ('pending', 'resolved', 'unknown')),
    rebate_tier_aware BOOLEAN NULL,
    refunded_amount NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (refunded_amount >= 0 AND refunded_amount <= amount),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_balance_recharge_records_user
    ON balance_recharge_records(user_id, redeem_code_id);
CREATE INDEX IF NOT EXISTS idx_balance_recharge_records_pending
    ON balance_recharge_records(updated_at, redeem_code_id) WHERE rebate_state = 'pending';

ALTER TABLE user_affiliate_ledger
    ADD COLUMN IF NOT EXISTS source_redeem_code_id BIGINT NULL REFERENCES redeem_codes(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_affiliate_ledger_redeem_source
    ON user_affiliate_ledger(source_redeem_code_id) WHERE source_redeem_code_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_affiliate_accrue_redeem_source
    ON user_affiliate_ledger(source_redeem_code_id)
    WHERE action = 'accrue' AND source_redeem_code_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS manual_balance_refunds (
    refund_request_id VARCHAR(128) PRIMARY KEY,
    source_redeem_code_id BIGINT NOT NULL REFERENCES redeem_codes(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    rebate_amount NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (rebate_amount >= 0),
    rebate_status TEXT NOT NULL CHECK (rebate_status IN ('known', 'none', 'unknown')),
    notes TEXT NOT NULL DEFAULT '',
    adjustment_code_id BIGINT NULL REFERENCES redeem_codes(id) ON DELETE SET NULL,
    payment_order_id BIGINT NULL REFERENCES payment_orders(id) ON DELETE SET NULL,
    online_principal_deducted NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (online_principal_deducted >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_manual_balance_refunds_source
    ON manual_balance_refunds(source_redeem_code_id);
CREATE INDEX IF NOT EXISTS idx_manual_balance_refunds_review
    ON manual_balance_refunds(created_at, source_redeem_code_id) WHERE rebate_status = 'unknown';

COMMENT ON TABLE manual_balance_refunds IS '管理员指定原充值记录的余额退款；unknown 返利来源需人工核查，不推测扣款';
COMMENT ON COLUMN user_affiliate_ledger.source_redeem_code_id IS '实际产生返利的原充值记录，或该充值的退款追回来源';
