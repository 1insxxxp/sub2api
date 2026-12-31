//go:build unit

package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/ent/redeemcode"
	"github.com/Wei-Shaw/sub2api/ent/usagelog"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	coreent "entgo.io/ent"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

func TestCheckinWithBrowserReviewDoesNotCreditBalance(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	_, err := client.ExecContext(ctx, `CREATE TABLE account_risk_events (user_id BIGINT,event_type TEXT,browser_hash TEXT,ip_address TEXT,user_agent TEXT,created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP);
		CREATE TABLE user_affiliates(user_id BIGINT, inviter_id BIGINT);
		CREATE TABLE account_risk_usage_ips(bucket TIMESTAMP,user_id BIGINT,ip_address TEXT,first_seen_at TIMESTAMP,last_seen_at TIMESTAMP);
		CREATE TABLE checkin_browser_claims (browser_hash TEXT, checkin_date TEXT, user_id BIGINT, PRIMARY KEY(browser_hash, checkin_date));
		CREATE TABLE checkin_risk_rewards(user_id BIGINT,checkin_date TEXT,snapshot TEXT,settled_at TIMESTAMP,PRIMARY KEY(user_id,checkin_date));
		CREATE TABLE checkin_browser_reviews (user_id BIGINT, browser_hash TEXT, checkin_date TEXT, status TEXT, trigger_reason TEXT DEFAULT 'browser', related_user_id BIGINT, risk_evidence TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(user_id, browser_hash, checkin_date));
		CREATE TABLE checkin_browser_whitelist (user_id BIGINT PRIMARY KEY);`)
	require.NoError(t, err)
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	configureCheckinAwardBaseline(t, ctx, svc)
	repo.values["checkin_browser_risk_mode"] = "enforce"
	repo.values[associationThresholdKey] = "2"
	first := createCheckinTestUser(t, ctx, client, "first@example.com", 0)
	second := createCheckinTestUser(t, ctx, client, "second@example.com", 0)
	createCheckinUsage(t, ctx, client, first.ID, 5, 5)
	createCheckinUsage(t, ctx, client, second.ID, 5, 5)
	_, err = svc.CheckinWithBrowser(ctx, first.ID, CheckinBrowser{Hash: "shared-browser", IP: "8.8.8.8", CookiePresent: true})
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,browser_hash,ip_address) VALUES($1,'checkin','shared-browser','8.8.8.8')`, first.ID)
	require.NoError(t, err)
	_, err = svc.CheckinWithBrowser(ctx, second.ID, CheckinBrowser{Hash: "shared-browser", IP: "8.8.8.8", CookiePresent: true})
	require.ErrorContains(t, err, "本次签到需要审核")
	updated, err := client.User.Get(ctx, second.ID)
	require.NoError(t, err)
	require.Zero(t, updated.Balance)
	rows, err := client.QueryContext(ctx, `SELECT status FROM checkin_browser_reviews WHERE user_id=$1`, second.ID)
	require.NoError(t, err)
	require.True(t, rows.Next())
	var status string
	require.NoError(t, rows.Scan(&status))
	require.NoError(t, rows.Close())
	require.Equal(t, "pending", status)
}

func TestCheckinRequiresExistingBrowserCookieInEnforcementMode(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	configureCheckinAwardBaseline(t, ctx, svc)
	repo.values["checkin_browser_risk_mode"] = "enforce"
	user := createCheckinTestUser(t, ctx, client, "cookie@example.com", 0)
	createCheckinUsage(t, ctx, client, user.ID, 5, 5)
	_, err := svc.CheckinWithBrowser(ctx, user.ID, CheckinBrowser{Hash: "new-browser"})
	require.ErrorIs(t, err, ErrCheckinBrowserCookieRequired)
	updated, err := client.User.Get(ctx, user.ID)
	require.NoError(t, err)
	require.Zero(t, updated.Balance)
}

func TestCheckinRequiresExistingBrowserCookieInStrictMode(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	configureCheckinAwardBaseline(t, ctx, svc)
	repo.values[checkinModeKey] = "strict"
	u := createCheckinTestUser(t, ctx, client, "strict-cookie@example.com", 0)
	createCheckinUsage(t, ctx, client, u.ID, 5, 5)
	_, err := svc.CheckinWithBrowser(ctx, u.ID, CheckinBrowser{Hash: "new-browser"})
	require.ErrorIs(t, err, ErrCheckinBrowserCookieRequired)
}

func newCheckinServiceTestClient(t *testing.T) *dbent.Client {
	t.Helper()

	db, err := sql.Open("sqlite", "file:checkin_service?mode=memory&cache=shared&_fk=1")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	createRedeemRechargeSourceTestTable(t, client)
	t.Cleanup(func() { _ = client.Close() })
	return client
}

type checkinSettingRepoStub struct {
	values map[string]string
}

func newCheckinSettingRepoStub() *checkinSettingRepoStub {
	return &checkinSettingRepoStub{values: map[string]string{}}
}

func (s *checkinSettingRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	value, ok := s.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (s *checkinSettingRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	setting, err := s.Get(ctx, key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (s *checkinSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.values[key] = value
	return nil
}

func (s *checkinSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (s *checkinSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	for key, value := range settings {
		s.values[key] = value
	}
	return nil
}

func (s *checkinSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	out := make(map[string]string, len(s.values))
	for key, value := range s.values {
		out[key] = value
	}
	return out, nil
}

func (s *checkinSettingRepoStub) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func setCheckinConfig(t *testing.T, repo *checkinSettingRepoStub, cfg CheckinConfig) {
	t.Helper()
	repo.values[SettingKeyCheckinEnabled] = strconv.FormatBool(cfg.Enabled)
	repo.values[SettingKeyCheckinMinTotalUsageUSD] = strconv.FormatFloat(cfg.MinTotalUsageUSD, 'f', -1, 64)
	repo.values[SettingKeyCheckinMinTotalRechargeUSD] = strconv.FormatFloat(cfg.MinTotalRechargeUSD, 'f', -1, 64)
}

func createCheckinTestUser(t *testing.T, ctx context.Context, client *dbent.Client, email string, balance float64) *dbent.User {
	t.Helper()
	createdUser, err := client.User.Create().
		SetEmail(email).
		SetPasswordHash("hash").
		SetRole(RoleUser).
		SetStatus(StatusActive).
		SetBalance(balance).
		Save(ctx)
	require.NoError(t, err)
	return createdUser
}

func createCheckinUsage(t *testing.T, ctx context.Context, client *dbent.Client, userID int64, totalCost, actualCost float64) {
	t.Helper()
	suffix := strconv.FormatInt(userID, 10)
	group, err := client.Group.Create().
		SetName("checkin-test-group-" + suffix).
		Save(ctx)
	require.NoError(t, err)
	apiKey, err := client.APIKey.Create().
		SetUserID(userID).
		SetKey("sk-checkin-test-" + suffix).
		SetName("test key").
		SetGroupID(group.ID).
		Save(ctx)
	require.NoError(t, err)
	account, err := client.Account.Create().
		SetName("checkin-test-account-" + suffix).
		SetPlatform("anthropic").
		SetType("api_key").
		Save(ctx)
	require.NoError(t, err)
	_, err = client.UsageLog.Create().
		SetUserID(userID).
		SetAPIKeyID(apiKey.ID).
		SetAccountID(account.ID).
		SetRequestID("req-checkin-test-" + suffix).
		SetModel("claude-test").
		SetTotalCost(totalCost).
		SetActualCost(actualCost).
		SetCreatedAt(time.Now().In(time.FixedZone("CST", 8*60*60)).AddDate(0, 0, -1)).
		Save(ctx)
	require.NoError(t, err)
}

func createCheckinUsageAt(t *testing.T, ctx context.Context, client *dbent.Client, userID int64, requestID string, actualCost float64, createdAt time.Time) {
	t.Helper()
	group, err := client.Group.Create().SetName("checkin-usage-" + requestID).Save(ctx)
	require.NoError(t, err)
	apiKey, err := client.APIKey.Create().
		SetUserID(userID).
		SetKey("sk-checkin-" + requestID).
		SetName("check-in usage").
		SetGroupID(group.ID).
		Save(ctx)
	require.NoError(t, err)
	account, err := client.Account.Create().
		SetName("checkin-account-" + requestID).
		SetPlatform("anthropic").
		SetType("api_key").
		Save(ctx)
	require.NoError(t, err)
	_, err = client.UsageLog.Create().
		SetUserID(userID).
		SetAPIKeyID(apiKey.ID).
		SetAccountID(account.ID).
		SetRequestID(requestID).
		SetModel("claude-test").
		SetTotalCost(actualCost).
		SetActualCost(actualCost).
		SetCreatedAt(createdAt).
		Save(ctx)
	require.NoError(t, err)
}

func createCheckinUsageWithThresholdExempt(t *testing.T, ctx context.Context, client *dbent.Client, userID int64, requestID string, actualCost, thresholdExemptCost float64, createdAt *time.Time) {
	t.Helper()
	group, err := client.Group.Create().SetName("checkin-gift-" + requestID).Save(ctx)
	require.NoError(t, err)
	apiKey, err := client.APIKey.Create().
		SetUserID(userID).
		SetKey("sk-checkin-gift-" + requestID).
		SetName("check-in gift usage").
		SetGroupID(group.ID).
		Save(ctx)
	require.NoError(t, err)
	account, err := client.Account.Create().
		SetName("checkin-gift-account-" + requestID).
		SetPlatform("anthropic").
		SetType("api_key").
		Save(ctx)
	require.NoError(t, err)
	create := client.UsageLog.Create().
		SetUserID(userID).
		SetAPIKeyID(apiKey.ID).
		SetAccountID(account.ID).
		SetRequestID(requestID).
		SetModel("claude-test").
		SetTotalCost(actualCost).
		SetActualCost(actualCost).
		SetThresholdExemptCost(thresholdExemptCost)
	if createdAt != nil {
		create.SetCreatedAt(*createdAt)
	} else {
		create.SetCreatedAt(time.Now().In(time.FixedZone("CST", 8*60*60)).AddDate(0, 0, -1))
	}
	_, err = create.Save(ctx)
	require.NoError(t, err)
}

func configureCheckinAwardBaseline(t *testing.T, ctx context.Context, svc *CheckinService) {
	t.Helper()
	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled:             true,
		MinTotalUsageUSD:    5,
		MinTotalRechargeUSD: 20,
		StreakEnabled:       true,
		StreakRules: []CheckinStreakRule{
			{Day: 7, LotteryAttempts: 4},
			{Day: 14, LotteryAttempts: 8},
		},
	})
	require.NoError(t, err)
}

func createPreviousCheckinDays(t *testing.T, ctx context.Context, client *dbent.Client, userID int64, firstDay time.Time, count int) {
	t.Helper()
	for index := 0; index < count; index++ {
		day := firstDay.AddDate(0, 0, index)
		_, err := client.UserCheckin.Create().
			SetUserID(userID).
			SetCheckinDate(day.Format("2006-01-02")).
			SetStreakDay(index + 1).
			SetBaseRewardAmount(1).
			SetTotalRewardAmount(1).
			SetRewardAmount(1).
			SetBalanceBefore(float64(index)).
			SetBalanceAfter(float64(index + 1)).
			SetCreatedAt(day).
			Save(ctx)
		require.NoError(t, err)
	}
}

func TestCheckinRecordFromEntityClonesCampaignAuditFields(t *testing.T) {
	campaignID := int64(42)
	entity := &dbent.UserCheckin{
		ID:                          1,
		UserID:                      2,
		CheckinDate:                 "2026-08-15",
		RewardCampaignID:            &campaignID,
		RewardCampaignName:          "不可别名",
		RewardCampaignTiersSnapshot: []domain.CheckinRewardTier{{Amount: 5, Probability: 100, SortOrder: 1}},
	}

	record := checkinRecordFromEntity(entity)
	require.NotNil(t, record.RewardCampaignID)
	*record.RewardCampaignID = 99
	record.RewardCampaignTiers[0].Amount = 99
	require.Equal(t, int64(42), *entity.RewardCampaignID)
	require.Equal(t, 5.0, entity.RewardCampaignTiersSnapshot[0].Amount)

	baseline := checkinRecordFromEntity(&dbent.UserCheckin{ID: 2, UserID: 3, CheckinDate: "2026-08-16"})
	require.Nil(t, baseline.RewardCampaignID)
	require.Empty(t, baseline.RewardCampaignName)
	require.Empty(t, baseline.RewardCampaignTiers)
}

func TestCheckinRetiredCampaignReviewKeepsOriginalAwardOnce(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	svc := NewCheckinService(client, nil, nil)
	user := createCheckinTestUser(t, ctx, client, "pending-campaign@example.com", 10)
	day := time.Date(2026, 8, 15, 0, 0, 0, 0, svc.beijingLocation)
	campaign := client.CheckinRewardCampaign.Create().SetName("Summer").
		SetStatus(domain.CheckinRewardCampaignStatusEnabled).SetStartDate(day).SetEndDate(day).
		SetRewardTiers([]domain.CheckinRewardTier{{Amount: 3, Probability: 100}}).SaveX(ctx)
	_, err := client.ExecContext(ctx, `CREATE TABLE checkin_risk_rewards(user_id BIGINT, checkin_date TEXT, snapshot TEXT, settled_at TIMESTAMP)`)
	require.NoError(t, err)
	const date = "2026-08-15"
	_, err = client.ExecContext(ctx, `INSERT INTO checkin_risk_rewards(user_id,checkin_date,snapshot) VALUES($1,$2,$3)`, user.ID, date,
		fmt.Sprintf(`{"Calculation":{"BaseReward":3,"UsageRebate":0.8,"TotalReward":3.8},"StreakDay":3,"Campaign":{"id":%d,"name":"Summer","reward_tiers":[{"amount":3,"probability":100}]}}`, campaign.ID))
	require.NoError(t, err)
	snapshot, err := loadCheckinRiskReward(ctx, client, user.ID, date)
	require.NoError(t, err)
	require.NotNil(t, snapshot)
	for range 2 {
		require.NoError(t, svc.settleCheckinRiskReward(ctx, client, user.ID, date, *snapshot))
	}
	stored := client.UserCheckin.Query().OnlyX(ctx)
	require.Equal(t, &campaign.ID, stored.RewardCampaignID)
	require.Equal(t, campaign.Name, stored.RewardCampaignName)
	require.Equal(t, campaign.RewardTiers, stored.RewardCampaignTiersSnapshot)
	require.Equal(t, 3.8, stored.TotalRewardAmount)
	require.Equal(t, 13.8, client.User.GetX(ctx, user.ID).Balance)
	require.Equal(t, 1, client.RedeemCode.Query().CountX(ctx))
}

func TestCheckinRetryAfterPolicyChangeReturnsStoredAward(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "policy-changed-retry@example.com", 15)
	rewardedAt := time.Date(2026, 8, 15, 9, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	_, err := client.UserCheckin.Create().
		SetUserID(user.ID).
		SetCheckinDate("2026-08-15").
		SetBaseRewardAmount(5).
		SetTotalRewardAmount(5).
		SetRewardAmount(5).
		SetBalanceBefore(10).
		SetBalanceAfter(15).
		SetCreatedAt(rewardedAt).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.UserCheckinBlacklist.Create().SetUserID(user.ID).SetReason("changed later").Save(ctx)
	require.NoError(t, err)
	repo := newCheckinSettingRepoStub()
	repo.values[SettingKeyCheckinEnabled] = "false"
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	svc.now = func() time.Time { return rewardedAt }

	result, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, result.AlreadyCheckedIn)
	require.Equal(t, 5.0, result.TotalRewardAmount)
	require.Equal(t, 15.0, result.BalanceAfter)
}

func TestAlreadyCheckedInReflectsCurrentPolicyState(t *testing.T) {
	testCases := []struct {
		name              string
		configure         func(t *testing.T, ctx context.Context, client *dbent.Client, repo *checkinSettingRepoStub, userID int64)
		expectedEnabled   bool
		expectedEligible  bool
		expectedBlacklist bool
		expectedReason    string
	}{
		{
			name: "retry after disabled",
			configure: func(_ *testing.T, _ context.Context, _ *dbent.Client, repo *checkinSettingRepoStub, _ int64) {
				repo.values[SettingKeyCheckinEnabled] = "false"
			},
			expectedReason: CheckinIneligibleReasonDisabled,
		},
		{
			name: "retry after blacklist",
			configure: func(t *testing.T, ctx context.Context, client *dbent.Client, repo *checkinSettingRepoStub, userID int64) {
				repo.values[SettingKeyCheckinEnabled] = "true"
				_, err := client.UserCheckinBlacklist.Create().SetUserID(userID).SetReason("changed later").Save(ctx)
				require.NoError(t, err)
			},
			expectedBlacklist: true,
			expectedReason:    CheckinIneligibleReasonBlacklisted,
		},
		{
			name: "retry after threshold increase",
			configure: func(_ *testing.T, _ context.Context, _ *dbent.Client, repo *checkinSettingRepoStub, _ int64) {
				repo.values[SettingKeyCheckinEnabled] = "true"
				repo.values[SettingKeyCheckinMinTotalUsageUSD] = "100"
			},
			expectedEnabled: true,
			expectedReason:  CheckinIneligibleReasonInsufficientSpend,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			client := newCheckinServiceTestClient(t)
			ctx := context.Background()
			user := createCheckinTestUser(t, ctx, client, "policy-state-"+strconv.FormatInt(time.Now().UnixNano(), 10)+"@example.com", 15)
			rewardedAt := time.Date(2026, 8, 15, 9, 0, 0, 0, time.FixedZone("CST", 8*60*60))
			_, err := client.UserCheckin.Create().
				SetUserID(user.ID).
				SetCheckinDate("2026-08-15").
				SetBaseRewardAmount(5).
				SetTotalRewardAmount(5).
				SetRewardAmount(5).
				SetBalanceBefore(10).
				SetBalanceAfter(15).
				SetCreatedAt(rewardedAt).
				Save(ctx)
			require.NoError(t, err)
			repo := newCheckinSettingRepoStub()
			testCase.configure(t, ctx, client, repo, user.ID)
			svc := NewCheckinService(client, nil, nil)
			svc.SetSettingRepository(repo)
			svc.now = func() time.Time { return rewardedAt }
			createCheckinUsageAt(t, ctx, client, user.ID, "prev", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
			status, err := svc.GetStatus(ctx, user.ID)
			require.NoError(t, err)
			result, err := svc.Checkin(ctx, user.ID)
			require.NoError(t, err)
			require.True(t, result.AlreadyCheckedIn)
			require.Equal(t, 5.0, result.TotalRewardAmount)
			require.Equal(t, status.Enabled, result.Enabled)
			require.Equal(t, status.Eligible, result.Eligible)
			require.Equal(t, status.Blacklisted, result.Blacklisted)
			require.Equal(t, status.IneligibleReason, result.IneligibleReason)
			require.Equal(t, testCase.expectedEnabled, result.Enabled)
			require.Equal(t, testCase.expectedEligible, result.Eligible)
			require.Equal(t, testCase.expectedBlacklist, result.Blacklisted)
			require.Equal(t, testCase.expectedReason, result.IneligibleReason)
		})
	}
}

func TestCheckinTransactionExistingRecordSkipsBalanceMutation(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "transaction-existing@example.com", 10)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	rewardedAt := time.Date(2026, 8, 15, 9, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	svc.now = func() time.Time { return rewardedAt }
	createCheckinUsageAt(t, ctx, client, user.ID, "prev", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	outerQueries := 0
	client.UserCheckin.Intercept(dbent.InterceptFunc(func(next dbent.Querier) dbent.Querier {
		return dbent.QuerierFunc(func(queryCtx context.Context, query dbent.Query) (dbent.Value, error) {
			value, queryErr := next.Query(queryCtx, query)
			outerQueries++
			if queryErr == nil && outerQueries == 1 {
				_, createErr := client.UserCheckin.Create().
					SetUserID(user.ID).
					SetCheckinDate("2026-08-15").
					SetBaseRewardAmount(3).
					SetTotalRewardAmount(3).
					SetRewardAmount(3).
					SetBalanceBefore(10).
					SetBalanceAfter(13).
					SetCreatedAt(rewardedAt).
					Save(queryCtx)
				require.NoError(t, createErr)
			}
			return value, queryErr
		})
	}))
	userUpdates := 0
	client.User.Use(func(next dbent.Mutator) dbent.Mutator {
		return dbent.MutateFunc(func(mutationCtx context.Context, mutation dbent.Mutation) (dbent.Value, error) {
			if mutation.Op().Is(coreent.OpUpdateOne) {
				userUpdates++
			}
			return next.Mutate(mutationCtx, mutation)
		})
	})

	result, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, result.AlreadyCheckedIn)
	require.Equal(t, 3.0, result.TotalRewardAmount)
	require.Zero(t, userUpdates, "transaction must check idempotency before touching balance")
}

func TestCheckinHistorySnapshotProjectsDatesAndLimitsRecentPayload(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "history-projection@example.com", 10)
	start := time.Date(2026, 7, 27, 9, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	campaign, err := client.CheckinRewardCampaign.Create().
		SetName("large audit").
		SetStatus(domain.CheckinRewardCampaignStatusEnabled).
		SetStartDate(start).
		SetEndDate(start.AddDate(0, 0, 19)).
		SetRewardTiers([]domain.CheckinRewardTier{{Amount: 5, Probability: 100}}).
		Save(ctx)
	require.NoError(t, err)
	for index := 0; index < 50; index++ {
		_, err := client.UserCheckin.Create().
			SetUserID(user.ID).
			SetCheckinDate(start.AddDate(0, 0, index).Format("2006-01-02")).
			SetRewardCampaignID(campaign.ID).
			SetRewardCampaignName("large audit").
			SetRewardCampaignTiersSnapshot([]domain.CheckinRewardTier{{Amount: 5, Probability: 100}}).
			SetBaseRewardAmount(5).
			SetTotalRewardAmount(5).
			SetRewardAmount(5).
			Save(ctx)
		require.NoError(t, err)
	}
	type queryShape struct {
		fields []string
		limit  int
	}
	shapes := make([]queryShape, 0)
	client.UserCheckin.Intercept(dbent.InterceptFunc(func(next dbent.Querier) dbent.Querier {
		return dbent.QuerierFunc(func(queryCtx context.Context, query dbent.Query) (dbent.Value, error) {
			if qc := coreent.QueryFromContext(queryCtx); qc != nil {
				shape := queryShape{fields: append([]string(nil), qc.Fields...)}
				if qc.Limit != nil {
					shape.limit = *qc.Limit
				}
				shapes = append(shapes, shape)
			}
			return next.Query(queryCtx, query)
		})
	}))
	svc := NewCheckinService(client, nil, nil)
	cfg := DefaultCheckinConfig()

	snapshot, err := svc.checkinHistorySnapshot(ctx, user.ID, "2026-08-15", cfg)
	require.NoError(t, err)
	require.Len(t, snapshot.RecentRecords, checkinRecentRecordsLimit)
	for _, record := range snapshot.RecentRecords {
		require.Empty(t, record.RewardCampaignTiers, "user history must not expose campaign tier snapshots")
	}
	require.Contains(t, shapes, queryShape{fields: []string{"checkin_date"}, limit: checkinHistoryLookbackLimit(cfg)})
	require.Contains(t, shapes, queryShape{limit: checkinRecentRecordsLimit})
}

func TestUserCheckinDateUniqueConstraintClassifier(t *testing.T) {
	require.True(t, isUserCheckinDateUniqueConstraintError(&pq.Error{
		Code:       "23505",
		Constraint: "user_checkins_user_id_date_uq",
	}))
	require.True(t, isUserCheckinDateUniqueConstraintError(errors.New(
		"constraint failed: UNIQUE constraint failed: user_checkins.user_id, user_checkins.checkin_date",
	)))
	require.False(t, isUserCheckinDateUniqueConstraintError(&pq.Error{
		Code:       "23505",
		Constraint: "users_email_key",
	}))
	require.False(t, isUserCheckinDateUniqueConstraintError(&pq.Error{
		Code:       "23503",
		Constraint: "user_checkins_reward_campaign_id_fkey",
	}))
	require.False(t, isUserCheckinDateUniqueConstraintError(errors.New("constraint failed: FOREIGN KEY constraint failed")))
	require.False(t, isUserCheckinDateUniqueConstraintError(errors.New(
		"constraint failed: UNIQUE constraint failed: user_checkins.user_id, user_checkins.checkin_date, user_checkins.id",
	)))

	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "sqlite-unique-classifier@example.com", 10)
	create := func() error {
		_, err := client.UserCheckin.Create().
			SetUserID(user.ID).
			SetCheckinDate("2026-08-15").
			SetRewardAmount(1).
			Save(ctx)
		return err
	}
	require.NoError(t, create())
	require.True(t, isUserCheckinDateUniqueConstraintError(create()))
}

func TestCheckinNonUniqueConstraintDoesNotBecomeNotFound(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "non-unique-constraint@example.com", 10)
	createCheckinUsage(t, ctx, client, user.ID, 1, 1)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	client.UserCheckin.Use(func(next dbent.Mutator) dbent.Mutator {
		return dbent.MutateFunc(func(mutationCtx context.Context, mutation dbent.Mutation) (dbent.Value, error) {
			if mutation.Op().Is(coreent.OpCreate) {
				return nil, errors.New("constraint failed: FOREIGN KEY constraint failed")
			}
			return next.Mutate(mutationCtx, mutation)
		})
	})

	_, err := svc.Checkin(ctx, user.ID)
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrCheckinNotFound)
	require.ErrorContains(t, err, "create check-in record")
}

func TestCheckinServiceCheckinAwardsBalanceForBeijingDate(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()

	createdUser, err := client.User.Create().
		SetEmail("checkin-user@example.com").
		SetPasswordHash("hash").
		SetRole(RoleUser).
		SetStatus(StatusActive).
		SetBalance(10).
		Save(ctx)
	require.NoError(t, err)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	svc.now = func() time.Time {
		return time.Date(2026, 6, 4, 16, 30, 0, 0, time.UTC)
	}
	svc.rewardRoll = func() float64 { return 0.5 }
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "prev", 34, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	result, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, result.AlreadyCheckedIn)
	require.True(t, result.CheckedIn)
	require.Equal(t, "2026-06-05", result.CheckinDate)
	require.Equal(t, 2.0, result.RewardAmount)
	require.Equal(t, 10.0, result.BalanceBefore)
	require.Equal(t, 12.0, result.BalanceAfter)
	require.Equal(t, 1, result.StreakDay)
	require.Equal(t, 0.3, result.BaseRewardAmount)
	require.Equal(t, 0.0, result.BonusRewardAmount)

	updatedUser, err := client.User.Get(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 12.0, updatedUser.Balance)

	records, err := client.UserCheckin.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, "2026-06-05", records[0].CheckinDate)
	require.Equal(t, 2.0, records[0].RewardAmount)

	historyCount, err := client.RedeemCode.Query().
		Where(
			redeemcode.UsedByEQ(createdUser.ID),
			redeemcode.TypeEQ(AdjustmentTypeCheckinReward),
		).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, historyCount)
}

func TestCheckinServiceSecondCheckinSameBeijingDateDoesNotAwardAgain(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()

	createdUser, err := client.User.Create().
		SetEmail("checkin-once@example.com").
		SetPasswordHash("hash").
		SetRole(RoleUser).
		SetStatus(StatusActive).
		SetBalance(10).
		Save(ctx)
	require.NoError(t, err)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	svc.now = func() time.Time {
		return time.Date(2026, 6, 5, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	}
	svc.rewardRoll = func() float64 { return 0 }
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "prev", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	first, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 1.0, first.RewardAmount)

	svc.rewardRoll = func() float64 { return 0.99 }
	second, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, second.AlreadyCheckedIn)
	require.Equal(t, 1.0, second.RewardAmount)
	require.Equal(t, 11.0, second.BalanceAfter)

	updatedUser, err := client.User.Get(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 11.0, updatedUser.Balance)

	checkinCount, err := client.UserCheckin.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, checkinCount)

	historyCount, err := client.RedeemCode.Query().
		Where(redeemcode.TypeEQ(AdjustmentTypeCheckinReward)).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, historyCount)
}

func TestCheckinServiceBlacklistBlocksStatusAndCheckin(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()

	createdUser, err := client.User.Create().
		SetEmail("blocked@example.com").
		SetPasswordHash("hash").
		SetRole(RoleUser).
		SetStatus(StatusActive).
		SetBalance(10).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.UserCheckinBlacklist.Create().
		SetUserID(createdUser.ID).
		SetReason("manual block").
		SetCreatedBy(1).
		Save(ctx)
	require.NoError(t, err)

	svc := NewCheckinService(client, nil, nil)
	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, status.Blacklisted)
	require.False(t, status.Enabled)

	_, err = svc.Checkin(ctx, createdUser.ID)
	require.ErrorIs(t, err, ErrCheckinBlacklisted)
}

func TestCheckinServiceGlobalDisabledBlocksStatusAndCheckin(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "disabled@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: false})

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, status.Enabled)
	require.False(t, status.Eligible)
	require.Equal(t, CheckinIneligibleReasonDisabled, status.IneligibleReason)

	_, err = svc.Checkin(ctx, createdUser.ID)
	require.ErrorIs(t, err, ErrCheckinDisabled)
}

func TestCheckinServiceMinimumSpendBlocksLowUsageUser(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "low-spend@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true, MinTotalUsageUSD: 5})
	createCheckinUsage(t, ctx, client, createdUser.ID, 2.5, 2.5)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, status.Enabled)
	require.False(t, status.Eligible)
	require.Equal(t, CheckinIneligibleReasonInsufficientSpend, status.IneligibleReason)
	require.Equal(t, 5.0, status.MinTotalUsageUSD)
	require.Equal(t, 2.5, status.TotalUsageUSD)

	_, err = svc.Checkin(ctx, createdUser.ID)
	require.ErrorIs(t, err, ErrCheckinInsufficientSpend)

	updatedUser, err := client.User.Get(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 10.0, updatedUser.Balance)

	checkinCount, err := client.UserCheckin.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, checkinCount)
}

func TestCheckinWhitelistMatchesEmailOrUsernameIgnoringCaseAndWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		identity checkinUserIdentity
		entries  []string
		want     bool
	}{
		{name: "email", identity: checkinUserIdentity{Email: "Alice@example.com"}, entries: []string{" alice@example.com "}, want: true},
		{name: "username", identity: checkinUserIdentity{Username: "Alice"}, entries: []string{" alice "}, want: true},
		{name: "non match", identity: checkinUserIdentity{Email: "alice@example.com", Username: "alice"}, entries: []string{"bob@example.com"}, want: false},
		{name: "blank entries ignored", identity: checkinUserIdentity{Email: "alice@example.com"}, entries: []string{" ", "\t"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, checkinWhitelistMatches(tt.identity, tt.entries))
		})
	}
}

func TestCheckinServiceWhitelistBypassesOnlyCumulativeThresholds(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser, err := client.User.Create().
		SetEmail("whitelisted@example.com").
		SetUsername("preferred-user").
		SetPasswordHash("hash").
		SetRole(RoleUser).
		SetStatus(StatusActive).
		SetBalance(10).
		Save(ctx)
	require.NoError(t, err)

	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{
		Enabled:             true,
		MinTotalUsageUSD:    100,
		MinTotalRechargeUSD: 100,
	})
	settings.values[SettingKeyCheckinWhitelist] = `[" WHITELISTED@EXAMPLE.COM "]`
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	svc.rewardRoll = func() float64 { return 0 }
	_, err = svc.Checkin(ctx, createdUser.ID)
	require.ErrorIs(t, err, ErrCheckinInsufficientPreviousDayUsage)
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "prev", 1, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, status.Eligible)
	require.True(t, status.WhitelistExempt)

	result, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, result.AlreadyCheckedIn)
}

func TestCheckinServiceWhitelistDoesNotOverrideBlacklist(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "blacklisted-whitelisted@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true})
	settings.values[SettingKeyCheckinWhitelist] = `["blacklisted-whitelisted@example.com"]`
	_, err := client.UserCheckinBlacklist.Create().SetUserID(createdUser.ID).SetReason("blocked").Save(ctx)
	require.NoError(t, err)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, status.Eligible)
	require.False(t, status.WhitelistExempt)
	require.Equal(t, CheckinIneligibleReasonBlacklisted, status.IneligibleReason)
}

func TestCheckinServiceMinimumSpendAllowsEligibleUser(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "enough-spend@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true, MinTotalUsageUSD: 5})
	createCheckinUsage(t, ctx, client, createdUser.ID, 7.5, 7.5)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	svc.rewardRoll = func() float64 { return 0 }

	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, status.Enabled)
	require.True(t, status.Eligible)
	require.Empty(t, status.IneligibleReason)
	require.Equal(t, 5.0, status.MinTotalUsageUSD)
	require.Equal(t, 7.5, status.TotalUsageUSD)

	result, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, result.AlreadyCheckedIn)
	require.Equal(t, 0.48, result.RewardAmount)
	require.Equal(t, 10.48, result.BalanceAfter)

	usageRows, err := client.UsageLog.Query().
		Where(usagelog.UserIDEQ(createdUser.ID)).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, usageRows)
}

func TestCheckinServiceMinimumSpendUsesActualCost(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "actual-spend@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true, MinTotalUsageUSD: 5})
	createCheckinUsage(t, ctx, client, createdUser.ID, 8, 4)

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, status.Eligible)
	require.Equal(t, 4.0, status.TotalUsageUSD)
}

func TestTotalUsageUSDWithClient_ThresholdExemptCost(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "gift-usage-total@example.com", 10)
	createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-total-full", 10, 10, nil)
	createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-total-mixed", 12, 5, nil)
	createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-total-clamped", 2, 5, nil)

	svc := NewCheckinService(client, nil, nil)
	total, err := svc.totalUsageUSDWithClient(ctx, client, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 7.0, total)
}

func TestCheckinServiceMinimumSpendGiftUsageEligibility(t *testing.T) {
	t.Run("fully gift funded usage is ineligible", func(t *testing.T) {
		client := newCheckinServiceTestClient(t)
		ctx := context.Background()
		createdUser := createCheckinTestUser(t, ctx, client, "gift-usage-full@example.com", 10)
		settings := newCheckinSettingRepoStub()
		setCheckinConfig(t, settings, CheckinConfig{Enabled: true, MinTotalUsageUSD: 5})
		createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-eligibility-full", 8, 8, nil)

		svc := NewCheckinService(client, nil, nil)
		svc.SetSettingRepository(settings)
		status, err := svc.GetStatus(ctx, createdUser.ID)
		require.NoError(t, err)
		require.False(t, status.Eligible)
		require.Equal(t, CheckinIneligibleReasonInsufficientSpend, status.IneligibleReason)
		require.Zero(t, status.TotalUsageUSD)
		_, err = svc.Checkin(ctx, createdUser.ID)
		require.ErrorIs(t, err, ErrCheckinInsufficientSpend)
	})

	t.Run("mixed usage counts only ordinary funded portion", func(t *testing.T) {
		client := newCheckinServiceTestClient(t)
		ctx := context.Background()
		createdUser := createCheckinTestUser(t, ctx, client, "gift-usage-mixed@example.com", 10)
		settings := newCheckinSettingRepoStub()
		setCheckinConfig(t, settings, CheckinConfig{Enabled: true, MinTotalUsageUSD: 5})
		createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-eligibility-mixed", 8, 4, nil)

		svc := NewCheckinService(client, nil, nil)
		svc.SetSettingRepository(settings)
		status, err := svc.GetStatus(ctx, createdUser.ID)
		require.NoError(t, err)
		require.False(t, status.Eligible)
		require.Equal(t, 4.0, status.TotalUsageUSD)

		createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "gift-eligibility-ordinary", 1, 0, nil)
		status, err = svc.GetStatus(ctx, createdUser.ID)
		require.NoError(t, err)
		require.True(t, status.Eligible)
		require.Equal(t, 5.0, status.TotalUsageUSD)
		svc.rewardRoll = func() float64 { return 0 }
		_, err = svc.Checkin(ctx, createdUser.ID)
		require.NoError(t, err)
	})
}

func TestCheckinServiceRechargeEligibility(t *testing.T) {
	tests := []struct {
		name           string
		minUsage       float64
		minRecharge    float64
		totalUsage     float64
		totalRecharged float64
		eligible       bool
	}{
		{name: "usage route met", minUsage: 5, minRecharge: 10, totalUsage: 5, eligible: true},
		{name: "recharge route met", totalUsage: 1, minUsage: 5, minRecharge: 10, totalRecharged: 10, eligible: true},
		{name: "neither route met", minUsage: 5, minRecharge: 10, totalUsage: 4, totalRecharged: 9, eligible: false},
		{name: "recharge only enabled", minRecharge: 10, totalUsage: 100, totalRecharged: 9, eligible: false},
		{name: "usage only remains compatible", minUsage: 5, totalUsage: 5, eligible: true},
		{name: "no cumulative thresholds", totalUsage: 1, eligible: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newCheckinServiceTestClient(t)
			ctx := context.Background()
			createdUser := createCheckinTestUser(t, ctx, client, "eligibility-"+strconv.FormatInt(time.Now().UnixNano(), 10)+"@example.com", 10)
			if tt.totalRecharged > 0 {
				_, err := client.User.UpdateOneID(createdUser.ID).
					SetTotalRecharged(tt.totalRecharged).
					Save(ctx)
				require.NoError(t, err)
			}
			if tt.totalUsage > 0 {
				createCheckinUsage(t, ctx, client, createdUser.ID, tt.totalUsage, tt.totalUsage)
			}

			settings := newCheckinSettingRepoStub()
			setCheckinConfig(t, settings, CheckinConfig{
				Enabled:             true,
				MinTotalUsageUSD:    tt.minUsage,
				MinTotalRechargeUSD: tt.minRecharge,
			})
			svc := NewCheckinService(client, nil, nil)
			svc.SetSettingRepository(settings)
			svc.rewardRoll = func() float64 { return 0 }

			status, err := svc.GetStatus(ctx, createdUser.ID)
			require.NoError(t, err)
			require.Equal(t, tt.eligible, status.Eligible)
			require.Equal(t, tt.minUsage, status.MinTotalUsageUSD)
			require.Equal(t, tt.minRecharge, status.MinTotalRechargeUSD)
			require.Equal(t, tt.totalUsage, status.TotalUsageUSD)
			require.Equal(t, tt.totalRecharged, status.TotalRechargeUSD)

			result, err := svc.Checkin(ctx, createdUser.ID)
			if tt.eligible {
				require.NoError(t, err)
				require.NotNil(t, result)
				return
			}
			require.ErrorIs(t, err, ErrCheckinInsufficientEligibility)
			require.Equal(t, CheckinIneligibleReasonInsufficientEligibility, status.IneligibleReason)
		})
	}
}

func TestCheckinServiceRejectsNegativeRechargeThreshold(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	_, err := svc.UpdateConfig(context.Background(), CheckinConfig{
		Enabled:             true,
		MinTotalRechargeUSD: -1,
	})
	require.Error(t, err)
}

func TestCheckinServicePersistsRechargeThreshold(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	defaults := DefaultCheckinConfig()

	updated, err := svc.UpdateConfig(context.Background(), CheckinConfig{
		Enabled:             true,
		MinTotalUsageUSD:    5,
		MinTotalRechargeUSD: 20,
		StreakEnabled:       defaults.StreakEnabled,
		StreakRules:         defaults.StreakRules,
	})
	require.NoError(t, err)
	require.Equal(t, 20.0, updated.MinTotalRechargeUSD)
	require.Equal(t, "20", settings.values[SettingKeyCheckinMinTotalRechargeUSD])

	loaded, err := svc.GetConfig(context.Background())
	require.NoError(t, err)
	require.Equal(t, 5.0, loaded.MinTotalUsageUSD)
	require.Equal(t, 20.0, loaded.MinTotalRechargeUSD)
}

func TestNextCheckinStreakRuleForConfigRespectsStreakEnabled(t *testing.T) {
	rules := []CheckinStreakRule{{Day: 7, LotteryAttempts: 1}}

	require.Nil(t, nextCheckinStreakRuleForConfig(CheckinConfig{
		StreakRules: rules,
	}, 3))

	next := nextCheckinStreakRuleForConfig(CheckinConfig{
		StreakEnabled: true,
		StreakRules:   rules,
	}, 3)
	require.NotNil(t, next)
	require.Equal(t, 7, next.Day)
	require.Equal(t, 1, next.LotteryAttempts)
}

func TestCheckinConfig_LegacyFixedStreakBecomesOneLotteryAttempt(t *testing.T) {
	cfg := CheckinConfig{
		Enabled:       true,
		StreakEnabled: true,
		StreakRules:   []CheckinStreakRule{{Day: 7, BonusAmount: 4}},
	}

	normalized, err := normalizeCheckinConfig(cfg)
	require.NoError(t, err)
	require.Equal(t, 1, normalized.StreakRules[0].LotteryAttempts)
	require.Zero(t, normalized.StreakRules[0].BonusAmount)
}

func TestCheckinConfigDefaultsToOneAttemptPerMilestone(t *testing.T) {
	cfg := DefaultCheckinConfig()

	require.Equal(t, "2027-01-01T00:00:00+08:00", cfg.StreakRewardEndAt)
	require.NotEmpty(t, cfg.StreakRules)
	for _, rule := range cfg.StreakRules {
		require.Equal(t, 1, rule.LotteryAttempts)
	}
}

func TestCheckinStreakRewardsCloseAtConfiguredDeadline(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	svc := NewCheckinService(client, nil, nil)
	svc.now = func() time.Time { return time.Date(2026, 12, 31, 23, 59, 59, 0, time.FixedZone("CST", 8*60*60)) }
	cfg := *DefaultCheckinConfig()

	require.True(t, svc.streakRewardsActive(cfg))

	svc.now = func() time.Time { return time.Date(2027, 1, 1, 0, 0, 0, 0, time.FixedZone("CST", 8*60*60)) }
	require.False(t, svc.streakRewardsActive(cfg))
	require.False(t, svc.effectiveStreakConfig(&cfg).StreakEnabled)
}

func TestCheckinServiceDisablesStreakRewardsAfterConfiguredEndAt(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "expired-streak@example.com", 10)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	loc := time.FixedZone("CST", 8*60*60)
	svc.now = func() time.Time { return time.Date(2026, 9, 7, 10, 0, 0, 0, loc) }
	svc.rewardRoll = func() float64 { return 0 }

	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled:           true,
		StreakEnabled:     true,
		StreakRewardEndAt: "2026-09-07T00:00:00+08:00",
		StreakRules:       []CheckinStreakRule{{Day: 1, LotteryAttempts: 5}},
	})
	require.NoError(t, err)
	createCheckinUsageAt(t, ctx, client, user.ID, "prev", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	status, err := svc.GetStatus(ctx, user.ID)
	require.NoError(t, err)
	require.False(t, status.StreakEnabled)
	require.Nil(t, status.NextStreakRule)

	result, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.Zero(t, result.LotteryAttemptsReward)
	require.Equal(t, 1.0, result.RewardAmount)
	require.Equal(t, 0, client.LotteryAttemptWallet.Query().CountX(ctx))
}

func TestCheckinConsumptionModeUsesPreviousDaySpendWithoutDailyRequestThreshold(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	user := createCheckinTestUser(t, ctx, client, "consumption-checkin@example.com", 0)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true})
	// An existing installation may still have the old mode and request gate saved.
	settings.values["checkin_reward_mode"] = "legacy"
	settings.values["checkin_scheduled_reward_mode"] = "legacy"
	settings.values["checkin_scheduled_reward_date"] = "2026-12-01"
	settings.values["checkin_min_daily_usage_count"] = "999"
	settings.values[SettingKeyCheckinRewardConfig] = `{"tiers":[{"amount":20,"probability":100}],"usage_rebate_enabled":false,"total_reward_cap":0.01}`
	beijing := time.FixedZone("CST", 8*60*60)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	svc.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, beijing) }
	svc.rewardRoll = func() float64 { return 0 }
	createCheckinUsageAt(t, ctx, client, user.ID, "yesterday-spend", 1, time.Date(2026, 12, 1, 10, 0, 0, 0, beijing))

	status, err := svc.GetStatus(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, status.Eligible)
	require.Equal(t, CheckinRewardModeConsumption, status.RewardMode)

	result, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.1, result.BaseRewardAmount, 0.001)
	require.InDelta(t, 0.05, result.UsageRebateAmount, 0.001)
	require.InDelta(t, 0.15, result.TotalRewardAmount, 0.001)
}

func TestCheckinIgnoresRetiredSettingsWhenSaving(t *testing.T) {
	ctx := context.Background()
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(newCheckinServiceTestClient(t), nil, nil)
	svc.SetSettingRepository(settings)
	_, err := svc.UpdateConfig(ctx, *DefaultCheckinConfig())
	require.NoError(t, err)
	require.NotContains(t, settings.values, "checkin_min_daily_usage_count")
	require.NotContains(t, settings.values, "checkin_reward_mode")
	require.NotContains(t, settings.values, "checkin_scheduled_reward_mode")
	require.NotContains(t, settings.values, "checkin_scheduled_reward_date")
	require.NotContains(t, settings.values[SettingKeyCheckinRewardConfig], "tiers")
	require.NotContains(t, settings.values[SettingKeyCheckinRewardConfig], "usage_rebate")
}

func TestCheckinCalculationMatchesExactSpendBandAndCapsRebate(t *testing.T) {
	calculation := calculateConsumptionBasedCheckinReward(4.999, 1)
	require.Equal(t, 4.999, calculation.PreviousDayUsage)
	require.Equal(t, 0.1, calculation.BaseReward)
	require.Equal(t, 0.25, calculation.UsageRebate)
	require.Equal(t, 10.0, calculateConsumptionBasedCheckinReward(500, 0).UsageRebate)
}

func TestCheckinConsumptionModeRejectsPreviousDaySpendBelowTenCents(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	user := createCheckinTestUser(t, ctx, client, "low-spend-checkin@example.com", 0)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true})
	beijing := time.FixedZone("CST", 8*60*60)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	svc.now = func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, beijing) }
	createCheckinUsageAt(t, ctx, client, user.ID, "yesterday-low-spend", 0.099, time.Date(2026, 12, 1, 10, 0, 0, 0, beijing))

	status, err := svc.GetStatus(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.099, status.PreviousDayUsageAmount, 1e-9)
	require.False(t, status.Eligible)
	require.Equal(t, CheckinIneligibleReasonInsufficientPreviousDayUsage, status.IneligibleReason)
	_, err = svc.Checkin(ctx, user.ID)
	require.ErrorIs(t, err, ErrCheckinInsufficientPreviousDayUsage)
}

func TestSelectConsumptionBasedCheckinRewardUsesPreviousDayUsageBands(t *testing.T) {
	tests := []struct {
		name  string
		usage float64
		roll  float64
		want  float64
	}{
		{name: "below minimum", usage: 0.09, roll: 0, want: 0},
		{name: "minimum fixed reward", usage: 0.1, roll: 0.99, want: 0.1},
		{name: "below five remains fixed", usage: 4.99, roll: 0.5, want: 0.1},
		{name: "five starts first random band", usage: 5, roll: 0, want: 0.1},
		{name: "first random band maximum", usage: 49.99, roll: 1, want: 0.5},
		{name: "fifty starts second random band", usage: 50, roll: 0, want: 0.5},
		{name: "second random band maximum", usage: 99.99, roll: 1, want: 1},
		{name: "one hundred starts skewed band", usage: 100, roll: 0, want: 1},
		{name: "skewed band stays within maximum", usage: 100, roll: 1, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.InDelta(t, tt.want, selectConsumptionBasedCheckinReward(tt.usage, tt.roll), 0.0001)
		})
	}
}

func TestSelectConsumptionBasedCheckinRewardAverageIsNearOneTenAboveOneHundredUsage(t *testing.T) {
	const samples = 10000
	var total float64
	for index := 0; index < samples; index++ {
		total += selectConsumptionBasedCheckinReward(100, (float64(index)+0.5)/samples)
	}
	average := total / samples
	require.InDelta(t, 1.1, average, 0.015)
}

func TestCheckinServiceLoadsLegacyStreakMoneyRulesAsOneLotteryAttempt(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	settings := newCheckinSettingRepoStub()
	settings.values[SettingKeyCheckinRewardConfig] = `{
		"tiers":[{"amount":1,"probability":100,"sort_order":1}],
		"streak_enabled":true,
		"streak_rules":[{"day":7,"bonus_amount":10},{"day":15,"bonus_amount":15}]
	}`
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)

	loaded, err := svc.GetConfig(context.Background())
	require.NoError(t, err)
	require.Equal(t, []CheckinStreakRule{
		{Day: 7, LotteryAttempts: 1},
		{Day: 15, LotteryAttempts: 1},
	}, loaded.StreakRules)
}

func TestPreviousBeijingDayUsage(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "previous-day-usage@example.com", 10)
	group, err := client.Group.Create().SetName("previous-day-usage-group").Save(ctx)
	require.NoError(t, err)
	apiKey, err := client.APIKey.Create().
		SetUserID(createdUser.ID).
		SetKey("sk-previous-day-usage").
		SetName("previous day usage").
		SetGroupID(group.ID).
		Save(ctx)
	require.NoError(t, err)
	account, err := client.Account.Create().
		SetName("previous-day-usage-account").
		SetPlatform("anthropic").
		SetType("api_key").
		Save(ctx)
	require.NoError(t, err)

	createAt := func(requestID string, amount float64, createdAt time.Time) {
		t.Helper()
		_, createErr := client.UsageLog.Create().
			SetUserID(createdUser.ID).
			SetAPIKeyID(apiKey.ID).
			SetAccountID(account.ID).
			SetRequestID(requestID).
			SetModel("claude-test").
			SetTotalCost(amount).
			SetActualCost(amount).
			SetCreatedAt(createdAt).
			Save(ctx)
		require.NoError(t, createErr)
	}
	beijing := time.FixedZone("CST", 8*60*60)
	createAt("before", 100, time.Date(2026, 7, 31, 23, 59, 59, 0, beijing))
	createAt("at-start", 1.25, time.Date(2026, 8, 1, 0, 0, 0, 0, beijing))
	createAt("at-end", 2.75, time.Date(2026, 8, 1, 23, 59, 59, 0, beijing))
	createAt("after", 200, time.Date(2026, 8, 2, 0, 0, 0, 0, beijing))
	fullyGiftFundedAt := time.Date(2026, 8, 1, 12, 0, 0, 0, beijing)
	createCheckinUsageWithThresholdExempt(t, ctx, client, createdUser.ID, "previous-day-gift-funded", 6, 6, &fullyGiftFundedAt)

	svc := NewCheckinService(client, nil, nil)
	usage, err := svc.previousBeijingDayUsageExactUSDWithClient(ctx, client, createdUser.ID, "2026-08-02")
	require.NoError(t, err)
	require.Equal(t, 10.0, usage, "previous-day rebate must use full actual cost, including gift-funded usage")
}

func TestCheckinService_Checkin_UsageRebate(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "usage-rebate@example.com", 10)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled: true,
	})
	require.NoError(t, err)
	svc.rewardRoll = func() float64 { return 0 }
	beijing := time.FixedZone("CST", 8*60*60)
	svc.now = func() time.Time { return time.Date(2026, 8, 2, 9, 0, 0, 0, beijing) }
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "usage-rebate-first", 50, time.Date(2026, 8, 1, 12, 0, 0, 0, beijing))

	status, err := svc.GetStatus(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 50.0, status.PreviousDayUsageAmount)
	require.Equal(t, 2.5, status.EstimatedUsageRebate)

	result, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.False(t, result.AlreadyCheckedIn)
	require.Equal(t, 50.0, result.PreviousDayUsageAmount)
	require.Equal(t, 0.5, result.BaseRewardAmount)
	require.Equal(t, 2.5, result.UsageRebateAmount)
	require.Zero(t, result.BonusRewardAmount)
	require.Equal(t, 3.0, result.TotalRewardAmount)
	require.Equal(t, 13.0, result.BalanceAfter)

	record, err := client.UserCheckin.Query().Only(ctx)
	require.NoError(t, err)
	require.Equal(t, 50.0, record.PreviousDayUsageAmount)
	require.Equal(t, 2.5, record.UsageRebateAmount)
	require.Zero(t, record.RewardCapAdjustment)
}

func TestCheckinService_Checkin_IdempotentUsageSnapshot(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "usage-rebate-retry@example.com", 10)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled: true,
	})
	require.NoError(t, err)
	svc.rewardRoll = func() float64 { return 0 }
	beijing := time.FixedZone("CST", 8*60*60)
	svc.now = func() time.Time { return time.Date(2026, 8, 2, 9, 0, 0, 0, beijing) }
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "usage-retry-first", 10, time.Date(2026, 8, 1, 10, 0, 0, 0, beijing))

	first, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 0.5, first.UsageRebateAmount)
	require.Equal(t, 0.6, first.TotalRewardAmount)

	createCheckinUsageAt(t, ctx, client, createdUser.ID, "usage-retry-late", 90, time.Date(2026, 8, 1, 11, 0, 0, 0, beijing))
	second, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.True(t, second.AlreadyCheckedIn)
	require.Equal(t, first.PreviousDayUsageAmount, second.PreviousDayUsageAmount)
	require.Equal(t, first.UsageRebateAmount, second.UsageRebateAmount)
	require.Equal(t, first.TotalRewardAmount, second.TotalRewardAmount)

	userAfter, err := client.User.Get(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 10.6, userAfter.Balance)
}

func TestCheckinServiceCustomRewardConfigAndStreakLotteryAttempts(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "streak@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true})

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled:       true,
		StreakEnabled: true,
		StreakRules: []CheckinStreakRule{
			{Day: 3, LotteryAttempts: 7},
		},
	})
	require.NoError(t, err)
	svc.rewardRoll = func() float64 { return 0 }
	svc.now = func() time.Time {
		return time.Date(2026, 6, 1, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	}
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "first", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	first, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 1, first.StreakDay)
	require.Equal(t, 1.0, first.RewardAmount)

	svc.now = func() time.Time {
		return time.Date(2026, 6, 2, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	}
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "second", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	second, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 2, second.StreakDay)
	require.Equal(t, 1.0, second.RewardAmount)

	svc.now = func() time.Time {
		return time.Date(2026, 6, 3, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	}
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "third", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	third, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 3, third.StreakDay)
	require.Equal(t, 0.1, third.BaseRewardAmount)
	require.Zero(t, third.BonusRewardAmount)
	require.Equal(t, 7, third.LotteryAttemptsReward)
	require.Equal(t, 1.0, third.RewardAmount)
	require.Equal(t, 13.0, third.BalanceAfter)
	require.Equal(t, 7, client.LotteryAttemptWallet.Query().OnlyX(ctx).Balance)
}

func TestCheckinServiceStreakMilestoneCreditsLotteryAttemptsWithoutBonusBalance(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	user := createCheckinTestUser(t, ctx, client, "streak-lottery-attempts@example.com", 10)
	settings := newCheckinSettingRepoStub()
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	beijing := time.FixedZone("CST", 8*60*60)
	svc.now = func() time.Time { return time.Date(2026, 9, 7, 10, 0, 0, 0, beijing) }
	svc.rewardRoll = func() float64 { return 0 }

	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled:       true,
		StreakEnabled: true,
		StreakRules:   []CheckinStreakRule{{Day: 7, LotteryAttempts: 3}},
	})
	require.NoError(t, err)
	createPreviousCheckinDays(t, ctx, client, user.ID, time.Date(2026, 9, 1, 9, 0, 0, 0, beijing), 6)
	createCheckinUsageAt(t, ctx, client, user.ID, "prev", 38, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	first, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.False(t, first.AlreadyCheckedIn)
	require.Equal(t, 7, first.StreakDay)
	require.Equal(t, 2.0, first.TotalRewardAmount)
	require.Zero(t, first.BonusRewardAmount)
	require.Equal(t, 3, first.LotteryAttemptsReward)
	require.Equal(t, 12.0, first.BalanceAfter)

	walletBalance, err := lotteryAttemptBalance(ctx, client, user.ID)
	require.NoError(t, err)
	require.Equal(t, 3, walletBalance)
	require.Equal(t, 1, client.LotteryAttemptLedger.Query().CountX(ctx))

	second, err := svc.Checkin(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, second.AlreadyCheckedIn)
	require.Equal(t, 3, second.LotteryAttemptsReward)
	require.Equal(t, 3, client.LotteryAttemptWallet.Query().OnlyX(ctx).Balance)
	require.Equal(t, 1, client.LotteryAttemptLedger.Query().CountX(ctx))
}

func TestCheckinServiceLongStreakUsesFullHistory(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	ctx := context.Background()
	createdUser := createCheckinTestUser(t, ctx, client, "long-streak@example.com", 10)
	settings := newCheckinSettingRepoStub()
	setCheckinConfig(t, settings, CheckinConfig{Enabled: true})

	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(settings)
	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled:       true,
		StreakEnabled: true,
		StreakRules: []CheckinStreakRule{
			{Day: 120, LotteryAttempts: 50},
		},
	})
	require.NoError(t, err)

	loc := time.FixedZone("CST", 8*60*60)
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, loc)
	for day := 0; day < 119; day++ {
		current := start.AddDate(0, 0, day)
		_, err := client.UserCheckin.Create().
			SetUserID(createdUser.ID).
			SetCheckinDate(current.Format("2006-01-02")).
			SetStreakDay(day + 1).
			SetBaseRewardAmount(1).
			SetBonusRewardAmount(0).
			SetTotalRewardAmount(1).
			SetRewardAmount(1).
			SetBalanceBefore(10 + float64(day)).
			SetBalanceAfter(11 + float64(day)).
			SetCreatedAt(current).
			Save(ctx)
		require.NoError(t, err)
	}

	svc.now = func() time.Time {
		return start.AddDate(0, 0, 119)
	}
	svc.rewardRoll = func() float64 { return 0 }
	createCheckinUsageAt(t, ctx, client, createdUser.ID, "prev", 18, svc.now().In(svc.beijingLocation).AddDate(0, 0, -1))
	result, err := svc.Checkin(ctx, createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, 120, result.StreakDay)
	require.Equal(t, 120, result.LifetimeDays)
	require.Zero(t, result.BonusRewardAmount)
	require.Equal(t, 50, result.LotteryAttemptsReward)
	require.Equal(t, 1.0, result.RewardAmount)
}
