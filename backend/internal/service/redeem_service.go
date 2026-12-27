package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/google/uuid"
)

var (
	ErrRedeemCodeNotFound                = infraerrors.NotFound("REDEEM_CODE_NOT_FOUND", "redeem code not found")
	ErrRedeemCodeUsed                    = infraerrors.Conflict("REDEEM_CODE_USED", "redeem code already used")
	ErrRedeemCodeExpired                 = infraerrors.Conflict("REDEEM_CODE_EXPIRED", "redeem code expired")
	ErrInsufficientBalance               = infraerrors.BadRequest("INSUFFICIENT_BALANCE", "余额不足，请充值后重试。")
	ErrRedeemRateLimited                 = infraerrors.TooManyRequests("REDEEM_RATE_LIMITED", "too many failed attempts, please try again later")
	ErrRedeemCodeLocked                  = infraerrors.Conflict("REDEEM_CODE_LOCKED", "redeem code is being processed, please try again")
	ErrRedeemBatchUserLimit              = infraerrors.Conflict("REDEEM_BATCH_USER_LIMIT", "activity redeem codes are limited to one per user")
	ErrRedeemCodeInvalidGiftBalance      = infraerrors.BadRequest("REDEEM_THRESHOLD_EXEMPT_INVALID", "gift balance redeem code must have a positive persistable amount")
	ErrBalanceTransferRedeemNotAllowed   = infraerrors.Forbidden("BALANCE_TRANSFER_REDEEM_NOT_ALLOWED", "user is not allowed to generate balance redeem codes")
	ErrBalanceTransferRedeemCodeUsed     = infraerrors.Conflict("BALANCE_TRANSFER_REDEEM_CODE_USED", "used balance transfer redeem codes cannot be deleted")
	ErrBalanceTransferRedeemCodeNotFound = infraerrors.NotFound(
		"BALANCE_TRANSFER_REDEEM_CODE_NOT_FOUND",
		"balance transfer redeem code not found",
	)
)

const (
	redeemMaxFailedAttempts            = 30
	redeemLockDuration                 = 10 * time.Second // 锁超时时间，防止死锁
	balanceTransferRedeemMaxBatchCount = 100
	maxPersistableBalanceAmount        = 1_000_000_000_000
)

type redeemRateLimitPolicy uint8

const (
	enforceRedeemRateLimit redeemRateLimitPolicy = iota
	bypassRedeemRateLimit
)

type ctxKeySkipRedeemAffiliate struct{}

// ContextSkipRedeemAffiliate returns a context that suppresses the redeem-level
// affiliate rebate. Used by payment fulfillment which handles rebate separately
// via applyAffiliateRebateForOrder (with audit-log deduplication).
func ContextSkipRedeemAffiliate(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKeySkipRedeemAffiliate{}, true)
}

// RedeemCache defines cache operations for redeem service
type RedeemCache interface {
	GetRedeemAttemptCount(ctx context.Context, userID int64) (int, error)
	IncrementRedeemAttemptCount(ctx context.Context, userID int64) error

	AcquireRedeemLock(ctx context.Context, code string, ttl time.Duration) (bool, error)
	ReleaseRedeemLock(ctx context.Context, code string) error
}

type RedeemCodeRepository interface {
	Create(ctx context.Context, code *RedeemCode) error
	CreateBatch(ctx context.Context, codes []RedeemCode) error
	GetByID(ctx context.Context, id int64) (*RedeemCode, error)
	GetByCode(ctx context.Context, code string) (*RedeemCode, error)
	Update(ctx context.Context, code *RedeemCode) error
	BatchUpdate(ctx context.Context, ids []int64, fields RedeemCodeBatchUpdateFields) (int64, error)
	Delete(ctx context.Context, id int64) error
	Use(ctx context.Context, id, userID int64) error

	List(ctx context.Context, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error)
	ListWithFilters(ctx context.Context, params pagination.PaginationParams, codeType, status, search string) ([]RedeemCode, *pagination.PaginationResult, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]RedeemCode, error)
	// ListByUserPaginated returns paginated balance/concurrency history for a specific user.
	// codeType filter is optional - pass empty string to return all types.
	ListByUserPaginated(ctx context.Context, userID int64, params pagination.PaginationParams, codeType string) ([]RedeemCode, *pagination.PaginationResult, error)
	// SumPositiveBalanceByUser returns the total recharged amount (sum of positive balance values) for a user.
	SumPositiveBalanceByUser(ctx context.Context, userID int64) (float64, error)
}

type RedeemCodeCreatorRepository interface {
	ListByCreator(ctx context.Context, userID int64, limit int) ([]RedeemCode, error)
	ListByCreatorPaginated(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error)
}

type BalanceTransferRedeemCodeDeleteRepository interface {
	DeleteBalanceTransferByCreator(ctx context.Context, userID, codeID int64) (*RedeemCode, error)
}

type BalanceTransferRedeemCodeBatchDeleteRepository interface {
	DeleteBalanceTransfersByCreator(ctx context.Context, userID int64, codeIDs []int64) ([]RedeemCode, error)
}

// OrdinaryBalanceRepository is the optional wallet capability used by
// secondary-admin balance transfers. It prevents gift funds from being
// converted into transferable redeem codes.
type OrdinaryBalanceRepository interface {
	DeductOrdinaryBalance(ctx context.Context, userID int64, amount float64) error
}

// GiftBalanceRepository is the optional wallet capability used to credit gift
// funds without increasing cumulative recharge.
type GiftBalanceRepository interface {
	CreditGiftBalance(ctx context.Context, userID int64, amount float64) error
}

