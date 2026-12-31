package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestInvoiceRepositoryCreateCalculatesRoundedFeeFromLockedOrders(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	createdAt := time.Date(2026, time.December, 28, 12, 0, 0, 0, time.UTC)
	orderIDs := []int64{101, 102}
	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT po\.id, po\.pay_amount.*FOR UPDATE OF po`).
		WithArgs(int64(42), pq.Array(orderIDs)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "pay_amount", "amount", "bonus_amount", "currency", "created_at"}).
			AddRow(101, 60.0, 300.0, 50.0, "CNY", createdAt).
			AddRow(102, 40.0, 200.0, 0.0, "CNY", createdAt))
	mock.ExpectQuery(`(?s)SELECT balance, gift_balance, online_principal`).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"balance", "gift_balance", "online_principal"}).AddRow("40.0000", "1.0000", "39.0000"))
	mock.ExpectExec(`UPDATE users`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), int64(42), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`INSERT INTO invoice_applications`).
		WithArgs(int64(42), "Example Ltd", "AB123456", "billing@example.com", "105.4", "5.4", "CNY", "500", "27").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(88, createdAt, createdAt))
	mock.ExpectExec(`INSERT INTO invoice_application_orders`).
		WithArgs(int64(88), int64(101), 60.0, 300.0, "CNY").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO invoice_application_orders`).
		WithArgs(int64(88), int64(102), 40.0, 200.0, "CNY").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE payment_orders`).
		WithArgs(int64(88), sqlmock.AnyArg(), int64(42)).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM payment_orders`).
		WithArgs(sqlmock.AnyArg(), int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	mock.ExpectExec(`INSERT INTO invoice_balance_deductions`).
		WithArgs(int64(88), int64(42), "27", "1", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	application, err := NewInvoiceApplicationRepository(db).Create(context.Background(), 42, service.InvoiceCreateInput{
		OrderIDs:       orderIDs,
		Title:          "Example Ltd",
		TaxpayerID:     "AB123456",
		RecipientEmail: "billing@example.com",
	})

	require.NoError(t, err)
	require.Equal(t, 105.4, application.InvoiceAmount)
	require.Equal(t, 5.4, application.FeeAmount)
	require.Equal(t, 27.0, application.BalanceDeduction)
	require.Equal(t, []int64{101, 102}, application.OrderIDs)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInvoiceRepositoryRejectedReviewRefundsFeeAndReleasesOrders(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	now := time.Date(2026, time.December, 28, 12, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT user_id, balance_deduction FROM invoice_applications WHERE id=\$1 AND status='pending' FOR UPDATE`).
		WithArgs(int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "balance_deduction"}).AddRow(42, "4.5"))
	mock.ExpectQuery(`SELECT gift_deducted,principal_deducted FROM invoice_balance_deductions`).
		WithArgs(int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{"gift_deducted", "principal_deducted"}).AddRow("1", "3.5"))
	mock.ExpectQuery(`UPDATE users SET balance=balance\+\$1`).
		WithArgs("4.5", "1", int64(42), "3.5").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	mock.ExpectExec(`UPDATE invoice_balance_deductions SET refunded_at=NOW\(\)`).
		WithArgs(int64(88)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE payment_orders SET active_invoice_application_id=NULL`).
		WithArgs(int64(88)).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`UPDATE invoice_applications SET status=\$1`).
		WithArgs("rejected", "not accepted", int64(9), int64(88)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT ia\.id, ia\.user_id, ia\.invoice_type`).
		WithArgs(int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "invoice_type", "title", "taxpayer_id", "invoice_item", "receiver_email", "invoice_amount", "fee_amount", "currency",
			"credited_amount", "balance_deduction", "status", "admin_note", "reviewed_by", "reviewed_at", "created_at", "updated_at", "order_ids",
		}).AddRow(88, 42, "ordinary", "Example Ltd", "AB123456", "technical_service_fee", "billing@example.com", 104.5, 4.5, "CNY", 500, 22.5, "rejected", "not accepted", 9, now, now, now, "{101,102}"))
	mock.ExpectCommit()

	application, err := NewInvoiceApplicationRepository(db).Review(context.Background(), 88, 9, "rejected", "not accepted")

	require.NoError(t, err)
	require.Equal(t, "rejected", application.Status)
	require.Equal(t, []int64{101, 102}, application.OrderIDs)
	require.Equal(t, 22.5, application.BalanceDeduction)
	require.NoError(t, mock.ExpectationsWereMet())
}
