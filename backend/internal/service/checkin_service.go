package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/usagelog"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/ent/usercheckin"
	"github.com/Wei-Shaw/sub2api/ent/usercheckinblacklist"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/lib/pq"

	entsql "entgo.io/ent/dialect/sql"
)

var (
	ErrCheckinBlacklisted                  = infraerrors.New(http.StatusForbidden, "CHECKIN_BLACKLISTED", "check-in is not available for this user")
	ErrCheckinDisabled                     = infraerrors.New(http.StatusForbidden, "CHECKIN_DISABLED", "daily check-in is currently disabled")
	ErrCheckinInsufficientEligibility      = infraerrors.New(http.StatusForbidden, "CHECKIN_INSUFFICIENT_USAGE_OR_RECHARGE", "minimum cumulative usage or recharge is required before check-in")
	ErrCheckinInsufficientSpend            = infraerrors.New(http.StatusForbidden, "CHECKIN_INSUFFICIENT_SPEND", "minimum cumulative spend is required before check-in")
	ErrCheckinInsufficientPreviousDayUsage = infraerrors.New(http.StatusForbidden, "CHECKIN_INSUFFICIENT_PREVIOUS_DAY_USAGE", "previous-day usage must be at least 0.10 before check-in")
	ErrCheckinNotFound                     = infraerrors.NotFound("CHECKIN_NOT_FOUND", "check-in record not found")
	ErrCheckinReviewRequired               = infraerrors.New(http.StatusForbidden, "CHECKIN_REVIEW_REQUIRED", "本次签到需要审核，请联系客服")
	ErrCheckinReviewRejected               = infraerrors.Forbidden("CHECKIN_REVIEW_REJECTED", "本次签到审核未通过，如需复核请联系客服")
	ErrCheckinBrowserCookieRequired        = infraerrors.New(http.StatusForbidden, "CHECKIN_BROWSER_COOKIE_REQUIRED", "请开启浏览器 Cookie 后重试签到")
	errCheckinAlreadyRecorded              = errors.New("check-in already recorded")
)

const (
	CheckinIneligibleReasonDisabled                     = "disabled"
	CheckinIneligibleReasonBlacklisted                  = "blacklisted"
	CheckinIneligibleReasonInsufficientEligibility      = "insufficient_usage_or_recharge"
	CheckinIneligibleReasonInsufficientSpend            = "insufficient_spend"
	CheckinIneligibleReasonInsufficientPreviousDayUsage = "insufficient_previous_day_usage"
	CheckinRewardModeConsumption                        = "consumption_based"
	checkinRecentRecordsLimit                           = 42
	checkinStreakMaxRules                               = 20
	checkinStreakMaxAttempts                            = 100000
	checkinStreakLookbackFloor                          = 400
	checkinWhitelistMaxEntries                          = 1000
	checkinWhitelistMaxEntryRunes                       = 320
	checkinDefaultStreakRewardEndAt                     = "2027-01-01T00:00:00+08:00"
)

type CheckinConfig struct {
	Enabled             bool                `json:"enabled"`
	MinTotalUsageUSD    float64             `json:"min_total_usage_usd"`
	MinTotalRechargeUSD float64             `json:"min_total_recharge_usd"`
	Whitelist           []string            `json:"whitelist"`
	StreakEnabled       bool                `json:"streak_enabled"`
	StreakRules         []CheckinStreakRule `json:"streak_rules"`
	StreakRewardEndAt   string              `json:"streak_reward_end_at"`
}

type CheckinRewardTier = domain.CheckinRewardTier

type CheckinStreakRule struct {
	Day             int     `json:"day"`
	LotteryAttempts int     `json:"lottery_attempts"`
	BonusAmount     float64 `json:"bonus_amount,omitempty"`
}

type checkinRewardCalculation struct {
	PreviousDayUsage float64
	BaseReward       float64
	UsageRebate      float64
	TotalReward      float64
	CapAdjustment    float64
}

type CheckinStatus struct {
	Enabled                bool               `json:"enabled"`
	Eligible               bool               `json:"eligible"`
	Blacklisted            bool               `json:"blacklisted"`
	CheckedIn              bool               `json:"checked_in"`
	CheckinDate            string             `json:"checkin_date"`
	RewardMode             string             `json:"reward_mode"`
	StreakEnabled          bool               `json:"streak_enabled"`
	EstimatedBaseRewardMin float64            `json:"estimated_base_reward_min,omitempty"`
	EstimatedBaseRewardMax float64            `json:"estimated_base_reward_max,omitempty"`
	StreakDay              int                `json:"streak_day,omitempty"`
	CurrentStreak          int                `json:"current_streak"`
	LifetimeDays           int                `json:"lifetime_checkin_days"`
	LifetimeRewardAmount   float64            `json:"lifetime_reward_amount"`
	BaseRewardAmount       float64            `json:"base_reward_amount,omitempty"`
	PreviousDayUsageAmount float64            `json:"previous_day_usage_amount"`
	UsageRebateAmount      float64            `json:"usage_rebate_amount"`
	RewardCapAdjustment    float64            `json:"reward_cap_adjustment"`
	EstimatedUsageRebate   float64            `json:"estimated_usage_rebate,omitempty"`
	BonusRewardAmount      float64            `json:"bonus_reward_amount,omitempty"`
	LotteryAttemptsReward  int                `json:"lottery_attempts_reward,omitempty"`
	TotalRewardAmount      float64            `json:"total_reward_amount,omitempty"`
	RewardAmount           float64            `json:"reward_amount,omitempty"`
	RewardCampaignID       *int64             `json:"reward_campaign_id,omitempty"`
	RewardCampaignName     string             `json:"reward_campaign_name,omitempty"`
	CheckedInAt            *time.Time         `json:"checked_in_at,omitempty"`
	NextResetAt            time.Time          `json:"next_reset_at"`
	MinTotalUsageUSD       float64            `json:"min_total_usage_usd"`
	TotalUsageUSD          float64            `json:"total_usage_usd"`
	MinTotalRechargeUSD    float64            `json:"min_total_recharge_usd"`
	TotalRechargeUSD       float64            `json:"total_recharge_usd"`
	WhitelistExempt        bool               `json:"whitelist_exempt"`
	IneligibleReason       string             `json:"ineligible_reason,omitempty"`
	NextStreakRule         *CheckinStreakRule `json:"next_streak_rule,omitempty"`
	RecentRecords          []CheckinRecord    `json:"recent_records,omitempty"`
}

type CheckinResult struct {
	CheckinStatus
	AlreadyCheckedIn bool    `json:"already_checked_in"`
	BalanceBefore    float64 `json:"balance_before,omitempty"`
	BalanceAfter     float64 `json:"balance_after"`
}

type checkinCurrentPolicyState struct {
	Config              *CheckinConfig
	Enabled             bool
	Eligible            bool
	Blacklisted         bool
	IneligibleReason    string
	TotalUsageUSD       float64
	TotalRechargeUSD    float64
	PreviousDayUsageUSD float64
	WhitelistExempt     bool
}

type CheckinRecord struct {
	ID                     int64               `json:"id"`
	UserID                 int64               `json:"user_id"`
	UserEmail              string              `json:"user_email,omitempty"`
	Username               string              `json:"username,omitempty"`
	CheckinDate            string              `json:"checkin_date"`
	StreakDay              int                 `json:"streak_day"`
	BaseRewardAmount       float64             `json:"base_reward_amount"`
	PreviousDayUsageAmount float64             `json:"previous_day_usage_amount"`
	UsageRebateAmount      float64             `json:"usage_rebate_amount"`
	RewardCapAdjustment    float64             `json:"reward_cap_adjustment"`
	BonusRewardAmount      float64             `json:"bonus_reward_amount"`
	LotteryAttemptsReward  int                 `json:"lottery_attempts_reward"`
	TotalRewardAmount      float64             `json:"total_reward_amount"`
	RewardAmount           float64             `json:"reward_amount"`
	RewardCampaignID       *int64              `json:"reward_campaign_id,omitempty"`
	RewardCampaignName     string              `json:"reward_campaign_name,omitempty"`
	RewardCampaignTiers    []CheckinRewardTier `json:"reward_campaign_tiers,omitempty"`
	BalanceBefore          float64             `json:"balance_before"`
	BalanceAfter           float64             `json:"balance_after"`
	CreatedAt              time.Time           `json:"created_at"`
}

