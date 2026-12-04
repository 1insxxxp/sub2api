package service

import (
	"context"
	"encoding/json"
	"net/netip"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

func lockStrictCheckinRisk(ctx context.Context, client *dbent.Client, userID int64, _ string, _ time.Time) error {
	if err := lockCheckinIdentityConfiguration(ctx, client, false); err != nil {
		return err
	}
	rows, err := client.QueryContext(ctx, `SELECT COALESCE((SELECT group_id FROM checkin_identity_members WHERE user_id=$1),0)`, userID)
	if err != nil {
		return err
	}
	var group int64
	if err = scanRiskRow(rows, &group); err != nil || group == 0 {
		return err
	}
	_, err = client.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('checkin-identity-group:' || $1::text,0))`, group)
	return err
}

// Confirmed identity groups supplement the configurable association policy.
func claimStrictCheckin(ctx context.Context, client *dbent.Client, browserHash, date string, userID int64, _ string, now time.Time) (bool, error) {
	rows, err := client.QueryContext(ctx, `SELECT EXISTS(SELECT 1 FROM checkin_browser_whitelist WHERE user_id=$1)
 OR EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='approved')`, userID, date)
	if err != nil {
		return false, err
	}
	var exempt bool
	if err = scanRiskRow(rows, &exempt); err != nil || exempt {
		return false, err
	}
	rules, err := loadStrictCheckinEvidence(ctx, client, userID, date)
	if err != nil || len(rules) == 0 {
		return false, err
	}
	evidence := newRiskReviewEvidence(now)
	evidence.Rules = rules
	return true, saveCheckinRiskReview(ctx, client, userID, browserHash, date, "pending", "confirmed_identity", rules[0].RelatedUserID, evidence)
}

func loadStrictCheckinEvidence(ctx context.Context, client checkinAssociationQuerier, userID int64, date string) ([]RiskEvidenceRule, error) {
	rows, err := client.QueryContext(ctx, `SELECT peer.user_id,u.email,me.group_id FROM checkin_identity_members me
 JOIN checkin_identity_members peer ON peer.group_id=me.group_id AND peer.user_id<>me.user_id
 JOIN users u ON u.id=peer.user_id AND u.deleted_at IS NULL
 JOIN user_checkins c ON c.user_id=peer.user_id AND c.checkin_date=$2
 WHERE me.user_id=$1 ORDER BY peer.user_id`, userID, date)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rules := make([]RiskEvidenceRule, 0)
	for rows.Next() {
		var relatedID, groupID int64
		var relatedEmail string
		if err := rows.Scan(&relatedID, &relatedEmail, &groupID); err != nil {
			return nil, err
		}
		rules = append(rules, RiskEvidenceRule{
			Code: "confirmed_identity", RelatedUserID: relatedID, RelatedEmail: relatedEmail,
			RelatedStatus: "checkin_awarded", RelatedDate: date,
			Items: []RiskEvidenceItem{{Kind: "confirmed_identity", Value: strconv.FormatInt(groupID, 10)}},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return rules, nil
}

func saveCheckinRiskReview(ctx context.Context, client *dbent.Client, userID int64, browserHash, date, status, trigger string, relatedID int64, evidence *RiskReviewEvidence) error {
	raw, err := json.Marshal(evidence)
	if err != nil {
		return err
	}
	_, err = client.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status,trigger_reason,related_user_id,risk_evidence)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,browser_hash,checkin_date) DO UPDATE
 SET status=excluded.status,trigger_reason=excluded.trigger_reason,related_user_id=excluded.related_user_id,risk_evidence=excluded.risk_evidence
 WHERE checkin_browser_reviews.status='observed' AND excluded.status='pending'`, userID, browserHash, date, status, trigger, relatedID, string(raw))
	return err
}

// Keep detailed risk evidence in administrator review records only.
func checkinReviewError(_ context.Context, _ *dbent.Client, _ int64, _ string, rejected bool) error {
	if rejected {
		return ErrCheckinReviewRejected
	}
	return ErrCheckinReviewRequired
}

func checkinPublicIP(value string) string {
	address, err := netip.ParseAddr(sanitizeAuthSourceIP(value))
	if err != nil {
		return ""
	}
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(address) || netip.MustParsePrefix("0.0.0.0/8").Contains(address) || netip.MustParsePrefix("240.0.0.0/4").Contains(address) {
		return ""
	}
	return address.String()
}
