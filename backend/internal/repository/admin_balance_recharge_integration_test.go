//go:build integration

package repository

import (
	"context"
	"errors"
	"math"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type adminRechargeCreateInterceptor struct {
	service.RedeemCodeRepository
	create func(context.Context, *service.RedeemCode) error
}

func (r *adminRechargeCreateInterceptor) Create(ctx context.Context, code *service.RedeemCode) error {
	return r.create(ctx, code)
}

func adminRechargeService(client *dbent.Client, redeemRepo service.RedeemCodeRepository) service.AdminService {
	return service.NewAdminService(
		nil, NewUserRepository(client, integrationDB), nil, nil, nil, nil,
		redeemRepo, nil, nil, nil, nil, nil, nil, client,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
}

func TestAdminBalanceRechargeCommitsWalletAuditAndSourceTogether(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	u := mustCreateCommittedAffiliateWithdrawUser(t, "admin-credit-atomic", 0, 0, 0)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM redeem_codes WHERE used_by=$1`, u.ID)
	})
	const amount = 2.34567891
	const notes = "admin recharge atomic success"
	svc := adminRechargeService(client, NewRedeemCodeRepository(client))

	updated, err := svc.UpdateUserBalance(ctx, u.ID, amount, "add", notes)
	require.NoError(t, err)
	require.InDelta(t, 5.5+amount, updated.Balance, 1e-10)
	require.InDelta(t, updated.Balance, querySingleFloat(t, ctx, client,
		`SELECT balance FROM users WHERE id=$1`, u.ID), 1e-10)
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM redeem_codes
		WHERE used_by=$1 AND type='admin_balance' AND value=$2 AND status='used'
		AND source='admin' AND threshold_exempt=FALSE AND notes=$3`, u.ID, amount, notes))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*)
		FROM balance_recharge_records s JOIN redeem_codes c ON c.id=s.redeem_code_id
		WHERE s.user_id=$1 AND c.used_by=$1 AND c.notes=$2 AND s.amount=$3
		AND s.rebate_state='resolved' AND s.refunded_amount=0`, u.ID, notes, amount))
}

func TestAdminBalanceRechargeAuditFailureRollsBackWallet(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	u := mustCreateCommittedAffiliateWithdrawUser(t, "admin-credit-audit-fail", 0, 0, 0)
	createErr := errors.New("injected recharge audit creation failure")
	called := false
	redeemRepo := &adminRechargeCreateInterceptor{
		RedeemCodeRepository: NewRedeemCodeRepository(client),
		create: func(context.Context, *service.RedeemCode) error {
			called = true
			return createErr
		},
	}
	svc := adminRechargeService(client, redeemRepo)

	_, err := svc.UpdateUserBalance(ctx, u.ID, 2, "add", "admin recharge failed audit")
	require.ErrorIs(t, err, createErr)
	require.True(t, called, "the wallet credit must reach audit creation before failing")
	require.InDelta(t, 5.5, querySingleFloat(t, ctx, client,
		`SELECT balance FROM users WHERE id=$1`, u.ID), 1e-10)
	require.Zero(t, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM redeem_codes WHERE used_by=$1`, u.ID))
	require.Zero(t, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM balance_recharge_records WHERE user_id=$1`, u.ID))
}

func TestAdminBalanceRechargeSourceFailureRollsBackWalletAndAudit(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	u := mustCreateCommittedAffiliateWithdrawUser(t, "admin-credit-source-fail", 0, 0, 0)
	realRedeemRepo := NewRedeemCodeRepository(client)
	var auditID int64
	redeemRepo := &adminRechargeCreateInterceptor{
		RedeemCodeRepository: realRedeemRepo,
		create: func(opCtx context.Context, code *service.RedeemCode) error {
			if err := realRedeemRepo.Create(opCtx, code); err != nil {
				return err
			}
			auditID = code.ID
			// The real audit was inserted. Make the following source insert fail
			// its foreign key so all three writes must roll back together.
			code.ID = math.MaxInt64
			return nil
		},
	}
	svc := adminRechargeService(client, redeemRepo)

	_, err := svc.UpdateUserBalance(ctx, u.ID, 2, "add", "admin recharge failed source")
	require.ErrorContains(t, err, "register original balance recharge")
	require.Positive(t, auditID, "source registration must fail after a real audit insert")
	require.InDelta(t, 5.5, querySingleFloat(t, ctx, client,
		`SELECT balance FROM users WHERE id=$1`, u.ID), 1e-10)
	require.Zero(t, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM redeem_codes WHERE id=$1 OR used_by=$2`, auditID, u.ID))
	require.Zero(t, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM balance_recharge_records WHERE user_id=$1`, u.ID))
}
