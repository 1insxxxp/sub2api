package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type invoiceHandlerRepositoryStub struct {
	userID int64
	input  service.InvoiceCreateInput
}

func (r *invoiceHandlerRepositoryStub) ListEligibleOrders(context.Context, int64) ([]service.InvoiceOrder, error) {
	panic("unexpected ListEligibleOrders call")
}

func (r *invoiceHandlerRepositoryStub) Create(_ context.Context, userID int64, input service.InvoiceCreateInput) (*service.InvoiceApplication, error) {
	r.userID = userID
	r.input = input
	return &service.InvoiceApplication{UserID: userID, BalanceDeduction: 5, Status: "pending"}, nil
}

func (r *invoiceHandlerRepositoryStub) ListByUser(context.Context, int64) ([]service.InvoiceApplication, error) {
	panic("unexpected ListByUser call")
}

func (r *invoiceHandlerRepositoryStub) ListForAdmin(context.Context, string) ([]service.InvoiceApplication, error) {
	panic("unexpected ListForAdmin call")
}

func (r *invoiceHandlerRepositoryStub) Review(context.Context, int64, int64, string, string) (*service.InvoiceApplication, error) {
	panic("unexpected Review call")
}

func TestInvoiceCreateApplicationIgnoresClientFinancialFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &invoiceHandlerRepositoryStub{}
	handler := NewInvoiceHandler(service.NewInvoiceService(repo, nil))
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("POST", "/api/v1/invoices", strings.NewReader(`{
		"order_ids":[101,102],
		"title":"Example Ltd",
		"taxpayer_id":"AB123456",
		"recipient_email":"billing@example.com",
		"invoice_amount":1,
		"balance_deduction":0,
		"credited_amount":1,
		"status":"issued"
	}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})

	handler.CreateApplication(ctx)

	require.Equal(t, 200, recorder.Code)
	require.Equal(t, int64(42), repo.userID)
	require.Equal(t, service.InvoiceCreateInput{
		OrderIDs:       []int64{101, 102},
		Title:          "Example Ltd",
		TaxpayerID:     "AB123456",
		RecipientEmail: "billing@example.com",
	}, repo.input)
}

func TestInvoiceCreateApplicationRequiresRecipientEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &invoiceHandlerRepositoryStub{}
	handler := NewInvoiceHandler(service.NewInvoiceService(repo, nil))
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("POST", "/api/v1/invoices", strings.NewReader(`{
		"order_ids":[101],
		"title":"Example Ltd",
		"taxpayer_id":"AB123456"
	}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})

	handler.CreateApplication(ctx)

	require.Equal(t, 400, recorder.Code)
	require.Empty(t, repo.input.OrderIDs)
}