type CheckinBlacklistEntry struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	UserEmail string     `json:"user_email,omitempty"`
	Username  string     `json:"username,omitempty"`
	Reason    string     `json:"reason,omitempty"`
	CreatedBy *int64     `json:"created_by,omitempty"`
	RemovedBy *int64     `json:"removed_by,omitempty"`
	RemovedAt *time.Time `json:"removed_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CheckinStats struct {
	TodayCount        int64   `json:"today_count"`
	TodayRewardTotal  float64 `json:"today_reward_total"`
	SevenDayCount     int64   `json:"seven_day_count"`
	SevenDayReward    float64 `json:"seven_day_reward_total"`
	ThirtyDayCount    int64   `json:"thirty_day_count"`
	ThirtyDayReward   float64 `json:"thirty_day_reward_total"`
	ActiveBlacklist   int64   `json:"active_blacklist_count"`
	CurrentCheckinDay string  `json:"current_checkin_day"`
}

type CheckinListFilters struct {
	UserID int64
	Date   string
	Search string
}

type AddCheckinBlacklistInput struct {
	UserID    int64
	Reason    string
	CreatedBy int64
}

type CheckinService struct {
	entClient            *dbent.Client
	settingRepo          SettingRepository
	authCacheInvalidator APIKeyAuthCacheInvalidator
	billingCacheService  BillingCache
	now                  func() time.Time
	rewardRoll           func() float64
	beijingLocation      *time.Location
}

func NewCheckinService(
	entClient *dbent.Client,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService BillingCache,
) *CheckinService {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	return &CheckinService{
		entClient:            entClient,
		authCacheInvalidator: authCacheInvalidator,
		billingCacheService:  billingCacheService,
		now:                  time.Now,
		rewardRoll:           rand.Float64,
		beijingLocation:      loc,
	}
}

func ProvideCheckinService(
	entClient *dbent.Client,
	settingRepo SettingRepository,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService BillingCache,
	timingWheel *TimingWheelService,
) *CheckinService {
	svc := NewCheckinService(entClient, authCacheInvalidator, billingCacheService)
	svc.SetSettingRepository(settingRepo)
	svc.scheduleAccountRiskMaintenance(timingWheel)
	return svc
}

func (s *CheckinService) SetSettingRepository(settingRepo SettingRepository) {
	s.settingRepo = settingRepo
}

func (s *CheckinService) GetStatus(ctx context.Context, userID int64) (*CheckinStatus, error) {
	checkinDate, nextReset := s.currentBeijingDay()
	policy, err := s.currentCheckinPolicyState(ctx, userID, checkinDate)
	if err != nil {
		return nil, err
	}
	cfg := policy.Config
	base := CheckinStatus{
		Enabled:                policy.Enabled,
		Eligible:               policy.Eligible,
		Blacklisted:            policy.Blacklisted,
		CheckedIn:              false,
		CheckinDate:            checkinDate,
		RewardMode:             CheckinRewardModeConsumption,
		StreakEnabled:          s.streakRewardsActive(*cfg),
		PreviousDayUsageAmount: policy.PreviousDayUsageUSD,
		NextResetAt:            nextReset,
		MinTotalUsageUSD:       cfg.MinTotalUsageUSD,
		TotalUsageUSD:          policy.TotalUsageUSD,
		MinTotalRechargeUSD:    cfg.MinTotalRechargeUSD,
		TotalRechargeUSD:       policy.TotalRechargeUSD,
		WhitelistExempt:        policy.WhitelistExempt,
		IneligibleReason:       policy.IneligibleReason,
	}
	if snapshot, snapshotErr := s.checkinHistorySnapshot(ctx, userID, checkinDate, cfg); snapshotErr != nil {
		return nil, snapshotErr
	} else {
		base.CurrentStreak = snapshot.CurrentStreak
		base.LifetimeDays = snapshot.LifetimeDays
		base.LifetimeRewardAmount = snapshot.LifetimeRewardAmount
		base.NextStreakRule = nextCheckinStreakRuleForConfig(*s.effectiveStreakConfig(cfg), snapshot.CurrentStreak)
		base.RecentRecords = snapshot.RecentRecords
	}
	base.EstimatedBaseRewardMin = selectConsumptionBasedCheckinReward(policy.PreviousDayUsageUSD, 0)
	base.EstimatedBaseRewardMax = selectConsumptionBasedCheckinReward(policy.PreviousDayUsageUSD, 1)
	base.EstimatedUsageRebate = consumptionBasedUsageRebate(policy.PreviousDayUsageUSD)
	record, err := s.getCheckinByUserAndDate(ctx, userID, checkinDate)
	if err != nil {
		return nil, err
	}
	status := base
	if record != nil {
		applyCheckinRecordToStatus(&status, record, s.effectiveStreakConfig(cfg))
	}
	return &status, nil
}

func (s *CheckinService) currentCheckinPolicyState(ctx context.Context, userID int64, checkinDate string) (*checkinCurrentPolicyState, error) {
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	totalUsage, err := s.totalUsageUSD(ctx, userID)
	if err != nil {
		return nil, err
	}
	totalRecharge, err := s.totalRechargeUSD(ctx, userID)
	if err != nil {
		return nil, err
	}
	previousDayUsage, err := s.previousBeijingDayUsageExactUSDWithClient(ctx, s.entClient, userID, checkinDate)
	if err != nil {
		return nil, err
	}
	state := &checkinCurrentPolicyState{
		Config:              cfg,
		Enabled:             cfg.Enabled,
		Eligible:            cfg.Enabled,
		TotalUsageUSD:       totalUsage,
		TotalRechargeUSD:    totalRecharge,
		PreviousDayUsageUSD: previousDayUsage,
	}
	if !cfg.Enabled {
		state.IneligibleReason = CheckinIneligibleReasonDisabled
		return state, nil
	}
	blacklisted, err := s.isBlacklisted(ctx, userID)
	if err != nil {
		return nil, err
	}
	if blacklisted {
		state.Enabled = false
		state.Eligible = false
		state.Blacklisted = true
		state.IneligibleReason = CheckinIneligibleReasonBlacklisted
		return state, nil
	}
	if previousDayUsage < 0.1 {
		state.Eligible = false
		state.IneligibleReason = CheckinIneligibleReasonInsufficientPreviousDayUsage
		return state, nil
	}
	state.WhitelistExempt, err = s.checkinWhitelistExemptWithClient(ctx, s.entClient, userID, cfg.Whitelist)
	if err != nil {
		return nil, err
	}
	if state.WhitelistExempt {
		return state, nil
	}
	if !checkinSpendEligible(totalUsage, cfg.MinTotalUsageUSD, totalRecharge, cfg.MinTotalRechargeUSD) {
		state.Eligible = false
		state.IneligibleReason = checkinIneligibleReason(*cfg)
	}
	return state, nil
}

func (s *CheckinService) Checkin(ctx context.Context, userID int64) (*CheckinResult, error) {
	return s.CheckinWithBrowser(ctx, userID, CheckinBrowser{})
}

type CheckinBrowser struct {
	Hash          string
	CookiePresent bool
	IP            string
	UserAgent     string
}

func (s *CheckinService) CheckinWithBrowser(ctx context.Context, userID int64, browser CheckinBrowser) (*CheckinResult, error) {
	checkinDate, nextReset := s.currentBeijingDay()
	existing, err := s.getCheckinByUserAndDate(ctx, userID, checkinDate)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return s.alreadyCheckedInResult(ctx, existing, nextReset)
	}

	preflightPolicy, err := s.currentCheckinPolicyState(ctx, userID, checkinDate)
	if err != nil {
		return nil, err
	}
	cfg := preflightPolicy.Config
	if !cfg.Enabled {
		return nil, ErrCheckinDisabled
	}
	if preflightPolicy.Blacklisted {
		return nil, ErrCheckinBlacklisted
	}
	if !preflightPolicy.Eligible {
		return nil, checkinPolicyEligibilityError(preflightPolicy)
	}

	var (
		createdRecord        *dbent.UserCheckin
		calculation          checkinRewardCalculation
		lotteryAttempts      int
		streakDay            int
		lifetimeDays         int
		lifetimeRewardAmount float64
		txTotalUsage         float64
		txTotalRecharge      float64
		txPreviousDayUsage   float64
		txWhitelistExempt    bool
		balanceBefore        float64
		balanceAfter         float64
		reward               float64
		reviewRequired       bool
		reviewErr            error
	)
	err = s.withCheckinCampaignConfigReadTx(ctx, func(client *dbent.Client, txRepo SettingRepository) error {
		riskConfig, err := ReadAccountRiskConfig(ctx, txRepo)
		if err != nil {
			return err
		}
		mode := riskConfig.CheckinMode
		var associationSignals checkinAssociationSignals
		// Serialize related accounts even when they check in from different IPs.
		// Acquire these ordered locks before the account and browser locks.
		if mode == "strict" && client.Driver().Dialect() == "postgres" {
			if err := lockStrictCheckinRisk(ctx, client, userID, browser.IP, s.now()); err != nil {
				return err
			}
		}
		if browser.Hash != "" && (mode == "enforce" || mode == "strict") && client.Driver().Dialect() == "postgres" {
			associationSignals, err = lockCheckinAssociation(ctx, client, userID, checkinDate, browser, riskConfig, s.now())
			if err != nil {
				return err
			}
		}
		// Acquire the account lock before rechecking today's award. A concurrent
		// winner on another browser must be returned as an idempotent success.
		if browser.Hash != "" && client.Driver().Dialect() == "postgres" {
			rows, err := client.QueryContext(ctx, `SELECT id FROM users WHERE id=$1 FOR NO KEY UPDATE`, userID)
			if err != nil {
				return err
			}
			var locked int64
			if err = scanRiskRow(rows, &locked); err != nil {
				return err
			}
		}
		txExisting, getErr := s.getCheckinByUserAndDateWithClient(ctx, client, userID, checkinDate)
		if getErr != nil {
			return getErr
		}
		if txExisting != nil {
			return errCheckinAlreadyRecorded
		}

		txBaseline, configErr := s.getCheckinConfigFromRepository(ctx, txRepo)
		if configErr != nil {
			return configErr
		}
		cfg = s.effectiveStreakConfig(txBaseline)
		if !cfg.Enabled {
			return ErrCheckinDisabled
		}

		active, blacklistErr := client.UserCheckinBlacklist.Query().
			Where(
				usercheckinblacklist.UserIDEQ(userID),
				usercheckinblacklist.RemovedAtIsNil(),
			).
			Exist(ctx)
		if blacklistErr != nil {
			return fmt.Errorf("check blacklist: %w", blacklistErr)
		}
		if active {
			return ErrCheckinBlacklisted
		}

		txTotalUsage, configErr = s.totalUsageUSDWithClient(ctx, client, userID)
		if configErr != nil {
			return configErr
		}
		txTotalRecharge, configErr = s.totalRechargeUSDWithClient(ctx, client, userID)
		if configErr != nil {
			return configErr
		}
		txPreviousDayUsage, configErr = s.previousBeijingDayUsageExactUSDWithClient(ctx, client, userID, checkinDate)
		if configErr != nil {
			return configErr
		}
		if txPreviousDayUsage < 0.1 {
			return ErrCheckinInsufficientPreviousDayUsage
		}
		txWhitelistExempt, configErr = s.checkinWhitelistExemptWithClient(ctx, client, userID, cfg.Whitelist)
		if configErr != nil {
			return configErr
		}
		if !txWhitelistExempt {
			if !checkinSpendEligible(txTotalUsage, cfg.MinTotalUsageUSD, txTotalRecharge, cfg.MinTotalRechargeUSD) {
				return checkinEligibilityError(*cfg)
			}
		}
		enforce := mode == "enforce" || mode == "strict"
		if enforce && (!browser.CookiePresent || browser.Hash == "") {
			return ErrCheckinBrowserCookieRequired
		}
		streakDay, lifetimeDays, configErr = s.nextCheckinCounters(ctx, client, userID, checkinDate, cfg)
		if configErr != nil {
			return fmt.Errorf("compute check-in streak: %w", configErr)
		}
		calculation = calculateConsumptionBasedCheckinReward(txPreviousDayUsage, s.rewardRoll())
		lotteryAttempts = selectCheckinStreakLotteryAttempts(*cfg, streakDay)
		reward = calculation.TotalReward
		snapshot := checkinRiskRewardSnapshot{Calculation: calculation, StreakDay: streakDay, LotteryAttempts: lotteryAttempts}
		if browser.Hash != "" {
			stored, err := loadCheckinRiskReward(ctx, client, userID, checkinDate)
			if err != nil {
				return err
			}
			if stored != nil {
				snapshot = *stored
				calculation, streakDay, lotteryAttempts = snapshot.Calculation, snapshot.StreakDay, snapshot.LotteryAttempts
				reward = calculation.TotalReward
			}
		}
		if browser.Hash != "" {
			reviewRequired, configErr = claimCheckinAssociation(ctx, client, browser, checkinDate, userID, riskConfig, s.now(), associationSignals)
			if configErr != nil {
				return configErr
			}
			_, err := client.ExecContext(ctx, `INSERT INTO account_risk_events (user_id,event_type,browser_hash,ip_address,user_agent) VALUES ($1,'checkin',$2,$3,$4)`, userID, browser.Hash, sanitizeAuthSourceIP(browser.IP), strings.ToValidUTF8(sanitizeAuthSourceUserAgent(strings.ReplaceAll(browser.UserAgent, "\x00", "")), ""))
			if err != nil {
				return err
			}
			if mode == "strict" && !reviewRequired {
				reviewRequired, configErr = claimStrictCheckin(ctx, client, browser.Hash, checkinDate, userID, browser.IP, s.now())
				if configErr != nil {
					return configErr
				}
				if reviewRequired {
					// A held account has received no reward and cannot reserve the
					// browser ahead of its inviter or another eligible account.
					if _, err := client.ExecContext(ctx, `DELETE FROM checkin_browser_claims WHERE browser_hash=$1 AND checkin_date=$2 AND user_id=$3`, browser.Hash, checkinDate, userID); err != nil {
						return err
					}
				}
			}
			if reviewRequired {
				if err := saveCheckinRiskReward(ctx, client, userID, checkinDate, snapshot); err != nil {
					return err
				}
				reviewErr = checkinReviewError(ctx, client, userID, checkinDate, false)
				return nil
			}
		}

		createdRecord, configErr = s.creditCheckinReward(ctx, client, userID, checkinDate, snapshot)
		if configErr != nil {
			return configErr
		}
		balanceBefore, balanceAfter = createdRecord.BalanceBefore, createdRecord.BalanceAfter
		lifetimeRewardAmount, configErr = s.totalCheckinRewardAmountWithClient(ctx, client, userID)
		if configErr != nil {
			return configErr
		}
		if browser.Hash != "" {
			if _, err := client.ExecContext(ctx, `UPDATE checkin_risk_rewards SET settled_at=CURRENT_TIMESTAMP WHERE user_id=$1 AND checkin_date=$2`, userID, checkinDate); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errCheckinAlreadyRecorded) {
		existing, loadErr := s.getCheckinByUserAndDate(ctx, userID, checkinDate)
		if loadErr != nil {
			return nil, loadErr
		}
		if existing == nil {
			return nil, ErrCheckinNotFound
		}
		return s.alreadyCheckedInResult(ctx, existing, nextReset)
	}
	if err != nil {
		return nil, err
	}
	if reviewRequired {
		return nil, reviewErr
	}
	s.invalidateBalanceCaches(ctx, userID)

	checkedInAt := createdRecord.CreatedAt
	recentRecords, _ := s.ListHistoryForUser(ctx, userID, checkinRecentRecordsLimit)
	resultStatus := CheckinStatus{
		Enabled:                true,
		Eligible:               true,
		Blacklisted:            false,
		CheckedIn:              true,
		CheckinDate:            checkinDate,
		RewardMode:             CheckinRewardModeConsumption,
		StreakEnabled:          cfg.StreakEnabled,
		StreakDay:              streakDay,
		CurrentStreak:          streakDay,
		LifetimeDays:           lifetimeDays,
		LifetimeRewardAmount:   lifetimeRewardAmount,
		BaseRewardAmount:       calculation.BaseReward,
		PreviousDayUsageAmount: calculation.PreviousDayUsage,
		UsageRebateAmount:      calculation.UsageRebate,
		RewardCapAdjustment:    calculation.CapAdjustment,
		EstimatedUsageRebate:   calculation.UsageRebate,
		BonusRewardAmount:      0,
		LotteryAttemptsReward:  lotteryAttempts,
		TotalRewardAmount:      reward,
		RewardAmount:           reward,
		CheckedInAt:            &checkedInAt,
		NextResetAt:            nextReset,
		MinTotalUsageUSD:       cfg.MinTotalUsageUSD,
		TotalUsageUSD:          txTotalUsage,
		MinTotalRechargeUSD:    cfg.MinTotalRechargeUSD,
		TotalRechargeUSD:       txTotalRecharge,
		WhitelistExempt:        txWhitelistExempt,
		NextStreakRule:         nextCheckinStreakRuleForConfig(*cfg, streakDay),
		RecentRecords:          recentRecords,
	}
	resultStatus.RewardCampaignID = cloneOptionalInt64(createdRecord.RewardCampaignID)
	resultStatus.RewardCampaignName = createdRecord.RewardCampaignName
	return &CheckinResult{
		CheckinStatus:    resultStatus,
		AlreadyCheckedIn: false,
		BalanceBefore:    balanceBefore,
		BalanceAfter:     balanceAfter,
	}, nil
}

func (s *CheckinService) ListRecords(ctx context.Context, page, pageSize int, filters CheckinListFilters) ([]CheckinRecord, int64, error) {
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}
	q := s.entClient.UserCheckin.Query().WithUser()
	if filters.UserID > 0 {
		q = q.Where(usercheckin.UserIDEQ(filters.UserID))
	}
	if strings.TrimSpace(filters.Date) != "" {
		q = q.Where(usercheckin.CheckinDateEQ(strings.TrimSpace(filters.Date)))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		q = q.Where(usercheckin.HasUserWith(
			user.Or(
				user.EmailContainsFold(search),
				user.UsernameContainsFold(search),
			),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	entities, err := q.
		Order(dbent.Desc(usercheckin.FieldCreatedAt), dbent.Desc(usercheckin.FieldID)).
		Offset(params.Offset()).
		Limit(params.Limit()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	records := make([]CheckinRecord, 0, len(entities))
	for _, entity := range entities {
		records = append(records, checkinRecordFromEntity(entity))
	}
	return records, int64(total), nil
}

func (s *CheckinService) GetStats(ctx context.Context) (*CheckinStats, error) {
	today, _ := s.currentBeijingDay()
	todayStart := today
	sevenStart := s.dateDaysAgo(6)
	thirtyStart := s.dateDaysAgo(29)

	todayCount, todayReward, err := s.aggregateCheckins(ctx, todayStart, today)
	if err != nil {
		return nil, err
	}
	sevenCount, sevenReward, err := s.aggregateCheckins(ctx, sevenStart, today)
	if err != nil {
		return nil, err
	}
	thirtyCount, thirtyReward, err := s.aggregateCheckins(ctx, thirtyStart, today)
	if err != nil {
		return nil, err
	}
	activeBlacklist, err := s.entClient.UserCheckinBlacklist.Query().
		Where(usercheckinblacklist.RemovedAtIsNil()).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	return &CheckinStats{
		TodayCount:        int64(todayCount),
		TodayRewardTotal:  todayReward,
		SevenDayCount:     int64(sevenCount),
		SevenDayReward:    sevenReward,
		ThirtyDayCount:    int64(thirtyCount),
		ThirtyDayReward:   thirtyReward,
		ActiveBlacklist:   int64(activeBlacklist),
		CurrentCheckinDay: today,
	}, nil
}

func (s *CheckinService) ListBlacklist(ctx context.Context, page, pageSize int, activeOnly bool, search string) ([]CheckinBlacklistEntry, int64, error) {
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}
	q := s.entClient.UserCheckinBlacklist.Query().WithUser()
	if activeOnly {
		q = q.Where(usercheckinblacklist.RemovedAtIsNil())
	}
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		q = q.Where(usercheckinblacklist.HasUserWith(
			user.Or(
				user.EmailContainsFold(trimmed),
				user.UsernameContainsFold(trimmed),
			),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	entities, err := q.
		Order(dbent.Desc(usercheckinblacklist.FieldCreatedAt), dbent.Desc(usercheckinblacklist.FieldID)).
		Offset(params.Offset()).
		Limit(params.Limit()).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	items := make([]CheckinBlacklistEntry, 0, len(entities))
	for _, entity := range entities {
		items = append(items, checkinBlacklistEntryFromEntity(entity))
	}
	return items, int64(total), nil
}

func (s *CheckinService) AddBlacklist(ctx context.Context, input AddCheckinBlacklistInput) (*CheckinBlacklistEntry, error) {
	if input.UserID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_USER_ID", "invalid user id")
	}
	if _, err := s.entClient.User.Get(ctx, input.UserID); err != nil {
		if dbent.IsNotFound(err) {
			return nil, ErrUserNotFound.WithCause(err)
		}
		return nil, err
	}
	existing, err := s.entClient.UserCheckinBlacklist.Query().
		Where(
			usercheckinblacklist.UserIDEQ(input.UserID),
			usercheckinblacklist.RemovedAtIsNil(),
		).
		WithUser().
		Only(ctx)
	if err == nil {
		out := checkinBlacklistEntryFromEntity(existing)
		return &out, nil
	}
	if !dbent.IsNotFound(err) {
		return nil, err
	}

	create := s.entClient.UserCheckinBlacklist.Create().
		SetUserID(input.UserID).
		SetReason(strings.TrimSpace(input.Reason))
	if input.CreatedBy > 0 {
		create.SetCreatedBy(input.CreatedBy)
	}
	created, err := create.Save(ctx)
	if err != nil {
		if isUniqueConstraintError(err) {
			current, getErr := s.entClient.UserCheckinBlacklist.Query().
				Where(
					usercheckinblacklist.UserIDEQ(input.UserID),
					usercheckinblacklist.RemovedAtIsNil(),
				).
				WithUser().
				Only(ctx)
			if getErr == nil {
				out := checkinBlacklistEntryFromEntity(current)
				return &out, nil
			}
		}
		return nil, err
	}
	created, err = s.entClient.UserCheckinBlacklist.Query().
		Where(usercheckinblacklist.IDEQ(created.ID)).
		WithUser().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	out := checkinBlacklistEntryFromEntity(created)
	return &out, nil
}

func (s *CheckinService) RemoveBlacklist(ctx context.Context, userID, removedBy int64) error {
	if userID <= 0 {
		return infraerrors.BadRequest("INVALID_USER_ID", "invalid user id")
	}
	update := s.entClient.UserCheckinBlacklist.Update().
		Where(
			usercheckinblacklist.UserIDEQ(userID),
			usercheckinblacklist.RemovedAtIsNil(),
		).
		SetRemovedAt(s.now())
	if removedBy > 0 {
		update.SetRemovedBy(removedBy)
	}
	_, err := update.Save(ctx)
	return err
}

func (s *CheckinService) GetConfig(ctx context.Context) (*CheckinConfig, error) {
	return s.getCheckinConfigFromRepository(ctx, s.settingRepo)
}

func (s *CheckinService) getCheckinConfigFromRepository(ctx context.Context, repo SettingRepository) (*CheckinConfig, error) {
	cfg := DefaultCheckinConfig()
	if repo == nil {
		return cfg, nil
	}
	values, err := repo.GetMultiple(ctx, []string{
		SettingKeyCheckinEnabled,
		SettingKeyCheckinMinTotalUsageUSD,
		SettingKeyCheckinMinTotalRechargeUSD,
		SettingKeyCheckinWhitelist,
		SettingKeyCheckinRewardConfig,
	})
	if err != nil {
		return nil, fmt.Errorf("get check-in config: %w", err)
	}
	if raw := strings.TrimSpace(values[SettingKeyCheckinEnabled]); raw != "" {
		enabled, parseErr := strconv.ParseBool(raw)
		if parseErr != nil {
			return nil, infraerrors.BadRequest("INVALID_CHECKIN_ENABLED", "invalid check-in enabled setting")
		}
		cfg.Enabled = enabled
	}
	if raw := strings.TrimSpace(values[SettingKeyCheckinMinTotalUsageUSD]); raw != "" {
		minUsage, parseErr := strconv.ParseFloat(raw, 64)
		if parseErr != nil || minUsage < 0 {
			return nil, infraerrors.BadRequest("INVALID_CHECKIN_MIN_TOTAL_USAGE_USD", "minimum total usage must be a non-negative number")
		}
		cfg.MinTotalUsageUSD = minUsage
	}
	if raw := strings.TrimSpace(values[SettingKeyCheckinMinTotalRechargeUSD]); raw != "" {
		minRecharge, parseErr := strconv.ParseFloat(raw, 64)
		if parseErr != nil || minRecharge < 0 {
			return nil, infraerrors.BadRequest("INVALID_CHECKIN_MIN_TOTAL_RECHARGE_USD", "minimum total recharge must be a non-negative number")
		}
		cfg.MinTotalRechargeUSD = minRecharge
	}
	if raw := strings.TrimSpace(values[SettingKeyCheckinWhitelist]); raw != "" {
		var whitelist []string
		if err := json.Unmarshal([]byte(raw), &whitelist); err != nil {
			slog.Warn("check-in whitelist is invalid json, falling back to empty list", "error", err)
		} else {
			cfg.Whitelist = whitelist
		}
	}
	if raw := strings.TrimSpace(values[SettingKeyCheckinRewardConfig]); raw != "" {
		var rewardConfig CheckinConfig
		if err := json.Unmarshal([]byte(raw), &rewardConfig); err != nil {
			slog.Warn("checkin reward config is invalid json, falling back to defaults", "error", err)
		} else if normalized, validateErr := normalizeCheckinStreakRules(rewardConfig); validateErr != nil {
			slog.Warn("checkin reward config failed validation, falling back to defaults", "error", validateErr)
		} else {
			cfg.StreakEnabled = normalized.StreakEnabled
			cfg.StreakRules = normalized.StreakRules
			cfg.StreakRewardEndAt = rewardConfig.StreakRewardEndAt
		}
	}
	return normalizeCheckinConfig(*cfg)
}

func (s *CheckinService) UpdateConfig(ctx context.Context, cfg CheckinConfig) (*CheckinConfig, error) {
	if s.settingRepo == nil {
		return nil, fmt.Errorf("check-in settings repository is not configured")
	}
	normalized, err := normalizeCheckinConfig(cfg)
	if err != nil {
		return nil, err
	}
	if err := s.withCheckinCampaignConfigTx(ctx, func(_ *dbent.Client, repo SettingRepository) error {
		return persistCheckinConfig(ctx, repo, normalized)
	}); err != nil {
		return nil, err
	}
	return normalized, nil
}

func persistCheckinConfig(ctx context.Context, repo SettingRepository, normalized *CheckinConfig) error {
	if err := repo.SetMultiple(ctx, map[string]string{
		SettingKeyCheckinEnabled:             strconv.FormatBool(normalized.Enabled),
		SettingKeyCheckinMinTotalUsageUSD:    strconv.FormatFloat(normalized.MinTotalUsageUSD, 'f', -1, 64),
		SettingKeyCheckinMinTotalRechargeUSD: strconv.FormatFloat(normalized.MinTotalRechargeUSD, 'f', -1, 64),
		SettingKeyCheckinWhitelist:           mustMarshalCheckinWhitelist(normalized.Whitelist),
		SettingKeyCheckinRewardConfig:        mustMarshalCheckinRewardConfig(*normalized),
	}); err != nil {
		return fmt.Errorf("update check-in config: %w", err)
	}
	return nil
}

func (s *CheckinService) currentBeijingDay() (string, time.Time) {
	now := s.now().In(s.beijingLocation)
	year, month, day := now.Date()
	todayStart := time.Date(year, month, day, 0, 0, 0, 0, s.beijingLocation)
	nextReset := todayStart.Add(24 * time.Hour)
	return todayStart.Format("2006-01-02"), nextReset
}

func DefaultCheckinConfig() *CheckinConfig {
	cfg := &CheckinConfig{
		Enabled:             true,
		MinTotalUsageUSD:    0,
		MinTotalRechargeUSD: 0,
		Whitelist:           []string{},
		StreakEnabled:       true,
		StreakRewardEndAt:   checkinDefaultStreakRewardEndAt,
		StreakRules: []CheckinStreakRule{
			{Day: 7, LotteryAttempts: 1},
			{Day: 15, LotteryAttempts: 1},
			{Day: 30, LotteryAttempts: 1},
			{Day: 60, LotteryAttempts: 1},
			{Day: 120, LotteryAttempts: 1},
		},
	}
	normalized, _ := normalizeCheckinConfig(*cfg)
	return normalized
}

func normalizeCheckinConfig(cfg CheckinConfig) (*CheckinConfig, error) {
	if math.IsNaN(cfg.MinTotalUsageUSD) || math.IsInf(cfg.MinTotalUsageUSD, 0) || cfg.MinTotalUsageUSD < 0 {
		return nil, infraerrors.BadRequest("INVALID_CHECKIN_MIN_TOTAL_USAGE_USD", "minimum total usage must be a non-negative number")
	}
	if math.IsNaN(cfg.MinTotalRechargeUSD) || math.IsInf(cfg.MinTotalRechargeUSD, 0) || cfg.MinTotalRechargeUSD < 0 {
		return nil, infraerrors.BadRequest("INVALID_CHECKIN_MIN_TOTAL_RECHARGE_USD", "minimum total recharge must be a non-negative number")
	}
	whitelist, err := normalizeCheckinWhitelist(cfg.Whitelist)
	if err != nil {
		return nil, err
	}
	rewardRules, err := normalizeCheckinStreakRules(cfg)
	if err != nil {
		return nil, err
	}
	streakRewardEndAt, err := normalizeStreakRewardEndAt(cfg.StreakRewardEndAt)
	if err != nil {
		return nil, err
	}
	normalized := &CheckinConfig{
		Enabled:             cfg.Enabled,
		MinTotalUsageUSD:    cfg.MinTotalUsageUSD,
		MinTotalRechargeUSD: cfg.MinTotalRechargeUSD,
		Whitelist:           whitelist,
		StreakEnabled:       rewardRules.StreakEnabled,
		StreakRules:         rewardRules.StreakRules,
		StreakRewardEndAt:   streakRewardEndAt,
	}
	return normalized, nil
}

func normalizeStreakRewardEndAt(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return checkinDefaultStreakRewardEndAt, nil
	}

	beijing := time.FixedZone("Asia/Shanghai", 8*60*60)
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02T15:04", value, beijing)
	}
	if err != nil {
		return "", infraerrors.BadRequest("INVALID_CHECKIN_STREAK_REWARD_END_AT", "streak reward end time must use YYYY-MM-DDTHH:mm or RFC3339 format")
	}
	return parsed.In(beijing).Format(time.RFC3339), nil
}

func (s *CheckinService) effectiveStreakConfig(cfg *CheckinConfig) *CheckinConfig {
	if cfg == nil {
		return nil
	}
	effective := *cfg
	if !effective.StreakEnabled || !s.streakRewardsActive(effective) {
		effective.StreakEnabled = false
	}
	return &effective
}

func (s *CheckinService) streakRewardsActive(cfg CheckinConfig) bool {
	if !cfg.StreakEnabled {
		return false
	}
	endAt, err := time.Parse(time.RFC3339, cfg.StreakRewardEndAt)
	if err != nil {
		return false
	}
	return s.now().Before(endAt)
}

type checkinUserIdentity struct {
	Email    string
	Username string
}

func normalizeCheckinWhitelist(entries []string) ([]string, error) {
	seen := make(map[string]struct{}, len(entries))
	normalized := make([]string, 0, len(entries))
	for _, entry := range entries {
		value := strings.TrimSpace(entry)
		if value == "" {
			continue
		}
		if utf8.RuneCountInString(value) > checkinWhitelistMaxEntryRunes {
			return nil, infraerrors.BadRequest("INVALID_CHECKIN_WHITELIST", "check-in whitelist entry is too long")
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, value)
		if len(normalized) > checkinWhitelistMaxEntries {
			return nil, infraerrors.BadRequest("INVALID_CHECKIN_WHITELIST", "check-in whitelist has too many entries")
		}
	}
	return normalized, nil
}

func checkinWhitelistMatches(identity checkinUserIdentity, entries []string) bool {
	email := strings.ToLower(strings.TrimSpace(identity.Email))
	username := strings.ToLower(strings.TrimSpace(identity.Username))
	for _, entry := range entries {
		value := strings.ToLower(strings.TrimSpace(entry))
		if value != "" && (value == email || value == username) {
			return true
		}
	}
	return false
}

func (s *CheckinService) checkinWhitelistExemptWithClient(ctx context.Context, client *dbent.Client, userID int64, entries []string) (bool, error) {
	if len(entries) == 0 {
		return false, nil
	}
	usr, err := client.User.Get(ctx, userID)
	if err != nil {
		return false, err
	}
	return checkinWhitelistMatches(checkinUserIdentity{Email: usr.Email, Username: usr.Username}, entries), nil
}

func mustMarshalCheckinWhitelist(entries []string) string {
	data, err := json.Marshal(entries)
	if err != nil {
		panic(fmt.Sprintf("marshal check-in whitelist: %v", err))
	}
	return string(data)
}

func checkinSpendEligible(totalUsageUSD, minTotalUsageUSD, totalRechargeUSD, minTotalRechargeUSD float64) bool {
	usageEnabled := minTotalUsageUSD > 0
	rechargeEnabled := minTotalRechargeUSD > 0
	if !usageEnabled && !rechargeEnabled {
		return true
	}
	return (usageEnabled && totalUsageUSD >= minTotalUsageUSD) ||
		(rechargeEnabled && totalRechargeUSD >= minTotalRechargeUSD)
}

func checkinEligibilityError(cfg CheckinConfig) error {
	if cfg.MinTotalRechargeUSD <= 0 {
		return ErrCheckinInsufficientSpend
	}
	return ErrCheckinInsufficientEligibility
}

func checkinPolicyEligibilityError(policy *checkinCurrentPolicyState) error {
	if policy != nil && policy.IneligibleReason == CheckinIneligibleReasonInsufficientPreviousDayUsage {
		return ErrCheckinInsufficientPreviousDayUsage
	}
	if policy == nil || policy.Config == nil {
		return ErrCheckinInsufficientSpend
	}
	return checkinEligibilityError(*policy.Config)
}

func checkinIneligibleReason(cfg CheckinConfig) string {
	if cfg.MinTotalRechargeUSD <= 0 {
		return CheckinIneligibleReasonInsufficientSpend
	}
	return CheckinIneligibleReasonInsufficientEligibility
}

func normalizeCheckinStreakRules(cfg CheckinConfig) (*CheckinConfig, error) {
	normalized := &CheckinConfig{
		StreakEnabled: cfg.StreakEnabled,
		StreakRules:   make([]CheckinStreakRule, 0, len(cfg.StreakRules)),
	}
	if len(cfg.StreakRules) > checkinStreakMaxRules {
		return nil, infraerrors.BadRequest("CHECKIN_STREAK_CONFIG_TOO_MANY_RULES", fmt.Sprintf("at most %d streak rules are allowed", checkinStreakMaxRules))
	}
	seenDays := make(map[int]struct{}, len(cfg.StreakRules))
	for index, rule := range cfg.StreakRules {
		if rule.Day <= 0 {
			return nil, infraerrors.BadRequest("CHECKIN_STREAK_CONFIG_INVALID_DAY", fmt.Sprintf("rule %d: day must be greater than 0", index+1))
		}
		if _, exists := seenDays[rule.Day]; exists {
			return nil, infraerrors.BadRequest("CHECKIN_STREAK_CONFIG_DUPLICATE_DAY", "streak days must be unique")
		}
		seenDays[rule.Day] = struct{}{}
		lotteryAttempts := rule.LotteryAttempts
		if lotteryAttempts <= 0 && rule.BonusAmount > 0 {
			lotteryAttempts = 1
		}
		if lotteryAttempts <= 0 || lotteryAttempts > checkinStreakMaxAttempts {
			return nil, infraerrors.BadRequest("CHECKIN_STREAK_CONFIG_INVALID_LOTTERY_ATTEMPTS", fmt.Sprintf("rule %d: lottery attempts must be between 1 and %d", index+1, checkinStreakMaxAttempts))
		}
		normalizedRule := CheckinStreakRule{
			Day:             rule.Day,
			LotteryAttempts: lotteryAttempts,
		}
		normalized.StreakRules = append(normalized.StreakRules, normalizedRule)
	}
	sort.SliceStable(normalized.StreakRules, func(i, j int) bool {
		return normalized.StreakRules[i].Day < normalized.StreakRules[j].Day
	})
	return normalized, nil
}

func mustMarshalCheckinRewardConfig(cfg CheckinConfig) string {
	payload := struct {
		StreakEnabled     bool                `json:"streak_enabled"`
		StreakRules       []CheckinStreakRule `json:"streak_rules"`
		StreakRewardEndAt string              `json:"streak_reward_end_at"`
	}{
		StreakEnabled:     cfg.StreakEnabled,
		StreakRules:       cfg.StreakRules,
		StreakRewardEndAt: cfg.StreakRewardEndAt,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(raw)
}

func selectConsumptionBasedCheckinReward(previousDayUsage, roll float64) float64 {
	usage := math.Max(0, previousDayUsage)
	if math.IsNaN(usage) || math.IsInf(usage, 0) || usage < 0.1 {
		return 0
	}
	roll = clampRewardRoll(roll)
	switch {
	case usage < 5:
		return 0.1
	case usage < 50:
		return roundCheckinMoney(0.1 + roll*0.4)
	case usage < 100:
		return roundCheckinMoney(0.5 + roll*0.5)
	default:
		return roundCheckinMoney(1 + 4*math.Pow(roll, 40))
	}
}

func consumptionBasedUsageRebate(previousDayUsage float64) float64 {
	usage := math.Max(0, previousDayUsage)
	if math.IsNaN(usage) || math.IsInf(usage, 0) {
		return 0
	}
	return math.Min(10, roundCheckinMoney(usage*0.05))
}

func calculateConsumptionBasedCheckinReward(previousDayUsage, roll float64) checkinRewardCalculation {
	// Determine the tier from the same unrounded spend used by the preview.
	usage := math.Max(0, previousDayUsage)
	base := selectConsumptionBasedCheckinReward(usage, roll)
	rebate := consumptionBasedUsageRebate(usage)
	return checkinRewardCalculation{
		PreviousDayUsage: usage,
		BaseReward:       base,
		UsageRebate:      rebate,
		TotalReward:      roundCheckinMoney(base + rebate),
	}
}

func (s *CheckinService) dateDaysAgo(days int) string {
	today, _ := s.currentBeijingDay()
	parsed, err := time.ParseInLocation("2006-01-02", today, s.beijingLocation)
	if err != nil {
		return today
	}
	return parsed.AddDate(0, 0, -days).Format("2006-01-02")
}

func (s *CheckinService) isBlacklisted(ctx context.Context, userID int64) (bool, error) {
	return s.entClient.UserCheckinBlacklist.Query().
		Where(
			usercheckinblacklist.UserIDEQ(userID),
			usercheckinblacklist.RemovedAtIsNil(),
		).
		Exist(ctx)
}

func (s *CheckinService) getCheckinByUserAndDate(ctx context.Context, userID int64, checkinDate string) (*CheckinRecord, error) {
	return s.getCheckinByUserAndDateWithClient(ctx, s.entClient, userID, checkinDate)
}

func (s *CheckinService) getCheckinByUserAndDateWithClient(
	ctx context.Context,
	client *dbent.Client,
	userID int64,
	checkinDate string,
) (*CheckinRecord, error) {
	if client == nil {
		return nil, fmt.Errorf("check-in storage is not configured")
	}
	record, err := client.UserCheckin.Query().
		Where(
			usercheckin.UserIDEQ(userID),
			usercheckin.CheckinDateEQ(checkinDate),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	out := checkinRecordFromEntity(record)
	return &out, nil
}

func (s *CheckinService) alreadyCheckedInResult(ctx context.Context, record *CheckinRecord, nextReset time.Time) (*CheckinResult, error) {
	latestBalance := record.BalanceAfter
	if userEntity, err := s.entClient.User.Get(ctx, record.UserID); err == nil {
		latestBalance = userEntity.Balance
	} else if !dbent.IsNotFound(err) {
		return nil, err
	}
	policy, err := s.currentCheckinPolicyState(ctx, record.UserID, record.CheckinDate)
	if err != nil {
		return nil, err
	}
	cfg := policy.Config
	history, err := s.checkinHistorySnapshot(ctx, record.UserID, record.CheckinDate, cfg)
	if err != nil {
		return nil, err
	}
	checkedInAt := record.CreatedAt
	return &CheckinResult{
		CheckinStatus: CheckinStatus{
			Enabled:                policy.Enabled,
			Eligible:               policy.Eligible,
			Blacklisted:            policy.Blacklisted,
			CheckedIn:              true,
			CheckinDate:            record.CheckinDate,
			RewardMode:             CheckinRewardModeConsumption,
			StreakEnabled:          s.streakRewardsActive(*cfg),
			StreakDay:              record.StreakDay,
			CurrentStreak:          record.StreakDay,
			LifetimeDays:           history.LifetimeDays,
			LifetimeRewardAmount:   history.LifetimeRewardAmount,
			BaseRewardAmount:       record.BaseRewardAmount,
			PreviousDayUsageAmount: record.PreviousDayUsageAmount,
			UsageRebateAmount:      record.UsageRebateAmount,
			RewardCapAdjustment:    record.RewardCapAdjustment,
			EstimatedUsageRebate:   record.UsageRebateAmount,
			BonusRewardAmount:      record.BonusRewardAmount,
			LotteryAttemptsReward:  record.LotteryAttemptsReward,
			TotalRewardAmount:      record.TotalRewardAmount,
			RewardAmount:           record.RewardAmount,
			RewardCampaignID:       cloneOptionalInt64(record.RewardCampaignID),
			RewardCampaignName:     record.RewardCampaignName,
			CheckedInAt:            &checkedInAt,
			NextResetAt:            nextReset,
			MinTotalUsageUSD:       cfg.MinTotalUsageUSD,
			TotalUsageUSD:          policy.TotalUsageUSD,
			MinTotalRechargeUSD:    cfg.MinTotalRechargeUSD,
			TotalRechargeUSD:       policy.TotalRechargeUSD,
			WhitelistExempt:        policy.WhitelistExempt,
			IneligibleReason:       policy.IneligibleReason,
			NextStreakRule:         nextCheckinStreakRuleForConfig(*s.effectiveStreakConfig(cfg), record.StreakDay),
			RecentRecords:          history.RecentRecords,
		},
		AlreadyCheckedIn: true,
		BalanceBefore:    record.BalanceBefore,
		BalanceAfter:     latestBalance,
	}, nil
}

func (s *CheckinService) totalUsageUSD(ctx context.Context, userID int64) (float64, error) {
	return s.totalUsageUSDWithClient(ctx, s.entClient, userID)
}

func (s *CheckinService) totalRechargeUSD(ctx context.Context, userID int64) (float64, error) {
	return s.totalRechargeUSDWithClient(ctx, s.entClient, userID)
}

func (s *CheckinService) totalRechargeUSDWithClient(ctx context.Context, client *dbent.Client, userID int64) (float64, error) {
	userEntity, err := client.User.Get(ctx, userID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return 0, ErrUserNotFound.WithCause(err)
		}
		return 0, fmt.Errorf("get user check-in recharge: %w", err)
	}
	return userEntity.TotalRecharged, nil
}

func (s *CheckinService) totalCheckinRewardAmount(ctx context.Context, userID int64) (float64, error) {
	return s.totalCheckinRewardAmountWithClient(ctx, s.entClient, userID)
}

func (s *CheckinService) totalCheckinRewardAmountWithClient(ctx context.Context, client *dbent.Client, userID int64) (float64, error) {
	var result []struct {
		Sum float64 `json:"sum"`
	}
	err := client.UserCheckin.Query().
		Where(usercheckin.UserIDEQ(userID)).
		Aggregate(dbent.As(checkinLifetimeRewardSum(), "sum")).
		Scan(ctx, &result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("sum user check-in rewards: %w", err)
	}
	if len(result) == 0 || math.IsNaN(result[0].Sum) || math.IsInf(result[0].Sum, 0) {
		return 0, nil
	}
	return roundCheckinMoney(result[0].Sum), nil
}

// checkinLifetimeRewardSum uses the normalized total reward when available,
// while preserving compatibility with records created before that field was
// populated.
func checkinLifetimeRewardSum() dbent.AggregateFunc {
	return func(selector *entsql.Selector) string {
		totalReward := selector.C(usercheckin.FieldTotalRewardAmount)
		reward := selector.C(usercheckin.FieldRewardAmount)
		return fmt.Sprintf(
			"COALESCE(SUM(CASE WHEN %s = 0 THEN %s ELSE %s END), 0)",
			totalReward,
			reward,
			totalReward,
		)
	}
}

func (s *CheckinService) totalUsageUSDWithClient(ctx context.Context, client *dbent.Client, userID int64) (float64, error) {
	var result []struct {
		Sum float64 `json:"sum"`
	}
	err := client.UsageLog.Query().
		Where(usagelog.UserIDEQ(userID)).
		Aggregate(dbent.As(checkinEligibilityUsageSum(), "sum")).
		Scan(ctx, &result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("sum user check-in usage: %w", err)
	}
	if len(result) == 0 {
		return 0, nil
	}
	return result[0].Sum, nil
}

// checkinEligibilityUsageSum returns the cumulative ordinary-funded portion
// used only for check-in eligibility. CASE is the portable SQL equivalent of
// GREATEST(actual_cost - threshold_exempt_cost, 0).
func checkinEligibilityUsageSum() dbent.AggregateFunc {
	return func(selector *entsql.Selector) string {
		actualCost := selector.C(usagelog.FieldActualCost)
		thresholdExemptCost := selector.C(usagelog.FieldThresholdExemptCost)
		return fmt.Sprintf(
			"COALESCE(SUM(CASE WHEN %s - %s > 0 THEN %s - %s ELSE 0 END), 0)",
			actualCost,
			thresholdExemptCost,
			actualCost,
			thresholdExemptCost,
		)
	}
}

func (s *CheckinService) previousBeijingDayUsageExactUSDWithClient(ctx context.Context, client *dbent.Client, userID int64, checkinDate string) (float64, error) {
	checkinDay, err := time.ParseInLocation("2006-01-02", checkinDate, s.beijingLocation)
	if err != nil {
		return 0, fmt.Errorf("parse check-in date for previous-day usage: %w", err)
	}
	start := checkinDay.AddDate(0, 0, -1)
	end := checkinDay
	var result []struct {
		Sum float64 `json:"sum"`
	}
	err = client.UsageLog.Query().
		Where(
			usagelog.UserIDEQ(userID),
			usagelog.CreatedAtGTE(start),
			usagelog.CreatedAtLT(end),
		).
		Aggregate(dbent.As(dbent.Sum(usagelog.FieldActualCost), "sum")).
		Scan(ctx, &result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("sum previous Beijing day usage: %w", err)
	}
	if len(result) == 0 || result[0].Sum <= 0 || math.IsNaN(result[0].Sum) || math.IsInf(result[0].Sum, 0) {
		return 0, nil
	}
	return result[0].Sum, nil
}

type checkinHistorySnapshotResult struct {
	CurrentStreak        int
	LifetimeDays         int
	LifetimeRewardAmount float64
	RecentRecords        []CheckinRecord
}

func (s *CheckinService) checkinHistorySnapshot(ctx context.Context, userID int64, checkinDate string, cfg *CheckinConfig) (*checkinHistorySnapshotResult, error) {
	dates, err := listCheckinDatesWithClient(ctx, s.entClient, userID, checkinHistoryLookbackLimit(cfg))
	if err != nil {
		return nil, err
	}
	lifetimeDays, err := s.countCheckinsForUser(ctx, s.entClient, userID)
	if err != nil {
		return nil, err
	}
	lifetimeRewardAmount, err := s.totalCheckinRewardAmount(ctx, userID)
	if err != nil {
		return nil, err
	}
	recentRecords, err := s.ListHistoryForUser(ctx, userID, checkinRecentRecordsLimit)
	if err != nil {
		return nil, err
	}
	return &checkinHistorySnapshotResult{
		CurrentStreak:        computeCurrentStreakDates(dates, checkinDate, s.beijingLocation),
		LifetimeDays:         lifetimeDays,
		LifetimeRewardAmount: lifetimeRewardAmount,
		RecentRecords:        recentRecords,
	}, nil
}

func (s *CheckinService) nextCheckinCounters(ctx context.Context, client *dbent.Client, userID int64, checkinDate string, cfg *CheckinConfig) (int, int, error) {
	dates, err := listCheckinDatesWithClient(ctx, client, userID, checkinHistoryLookbackLimit(cfg))
	if err != nil {
		return 0, 0, err
	}
	lifetimeDays, err := s.countCheckinsForUser(ctx, client, userID)
	if err != nil {
		return 0, 0, err
	}
	currentStreak := computeCurrentStreakDates(dates, previousBeijingDate(checkinDate, s.beijingLocation), s.beijingLocation)
	if currentStreak <= 0 {
		currentStreak = 0
	}
	return currentStreak + 1, lifetimeDays + 1, nil
}

func (s *CheckinService) countCheckinsForUser(ctx context.Context, client *dbent.Client, userID int64) (int, error) {
	return client.UserCheckin.Query().
		Where(usercheckin.UserIDEQ(userID)).
		Count(ctx)
}

func (s *CheckinService) invalidateBalanceCaches(ctx context.Context, userID int64) {
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.billingCacheService != nil {
		go func() {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
		}()
	}
}

func (s *CheckinService) aggregateCheckins(ctx context.Context, startDate, endDate string) (int, float64, error) {
	records, err := s.entClient.UserCheckin.Query().
		Where(
			usercheckin.CheckinDateGTE(startDate),
			usercheckin.CheckinDateLTE(endDate),
		).
		All(ctx)
	if err != nil {
		return 0, 0, err
	}
	var reward float64
	for _, record := range records {
		reward += record.RewardAmount
	}
	return len(records), reward, nil
}

func selectCheckinStreakLotteryAttempts(cfg CheckinConfig, streakDay int) int {
	if streakDay <= 0 {
		return 0
	}
	normalized, err := normalizeCheckinConfig(cfg)
	if err != nil || !normalized.StreakEnabled {
		return 0
	}
	for _, rule := range normalized.StreakRules {
		if rule.Day == streakDay {
			return rule.LotteryAttempts
		}
	}
	return 0
}

func nextCheckinStreakRule(rules []CheckinStreakRule, currentStreak int) *CheckinStreakRule {
	for _, rule := range rules {
		if rule.Day > currentStreak {
			copy := rule
			return &copy
		}
	}
	return nil
}

func nextCheckinStreakRuleForConfig(cfg CheckinConfig, currentStreak int) *CheckinStreakRule {
	if !cfg.StreakEnabled {
		return nil
	}
	return nextCheckinStreakRule(cfg.StreakRules, currentStreak)
}

func checkinHistoryLookbackLimit(cfg *CheckinConfig) int {
	limit := checkinStreakLookbackFloor
	if cfg == nil {
		return limit
	}
	for _, rule := range cfg.StreakRules {
		if rule.Day > limit {
			limit = rule.Day
		}
	}
	return limit
}

func clampRewardRoll(roll float64) float64 {
	if math.IsNaN(roll) || roll < 0 {
		return 0
	}
	if roll >= 1 {
		return 0.9999999999
	}
	return roll
}

func roundCheckinMoney(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return math.Round(value*100) / 100
}

func computeCurrentStreakDates(dates []string, endDate string, loc *time.Location) int {
	if len(dates) == 0 || strings.TrimSpace(endDate) == "" {
		return 0
	}
	dateSet := make(map[string]struct{}, len(dates))
	for _, date := range dates {
		dateSet[date] = struct{}{}
	}
	current, err := time.ParseInLocation("2006-01-02", endDate, loc)
	if err != nil {
		return 0
	}
	streak := 0
	for {
		if _, ok := dateSet[current.Format("2006-01-02")]; !ok {
			return streak
		}
		streak++
		current = current.AddDate(0, 0, -1)
	}
}

func previousBeijingDate(date string, loc *time.Location) string {
	parsed, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		return date
	}
	return parsed.AddDate(0, 0, -1).Format("2006-01-02")
}

func listCheckinRecordsWithClient(ctx context.Context, client *dbent.Client, userID int64, limit int) ([]CheckinRecord, error) {
	if limit <= 0 {
		limit = 10
	}
	entities, err := client.UserCheckin.Query().
		Where(usercheckin.UserIDEQ(userID)).
		Order(dbent.Desc(usercheckin.FieldCheckinDate), dbent.Desc(usercheckin.FieldID)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CheckinRecord, 0, len(entities))
	for _, entity := range entities {
		record := checkinRecordFromEntity(entity)
		record.RewardCampaignTiers = nil
		out = append(out, record)
	}
	return out, nil
}

func listCheckinDatesWithClient(ctx context.Context, client *dbent.Client, userID int64, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 10
	}
	var dates []string
	err := client.UserCheckin.Query().
		Where(usercheckin.UserIDEQ(userID)).
		Order(dbent.Desc(usercheckin.FieldCheckinDate), dbent.Desc(usercheckin.FieldID)).
		Limit(limit).
		Select(usercheckin.FieldCheckinDate).
		Scan(ctx, &dates)
	if err != nil {
		return nil, err
	}
	return dates, nil
}

func checkinRecordFromEntity(entity *dbent.UserCheckin) CheckinRecord {
	totalReward := entity.TotalRewardAmount
	if totalReward == 0 {
		totalReward = entity.RewardAmount
	}
	baseReward := entity.BaseRewardAmount
	if baseReward == 0 {
		baseReward = totalReward
	}
	out := CheckinRecord{
		ID:                     entity.ID,
		UserID:                 entity.UserID,
		CheckinDate:            entity.CheckinDate,
		StreakDay:              entity.StreakDay,
		BaseRewardAmount:       baseReward,
		PreviousDayUsageAmount: entity.PreviousDayUsageAmount,
		UsageRebateAmount:      entity.UsageRebateAmount,
		RewardCapAdjustment:    entity.RewardCapAdjustment,
		BonusRewardAmount:      entity.BonusRewardAmount,
		LotteryAttemptsReward:  entity.LotteryAttemptsReward,
		TotalRewardAmount:      totalReward,
		RewardAmount:           totalReward,
		RewardCampaignID:       cloneOptionalInt64(entity.RewardCampaignID),
		RewardCampaignName:     entity.RewardCampaignName,
		RewardCampaignTiers:    append([]CheckinRewardTier(nil), entity.RewardCampaignTiersSnapshot...),
		BalanceBefore:          entity.BalanceBefore,
		BalanceAfter:           entity.BalanceAfter,
		CreatedAt:              entity.CreatedAt,
	}
	if out.StreakDay <= 0 {
		out.StreakDay = 1
	}
	if entity.Edges.User != nil {
		out.UserEmail = entity.Edges.User.Email
		out.Username = entity.Edges.User.Username
	}
	return out
}

func applyCheckinRecordToStatus(status *CheckinStatus, record *CheckinRecord, cfg *CheckinConfig) {
	if status == nil || record == nil {
		return
	}
	status.CheckedIn = true
	status.StreakDay = record.StreakDay
	status.CurrentStreak = record.StreakDay
	status.BaseRewardAmount = record.BaseRewardAmount
	status.PreviousDayUsageAmount = record.PreviousDayUsageAmount
	status.UsageRebateAmount = record.UsageRebateAmount
	status.RewardCapAdjustment = record.RewardCapAdjustment
	status.EstimatedUsageRebate = record.UsageRebateAmount
	status.BonusRewardAmount = record.BonusRewardAmount
	status.LotteryAttemptsReward = record.LotteryAttemptsReward
	status.TotalRewardAmount = record.TotalRewardAmount
	status.RewardAmount = record.RewardAmount
	status.RewardCampaignID = cloneOptionalInt64(record.RewardCampaignID)
	status.RewardCampaignName = record.RewardCampaignName
	checkedInAt := record.CreatedAt
	status.CheckedInAt = &checkedInAt
	if cfg != nil {
		status.StreakEnabled = cfg.StreakEnabled
		status.NextStreakRule = nextCheckinStreakRuleForConfig(*cfg, record.StreakDay)
	}
}

func checkinBlacklistEntryFromEntity(entity *dbent.UserCheckinBlacklist) CheckinBlacklistEntry {
	out := CheckinBlacklistEntry{
		ID:        entity.ID,
		UserID:    entity.UserID,
		CreatedBy: entity.CreatedBy,
		RemovedBy: entity.RemovedBy,
		RemovedAt: entity.RemovedAt,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
	if entity.Reason != nil {
		out.Reason = *entity.Reason
	}
	if entity.Edges.User != nil {
		out.UserEmail = entity.Edges.User.Email
		out.Username = entity.Edges.User.Username
	}
	return out
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	if dbent.IsConstraintError(err) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "constraint failed")
}

func isUserCheckinDateUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505" && pqErr.Constraint == "user_checkins_user_id_date_uq"
	}
	const sqliteSignature = "unique constraint failed: user_checkins.user_id, user_checkins.checkin_date"
	message := strings.ToLower(err.Error())
	index := strings.LastIndex(message, sqliteSignature)
	if index < 0 {
		return false
	}
	suffix := strings.TrimSpace(message[index+len(sqliteSignature):])
	if suffix == "" {
		return true
	}
	if len(suffix) < 3 || suffix[0] != '(' || suffix[len(suffix)-1] != ')' {
		return false
	}
	_, parseErr := strconv.Atoi(strings.TrimSpace(suffix[1 : len(suffix)-1]))
	return parseErr == nil
}

func (s *CheckinService) ListHistoryForUser(ctx context.Context, userID int64, limit int) ([]CheckinRecord, error) {
	return listCheckinRecordsWithClient(ctx, s.entClient, userID, limit)
}
