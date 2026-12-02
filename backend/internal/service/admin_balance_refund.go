package service

import (
	"context"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrManualRefundSourceRequired = infraerrors.BadRequest("MANUAL_REFUND_SOURCE_REQUIRED", "select the original recharge source before refunding")
	ErrManualRefundSourceInvalid  = infraerrors.BadRequest("MANUAL_REFUND_SOURCE_INVALID", "the selected recharge does not belong to this user or cannot be refunded")
	ErrManualRefundAmountInvalid  = infraerrors.BadRequest("MANUAL_REFUND_AMOUNT_INVALID", "refund amount must be positive, have at most 8 decimal places and not exceed the remaining recharge or balance")
	ErrManualRefundPending        = infraerrors.Conflict("MANUAL_REFUND_PENDING", "the recharge or its rebate is still being processed; try again after it completes")
	ErrManualRefundConflict       = infraerrors.Conflict("MANUAL_REFUND_CONFLICT", "refund request conflicts with a previous refund or payment operation")
	ErrManualRefundRequestInvalid = infraerrors.BadRequest("MANUAL_REFUND_REQUEST_INVALID", "a stable refund request ID of at most 128 characters is required")
)

// RefundableRecharge identifies an original credit, never an inferred match to
// the current affiliate rate or to a nearby ledger timestamp.
type RefundableRecharge struct {
	ID               int64      `json:"id"`
	Type             string     `json:"type"`
	Amount           float64    `json:"amount"`
	RefundedAmount   float64    `json:"refunded_amount"`
	RefundableAmount float64    `json:"refundable_amount"`
	RebateAmount     *float64   `json:"rebate_amount"`
	RebateStatus     string     `json:"rebate_status"`
	Refundable       bool       `json:"refundable"`
	BlockedReason    string     `json:"blocked_reason"`
	UsedAt           *time.Time `json:"used_at"`
	Notes            string     `json:"notes"`
	PaymentOrderID   *int64     `json:"payment_order_id"`
}

type ManualBalanceRefundResult struct {
	RebateStatus string
	RebateAmount float64
}

// ManualBalanceRefundRepository commits the wallet adjustment, source totals,
// rebate clawback and audit record together. Request IDs remain idempotent after
// the HTTP idempotency cache expires.
type ManualBalanceRefundRepository interface {
	ListRefundableRecharges(ctx context.Context, userID int64, page, pageSize int) ([]RefundableRecharge, int64, error)
	RefundBalanceRecharge(ctx context.Context, userID, sourceID int64, amount float64, requestID, notes string) (*ManualBalanceRefundResult, error)
}

// AdminManualBalanceRefundService is a separate capability so callers that only
// manage user profiles do not need to depend on refund persistence.
type AdminManualBalanceRefundService interface {
	ListRefundableRecharges(ctx context.Context, userID int64, page, pageSize int) ([]RefundableRecharge, int64, error)
	RefundUserBalance(ctx context.Context, userID, sourceID int64, amount float64, requestID, notes string) (*User, error)
}

func (s *adminServiceImpl) ListRefundableRecharges(ctx context.Context, userID int64, page, pageSize int) ([]RefundableRecharge, int64, error) {
	if s.manualBalanceRefundRepo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("MANUAL_REFUND_UNAVAILABLE", "manual refund repository unavailable")
	}
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, 0, err
	}
	return s.manualBalanceRefundRepo.ListRefundableRecharges(ctx, userID, page, pageSize)
}

func (s *adminServiceImpl) RefundUserBalance(ctx context.Context, userID, sourceID int64, amount float64, requestID, notes string) (*User, error) {
	if sourceID <= 0 {
		return nil, ErrManualRefundSourceRequired
	}
	if !isPersistablePositiveBalanceAmount(amount) || QuantizeUsageBillingAmount(amount) != amount {
		return nil, ErrManualRefundAmountInvalid
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || len(requestID) > 128 {
		return nil, ErrManualRefundRequestInvalid
	}
	if s.manualBalanceRefundRepo == nil {
		return nil, infraerrors.ServiceUnavailable("MANUAL_REFUND_UNAVAILABLE", "manual refund repository unavailable")
	}
	if _, err := s.manualBalanceRefundRepo.RefundBalanceRecharge(ctx, userID, sourceID, amount, requestID, notes); err != nil {
		return nil, err
	}
	s.invalidateAdminBalanceCaches(ctx, userID)
	return s.userRepo.GetByID(ctx, userID)
}
