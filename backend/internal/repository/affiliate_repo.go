package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

const (
	affiliateCodeLength                                  = 12
	affiliateCodeMaxAttempts                             = 12
	affiliateQualificationReconcileAdvisoryLockKey int64 = 0x4146465155414c
)

var affiliateCodeCharset = []byte("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")

const affiliateQualificationReconcileSQL = `
WITH locked AS (
    SELECT ua.qualifying_payment_amount,
           ua.qualified_at,
           GREATEST(COALESCE(u.total_recharged, 0), 0) AS legacy_total_recharged
    FROM user_affiliates ua
    JOIN users u ON u.id = ua.user_id
    WHERE ua.user_id = $1
    FOR UPDATE OF ua
),
authoritative_orders AS (
    SELECT po.id AS order_id,
           COALESCE(po.completed_at, po.paid_at, po.created_at) AS payment_at,
           CASE
               WHEN po.status IN (
                   'COMPLETED',
                   'REFUND_REQUESTED',
                   'REFUNDING',
                   'REFUND_PENDING',
                   'REFUND_FAILED'
               ) THEN GREATEST(po.amount, 0)
               WHEN po.status = 'PARTIALLY_REFUNDED'
                   THEN GREATEST(po.amount - po.refund_amount, 0)
               WHEN po.status = 'REFUNDED' THEN 0
               ELSE 0
           END AS net_amount
    FROM payment_orders po
    CROSS JOIN locked
    WHERE po.user_id = $1
      AND po.order_type IN ('balance', 'subscription')
),
running_payments AS (
    SELECT payment_at,
           SUM(net_amount) OVER (
               ORDER BY payment_at, order_id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ) AS cumulative_amount
    FROM authoritative_orders
),
totals AS (
    SELECT GREATEST(
               COALESCE((SELECT SUM(net_amount) FROM authoritative_orders), 0),
               COALESCE((SELECT legacy_total_recharged FROM locked), 0),
               0
           )::DECIMAL(20,8) AS amount,
           (SELECT MIN(payment_at) FROM running_payments WHERE cumulative_amount >= $2) AS qualified_at
),
updated AS (
    UPDATE user_affiliates ua
    SET qualifying_payment_amount = totals.amount,
        qualified_at = CASE
            WHEN totals.amount >= $2 THEN COALESCE(totals.qualified_at, NOW())
            ELSE NULL
        END,
        updated_at = NOW()
    FROM locked, totals
    WHERE ua.user_id = $1
    RETURNING ua.qualifying_payment_amount::double precision, ua.qualified_at
)
SELECT qualifying_payment_amount, qualified_at FROM updated`

const affiliateQualificationBatchReconcileTemplate = `
WITH target_users AS (
    %s
),
locked AS (
    SELECT ua.user_id,
           GREATEST(COALESCE(u.total_recharged, 0), 0) AS legacy_total_recharged
    FROM user_affiliates ua
    JOIN target_users target ON target.user_id = ua.user_id
    JOIN users u ON u.id = ua.user_id
    FOR UPDATE OF ua
),
authoritative_orders AS (
    SELECT locked.user_id,
           po.id AS order_id,
           COALESCE(po.completed_at, po.paid_at, po.created_at) AS payment_at,
           CASE
               WHEN po.status IN (
                   'COMPLETED',
                   'REFUND_REQUESTED',
                   'REFUNDING',
                   'REFUND_PENDING',
                   'REFUND_FAILED'
               ) THEN GREATEST(po.amount, 0)
               WHEN po.status = 'PARTIALLY_REFUNDED'
                   THEN GREATEST(po.amount - po.refund_amount, 0)
               WHEN po.status = 'REFUNDED' THEN 0
               ELSE 0
           END AS net_amount
    FROM locked
    LEFT JOIN payment_orders po
           ON po.user_id = locked.user_id
          AND po.order_type IN ('balance', 'subscription')
),
running_payments AS (
    SELECT user_id,
           payment_at,
           SUM(net_amount) OVER (
               PARTITION BY user_id
               ORDER BY payment_at, order_id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ) AS cumulative_amount
    FROM authoritative_orders
),
totals AS (
    SELECT locked.user_id,
           GREATEST(
               COALESCE(SUM(authoritative_orders.net_amount), 0),
               COALESCE(MAX(locked.legacy_total_recharged), 0),
               0
           )::DECIMAL(20,8) AS amount,
           (
               SELECT MIN(running.payment_at)
               FROM running_payments running
               WHERE running.user_id = locked.user_id
                 AND running.cumulative_amount >= $2
           ) AS qualified_at
    FROM locked
    LEFT JOIN authoritative_orders ON authoritative_orders.user_id = locked.user_id
    GROUP BY locked.user_id
),
updated AS (
    UPDATE user_affiliates ua
    SET qualifying_payment_amount = totals.amount,
        qualified_at = CASE
            WHEN totals.amount >= $2 THEN COALESCE(totals.qualified_at, NOW())
            ELSE NULL
        END,
        updated_at = NOW()
    FROM totals
    WHERE ua.user_id = totals.user_id
    RETURNING ua.user_id, ua.qualifying_payment_amount::double precision, ua.qualified_at
)
SELECT user_id, qualifying_payment_amount, qualified_at FROM updated`

var (
	affiliateInviterQualificationReconcileSQL = fmt.Sprintf(
		affiliateQualificationBatchReconcileTemplate,
		"SELECT user_id FROM user_affiliates WHERE inviter_id = $1",
	)
	affiliateInviteesQualificationReconcileSQL = fmt.Sprintf(
		affiliateQualificationBatchReconcileTemplate,
		"SELECT DISTINCT unnest($1::bigint[]) AS user_id",
	)
)

const affiliateQualificationCountSQL = `
SELECT COUNT(*)::integer
FROM user_affiliates
WHERE inviter_id = $1
  AND qualifying_payment_amount >= $2`

const affiliateUserOverviewSQL = `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.aff_code,
       COALESCE(ua.aff_rebate_rate_percent, 0)::double precision,
       (ua.aff_rebate_rate_percent IS NOT NULL) AS has_custom_rate,
       ua.aff_count,
       COALESCE(rebated.rebated_invitee_count, 0),
       (ua.aff_quota + COALESCE(matured.matured_frozen_quota, 0))::double precision,
       ua.aff_history_quota::double precision,
       COALESCE(qualified.qualified_invitee_count, 0)
FROM user_affiliates ua
JOIN users u ON u.id = ua.user_id
LEFT JOIN (
    SELECT user_id, COUNT(DISTINCT source_user_id)::integer AS rebated_invitee_count
    FROM user_affiliate_ledger
    WHERE action = 'accrue' AND source_user_id IS NOT NULL
    GROUP BY user_id
) rebated ON rebated.user_id = ua.user_id
LEFT JOIN (
    SELECT user_id, COALESCE(SUM(amount - refunded_frozen_quota), 0)::double precision AS matured_frozen_quota
    FROM user_affiliate_ledger
    WHERE action = 'accrue' AND frozen_until IS NOT NULL AND frozen_until <= NOW()
    GROUP BY user_id
) matured ON matured.user_id = ua.user_id
LEFT JOIN (
    SELECT inviter_id, COUNT(*)::integer AS qualified_invitee_count
    FROM user_affiliates
    WHERE qualifying_payment_amount >= $2
      AND inviter_id IS NOT NULL
    GROUP BY inviter_id
) qualified ON qualified.inviter_id = ua.user_id
WHERE ua.user_id = $1
LIMIT 1`

const affiliateInviteesSQL = `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.created_at,
       COALESCE(SUM(ual.amount), 0)::double precision AS total_rebate,
       ua.qualifying_payment_amount::double precision,
       (ua.qualifying_payment_amount >= $3) AS qualified,
       CASE
           WHEN ua.qualifying_payment_amount >= $3 THEN COALESCE(ua.qualified_at, ua.created_at)
           ELSE NULL
       END AS qualified_at
FROM user_affiliates ua
LEFT JOIN users u ON u.id = ua.user_id
LEFT JOIN user_affiliate_ledger ual
       ON ual.user_id = $1
      AND ual.source_user_id = ua.user_id
      AND ual.action = 'accrue'
WHERE ua.inviter_id = $1
GROUP BY ua.user_id, u.email, u.username, ua.created_at, ua.qualifying_payment_amount, ua.qualified_at
ORDER BY ua.created_at DESC
LIMIT $2`

