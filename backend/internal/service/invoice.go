package service

import (
	"context"
	"log"
	"net/mail"
	"regexp"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const InvoiceTaxRate = 0.05

var invoiceTaxpayerIDPattern = regexp.MustCompile(`^[A-Z0-9]{6,32}$`)

var (
	ErrInvoiceInvalidInput        = infraerrors.BadRequest("INVOICE_INVALID_INPUT", "invoice request is invalid")
	ErrInvoiceOrderConflict       = infraerrors.Conflict("INVOICE_ORDER_CONFLICT", "one or more orders are already attached to an active invoice")
	ErrInvoiceMixedCurrencies     = infraerrors.BadRequest("INVOICE_MIXED_CURRENCIES", "orders with different currencies cannot be combined")
	ErrInvoiceUnsupportedCurrency = infraerrors.BadRequest("INVOICE_CURRENCY_UNSUPPORTED", "invoice requests require CNY orders")
	ErrInvoiceBalanceInsufficient = infraerrors.BadRequest("INVOICE_BALANCE_INSUFFICIENT", "available balance is insufficient for the invoice fee")
	ErrInvoiceNotFound            = infraerrors.NotFound("INVOICE_NOT_FOUND", "invoice application not found")
	ErrInvoiceStatusConflict      = infraerrors.Conflict("INVOICE_STATUS_CONFLICT", "invoice application status has changed")
)

type InvoiceOrder struct {
	ID             int64     `json:"id"`
	PaidAmount     float64   `json:"paid_amount"`
	CreditedAmount float64   `json:"credited_amount"`
	BonusAmount    float64   `json:"bonus_amount"`
	Currency       string    `json:"currency"`
	CreatedAt      time.Time `json:"created_at"`
}

type InvoiceApplication struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	OrderIDs         []int64    `json:"order_ids"`
	InvoiceType      string     `json:"invoice_type"`
	Title            string     `json:"title"`
	TaxpayerID       string     `json:"taxpayer_id"`
	RecipientEmail   string     `json:"recipient_email"`
	InvoiceItem      string     `json:"invoice_item"`
	InvoiceAmount    float64    `json:"invoice_amount"`
	FeeAmount        float64    `json:"fee_amount"`
	Currency         string     `json:"currency"`
	CreditedAmount   float64    `json:"credited_amount"`
	BalanceDeduction float64    `json:"balance_deduction"`
	Status           string     `json:"status"`
	AdminNote        string     `json:"admin_note"`
	ReviewedBy       *int64     `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type InvoiceCreateInput struct {
	OrderIDs       []int64
	Title          string
	TaxpayerID     string
	RecipientEmail string
}

type InvoiceApplicationRepository interface {
	ListEligibleOrders(ctx context.Context, userID int64) ([]InvoiceOrder, error)
	Create(ctx context.Context, userID int64, input InvoiceCreateInput) (*InvoiceApplication, error)
	ListByUser(ctx context.Context, userID int64) ([]InvoiceApplication, error)
	ListForAdmin(ctx context.Context, status string) ([]InvoiceApplication, error)
	Review(ctx context.Context, id, reviewerID int64, status, note string) (*InvoiceApplication, error)
}

type InvoiceService struct {
	repo  InvoiceApplicationRepository
	users *UserService
}

func NewInvoiceService(repo InvoiceApplicationRepository, users *UserService) *InvoiceService {
	return &InvoiceService{repo: repo, users: users}
}

func (s *InvoiceService) invalidate(ctx context.Context, userID int64) {
	if s.users == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if s.users.authCacheInvalidator != nil {
		s.users.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.users.billingCache != nil {
		if err := s.users.billingCache.InvalidateUserBalance(ctx, userID); err != nil {
			log.Printf("invoice balance cache invalidation for user %d: %v", userID, err)
		}
	}
}

func (s *InvoiceService) ListEligibleOrders(ctx context.Context, userID int64) ([]InvoiceOrder, error) {
	return s.repo.ListEligibleOrders(ctx, userID)
}

func (s *InvoiceService) Create(ctx context.Context, userID int64, input InvoiceCreateInput) (*InvoiceApplication, error) {
	orderIDs := make([]int64, 0, len(input.OrderIDs))
	seen := make(map[int64]struct{}, len(input.OrderIDs))
	for _, id := range input.OrderIDs {
		if id <= 0 {
			return nil, ErrInvoiceInvalidInput
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		orderIDs = append(orderIDs, id)
	}
	if userID <= 0 || len(orderIDs) == 0 || len(input.OrderIDs) > 100 {
		return nil, ErrInvoiceInvalidInput
	}
	title := strings.TrimSpace(input.Title)
	taxpayerID := strings.ToUpper(strings.TrimSpace(input.TaxpayerID))
	recipientEmail := strings.TrimSpace(input.RecipientEmail)
	parsedEmail, emailErr := mail.ParseAddress(recipientEmail)
	if len([]rune(title)) == 0 || len([]rune(title)) > 200 || !invoiceTaxpayerIDPattern.MatchString(taxpayerID) ||
		len(recipientEmail) > 254 || emailErr != nil || parsedEmail.Address != recipientEmail {
		return nil, ErrInvoiceInvalidInput
	}

	input.OrderIDs, input.Title, input.TaxpayerID, input.RecipientEmail = orderIDs, title, taxpayerID, recipientEmail
	application, err := s.repo.Create(ctx, userID, input)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID)
	return application, nil
}

func (s *InvoiceService) ListByUser(ctx context.Context, userID int64) ([]InvoiceApplication, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *InvoiceService) ListForAdmin(ctx context.Context, status string) ([]InvoiceApplication, error) {
	if status != "" && status != "pending" && status != "issued" && status != "rejected" {
		return nil, ErrInvoiceInvalidInput
	}
	return s.repo.ListForAdmin(ctx, status)
}

func (s *InvoiceService) Review(ctx context.Context, id, reviewerID int64, status, note string) (*InvoiceApplication, error) {
	if id <= 0 || reviewerID <= 0 || (status != "issued" && status != "rejected") || len([]rune(strings.TrimSpace(note))) > 1000 {
		return nil, ErrInvoiceInvalidInput
	}
	application, err := s.repo.Review(ctx, id, reviewerID, status, strings.TrimSpace(note))
	if err != nil {
		return nil, err
	}
	if status == "rejected" {
		s.invalidate(ctx, application.UserID)
	}
	return application, nil
}
