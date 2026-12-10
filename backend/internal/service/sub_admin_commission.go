package service

import (
	"context"
	"math"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

var (
	ErrSubAdminCommissionForbidden     = infraerrors.Forbidden("SUB_ADMIN_COMMISSION_FORBIDDEN", "group is not assigned to this secondary admin")
	ErrSubAdminCommissionRateInvalid   = infraerrors.BadRequest("SUB_ADMIN_COMMISSION_RATE_INVALID", "commission rate must be between 0 and 1")
	ErrSubAdminCommissionUserInvalid   = infraerrors.BadRequest("SUB_ADMIN_COMMISSION_USER_INVALID", "target user must be a secondary admin")
	ErrSubAdminCommissionRepoMissing   = infraerrors.InternalServer("SUB_ADMIN_COMMISSION_REPO_MISSING", "sub-admin commission repository is not configured")
	ErrSubAdminCommissionTargetInvalid = infraerrors.BadRequest("SUB_ADMIN_COMMISSION_TARGET_INVALID", "user ID must be positive")
)

type SubAdminCommissionGrant struct {
	ID            int64
	SubAdminID    int64
	SubAdminEmail string
	GroupID       int64
	GroupName     string
	GrantedDate   string
	Enabled       bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type SubAdminCommissionCalendarDay struct {
	Date             string
	Enabled          bool
	ActualCost       float64
	CommissionAmount float64
}

type SubAdminCommissionMonthlyReport struct {
	Days   []SubAdminCommissionCalendarDay
	Groups []SubAdminCommissionMonthlyGroup
}

type SubAdminCommissionMonthlyGroup struct {
	GroupID   int64
	GroupName string
	Days      []SubAdminCommissionCalendarDay
}

type SubAdminCommissionDayGroup struct {
	GroupID          int64
	GroupName        string
	Requests         int64
	TotalTokens      int64
	ActualCost       float64
	CommissionAmount float64
}

type SubAdminCommissionExclusion = SubAdminCommissionInterval
type SubAdminCommissionInclusion = SubAdminCommissionInterval

// SubAdminCommissionInterval describes a currently active inclusion or exclusion.
// Closed intervals remain in storage so past reports never change on removal.
type SubAdminCommissionInterval struct {
	ID        int64
	UserID    int64
	UserEmail string
	Username  string
	Notes     string
	StartedAt time.Time
}

type SubAdminCommissionUsageLog struct {
	ID                  int64
	RequestID           string
	CreatedAt           time.Time
	UserID              int64
	UserEmail           string
	APIKeyID            int64
	APIKeyName          string
	GroupID             int64
	GroupName           string
	Model               string
	RequestedModel      *string
	InputTokens         int
	OutputTokens        int
	CacheCreationTokens int
	CacheReadTokens     int
	ActualCost          float64
}

type ReplaceSubAdminCommissionGrantsInput struct {
	SubAdminID int64
	GroupIDs   []int64
	OperatorID int64
	Now        time.Time
}

type SubAdminCommissionRepository interface {
	ListAllGrants(ctx context.Context) ([]SubAdminCommissionGrant, error)
	ListGrantsForSubAdmin(ctx context.Context, subAdminID int64) ([]SubAdminCommissionGrant, error)
	ReplaceGrants(ctx context.Context, input ReplaceSubAdminCommissionGrantsInput, grantedDate string) ([]SubAdminCommissionGrant, error)
	ListMonthlyReport(ctx context.Context, subAdminID int64, month string, commissionRate float64, now time.Time) (SubAdminCommissionMonthlyReport, error)
	ListCalendar(ctx context.Context, subAdminID int64, month string, commissionRate float64, now time.Time) ([]SubAdminCommissionCalendarDay, error)
	ListDayGroups(ctx context.Context, subAdminID int64, date string, commissionRate float64) ([]SubAdminCommissionDayGroup, error)
	ListDayGroupLogs(ctx context.Context, subAdminID, groupID int64, date string, params pagination.PaginationParams) ([]SubAdminCommissionUsageLog, pagination.PaginationResult, error)
	ListExclusions(ctx context.Context, params pagination.PaginationParams) ([]SubAdminCommissionExclusion, pagination.PaginationResult, error)
	ListExcludedUserIDs(ctx context.Context, userIDs []int64) ([]int64, error)
	AddExclusion(ctx context.Context, userID, operatorID int64) (*SubAdminCommissionExclusion, error)
	RemoveExclusion(ctx context.Context, userID int64) error
	ListInclusions(ctx context.Context, params pagination.PaginationParams) ([]SubAdminCommissionInclusion, pagination.PaginationResult, error)
	ListIncludedUserIDs(ctx context.Context, userIDs []int64) ([]int64, error)
	AddInclusion(ctx context.Context, userID, operatorID int64) (*SubAdminCommissionInclusion, error)
	RemoveInclusion(ctx context.Context, userID int64) error
}

type SubAdminCommissionService struct {
	repo       SubAdminCommissionRepository
	userRepo   UserRepository
	settingSvc *SettingService
}

func NewSubAdminCommissionService(repo SubAdminCommissionRepository, userRepo UserRepository, settingSvc *SettingService) *SubAdminCommissionService {
	return &SubAdminCommissionService{
		repo:       repo,
		userRepo:   userRepo,
		settingSvc: settingSvc,
	}
}

func (s *SubAdminCommissionService) GetSettings(ctx context.Context) (float64, error) {
	if s == nil || s.settingSvc == nil {
		return 0, nil
	}
	return s.settingSvc.GetSubAdminCommissionRate(ctx), nil
}

func (s *SubAdminCommissionService) SetSettings(ctx context.Context, rate float64) (float64, error) {
	if !validSubAdminCommissionRate(rate) {
		return 0, ErrSubAdminCommissionRateInvalid
	}
	if s == nil || s.settingSvc == nil {
		return 0, ErrSettingNotFound
	}
	if err := s.settingSvc.SetSubAdminCommissionRate(ctx, rate); err != nil {
		return 0, err
	}
	return rate, nil
}

func validSubAdminCommissionRate(rate float64) bool {
	return !math.IsNaN(rate) && !math.IsInf(rate, 0) && rate >= 0 && rate <= 1
}

func (s *SubAdminCommissionService) ListExclusions(ctx context.Context, params pagination.PaginationParams) ([]SubAdminCommissionExclusion, pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return nil, pagination.PaginationResult{}, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListExclusions(ctx, params)
}

func (s *SubAdminCommissionService) ListExcludedUserIDs(ctx context.Context, userIDs []int64) ([]int64, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListExcludedUserIDs(ctx, userIDs)
}

func (s *SubAdminCommissionService) AddExclusion(ctx context.Context, userID, operatorID int64) (*SubAdminCommissionExclusion, error) {
	if userID <= 0 {
		return nil, ErrSubAdminCommissionTargetInvalid
	}
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.AddExclusion(ctx, userID, operatorID)
}

func (s *SubAdminCommissionService) RemoveExclusion(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return ErrSubAdminCommissionTargetInvalid
	}
	if s == nil || s.repo == nil {
		return ErrSubAdminCommissionRepoMissing
	}
	return s.repo.RemoveExclusion(ctx, userID)
}

func (s *SubAdminCommissionService) ListInclusions(ctx context.Context, params pagination.PaginationParams) ([]SubAdminCommissionInclusion, pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return nil, pagination.PaginationResult{}, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListInclusions(ctx, params)
}

func (s *SubAdminCommissionService) ListIncludedUserIDs(ctx context.Context, userIDs []int64) ([]int64, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListIncludedUserIDs(ctx, userIDs)
}

func (s *SubAdminCommissionService) AddInclusion(ctx context.Context, userID, operatorID int64) (*SubAdminCommissionInclusion, error) {
	if userID <= 0 {
		return nil, ErrSubAdminCommissionTargetInvalid
	}
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.AddInclusion(ctx, userID, operatorID)
}

func (s *SubAdminCommissionService) RemoveInclusion(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return ErrSubAdminCommissionTargetInvalid
	}
	if s == nil || s.repo == nil {
		return ErrSubAdminCommissionRepoMissing
	}
	return s.repo.RemoveInclusion(ctx, userID)
}

