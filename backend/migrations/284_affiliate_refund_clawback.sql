-- Preserve the original accrual while recording how much was recovered before thaw.
ALTER TABLE user_affiliate_ledger
    ADD COLUMN IF NOT EXISTS refunded_frozen_quota DECIMAL(20,8) NOT NULL DEFAULT 0;

COMMENT ON COLUMN user_affiliate_ledger.refunded_frozen_quota IS '原返利尚未解冻时已追回的金额';

-- Current refund flow allows one successful refund per order. This guards retries
-- and concurrent finalization independently of application-level checks.
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_affiliate_refund_clawback_order
    ON user_affiliate_ledger (source_order_id)
    WHERE action = 'refund_clawback' AND source_order_id IS NOT NULL;
