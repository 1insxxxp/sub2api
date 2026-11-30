package service

import (
	"context"
	"net/netip"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Lock all participants before crediting. Two related accounts may request from
// different IPs today while sharing sufficient history on both IPs.
func lockStrictCheckinRisk(ctx context.Context, client *dbent.Client, userID int64, ip string, now time.Time) error {
	var address any
	if normalized := checkinPublicIP(ip); normalized != "" {
		address = normalized
	}
	rows, err := client.QueryContext(ctx, `WITH peers AS MATERIALIZED (
        SELECT DISTINCT e.user_id FROM account_risk_events e JOIN users u ON u.id=e.user_id AND u.deleted_at IS NULL
        WHERE e.event_type IN ('login','checkin') AND account_risk_public_ip(e.ip_address)=$1::inet
            AND e.created_at >= $2 AND e.created_at <= $3 LIMIT 11
    ) SELECT user_id FROM peers WHERE (SELECT COUNT(*) FROM peers)<=10
    UNION SELECT $4::bigint ORDER BY 1`, address, now.Add(-7*24*time.Hour), now, userID)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			break
		}
		ids = append(ids, id)
	}
	if err == nil {
		err = rows.Err()
	}
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := client.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('checkin-strict-user:' || $1::text,0))`, id); err != nil {
			return err
		}
	}
	return nil
}

// The caller holds the participant and account locks through reward crediting.
func claimStrictCheckin(ctx context.Context, client *dbent.Client, browserHash, date string, userID int64, ip string, now time.Time) (bool, error) {
	rows, err := client.QueryContext(ctx, `SELECT EXISTS(SELECT 1 FROM checkin_browser_whitelist WHERE user_id=$1)
        OR EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='approved')`, userID, date)
	if err != nil {
		return false, err
	}
	var exempt bool
	if err = scanRiskRow(rows, &exempt); err != nil || exempt {
		return false, err
	}

	rows, err = client.QueryContext(ctx, `SELECT inviter.id, COALESCE(u.registration_ip,''), COALESCE(inviter.registration_ip,'')
        FROM user_affiliates aff JOIN users u ON u.id=aff.user_id JOIN users inviter ON inviter.id=aff.inviter_id
        WHERE aff.user_id=$1 AND aff.inviter_id<>$1 AND inviter.deleted_at IS NULL AND u.deleted_at IS NULL`, userID)
	if err != nil {
		return false, err
	}
	var relatedID int64
	var registrationIP, inviterIP string
	if rows.Next() {
		err = rows.Scan(&relatedID, &registrationIP, &inviterIP)
	}
	if err == nil {
		err = rows.Err()
	}
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	if address := checkinPublicIP(registrationIP); relatedID > 0 && address != "" && address == checkinPublicIP(inviterIP) {
		return true, saveCheckinRiskReview(ctx, client, userID, browserHash, date, "pending", "invitation_registration_ip", relatedID)
	}

	ip = checkinPublicIP(ip)
	if ip == "" {
		return false, nil
	}
	// Limit fanout before aggregating dates. An occasional shared IP, or a large
	// shared exit, is evidence for the admin list only.
	rows, err = client.QueryContext(ctx, `WITH activity AS MATERIALIZED (
        SELECT e.user_id, MIN(e.created_at) first_seen, MAX(e.created_at) last_seen,
            COUNT(DISTINCT (e.created_at AT TIME ZONE 'Asia/Shanghai')::date) days
        FROM account_risk_events e JOIN users u ON u.id=e.user_id AND u.deleted_at IS NULL
        WHERE e.event_type IN ('login','checkin') AND account_risk_public_ip(e.ip_address)=$1::inet
            AND e.created_at >= $2 AND e.created_at <= $3
        GROUP BY e.user_id
    ) SELECT COALESCE((SELECT peer.user_id FROM activity me JOIN activity peer ON peer.user_id<>me.user_id
        WHERE me.user_id=$4 AND me.days>=3 AND peer.days>=3
            AND me.last_seen-me.first_seen>=interval '24 hours' AND peer.last_seen-peer.first_seen>=interval '24 hours'
            AND (SELECT COUNT(*) FROM activity)<=10
            AND EXISTS(SELECT 1 FROM user_checkins c WHERE c.user_id=peer.user_id AND c.checkin_date=$5)
        ORDER BY peer.user_id LIMIT 1),0)`, ip, now.Add(-7*24*time.Hour), now, userID, date)
	if err != nil {
		return false, err
	}
	if err = scanRiskRow(rows, &relatedID); err != nil || relatedID == 0 {
		return false, err
	}
	return true, saveCheckinRiskReview(ctx, client, userID, browserHash, date, "pending", "repeated_ip", relatedID)
}

func saveCheckinRiskReview(ctx context.Context, client *dbent.Client, userID int64, browserHash, date, status, trigger string, relatedID int64) error {
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_reviews (user_id,browser_hash,checkin_date,status,trigger_reason,related_user_id)
        VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT(user_id,browser_hash,checkin_date) DO UPDATE
        SET status=excluded.status,trigger_reason=excluded.trigger_reason,related_user_id=excluded.related_user_id
        WHERE checkin_browser_reviews.status='observed' AND excluded.status='pending'`, userID, browserHash, date, status, trigger, relatedID)
	return err
}

func checkinReviewError(ctx context.Context, client *dbent.Client, userID int64, date string, rejected bool) error {
	status := "pending"
	if rejected {
		status = "rejected"
	}
	// A concurrent admin decision can change status after the initial check.
	// Preserve the recorded reason and return a review message in that case.
	rows, err := client.QueryContext(ctx, `SELECT COALESCE((SELECT trigger_reason FROM checkin_browser_reviews
        WHERE user_id=$1 AND checkin_date=$2 ORDER BY CASE WHEN status=$3 THEN 0 ELSE 1 END,browser_hash LIMIT 1),'browser')`, userID, date, status)
	if err != nil {
		return err
	}
	var trigger string
	if err = scanRiskRow(rows, &trigger); err != nil {
		return err
	}
	code, message := "", ""
	switch trigger {
	case "invitation_registration_ip":
		code = "CHECKIN_INVITATION_IP_REVIEW"
		message = "当前账号与邀请人使用相同注册IP，已触发签到防刷审核"
	case "repeated_ip":
		code = "CHECKIN_SHARED_IP_REVIEW"
		message = "近7天内当前账号与其他账号持续共用登录或签到IP，且关联账号今天已领取奖励，已触发签到防刷审核"
	default:
		if rejected {
			return ErrCheckinReviewRejected
		}
		return ErrCheckinReviewRequired
	}
	if rejected {
		return infraerrors.Forbidden(code+"_REJECTED", message+"，本次审核未通过，奖励未发放，如有疑问请联系客服复核")
	}
	return infraerrors.Forbidden(code+"_REQUIRED", message+"，本次奖励暂未发放，请联系客服审核")
}

func checkinPublicIP(value string) string {
	address, err := netip.ParseAddr(sanitizeAuthSourceIP(value))
	if err != nil {
		return ""
	}
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(address) || netip.MustParsePrefix("0.0.0.0/8").Contains(address) ||
		netip.MustParsePrefix("240.0.0.0/4").Contains(address) {
		return ""
	}
	return address.String()
}