const affiliateInviteRecordsSQL = `
WITH matched_records AS MATERIALIZED (
    SELECT ua.inviter_id,
           COALESCE(inviter.email, '') AS inviter_email,
           COALESCE(inviter.username, '') AS inviter_username,
           ua.user_id AS invitee_id,
           COALESCE(invitee.email, '') AS invitee_email,
           COALESCE(invitee.username, '') AS invitee_username,
           COALESCE(inviter_aff.aff_code, '') AS aff_code,
           COALESCE(SUM(ual.amount), 0)::double precision AS total_rebate,
           ua.qualifying_payment_amount::double precision AS qualifying_payment_amount,
           (ua.qualifying_payment_amount >= %[1]s) AS qualified,
           CASE
               WHEN ua.qualifying_payment_amount >= %[1]s THEN COALESCE(ua.qualified_at, ua.created_at)
               ELSE NULL
           END AS qualified_at,
           inviter_aff.aff_rebate_rate_percent,
           ua.created_at
    FROM user_affiliates ua
    JOIN users invitee ON invitee.id = ua.user_id
    JOIN users inviter ON inviter.id = ua.inviter_id
    JOIN user_affiliates inviter_aff ON inviter_aff.user_id = ua.inviter_id
    LEFT JOIN user_affiliate_ledger ual
           ON ual.user_id = ua.inviter_id
          AND ual.source_user_id = ua.user_id
          AND ual.action = 'accrue'
    %[2]s
    GROUP BY ua.inviter_id, inviter.email, inviter.username, ua.user_id, invitee.email, invitee.username, inviter_aff.aff_code, ua.qualifying_payment_amount, ua.qualified_at, inviter_aff.aff_rebate_rate_percent, ua.created_at
),
record_count AS (
    SELECT COUNT(*)::bigint AS total_count FROM matched_records
),
page_records AS MATERIALIZED (
    SELECT * FROM matched_records
    %[3]s
    LIMIT %[4]s OFFSET %[5]s
),
page_inviter_ids AS (
    SELECT DISTINCT inviter_id FROM page_records
),
inviter_progress AS (
    SELECT inviter_aff.user_id,
           COUNT(invitee_aff.user_id)::integer AS invited_count,
           COUNT(invitee_aff.user_id) FILTER (
               WHERE invitee_aff.qualifying_payment_amount >= %[1]s
           )::integer AS qualified_invitee_count,
           inviter_aff.aff_rebate_rate_percent
    FROM user_affiliates inviter_aff
    JOIN page_inviter_ids ON page_inviter_ids.inviter_id = inviter_aff.user_id
    LEFT JOIN user_affiliates invitee_aff ON invitee_aff.inviter_id = inviter_aff.user_id
    GROUP BY inviter_aff.user_id, inviter_aff.aff_rebate_rate_percent
)
SELECT (page_records.invitee_id IS NOT NULL) AS has_record,
       COALESCE(page_records.inviter_id, 0),
       COALESCE(page_records.inviter_email, ''),
       COALESCE(page_records.inviter_username, ''),
       COALESCE(page_records.invitee_id, 0),
       COALESCE(page_records.invitee_email, ''),
       COALESCE(page_records.invitee_username, ''),
       COALESCE(page_records.aff_code, ''),
       COALESCE(page_records.total_rebate, 0)::double precision,
       COALESCE(page_records.qualifying_payment_amount, 0)::double precision,
       COALESCE(page_records.qualified, FALSE),
       page_records.qualified_at,
       COALESCE(inviter_progress.invited_count, 0),
       COALESCE(inviter_progress.qualified_invitee_count, 0),
       page_records.aff_rebate_rate_percent,
       COALESCE(page_records.created_at, NOW()),
       record_count.total_count
FROM record_count
LEFT JOIN page_records ON TRUE
LEFT JOIN inviter_progress ON inviter_progress.user_id = page_records.inviter_id
%[6]s`

const affiliateInviterSummariesSQL = `
WITH inviter_summaries AS MATERIALIZED (
    SELECT inviter_aff.user_id AS inviter_id,
           COALESCE(inviter.email, '') AS inviter_email,
           COALESCE(inviter.username, '') AS inviter_username,
           inviter_aff.aff_code,
           COUNT(invitee_aff.user_id)::integer AS invited_count,
           COUNT(invitee_aff.user_id) FILTER (
               WHERE invitee_aff.qualifying_payment_amount >= %[1]s
           )::integer AS qualified_invitee_count,
           inviter_aff.aff_history_quota::double precision AS total_rebate,
           (inviter_aff.aff_quota + COALESCE(matured.matured_frozen_quota, 0))::double precision AS available_quota,
           COALESCE(transfers.transferred_amount, 0)::double precision AS transferred_amount,
           COALESCE(rebates.rebate_record_count, 0)::integer AS rebate_record_count,
           MAX(invitee_aff.created_at) AS last_invited_at
    FROM user_affiliates inviter_aff
    JOIN users inviter ON inviter.id = inviter_aff.user_id
    JOIN user_affiliates invitee_aff ON invitee_aff.inviter_id = inviter_aff.user_id
    LEFT JOIN (
        SELECT user_id, COALESCE(SUM(amount - refunded_frozen_quota), 0)::double precision AS matured_frozen_quota
        FROM user_affiliate_ledger
        WHERE action = 'accrue' AND frozen_until IS NOT NULL AND frozen_until <= NOW()
        GROUP BY user_id
    ) matured ON matured.user_id = inviter_aff.user_id
    LEFT JOIN (
        SELECT user_id, COALESCE(SUM(amount), 0)::double precision AS transferred_amount
        FROM user_affiliate_ledger
        WHERE action IN ('transfer', 'withdraw')
        GROUP BY user_id
    ) transfers ON transfers.user_id = inviter_aff.user_id
    LEFT JOIN (
        SELECT user_id, COUNT(*)::integer AS rebate_record_count
        FROM user_affiliate_ledger
        WHERE action = 'accrue'
        GROUP BY user_id
    ) rebates ON rebates.user_id = inviter_aff.user_id
    GROUP BY inviter_aff.user_id, inviter.email, inviter.username, inviter_aff.aff_code,
             inviter_aff.aff_history_quota, inviter_aff.aff_quota,
             matured.matured_frozen_quota, transfers.transferred_amount, rebates.rebate_record_count
),
matched_records AS MATERIALIZED (
    SELECT * FROM inviter_summaries
    %[2]s
),
record_count AS (
    SELECT COUNT(*)::bigint AS total_count FROM matched_records
),
page_records AS MATERIALIZED (
    SELECT * FROM matched_records
    %[3]s
    LIMIT %[4]s OFFSET %[5]s
)
SELECT (page_records.inviter_id IS NOT NULL) AS has_record,
       COALESCE(page_records.inviter_id, 0),
       COALESCE(page_records.inviter_email, ''),
       COALESCE(page_records.inviter_username, ''),
       COALESCE(inviter_avatar.url, ''),
       COALESCE(page_records.aff_code, ''),
       COALESCE(page_records.invited_count, 0),
       COALESCE(page_records.qualified_invitee_count, 0),
       COALESCE(page_records.total_rebate, 0)::double precision,
       COALESCE(page_records.available_quota, 0)::double precision,
       COALESCE(page_records.transferred_amount, 0)::double precision,
       COALESCE(page_records.rebate_record_count, 0),
       page_records.last_invited_at,
       record_count.total_count
FROM record_count
LEFT JOIN page_records ON TRUE
LEFT JOIN user_avatars inviter_avatar ON inviter_avatar.user_id = page_records.inviter_id
%[6]s`

type affiliateQueryExecer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type affiliateRepository struct {
	client *dbent.Client
	db     *sql.DB
}

func NewAffiliateRepository(client *dbent.Client, db *sql.DB) service.AffiliateRepository {
	return &affiliateRepository{client: client, db: db}
}

var _ service.AffiliateQualificationRepository = (*affiliateRepository)(nil)

func (r *affiliateRepository) MarkReconcileRequired(ctx context.Context) (service.AffiliateReconcileToken, error) {
	var token service.AffiliateReconcileToken
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if err := initializeAffiliateReconcileSettings(txCtx, txClient); err != nil {
			return err
		}
		generation, required, err := lockAffiliateReconcileSettings(txCtx, txClient)
		if err != nil {
			return err
		}
		token = service.AffiliateReconcileToken{Generation: generation + 1, WasPendingBefore: required}
		if _, err := txClient.ExecContext(txCtx, `
UPDATE settings SET value = $2, updated_at = NOW() WHERE key = $1`,
			service.SettingKeyAffiliateTierReconcileGeneration, strconv.FormatInt(token.Generation, 10)); err != nil {
			return fmt.Errorf("bump affiliate reconcile generation: %w", err)
		}
		if _, err := txClient.ExecContext(txCtx, `
UPDATE settings SET value = 'true', updated_at = NOW() WHERE key = $1`,
			service.SettingKeyAffiliateTierReconcileRequired); err != nil {
			return fmt.Errorf("mark affiliate reconcile required: %w", err)
		}
		return nil
	})
	if err != nil {
		return service.AffiliateReconcileToken{}, err
	}
	return token, nil
}

