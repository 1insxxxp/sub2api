//go:build integration

package repository

import (
	"context"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestOnlineRefundWalletRestoration(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo := newUserRepositoryWithSQL(client, integrationDB)
	u := mustCreateAffiliateWithdrawUser(t, client, "refund-wallet")
	_, err := client.ExecContext(ctx, `UPDATE users SET balance=100, gift_balance=70, online_principal=30, total_recharged=123 WHERE id=$1`, u.ID)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `INSERT INTO online_principal_recharges(order_id,user_id,principal) VALUES (900001,$1,30)`, u.ID)
	require.NoError(t, err)
	debit, err := repo.DeductOnlineRefund(ctx, u.ID, 900001, 50)
	require.NoError(t, err)
	require.InDelta(t, 50, debit, 1e-9)
	require.InDelta(t, 50, querySingleFloat(t, ctx, client, `SELECT gift_balance::double precision FROM users WHERE id=$1`, u.ID), 1e-9)
	require.NoError(t, repo.RestoreOnlineRefund(ctx, u.ID, 900001, debit))
	for field, want := range map[string]float64{"balance": 100, "gift_balance": 70, "online_principal": 30, "total_recharged": 123} {
		require.InDelta(t, want, querySingleFloat(t, ctx, client, `SELECT `+field+`::double precision FROM users WHERE id=$1`, u.ID), 1e-9, field)
	}
}

func TestOnlineRefundWalletRestorationAfterOtherChanges(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo := newUserRepositoryWithSQL(client, integrationDB)
	u := mustCreateAffiliateWithdrawUser(t, client, "refund-wallet-changes")
	_, err := client.ExecContext(ctx, `UPDATE users SET balance=100,gift_balance=70,online_principal=30,total_recharged=123 WHERE id=$1`, u.ID)
	require.NoError(t, err)
	debit, err := repo.DeductOnlineRefund(ctx, u.ID, 900002, 50)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE users SET balance=balance+10,gift_balance=gift_balance+10,total_recharged=total_recharged+10 WHERE id=$1`, u.ID)
	require.NoError(t, err)
	require.NoError(t, repo.RestoreOnlineRefund(ctx, u.ID, 900002, debit))
	for field, want := range map[string]float64{"balance": 110, "gift_balance": 80, "total_recharged": 133} {
		require.InDelta(t, want, querySingleFloat(t, ctx, client, `SELECT `+field+`::double precision FROM users WHERE id=$1`, u.ID), 1e-9, field)
	}
}

func TestOnlineRefundWalletLegacyHoldDoesNotGuessGift(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo := newUserRepositoryWithSQL(client, integrationDB)
	u := mustCreateAffiliateWithdrawUser(t, client, "refund-wallet-legacy")
	_, err := client.ExecContext(ctx, `UPDATE users SET balance=50,gift_balance=40,online_principal=0,total_recharged=123 WHERE id=$1`, u.ID)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `INSERT INTO online_principal_refund_holds(order_id,user_id,principal) VALUES (900003,$1,20)`, u.ID)
	require.NoError(t, err)
	require.NoError(t, repo.RestoreOnlineRefund(ctx, u.ID, 900003, 50))
	for field, want := range map[string]float64{"balance": 100, "gift_balance": 40, "online_principal": 20, "total_recharged": 123} {
		require.InDelta(t, want, querySingleFloat(t, ctx, client, `SELECT `+field+`::double precision FROM users WHERE id=$1`, u.ID), 1e-9, field)
	}
}