// GenerateCodesRequest 生成兑换码请求
type GenerateCodesRequest struct {
	Count int     `json:"count"`
	Value float64 `json:"value"`
	Type  string  `json:"type"`
}

type GenerateBalanceTransferCodeInput struct {
	Amount           float64
	Count            int
	ExpiresInDays    int
	Notes            string
	SingleUsePerUser bool
	ThresholdExempt  bool
}

type ConvertBalanceToRedeemCodesInput struct {
	Value float64
	Count int
}

type ConvertBalanceToRedeemCodesResult struct {
	Codes      []RedeemCode
	TotalValue float64
	NewBalance float64
}

// RedeemCodeResponse 兑换码响应
type RedeemCodeResponse struct {
	Code      string    `json:"code"`
	Value     float64   `json:"value"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type NullableTimeUpdate struct {
	Set   bool
	Value *time.Time
}

type NullableInt64Update struct {
	Set   bool
	Value *int64
}

type RedeemCodeBatchUpdateFields struct {
	Status    *string
	ExpiresAt NullableTimeUpdate
	Notes     *string
	GroupID   NullableInt64Update

	// Core fields are intentionally modeled only so service validation can
	// reject payloads that try to mutate redemption value semantics in bulk.
	Type  *string
	Value *float64
}

func (f RedeemCodeBatchUpdateFields) HasChanges() bool {
	return f.Status != nil ||
		f.ExpiresAt.Set ||
		f.Notes != nil ||
		f.GroupID.Set ||
		f.Type != nil ||
		f.Value != nil
}

func (f RedeemCodeBatchUpdateFields) HasCoreFieldChanges() bool {
	return f.Type != nil || f.Value != nil
}

func (f RedeemCodeBatchUpdateFields) TouchesUsedSensitiveFields() bool {
	return f.Status != nil || f.ExpiresAt.Set || f.GroupID.Set
}

type RedeemCodeBatchUpdateInput struct {
	IDs    []int64
	Fields RedeemCodeBatchUpdateFields
}

type RedeemCodeBatchUpdateResult struct {
	Updated int64 `json:"updated"`
}

// RedeemService 兑换码服务
type RedeemService struct {
	redeemRepo           RedeemCodeRepository
	userRepo             UserRepository
	redeemUserRepo       RedeemUserAdjustmentRepository
	giftBalanceRepo      GiftBalanceRepository
	subscriptionService  *SubscriptionService
	cache                RedeemCache
	billingCacheService  *BillingCacheService
	entClient            *dbent.Client
	authCacheInvalidator APIKeyAuthCacheInvalidator
	affiliateService     *AffiliateService
}

// NewRedeemService 创建兑换码服务实例
func NewRedeemService(
	redeemRepo RedeemCodeRepository,
	userRepo UserRepository,
	subscriptionService *SubscriptionService,
	cache RedeemCache,
	billingCacheService *BillingCacheService,
	entClient *dbent.Client,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	affiliateService *AffiliateService,
) *RedeemService {
	redeemUserRepo, _ := userRepo.(RedeemUserAdjustmentRepository)
	giftBalanceRepo, _ := userRepo.(GiftBalanceRepository)
	return &RedeemService{
		redeemRepo:           redeemRepo,
		userRepo:             userRepo,
		redeemUserRepo:       redeemUserRepo,
		giftBalanceRepo:      giftBalanceRepo,
		subscriptionService:  subscriptionService,
		cache:                cache,
		billingCacheService:  billingCacheService,
		entClient:            entClient,
		authCacheInvalidator: authCacheInvalidator,
		affiliateService:     affiliateService,
	}
}

// GenerateRandomCode 生成随机兑换码
func (s *RedeemService) GenerateRandomCode() (string, error) {
	// 生成16字节随机数据
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}

	// 转换为十六进制字符串
	code := hex.EncodeToString(bytes)

	// 格式化为 XXXX-XXXX-XXXX-XXXX 格式
	parts := []string{
		strings.ToUpper(code[0:8]),
		strings.ToUpper(code[8:16]),
		strings.ToUpper(code[16:24]),
		strings.ToUpper(code[24:32]),
	}

	return strings.Join(parts, "-"), nil
}

// GenerateCodes 批量生成兑换码
func (s *RedeemService) GenerateCodes(ctx context.Context, req GenerateCodesRequest) ([]RedeemCode, error) {
	if req.Count <= 0 {
		return nil, errors.New("count must be greater than 0")
	}

	// 邀请码类型不需要数值，其他类型需要非零值（支持负数用于退款）
	if req.Type != RedeemTypeInvitation && req.Value == 0 {
		return nil, errors.New("value must not be zero")
	}

	if req.Count > 1000 {
		return nil, errors.New("cannot generate more than 1000 codes at once")
	}

	codeType := req.Type
	if codeType == "" {
		codeType = RedeemTypeBalance
	}

	// 邀请码类型的 value 设为 0
	value := req.Value
	if codeType == RedeemTypeInvitation {
		value = 0
	}

	codes := make([]RedeemCode, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		code, err := s.GenerateRandomCode()
		if err != nil {
			return nil, fmt.Errorf("generate code: %w", err)
		}

		codes = append(codes, RedeemCode{
			Code:   code,
			Type:   codeType,
			Value:  value,
			Status: StatusUnused,
		})
	}

	// 批量插入
	if err := s.redeemRepo.CreateBatch(ctx, codes); err != nil {
		return nil, fmt.Errorf("create batch codes: %w", err)
	}

	return codes, nil
}

// CreateCode creates a redeem code with caller-provided code value.
// It is primarily used by admin integrations that require an external order ID
// to be mapped to a deterministic redeem code.
func (s *RedeemService) CreateCode(ctx context.Context, code *RedeemCode) error {
	if code == nil {
		return errors.New("redeem code is required")
	}
	code.Code = strings.TrimSpace(code.Code)
	if code.Code == "" {
		return errors.New("code is required")
	}
	if code.Type == "" {
		code.Type = RedeemTypeBalance
	}
	if code.Type != RedeemTypeInvitation && code.Value == 0 {
		return errors.New("value must not be zero")
	}
	if code.Status == "" {
		code.Status = StatusUnused
	}
	if code.IsExpired() {
		return ErrRedeemCodeExpired
	}

	if err := s.redeemRepo.Create(ctx, code); err != nil {
		return fmt.Errorf("create redeem code: %w", err)
	}
	return nil
}

func (s *RedeemService) GenerateBalanceTransferCode(ctx context.Context, userID int64, input GenerateBalanceTransferCodeInput) (*RedeemCode, error) {
	input.Count = 1
	codes, err := s.GenerateBalanceTransferCodes(ctx, userID, input)
	if err != nil {
		return nil, err
	}
	if len(codes) == 0 {
		return nil, errors.New("no balance transfer redeem code generated")
	}
	code := codes[0]
	return &code, nil
}

func (s *RedeemService) GenerateBalanceTransferCodes(ctx context.Context, userID int64, input GenerateBalanceTransferCodeInput) ([]RedeemCode, error) {
	input.Amount = QuantizeUsageBillingAmount(input.Amount)
	if !isPersistablePositiveBalanceAmount(input.Amount) {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_AMOUNT_INVALID", "amount must be greater than 0")
	}
	if input.Count <= 0 || input.Count > balanceTransferRedeemMaxBatchCount {
		return nil, infraerrors.BadRequest(
			"BALANCE_TRANSFER_COUNT_INVALID",
			fmt.Sprintf("count must be between 1 and %d", balanceTransferRedeemMaxBatchCount),
		)
	}
	expiresInDays := input.ExpiresInDays
	if expiresInDays == 0 {
		expiresInDays = 30
	}
	if expiresInDays < 0 || expiresInDays > 3650 {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_EXPIRY_INVALID", "expires_in_days must be between 1 and 3650")
	}
	if s.userRepo == nil || s.redeemRepo == nil {
		return nil, errors.New("redeem service repositories are not configured")
	}
	ordinaryBalanceRepo, ok := s.userRepo.(OrdinaryBalanceRepository)
	if !ok {
		return nil, errors.New("user repository does not support ordinary balance deduction")
	}
	totalAmount := QuantizeUsageBillingAmount(input.Amount * float64(input.Count))
	if !isPersistablePositiveBalanceAmount(totalAmount) {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_AMOUNT_INVALID", "total amount is outside the supported balance range")
	}

	create := func(opCtx context.Context) ([]RedeemCode, error) {
		user, err := s.userRepo.GetByID(opCtx, userID)
		if err != nil {
			return nil, err
		}
		if !user.IsActive() {
			return nil, ErrUserNotActive
		}
		if !user.BalanceRedeemCodeEnabled && !user.CanAccessAdminWorkbench() {
			return nil, ErrBalanceTransferRedeemNotAllowed
		}

		if err := ordinaryBalanceRepo.DeductOrdinaryBalance(opCtx, userID, totalAmount); err != nil {
			if errors.Is(err, ErrBalanceNegative) {
				return nil, ErrInsufficientBalance
			}
			return nil, fmt.Errorf("deduct user balance: %w", err)
		}

		expiresAt := time.Now().UTC().AddDate(0, 0, expiresInDays)
		createdBy := userID
		var batchID *string
		if input.SingleUsePerUser {
			generatedBatchID := uuid.NewString()
			batchID = &generatedBatchID
		}

		codes := make([]RedeemCode, 0, input.Count)
		for i := 0; i < input.Count; i++ {
			codeValue, err := GenerateRedeemCode()
			if err != nil {
				return nil, fmt.Errorf("generate redeem code: %w", err)
			}
			code := RedeemCode{
				Code:            codeValue,
				Type:            RedeemTypeBalance,
				Value:           input.Amount,
				Status:          StatusUnused,
				CreatedBy:       &createdBy,
				Notes:           strings.TrimSpace(input.Notes),
				Source:          RedeemCodeSourceUserBalanceTransfer,
				ExpiresAt:       &expiresAt,
				BatchID:         batchID,
				ValidityDays:    expiresInDays,
				ThresholdExempt: input.ThresholdExempt,
			}
			if err := s.redeemRepo.Create(opCtx, &code); err != nil {
				return nil, fmt.Errorf("create balance transfer redeem code: %w", err)
			}
			codes = append(codes, code)
		}
		return codes, nil
	}

	var (
		codes []RedeemCode
		err   error
	)
	if s.entClient != nil {
		tx, txErr := s.entClient.Tx(ctx)
		if txErr != nil {
			return nil, fmt.Errorf("begin transaction: %w", txErr)
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()

		codes, err = create(txCtx)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit transaction: %w", err)
		}
	} else {
		codes, err = create(ctx)
		if err != nil {
			return nil, err
		}
	}

	s.invalidateBalanceTransferCreatorCaches(ctx, userID)
	return codes, nil
}

func (s *RedeemService) ConvertBalanceToRedeemCodes(ctx context.Context, userID int64, input ConvertBalanceToRedeemCodesInput) (*ConvertBalanceToRedeemCodesResult, error) {
	codes, err := s.GenerateBalanceTransferCodes(ctx, userID, GenerateBalanceTransferCodeInput{
		Amount: input.Value,
		Count:  input.Count,
	})
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("read balance after converting redeem codes: %w", err)
	}

	return &ConvertBalanceToRedeemCodesResult{
		Codes:      codes,
		TotalValue: input.Value * float64(input.Count),
		NewBalance: user.Balance,
	}, nil
}

func isPersistablePositiveBalanceAmount(amount float64) bool {
	return amount > 0 && amount < maxPersistableBalanceAmount &&
		!math.IsNaN(amount) && !math.IsInf(amount, 0)
}

func (s *RedeemService) ListGeneratedBalanceTransferCodes(ctx context.Context, userID int64, limit int) ([]RedeemCode, error) {
	repo, ok := s.redeemRepo.(RedeemCodeCreatorRepository)
	if !ok {
		return nil, errors.New("redeem code repository does not support creator listing")
	}
	return repo.ListByCreator(ctx, userID, limit)
}

func (s *RedeemService) ListGeneratedBalanceTransferCodesPaginated(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	repo, ok := s.redeemRepo.(RedeemCodeCreatorRepository)
	if !ok {
		return nil, nil, errors.New("redeem code repository does not support creator listing")
	}
	return repo.ListByCreatorPaginated(ctx, userID, params)
}

func (s *RedeemService) DeleteGeneratedBalanceTransferCode(ctx context.Context, userID, codeID int64) (*RedeemCode, error) {
	if codeID <= 0 {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_REDEEM_CODE_ID_INVALID", "redeem code id must be positive")
	}
	if s.userRepo == nil || s.redeemRepo == nil {
		return nil, errors.New("redeem service repositories are not configured")
	}
	deleteRepo, ok := s.redeemRepo.(BalanceTransferRedeemCodeDeleteRepository)
	if !ok {
		return nil, errors.New("redeem code repository does not support atomic balance transfer deletion")
	}

	deleteCode := func(opCtx context.Context) (*RedeemCode, error) {
		code, err := deleteRepo.DeleteBalanceTransferByCreator(opCtx, userID, codeID)
		if err != nil {
			return nil, err
		}
		if code.Value <= 0 {
			return nil, infraerrors.Conflict("BALANCE_TRANSFER_REDEEM_CODE_INVALID", "balance transfer redeem code value is invalid")
		}

		if balanceTransferRedeemCodeShouldRefund(code) {
			if _, err := s.userRepo.AdjustBalance(opCtx, userID, code.Value); err != nil {
				return nil, fmt.Errorf("refund balance transfer redeem code: %w", err)
			}
		}
		return code, nil
	}

	var (
		deleted *RedeemCode
		err     error
	)
	if s.entClient != nil {
		tx, txErr := s.entClient.Tx(ctx)
		if txErr != nil {
			return nil, fmt.Errorf("begin transaction: %w", txErr)
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()

		deleted, err = deleteCode(txCtx)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit transaction: %w", err)
		}
	} else {
		deleted, err = deleteCode(ctx)
		if err != nil {
			return nil, err
		}
	}

	s.invalidateBalanceTransferCreatorCaches(ctx, userID)
	return deleted, nil
}

func (s *RedeemService) DeleteGeneratedBalanceTransferCodes(ctx context.Context, userID int64, codeIDs []int64) ([]RedeemCode, error) {
	ids, err := normalizeBalanceTransferRedeemCodeIDs(codeIDs)
	if err != nil {
		return nil, err
	}
	if s.userRepo == nil || s.redeemRepo == nil {
		return nil, errors.New("redeem service repositories are not configured")
	}
	deleteRepo, ok := s.redeemRepo.(BalanceTransferRedeemCodeBatchDeleteRepository)
	if !ok {
		return nil, errors.New("redeem code repository does not support atomic balance transfer batch deletion")
	}

	deleteCodes := func(opCtx context.Context) ([]RedeemCode, error) {
		codes, err := deleteRepo.DeleteBalanceTransfersByCreator(opCtx, userID, ids)
		if err != nil {
			return nil, err
		}
		if len(codes) != len(ids) {
			return nil, ErrBalanceTransferRedeemCodeNotFound
		}

		var totalRefund float64
		for _, code := range codes {
			if code.Value <= 0 {
				return nil, infraerrors.Conflict("BALANCE_TRANSFER_REDEEM_CODE_INVALID", "balance transfer redeem code value is invalid")
			}
			if balanceTransferRedeemCodeShouldRefund(&code) {
				totalRefund += code.Value
			}
		}

		if totalRefund > 0 {
			if _, err := s.userRepo.AdjustBalance(opCtx, userID, totalRefund); err != nil {
				return nil, fmt.Errorf("refund balance transfer redeem codes: %w", err)
			}
		}
		return codes, nil
	}

	var deleted []RedeemCode
	if s.entClient != nil {
		tx, txErr := s.entClient.Tx(ctx)
		if txErr != nil {
			return nil, fmt.Errorf("begin transaction: %w", txErr)
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()

		deleted, err = deleteCodes(txCtx)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit transaction: %w", err)
		}
	} else {
		deleted, err = deleteCodes(ctx)
		if err != nil {
			return nil, err
		}
	}

	s.invalidateBalanceTransferCreatorCaches(ctx, userID)
	return deleted, nil
}

func balanceTransferRedeemCodeShouldRefund(code *RedeemCode) bool {
	return code != nil && code.Status != StatusUsed && code.UsedBy == nil
}

func normalizeBalanceTransferRedeemCodeIDs(codeIDs []int64) ([]int64, error) {
	if len(codeIDs) == 0 {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_REDEEM_CODE_IDS_REQUIRED", "redeem code ids are required")
	}
	if len(codeIDs) > balanceTransferRedeemMaxBatchCount {
		return nil, infraerrors.BadRequest(
			"BALANCE_TRANSFER_REDEEM_CODE_IDS_INVALID",
			fmt.Sprintf("cannot delete more than %d redeem codes at once", balanceTransferRedeemMaxBatchCount),
		)
	}

	seen := make(map[int64]struct{}, len(codeIDs))
	ids := make([]int64, 0, len(codeIDs))
	for _, id := range codeIDs {
		if id <= 0 {
			return nil, infraerrors.BadRequest("BALANCE_TRANSFER_REDEEM_CODE_ID_INVALID", "redeem code id must be positive")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, infraerrors.BadRequest("BALANCE_TRANSFER_REDEEM_CODE_IDS_REQUIRED", "redeem code ids are required")
	}
	return ids, nil
}

func (s *RedeemService) invalidateBalanceTransferCreatorCaches(ctx context.Context, userID int64) {
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.billingCacheService == nil {
		return
	}
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
	}()
}

func (s *RedeemService) BatchUpdate(ctx context.Context, input *RedeemCodeBatchUpdateInput) (*RedeemCodeBatchUpdateResult, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_INVALID", "batch update input is required")
	}
	if len(input.IDs) == 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_IDS_REQUIRED", "ids are required")
	}
	if !input.Fields.HasChanges() {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_EMPTY", "at least one field must be selected")
	}
	if input.Fields.HasCoreFieldChanges() {
		return nil, infraerrors.BadRequest("REDEEM_CODE_CORE_FIELDS_IMMUTABLE", "type and value cannot be batch updated")
	}

	ids := make([]int64, 0, len(input.IDs))
	seen := make(map[int64]struct{}, len(input.IDs))
	for _, id := range input.IDs {
		if id <= 0 {
			return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_INVALID_ID", "ids must be positive")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_IDS_REQUIRED", "ids are required")
	}

	if input.Fields.Status != nil {
		switch *input.Fields.Status {
		case StatusUnused, StatusDisabled:
		default:
			return nil, infraerrors.BadRequest("REDEEM_CODE_STATUS_INVALID", "status must be unused or disabled")
		}
	}
	if input.Fields.ExpiresAt.Set && input.Fields.ExpiresAt.Value != nil {
		expiresAt := input.Fields.ExpiresAt.Value.UTC()
		if !expiresAt.After(time.Now().UTC()) {
			return nil, infraerrors.BadRequest("REDEEM_CODE_EXPIRES_AT_INVALID", "expires_at must be in the future")
		}
		input.Fields.ExpiresAt.Value = &expiresAt
	}
	if input.Fields.GroupID.Set && input.Fields.GroupID.Value != nil && *input.Fields.GroupID.Value <= 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_INVALID", "group_id must be positive")
	}

	updated, err := s.redeemRepo.BatchUpdate(ctx, ids, input.Fields)
	if err != nil {
		return nil, err
	}
	return &RedeemCodeBatchUpdateResult{Updated: updated}, nil
}

// checkRedeemRateLimit 检查用户兑换错误次数是否超限
func (s *RedeemService) checkRedeemRateLimit(ctx context.Context, userID int64) error {
	if s.cache == nil {
		return nil
	}

	count, err := s.cache.GetRedeemAttemptCount(ctx, userID)
	if err != nil {
		// Redis 出错时不阻止用户操作
		return nil
	}

	if count >= redeemMaxFailedAttempts {
		return ErrRedeemRateLimited
	}

	return nil
}

// incrementRedeemErrorCount 增加用户兑换错误计数
func (s *RedeemService) incrementRedeemErrorCount(ctx context.Context, userID int64) {
	if s.cache == nil {
		return
	}

	_ = s.cache.IncrementRedeemAttemptCount(ctx, userID)
}

// acquireRedeemLock 尝试获取兑换码的分布式锁
// 返回 true 表示获取成功，false 表示锁已被占用
func (s *RedeemService) acquireRedeemLock(ctx context.Context, code string) bool {
	if s.cache == nil {
		return true // 无 Redis 时降级为不加锁
	}

	ok, err := s.cache.AcquireRedeemLock(ctx, code, redeemLockDuration)
	if err != nil {
		// Redis 出错时不阻止操作，依赖数据库层面的状态检查
		return true
	}
	return ok
}

// releaseRedeemLock 释放兑换码的分布式锁
func (s *RedeemService) releaseRedeemLock(ctx context.Context, code string) {
	if s.cache == nil {
		return
	}

	_ = s.cache.ReleaseRedeemLock(ctx, code)
}

func unsupportedRedeemTypeError(codeType string) error {
	if codeType == RedeemTypeInvitation {
		return infraerrors.BadRequest("REDEEM_CODE_UNSUPPORTED_TYPE", "invitation codes can only be used during registration")
	}
	return infraerrors.BadRequest("REDEEM_CODE_UNSUPPORTED_TYPE", fmt.Sprintf("unsupported redeem type: %s", codeType))
}

// Redeem 使用兑换码
func (s *RedeemService) Redeem(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.redeem(ctx, userID, code, enforceRedeemRateLimit)
}

// redeemForPaymentFulfillment is restricted to trusted payment fulfillment.
// Payment retries must not be blocked by, or contribute to, a user's public
// redeem failure counter. All code validation and transactional updates remain
// identical to the public redemption path.
type onlineRechargePrincipal struct {
	orderID int64
	amount  float64
}

func (s *RedeemService) redeemForPaymentFulfillment(ctx context.Context, userID int64, code string, principal ...onlineRechargePrincipal) (*RedeemCode, error) {
	return s.redeem(ContextSkipRedeemAffiliate(ctx), userID, code, bypassRedeemRateLimit, principal...)
}

// RedeemForAdminFulfillment is restricted to trusted admin fulfillment.
// Admin retries must not be blocked by, or contribute to, a user's public
// redeem failure counter. Unlike payment fulfillment, the normal redeem-level
// affiliate rebate remains enabled.
func (s *RedeemService) RedeemForAdminFulfillment(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.redeem(ctx, userID, code, bypassRedeemRateLimit)
}

func (s *RedeemService) redeem(ctx context.Context, userID int64, code string, rateLimitPolicy redeemRateLimitPolicy, principal ...onlineRechargePrincipal) (*RedeemCode, error) {
	if rateLimitPolicy == enforceRedeemRateLimit {
		if err := s.checkRedeemRateLimit(ctx, userID); err != nil {
			return nil, err
		}
	}

	// 获取分布式锁，防止同一兑换码并发使用
	if !s.acquireRedeemLock(ctx, code) {
		return nil, ErrRedeemCodeLocked
	}
	defer s.releaseRedeemLock(ctx, code)

	// 查找兑换码
	redeemCode, err := s.redeemRepo.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrRedeemCodeNotFound) {
			if rateLimitPolicy == enforceRedeemRateLimit {
				s.incrementRedeemErrorCount(ctx, userID)
			}
			return nil, ErrRedeemCodeNotFound
		}
		return nil, fmt.Errorf("get redeem code: %w", err)
	}

	// 检查兑换码状态和码本身的过期时间
	if redeemCode.IsExpired() {
		if rateLimitPolicy == enforceRedeemRateLimit {
			s.incrementRedeemErrorCount(ctx, userID)
		}
		return nil, ErrRedeemCodeExpired
	}
	if !redeemCode.CanUse() {
		if rateLimitPolicy == enforceRedeemRateLimit {
			s.incrementRedeemErrorCount(ctx, userID)
		}
		return nil, ErrRedeemCodeUsed
	}

	// 验证兑换码类型的前置条件。邀请码属于注册流程，不能通过普通兑换接口使用。
	switch redeemCode.Type {
	case RedeemTypeBalance, RedeemTypeConcurrency:
	case RedeemTypeSubscription:
		if redeemCode.GroupID == nil {
			return nil, infraerrors.BadRequest("REDEEM_CODE_INVALID", "invalid subscription redeem code: missing group_id")
		}
	default:
		return nil, unsupportedRedeemTypeError(redeemCode.Type)
	}
	if redeemCode.ThresholdExempt {
		if redeemCode.Type != RedeemTypeBalance || !isPersistableGiftBalanceAmount(redeemCode.Value) {
			return nil, ErrRedeemCodeInvalidGiftBalance
		}
		if s.giftBalanceRepo == nil {
			return nil, errors.New("user repository does not support gift balance credit")
		}
	}

	// 获取用户信息
	_, err = s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	// 使用数据库事务保证兑换码标记与权益发放的原子性
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 将事务放入 context，使 repository 方法能够使用同一事务
	txCtx := dbent.NewTxContext(ctx, tx)

	if redeemCode.BatchID != nil && strings.TrimSpace(*redeemCode.BatchID) != "" {
		_, claimErr := tx.Client().RedeemBatchClaim.Create().
			SetBatchID(strings.TrimSpace(*redeemCode.BatchID)).
			SetUserID(userID).
			SetRedeemCodeID(redeemCode.ID).
			Save(txCtx)
		if claimErr != nil {
			if dbent.IsConstraintError(claimErr) {
				s.incrementRedeemErrorCount(ctx, userID)
				return nil, ErrRedeemBatchUserLimit
			}
			return nil, fmt.Errorf("claim redeem batch: %w", claimErr)
		}
	}

	// 【关键】先标记兑换码为已使用，确保并发安全
	// 利用数据库乐观锁（WHERE status = 'unused'）保证原子性
	if err := s.redeemRepo.Use(txCtx, redeemCode.ID, userID); err != nil {
		if errors.Is(err, ErrRedeemCodeNotFound) || errors.Is(err, ErrRedeemCodeUsed) {
			return nil, ErrRedeemCodeUsed
		}
		return nil, fmt.Errorf("mark code as used: %w", err)
	}

	// 执行兑换逻辑（兑换码已被锁定，此时可安全操作）
	switch redeemCode.Type {
	case RedeemTypeBalance:
		amount := redeemCode.Value
		if redeemCode.ThresholdExempt {
			if err := s.giftBalanceRepo.CreditGiftBalance(txCtx, userID, amount); err != nil {
				return nil, fmt.Errorf("credit gift balance: %w", err)
			}
		} else if amount < 0 {
			if s.redeemUserRepo == nil {
				return nil, errors.New("user repository does not support atomic redeem balance adjustments")
			}
			if err := s.redeemUserRepo.ApplyRedeemBalanceAdjustment(txCtx, userID, amount); err != nil {
				return nil, fmt.Errorf("update user balance: %w", err)
			}
		} else if err := s.userRepo.UpdateBalance(txCtx, userID, amount); err != nil {
			return nil, fmt.Errorf("update user balance: %w", err)
		}
		if len(principal) == 1 && principal[0].amount > 0 {
			if recorder, ok := s.userRepo.(interface {
				RecordOnlinePrincipal(context.Context, int64, int64, float64) error
			}); ok {
				if err := recorder.RecordOnlinePrincipal(txCtx, userID, principal[0].orderID, min(amount, principal[0].amount)); err != nil {
					return nil, fmt.Errorf("record recharge principal: %w", err)
				}
			}
		}

	case RedeemTypeConcurrency:
		delta := int(redeemCode.Value)
		if delta < 0 {
			if s.redeemUserRepo == nil {
				return nil, errors.New("user repository does not support atomic redeem concurrency adjustments")
			}
			if err := s.redeemUserRepo.ApplyRedeemConcurrencyAdjustment(txCtx, userID, delta); err != nil {
				return nil, fmt.Errorf("update user concurrency: %w", err)
			}
		} else if err := s.userRepo.UpdateConcurrency(txCtx, userID, delta); err != nil {
			return nil, fmt.Errorf("update user concurrency: %w", err)
		}

	case RedeemTypeSubscription:
		validityDays := redeemCode.ValidityDays
		if validityDays < 0 {
			// 负数天数：缩短订阅，减到 0 则取消订阅
			if err := s.reduceOrCancelSubscription(txCtx, userID, *redeemCode.GroupID, -validityDays, redeemCode.Code); err != nil {
				return nil, fmt.Errorf("reduce or cancel subscription: %w", err)
			}
		} else {
			if validityDays == 0 {
				validityDays = 30
			}
			_, _, err := s.subscriptionService.AssignOrExtendSubscription(txCtx, &AssignSubscriptionInput{
				UserID:       userID,
				GroupID:      *redeemCode.GroupID,
				ValidityDays: validityDays,
				AssignedBy:   0, // 系统分配
				Notes:        fmt.Sprintf("通过兑换码 %s 兑换", redeemCode.Code),
			})
			if err != nil {
				return nil, fmt.Errorf("assign or extend subscription: %w", err)
			}
		}

	default:
		return nil, unsupportedRedeemTypeError(redeemCode.Type)
	}
	// Ordinary positive credits need a durable source before becoming visible.
	// Online payment fulfillment records its source on the payment-order ledger.
	trackRechargeSource := redeemCode.Type == RedeemTypeBalance && redeemCode.Value > 0 &&
		!redeemCode.ThresholdExempt && redeemCode.Source != RedeemCodeSourceUserBalanceTransfer &&
		ctx.Value(ctxKeySkipRedeemAffiliate{}) == nil
	if trackRechargeSource {
		if err := RegisterBalanceRecharge(txCtx, s.entClient, redeemCode.ID, userID, redeemCode.Value, BalanceRechargeRebatePending); err != nil {
			return nil, err
		}
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	// 事务提交成功后失效缓存
	s.invalidateRedeemCaches(ctx, userID, redeemCode)

	// 余额类正数兑换码触发邀请返利（best-effort，失败不影响兑换结果）。
	// 用户余额转赠码来自其他用户已扣除的余额，不能再次产生邀请返佣。
	if redeemCode.Type == RedeemTypeBalance && redeemCode.Value > 0 && redeemCode.Source != RedeemCodeSourceUserBalanceTransfer {
		tierAware, prepareErr := s.tryPrepareTierAwareAffiliateRebateForRedeem(ctx, userID)
		if prepareErr != nil {
			if trackRechargeSource {
				logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate settlement pending until tier is available for code %d user %d: %v", redeemCode.ID, userID, prepareErr)
			} else {
				logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate skipped because tier is unavailable for code %d user %d: %v", redeemCode.ID, userID, prepareErr)
			}
		} else if trackRechargeSource {
			rebate, rebateErr := s.affiliateService.ProcessBalanceRechargeRebate(ctx, s.entClient, redeemCode.ID, userID, redeemCode.Value, tierAware)
			if rebateErr != nil {
				logger.LegacyPrintf("service.redeem", "[Redeem] source rebate settlement pending for code %d user %d: %v", redeemCode.ID, userID, rebateErr)
			} else if rebate > 0 {
				logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate accrued %.8f for inviter of user %d", rebate, userID)
			}
		} else {
			s.tryAccrueAffiliateRebateForRedeem(ctx, userID, redeemCode.Value, tierAware)
		}
	}

	// 重新获取更新后的兑换码
	redeemCode, err = s.redeemRepo.GetByID(ctx, redeemCode.ID)
	if err != nil {
		return nil, fmt.Errorf("get updated redeem code: %w", err)
	}

	return redeemCode, nil
}

func isPersistableGiftBalanceAmount(amount float64) bool {
	return isPersistablePositiveBalanceAmount(amount) && QuantizeUsageBillingAmount(amount) == amount
}

// invalidateRedeemCaches 失效兑换相关的缓存
func (s *RedeemService) invalidateRedeemCaches(ctx context.Context, userID int64, redeemCode *RedeemCode) {
	switch redeemCode.Type {
	case RedeemTypeBalance:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
		go func() {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
		}()
	case RedeemTypeConcurrency:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
	case RedeemTypeSubscription:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
		if redeemCode.GroupID != nil {
			groupID := *redeemCode.GroupID
			go func() {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = s.billingCacheService.InvalidateSubscription(cacheCtx, userID, groupID)
			}()
		}
	}
}

func (s *RedeemService) tryAccrueAffiliateRebateForRedeem(ctx context.Context, userID int64, amount float64, tierAware bool) {
	if ctx.Value(ctxKeySkipRedeemAffiliate{}) != nil {
		return
	}
	if s.affiliateService == nil {
		return
	}
	if !s.affiliateService.IsEnabled(ctx) {
		return
	}
	var (
		rebate float64
		err    error
	)
	if tierAware {
		rebate, err = s.affiliateService.AccrueTierAwareInviteRebateForOrder(ctx, userID, amount, nil)
		if err != nil {
			logger.LegacyPrintf("service.redeem", "[Redeem] tier-aware affiliate rebate skipped for user %d amount %.2f: %v", userID, amount, err)
			return
		}
	} else {
		rebate, err = s.affiliateService.AccrueInviteRebate(ctx, userID, amount)
	}
	if err != nil {
		logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate failed for user %d amount %.2f: %v", userID, amount, err)
		return
	}
	if rebate > 0 {
		logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate accrued %.8f for inviter of user %d", rebate, userID)
	}
}

func (s *RedeemService) tryPrepareTierAwareAffiliateRebateForRedeem(ctx context.Context, userID int64) (bool, error) {
	if ctx.Value(ctxKeySkipRedeemAffiliate{}) != nil {
		return false, nil
	}
	if s.affiliateService == nil {
		return false, nil
	}
	if !s.affiliateService.IsEnabled(ctx) {
		return false, nil
	}
	if err := s.affiliateService.ReconcilePendingAffiliateQualifications(ctx); err != nil {
		return false, fmt.Errorf("reconcile pending affiliate qualifications: %w", err)
	}
	if err := s.affiliateService.ReconcileInviteeQualification(ctx, userID); err != nil {
		return false, fmt.Errorf("reconcile invitee qualification: %w", err)
	}
	return true, nil
}

// GetByID 根据ID获取兑换码
func (s *RedeemService) GetByID(ctx context.Context, id int64) (*RedeemCode, error) {
	code, err := s.redeemRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get redeem code: %w", err)
	}
	return code, nil
}

// GetByCode 根据Code获取兑换码
func (s *RedeemService) GetByCode(ctx context.Context, code string) (*RedeemCode, error) {
	redeemCode, err := s.redeemRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get redeem code: %w", err)
	}
	return redeemCode, nil
}

// List 获取兑换码列表（管理员功能）
func (s *RedeemService) List(ctx context.Context, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	codes, pagination, err := s.redeemRepo.List(ctx, params)
	if err != nil {
		return nil, nil, fmt.Errorf("list redeem codes: %w", err)
	}
	return codes, pagination, nil
}

// Delete 删除兑换码（管理员功能）
func (s *RedeemService) Delete(ctx context.Context, id int64) error {
	// 检查兑换码是否存在
	code, err := s.redeemRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get redeem code: %w", err)
	}

	// 不允许删除已使用的兑换码
	if code.IsUsed() {
		return infraerrors.Conflict("REDEEM_CODE_DELETE_USED", "cannot delete used redeem code")
	}

	if err := s.redeemRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete redeem code: %w", err)
	}

	return nil
}

// GetStats 获取兑换码统计信息
func (s *RedeemService) GetStats(ctx context.Context) (map[string]any, error) {
	// TODO: 实现统计逻辑
	// 统计未使用、已使用的兑换码数量
	// 统计总面值等

	stats := map[string]any{
		"total_codes":  0,
		"unused_codes": 0,
		"used_codes":   0,
		"total_value":  0.0,
	}

	return stats, nil
}

// GetUserHistory 获取用户的兑换历史
func (s *RedeemService) GetUserHistory(ctx context.Context, userID int64, limit int) ([]RedeemCode, error) {
	codes, err := s.redeemRepo.ListByUser(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("get user redeem history: %w", err)
	}
	return codes, nil
}

func (s *RedeemService) GetUserHistoryPaginated(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	codes, result, err := s.redeemRepo.ListByUserPaginated(ctx, userID, params, "")
	if err != nil {
		return nil, nil, fmt.Errorf("get user redeem history: %w", err)
	}
	return codes, result, nil
}

// reduceOrCancelSubscription 缩短订阅天数，剩余天数 <= 0 时取消订阅
func (s *RedeemService) reduceOrCancelSubscription(ctx context.Context, userID, groupID int64, reduceDays int, code string) error {
	sub, err := s.subscriptionService.userSubRepo.GetByUserIDAndGroupID(ctx, userID, groupID)
	if err != nil {
		return ErrSubscriptionNotFound
	}

	// Redemption already owns a transaction. Lock and reread the subscription
	// before computing changes: the redeem-code lock cannot serialize different
	// codes (or an administrator renewal) targeting the same subscription.
	sub, err = s.subscriptionService.userSubRepo.GetByIDForUpdate(ctx, sub.ID)
	if err != nil {
		return fmt.Errorf("lock subscription for reduction: %w", err)
	}

	now := time.Now()
	if s.subscriptionService.now != nil {
		now = s.subscriptionService.now()
	}
	// Preserve calendar-day semantics without rounding away the remaining hours.
	newExpiresAt := sub.ExpiresAt.AddDate(0, 0, -reduceDays)

	notes := fmt.Sprintf("通过兑换码 %s 退款扣减 %d 天", code, reduceDays)

	if !newExpiresAt.After(now) {
		// 剩余天数不足，直接取消订阅
		if err := s.subscriptionService.userSubRepo.UpdateStatus(ctx, sub.ID, SubscriptionStatusExpired); err != nil {
			return fmt.Errorf("cancel subscription: %w", err)
		}
		// 设置过期时间为当前时间
		if err := s.subscriptionService.userSubRepo.ExtendExpiry(ctx, sub.ID, now); err != nil {
			return fmt.Errorf("set subscription expiry: %w", err)
		}
	} else {
		// 缩短天数
		if err := s.subscriptionService.userSubRepo.ExtendExpiry(ctx, sub.ID, newExpiresAt); err != nil {
			return fmt.Errorf("reduce subscription: %w", err)
		}
	}

	// 追加备注
	newNotes := sub.Notes
	if newNotes != "" {
		newNotes += "\n"
	}
	newNotes += notes
	if err := s.subscriptionService.userSubRepo.UpdateNotes(ctx, sub.ID, newNotes); err != nil {
		return fmt.Errorf("update subscription notes: %w", err)
	}

	// 失效缓存
	s.subscriptionService.InvalidateSubCache(userID, groupID)

	return nil
}