func (s *SubAdminCommissionService) ListAllGrants(ctx context.Context) ([]SubAdminCommissionGrant, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListAllGrants(ctx)
}

func (s *SubAdminCommissionService) ReplaceGrants(ctx context.Context, input ReplaceSubAdminCommissionGrantsInput) ([]SubAdminCommissionGrant, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	now := input.Now
	if now.IsZero() {
		now = time.Now()
	}
	return s.repo.ReplaceGrants(ctx, input, GroupUsageDate(now))
}

func (s *SubAdminCommissionService) ListWorkbenchGrants(ctx context.Context, subAdminID int64) ([]SubAdminCommissionGrant, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListGrantsForSubAdmin(ctx, subAdminID)
}

func (s *SubAdminCommissionService) ListCalendar(ctx context.Context, subAdminID int64, month string, now time.Time) ([]SubAdminCommissionCalendarDay, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	if now.IsZero() {
		now = time.Now()
	}
	rate, _ := s.GetSettings(ctx)
	return s.repo.ListCalendar(ctx, subAdminID, month, rate, now)
}

func (s *SubAdminCommissionService) ListMonthlyReport(ctx context.Context, subAdminID int64, month string, now time.Time) (SubAdminCommissionMonthlyReport, error) {
	if s == nil || s.repo == nil {
		return SubAdminCommissionMonthlyReport{}, ErrSubAdminCommissionRepoMissing
	}
	if now.IsZero() {
		now = time.Now()
	}
	rate, _ := s.GetSettings(ctx)
	return s.repo.ListMonthlyReport(ctx, subAdminID, month, rate, now)
}

func (s *SubAdminCommissionService) ListDayGroups(ctx context.Context, subAdminID int64, date string) ([]SubAdminCommissionDayGroup, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSubAdminCommissionRepoMissing
	}
	rate, _ := s.GetSettings(ctx)
	return s.repo.ListDayGroups(ctx, subAdminID, date, rate)
}

func (s *SubAdminCommissionService) ListDayGroupLogs(ctx context.Context, subAdminID, groupID int64, date string, params pagination.PaginationParams) ([]SubAdminCommissionUsageLog, pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return nil, pagination.PaginationResult{}, ErrSubAdminCommissionRepoMissing
	}
	return s.repo.ListDayGroupLogs(ctx, subAdminID, groupID, date, params)
}
