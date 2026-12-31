//go:build unit && integration

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

type strictAwardTestRepository struct {
	*checkinSettingRepoStub
	client *dbent.Client
}

func (r *strictAwardTestRepository) WithCheckinCampaignConfigReadTx(ctx context.Context, fn func(*dbent.Client, SettingRepository) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx.Client(), r); err != nil {
		return err
	}
	return tx.Commit()
}

func TestStrictCheckinConcurrentAward(t *testing.T) {
	t.Run("shared network permits independent users", func(t *testing.T) { testStrictCheckinConcurrentAward(t, false) })
	t.Run("confirmed group permits one reward", func(t *testing.T) { testStrictCheckinConcurrentAward(t, true) })
}

func testStrictCheckinConcurrentAward(t *testing.T, differentIPs bool) {
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires an isolated PostgreSQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })
	schema := fmt.Sprintf("test_strict_award_%d", time.Now().UnixNano())
	_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE") })
	db, err := sql.Open("postgres", dsn+" search_path="+schema)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })
	require.NoError(t, client.Schema.Create(ctx))
	_, err = db.ExecContext(ctx, "CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT)")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "CREATE TABLE onsite_trial_applications(user_id BIGINT,related_accounts JSONB DEFAULT '[]',updated_at TIMESTAMPTZ DEFAULT NOW())")
	require.NoError(t, err)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql", "281_account_risk_public_ip_safe_parse.sql", "291_checkin_review_evidence.sql", "294_trial_independent_pairs.sql"} {
		data, err := os.ReadFile("../../migrations/" + file)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, string(data))
		require.NoError(t, err)
	}
	repo := &strictAwardTestRepository{checkinSettingRepoStub: newCheckinSettingRepoStub(), client: client}
	rewardConfig := CheckinConfig{
		Enabled:           true,
		StreakRewardEndAt: time.Now().AddDate(1, 0, 0).Format(time.RFC3339),
		StreakEnabled:     true,
		StreakRules:       []CheckinStreakRule{{Day: 1, LotteryAttempts: 2}},
	}
	setCheckinConfig(t, repo.checkinSettingRepoStub, rewardConfig)
	rewardData, err := json.Marshal(rewardConfig)
	require.NoError(t, err)
	repo.values[SettingKeyCheckinRewardConfig] = string(rewardData)
	repo.values[SettingKeyCheckinEnabled] = "true"
	repo.values[SettingKeyCheckinMinTotalUsageUSD] = "0"
	repo.values[SettingKeyCheckinMinTotalRechargeUSD] = "0"
	repo.values[checkinModeKey] = "strict"
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	now := time.Now()
	svc.now = func() time.Time { return now }
	svc.rewardRoll = func() float64 { return 0 }
	first := createCheckinTestUser(t, ctx, client, "strict-first@example.org", 0)
	second := createCheckinTestUser(t, ctx, client, "strict-second@example.org", 0)
	createCheckinUsageAt(t, ctx, client, first.ID, "spend-first", 1, svc.now().Add(-24*time.Hour))
	createCheckinUsageAt(t, ctx, client, second.ID, "spend-second", 1, svc.now().Add(-24*time.Hour))
	_, err = db.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
	SELECT id,'login','9.9.9.9',$1::timestamptz-n*interval '1 day' FROM (VALUES($2::bigint),($3::bigint)) u(id) CROSS JOIN generate_series(0,2) n`, now.Add(-time.Minute), first.ID, second.ID)
	require.NoError(t, err)
	if differentIPs {
		_, err = db.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
		SELECT user_id,event_type,'8.8.4.4',created_at FROM account_risk_events`)
		require.NoError(t, err)
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, first.Email, second.Email, true, first.ID, "confirmed by admin"))
	}
	start := make(chan struct{})
	errs := make([]error, 2)
	ids := []int64{first.ID, second.ID}
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i int, id int64) {
			defer wg.Done()
			<-start
			ip := "9.9.9.9"
			if differentIPs && i == 1 {
				ip = "8.8.4.4"
			}
			_, errs[i] = svc.CheckinWithBrowser(ctx, id, CheckinBrowser{Hash: fmt.Sprintf("strict-browser-%d", id), CookiePresent: true, IP: ip})
		}(i, id)
	}
	close(start)
	wg.Wait()
	held := 0
	for i, err := range errs {
		if err != nil {
			require.ErrorContains(t, err, "本次签到需要审核")
			held++
			account, loadErr := client.User.Get(ctx, ids[i])
			require.NoError(t, loadErr)
			require.Zero(t, account.Balance)
			_, retryErr := svc.CheckinWithBrowser(ctx, ids[i], CheckinBrowser{Hash: "changed-browser", CookiePresent: true, IP: "8.8.4.4"})
			require.ErrorContains(t, retryErr, "本次签到需要审核")
		}
	}
	expectedAwards := 2
	if differentIPs {
		expectedAwards = 1
	}
	require.Equal(t, 2-expectedAwards, held)
	count, err := client.UserCheckin.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, expectedAwards, count)
	count, err = client.RedeemCode.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, expectedAwards, count)
	if differentIPs {
		var heldID int64
		for i, requestErr := range errs {
			if requestErr != nil {
				heldID = ids[i]
			}
		}
		day, _ := svc.currentBeijingDay()
		originalReward := 0.0
		require.NoError(t, db.QueryRowContext(ctx, `SELECT (snapshot->'Calculation'->>'TotalReward')::float8 FROM checkin_risk_rewards WHERE user_id=$1 AND checkin_date=$2`, heldID, day).Scan(&originalReward))
		require.Positive(t, originalReward)
		browserHash := fmt.Sprintf("strict-browser-%d", heldID)
		require.NoError(t, svc.DecideCheckinBrowserReview(ctx, heldID, browserHash, day, "rejected", first.ID, "initial review"))
		now = now.Add(48 * time.Hour)
		heldUser, err := client.User.Get(ctx, heldID)
		require.NoError(t, err)
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, heldUser.Email, "", false, first.ID, "incorrect association removed"))
		items, _, err := svc.ListCheckinBrowserReviews(ctx, 1, 20, "", "observed", day)
		require.NoError(t, err)
		require.Len(t, items, 1)
		require.True(t, items[0].HasRewardSnapshot)
		_, err = db.ExecContext(ctx, `ALTER TABLE checkin_browser_audit ADD CONSTRAINT fail_approval CHECK(action<>'approved') NOT VALID`)
		require.NoError(t, err)
		require.Error(t, svc.DecideCheckinBrowserReview(ctx, heldID, browserHash, day, "approved", first.ID, "audit failure must roll back"))
		account, err := client.User.Get(ctx, heldID)
		require.NoError(t, err)
		require.Zero(t, account.Balance)
		var reviewStatus string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT status FROM checkin_browser_reviews WHERE user_id=$1 AND browser_hash=$2 AND checkin_date=$3`, heldID, browserHash, day).Scan(&reviewStatus))
		require.Equal(t, "observed", reviewStatus)
		count, err = client.LotteryAttemptLedger.Query().Count(ctx)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		_, err = db.ExecContext(ctx, `ALTER TABLE checkin_browser_audit DROP CONSTRAINT fail_approval`)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status,trigger_reason) VALUES($1,'another-review',$2,'pending','browser')`, heldID, day)
		require.NoError(t, err)
		approvalErrors := make([]error, 2)
		for i, hash := range []string{browserHash, "another-review"} {
			wg.Add(1)
			go func(i int, hash string) {
				defer wg.Done()
				approvalErrors[i] = svc.DecideCheckinBrowserReview(ctx, heldID, hash, day, "approved", first.ID, "independent user verified")
			}(i, hash)
		}
		wg.Wait()
		for i, approvalErr := range approvalErrors {
			if i == 0 && approvalErr != nil {
				require.ErrorIs(t, approvalErr, errCheckinBrowserReviewConflict)
			} else {
				require.NoError(t, approvalErr)
			}
		}
		account, err = client.User.Get(ctx, heldID)
		require.NoError(t, err)
		require.Equal(t, originalReward, account.Balance)
		require.Error(t, svc.DecideCheckinBrowserReview(ctx, heldID, fmt.Sprintf("strict-browser-%d", heldID), day, "approved", first.ID, "retry"))
		count, err := client.UserCheckin.Query().Count(ctx)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		count, err = client.RedeemCode.Query().Count(ctx)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		count, err = client.LotteryAttemptLedger.Query().Count(ctx)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		var attempts int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT balance FROM lottery_attempt_wallets WHERE user_id=$1`, heldID).Scan(&attempts))
		require.Equal(t, 2, attempts)
	}

	t.Run("invitation and matching registration IP alone permit rewards", func(t *testing.T) {
		inviter := createCheckinTestUser(t, ctx, client, "inviter@example.org", 0)
		invitee := createCheckinTestUser(t, ctx, client, "invitee@example.org", 0)
		createCheckinUsageAt(t, ctx, client, invitee.ID, "spend-invitee", 1, svc.now().Add(-24*time.Hour))
		createCheckinUsageAt(t, ctx, client, inviter.ID, "spend-inviter", 1, svc.now().Add(-24*time.Hour))
		_, err := db.ExecContext(ctx, `UPDATE users SET registration_ip='8.8.8.8' WHERE id IN ($1,$2)`, inviter.ID, invitee.ID)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO user_affiliates VALUES ($1,$2)`, invitee.ID, inviter.ID)
		require.NoError(t, err)
		browser := CheckinBrowser{Hash: "invitation-browser", CookiePresent: true, IP: "8.8.8.8"}
		_, err = svc.CheckinWithBrowser(ctx, invitee.ID, browser)
		require.NoError(t, err)
		account, err := client.User.Get(ctx, invitee.ID)
		require.NoError(t, err)
		require.Positive(t, account.Balance)
		browser.Hash = "independent-inviter-browser"
		_, err = svc.CheckinWithBrowser(ctx, inviter.ID, browser)
		require.NoError(t, err)
	})

	t.Run("independent confirmation and approval credit once", func(t *testing.T) {
		account := createCheckinTestUser(t, ctx, client, "whitelist-concurrent@example.org", 0)
		day, _ := svc.currentBeijingDay()
		_, err := db.ExecContext(ctx, `INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status,trigger_reason)
 VALUES($1,'independent-review',$2,'pending','browser')`, account.ID, day)
		require.NoError(t, err)
		snapshot := checkinRiskRewardSnapshot{Calculation: checkinRewardCalculation{BaseReward: 2, TotalReward: 2}, StreakDay: 1, LotteryAttempts: 2}
		require.NoError(t, saveCheckinRiskReward(ctx, client, account.ID, day, snapshot))
		start := make(chan struct{})
		decisions := make([]error, 3)
		var workers sync.WaitGroup
		for i := range decisions {
			workers.Add(1)
			go func(i int) {
				defer workers.Done()
				<-start
				if i == 0 {
					decisions[i] = svc.DecideCheckinBrowserReview(ctx, account.ID, "independent-review", day, "approved", first.ID, "")
					return
				}
				decisions[i] = svc.SetBrowserWhitelist(ctx, account.Email, true, first.ID, "")
			}(i)
		}
		close(start)
		workers.Wait()
		for i, err := range decisions {
			if i == 0 && err != nil {
				require.ErrorIs(t, err, errCheckinBrowserReviewConflict)
				continue
			}
			require.NoError(t, err)
		}
		account, err = client.User.Get(ctx, account.ID)
		require.NoError(t, err)
		require.Equal(t, 2.0, account.Balance)
		var awards, histories, ledger, approvals, additions, unsettled int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT
 (SELECT count(*) FROM user_checkins WHERE user_id=$1),
 (SELECT count(*) FROM redeem_codes WHERE used_by=$1),
 (SELECT count(*) FROM lottery_attempt_ledger WHERE user_id=$1),
 (SELECT count(*) FROM checkin_browser_audit WHERE user_id=$1 AND action='approved'),
 (SELECT count(*) FROM checkin_browser_audit WHERE user_id=$1 AND action='whitelist_add'),
 (SELECT count(*) FROM checkin_risk_rewards WHERE user_id=$1 AND settled_at IS NULL)`, account.ID).
			Scan(&awards, &histories, &ledger, &approvals, &additions, &unsettled))
		require.Equal(t, []int{1, 1, 1, 1, 1, 0}, []int{awards, histories, ledger, approvals, additions, unsettled})
	})
}
