package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type invoiceRepository struct{ db *sql.DB }

func NewInvoiceApplicationRepository(db *sql.DB) service.InvoiceApplicationRepository {
	return &invoiceRepository{db: db}
}

const invoiceEligibleOrders = `
		SELECT po.id, po.pay_amount, po.amount, po.bonus_amount,
		       COALESCE(NULLIF(UPPER(po.provider_snapshot->>'currency'), ''), 'CNY'), po.created_at
		FROM payment_orders po
		WHERE po.user_id=$1 AND po.status='COMPLETED' AND po.order_type='balance'
		  AND po.active_invoice_application_id IS NULL AND po.refund_amount = 0
		  AND po.amount > po.bonus_amount AND po.pay_amount > 0`

func (r *invoiceRepository) ListEligibleOrders(ctx context.Context, userID int64) ([]service.InvoiceOrder, error) {
	rows, err := r.db.QueryContext(ctx, invoiceEligibleOrders+` ORDER BY po.created_at DESC, po.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	orders := make([]service.InvoiceOrder, 0)
	for rows.Next() {
		var order service.InvoiceOrder
		if err := rows.Scan(&order.ID, &order.PaidAmount, &order.CreditedAmount, &order.BonusAmount, &order.Currency, &order.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

func (r *invoiceRepository) Create(ctx context.Context, userID int64, input service.InvoiceCreateInput) (*service.InvoiceApplication, error) {
	orderIDs, title, taxpayerID, recipientEmail := input.OrderIDs, input.Title, input.TaxpayerID, input.RecipientEmail
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock overlapping batches in the same order, then recheck eligibility under the lock.
	rows, err := tx.QueryContext(ctx, invoiceEligibleOrders+` AND po.id=ANY($2) ORDER BY po.id FOR UPDATE OF po`, userID, pq.Array(orderIDs))
	if err != nil {
		return nil, err
	}
	orders := make([]service.InvoiceOrder, 0, len(orderIDs))
	var currency string
	for rows.Next() {
		var order service.InvoiceOrder
		if err := rows.Scan(&order.ID, &order.PaidAmount, &order.CreditedAmount, &order.BonusAmount, &order.Currency, &order.CreatedAt); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if currency == "" {
			currency = order.Currency
		} else if currency != order.Currency {
			_ = rows.Close()
			return nil, service.ErrInvoiceMixedCurrencies
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(orders) != len(orderIDs) {
		return nil, service.ErrInvoiceOrderConflict
	}
	if currency != "CNY" {
		return nil, service.ErrInvoiceUnsupportedCurrency
	}

	var balance, giftBalance, onlinePrincipal decimal.Decimal
	if err := tx.QueryRowContext(ctx, `
		SELECT balance, gift_balance, online_principal
		FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, userID).
		Scan(&balance, &giftBalance, &onlinePrincipal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrInvoiceInvalidInput
		}
		return nil, err
	}

	var paidAmount, creditedAmount, deduction decimal.Decimal
	for _, order := range orders {
		paidAmount = paidAmount.Add(decimal.NewFromFloat(order.PaidAmount))
		creditedAmount = creditedAmount.Add(decimal.NewFromFloat(order.CreditedAmount))
		principal := decimal.NewFromFloat(order.CreditedAmount).Sub(decimal.NewFromFloat(order.BonusAmount))
		deduction = deduction.Add(principal.Mul(decimal.NewFromFloat(service.InvoiceTaxRate)))
	}
	creditedAmount = creditedAmount.Round(2)
	// Deduct from the balance unit using paid principal only. Round once to the
	// precision persisted by the deduction ledger so rejection restores the same amount.
	deduction = deduction.Round(4)
	feeAmount := deduction.Div(decimal.NewFromInt(5)).Round(2)
	invoiceAmount := paidAmount.Round(2).Add(feeAmount).Round(2)
	if !invoiceAmount.IsPositive() || deduction.GreaterThan(balance) {
		return nil, service.ErrInvoiceBalanceInsufficient
	}
	giftDeducted := decimal.Min(giftBalance, deduction)
	principalDeducted := decimal.Min(onlinePrincipal, deduction.Sub(giftDeducted))
	result, err := tx.ExecContext(ctx, `
		UPDATE users
		SET balance=balance-$1,
		    gift_balance=gift_balance-$2, online_principal=online_principal-$4,
		    updated_at=NOW()
		WHERE id=$3 AND deleted_at IS NULL AND balance >= $1`, deduction, giftDeducted, userID, principalDeducted)
	if err != nil {
		return nil, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if updated != 1 {
		return nil, service.ErrInvoiceBalanceInsufficient
	}

	application := &service.InvoiceApplication{
		UserID: userID, InvoiceType: "ordinary", Title: title, TaxpayerID: taxpayerID, RecipientEmail: recipientEmail,
		InvoiceItem: "technical_service_fee", InvoiceAmount: invoiceAmount.InexactFloat64(), FeeAmount: feeAmount.InexactFloat64(), Currency: currency,
		CreditedAmount: creditedAmount.InexactFloat64(), BalanceDeduction: deduction.InexactFloat64(), Status: "pending",
	}
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO invoice_applications(user_id, invoice_type, title, taxpayer_id, receiver_email, invoice_item, invoice_amount, fee_amount, currency, credited_amount, balance_deduction)
		VALUES($1, 'ordinary', $2, $3, $4, 'technical_service_fee', $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at`, userID, title, taxpayerID,
		recipientEmail, invoiceAmount.String(), feeAmount.String(), currency, creditedAmount.String(), deduction.String()).
		Scan(&application.ID, &application.CreatedAt, &application.UpdatedAt); err != nil {
		return nil, err
	}
	for _, order := range orders {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO invoice_application_orders(invoice_application_id, payment_order_id, paid_amount, credited_amount, currency)
			VALUES($1,$2,$3,$4,$5)`, application.ID, order.ID, order.PaidAmount, order.CreditedAmount, currency); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE payment_orders SET active_invoice_application_id=$1, updated_at=NOW()
		WHERE id=ANY($2) AND user_id=$3 AND status='COMPLETED' AND active_invoice_application_id IS NULL`,
		application.ID, pq.Array(orderIDs), userID); err != nil {
		return nil, err
	}
	var occupied int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM payment_orders
		WHERE id=ANY($1) AND active_invoice_application_id=$2`, pq.Array(orderIDs), application.ID).Scan(&occupied); err != nil {
		return nil, err
	}
	if occupied != len(orderIDs) {
		return nil, service.ErrInvoiceOrderConflict
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO invoice_balance_deductions(invoice_application_id, user_id, amount, gift_deducted, principal_deducted, balance_before, balance_after)
		VALUES($1,$2,$3,$4,$5,$6,$7)`, application.ID, userID, deduction.String(), giftDeducted.String(),
		principalDeducted, balance, balance.Sub(deduction)); err != nil {
		return nil, err
	}
	application.OrderIDs = append([]int64(nil), orderIDs...)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return application, nil
}

func (r *invoiceRepository) ListByUser(ctx context.Context, userID int64) ([]service.InvoiceApplication, error) {
	return r.list(ctx, `WHERE ia.user_id=$1`, userID)
}

func (r *invoiceRepository) ListForAdmin(ctx context.Context, status string) ([]service.InvoiceApplication, error) {
	if status == "" {
		return r.list(ctx, "", nil)
	}
	return r.list(ctx, `WHERE ia.status=$1`, status)
}

func (r *invoiceRepository) list(ctx context.Context, where string, arg any) ([]service.InvoiceApplication, error) {
	return queryInvoices(ctx, r.db, where, arg)
}

func queryInvoices(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, where string, arg any) ([]service.InvoiceApplication, error) {
	query := `SELECT ia.id, ia.user_id, ia.invoice_type, ia.title, ia.taxpayer_id, ia.invoice_item,
	                 ia.receiver_email, ia.invoice_amount, ia.fee_amount, ia.currency, ia.credited_amount, ia.balance_deduction, ia.status,
	                 ia.admin_note, ia.reviewed_by, ia.reviewed_at, ia.created_at, ia.updated_at,
	                 COALESCE(array_agg(iao.payment_order_id ORDER BY iao.payment_order_id) FILTER (WHERE iao.payment_order_id IS NOT NULL), '{}')
	          FROM invoice_applications ia LEFT JOIN invoice_application_orders iao ON iao.invoice_application_id=ia.id ` + where + `
	          GROUP BY ia.id ORDER BY ia.created_at DESC, ia.id DESC`
	var rows *sql.Rows
	var err error
	if arg == nil {
		rows, err = db.QueryContext(ctx, query)
	} else {
		rows, err = db.QueryContext(ctx, query, arg)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	applications := make([]service.InvoiceApplication, 0)
	for rows.Next() {
		var item service.InvoiceApplication
		var reviewedBy sql.NullInt64
		var reviewedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.UserID, &item.InvoiceType, &item.Title, &item.TaxpayerID, &item.InvoiceItem,
			&item.RecipientEmail, &item.InvoiceAmount, &item.FeeAmount, &item.Currency, &item.CreditedAmount, &item.BalanceDeduction, &item.Status,
			&item.AdminNote, &reviewedBy, &reviewedAt, &item.CreatedAt, &item.UpdatedAt, pq.Array(&item.OrderIDs)); err != nil {
			return nil, err
		}
		if reviewedBy.Valid {
			item.ReviewedBy = &reviewedBy.Int64
		}
		if reviewedAt.Valid {
			item.ReviewedAt = &reviewedAt.Time
		}
		applications = append(applications, item)
	}
	return applications, rows.Err()
}

func (r *invoiceRepository) Review(ctx context.Context, id, reviewerID int64, status, note string) (*service.InvoiceApplication, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var userID int64
	var deduction decimal.Decimal
	if err := tx.QueryRowContext(ctx, `SELECT user_id, balance_deduction FROM invoice_applications WHERE id=$1 AND status='pending' FOR UPDATE`, id).Scan(&userID, &deduction); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrInvoiceStatusConflict
		}
		return nil, err
	}
	if status == "rejected" {
		var giftDeducted, principalDeducted decimal.Decimal
		if err := tx.QueryRowContext(ctx, `SELECT gift_deducted,principal_deducted FROM invoice_balance_deductions WHERE invoice_application_id=$1 AND refunded_at IS NULL FOR UPDATE`, id).Scan(&giftDeducted, &principalDeducted); err != nil {
			return nil, err
		}
		if err := tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$1, gift_balance=LEAST(gift_balance+$2, GREATEST(balance+$1,0)), online_principal=online_principal+$4, updated_at=NOW() WHERE id=$3 AND deleted_at IS NULL RETURNING id`, deduction, giftDeducted, userID, principalDeducted).Scan(&userID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE invoice_balance_deductions SET refunded_at=NOW() WHERE invoice_application_id=$1 AND refunded_at IS NULL`, id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE payment_orders SET active_invoice_application_id=NULL, updated_at=NOW() WHERE active_invoice_application_id=$1`, id); err != nil {
			return nil, err
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE invoice_applications SET status=$1, admin_note=$2, reviewed_by=$3, reviewed_at=NOW(), updated_at=NOW() WHERE id=$4 AND status='pending'`, status, note, reviewerID, id)
	if err != nil {
		return nil, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed != 1 {
		return nil, service.ErrInvoiceStatusConflict
	}
	items, err := queryInvoices(ctx, tx, `WHERE ia.id=$1`, id)
	if err != nil {
		return nil, err
	}
	if len(items) != 1 {
		return nil, service.ErrInvoiceNotFound
	}
	return &items[0], tx.Commit()
}
