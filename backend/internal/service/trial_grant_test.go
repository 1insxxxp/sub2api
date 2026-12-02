//go:build unit

package service

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func newTrialGrantMock(t *testing.T) (*sql.Tx, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	mock.ExpectBegin()
	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectRollback()
		mock.ExpectClose()
		require.NoError(t, tx.Rollback())
		require.NoError(t, db.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})
	return tx, mock
}

func TestGrantSupportTrialBlocksUnreviewedApplications(t *testing.T) {
	for _, test := range []struct {
		status  string
		reason  string
		message string
	}{
		{"pending", "TRIAL_REVIEW_REQUIRED", "试吃申请正在审核，请等待审核结果"},
		{"rejected", "TRIAL_REJECTED", "试吃申请已被拒绝，请联系管理员复核"},
	} {
		t.Run(test.status, func(t *testing.T) {
			tx, mock := newTrialGrantMock(t)
			mock.ExpectQuery(`FROM support_trial_grants WHERE user_id=\$1`).WithArgs(int64(12)).
				WillReturnRows(sqlmock.NewRows([]string{"amount", "granted_at", "legacy"}))
			mock.ExpectQuery(`FROM redeem_codes`).WithArgs(int64(12)).
				WillReturnRows(sqlmock.NewRows([]string{"id", "granted_at"}))
			mock.ExpectQuery(`SELECT status,amount FROM onsite_trial_applications WHERE user_id=\$1 FOR UPDATE`).WithArgs(int64(12)).
				WillReturnRows(sqlmock.NewRows([]string{"status", "amount"}).AddRow(test.status, 25))

			trial, balance, err := GrantSupportTrial(context.Background(), tx, 12, 34, 15)

			require.Error(t, err)
			require.Equal(t, http.StatusConflict, infraerrors.Code(err))
			require.Equal(t, test.reason, infraerrors.Reason(err))
			require.Equal(t, test.message, infraerrors.Message(err))
			require.Nil(t, trial)
			require.Zero(t, balance)
		})
	}
}

func TestGrantSupportTrialAuthorizedUsesPendingSnapshot(t *testing.T) {
	tx, mock := newTrialGrantMock(t)
	grantedAt := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`FROM support_trial_grants WHERE user_id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"amount", "granted_at", "legacy"}))
	mock.ExpectQuery(`FROM redeem_codes`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "granted_at"}))
	mock.ExpectQuery(`SELECT status,amount FROM onsite_trial_applications WHERE user_id=\$1 FOR UPDATE`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "amount"}).AddRow("pending", 25))
	mock.ExpectQuery(`UPDATE users SET balance=balance\+\$2`).WithArgs(int64(12), 25).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(35.0))
	mock.ExpectQuery(`INSERT INTO redeem_codes`).WithArgs(sqlmock.AnyArg(), 25, int64(12), int64(34), "测试额度-25刀").
		WillReturnRows(sqlmock.NewRows([]string{"id", "used_at"}).AddRow(int64(56), grantedAt))
	mock.ExpectExec(`INSERT INTO support_trial_grants`).WithArgs(int64(12), 25, int64(34), int64(56), false, grantedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO onsite_trial_applications`).WithArgs(int64(12), 25, grantedAt, false).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT balance FROM users WHERE id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(35.0))

	trial, balance, err := grantSupportTrial(context.Background(), tx, 12, 34, 15, true)

	require.NoError(t, err)
	require.Equal(t, "granted", trial.Status)
	require.Equal(t, 25, trial.Amount)
	require.Equal(t, grantedAt, trial.GrantedAt)
	require.False(t, trial.Legacy)
	require.Equal(t, 35.0, balance)
}

func TestGrantSupportTrialAuthorizedStillBlocksRejected(t *testing.T) {
	tx, mock := newTrialGrantMock(t)
	mock.ExpectQuery(`FROM support_trial_grants WHERE user_id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"amount", "granted_at", "legacy"}))
	mock.ExpectQuery(`FROM redeem_codes`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "granted_at"}))
	mock.ExpectQuery(`SELECT status,amount FROM onsite_trial_applications WHERE user_id=\$1 FOR UPDATE`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "amount"}).AddRow("rejected", 25))

	trial, balance, err := grantSupportTrial(context.Background(), tx, 12, 34, 15, true)

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, infraerrors.Code(err))
	require.Equal(t, "TRIAL_REJECTED", infraerrors.Reason(err))
	require.Nil(t, trial)
	require.Zero(t, balance)
}

func TestGrantSupportTrialExistingMarkerRemainsIdempotent(t *testing.T) {
	tx, mock := newTrialGrantMock(t)
	grantedAt := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`FROM support_trial_grants WHERE user_id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"amount", "granted_at", "legacy"}).AddRow(25, grantedAt, false))
	mock.ExpectExec(`INSERT INTO onsite_trial_applications`).WithArgs(int64(12), 25, grantedAt, false).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT balance FROM users WHERE id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(35.0))

	trial, balance, err := GrantSupportTrial(context.Background(), tx, 12, 34, 15)

	require.NoError(t, err)
	require.Equal(t, "already_received", trial.Status)
	require.Equal(t, 25, trial.Amount)
	require.Equal(t, grantedAt, trial.GrantedAt)
	require.Equal(t, 35.0, balance)
}

func TestGrantSupportTrialLegacyGrantRemainsIdempotent(t *testing.T) {
	tx, mock := newTrialGrantMock(t)
	grantedAt := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`FROM support_trial_grants WHERE user_id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"amount", "granted_at", "legacy"}))
	mock.ExpectQuery(`FROM redeem_codes`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "granted_at"}).AddRow(int64(56), grantedAt))
	mock.ExpectExec(`INSERT INTO support_trial_grants`).WithArgs(int64(12), 15, int64(34), int64(56), true, grantedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO onsite_trial_applications`).WithArgs(int64(12), 15, grantedAt, true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT balance FROM users WHERE id=\$1`).WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(35.0))

	trial, balance, err := GrantSupportTrial(context.Background(), tx, 12, 34, 25)

	require.NoError(t, err)
	require.Equal(t, "already_received", trial.Status)
	require.Equal(t, 15, trial.Amount)
	require.True(t, trial.Legacy)
	require.Equal(t, 35.0, balance)
}
