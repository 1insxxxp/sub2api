-- One-time, order-scoped correction for four verified underpaid affiliate rebates.
-- Run with psql -v ON_ERROR_STOP=1. Any mismatch aborts the whole transaction.
BEGIN;
SET LOCAL lock_timeout = '10s';
SET LOCAL statement_timeout = '60s';

DO $compensation$
DECLARE
    item RECORD;
    order_user_id BIGINT;
    order_status TEXT;
    order_type TEXT;
    order_amount NUMERIC(20, 8);
    order_bonus NUMERIC(20, 8);
    order_refund NUMERIC(20, 8);
    force_refund BOOLEAN;
    refund_requested_at TIMESTAMPTZ;
    inviter_id BIGINT;
    accrual_count BIGINT;
    accrued_amount NUMERIC(20, 8);
    accrual_source_user_id BIGINT;
    source_frozen_until TIMESTAMPTZ;
    comp_operation_id TEXT;
    audit_detail TEXT;
    existing_audit TEXT;
    existing_operation_amount NUMERIC(20, 8);
    existing_operation_user BIGINT;
    resulting_quota NUMERIC(20, 8);
    resulting_frozen_quota NUMERIC(20, 8);
    resulting_history_quota NUMERIC(20, 8);
    current_balance NUMERIC(20, 8);
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('affiliate-rebate-compensation-2026-12-11'));

    FOR item IN
        SELECT * FROM (VALUES
            (9896::BIGINT, 6126::BIGINT, 1::NUMERIC(20, 8), 14::NUMERIC(20, 8), 15::NUMERIC(20, 8)),
            (9935::BIGINT, 6126::BIGINT, 0.5::NUMERIC(20, 8), 7::NUMERIC(20, 8), 7.5::NUMERIC(20, 8)),
            (9947::BIGINT, 6126::BIGINT, 0.5::NUMERIC(20, 8), 7::NUMERIC(20, 8), 7.5::NUMERIC(20, 8)),
            (9988::BIGINT, 6126::BIGINT, 1::NUMERIC(20, 8), 14::NUMERIC(20, 8), 15::NUMERIC(20, 8))
        ) AS corrections(order_id, expected_inviter_id, expected_accrued, correction_amount, expected_total)
        ORDER BY order_id
    LOOP
        comp_operation_id := 'affiliate-rebate-correction-' || item.order_id::TEXT;

        SELECT po.user_id, po.status, po.order_type, po.amount, po.bonus_amount,
               po.refund_amount, po.force_refund, po.refund_requested_at,
               invitee_aff.inviter_id
        INTO order_user_id, order_status, order_type, order_amount, order_bonus,
             order_refund, force_refund, refund_requested_at, inviter_id
        FROM payment_orders po
        JOIN user_affiliates invitee_aff ON invitee_aff.user_id = po.user_id
        WHERE po.id = item.order_id
        FOR UPDATE OF po, invitee_aff;

        IF NOT FOUND THEN
            RAISE EXCEPTION 'order % or its affiliate relationship is missing', item.order_id;
        END IF;
        IF order_status <> 'COMPLETED' OR order_type <> 'balance'
           OR order_refund <> 0 OR force_refund OR refund_requested_at IS NOT NULL
           OR inviter_id <> item.expected_inviter_id THEN
            RAISE EXCEPTION 'order % no longer matches the verified completed, non-refunded order and inviter', item.order_id;
        END IF;
        IF ROUND((order_amount - order_bonus) * 0.15, 8) <> item.expected_total THEN
            RAISE EXCEPTION 'order % base amount no longer matches the verified 15%% rebate', item.order_id;
        END IF;
        IF EXISTS (
            SELECT 1 FROM user_affiliate_ledger
            WHERE source_order_id = item.order_id
              AND action IN ('refund_clawback', 'manual_refund_clawback')
        ) OR EXISTS (
            SELECT 1 FROM manual_balance_refunds WHERE payment_order_id = item.order_id
        ) THEN
            RAISE EXCEPTION 'order % has refund/recovery activity and requires manual review', item.order_id;
        END IF;
        IF EXISTS (
            SELECT 1 FROM payment_audit_logs
            WHERE order_id = item.order_id::TEXT AND action = 'AFFILIATE_REBATE_PENDING'
        ) THEN
            RAISE EXCEPTION 'order % still has a pending rebate retry; do not compensate it yet', item.order_id;
        END IF;
        IF NOT EXISTS (
            SELECT 1 FROM payment_audit_logs
            WHERE order_id = item.order_id::TEXT AND action = 'AFFILIATE_REBATE_APPLIED'
        ) THEN
            RAISE EXCEPTION 'order % lacks the original applied-rebate audit', item.order_id;
        END IF;

        SELECT detail INTO existing_audit
        FROM payment_audit_logs
        WHERE order_id = item.order_id::TEXT AND action = 'AFFILIATE_REBATE_COMPENSATED';

        SELECT ual.amount, ual.user_id INTO existing_operation_amount, existing_operation_user
        FROM user_affiliate_ledger ual WHERE ual.operation_id = comp_operation_id;

        IF existing_audit IS NOT NULL THEN
            IF existing_operation_amount IS DISTINCT FROM item.correction_amount
               OR existing_operation_user IS DISTINCT FROM item.expected_inviter_id
               OR COALESCE(existing_audit::JSON ->> 'operationId', '') <> comp_operation_id THEN
                RAISE EXCEPTION 'order % has a conflicting prior compensation; review required', item.order_id;
            END IF;
            RAISE NOTICE 'order % already compensated; no change', item.order_id;
            CONTINUE;
        ELSIF existing_operation_amount IS NOT NULL THEN
            RAISE EXCEPTION 'order % has a compensation ledger entry without its audit log', item.order_id;
        END IF;

        -- Match the original accrual and serialize against refund processing.
        PERFORM id FROM user_affiliate_ledger
        WHERE source_order_id = item.order_id AND action = 'accrue'
        ORDER BY id FOR UPDATE;

        SELECT COUNT(*), COALESCE(SUM(ual.amount), 0), MIN(ual.source_user_id), MIN(ual.frozen_until)
        INTO accrual_count, accrued_amount, accrual_source_user_id, source_frozen_until
        FROM user_affiliate_ledger ual
        WHERE ual.source_order_id = item.order_id AND ual.action = 'accrue'
          AND ual.user_id = item.expected_inviter_id;
        IF accrual_count <> 1 OR accrued_amount <> item.expected_accrued
           OR accrual_source_user_id <> order_user_id THEN
            RAISE EXCEPTION 'order % existing accrual differs from the verified amount/source', item.order_id;
        END IF;

        UPDATE user_affiliates
        SET aff_quota = aff_quota + CASE
                WHEN source_frozen_until IS NOT NULL AND source_frozen_until > NOW() THEN 0
                ELSE item.correction_amount END,
            aff_frozen_quota = aff_frozen_quota + CASE
                WHEN source_frozen_until IS NOT NULL AND source_frozen_until > NOW() THEN item.correction_amount
                ELSE 0 END,
            aff_history_quota = aff_history_quota + item.correction_amount,
            updated_at = NOW()
        WHERE user_id = item.expected_inviter_id
        RETURNING aff_quota, aff_frozen_quota, aff_history_quota
        INTO resulting_quota, resulting_frozen_quota, resulting_history_quota;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'affiliate account % is missing', item.expected_inviter_id;
        END IF;

        SELECT balance INTO current_balance FROM users WHERE id = item.expected_inviter_id;
        INSERT INTO user_affiliate_ledger (
            user_id, action, amount, source_user_id, source_order_id, operation_id,
            frozen_until, balance_after, aff_quota_after, aff_frozen_quota_after,
            aff_history_quota_after, created_at, updated_at
        ) VALUES (
            item.expected_inviter_id, 'accrue', item.correction_amount,
            order_user_id, item.order_id, comp_operation_id,
            source_frozen_until, current_balance, resulting_quota, resulting_frozen_quota,
            resulting_history_quota, NOW(), NOW()
        );

        audit_detail := json_build_object(
            'reason', '补发资格重算繁忙期间少发的邀请返利',
            'operationId', comp_operation_id,
            'inviterId', item.expected_inviter_id,
            'inviteeId', order_user_id,
            'previousAccrued', item.expected_accrued,
            'correctionAmount', item.correction_amount,
            'expectedTotal', item.expected_total,
            'ratePercent', 15,
            'ledgerSource', 'user_affiliate_ledger'
        )::TEXT;
        INSERT INTO payment_audit_logs (order_id, action, detail, operator, created_at)
        VALUES (item.order_id::TEXT, 'AFFILIATE_REBATE_COMPENSATED', audit_detail,
                'confirmed-admin-2026-12-11', NOW());

        RAISE NOTICE 'order % compensated by %', item.order_id, item.correction_amount;
    END LOOP;
END
$compensation$;

COMMIT;
