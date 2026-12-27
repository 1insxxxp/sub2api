//go:build unit

package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type rechargeAccrualTestRepo struct {
	*affiliateTierServiceRepoStub
	attempts       int
	sourceID       int64
	failFirst      bool
	failAll        bool
	attemptSources []int64
}

func (r *rechargeAccrualTestRepo) AccrueQuotaForRecharge(ctx context.Context, _, _ int64, amount float64, _ int, sourceID int64) (bool, error) {
	r.attempts++
	r.sourceID = sourceID
	r.attemptSources = append(r.attemptSources, sourceID)
	tx := dbent.TxFromContext(ctx)
	if tx == nil {
		return false, errors.New("source accrual must share the source transaction")
	}
	if _, err := tx.Client().ExecContext(ctx, "INSERT INTO rebate_effects(amount) VALUES ($1)", amount); err != nil {
		return false, err
	}
	if r.failAll || (r.failFirst && r.attempts == 1) {
		return false, errors.New("rebate write failed after a partial mutation")
	}
	return true, nil
}

func newRechargeSourceTestClient(t *testing.T) *dbent.Client {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("file:recharge-source-%d?mode=memory&cache=shared", time.Now().UnixNano()))
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { _ = client.Close() })
	_, err = client.ExecContext(context.Background(), `CREATE TABLE balance_recharge_records (
		redeem_code_id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, amount NUMERIC NOT NULL,
		rebate_state TEXT NOT NULL, rebate_tier_aware BOOLEAN NULL, refunded_amount NUMERIC NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	); CREATE TABLE rebate_effects(amount NUMERIC NOT NULL)`)
	require.NoError(t, err)
	return client
}

func rechargeSourceTestService() (*AffiliateService, *rechargeAccrualTestRepo) {
	inviterID := int64(42)
	repo := &rechargeAccrualTestRepo{affiliateTierServiceRepoStub: &affiliateTierServiceRepoStub{
		qualifiedCount: 10,
		inviteeSummary: &AffiliateSummary{UserID: 7, InviterID: &inviterID, CreatedAt: time.Now()},
		inviterSummary: &AffiliateSummary{UserID: inviterID},
	}}
	settings := newAffiliateTierServiceSettingRepo()
	settings.values[SettingKeyAffiliateEnabled] = "true"
	settings.values[SettingKeyAffiliateRebateRate] = "15"
	settings.values[SettingKeyAffiliateBronzeRate] = "16"
	settings.values[SettingKeyAffiliateSilverRate] = "18"
	settings.values[SettingKeyAffiliateGoldRate] = "20"
	return NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil), repo
}

func readRechargeSourceTestState(t *testing.T, client *dbent.Client, id int64) (string, int, float64) {
	t.Helper()
	rows, err := client.QueryContext(context.Background(), "SELECT rebate_state FROM balance_recharge_records WHERE redeem_code_id = $1", id)
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next())
	var state string
	require.NoError(t, rows.Scan(&state))
	rows.Close()
	rows, err = client.QueryContext(context.Background(), "SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM rebate_effects")
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next())
	var count int
	var sum float64
	require.NoError(t, rows.Scan(&count, &sum))
	return state, count, sum
}

func TestBalanceRechargeSourceRegistrationSharesRechargeTransaction(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSourceTestClient(t)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	txCtx := dbent.NewTxContext(ctx, tx)
	require.NoError(t, RegisterBalanceRecharge(txCtx, client, 99, 7, 100, BalanceRechargeRebatePending))
	require.NoError(t, tx.Rollback())
	rows, err := client.QueryContext(ctx, "SELECT COUNT(*) FROM balance_recharge_records")
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	require.Zero(t, count, "a rolled back credit cannot leave a refundable source")
}

func TestBalanceRechargeSourceSettlementKeepsTierDecisionAfterTierFailure(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	repo.failFirst = true
	require.NoError(t, RegisterBalanceRecharge(ctx, client, 99, 7, 100, BalanceRechargeRebatePending))

	_, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, true)

	require.ErrorContains(t, err, "rebate write failed")
	require.Equal(t, int64(99), repo.sourceID)
	state, count, sum := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.Zero(t, count, "a failed tier attempt must not settle a lower flat rebate")
	require.Zero(t, sum)

	repo.failFirst = false
	repo.qualifiedCount = 30
	rebate, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, true)
	require.NoError(t, err)
	require.Equal(t, 20.0, rebate, "retry must use the current gold-tier rate")
	state, count, sum = readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Equal(t, 1, count)
	require.Equal(t, 20.0, sum)
}

func TestBalanceRechargeSourceSettlementFailureKeepsPendingAndRollsBackRebate(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	repo.failAll = true
	require.NoError(t, RegisterBalanceRecharge(ctx, client, 99, 7, 100, BalanceRechargeRebatePending))

	_, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, false)

	require.ErrorContains(t, err, "rebate write failed")
	state, count, _ := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.Zero(t, count)
}

func TestBalanceRechargeSourceRetryPreservesFirstFlatDecision(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	repo.failAll = true
	require.NoError(t, RegisterBalanceRecharge(ctx, client, 99, 7, 100, BalanceRechargeRebatePending))

	_, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, false)
	require.ErrorContains(t, err, "rebate write failed")
	repo.failAll = false
	rebate, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, true)

	require.NoError(t, err)
	require.Equal(t, 15.0, rebate, "retry must keep the flat decision made by the original attempt")
	state, count, sum := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Equal(t, 1, count)
	require.Equal(t, 15.0, sum)
}

func TestBalanceRechargeSourceSettlementWithoutAffiliateResolvesZeroRebate(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSourceTestClient(t)
	require.NoError(t, RegisterBalanceRecharge(ctx, client, 99, 7, 100, BalanceRechargeRebatePending))
	var svc *AffiliateService

	rebate, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, 7, 100, false)

	require.NoError(t, err)
	require.Zero(t, rebate)
	state, count, _ := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Zero(t, count)
}

func TestBalanceRechargeSourceSettlementRejectsUnknownAndMismatchedSources(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		userID      int64
		amount      float64
	}{
		{"unknown", BalanceRechargeRebateUnknown, 7, 100},
		{"different user", BalanceRechargeRebatePending, 8, 100},
		{"different amount", BalanceRechargeRebatePending, 7, 101},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			client := newRechargeSourceTestClient(t)
			svc, repo := rechargeSourceTestService()
			require.NoError(t, RegisterBalanceRecharge(ctx, client, 99, 7, 100, tc.state))
			_, err := svc.ProcessBalanceRechargeRebate(ctx, client, 99, tc.userID, tc.amount, false)
			require.Error(t, err)
			require.Zero(t, repo.attempts)
		})
	}
}
