package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type invoiceRepositoryStub struct {
	created *InvoiceApplication
	input   InvoiceCreateInput
}

func (r *invoiceRepositoryStub) ListEligibleOrders(context.Context, int64) ([]InvoiceOrder, error) {
	return nil, nil
}

func (r *invoiceRepositoryStub) Create(_ context.Context, userID int64, input InvoiceCreateInput) (*InvoiceApplication, error) {
	r.input = input
	created := *r.created
	created.UserID = userID
	return &created, nil
}

func (r *invoiceRepositoryStub) ListByUser(context.Context, int64) ([]InvoiceApplication, error) {
	return nil, nil
}

func (r *invoiceRepositoryStub) ListForAdmin(context.Context, string) ([]InvoiceApplication, error) {
	return nil, nil
}

func (r *invoiceRepositoryStub) Review(context.Context, int64, int64, string, string) (*InvoiceApplication, error) {
	return nil, nil
}

func TestInvoiceServiceCreateDoesNotRequireClientDeductionQuote(t *testing.T) {
	repo := &invoiceRepositoryStub{created: &InvoiceApplication{
		ID:               12,
		InvoiceAmount:    20,
		BalanceDeduction: 1,
		Status:           "pending",
		CreatedAt:        time.Now(),
	}}
	svc := NewInvoiceService(repo, nil)

	application, err := svc.Create(context.Background(), 42, InvoiceCreateInput{
		OrderIDs:       []int64{12, 13, 12},
		Title:          " Example Ltd ",
		TaxpayerID:     " ab123456 ",
		RecipientEmail: " billing@example.com ",
	})

	require.NoError(t, err)
	require.Equal(t, []int64{12, 13}, repo.input.OrderIDs)
	require.Equal(t, "Example Ltd", repo.input.Title)
	require.Equal(t, "AB123456", repo.input.TaxpayerID)
	require.Equal(t, "billing@example.com", repo.input.RecipientEmail)
	require.Equal(t, 1.0, application.BalanceDeduction)
}

func TestInvoiceServiceCreateRejectsInvalidRecipientEmail(t *testing.T) {
	repo := &invoiceRepositoryStub{created: &InvoiceApplication{ID: 12}}
	svc := NewInvoiceService(repo, nil)

	_, err := svc.Create(context.Background(), 42, InvoiceCreateInput{
		OrderIDs: []int64{12}, Title: "Example Ltd", TaxpayerID: "AB123456", RecipientEmail: "Name <billing@example.com>",
	})

	require.ErrorIs(t, err, ErrInvoiceInvalidInput)
	require.Empty(t, repo.input.OrderIDs)
}