func (r *affiliateRepository) ReadReconcilePendingSnapshot(ctx context.Context) (service.AffiliateReconcilePendingSnapshot, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT COALESCE((SELECT LOWER(TRIM(value)) = 'true' FROM settings WHERE key = $1), FALSE),
       COALESCE((SELECT value::bigint FROM settings WHERE key = $2), 0)`,
		service.SettingKeyAffiliateTierReconcileRequired,
		service.SettingKeyAffiliateTierReconcileGeneration,
	)
	if err != nil {
		return service.AffiliateReconcilePendingSnapshot{}, fmt.Errorf("read affiliate reconcile snapshot: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return service.AffiliateReconcilePendingSnapshot{}, rows.Err()
	}
	var snapshot service.AffiliateReconcilePendingSnapshot
	if err := rows.Scan(&snapshot.Required, &snapshot.Generation); err != nil {
		return service.AffiliateReconcilePendingSnapshot{}, err
	}
	return snapshot, rows.Err()
}

func (r *affiliateRepository) ClearReconcileRequiredIfGeneration(ctx context.Context, expected int64) (bool, error) {
	if expected <= 0 {
		return false, nil
	}
	cleared := false
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if err := initializeAffiliateReconcileSettings(txCtx, txClient); err != nil {
			return err
		}
		generation, required, err := lockAffiliateReconcileSettings(txCtx, txClient)
		if err != nil {
			return err
		}
		if !required || generation != expected {
			return nil
		}
		result, err := txClient.ExecContext(txCtx, `
UPDATE settings SET value = 'false', updated_at = NOW() WHERE key = $1`,
			service.SettingKeyAffiliateTierReconcileRequired)
		if err != nil {
			return fmt.Errorf("clear affiliate reconcile generation %d: %w", expected, err)
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		cleared = rows == 1
		return nil
	})
	return cleared, err
}

func (r *affiliateRepository) ListAffiliateQualificationDirtyEvents(ctx context.Context, limit int) ([]service.AffiliateQualificationDirtyEvent, error) {
	if limit <= 0 {
		limit = 200
	}
	client := clientFromContext(ctx, r.client)
	logs, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.ActionEQ(service.AffiliateQualificationDirtyAuditAction)).
		Order(dbent.Asc(paymentauditlog.FieldID)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query affiliate qualification dirty audits: %w", err)
	}
	events := make([]service.AffiliateQualificationDirtyEvent, 0, len(logs))
	for _, logEntry := range logs {
		event := service.AffiliateQualificationDirtyEvent{OrderID: logEntry.OrderID, Detail: logEntry.Detail}
		if err := json.Unmarshal([]byte(logEntry.Detail), &event); err != nil {
			event.ParseError = fmt.Sprintf("invalid JSON: %v", err)
			events = append(events, event)
			continue
		}
		if event.UserID <= 0 {
			event.ParseError = fmt.Sprintf("invalid userID %d", event.UserID)
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *affiliateRepository) MarkAffiliateQualificationDirtyEventFailed(ctx context.Context, event service.AffiliateQualificationDirtyEvent, cause error) error {
	causeText := "poison affiliate qualification dirty event"
	if cause != nil && strings.TrimSpace(cause.Error()) != "" {
		causeText = cause.Error()
	}
	deadLetterDetail, err := json.Marshal(map[string]string{
		"original_detail": event.Detail,
		"error":           causeText,
	})
	if err != nil {
		return err
	}
	return r.withTx(ctx, func(txCtx context.Context, client *dbent.Client) error {
		if _, err := client.ExecContext(txCtx, `
DELETE FROM payment_audit_logs
WHERE order_id = $1 AND action = $2`, event.OrderID, service.AffiliateQualificationDirtyFailedAuditAction); err != nil {
			return fmt.Errorf("remove existing affiliate qualification dead-letter: %w", err)
		}
		if _, err := client.ExecContext(txCtx, `
UPDATE payment_audit_logs
SET action = $3, detail = $4, operator = 'system', created_at = NOW()
WHERE order_id = $1 AND action = $2 AND detail = $5`,
			event.OrderID,
			service.AffiliateQualificationDirtyAuditAction,
			service.AffiliateQualificationDirtyFailedAuditAction,
			string(deadLetterDetail),
			event.Detail,
		); err != nil {
			return fmt.Errorf("dead-letter affiliate qualification dirty audit: %w", err)
		}
		return nil
	})
}

func (r *affiliateRepository) DeleteAffiliateQualificationDirtyEvent(ctx context.Context, event service.AffiliateQualificationDirtyEvent) (bool, error) {
	client := clientFromContext(ctx, r.client)
	deleted, err := client.PaymentAuditLog.Delete().Where(
		paymentauditlog.OrderIDEQ(event.OrderID),
		paymentauditlog.ActionEQ(service.AffiliateQualificationDirtyAuditAction),
		paymentauditlog.DetailEQ(event.Detail),
	).Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("delete affiliate qualification dirty audit: %w", err)
	}
	return deleted == 1, nil
}

func initializeAffiliateReconcileSettings(ctx context.Context, client affiliateQueryExecer) error {
	if _, err := client.ExecContext(ctx, `
INSERT INTO settings (key, value, updated_at)
VALUES ($1, '1', NOW())
ON CONFLICT (key) DO NOTHING`, service.SettingKeyAffiliateTierReconcileGeneration); err != nil {
		return fmt.Errorf("initialize affiliate reconcile generation: %w", err)
	}
	if _, err := client.ExecContext(ctx, `
INSERT INTO settings (key, value, updated_at)
VALUES ($1, 'false', NOW())
ON CONFLICT (key) DO NOTHING`, service.SettingKeyAffiliateTierReconcileRequired); err != nil {
		return fmt.Errorf("initialize affiliate reconcile marker: %w", err)
	}
	return nil
}

func lockAffiliateReconcileSettings(ctx context.Context, client affiliateQueryExecer) (int64, bool, error) {
	rows, err := client.QueryContext(ctx, `
SELECT key, value
FROM settings
WHERE key IN ($1, $2)
ORDER BY key
FOR UPDATE`, service.SettingKeyAffiliateTierReconcileGeneration, service.SettingKeyAffiliateTierReconcileRequired)
	if err != nil {
		return 0, false, fmt.Errorf("lock affiliate reconcile settings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var generation int64
	var required bool
	seenGeneration := false
	seenRequired := false
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return 0, false, err
		}
		switch key {
		case service.SettingKeyAffiliateTierReconcileGeneration:
			generation, err = strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil {
				return 0, false, fmt.Errorf("parse affiliate reconcile generation: %w", err)
			}
			seenGeneration = true
		case service.SettingKeyAffiliateTierReconcileRequired:
			required = strings.EqualFold(strings.TrimSpace(value), "true")
			seenRequired = true
		}
	}
	if err := rows.Err(); err != nil {
		return 0, false, err
	}
	if !seenGeneration || !seenRequired {
		return 0, false, errors.New("affiliate reconcile setting rows missing after initialization")
	}
	return generation, required, nil
}

func (r *affiliateRepository) TryWithAffiliateQualificationReconcileLock(ctx context.Context, fn func(context.Context) error) (bool, error) {
	if dbent.TxFromContext(ctx) != nil {
		return false, fmt.Errorf("affiliate qualification advisory lock requires a non-transaction context")
	}
	if r.db == nil {
		return false, fmt.Errorf("affiliate qualification advisory lock database unavailable")
	}
	lockTx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin affiliate qualification advisory lock transaction: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			_ = lockTx.Rollback()
		}
	}()

	var acquired bool
	if err := lockTx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock($1)", affiliateQualificationReconcileAdvisoryLockKey).Scan(&acquired); err != nil {
		return false, fmt.Errorf("acquire affiliate qualification advisory lock: %w", err)
	}
	if !acquired {
		if err := lockTx.Rollback(); err != nil {
			return false, fmt.Errorf("release unacquired affiliate qualification advisory lock transaction: %w", err)
		}
		finished = true
		return false, nil
	}
	if fn == nil {
		return true, fmt.Errorf("affiliate qualification advisory lock callback is nil")
	}
	if err := fn(dbent.WithoutTx(ctx)); err != nil {
		return true, err
	}
	if err := lockTx.Commit(); err != nil {
		return true, fmt.Errorf("commit affiliate qualification advisory lock transaction: %w", err)
	}
	finished = true
	return true, nil
}

func (r *affiliateRepository) EnsureUserAffiliate(ctx context.Context, userID int64) (*service.AffiliateSummary, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	client := clientFromContext(ctx, r.client)
	return ensureUserAffiliateWithClient(ctx, client, userID)
}

func (r *affiliateRepository) GetAffiliateByCode(ctx context.Context, code string) (*service.AffiliateSummary, error) {
	client := clientFromContext(ctx, r.client)
	return queryAffiliateByCode(ctx, client, code)
}

func (r *affiliateRepository) BindInviter(ctx context.Context, userID, inviterID int64) (bool, error) {
	var bound bool
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, inviterID); err != nil {
			return err
		}

		res, err := txClient.ExecContext(txCtx,
			"UPDATE user_affiliates SET inviter_id = $1, updated_at = NOW() WHERE user_id = $2 AND inviter_id IS NULL",
			inviterID, userID,
		)
		if err != nil {
			return fmt.Errorf("bind inviter: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			bound = false
			return nil
		}

		if _, err = txClient.ExecContext(txCtx,
			"UPDATE user_affiliates SET aff_count = aff_count + 1, updated_at = NOW() WHERE user_id = $1",
			inviterID,
		); err != nil {
			return fmt.Errorf("increment inviter aff_count: %w", err)
		}
		bound = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return bound, nil
}

func (r *affiliateRepository) AccrueQuota(ctx context.Context, inviterID, inviteeUserID int64, amount float64, freezeHours int, sourceOrderID *int64) (bool, error) {
	if amount <= 0 {
		return false, nil
	}

	var applied bool
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		// freezeHours > 0: add to frozen quota; == 0: add to available quota directly
		var updateSQL string
		if freezeHours > 0 {
			updateSQL = "UPDATE user_affiliates SET aff_frozen_quota = aff_frozen_quota + $1, aff_history_quota = aff_history_quota + $1, updated_at = NOW() WHERE user_id = $2"
		} else {
			updateSQL = "UPDATE user_affiliates SET aff_quota = aff_quota + $1, aff_history_quota = aff_history_quota + $1, updated_at = NOW() WHERE user_id = $2"
		}
		res, err := txClient.ExecContext(txCtx, updateSQL, amount, inviterID)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			applied = false
			return nil
		}

		if freezeHours > 0 {
			if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, source_order_id, frozen_until, created_at, updated_at)
VALUES ($1, 'accrue', $2, $3, $4, NOW() + make_interval(hours => $5), NOW(), NOW())`,
				inviterID, amount, inviteeUserID, nullableInt64Arg(sourceOrderID), freezeHours); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		} else {
			if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, source_order_id, created_at, updated_at)
VALUES ($1, 'accrue', $2, $3, $4, NOW(), NOW())`, inviterID, amount, inviteeUserID, nullableInt64Arg(sourceOrderID)); err != nil {
				return fmt.Errorf("insert affiliate accrue ledger: %w", err)
			}
		}

		applied = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return applied, nil
}

func (r *affiliateRepository) GetAccruedRebateFromInvitee(ctx context.Context, inviterID, inviteeUserID int64) (float64, error) {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)::double precision FROM user_affiliate_ledger WHERE user_id = $1 AND source_user_id = $2 AND action = 'accrue'`,
		inviterID, inviteeUserID)
	if err != nil {
		return 0, fmt.Errorf("query accrued rebate from invitee: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var total float64
	if rows.Next() {
		if err := rows.Scan(&total); err != nil {
			return 0, err
		}
	}
	return total, rows.Close()
}

func (r *affiliateRepository) ThawFrozenQuota(ctx context.Context, userID int64) (float64, error) {
	var thawed float64
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		var err error
		thawed, err = thawFrozenQuotaTx(txCtx, txClient, userID)
		return err
	})
	return thawed, err
}

