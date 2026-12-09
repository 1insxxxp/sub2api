package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// TrialClaimStatusError is called only after committing the application so an
// operator/bot cannot lose a pending review by rolling its transaction back.
func TrialClaimStatusError(status string) error {
	switch status {
	case "pending":
		return infraerrors.Conflict("TRIAL_REVIEW_REQUIRED", "试吃申请已转人工审核，请等待管理员处理，无需重复申请")
	case "rejected":
		return infraerrors.Conflict("TRIAL_REJECTED", "试吃申请未通过审核，请联系管理员复核")
	default:
		return nil
	}
}

// ClaimSupportTrialForOperator uses evidence belonging to the target user, never
// the operator's browser or server IP. It must precede the target wallet lock.
func ClaimSupportTrialForOperator(ctx context.Context, tx TrialSQLExecutor, userID, actorID int64) (*OnsiteSupportStatus, error) {
	var browser CheckinBrowser
	err := trialQueryRow(ctx, tx, `SELECT COALESCE((SELECT browser_hash FROM account_risk_events
 WHERE user_id=$1 AND browser_hash<>'' ORDER BY created_at DESC,id DESC LIMIT 1),''),
 COALESCE((SELECT registration_ip FROM users WHERE id=$1),'')`, []any{userID}, &browser.Hash, &browser.IP)
	if err != nil {
		return nil, err
	}
	browser.CookiePresent = browser.Hash != ""
	return claimSupportTrial(ctx, tx, userID, actorID, browser)
}

func trialAbuseEvidenceItems(ctx context.Context, q TrialSQLExecutor, userID, peerID int64, code string, now time.Time) ([]RiskEvidenceItem, error) {
	var mineAt, peerAt time.Time
	var ip string
	err := trialQueryRow(ctx, q, `SELECT mine.created_at,peer.created_at,COALESCE(host(account_risk_public_ip(mine.registration_ip)),'')
 FROM users mine JOIN users peer ON peer.id=$2 WHERE mine.id=$1`, []any{userID, peerID}, &mineAt, &peerAt, &ip)
	if err != nil {
		return nil, err
	}
	items := []RiskEvidenceItem{
		{Kind: "registered_at", Value: mineAt.Format(time.RFC3339), UserID: userID},
		{Kind: "registered_at", Value: peerAt.Format(time.RFC3339), UserID: peerID},
	}
	var activityAt *time.Time
	if err := trialQueryRow(ctx, q, `SELECT COALESCE(granted_at,created_at) FROM onsite_trial_applications WHERE user_id=$1`, []any{peerID}, &activityAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if activityAt != nil {
		items = append(items, RiskEvidenceItem{Kind: "claimed_at", Value: activityAt.Format(time.RFC3339), UserID: peerID})
	}
	switch code {
	case "registration_ip_24h", "registration_burst":
		items = append(items, RiskEvidenceItem{Kind: "registration_ip", Value: ip})
		window := 24 * time.Hour
		if code == "registration_burst" {
			window = 30 * time.Minute
		}
		items = append(items, RiskEvidenceItem{Kind: "window_start", Value: now.Add(-window).Format(time.RFC3339)})
	case "usage_ip_association", "usage_ip_shared":
		rows, err := q.QueryContext(ctx, `SELECT DISTINCT host(account_risk_public_ip(a.ip_address))
 FROM account_risk_usage_ips a JOIN account_risk_usage_ips b
 ON account_risk_public_ip(a.ip_address)=account_risk_public_ip(b.ip_address)
 WHERE a.user_id=$1 AND b.user_id=$2 AND account_risk_public_ip(a.ip_address) IS NOT NULL
 AND a.bucket>=date_trunc('hour',$3::timestamptz-INTERVAL '7 days') AND b.bucket>=date_trunc('hour',$3::timestamptz-INTERVAL '7 days')
 AND a.last_seen_at>$3::timestamptz-INTERVAL '7 days' AND b.last_seen_at>$3::timestamptz-INTERVAL '7 days'
 ORDER BY 1`, userID, peerID, now)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var sharedIP string
			if err := rows.Scan(&sharedIP); err != nil {
				return nil, err
			}
			items = append(items, RiskEvidenceItem{Kind: "usage_ip", Value: sharedIP})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		items = append(items, RiskEvidenceItem{Kind: "window_start", Value: now.Add(-7 * 24 * time.Hour).Format(time.RFC3339)})
	}
	return items, nil
}
