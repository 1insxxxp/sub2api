package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Configuration writers exclude check-in transactions while memberships change.
func lockCheckinIdentityConfiguration(ctx context.Context, client *dbent.Client, exclusive bool) error {
	if client.Driver().Dialect() != "postgres" {
		return nil
	}
	query := `SELECT pg_advisory_xact_lock_shared(hashtextextended('checkin-identity-config',0))`
	if exclusive {
		query = `SELECT pg_advisory_xact_lock(hashtextextended('checkin-identity-config',0))`
	}
	_, err := client.ExecContext(ctx, query)
	return err
}

type CheckinIdentityMember struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	GroupID   int64     `json:"group_id"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *CheckinService) ListCheckinIdentityGroups(ctx context.Context, page, size int, search string) ([]CheckinIdentityMember, int64, error) {
	page = max(page, 1)
	if size < 1 || size > 100 {
		size = 20
	}
	search = "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
	const filter = ` FROM checkin_identity_members m JOIN users u ON u.id=m.user_id WHERE u.deleted_at IS NULL AND lower(u.email) LIKE $1`
	rows, err := s.entClient.QueryContext(ctx, `SELECT count(*)`+filter, search)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err = scanRiskRow(rows, &total); err != nil {
		return nil, 0, err
	}
	rows, err = s.entClient.QueryContext(ctx, `SELECT m.user_id,u.email,m.group_id,m.reason,m.created_at`+filter+` ORDER BY m.group_id DESC,m.user_id LIMIT $2 OFFSET $3`, search, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := []CheckinIdentityMember{}
	for rows.Next() {
		var item CheckinIdentityMember
		if err = rows.Scan(&item.UserID, &item.Email, &item.GroupID, &item.Reason, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *CheckinService) SetCheckinIdentityGroup(ctx context.Context, email, relatedEmail string, enabled bool, actorID int64, reason string) error {
	reason = strings.TrimSpace(reason)
	if actorID <= 0 || reason == "" || len(reason) > 1000 || strings.TrimSpace(email) == "" || (enabled && (strings.TrimSpace(relatedEmail) == "" || strings.EqualFold(strings.TrimSpace(email), strings.TrimSpace(relatedEmail)))) {
		return infraerrors.BadRequest("CHECKIN_IDENTITY_INVALID", "请提供两个不同账号、管理员和确认原因")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	if err = lockCheckinIdentityConfiguration(ctx, client, true); err != nil {
		return err
	}
	lookup := func(value string) (int64, int64, error) {
		rows, err := client.QueryContext(ctx, `SELECT u.id,COALESCE(m.group_id,0) FROM users u LEFT JOIN checkin_identity_members m ON m.user_id=u.id WHERE lower(u.email)=lower($1) AND u.deleted_at IS NULL`, strings.TrimSpace(value))
		if err != nil {
			return 0, 0, err
		}
		var id, group int64
		err = scanRiskRow(rows, &id, &group)
		if err == sql.ErrNoRows {
			err = ErrUserNotFound
		}
		return id, group, err
	}
	id, group, err := lookup(email)
	if err != nil {
		return err
	}
	if !enabled {
		result, err := client.ExecContext(ctx, `DELETE FROM checkin_identity_members WHERE user_id=$1`, id)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n > 0 {
			if err = riskAudit(ctx, client, id, "", "", "identity_remove", actorID, reason); err != nil {
				return err
			}
			_, err = client.ExecContext(ctx, `UPDATE checkin_browser_reviews r SET status='observed'
 WHERE r.trigger_reason='confirmed_identity' AND r.status IN ('pending','rejected')
 AND (r.user_id=$1 OR r.user_id IN (SELECT user_id FROM checkin_identity_members WHERE group_id=$2))
 AND NOT EXISTS(SELECT 1 FROM checkin_identity_members me JOIN checkin_identity_members peer ON peer.group_id=me.group_id AND peer.user_id<>me.user_id
 JOIN user_checkins c ON c.user_id=peer.user_id AND c.checkin_date=r.checkin_date WHERE me.user_id=r.user_id)`, id, group)
			if err != nil {
				return err
			}
		}
		return tx.Commit()
	}
	otherID, otherGroup, err := lookup(relatedEmail)
	if err != nil {
		return err
	}
	if group == 0 {
		group = otherGroup
	}
	if group == 0 {
		rows, err := client.QueryContext(ctx, `INSERT INTO checkin_identity_groups DEFAULT VALUES RETURNING id`)
		if err != nil {
			return err
		}
		if err = scanRiskRow(rows, &group); err != nil {
			return err
		}
	}
	// Audit every moved membership, including members of an existing merged group.
	if otherGroup != 0 && otherGroup != group {
		rows, err := client.QueryContext(ctx, `UPDATE checkin_identity_members SET group_id=$1,reason=$2,created_by=$3 WHERE group_id=$4 RETURNING user_id`, group, reason, actorID, otherGroup)
		if err != nil {
			return err
		}
		var moved []int64
		for rows.Next() {
			var member int64
			if err = rows.Scan(&member); err != nil {
				break
			}
			moved = append(moved, member)
		}
		if err == nil {
			err = rows.Err()
		}
		_ = rows.Close()
		if err != nil {
			return err
		}
		for _, member := range moved {
			if err = riskAudit(ctx, client, member, "", "", "identity_merge", actorID, reason); err != nil {
				return err
			}
		}
	}
	for _, member := range []int64{id, otherID} {
		_, err = client.ExecContext(ctx, `INSERT INTO checkin_identity_members(user_id,group_id,reason,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(user_id) DO UPDATE SET group_id=excluded.group_id,reason=excluded.reason,created_by=excluded.created_by`, member, group, reason, actorID)
		if err != nil {
			return err
		}
		if err = riskAudit(ctx, client, member, "", "", "identity_confirm", actorID, reason); err != nil {
			return err
		}
	}
	return tx.Commit()
}