// thawFrozenQuotaTx moves matured frozen quota to available quota within an existing tx.
func thawFrozenQuotaTx(txCtx context.Context, txClient *dbent.Client, userID int64) (float64, error) {
	rows, err := txClient.QueryContext(txCtx, `
WITH locked AS MATERIALIZED (
    SELECT id FROM user_affiliate_ledger
    WHERE user_id = $1 AND frozen_until IS NOT NULL AND frozen_until <= NOW()
    ORDER BY id FOR UPDATE
), matured AS (
    UPDATE user_affiliate_ledger
    SET frozen_until = NULL, updated_at = NOW()
    WHERE id IN (SELECT id FROM locked)
    RETURNING amount - refunded_frozen_quota AS remaining
)
SELECT COALESCE(SUM(remaining), 0) FROM matured`, userID)
	if err != nil {
		return 0, fmt.Errorf("thaw frozen quota: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var thawed float64
	if rows.Next() {
		if err := rows.Scan(&thawed); err != nil {
			return 0, err
		}
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if thawed <= 0 {
		return 0, nil
	}

	_, err = txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_quota = aff_quota + $1,
    aff_frozen_quota = GREATEST(aff_frozen_quota - $1, 0),
    updated_at = NOW()
WHERE user_id = $2`, thawed, userID)
	if err != nil {
		return 0, fmt.Errorf("move thawed quota: %w", err)
	}
	return thawed, nil
}

func (r *affiliateRepository) TransferQuotaToBalance(ctx context.Context, userID int64) (float64, float64, error) {
	var transferred float64
	var newBalance float64

	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}

		// Thaw any matured frozen quota before transfer.
		if _, err := thawFrozenQuotaTx(txCtx, txClient, userID); err != nil {
			return fmt.Errorf("thaw before transfer: %w", err)
		}

		rows, err := txClient.QueryContext(txCtx, `
WITH claimed AS (
	SELECT aff_quota::double precision AS amount
	FROM user_affiliates
	WHERE user_id = $1
	  AND aff_quota > 0
	FOR UPDATE
),
cleared AS (
	UPDATE user_affiliates ua
	SET aff_quota = 0,
	    updated_at = NOW()
	FROM claimed c
	WHERE ua.user_id = $1
	RETURNING c.amount
)
SELECT amount
FROM cleared`, userID)
		if err != nil {
			return fmt.Errorf("claim affiliate quota: %w", err)
		}

		if !rows.Next() {
			_ = rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			return service.ErrAffiliateQuotaEmpty
		}
		if err := rows.Scan(&transferred); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if transferred <= 0 {
			return service.ErrAffiliateQuotaEmpty
		}

		affected, err := txClient.User.Update().
			Where(user.IDEQ(userID)).
			AddBalance(transferred).
			AddTotalRecharged(transferred).
			Save(txCtx)
		if err != nil {
			return fmt.Errorf("credit user balance by affiliate quota: %w", err)
		}
		if affected == 0 {
			return service.ErrUserNotFound
		}

		newBalance, err = queryUserBalance(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		snapshot, err := queryAffiliateTransferSnapshot(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		if _, err = txClient.ExecContext(txCtx, `
INSERT INTO user_affiliate_ledger (
    user_id,
    action,
    amount,
    source_user_id,
    balance_after,
    aff_quota_after,
    aff_frozen_quota_after,
    aff_history_quota_after,
    created_at,
    updated_at
)
VALUES ($1, 'transfer', $2, NULL, $3, $4, $5, $6, NOW(), NOW())`,
			userID,
			transferred,
			snapshot.BalanceAfter,
			snapshot.AvailableQuotaAfter,
			snapshot.FrozenQuotaAfter,
			snapshot.HistoryQuotaAfter,
		); err != nil {
			return fmt.Errorf("insert affiliate transfer ledger: %w", err)
		}

		return nil
	})
	if err != nil {
		return 0, 0, err
	}

	return transferred, newBalance, nil
}

// WithdrawQuota 登记一笔线下提现。operationID 标识一次登记：同一事务内先以
// operation_id 唯一约束写入占位流水，同标识的流水已存在时不重复扣减，用户与金额
// 一致则返回该流水记录的结果（Replayed=true），不一致返回
// ErrIdempotencyKeyConflict。占位成功后先解冻已到期的冻结额度，再以
// aff_quota >= amount 为条件原子扣减并补写额度快照。可提取额度不足或用户没有
// 返利档案时返回 ErrAffiliateQuotaInsufficient，占位随事务回滚，不占用该标识。
func (r *affiliateRepository) WithdrawQuota(ctx context.Context, userID int64, amount float64, operationID string) (*service.AffiliateWithdrawResult, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	if amount <= 0 {
		return nil, service.ErrAffiliateWithdrawAmountInvalid
	}
	if operationID == "" {
		return nil, service.ErrIdempotencyKeyRequired
	}

	var result *service.AffiliateWithdrawResult
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		ledgerID, claimed, err := claimAffiliateWithdrawLedger(txCtx, txClient, userID, amount, operationID)
		if err != nil {
			return err
		}
		if !claimed {
			result, err = findAffiliateWithdrawByOperation(txCtx, txClient, userID, amount, operationID)
			return err
		}

		if _, err := thawFrozenQuotaTx(txCtx, txClient, userID); err != nil {
			return fmt.Errorf("thaw before withdraw: %w", err)
		}

		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_quota = aff_quota - $1,
    updated_at = NOW()
WHERE user_id = $2
  AND aff_quota >= $1`, amount, userID)
		if err != nil {
			return fmt.Errorf("deduct affiliate quota: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("deduct affiliate quota: %w", err)
		}
		if affected == 0 {
			return service.ErrAffiliateQuotaInsufficient
		}

		snapshot, err := queryAffiliateTransferSnapshot(txCtx, txClient, userID)
		if err != nil {
			return err
		}

		if _, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliate_ledger
SET balance_after = $1,
    aff_quota_after = $2,
    aff_frozen_quota_after = $3,
    aff_history_quota_after = $4,
    updated_at = NOW()
WHERE id = $5`,
			snapshot.BalanceAfter,
			snapshot.AvailableQuotaAfter,
			snapshot.FrozenQuotaAfter,
			snapshot.HistoryQuotaAfter,
			ledgerID,
		); err != nil {
			return fmt.Errorf("record affiliate withdraw snapshot: %w", err)
		}

		result = &service.AffiliateWithdrawResult{
			LedgerID:            ledgerID,
			UserID:              userID,
			Amount:              amount,
			AvailableQuotaAfter: snapshot.AvailableQuotaAfter,
			FrozenQuotaAfter:    snapshot.FrozenQuotaAfter,
			HistoryQuotaAfter:   snapshot.HistoryQuotaAfter,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// claimAffiliateWithdrawLedger 为有返利档案的用户写入一条带 operation_id 的
// withdraw 占位流水。同标识的流水已存在或用户没有返利档案时 claimed 为 false。
// 同标识的并发事务在唯一索引上等待先写入者结束：先写入者提交后返回 claimed=false，
// 回滚后本事务继续写入。
func claimAffiliateWithdrawLedger(ctx context.Context, client affiliateQueryExecer, userID int64, amount float64, operationID string) (int64, bool, error) {
	rows, err := client.QueryContext(ctx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, operation_id, created_at, updated_at)
SELECT ua.user_id, 'withdraw', $2, $3, NOW(), NOW()
FROM user_affiliates ua
WHERE ua.user_id = $1
ON CONFLICT (operation_id) WHERE operation_id IS NOT NULL DO NOTHING
RETURNING id`, userID, amount, operationID)
	if err != nil {
		return 0, false, fmt.Errorf("claim affiliate withdraw ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, false, fmt.Errorf("claim affiliate withdraw ledger: %w", err)
		}
		return 0, false, nil
	}
	var ledgerID int64
	if err := rows.Scan(&ledgerID); err != nil {
		return 0, false, err
	}
	return ledgerID, true, rows.Close()
}

// findAffiliateWithdrawByOperation 读取 operation_id 已对应的线下提现流水，
// 用户与金额一致时返回该流水记录的登记结果（Replayed=true），不一致返回
// ErrIdempotencyKeyConflict；没有对应流水说明用户没有返利档案，返回
// ErrAffiliateQuotaInsufficient。
func findAffiliateWithdrawByOperation(ctx context.Context, client affiliateQueryExecer, userID int64, amount float64, operationID string) (*service.AffiliateWithdrawResult, error) {
	rows, err := client.QueryContext(ctx, `
SELECT id,
       user_id = $2 AND action = 'withdraw' AND amount = CAST($3 AS DECIMAL(20,8)),
       user_id,
       amount::double precision,
       COALESCE(aff_quota_after, 0)::double precision,
       COALESCE(aff_frozen_quota_after, 0)::double precision,
       COALESCE(aff_history_quota_after, 0)::double precision
FROM user_affiliate_ledger
WHERE operation_id = $1`, operationID, userID, amount)
	if err != nil {
		return nil, fmt.Errorf("query affiliate withdraw by operation: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("query affiliate withdraw by operation: %w", err)
		}
		return nil, service.ErrAffiliateQuotaInsufficient
	}
	var sameRequest bool
	result := &service.AffiliateWithdrawResult{Replayed: true}
	if err := rows.Scan(
		&result.LedgerID,
		&sameRequest,
		&result.UserID,
		&result.Amount,
		&result.AvailableQuotaAfter,
		&result.FrozenQuotaAfter,
		&result.HistoryQuotaAfter,
	); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if !sameRequest {
		return nil, service.ErrIdempotencyKeyConflict
	}
	return result, nil
}

func (r *affiliateRepository) ListInvitees(ctx context.Context, inviterID int64, limit int) ([]service.AffiliateInvitee, error) {
	return r.ListInviteesWithQualification(ctx, inviterID, limit, service.AffiliateQualificationAmountDefault)
}

func (r *affiliateRepository) ListInviteesWithQualification(ctx context.Context, inviterID int64, limit int, qualificationAmount float64) ([]service.AffiliateInvitee, error) {
	if limit <= 0 {
		limit = 100
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, affiliateInviteesSQL, inviterID, limit, qualificationAmount)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	invitees := make([]service.AffiliateInvitee, 0)
	for rows.Next() {
		var item service.AffiliateInvitee
		var createdAt time.Time
		if err := rows.Scan(&item.UserID, &item.Email, &item.Username, &createdAt, &item.TotalRebate, &item.QualifyingPaymentAmount, &item.Qualified, &item.QualifiedAt); err != nil {
			return nil, err
		}
		item.CreatedAt = &createdAt
		invitees = append(invitees, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return invitees, nil
}

func (r *affiliateRepository) ReconcileInviteeQualification(ctx context.Context, inviteeUserID int64, threshold float64) (*service.AffiliateQualification, error) {
	if inviteeUserID <= 0 {
		return nil, service.ErrUserNotFound
	}
	if threshold <= 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return nil, fmt.Errorf("invalid affiliate qualification threshold")
	}

	var qualification *service.AffiliateQualification
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		rows, err := txClient.QueryContext(txCtx, affiliateQualificationReconcileSQL, inviteeUserID, threshold)
		if err != nil {
			return fmt.Errorf("reconcile affiliate qualification: %w", err)
		}
		defer func() { _ = rows.Close() }()
		if !rows.Next() {
			if err := rows.Err(); err != nil {
				return err
			}
			return service.ErrAffiliateProfileNotFound
		}
		out := &service.AffiliateQualification{InviteeUserID: inviteeUserID}
		if err := rows.Scan(&out.QualifyingPaymentAmount, &out.QualifiedAt); err != nil {
			return err
		}
		qualification = out
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return qualification, nil
}

func (r *affiliateRepository) ReconcileInviterInvitees(ctx context.Context, inviterID int64, threshold float64) error {
	if inviterID <= 0 {
		return service.ErrUserNotFound
	}
	if err := validateAffiliateQualificationThreshold(threshold); err != nil {
		return err
	}
	return r.executeAffiliateQualificationBatch(ctx, affiliateInviterQualificationReconcileSQL, inviterID, threshold)
}

func (r *affiliateRepository) ReconcileInvitees(ctx context.Context, inviteeUserIDs []int64, threshold float64) error {
	if err := validateAffiliateQualificationThreshold(threshold); err != nil {
		return err
	}
	cleaned := make([]int64, 0, len(inviteeUserIDs))
	seen := make(map[int64]struct{}, len(inviteeUserIDs))
	for _, userID := range inviteeUserIDs {
		if userID <= 0 {
			continue
		}
		if _, ok := seen[userID]; ok {
			continue
		}
		seen[userID] = struct{}{}
		cleaned = append(cleaned, userID)
	}
	if len(cleaned) == 0 {
		return nil
	}
	return r.executeAffiliateQualificationBatch(ctx, affiliateInviteesQualificationReconcileSQL, pq.Array(cleaned), threshold)
}

func (r *affiliateRepository) executeAffiliateQualificationBatch(ctx context.Context, query string, target any, threshold float64) error {
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, query, target, threshold)
	if err != nil {
		return fmt.Errorf("reconcile affiliate qualifications: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var userID int64
		var amount float64
		var qualifiedAt *time.Time
		if err := rows.Scan(&userID, &amount, &qualifiedAt); err != nil {
			return err
		}
	}
	return rows.Err()
}

func validateAffiliateQualificationThreshold(threshold float64) error {
	if threshold <= 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return fmt.Errorf("invalid affiliate qualification threshold")
	}
	return nil
}

func (r *affiliateRepository) CountQualifiedInvitees(ctx context.Context, inviterID int64, threshold float64) (int, error) {
	if inviterID <= 0 {
		return 0, service.ErrUserNotFound
	}
	if threshold <= 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return 0, fmt.Errorf("invalid affiliate qualification threshold")
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, affiliateQualificationCountSQL, inviterID, threshold)
	if err != nil {
		return 0, fmt.Errorf("count qualified affiliate invitees: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return 0, rows.Err()
	}
	var count int
	if err := rows.Scan(&count); err != nil {
		return 0, err
	}
	return count, rows.Err()
}

func (r *affiliateRepository) ListAffiliateRewardRules(ctx context.Context, includeDisabled bool) ([]service.AffiliateRewardRule, error) {
	client := clientFromContext(ctx, r.client)
	where := ""
	if !includeDisabled {
		where = "WHERE affiliate_reward_rules.enabled = TRUE"
	}
	rows, err := client.QueryContext(ctx, `
SELECT affiliate_reward_rules.id, affiliate_reward_rules.name, affiliate_reward_rules.description,
       affiliate_reward_rules.enabled, affiliate_reward_rules.required_qualified_invitees,
       affiliate_reward_rules.reward_type, affiliate_reward_rules.balance_value::double precision,
       affiliate_reward_rules.group_id, COALESCE(g.name, '') AS group_name,
       affiliate_reward_rules.validity_days, affiliate_reward_rules.redeem_expires_in_days,
       affiliate_reward_rules.sort_order, affiliate_reward_rules.created_at,
       affiliate_reward_rules.updated_at
FROM affiliate_reward_rules
LEFT JOIN groups g ON g.id = affiliate_reward_rules.group_id
`+where+`
ORDER BY affiliate_reward_rules.sort_order ASC, affiliate_reward_rules.required_qualified_invitees ASC, affiliate_reward_rules.id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rules := []service.AffiliateRewardRule{}
	for rows.Next() {
		rule, scanErr := scanAffiliateRewardRule(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *affiliateRepository) GetAffiliateRewardRule(ctx context.Context, ruleID int64) (*service.AffiliateRewardRule, error) {
	if ruleID <= 0 {
		return nil, service.ErrAffiliateRewardNotFound
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT id, name, description, enabled, required_qualified_invitees, reward_type,
       balance_value::double precision, group_id,
       COALESCE((SELECT name FROM groups WHERE groups.id = affiliate_reward_rules.group_id), '') AS group_name,
       validity_days, redeem_expires_in_days, sort_order, created_at, updated_at
FROM affiliate_reward_rules
WHERE id = $1
LIMIT 1`, ruleID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, service.ErrAffiliateRewardNotFound
	}
	rule, err := scanAffiliateRewardRule(rows)
	if err != nil {
		return nil, err
	}
	return &rule, rows.Err()
}

func (r *affiliateRepository) SaveAffiliateRewardRule(ctx context.Context, rule service.AffiliateRewardRule) (*service.AffiliateRewardRule, error) {
	var saved *service.AffiliateRewardRule
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		var rows *sql.Rows
		var err error
		if rule.ID > 0 {
			rows, err = txClient.QueryContext(txCtx, `
UPDATE affiliate_reward_rules
SET name = $2,
    description = $3,
    enabled = $4,
    required_qualified_invitees = $5,
    reward_type = $6,
    balance_value = $7,
    group_id = $8,
    validity_days = $9,
    redeem_expires_in_days = $10,
    sort_order = $11,
    updated_at = NOW()
WHERE id = $1
RETURNING id, name, description, enabled, required_qualified_invitees, reward_type,
          balance_value::double precision, group_id,
          COALESCE((SELECT name FROM groups WHERE groups.id = affiliate_reward_rules.group_id), '') AS group_name,
          validity_days, redeem_expires_in_days,
          sort_order, created_at, updated_at`,
				rule.ID, rule.Name, rule.Description, rule.Enabled, rule.RequiredQualifiedInvitees,
				rule.RewardType, rule.BalanceValue, rule.GroupID, rule.ValidityDays,
				rule.RedeemExpiresInDays, rule.SortOrder)
		} else {
			rows, err = txClient.QueryContext(txCtx, `
INSERT INTO affiliate_reward_rules (
    name, description, enabled, required_qualified_invitees, reward_type,
    balance_value, group_id, validity_days, redeem_expires_in_days, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, name, description, enabled, required_qualified_invitees, reward_type,
          balance_value::double precision, group_id,
          COALESCE((SELECT name FROM groups WHERE groups.id = affiliate_reward_rules.group_id), '') AS group_name,
          validity_days, redeem_expires_in_days,
          sort_order, created_at, updated_at`,
				rule.Name, rule.Description, rule.Enabled, rule.RequiredQualifiedInvitees,
				rule.RewardType, rule.BalanceValue, rule.GroupID, rule.ValidityDays,
				rule.RedeemExpiresInDays, rule.SortOrder)
		}
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		if !rows.Next() {
			return service.ErrAffiliateRewardNotFound
		}
		scanned, err := scanAffiliateRewardRule(rows)
		if err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			return err
		}
		saved = &scanned
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *affiliateRepository) DeleteAffiliateRewardRule(ctx context.Context, ruleID int64) error {
	if ruleID <= 0 {
		return service.ErrAffiliateRewardNotFound
	}
	client := clientFromContext(ctx, r.client)
	result, err := client.ExecContext(ctx, "DELETE FROM affiliate_reward_rules WHERE id = $1", ruleID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return service.ErrAffiliateRewardNotFound
	}
	return nil
}

func (r *affiliateRepository) ListAffiliateRewardClaims(ctx context.Context, userID int64) ([]service.AffiliateRewardClaim, error) {
	if userID <= 0 {
		return []service.AffiliateRewardClaim{}, nil
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, `
SELECT arc.id, arc.user_id, arc.rule_id, arc.redeem_code_id, COALESCE(rc.code, ''),
       arc.qualified_invitee_count_snapshot, arc.claimed_at
FROM affiliate_reward_claims arc
LEFT JOIN redeem_codes rc ON rc.id = arc.redeem_code_id
WHERE arc.user_id = $1
ORDER BY arc.claimed_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	claims := []service.AffiliateRewardClaim{}
	for rows.Next() {
		var claim service.AffiliateRewardClaim
		if err := rows.Scan(&claim.ID, &claim.UserID, &claim.RuleID, &claim.RedeemCodeID, &claim.Code, &claim.QualifiedInviteeCountSnapshot, &claim.ClaimedAt); err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	return claims, rows.Err()
}

func (r *affiliateRepository) CreateAffiliateRewardClaimWithCode(ctx context.Context, userID int64, rule service.AffiliateRewardRule, code service.RedeemCode, qualifiedInviteeCount int) (*service.AffiliateRewardClaim, error) {
	if userID <= 0 || rule.ID <= 0 {
		return nil, service.ErrAffiliateRewardInvalid
	}
	if code.Status == "" {
		code.Status = service.StatusUnused
	}
	var claim *service.AffiliateRewardClaim
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		rows, err := txClient.QueryContext(txCtx, `
INSERT INTO redeem_codes (code, type, value, status, notes, expires_at, group_id, validity_days)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id`,
			code.Code, code.Type, code.Value, code.Status, code.Notes, code.ExpiresAt, code.GroupID, code.ValidityDays)
		if err != nil {
			return err
		}
		if !rows.Next() {
			if closeErr := rows.Close(); closeErr != nil {
				return closeErr
			}
			return errors.New("insert affiliate reward redeem code returned no row")
		}
		if err := rows.Scan(&code.ID); err != nil {
			if closeErr := rows.Close(); closeErr != nil {
				return closeErr
			}
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}

		claimRows, err := txClient.QueryContext(txCtx, `
INSERT INTO affiliate_reward_claims (user_id, rule_id, redeem_code_id, qualified_invitee_count_snapshot)
SELECT $1, $2, $3, $4
WHERE COALESCE(NULLIF(BTRIM(COALESCE((SELECT value FROM settings WHERE key = $5), $6)), '')::timestamptz
               > clock_timestamp(), TRUE)
RETURNING id, user_id, rule_id, redeem_code_id, qualified_invitee_count_snapshot, claimed_at`,
			userID, rule.ID, code.ID, qualifiedInviteeCount, service.SettingKeyAffiliateRewardsExpiresAt, service.DefaultAffiliateRewardsExpiresAt)
		if err != nil {
			if isAffiliateRewardUniqueViolation(err) {
				return service.ErrAffiliateRewardAlreadyClaimed
			}
			return err
		}
		defer func() { _ = claimRows.Close() }()
		if !claimRows.Next() {
			if err := claimRows.Err(); err != nil {
				return err
			}
			return service.ErrAffiliateRewardExpired
		}
		var saved service.AffiliateRewardClaim
		if err := claimRows.Scan(&saved.ID, &saved.UserID, &saved.RuleID, &saved.RedeemCodeID, &saved.QualifiedInviteeCountSnapshot, &saved.ClaimedAt); err != nil {
			return err
		}
		if err := claimRows.Err(); err != nil {
			return err
		}
		saved.Code = code.Code
		claim = &saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claim, nil
}

func (r *affiliateRepository) ReconcileAllAffiliateQualifications(ctx context.Context, threshold float64, batchSize int) error {
	if dbent.TxFromContext(ctx) != nil {
		return fmt.Errorf("affiliate qualification full reconcile requires a non-transaction context")
	}
	if threshold <= 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return fmt.Errorf("invalid affiliate qualification threshold")
	}
	if batchSize <= 0 {
		batchSize = 200
	}

	var lastUserID int64
	for {
		client := clientFromContext(ctx, r.client)
		rows, err := client.QueryContext(ctx, `
SELECT user_id
FROM user_affiliates
WHERE inviter_id IS NOT NULL AND user_id > $1
ORDER BY user_id
LIMIT $2`, lastUserID, batchSize)
		if err != nil {
			return fmt.Errorf("list affiliate qualifications for reconcile: %w", err)
		}
		ids := make([]int64, 0, batchSize)
		for rows.Next() {
			var userID int64
			if err := rows.Scan(&userID); err != nil {
				return errors.Join(err, rows.Close())
			}
			ids = append(ids, userID)
		}
		if err := rows.Err(); err != nil {
			return errors.Join(err, rows.Close())
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		for _, userID := range ids {
			if _, err := r.ReconcileInviteeQualification(ctx, userID, threshold); err != nil {
				return fmt.Errorf("reconcile affiliate qualification for user %d: %w", userID, err)
			}
			lastUserID = userID
		}
	}
}

func (r *affiliateRepository) ListAffiliateInviteRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateInviteRecord, int64, error) {
	return r.ListAffiliateInviteRecordsWithQualification(ctx, filter, service.AffiliateQualificationAmountDefault)
}

func (r *affiliateRepository) ListAffiliateInviterSummaries(ctx context.Context, filter service.AffiliateRecordFilter, qualificationAmount float64) ([]service.AffiliateInviterSummary, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "", []string{
		"inviter_email", "inviter_username", "inviter_id::text", "aff_code",
	})
	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"inviter":                 "matched_records.inviter_email",
		"invited_count":           "matched_records.invited_count",
		"qualified_invitee_count": "matched_records.qualified_invitee_count",
		"total_rebate":            "matched_records.total_rebate",
		"available_quota":         "matched_records.available_quota",
		"transferred_amount":      "matched_records.transferred_amount",
		"rebate_record_count":     "matched_records.rebate_record_count",
		"last_invited_at":         "matched_records.last_invited_at",
	}, "matched_records.invited_count", "matched_records.inviter_id")
	resultOrderBy := strings.ReplaceAll(orderBy, "matched_records.", "page_records.")
	args = append(args, qualificationAmount)
	qualificationPlaceholder := "$" + fmt.Sprint(len(args))
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	query := fmt.Sprintf(
		affiliateInviterSummariesSQL,
		qualificationPlaceholder,
		where,
		orderBy,
		"$"+fmt.Sprint(len(args)-1),
		"$"+fmt.Sprint(len(args)),
		resultOrderBy,
	)
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateInviterSummary, 0)
	var total int64
	for rows.Next() {
		var item service.AffiliateInviterSummary
		var hasRecord bool
		if err := rows.Scan(
			&hasRecord,
			&item.InviterID,
			&item.InviterEmail,
			&item.InviterUsername,
			&item.InviterAvatarURL,
			&item.AffCode,
			&item.InvitedCount,
			&item.QualifiedInviteeCount,
			&item.TotalRebate,
			&item.AvailableQuota,
			&item.TransferredAmount,
			&item.RebateRecordCount,
			&item.LastInvitedAt,
			&total,
		); err != nil {
			return nil, 0, err
		}
		if hasRecord {
			items = append(items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) ListAffiliateInviteRecordsWithQualification(ctx context.Context, filter service.AffiliateRecordFilter, qualificationAmount float64) ([]service.AffiliateInviteRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ua.created_at", []string{
		"inviter.email", "inviter.username", "invitee.email", "invitee.username",
		"ua.inviter_id::text", "ua.user_id::text", "inviter_aff.aff_code",
	})

	pageOrderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"inviter":      "matched_records.inviter_email",
		"invitee":      "matched_records.invitee_email",
		"aff_code":     "matched_records.aff_code",
		"total_rebate": "matched_records.total_rebate",
		"created_at":   "matched_records.created_at",
	}, "matched_records.created_at", "matched_records.invitee_id")
	resultOrderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"inviter":      "page_records.inviter_email",
		"invitee":      "page_records.invitee_email",
		"aff_code":     "page_records.aff_code",
		"total_rebate": "page_records.total_rebate",
		"created_at":   "page_records.created_at",
	}, "page_records.created_at", "page_records.invitee_id")
	args = append(args, qualificationAmount)
	qualificationPlaceholder := "$" + fmt.Sprint(len(args))
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	query := fmt.Sprintf(
		affiliateInviteRecordsSQL,
		qualificationPlaceholder,
		where,
		pageOrderBy,
		"$"+fmt.Sprint(len(args)-1),
		"$"+fmt.Sprint(len(args)),
		resultOrderBy,
	)
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateInviteRecord, 0)
	var total int64
	for rows.Next() {
		var item service.AffiliateInviteRecord
		var hasRecord bool
		if err := rows.Scan(
			&hasRecord,
			&item.InviterID,
			&item.InviterEmail,
			&item.InviterUsername,
			&item.InviteeID,
			&item.InviteeEmail,
			&item.InviteeUsername,
			&item.AffCode,
			&item.TotalRebate,
			&item.QualifyingPaymentAmount,
			&item.Qualified,
			&item.QualifiedAt,
			&item.InvitedCount,
			&item.QualifiedInviteeCount,
			&item.CustomRebateRatePercent,
			&item.CreatedAt,
			&total,
		); err != nil {
			return nil, 0, err
		}
		if hasRecord {
			items = append(items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) ListAffiliateRebateRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateRebateRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ual.created_at", []string{
		"inviter.email", "inviter.username", "invitee.email", "invitee.username",
		"po.id::text", "po.out_trade_no", "po.payment_type", "po.status",
	})
	// 返利记录列出累计和退款追回流水：非订单来源的流水没有订单，被邀请人账号
	// 删除后 source_user_id 为 NULL，这两类行都保留。
	baseJoin := `
FROM user_affiliate_ledger ual
JOIN users inviter ON inviter.id = ual.user_id
LEFT JOIN users invitee ON invitee.id = ual.source_user_id
LEFT JOIN payment_orders po ON po.id = ual.source_order_id
WHERE ual.action IN ('accrue', 'refund_clawback', 'manual_refund_clawback')`
	if where != "" {
		where = strings.Replace(where, "WHERE ", " AND ", 1)
	}

	total, err := queryAffiliateRecordCount(ctx, client, "SELECT COUNT(*) "+baseJoin+where, args...)
	if err != nil {
		return nil, 0, err
	}

	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"order":         "po.id",
		"inviter":       "inviter.email",
		"invitee":       "invitee.email",
		"order_amount":  "po.amount",
		"pay_amount":    "po.pay_amount",
		"rebate_amount": "ual.amount",
		"payment_type":  "po.payment_type",
		"order_status":  "po.status",
		"created_at":    "ual.created_at",
	}, "ual.created_at")
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := client.QueryContext(ctx, `
SELECT po.id,
       COALESCE(po.out_trade_no, ''),
       ual.user_id,
       COALESCE(inviter.email, ''),
       COALESCE(inviter.username, ''),
       ual.source_user_id,
       COALESCE(invitee.email, ''),
       COALESCE(invitee.username, ''),
       po.amount::double precision,
       po.pay_amount::double precision,
       ual.amount::double precision,
       COALESCE(po.payment_type, ''),
       COALESCE(po.status, ''),
       ual.created_at
`+baseJoin+where+`
`+orderBy+`
LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateRebateRecord, 0)
	for rows.Next() {
		var item service.AffiliateRebateRecord
		var orderID sql.NullInt64
		var inviteeID sql.NullInt64
		var orderAmount sql.NullFloat64
		var payAmount sql.NullFloat64
		if err := rows.Scan(
			&orderID,
			&item.OutTradeNo,
			&item.InviterID,
			&item.InviterEmail,
			&item.InviterUsername,
			&inviteeID,
			&item.InviteeEmail,
			&item.InviteeUsername,
			&orderAmount,
			&payAmount,
			&item.RebateAmount,
			&item.PaymentType,
			&item.OrderStatus,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.OrderID = nullableInt64Ptr(orderID)
		item.InviteeID = nullableInt64Ptr(inviteeID)
		item.OrderAmount = nullableFloat64Ptr(orderAmount)
		item.PayAmount = nullableFloat64Ptr(payAmount)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) ListAffiliateTransferRecords(ctx context.Context, filter service.AffiliateRecordFilter) ([]service.AffiliateTransferRecord, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildAffiliateRecordWhere(filter, "ual.created_at", []string{
		"u.email", "u.username", "u.id::text",
	})
	baseJoin := `
FROM user_affiliate_ledger ual
JOIN users u ON u.id = ual.user_id
WHERE ual.action IN ('transfer', 'withdraw')`
	if where != "" {
		where = strings.Replace(where, "WHERE ", " AND ", 1)
	}

	total, err := queryAffiliateRecordCount(ctx, client, "SELECT COUNT(*) "+baseJoin+where, args...)
	if err != nil {
		return nil, 0, err
	}

	orderBy := buildAffiliateRecordOrderBy(filter, map[string]string{
		"user":                  "u.email",
		"action":                "ual.action",
		"amount":                "ual.amount",
		"balance_after":         "ual.balance_after",
		"available_quota_after": "ual.aff_quota_after",
		"frozen_quota_after":    "ual.aff_frozen_quota_after",
		"history_quota_after":   "ual.aff_history_quota_after",
		"created_at":            "ual.created_at",
	}, "ual.created_at")
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := client.QueryContext(ctx, `
SELECT ual.id,
       ual.action,
       ual.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ual.amount::double precision,
       ual.balance_after::double precision,
       ual.aff_quota_after::double precision,
       ual.aff_frozen_quota_after::double precision,
       ual.aff_history_quota_after::double precision,
       ual.created_at
`+baseJoin+where+`
`+orderBy+`
LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AffiliateTransferRecord, 0)
	for rows.Next() {
		var item service.AffiliateTransferRecord
		var balanceAfter sql.NullFloat64
		var availableQuotaAfter sql.NullFloat64
		var frozenQuotaAfter sql.NullFloat64
		var historyQuotaAfter sql.NullFloat64
		if err := rows.Scan(
			&item.LedgerID,
			&item.Action,
			&item.UserID,
			&item.UserEmail,
			&item.Username,
			&item.Amount,
			&balanceAfter,
			&availableQuotaAfter,
			&frozenQuotaAfter,
			&historyQuotaAfter,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.BalanceAfter = nullableFloat64Ptr(balanceAfter)
		item.AvailableQuotaAfter = nullableFloat64Ptr(availableQuotaAfter)
		item.FrozenQuotaAfter = nullableFloat64Ptr(frozenQuotaAfter)
		item.HistoryQuotaAfter = nullableFloat64Ptr(historyQuotaAfter)
		item.SnapshotAvailable = balanceAfter.Valid &&
			availableQuotaAfter.Valid &&
			frozenQuotaAfter.Valid &&
			historyQuotaAfter.Valid
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *affiliateRepository) GetAffiliateUserOverview(ctx context.Context, userID int64) (*service.AffiliateUserOverview, error) {
	return r.GetAffiliateUserOverviewWithQualification(ctx, userID, service.AffiliateQualificationAmountDefault)
}

func (r *affiliateRepository) GetAffiliateUserOverviewWithQualification(ctx context.Context, userID int64, qualificationAmount float64) (*service.AffiliateUserOverview, error) {
	if userID <= 0 {
		return nil, service.ErrUserNotFound
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.QueryContext(ctx, affiliateUserOverviewSQL, userID, qualificationAmount)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrUserNotFound
	}

	var overview service.AffiliateUserOverview
	var customRate float64
	var hasCustomRate bool
	if err := rows.Scan(
		&overview.UserID,
		&overview.Email,
		&overview.Username,
		&overview.AffCode,
		&customRate,
		&hasCustomRate,
		&overview.InvitedCount,
		&overview.RebatedInviteeCount,
		&overview.AvailableQuota,
		&overview.HistoryQuota,
		&overview.QualifiedInviteeCount,
	); err != nil {
		return nil, err
	}
	if hasCustomRate {
		overview.RebateRatePercent = customRate
		overview.RebateRateCustom = true
		overview.CustomRebateRatePercent = &customRate
	}
	return &overview, rows.Err()
}

func buildAffiliateRecordWhere(filter service.AffiliateRecordFilter, timeColumn string, searchColumns []string) (string, []any) {
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if filter.StartAt != nil {
		args = append(args, *filter.StartAt)
		clauses = append(clauses, fmt.Sprintf("%s >= $%d", timeColumn, len(args)))
	}
	if filter.EndAt != nil {
		args = append(args, *filter.EndAt)
		clauses = append(clauses, fmt.Sprintf("%s <= $%d", timeColumn, len(args)))
	}
	search := strings.TrimSpace(filter.Search)
	if search != "" && len(searchColumns) > 0 {
		args = append(args, "%"+strings.ToLower(search)+"%")
		parts := make([]string, 0, len(searchColumns))
		for _, col := range searchColumns {
			parts = append(parts, fmt.Sprintf("LOWER(%s) LIKE $%d", col, len(args)))
		}
		clauses = append(clauses, "("+strings.Join(parts, " OR ")+")")
	}
	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func buildAffiliateRecordOrderBy(filter service.AffiliateRecordFilter, sortColumns map[string]string, fallbackColumn string, tieBreakers ...string) string {
	column := sortColumns[filter.SortBy]
	if column == "" {
		column = fallbackColumn
	}
	direction := "DESC"
	if !filter.SortDesc {
		direction = "ASC"
	}
	orderBy := "ORDER BY " + column + " " + direction + " NULLS LAST"
	for _, tieBreaker := range tieBreakers {
		if tieBreaker != "" && tieBreaker != column {
			orderBy += ", " + tieBreaker + " " + direction
		}
	}
	return orderBy
}

func queryAffiliateRecordCount(ctx context.Context, client affiliateQueryExecer, query string, args ...any) (int64, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return 0, rows.Err()
	}
	var total int64
	if err := rows.Scan(&total); err != nil {
		return 0, err
	}
	return total, rows.Err()
}

func scanAffiliateRewardRule(rows *sql.Rows) (service.AffiliateRewardRule, error) {
	var rule service.AffiliateRewardRule
	var groupID sql.NullInt64
	if err := rows.Scan(
		&rule.ID,
		&rule.Name,
		&rule.Description,
		&rule.Enabled,
		&rule.RequiredQualifiedInvitees,
		&rule.RewardType,
		&rule.BalanceValue,
		&groupID,
		&rule.GroupName,
		&rule.ValidityDays,
		&rule.RedeemExpiresInDays,
		&rule.SortOrder,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	); err != nil {
		return service.AffiliateRewardRule{}, err
	}
	if groupID.Valid {
		value := groupID.Int64
		rule.GroupID = &value
	}
	return rule, nil
}

func isAffiliateRewardUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return string(pqErr.Code) == "23505"
	}
	return false
}

func (r *affiliateRepository) withTx(ctx context.Context, fn func(txCtx context.Context, txClient *dbent.Client) error) error {
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return fn(ctx, tx.Client())
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin affiliate transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txCtx := dbent.NewTxContext(ctx, tx)
	if err := fn(txCtx, tx.Client()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit affiliate transaction: %w", err)
	}
	return nil
}

func ensureUserAffiliateWithClient(ctx context.Context, client affiliateQueryExecer, userID int64) (*service.AffiliateSummary, error) {
	summary, err := queryAffiliateByUserID(ctx, client, userID)
	if err == nil {
		return summary, nil
	}
	if !errors.Is(err, service.ErrAffiliateProfileNotFound) {
		return nil, err
	}

	for i := 0; i < affiliateCodeMaxAttempts; i++ {
		code, codeErr := generateAffiliateCode()
		if codeErr != nil {
			return nil, codeErr
		}
		_, insertErr := client.ExecContext(ctx, `
INSERT INTO user_affiliates (user_id, aff_code, created_at, updated_at)
VALUES ($1, $2, NOW(), NOW())
ON CONFLICT (user_id) DO NOTHING`, userID, code)
		if insertErr == nil {
			break
		}
		if isAffiliateUniqueViolation(insertErr) {
			continue
		}
		return nil, insertErr
	}

	return queryAffiliateByUserID(ctx, client, userID)
}

func queryAffiliateByUserID(ctx context.Context, client affiliateQueryExecer, userID int64) (*service.AffiliateSummary, error) {
	rows, err := client.QueryContext(ctx, `
SELECT user_id,
       aff_code,
       aff_code_custom,
       aff_rebate_rate_percent,
       inviter_id,
       aff_count,
       aff_quota::double precision,
       aff_frozen_quota::double precision,
       aff_history_quota::double precision,
       qualifying_payment_amount::double precision,
       qualified_at,
       created_at,
       updated_at
FROM user_affiliates
WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateProfileNotFound
	}

	var out service.AffiliateSummary
	var inviterID sql.NullInt64
	var rebateRate sql.NullFloat64
	if err := rows.Scan(
		&out.UserID,
		&out.AffCode,
		&out.AffCodeCustom,
		&rebateRate,
		&inviterID,
		&out.AffCount,
		&out.AffQuota,
		&out.AffFrozenQuota,
		&out.AffHistoryQuota,
		&out.QualifyingPaymentAmount,
		&out.QualifiedAt,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if inviterID.Valid {
		out.InviterID = &inviterID.Int64
	}
	if rebateRate.Valid {
		v := rebateRate.Float64
		out.AffRebateRatePercent = &v
	}
	return &out, nil
}

func queryAffiliateByCode(ctx context.Context, client affiliateQueryExecer, code string) (*service.AffiliateSummary, error) {
	rows, err := client.QueryContext(ctx, `
SELECT user_id,
       aff_code,
       aff_code_custom,
       aff_rebate_rate_percent,
       inviter_id,
       aff_count,
       aff_quota::double precision,
       aff_frozen_quota::double precision,
       aff_history_quota::double precision,
       qualifying_payment_amount::double precision,
       qualified_at,
       created_at,
       updated_at
FROM user_affiliates
WHERE aff_code = $1
LIMIT 1`, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAffiliateProfileNotFound
	}

	var out service.AffiliateSummary
	var inviterID sql.NullInt64
	var rebateRate sql.NullFloat64
	if err := rows.Scan(
		&out.UserID,
		&out.AffCode,
		&out.AffCodeCustom,
		&rebateRate,
		&inviterID,
		&out.AffCount,
		&out.AffQuota,
		&out.AffFrozenQuota,
		&out.AffHistoryQuota,
		&out.QualifyingPaymentAmount,
		&out.QualifiedAt,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if inviterID.Valid {
		out.InviterID = &inviterID.Int64
	}
	if rebateRate.Valid {
		v := rebateRate.Float64
		out.AffRebateRatePercent = &v
	}
	return &out, nil
}

func queryUserBalance(ctx context.Context, client affiliateQueryExecer, userID int64) (float64, error) {
	rows, err := client.QueryContext(ctx,
		"SELECT balance::double precision FROM users WHERE id = $1 LIMIT 1",
		userID,
	)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, service.ErrUserNotFound
	}
	var balance float64
	if err := rows.Scan(&balance); err != nil {
		return 0, err
	}
	return balance, nil
}

type affiliateTransferSnapshot struct {
	BalanceAfter        float64
	AvailableQuotaAfter float64
	FrozenQuotaAfter    float64
	HistoryQuotaAfter   float64
}

func queryAffiliateTransferSnapshot(ctx context.Context, client affiliateQueryExecer, userID int64) (*affiliateTransferSnapshot, error) {
	rows, err := client.QueryContext(ctx, `
SELECT u.balance::double precision,
       ua.aff_quota::double precision,
       ua.aff_frozen_quota::double precision,
       ua.aff_history_quota::double precision
FROM users u
JOIN user_affiliates ua ON ua.user_id = u.id
WHERE u.id = $1
LIMIT 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("query affiliate transfer snapshot: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrUserNotFound
	}

	var snapshot affiliateTransferSnapshot
	if err := rows.Scan(
		&snapshot.BalanceAfter,
		&snapshot.AvailableQuotaAfter,
		&snapshot.FrozenQuotaAfter,
		&snapshot.HistoryQuotaAfter,
	); err != nil {
		return nil, err
	}
	return &snapshot, rows.Err()
}

func nullableFloat64Ptr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}

func nullableInt64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func generateAffiliateCode() (string, error) {
	buf := make([]byte, affiliateCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate affiliate code: %w", err)
	}
	for i := range buf {
		buf[i] = affiliateCodeCharset[int(buf[i])%len(affiliateCodeCharset)]
	}
	return string(buf), nil
}

func isAffiliateUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return string(pqErr.Code) == "23505"
	}
	return false
}

// UpdateUserAffCode 改写用户的邀请码（自定义专属邀请码）。
// 唯一性冲突返回 ErrAffiliateCodeTaken。
func (r *affiliateRepository) UpdateUserAffCode(ctx context.Context, userID int64, newCode string) error {
	if userID <= 0 {
		return service.ErrUserNotFound
	}
	code := strings.ToUpper(strings.TrimSpace(newCode))
	if code == "" {
		return service.ErrAffiliateCodeInvalid
	}

	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_code = $1,
    aff_code_custom = true,
    updated_at = NOW()
WHERE user_id = $2`, code, userID)
		if err != nil {
			if isAffiliateUniqueViolation(err) {
				return service.ErrAffiliateCodeTaken
			}
			return fmt.Errorf("update aff_code: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return service.ErrUserNotFound
		}
		return nil
	})
}

// ResetUserAffCode 把 aff_code 还原为系统随机码，并清除 aff_code_custom 标记。
func (r *affiliateRepository) ResetUserAffCode(ctx context.Context, userID int64) (string, error) {
	if userID <= 0 {
		return "", service.ErrUserNotFound
	}
	var newCode string
	err := r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		for i := 0; i < affiliateCodeMaxAttempts; i++ {
			candidate, codeErr := generateAffiliateCode()
			if codeErr != nil {
				return codeErr
			}
			res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_code = $1,
    aff_code_custom = false,
    updated_at = NOW()
WHERE user_id = $2`, candidate, userID)
			if err != nil {
				if isAffiliateUniqueViolation(err) {
					continue
				}
				return fmt.Errorf("reset aff_code: %w", err)
			}
			affected, _ := res.RowsAffected()
			if affected == 0 {
				return service.ErrUserNotFound
			}
			newCode = candidate
			return nil
		}
		return fmt.Errorf("reset aff_code: exhausted attempts")
	})
	if err != nil {
		return "", err
	}
	return newCode, nil
}

// SetUserRebateRate 设置或清除用户专属返利比例。ratePercent==nil 表示清除（沿用全局）。
func (r *affiliateRepository) SetUserRebateRate(ctx context.Context, userID int64, ratePercent *float64) error {
	if userID <= 0 {
		return service.ErrUserNotFound
	}
	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		if _, err := ensureUserAffiliateWithClient(txCtx, txClient, userID); err != nil {
			return err
		}
		// nullableArg lets us use a single UPDATE for both "set value" and
		// "clear" cases — database/sql converts nil interface{} to SQL NULL.
		res, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_rebate_rate_percent = $1,
    updated_at = NOW()
WHERE user_id = $2`, nullableArg(ratePercent), userID)
		if err != nil {
			return fmt.Errorf("set aff_rebate_rate_percent: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return service.ErrUserNotFound
		}
		return nil
	})
}

// BatchSetUserRebateRate 批量为多个用户设置专属比例（nil 清除）。
func (r *affiliateRepository) BatchSetUserRebateRate(ctx context.Context, userIDs []int64, ratePercent *float64) error {
	if len(userIDs) == 0 {
		return nil
	}
	return r.withTx(ctx, func(txCtx context.Context, txClient *dbent.Client) error {
		for _, uid := range userIDs {
			if uid <= 0 {
				continue
			}
			if _, err := ensureUserAffiliateWithClient(txCtx, txClient, uid); err != nil {
				return err
			}
		}
		_, err := txClient.ExecContext(txCtx, `
UPDATE user_affiliates
SET aff_rebate_rate_percent = $1,
    updated_at = NOW()
WHERE user_id = ANY($2)`, nullableArg(ratePercent), pq.Array(userIDs))
		if err != nil {
			return fmt.Errorf("batch set aff_rebate_rate_percent: %w", err)
		}
		return nil
	})
}

// nullableArg unwraps a *float64 into an interface{} suitable for SQL parameter
// binding: nil pointer → SQL NULL, non-nil → the float value.
func nullableArg(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableInt64Arg(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

// ListUsersWithCustomSettings 列出有专属配置（自定义码或专属比例）的用户。
//
// 单一查询同时处理"无搜索"与"按邮箱/用户名模糊搜索"：
// 空 search 时拼接出的 LIKE 模式为 "%%"，匹配所有行；非空时按 ILIKE 子串匹配。
// 这避免了为两种情况维护两份 SQL 模板。
func (r *affiliateRepository) ListUsersWithCustomSettings(ctx context.Context, filter service.AffiliateAdminFilter) ([]service.AffiliateAdminEntry, int64, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	likePattern := "%" + strings.TrimSpace(filter.Search) + "%"

	const baseFrom = `
FROM user_affiliates ua
JOIN users u ON u.id = ua.user_id
WHERE (ua.aff_code_custom = true OR ua.aff_rebate_rate_percent IS NOT NULL)
  AND (u.email ILIKE $1 OR u.username ILIKE $1)`

	client := clientFromContext(ctx, r.client)

	total, err := scanInt64(ctx, client, "SELECT COUNT(*)"+baseFrom, likePattern)
	if err != nil {
		return nil, 0, fmt.Errorf("count affiliate admin entries: %w", err)
	}

	listQuery := `
SELECT ua.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.username, ''),
       ua.aff_code,
       ua.aff_code_custom,
       ua.aff_rebate_rate_percent,
       ua.aff_count` + baseFrom + `
ORDER BY ua.updated_at DESC
LIMIT $2 OFFSET $3`

	rows, err := client.QueryContext(ctx, listQuery, likePattern, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list affiliate admin entries: %w", err)
	}
	defer func() { _ = rows.Close() }()

	entries := make([]service.AffiliateAdminEntry, 0)
	for rows.Next() {
		var e service.AffiliateAdminEntry
		var rebate sql.NullFloat64
		if err := rows.Scan(&e.UserID, &e.Email, &e.Username, &e.AffCode,
			&e.AffCodeCustom, &rebate, &e.AffCount); err != nil {
			return nil, 0, err
		}
		if rebate.Valid {
			v := rebate.Float64
			e.AffRebateRatePercent = &v
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

// scanInt64 runs a query expected to return a single int64 column (e.g. COUNT).
func scanInt64(ctx context.Context, client affiliateQueryExecer, query string, args ...any) (int64, error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, nil
	}
	var v int64
	if err := rows.Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}
