//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func recoverRechargeSources(t *testing.T, svc *AffiliateService, client *dbent.Client) error {
	t.Helper()
	recoverer, ok := any(svc).(interface {
		RecoverPendingBalanceRechargeRebates(context.Context, *dbent.Client) error
	})
	require.True(t, ok, "pending recharge rebate settlement must have a recovery entry point")
	return recoverer.RecoverPendingBalanceRechargeRebates(context.Background(), client)
}

func registerRecoverableRecharge(t *testing.T, client *dbent.Client, id int64, state, kind string, tierAware any, old bool) {
	t.Helper()
	_, err := client.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS redeem_codes (id BIGINT PRIMARY KEY, type TEXT NOT NULL)`)
	require.NoError(t, err)
	_, err = client.ExecContext(context.Background(), `INSERT INTO redeem_codes(id,type) VALUES($1,$2)`, id, kind)
	require.NoError(t, err)
	require.NoError(t, RegisterBalanceRecharge(context.Background(), client, id, 7, 100, state))
	created := time.Now().UTC()
	if old {
		created = created.Add(-2 * time.Minute)
	}
	_, err = client.ExecContext(context.Background(), `UPDATE balance_recharge_records SET rebate_tier_aware=$2,created_at=$3,updated_at=$3 WHERE redeem_code_id=$1`, id, tierAware, created)
	require.NoError(t, err)
}

func TestBalanceRechargeRecoveryUsesOriginalModeAndSkipsIneligibleSources(t *testing.T) {
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	registerRecoverableRecharge(t, client, 99, BalanceRechargeRebatePending, RedeemTypeBalance, false, true)
	registerRecoverableRecharge(t, client, 100, BalanceRechargeRebatePending, AdjustmentTypeAdminBalance, nil, true)
	registerRecoverableRecharge(t, client, 101, BalanceRechargeRebateResolved, RedeemTypeBalance, nil, true)
	registerRecoverableRecharge(t, client, 102, BalanceRechargeRebateUnknown, RedeemTypeBalance, nil, true)
	registerRecoverableRecharge(t, client, 103, BalanceRechargeRebatePending, RedeemTypeBalance, nil, false)

	require.NoError(t, recoverRechargeSources(t, svc, client))
	require.Equal(t, 2, repo.attempts)
	for _, id := range []int64{99, 100} {
		state, count, sum := readRechargeSourceTestState(t, client, id)
		require.Equal(t, BalanceRechargeRebateResolved, state)
		require.Equal(t, 2, count)
		require.Equal(t, 33.0, sum, "the flat source accrues 15 and the admin tier source accrues 18")
	}
	state, _, _ := readRechargeSourceTestState(t, client, 102)
	require.Equal(t, BalanceRechargeRebateUnknown, state)
	state, _, _ = readRechargeSourceTestState(t, client, 103)
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.NoError(t, recoverRechargeSources(t, svc, client))
	require.Equal(t, 2, repo.attempts, "recovery cannot accrue a resolved source twice")
}

func TestBalanceRechargeRecoveryBoundsAndRotatesFailedSources(t *testing.T) {
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	for id := int64(1); id <= 52; id++ {
		registerRecoverableRecharge(t, client, id, BalanceRechargeRebatePending, RedeemTypeBalance, false, true)
	}
	repo.failAll = true
	require.ErrorContains(t, recoverRechargeSources(t, svc, client), "rebate write failed")
	require.Equal(t, 50, repo.attempts, "one cycle must have a fixed upper bound")
	state, count, _ := readRechargeSourceTestState(t, client, 1)
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.Zero(t, count, "failed settlement must not become a false zero rebate")

	repo.failAll = false
	repo.attempts = 0
	repo.attemptSources = nil
	require.NoError(t, recoverRechargeSources(t, svc, client))
	require.Equal(t, []int64{51, 52}, repo.attemptSources[:2], "failed sources must rotate behind sources not yet attempted")
	require.Equal(t, 50, repo.attempts)
	require.NoError(t, recoverRechargeSources(t, svc, client))
	_, count, sum := readRechargeSourceTestState(t, client, 1)
	require.Equal(t, 52, count)
	require.Equal(t, 780.0, sum)
}

func TestBalanceRechargeRecoveryLeavesRedeemPendingOnQualificationFailure(t *testing.T) {
	client := newRechargeSourceTestClient(t)
	svc, repo := rechargeSourceTestService()
	repo.reconcileInviteeErr = context.DeadlineExceeded
	registerRecoverableRecharge(t, client, 99, BalanceRechargeRebatePending, RedeemTypeBalance, nil, true)

	require.ErrorIs(t, recoverRechargeSources(t, svc, client), context.DeadlineExceeded)
	state, count, sum := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.Zero(t, count)
	require.Zero(t, sum)
	require.Zero(t, repo.attempts, "settlement must wait until the current tier can be resolved")

	repo.reconcileInviteeErr = nil
	repo.qualifiedCount = 30
	require.NoError(t, recoverRechargeSources(t, svc, client))
	state, count, sum = readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Equal(t, 1, count)
	require.Equal(t, 20.0, sum, "recovery must apply the inviter's current gold-tier rate")
}
