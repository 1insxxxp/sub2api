package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// scanRiskRow closes the Ent client's database rows before returning to the transaction.
func scanRiskRow(rows *sql.Rows, dest ...any) error {
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		return rows.Scan(dest...)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return sql.ErrNoRows
}

func riskAudit(ctx context.Context, client *dbent.Client, userID int64, browserHash, date, action string, actorID int64, reason string) error {
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_audit (user_id,browser_hash,checkin_date,action,actor_id,reason) VALUES ($1,$2,$3,$4,$5,$6)`, userID, browserHash, date, action, actorID, reason)
	return err
}

func (s *CheckinService) SetBrowserWhitelist(ctx context.Context, email string, enabled bool, actorID int64, reason string) error {
	reason = strings.TrimSpace(reason)
	if actorID <= 0 || len(reason) > 1000 {
		return infraerrors.BadRequest("CHECKIN_BROWSER_WHITELIST_INVALID", "管理员无效或操作原因超过长度限制")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	rows, err := client.QueryContext(ctx, `SELECT id FROM users WHERE lower(email)=lower($1) AND deleted_at IS NULL`, strings.TrimSpace(email))
	if err != nil {
		return err
	}
	var userID int64
	if err = scanRiskRow(rows, &userID); errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return err
	}
	if client.Driver().Dialect() == "postgres" {
		if _, err = client.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended('checkin-identity-config',0))`); err != nil {
			return err
		}
		if _, err = client.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('onsite-trial-eligibility',0))`); err != nil {
			return err
		}
		if err = lockStrictCheckinRisk(ctx, client, userID, "", s.now()); err != nil {
			return err
		}
		rows, err = client.QueryContext(ctx, `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL FOR NO KEY UPDATE`, userID)
		if err != nil {
			return err
		}
		if err = scanRiskRow(rows, &userID); errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
	}
	action := "whitelist_remove"
	var result sql.Result
	if enabled {
		if client.Driver().Dialect() == "postgres" {
			_, err = client.ExecContext(ctx, `INSERT INTO trial_independent_pairs(user_id,peer_id)
 SELECT DISTINCT LEAST(a.user_id,(p->>'user_id')::bigint),GREATEST(a.user_id,(p->>'user_id')::bigint)
 FROM onsite_trial_applications a CROSS JOIN LATERAL jsonb_array_elements(a.related_accounts) p
 JOIN users u ON u.id=(p->>'user_id')::bigint
 WHERE a.user_id=$1 AND a.user_id<>u.id ON CONFLICT DO NOTHING`, userID)
			if err != nil {
				return err
			}
		}
		action = "whitelist_add"
		result, err = client.ExecContext(ctx, `INSERT INTO checkin_browser_whitelist (user_id,created_by,reason) VALUES ($1,$2,$3) ON CONFLICT (user_id) DO NOTHING`, userID, actorID, reason)
	} else {
		if client.Driver().Dialect() == "postgres" {
			if _, err = client.ExecContext(ctx, `DELETE FROM trial_independent_pairs WHERE user_id=$1 OR peer_id=$1`, userID); err != nil {
				return err
			}
		}
		result, err = client.ExecContext(ctx, `DELETE FROM checkin_browser_whitelist WHERE user_id=$1`, userID)
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n > 0 {
		if err = riskAudit(ctx, client, userID, "", "", action, actorID, reason); err != nil {
			return err
		}
	}
	if enabled {
		if err = s.approveWhitelistedCheckinReviews(ctx, client, userID, actorID, reason); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if enabled {
		s.invalidateBalanceCaches(ctx, userID)
	}
	return nil
}

func (s *CheckinService) approveWhitelistedCheckinReviews(ctx context.Context, client *dbent.Client, userID, actorID int64, reason string) error {
	rows, err := client.QueryContext(ctx, `UPDATE checkin_browser_reviews
 SET status='approved',reviewed_at=CURRENT_TIMESTAMP,reviewed_by=$2,reason=$3
 WHERE user_id=$1 AND (status IN ('pending','rejected') OR (status='observed' AND EXISTS(
 SELECT 1 FROM checkin_risk_rewards reward WHERE reward.user_id=$1
 AND reward.checkin_date=checkin_browser_reviews.checkin_date AND reward.settled_at IS NULL)))
 RETURNING browser_hash,checkin_date`, userID, actorID, reason)
	if err != nil {
		return err
	}
	type reviewKey struct{ browserHash, date string }
	var reviews []reviewKey
	for rows.Next() {
		var review reviewKey
		if err = rows.Scan(&review.browserHash, &review.date); err != nil {
			_ = rows.Close()
			return err
		}
		reviews = append(reviews, review)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	rows, err = client.QueryContext(ctx, `SELECT checkin_date FROM checkin_risk_rewards WHERE user_id=$1 AND settled_at IS NULL ORDER BY checkin_date`, userID)
	if err != nil {
		return err
	}
	var dates []string
	for rows.Next() {
		var date string
		if err = rows.Scan(&date); err != nil {
			_ = rows.Close()
			return err
		}
		dates = append(dates, date)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, date := range dates {
		snapshot, err := loadCheckinRiskReward(ctx, client, userID, date)
		if err != nil {
			return err
		}
		if snapshot != nil {
			if err = s.settleCheckinRiskReward(ctx, client, userID, date, *snapshot); err != nil {
				return err
			}
		}
	}
	for _, review := range reviews {
		if err = riskAudit(ctx, client, userID, review.browserHash, review.date, "approved", actorID, reason); err != nil {
			return err
		}
	}
	return nil
}

type CheckinBrowserWhitelistEntry struct {
	Email     string    `json:"email"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *CheckinService) ListBrowserWhitelist(ctx context.Context, page, pageSize int, search string) ([]CheckinBrowserWhitelistEntry, int64, error) {
	search = "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
	const filter = ` FROM checkin_browser_whitelist w JOIN users u ON u.id=w.user_id WHERE lower(u.email) LIKE $1`
	rows, err := s.entClient.QueryContext(ctx, `SELECT count(*)`+filter, search)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err = scanRiskRow(rows, &total); err != nil {
		return nil, 0, err
	}
	rows, err = s.entClient.QueryContext(ctx, `SELECT u.email,w.reason,w.created_at`+filter+` ORDER BY w.created_at DESC,w.user_id LIMIT $2 OFFSET $3`, search, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := []CheckinBrowserWhitelistEntry{}
	for rows.Next() {
		var item CheckinBrowserWhitelistEntry
		if err = rows.Scan(&item.Email, &item.Reason, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}
