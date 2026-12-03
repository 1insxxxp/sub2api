//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func newCheckinWhitelistRewardTestService(t *testing.T) (*CheckinService, *dbent.Client, int64) {
	t.Helper()
	client := newCheckinServiceTestClient(t)
	_, err := client.ExecContext(context.Background(), `
 CREATE TABLE checkin_browser_whitelist(user_id BIGINT PRIMARY KEY,created_by BIGINT,reason TEXT);
 CREATE TABLE checkin_browser_reviews(user_id BIGINT,browser_hash TEXT,checkin_date TEXT,status TEXT,reviewed_at TIMESTAMP,reviewed_by BIGINT,reason TEXT);
 CREATE TABLE checkin_risk_rewards(user_id BIGINT,checkin_date TEXT,snapshot TEXT,settled_at TIMESTAMP,PRIMARY KEY(user_id,checkin_date));
 CREATE TABLE checkin_browser_audit(user_id BIGINT,browser_hash TEXT,checkin_date TEXT,action TEXT,actor_id BIGINT,reason TEXT);`)
	require.NoError(t, err)
	user := createCheckinTestUser(t, context.Background(), client, "independent@example.com", 10)
	svc := NewCheckinService(client, nil, nil)
	svc.now = func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) }
	return svc, client, user.ID
}

func TestCheckinWhitelistSettlesSavedRewardsAndResolvesReviews(t *testing.T) {
	ctx := context.Background()
	svc, client, userID := newCheckinWhitelistRewardTestService(t)
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status)
 VALUES($1,'first','2026-12-01','pending'),($1,'second','2026-12-01','pending'),
 ($1,'third','2026-12-02','rejected'),($1,'fourth','2026-12-03','observed'),
 ($1,'legacy','2026-11-01','pending'),($1,'observation','2026-11-02','observed'),
 ($1,'approved','2026-11-03','approved'),(999,'other','2026-12-01','pending')`, userID)
	require.NoError(t, err)
	snapshot := checkinRiskRewardSnapshot{Calculation: checkinRewardCalculation{BaseReward: 1.5, TotalReward: 1.5}, StreakDay: 1, LotteryAttempts: 2}
	for _, date := range []string{"2026-12-01", "2026-12-02", "2026-12-03"} {
		require.NoError(t, saveCheckinRiskReward(ctx, client, userID, date, snapshot))
	}
	for range 2 {
		require.NoError(t, svc.SetBrowserWhitelist(ctx, "independent@example.com", true, userID, ""))
	}
	user, err := client.User.Get(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, 14.5, user.Balance)
	records, err := client.UserCheckin.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, records, 3)
	for _, record := range records {
		require.Equal(t, 1.5, record.TotalRewardAmount)
		require.Equal(t, 2, record.LotteryAttemptsReward)
		require.Contains(t, []string{"2026-12-01", "2026-12-02", "2026-12-03"}, record.CheckinDate)
	}
	count, err := client.RedeemCode.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 3, count)
	count, err = client.LotteryAttemptLedger.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 3, count)
	rows, err := client.QueryContext(ctx, `SELECT
 (SELECT count(*) FROM checkin_browser_reviews WHERE user_id=$1 AND status='pending'),
 (SELECT count(*) FROM checkin_browser_reviews WHERE user_id=$1 AND status='approved'),
 (SELECT count(*) FROM checkin_browser_reviews WHERE user_id=$1 AND status='observed'),
 (SELECT count(*) FROM checkin_risk_rewards WHERE user_id=$1 AND settled_at IS NOT NULL),
 (SELECT count(*) FROM checkin_browser_audit WHERE user_id=$1 AND action='approved'),
 (SELECT count(*) FROM checkin_browser_audit WHERE user_id=$1 AND action='whitelist_add'),
 (SELECT count(*) FROM checkin_browser_reviews WHERE user_id=999 AND status='pending')`, userID)
	require.NoError(t, err)
	var pending, approved, observed, settled, approvals, whitelistAdds, others int
	require.NoError(t, scanRiskRow(rows, &pending, &approved, &observed, &settled, &approvals, &whitelistAdds, &others))
	require.Equal(t, []int{0, 6, 1, 3, 5, 1, 1}, []int{pending, approved, observed, settled, approvals, whitelistAdds, others})
}

func TestCheckinWhitelistRepairsExistingExemptionWithoutDoubleCrediting(t *testing.T) {
	ctx := context.Background()
	svc, client, userID := newCheckinWhitelistRewardTestService(t)
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_whitelist VALUES($1,$1,'previous verification');
 INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status) VALUES($1,'browser','2026-12-03','pending')`, userID)
	require.NoError(t, err)
	snapshot := checkinRiskRewardSnapshot{Calculation: checkinRewardCalculation{BaseReward: 1, TotalReward: 1}, StreakDay: 1}
	require.NoError(t, saveCheckinRiskReward(ctx, client, userID, "2026-12-03", snapshot))
	_, err = svc.creditCheckinReward(ctx, client, userID, "2026-12-03", snapshot)
	require.NoError(t, err)
	require.NoError(t, svc.SetBrowserWhitelist(ctx, "independent@example.com", true, userID, ""))
	user, err := client.User.Get(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, 11.0, user.Balance)
	rows, err := client.QueryContext(ctx, `SELECT status FROM checkin_browser_reviews WHERE user_id=$1`, userID)
	require.NoError(t, err)
	var status string
	require.NoError(t, scanRiskRow(rows, &status))
	require.Equal(t, "approved", status)
}

func TestCheckinWhitelistRewardAndReviewsRollbackTogether(t *testing.T) {
	ctx := context.Background()
	svc, client, userID := newCheckinWhitelistRewardTestService(t)
	_, err := client.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status) VALUES($1,'browser','2026-12-03','pending');
 CREATE TRIGGER fail_review_audit BEFORE INSERT ON checkin_browser_audit WHEN NEW.action='approved' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`, userID)
	require.NoError(t, err)
	snapshot := checkinRiskRewardSnapshot{Calculation: checkinRewardCalculation{TotalReward: 2}, StreakDay: 1, LotteryAttempts: 2}
	require.NoError(t, saveCheckinRiskReward(ctx, client, userID, "2026-12-03", snapshot))
	require.ErrorContains(t, svc.SetBrowserWhitelist(ctx, "independent@example.com", true, userID, "verified"), "audit unavailable")
	user, err := client.User.Get(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, 10.0, user.Balance)
	count, err := client.UserCheckin.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
	count, err = client.RedeemCode.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
	count, err = client.LotteryAttemptLedger.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
	rows, err := client.QueryContext(ctx, `SELECT
 (SELECT count(*) FROM checkin_browser_whitelist),
 (SELECT count(*) FROM checkin_browser_reviews WHERE status='pending'),
 (SELECT count(*) FROM checkin_risk_rewards WHERE settled_at IS NOT NULL),
 (SELECT count(*) FROM checkin_browser_audit)`)
	require.NoError(t, err)
	var whitelist, pending, settled, audits int
	require.NoError(t, scanRiskRow(rows, &whitelist, &pending, &settled, &audits))
	require.Equal(t, []int{0, 1, 0, 0}, []int{whitelist, pending, settled, audits})
}
