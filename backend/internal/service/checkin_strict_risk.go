package service

import (
	"context"
	"net/netip"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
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
func claimStrictCheckin(ctx context.Context, client *dbent.Client, browserHash, date string, userID int64, _ string, _ time.Time) (bool, error) {
	rows, err := client.QueryContext(ctx, `SELECT EXISTS(SELECT 1 FROM checkin_browser_whitelist WHERE user_id=$1)
 OR EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='approved')`, userID, date)
	if err != nil {
		return false, err
	}
	var exempt bool
	if err = scanRiskRow(rows, &exempt); err != nil || exempt {
		return false, err
	}
	rows, err = client.QueryContext(ctx, `SELECT COALESCE((SELECT peer.user_id FROM checkin_identity_members me
 JOIN checkin_identity_members peer ON peer.group_id=me.group_id AND peer.user_id<>me.user_id
 JOIN users u ON u.id=peer.user_id AND u.deleted_at IS NULL
 JOIN user_checkins c ON c.user_id=peer.user_id AND c.checkin_date=$2
 WHERE me.user_id=$1 ORDER BY peer.user_id LIMIT 1),0)`, userID, date)
	if err != nil {
		return false, err
	}
	var relatedID int64
	if err = scanRiskRow(rows, &relatedID); err != nil || relatedID == 0 {
		return false, err
	}
	return true, saveCheckinRiskReview(ctx, client, userID, browserHash, date, "pending", "confirmed_identity", relatedID)
}

func saveCheckinRiskReview(ctx context.Context, client *dbent.Client, userID int64, browserHash, date, status, trigger string, relatedID int64) error {
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status,trigger_reason,related_user_id)
 VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(user_id,browser_hash,checkin_date) DO UPDATE
 SET status=excluded.status,trigger_reason=excluded.trigger_reason,related_user_id=excluded.related_user_id
 WHERE checkin_browser_reviews.status='observed' AND excluded.status='pending'`, userID, browserHash, date, status, trigger, relatedID)
	return err
}

func checkinReviewError(ctx context.Context, client *dbent.Client, userID int64, date string, rejected bool) error {
	status := "pending"
	if rejected {
		status = "rejected"
	}
	rows, err := client.QueryContext(ctx, `SELECT COALESCE((SELECT trigger_reason FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2
 AND (trigger_reason IN ('browser','confirmed_identity') OR trigger_reason LIKE 'association_%') ORDER BY CASE WHEN status=$3 THEN 0 ELSE 1 END,browser_hash LIMIT 1),'browser')`, userID, date, status)
	if err != nil {
		return err
	}
	var trigger string
	if err = scanRiskRow(rows, &trigger); err != nil {
		return err
	}
	if trigger == "confirmed_identity" {
		if rejected {
			return infraerrors.Forbidden("CHECKIN_CONFIRMED_IDENTITY_REVIEW_REJECTED", "管理员确认的关联账号组今天已有账号领取签到奖励，本次审核未通过，奖励未发放，如有疑问请联系客服复核")
		}
		return infraerrors.Forbidden("CHECKIN_CONFIRMED_IDENTITY_REVIEW_REQUIRED", "管理员确认的关联账号组今天已有账号领取签到奖励，本次奖励暂未发放，请联系客服审核")
	}
	if strings.HasPrefix(trigger, "association_") {
		labels := []string{}
		for _, kind := range strings.Split(strings.TrimPrefix(trigger, "association_"), "_") {
			switch kind {
			case "browser":
				labels = append(labels, "浏览器关联")
			case "ip":
				labels = append(labels, "IP 关联")
			case "invitation":
				labels = append(labels, "直接邀请关系")
			}
		}
		message := "关联账号今天已领取签到奖励，本次命中" + strings.Join(labels, "、") + "，奖励暂未发放，请联系客服审核"
		code := "CHECKIN_ASSOCIATION_REVIEW_REQUIRED"
		if rejected {
			message = "关联账号今天已领取签到奖励，本次命中" + strings.Join(labels, "、") + "，审核未通过，奖励未发放，如有疑问请联系客服复核"
			code = "CHECKIN_ASSOCIATION_REVIEW_REJECTED"
		}
		return infraerrors.Forbidden(code, message)
	}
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
