package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/shopspring/decimal"
)

func (s *GatewayService) getUserGroupRateMultiplier(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	if s == nil {
		return groupDefaultMultiplier
	}
	resolver := s.userGroupRateResolver
	if resolver == nil {
		resolver = newUserGroupRateResolver(
			s.userGroupRateRepo,
			s.userGroupRateCache,
			resolveUserGroupRateCacheTTL(s.cfg),
			&s.userGroupRateSF,
			"service.gateway",
		)
	}
	return resolver.Resolve(ctx, userID, groupID, groupDefaultMultiplier)
}

// ResolveUserGroupRateMultiplier resolves the same cached multiplier used by usage billing.
func (s *GatewayService) ResolveUserGroupRateMultiplier(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	return s.getUserGroupRateMultiplier(ctx, userID, groupID, groupDefaultMultiplier)
}

// RecordUsageInput 记录使用量的输入参数。
// 异步 worker 只接收计费所需快照，不能持有 ParsedRequest/RequestBodyRef 这类大请求体引用。
type RecordUsageInput struct {
	Result             *ForwardResult
	ParsedRequest      *ParsedRequest // 可选：请求体快照，用于需要原始请求结构的计费策略
	APIKey             *APIKey
	User               *User
	Account            *Account
	Subscription       *UserSubscription  // 可选：订阅信息
	PricingAt          time.Time          // token 售价固定时刻；零值保持既有的记录时刻语义
	InboundEndpoint    string             // 入站端点（客户端请求路径）
	UpstreamEndpoint   string             // 上游端点（标准化后的上游路径）
	UserAgent          string             // 请求的 User-Agent
	IPAddress          string             // 请求的客户端 IP 地址
	SessionID          string             // 客户端显式会话标识（session_id / X-Session-Id 等请求头），仅用于用量行会话关联
	RequestPayloadHash string             // 请求体语义哈希，用于降低 request_id 误复用时的静默误去重风险
	ForceCacheBilling  bool               // 强制缓存计费：将 input_tokens 转为 cache_read 计费（用于粘性会话切换）
	CyberBlocked       bool               // 上游安全策略/Safeguard 命中：写入 request_type=cyber
	APIKeyService      APIKeyQuotaUpdater // 可选：用于更新API Key配额
	QuotaPlatform      string             // user×platform 配额计量平台：handler 在请求 ctx 内经 QuotaPlatform() 算定后传入（后扣运行在 worker 池 background ctx 上，取不到 ForcePlatform）

	ChannelUsageFields // 渠道映射信息（由 handler 在 Forward 前解析）
}

// GatewayCyberPolicyUsageInput carries fields for recording a cyber/safeguard
// usage row when GatewayService.Forward* exited with an error and nil result.
type GatewayCyberPolicyUsageInput struct {
	APIKey             *APIKey
	Account            *Account
	Subscription       *UserSubscription
	QuotaPlatform      string
	RequestID          string
	Model              string
	UpstreamModel      string
	PricingAt          time.Time
	Stream             bool
	InputTokens        int
	OutputTokens       int
	InboundEndpoint    string
	UpstreamEndpoint   string
	UserAgent          string
	IPAddress          string
	SessionID          string
	RequestPayloadHash string
	APIKeyService      APIKeyQuotaUpdater
	ChannelUsageFields
}

// RecordCyberPolicyUsageLog writes a request_type=cyber usage row on the
// Anthropic/generic billing pipeline when an upstream safeguard rejection
// terminated Forward before normal RecordUsage ran.
func (s *GatewayService) RecordCyberPolicyUsageLog(ctx context.Context, in GatewayCyberPolicyUsageInput) {
	if s == nil || in.APIKey == nil || in.APIKey.User == nil || in.Account == nil || strings.TrimSpace(in.Model) == "" {
		return
	}
	upstreamModel := strings.TrimSpace(in.UpstreamModel)
	if upstreamModel == "" {
		if mapped := strings.TrimSpace(in.ChannelMappedModel); mapped != "" {
			upstreamModel = in.Account.GetMappedModel(mapped)
		} else {
			upstreamModel = in.Account.GetMappedModel(in.Model)
		}
	}
	result := &ForwardResult{
		RequestID:     in.RequestID,
		Model:         in.Model,
		UpstreamModel: upstreamModel,
		Stream:        in.Stream,
		Usage: ClaudeUsage{
			InputTokens:  in.InputTokens,
			OutputTokens: in.OutputTokens,
		},
	}
	if err := s.RecordUsage(ctx, &RecordUsageInput{
		Result:             result,
		APIKey:             in.APIKey,
		User:               in.APIKey.User,
		Account:            in.Account,
		Subscription:       in.Subscription,
		PricingAt:          in.PricingAt,
		InboundEndpoint:    in.InboundEndpoint,
		UpstreamEndpoint:   in.UpstreamEndpoint,
		UserAgent:          in.UserAgent,
		IPAddress:          in.IPAddress,
		SessionID:          in.SessionID,
		RequestPayloadHash: in.RequestPayloadHash,
		CyberBlocked:       true,
		APIKeyService:      in.APIKeyService,
		QuotaPlatform:      in.QuotaPlatform,
		ChannelUsageFields: in.ChannelUsageFields,
	}); err != nil {
		logger.LegacyPrintf("service.gateway", "cyber/safeguard usage record failed: request_id=%s err=%v", in.RequestID, err)
	}
}

// APIKeyQuotaUpdater defines the interface for updating API Key quota and rate limit usage
type APIKeyQuotaUpdater interface {
	UpdateQuotaUsed(ctx context.Context, apiKeyID int64, cost float64) error
	UpdateRateLimitUsage(ctx context.Context, apiKeyID int64, cost float64) error
}

type apiKeyAuthCacheInvalidator interface {
	InvalidateAuthCacheByKey(ctx context.Context, key string)
}

type usageLogBestEffortWriter interface {
	CreateBestEffort(ctx context.Context, log *UsageLog) error
}

type usageResponseOutcomeWriter interface {
	UpsertResponseOutcome(ctx context.Context, log *UsageLog) error
}

// postUsageBillingParams 统一扣费所需的参数
type postUsageBillingParams struct {
	Cost *CostBreakdown
	// AccountQuotaTotalCost retains the pre-policy upstream cost when customer
	// input receives an explicit counting discount. Nil preserves other paths.
	AccountQuotaTotalCost *float64
	User                  *User
	APIKey                *APIKey
	Account               *Account
	Subscription          *UserSubscription
	RequestPayloadHash    string
	IsSubscriptionBill    bool
	AccountRateMultiplier float64
	APIKeyService         APIKeyQuotaUpdater
	Platform              string // 来自 APIKey 关联 Group 的平台标识
	// SimpleModeKeyRateLimitOnly opts the request into the simple-mode billing
	// path that records only API-key 5h/1d/7d window usage. It must not trigger
	// balance, subscription, account, platform, or lifetime-key-quota effects.
	SimpleModeKeyRateLimitOnly bool
	// DeductionKey identifies the committed billing request for balance-low
	// notification dedup. It is set from the billing command so replays of the
	// same deduction keep one notification key, while a later deduction that
	// crosses the threshold again gets its own key.
	DeductionKey string
}

var ErrSimpleModeKeyRateLimitBillingUnavailable = errors.New("simple mode api key rate-limit billing unavailable")

func simpleModeKeyRateLimitBillingEnabled(cfg *config.Config, apiKey *APIKey) bool {
	return cfg != nil && cfg.RunMode == config.RunModeSimple && cfg.SimpleModeKeyRateLimitEnabled && apiKey != nil && apiKey.HasRateLimits()
}

// resolveRecordUsageBillingIdentity keeps system custom subscription billing
// anchored to the monthly container while the API key clone continues to carry
// the direct source group used for pricing and scheduling.
func resolveRecordUsageBillingIdentity(ctx context.Context, apiKey *APIKey, user *User, subscription *UserSubscription) (bool, *SystemCustomGroupResolution, error) {
	resolution, systemCustom := SystemCustomGroupResolutionFromContext(ctx)
	if !systemCustom && ctx != nil && ctx.Value(ctxkey.SystemCustomGroupResolution) != nil {
		return false, nil, ErrSystemCustomGroupSourceUnavailable
	}
	if systemCustom {
		if resolution.BillingGroupID == resolution.SourceGroupID || apiKey == nil || apiKey.GroupID == nil ||
			*apiKey.GroupID != resolution.SourceGroupID || apiKey.Group == nil ||
			apiKey.Group.ID != resolution.SourceGroupID ||
			!strings.EqualFold(strings.TrimSpace(apiKey.Group.Platform), strings.TrimSpace(resolution.SourcePlatform)) ||
			strings.EqualFold(strings.TrimSpace(apiKey.Group.Platform), PlatformComposite) ||
			apiKey.Group.SystemCustomRoutingEnabled {
			return false, nil, ErrSystemCustomGroupSourceUnavailable
		}
		if user == nil || user.ID <= 0 || apiKey.UserID != user.ID || apiKey.User == nil || apiKey.User.ID != user.ID ||
			subscription == nil || subscription.ID <= 0 || subscription.UserID != user.ID ||
			subscription.GroupID != resolution.BillingGroupID || subscription.Group == nil ||
			subscription.Group.ID != resolution.BillingGroupID || !subscription.Group.IsSystemCustomRouteGroup() ||
			(subscription.User != nil && subscription.User.ID != user.ID) {
			return false, nil, ErrSubscriptionInvalid
		}
		return true, &resolution, nil
	}

	return subscription != nil && apiKey != nil && apiKey.Group != nil && apiKey.Group.IsSubscriptionType(), nil, nil
}

// PlatformFromAPIKey 从 APIKey 关联的 Group 推导 platform 名称。
// apiKey 为 nil 或 Group 信息缺失时返回空串（调用方据此 short-circuit quota 累加）。
// 导出供 handler 层调用。
func PlatformFromAPIKey(apiKey *APIKey) string {
	if apiKey == nil || apiKey.Group == nil {
		return ""
	}
	return apiKey.Group.Platform
}

// QuotaPlatform 返回 user×platform 配额计量使用的平台标识。
// 强制平台路由（如 /antigravity）优先按 ctx 中的 ForcePlatform 计量，否则回退到
// APIKey 关联 Group 的平台。
//
// 注意：必须用带 ForcePlatform 的请求 context 调用（如 handler 的 c.Request.Context()）。
// 后扣运行在 worker 池的 background ctx 上没有 ForcePlatform，因此后扣平台由 handler
// 预先算定、经 RecordUsageInput.QuotaPlatform 传入，不要在后扣链路用 worker ctx 调用本函数。
func QuotaPlatform(ctx context.Context, apiKey *APIKey) string {
	if ctx != nil {
		if fp, ok := ctx.Value(ctxkey.ForcePlatform).(string); ok && fp != "" {
			return fp
		}
	}
	if platform, ok := ResolvedTargetPlatformFromContext(ctx); ok {
		return platform
	}
	platform := PlatformFromAPIKey(apiKey)
	if platform == PlatformComposite {
		return ""
	}
	return platform
}

func (p *postUsageBillingParams) shouldDeductAPIKeyQuota() bool {
	return p.Cost.ActualCost > 0 && p.APIKey.Quota > 0 && p.APIKeyService != nil
}

func (p *postUsageBillingParams) shouldUpdateRateLimits() bool {
	return p.Cost.ActualCost > 0 && p.APIKey.HasRateLimits() && p.APIKeyService != nil
}

func (p *postUsageBillingParams) shouldUpdateAccountQuota() bool {
	return p.accountQuotaTotalCost() > 0 && p.Account.SupportsAccountQuota() && p.Account.HasAnyQuotaLimit()
}

func (p *postUsageBillingParams) accountQuotaTotalCost() float64 {
	if p.AccountQuotaTotalCost != nil {
		return *p.AccountQuotaTotalCost
	}
	return p.Cost.TotalCost
}

// postUsageBilling is the legacy fallback billing path used when the unified
// billing repo is unavailable. Its usage row, deduction, and gift attribution
// commit together; the usage row is also the idempotency claim.
func postUsageBilling(ctx context.Context, requestID string, usageLog *UsageLog, p *postUsageBillingParams, deps *billingDeps) (bool, error) {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return false, ErrUsageBillingRequestIDRequired
	}
	if usageLog == nil || p == nil || p.Cost == nil || deps == nil || deps.usageLogRepo == nil {
		return false, ErrUsageBillingTransactionRunnerRequired
	}
	// A cache-backed production instance must use the unified billing repository.
	// Otherwise the database could commit before a Redis repair fails, leaving a
	// stale eligibility decision with no durable retry. Cacheless lightweight
	// callers retain the atomic legacy compatibility path below.
	if deps.billingCacheService != nil && deps.billingCacheService.cache != nil {
		return false, ErrUsageBillingSideEffectRepositoryRequired
	}
	if err := ValidateUsageBillingActualCost(p.Cost.ActualCost); err != nil {
		return false, err
	}
	if err := ValidateUsageBillingActualCost(p.Cost.TotalCost); err != nil {
		return false, err
	}
	runner, ok := deps.usageLogRepo.(UsageBillingTransactionRunner)
	if !ok {
		return false, ErrUsageBillingTransactionRunnerRequired
	}
	if p.APIKey == nil || p.User == nil || p.Account == nil {
		return false, ErrUsageBillingSideEffectRepositoryRequired
	}
	// The legacy path can only mutate API-key quota/rate-limit state when the
	// corresponding updater was supplied.  Callers that do not provide that
	// optional service have no API-key side effect to join atomically.
	requiresAPIKeyQuota := p.shouldDeductAPIKeyQuota()
	requiresAPIKeyRateLimit := p.shouldUpdateRateLimits()
	if requiresAPIKeyQuota || requiresAPIKeyRateLimit {
		return false, ErrUsageBillingSideEffectRepositoryRequired
	}
	requiresAccountQuota := p.shouldUpdateAccountQuota()
	if requiresAccountQuota {
		return false, ErrUsageBillingSideEffectRepositoryRequired
	}
	if !p.IsSubscriptionBill && p.Platform != "" && p.Cost.ActualCost > 0 {
		// Production wiring always supplies the platform quota repository. If it is
		// present, the legacy fallback cannot atomically join its raw SQL mutation to
		// the usage-log transaction, so fail before claiming or charging anything.
		// Lightweight callers without platform quota infrastructure keep the legacy
		// path available.
		if deps.userPlatformQuotaRepo != nil {
			return false, ErrUsageBillingSideEffectRepositoryRequired
		}
	}

	billingCtx, cancel := detachedBillingContext(ctx)
	defer cancel()

	cost := p.Cost
	var applied bool
	err := runner.RunUsageBillingTransaction(billingCtx, func(txCtx context.Context) error {
		usageLog.RequestID = requestID
		inserted, err := deps.usageLogRepo.Create(txCtx, usageLog)
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		applied = true

		if p.IsSubscriptionBill {
			if cost.ActualCost > 0 {
				if deps.userSubRepo == nil || p.Subscription == nil {
					return ErrUsageBillingSideEffectRepositoryRequired
				}
				if err := deps.userSubRepo.IncrementUsage(txCtx, p.Subscription.ID, cost.ActualCost); err != nil {
					return err
				}
			}
		} else if cost.ActualCost > 0 {
			giftRepo, ok := deps.userRepo.(GiftAllocatingBalanceRepository)
			if !ok {
				return ErrGiftAllocatingBalanceRepositoryRequired
			}
			thresholdRepo, ok := deps.usageLogRepo.(UsageLogThresholdExemptRepository)
			if !ok {
				return ErrUsageLogThresholdExemptRepositoryRequired
			}
			result, err := giftRepo.DeductBalanceWithGiftAllocation(txCtx, p.User.ID, cost.ActualCost)
			if err != nil {
				return err
			}
			usageLog.ThresholdExemptCost = clampUsageBillingThresholdExemptCost(result.ThresholdExemptCost, usageLog.ActualCost, false)
			if err := thresholdRepo.UpdateThresholdExemptCost(txCtx, usageLog.ID, usageLog.ThresholdExemptCost); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if !applied {
		if err := reconcileLegacyBillingReplayCaches(billingCtx, p, deps); err != nil {
			return false, err
		}
		return false, nil
	}

	if p.IsSubscriptionBill && cost.ActualCost > 0 && deps.billingCacheService != nil {
		if billingGroupID, ok := resolveSubscriptionBillingGroupID(billingCtx, p); ok {
			if err := deps.billingCacheService.UpdateSubscriptionUsage(billingCtx, p.User.ID, billingGroupID, cost.ActualCost); err != nil {
				return true, fmt.Errorf("update subscription cache after legacy billing: %w", err)
			}
		}
	} else if cost.ActualCost > 0 && deps.billingCacheService != nil {
		if err := deps.billingCacheService.InvalidateUserBalance(billingCtx, p.User.ID); err != nil {
			return true, fmt.Errorf("invalidate balance cache after legacy billing: %w", err)
		}
	}

	// NOTE: finalizePostUsageBilling is NOT called here to avoid double-queuing
	// cache updates. The legacy path does DB writes directly; the finalize path
	// does cache queue + notifications. Notifications are dispatched separately
	// by the caller after recording the usage log.
	return true, nil
}

func reconcileLegacyBillingReplayCaches(ctx context.Context, p *postUsageBillingParams, deps *billingDeps) error {
	if p == nil || deps == nil {
		return nil
	}
	if p.Cost == nil || p.Cost.ActualCost <= 0 || p.User == nil || deps.billingCacheService == nil {
		return nil
	}
	if p.IsSubscriptionBill {
		if billingGroupID, ok := resolveSubscriptionBillingGroupID(ctx, p); ok {
			if err := deps.billingCacheService.InvalidateSubscription(ctx, p.User.ID, billingGroupID); err != nil {
				return fmt.Errorf("invalidate subscription cache after legacy replay: %w", err)
			}
		}
		return nil
	}
	if p.Cost.ActualCost > 0 {
		if err := deps.billingCacheService.InvalidateUserBalance(ctx, p.User.ID); err != nil {
			return fmt.Errorf("invalidate balance cache after legacy replay: %w", err)
		}
	}
	return nil
}

func resolveUsageBillingRequestID(ctx context.Context, upstreamRequestID string) string {
	// Forced durable money-event IDs must win over client/local context IDs so
	// standalone web_search / async video cannot collapse under a reused client id.
	if requestID := strings.TrimSpace(upstreamRequestID); requestID != "" {
		if isForcedUsageBillingRequestID(requestID) {
			return requestID
		}
	}
	if ctx != nil {
		if clientRequestID, _ := ctx.Value(ctxkey.ClientRequestID).(string); strings.TrimSpace(clientRequestID) != "" {
			return "client:" + strings.TrimSpace(clientRequestID)
		}
		if requestID, _ := ctx.Value(ctxkey.RequestID).(string); strings.TrimSpace(requestID) != "" {
			return "local:" + strings.TrimSpace(requestID)
		}
	}
	if requestID := strings.TrimSpace(upstreamRequestID); requestID != "" {
		return requestID
	}
	return "generated:" + generateRequestID()
}

func isForcedUsageBillingRequestID(requestID string) bool {
	id := strings.TrimSpace(requestID)
	return strings.HasPrefix(id, "web_search:") ||
		strings.HasPrefix(id, "grok-video:") ||
		strings.HasPrefix(id, "grok_audio:") ||
		strings.HasPrefix(id, "grok_realtime:") ||
		strings.HasPrefix(id, GeminiCachedContentUsageRequestIDPrefix)
}

// StableGrokAudioBillingRequestID is the durable usage_logs / dedup key for one
// voice HTTP call (TTS/STT). Prefer an upstream request id when present.
func StableGrokAudioBillingRequestID(upstreamRequestID string) string {
	upstreamRequestID = strings.TrimSpace(upstreamRequestID)
	if strings.HasPrefix(upstreamRequestID, "grok_audio:") {
		return upstreamRequestID
	}
	if upstreamRequestID == "" {
		upstreamRequestID = generateRequestID()
	}
	return "grok_audio:" + upstreamRequestID
}

// StableGrokRealtimeBillingRequestID is the durable usage_logs / dedup key for
// one realtime WebSocket session.
func StableGrokRealtimeBillingRequestID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	if strings.HasPrefix(sessionID, "grok_realtime:") {
		return sessionID
	}
	if sessionID == "" {
		sessionID = generateRequestID()
	}
	return "grok_realtime:" + sessionID
}

func resolveUsageBillingPayloadFingerprint(ctx context.Context, requestPayloadHash string) string {
	if payloadHash := strings.TrimSpace(requestPayloadHash); payloadHash != "" {
		return payloadHash
	}
	if ctx != nil {
		if clientRequestID, _ := ctx.Value(ctxkey.ClientRequestID).(string); strings.TrimSpace(clientRequestID) != "" {
			return "client:" + strings.TrimSpace(clientRequestID)
		}
		if requestID, _ := ctx.Value(ctxkey.RequestID).(string); strings.TrimSpace(requestID) != "" {
			return "local:" + strings.TrimSpace(requestID)
		}
	}
	return ""
}

func buildUsageBillingCommand(requestID string, usageLog *UsageLog, p *postUsageBillingParams) *UsageBillingCommand {
	if p == nil || p.Cost == nil || p.APIKey == nil || p.User == nil || p.Account == nil {
		return nil
	}

	cmd := &UsageBillingCommand{
		RequestID:          requestID,
		APIKeyID:           p.APIKey.ID,
		UserID:             p.User.ID,
		AccountID:          p.Account.ID,
		AccountType:        p.Account.Type,
		RequestPayloadHash: strings.TrimSpace(p.RequestPayloadHash),
	}
	if usageLog != nil {
		cmd.UsageLog = usageLog
		cmd.Model = usageLog.Model
		cmd.BillingType = usageLog.BillingType
		cmd.InputTokens = usageLog.InputTokens
		cmd.OutputTokens = usageLog.OutputTokens
		cmd.CacheCreationTokens = usageLog.CacheCreationTokens
		cmd.CacheReadTokens = usageLog.CacheReadTokens
		cmd.ImageCount = usageLog.ImageCount
		if usageLog.ServiceTier != nil {
			cmd.ServiceTier = *usageLog.ServiceTier
		}
		if usageLog.ReasoningEffort != nil {
			cmd.ReasoningEffort = *usageLog.ReasoningEffort
		}
		if usageLog.SubscriptionID != nil {
			cmd.SubscriptionID = usageLog.SubscriptionID
		}
	}

	if p.SimpleModeKeyRateLimitOnly {
		if p.Cost.ActualCost > 0 && p.APIKey.HasRateLimits() {
			cmd.APIKeyRateLimitCost = p.Cost.ActualCost
		}
		cmd.Normalize()
		return cmd
	}

	// Record subscription / balance cost using ActualCost so the group (and any
	// user-specific) rate multiplier consumes subscription quota at the expected
	// speed. TotalCost remains the raw (pre-multiplier) value; downstream guards
	// on "> 0" still correctly skip free subscriptions (RateMultiplier == 0).
	if p.IsSubscriptionBill && p.Subscription != nil && p.Cost.TotalCost > 0 {
		cmd.SubscriptionID = &p.Subscription.ID
		cmd.SubscriptionCost = p.Cost.ActualCost
	} else if p.Cost.ActualCost > 0 {
		cmd.BalanceCost = p.Cost.ActualCost
	}

	if p.shouldDeductAPIKeyQuota() {
		cmd.APIKeyQuotaCost = p.Cost.ActualCost
	}
	if p.shouldUpdateRateLimits() {
		cmd.APIKeyRateLimitCost = p.Cost.ActualCost
	}
	if p.shouldUpdateAccountQuota() {
		cmd.AccountQuotaCost = p.accountQuotaTotalCost() * p.AccountRateMultiplier
		cmd.AccountQuotaHasDailyLimit = p.Account.GetQuotaDailyLimit() > 0
		cmd.AccountQuotaHasWeeklyLimit = p.Account.GetQuotaWeeklyLimit() > 0
	}

	cmd.Normalize()
	return cmd
}

func applyUsageBilling(ctx context.Context, requestID string, usageLog *UsageLog, p *postUsageBillingParams, deps *billingDeps, repo UsageBillingRepository) (bool, error) {
	if p == nil || deps == nil {
		return false, nil
	}
	if p.Cost != nil {
		if err := ValidateUsageBillingActualCost(p.Cost.ActualCost); err != nil {
			return false, err
		}
	}

	cmd := buildUsageBillingCommand(requestID, usageLog, p)
	if p.Cost == nil {
		return postUsageBilling(ctx, requestID, usageLog, p, deps)
	}
	// The fingerprint above is derived from the raw amount for replay compatibility.
	// Persisted wallet and usage-log amounts use the same NUMERIC(20,8) value.
	p.Cost.ActualCost = QuantizeUsageBillingAmount(p.Cost.ActualCost)
	if usageLog != nil {
		usageLog.ActualCost = p.Cost.ActualCost
	}
	if cmd != nil {
		p.DeductionKey = balanceNotifyDeductionKey(cmd.APIKeyID, cmd.RequestID)
	}
	if cmd == nil || cmd.RequestID == "" || repo == nil {
		if p.SimpleModeKeyRateLimitOnly {
			return false, ErrSimpleModeKeyRateLimitBillingUnavailable
		}
		// The legacy path is only a fallback for standard billing. Simple mode
		// must retain request-id deduplication and never bill other balances.
		return postUsageBilling(ctx, requestID, usageLog, p, deps)
	}

	if usageBillingPersistsUsage(repo) && cmd.UsageLog != nil {
		// Mark the actual durable Apply attempt, including an uncertain COMMIT
		// acknowledgement. A direct zero-cost placeholder must never race the
		// already committed snapshot. Legacy fallbacks above are not marked.
		usageLog.durablePersistenceAttempted = true
	}
	applyCtx, cancelApply := detachedBillingContext(ctx)
	result, err := repo.Apply(applyCtx, cmd)
	cancelApply()
	if err != nil {
		return false, err
	}

	if result != nil && usageLog != nil {
		usageLog.ThresholdExemptCost = clampUsageBillingThresholdExemptCost(result.ThresholdExemptCost, usageLog.ActualCost, p.IsSubscriptionBill)
	}
	if result == nil || !result.Applied {
		deps.deferredService.ScheduleLastUsedUpdate(p.Account.ID)
		return false, nil
	}

	// Apply 可能在按用户合并的结算通道中排队，结算后的缓存同步使用独立的超时。
	billingCtx, cancel := detachedBillingContext(ctx)
	defer cancel()

	if result.APIKeyQuotaExhausted {
		if invalidator, ok := p.APIKeyService.(apiKeyAuthCacheInvalidator); ok && p.APIKey != nil && p.APIKey.Key != "" {
			invalidator.InvalidateAuthCacheByKey(billingCtx, p.APIKey.Key)
		}
	}

	finalizePostUsageBilling(billingCtx, p, deps, result)
	return true, nil
}

// The lane combiner decorates Apply but keeps the underlying settlement's
// durable ownership of usage snapshots, including fallback single-row calls.
func usageBillingPersistsUsage(repo UsageBillingRepository) bool {
	if durable, ok := repo.(DurableUsageBillingRepository); ok {
		return durable.UsagePersistenceEnabled()
	}
	if lane, ok := repo.(*UsageBillingLaneCombiner); ok && lane != nil {
		return usageBillingPersistsUsage(lane.repo)
	}
	return false
}

func clampUsageBillingThresholdExemptCost(allocated, actualCost float64, subscription bool) float64 {
	if subscription || math.IsNaN(allocated) || math.IsInf(allocated, 0) {
		return 0
	}
	if actualCost <= 0 || math.IsNaN(actualCost) || math.IsInf(actualCost, 0) {
		return 0
	}
	allocated = QuantizeUsageBillingAmount(allocated)
	if allocated <= 0 {
		return 0
	}
	if allocated > actualCost {
		return quantizeUsageBillingAmountDown(actualCost)
	}
	return allocated
}

func finalizePostUsageBilling(ctx context.Context, p *postUsageBillingParams, deps *billingDeps, result *UsageBillingApplyResult) {
	if p == nil || p.Cost == nil || deps == nil {
		return
	}

	if p.SimpleModeKeyRateLimitOnly {
		// Simple-mode key windows are DB-authoritative during preflight. Clear
		// any Redis snapshot after the committed increment as a best-effort aid
		// when switching back to standard mode. Enforcement here never relies on
		// successful cache invalidation.
		if p.APIKey != nil && deps.billingCacheService != nil {
			if err := deps.billingCacheService.InvalidateAPIKeyRateLimit(ctx, p.APIKey.ID); err != nil {
				logger.LegacyPrintf("service.gateway", "Warning: invalidate simple-mode api key rate-limit cache failed for key %d: %v", p.APIKey.ID, err)
			}
		}
		deps.deferredService.ScheduleLastUsedUpdate(p.Account.ID)
		return
	}

	if p.IsSubscriptionBill {
		if p.Cost.ActualCost > 0 && p.User != nil && p.Subscription != nil {
			if billingGroupID, ok := resolveSubscriptionBillingGroupID(ctx, p); ok {
				deps.billingCacheService.QueueUpdateSubscriptionUsage(p.User.ID, billingGroupID, p.Cost.ActualCost)
			}
		}
	} else if p.Cost.ActualCost > 0 && p.User != nil {
		syncBalanceCacheAfterDeduction(ctx, p, deps, result)
	}

	if p.Cost.ActualCost > 0 && p.APIKey != nil && p.APIKey.HasRateLimits() && deps.billingCacheService != nil {
		deps.billingCacheService.QueueUpdateAPIKeyRateLimitUsage(p.APIKey.ID, p.Cost.ActualCost)
	}

	deps.deferredService.ScheduleLastUsedUpdate(p.Account.ID)

	// Redis is updated before returning so subsequent preflight checks observe the
	// charge. Without the batch flusher, persist inline with the usage task (in a
	// worker or its synchronous overflow caller), without spawning detached work.
	// Synchronous overflow remains backpressure, not a global DB concurrency cap.
	if !p.IsSubscriptionBill && p.Platform != "" && p.Cost.ActualCost > 0 && p.User != nil && deps.userPlatformQuotaRepo != nil && deps.billingCacheService != nil {
		if deps.billingCacheService.HasUserPlatformQuotaLimit(ctx, p.User.ID, p.Platform) {
			deps.billingCacheService.IncrementUserPlatformQuotaUsage(p.User.ID, p.Platform, p.Cost.ActualCost)
			if deps.cfg == nil || !deps.cfg.Database.UserPlatformQuotaFlusherEnabled {
				persistPostUsagePlatformQuota(ctx, deps.userPlatformQuotaRepo, p.User.ID, p.Platform, p.Cost.ActualCost)
			}
		}
	}

	if deps.balanceNotifyService != nil {
		deps.balanceNotifyService.submitUsageNotifications(p, deps, result)
	}
}

// A committed charge must still attempt quota persistence if the request/worker
// context expired. Bound that independent attempt, and keep failures observable;
// this path has no durable retry queue.
func persistPostUsagePlatformQuota(ctx context.Context, repo UserPlatformQuotaRepository, userID int64, platform string, cost float64) {
	base := context.Background()
	if ctx != nil {
		base = context.WithoutCancel(ctx)
	}
	dbCtx, cancel := context.WithTimeout(base, 5*time.Second)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			userPlatformQuotaDBIncrErrorTotal.Add(1)
			logger.LegacyPrintf("service.gateway", "ALERT: panic persisting user platform quota user=%d platform=%s: %v", userID, platform, r)
		}
	}()
	if err := repo.IncrementUsageWithReset(dbCtx, userID, platform, cost, time.Now().UTC()); err != nil {
		userPlatformQuotaDBIncrErrorTotal.Add(1)
		logger.LegacyPrintf("service.gateway", "ALERT: incr user platform quota DB failed user=%d platform=%s cost=%f: %v", userID, platform, cost, err)
	}
}

func resolveSubscriptionBillingGroupID(ctx context.Context, p *postUsageBillingParams) (int64, bool) {
	if p == nil || p.Subscription == nil {
		return 0, false
	}
	billingGroupID := p.Subscription.GroupID
	if resolution, systemCustom := SystemCustomGroupResolutionFromContext(ctx); systemCustom {
		if p.Subscription.GroupID != resolution.BillingGroupID ||
			(p.Subscription.Group != nil && p.Subscription.Group.ID != resolution.BillingGroupID) {
			return 0, false
		}
		billingGroupID = resolution.BillingGroupID
	}
	if billingGroupID <= 0 && p.APIKey != nil && p.APIKey.GroupID != nil {
		billingGroupID = *p.APIKey.GroupID
	}
	return billingGroupID, billingGroupID > 0
}

func syncBalanceCacheAfterDeduction(ctx context.Context, p *postUsageBillingParams, deps *billingDeps, result *UsageBillingApplyResult) {
	if p == nil || p.Cost == nil || p.User == nil || deps == nil || deps.billingCacheService == nil {
		return
	}
	if cache, versioned := deps.billingCacheService.cache.(VersionedBalanceCache); versioned && deps.billingCacheService.InflightReservationEnabled() {
		var err error
		if result != nil && result.NewBalance != nil {
			err = cache.ConstrainUserBalance(ctx, p.User.ID, *result.NewBalance)
		} else {
			err = deps.billingCacheService.InvalidateUserBalance(ctx, p.User.ID)
		}
		if err != nil {
			slog.Warn("synchronize committed wallet cache failed", "user_id", p.User.ID, "error", err)
			if invalidateErr := deps.billingCacheService.InvalidateUserBalance(ctx, p.User.ID); invalidateErr != nil {
				InflightReservationFromContext(ctx).retainUntilExpiry()
				slog.Warn("invalidate wallet cache after synchronization failure failed", "user_id", p.User.ID, "error", invalidateErr)
			}
		}
		return
	}
	if result != nil && result.NewBalance != nil && deps.billingCacheService.balanceBelowEligibilityThreshold(*result.NewBalance) {
		if err := deps.billingCacheService.InvalidateUserBalance(ctx, p.User.ID); err != nil {
			slog.Warn("invalidate balance cache after exhausted deduction failed",
				"user_id", p.User.ID,
				"new_balance", *result.NewBalance,
				"balance_overdrafted", result.BalanceOverdrafted,
				"error", err,
			)
		}
		return
	}
	if deps.billingCacheService.InflightReservationEnabled() {
		// 在途预留开启时同步扣减余额缓存：计费任务结束后才会释放预留，
		// 必须保证此时准入读取的缓存余额已反映本次扣费，否则释放与扣减之间
		// 仍存在「在途=0 且余额未扣」的窗口。本函数运行在计费 worker 中，不在请求热路径。
		err := deps.billingCacheService.DeductBalanceCache(ctx, p.User.ID, p.Cost.ActualCost)
		if err == nil {
			return
		}
		logger.LegacyPrintf("service.gateway", "Warning: sync deduct balance cache failed for user %d, falling back to queue: %v", p.User.ID, err)
	}
	deps.billingCacheService.QueueDeductBalance(p.User.ID, p.Cost.ActualCost)
}

// notifyBalanceLow sends balance low notification after deduction.
// When result.NewBalance is available (from DB transaction RETURNING), it is used directly
// to reconstruct oldBalance, avoiding stale Redis reads and concurrent-deduction races.
func notifyBalanceLow(ctx context.Context, p *postUsageBillingParams, deps *billingDeps, result *UsageBillingApplyResult) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic in notifyBalanceLow", "recover", r)
		}
	}()
	if p.IsSubscriptionBill || p.Cost.ActualCost <= 0 || p.User == nil || deps.balanceNotifyService == nil {
		slog.Debug("notifyBalanceLow: skipped",
			"is_subscription", p.IsSubscriptionBill,
			"actual_cost", p.Cost.ActualCost,
			"user_nil", p.User == nil,
			"service_nil", deps.balanceNotifyService == nil,
		)
		return
	}

	oldBalance, newBalance := resolveBalanceTransition(p, result)
	slog.Debug("notifyBalanceLow: calling CheckBalanceAfterDeduction",
		"user_id", p.User.ID,
		"old_balance", oldBalance,
		"new_balance", newBalance,
		"cost", p.Cost.ActualCost,
		"notify_enabled", p.User.BalanceNotifyEnabled,
		"threshold", p.User.BalanceNotifyThreshold,
		"result_has_new_balance", result != nil && result.NewBalance != nil,
	)
	deps.balanceNotifyService.checkBalanceTransitionWithKey(ctx, p.User, oldBalance, newBalance, p.DeductionKey)
}

// resolveBalanceTransition returns the balance before and after this deduction.
// With the DB transaction result, the new balance is the committed value and the
// old balance adds back the same 8-decimal quantized amount the transaction
// deducted (UsageBillingCommand.Normalize), in decimal, so old - new equals the
// real deduction. Re-deriving either side from the unquantized float cost can
// put a balance that actually crossed the threshold on the wrong side of it.
func resolveBalanceTransition(p *postUsageBillingParams, result *UsageBillingApplyResult) (oldBalance, newBalance float64) {
	if result != nil && result.NewBalance != nil {
		newBalance = *result.NewBalance
		deducted := decimal.NewFromFloat(QuantizeUsageBillingAmount(p.Cost.ActualCost))
		oldBalance, _ = decimal.NewFromFloat(newBalance).Add(deducted).Round(UsageBillingMonetaryScale).Float64()
		return oldBalance, newBalance
	}
	// Legacy fallback: snapshot balance from request context
	return p.User.Balance, p.User.Balance - p.Cost.ActualCost
}

// notifyAccountQuota sends account quota threshold notification after increment.
// When result.QuotaState is available (from DB transaction RETURNING), it is passed directly
// to avoid a separate DB read that may see stale or concurrently-modified data.
func notifyAccountQuota(ctx context.Context, p *postUsageBillingParams, deps *billingDeps, result *UsageBillingApplyResult) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic in notifyAccountQuota", "recover", r)
		}
	}()
	if p.accountQuotaTotalCost() <= 0 || p.Account == nil || !p.Account.SupportsAccountQuota() || !p.Account.HasAnyQuotaLimit() || deps.balanceNotifyService == nil {
		slog.Debug("notifyAccountQuota: skipped",
			"total_cost", p.accountQuotaTotalCost(),
			"account_nil", p.Account == nil,
			"supports_account_quota", p.Account != nil && p.Account.SupportsAccountQuota(),
			"has_quota_limit", p.Account != nil && p.Account.HasAnyQuotaLimit(),
			"service_nil", deps.balanceNotifyService == nil,
		)
		return
	}
	accountCost := p.accountQuotaTotalCost() * p.AccountRateMultiplier
	var quotaState *AccountQuotaState
	if result != nil {
		quotaState = result.QuotaState
		// 本应累加却无递增后状态（账号已删除，计数被跳过）：没有新用量，不做阈值判定。
		if quotaState == nil && p.shouldUpdateAccountQuota() {
			return
		}
	}
	slog.Debug("notifyAccountQuota: calling CheckAccountQuotaAfterIncrement",
		"account_id", p.Account.ID,
		"account_cost", accountCost,
		"has_quota_state", quotaState != nil,
	)
	deps.balanceNotifyService.CheckAccountQuotaAfterIncrement(ctx, p.Account, accountCost, quotaState)
}

func detachedBillingContext(ctx context.Context) (context.Context, context.CancelFunc) {
	base := context.Background()
	if ctx != nil {
		base = context.WithoutCancel(ctx)
	}
	return context.WithTimeout(base, postUsageBillingTimeout)
}

func detachStreamUpstreamContext(ctx context.Context, stream bool) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.Background(), func() {}
	}
	if !stream {
		// 非流式默认随客户端取消；入口显式开启后台等待时改为解绑，并用其专属上限。
		if drain := NonStreamDisconnectDrainFromContext(ctx); drain != nil {
			return pkghttputil.DetachUpstreamContext(ctx, drain.Timeout), func() {}
		}
		return ctx, func() {}
	}
	return ctx, func() {}
}

func detachUpstreamContext(ctx context.Context, drainTimeout ...time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.Background(), func() {}
	}
	if probe, _ := ctx.Value(modelProbeExecutionContextKey{}).(bool); probe {
		return ctx, func() {}
	}
	return pkghttputil.DetachUpstreamContext(ctx, drainTimeout...), func() {}
}

// billingDeps 扣费逻辑依赖的服务（由各 gateway service 提供）
type billingDeps struct {
	accountRepo           AccountRepository
	usageLogRepo          UsageLogRepository
	userRepo              UserRepository
	userSubRepo           UserSubscriptionRepository
	billingCacheService   *BillingCacheService
	deferredService       *DeferredService
	balanceNotifyService  *BalanceNotifyService
	userPlatformQuotaRepo UserPlatformQuotaRepository
	cfg                   *config.Config
}

func (s *GatewayService) billingDeps() *billingDeps {
	return &billingDeps{
		accountRepo:           s.accountRepo,
		usageLogRepo:          s.usageLogRepo,
		userRepo:              s.userRepo,
		userSubRepo:           s.userSubRepo,
		billingCacheService:   s.billingCacheService,
		deferredService:       s.deferredService,
		balanceNotifyService:  s.balanceNotifyService,
		userPlatformQuotaRepo: s.userPlatformQuotaRepo,
		cfg:                   s.cfg,
	}
}

func writeUsageLogBestEffort(ctx context.Context, repo UsageLogRepository, usageLog *UsageLog, logKey string) {
	if repo == nil || usageLog == nil {
		return
	}
	usageCtx, cancel := detachedBillingContext(ctx)
	defer cancel()

	if writer, ok := repo.(usageLogBestEffortWriter); ok {
		err := writer.CreateBestEffort(usageCtx, usageLog)
		if err == nil {
			err = writeResponseOutcome(usageCtx, repo, usageLog)
		}
		if err != nil {
			logger.LegacyPrintf(logKey, "Create usage log failed: %v", err)
			// 计费已在此前完成，日志必须落库：dropped（批处理队列超时）同样走同步兜底，
			// 否则会出现“已扣费但无 usage_log”的对账缺口（issue #3656）。
			// 重复写入由 usage_logs 的 ON CONFLICT (request_id, api_key_id) DO NOTHING 防护。
			// A batch can leave only a fraction of its budget without being
			// expired yet. Every fallback needs its own complete bounded window.
			fallbackCtx, fallbackCancel := detachedBillingContext(ctx)
			defer fallbackCancel()
			_, syncErr := repo.Create(fallbackCtx, usageLog)
			if syncErr == nil {
				syncErr = writeResponseOutcome(fallbackCtx, repo, usageLog)
			}
			if syncErr != nil {
				logger.LegacyPrintf(logKey, "Create usage log sync fallback failed: %v", syncErr)
			}
		}
		return
	}

	_, err := repo.Create(usageCtx, usageLog)
	if err == nil {
		err = writeResponseOutcome(usageCtx, repo, usageLog)
	}
	if err != nil {
		logger.LegacyPrintf(logKey, "Create usage log failed: %v", err)
	}
}

func writeResponseOutcome(ctx context.Context, repo UsageLogRepository, usageLog *UsageLog) error {
	if usageLog == nil || !usageLog.HasResponseMetadata() {
		return nil
	}
	writer, ok := repo.(usageResponseOutcomeWriter)
	if !ok {
		return nil
	}
	return writer.UpsertResponseOutcome(ctx, usageLog)
}

func writeUsageOutcomeBestEffort(ctx context.Context, repo UsageLogRepository, usageLog *UsageLog, logKey string) {
	if repo == nil || usageLog == nil || !usageLog.HasResponseMetadata() {
		return
	}
	usageCtx, cancel := detachedBillingContext(ctx)
	defer cancel()
	if err := writeResponseOutcome(usageCtx, repo, usageLog); err != nil {
		logger.LegacyPrintf(logKey, "Create usage response outcome failed: %v", err)
	}
}

// recordUsageOpts 内部选项，参数化普通计费与长上下文计费的差异点。
type recordUsageOpts struct {
	// 长上下文计费（仅 Gemini 路径需要）
	LongContextThreshold  int
	LongContextMultiplier float64
}

// RecordUsage 记录使用量并扣费（或更新订阅用量）
func (s *GatewayService) RecordUsage(ctx context.Context, input *RecordUsageInput) error {
	return s.recordUsageCore(ctx, input, &recordUsageOpts{})
}

// RecordUsageLongContextInput 记录使用量的输入参数（支持长上下文双倍计费）。
type RecordUsageLongContextInput struct {
	Result                *ForwardResult
	APIKey                *APIKey
	User                  *User
	Account               *Account
	Subscription          *UserSubscription
	PricingAt             time.Time
	InboundEndpoint       string
	UpstreamEndpoint      string
	UserAgent             string
	IPAddress             string
	SessionID             string
	RequestPayloadHash    string
	LongContextThreshold  int
	LongContextMultiplier float64
	ForceCacheBilling     bool
	CyberBlocked          bool
	APIKeyService         APIKeyQuotaUpdater
	QuotaPlatform         string

	ChannelUsageFields
}

// RecordUsageWithLongContext records Gemini usage with the legacy long-context rule.
func (s *GatewayService) RecordUsageWithLongContext(ctx context.Context, input *RecordUsageLongContextInput) error {
	return s.recordUsageCore(ctx, &recordUsageCoreInput{
		Result:             input.Result,
		APIKey:             input.APIKey,
		User:               input.User,
		Account:            input.Account,
		Subscription:       input.Subscription,
		PricingAt:          input.PricingAt,
		InboundEndpoint:    input.InboundEndpoint,
		UpstreamEndpoint:   input.UpstreamEndpoint,
		UserAgent:          input.UserAgent,
		IPAddress:          input.IPAddress,
		SessionID:          input.SessionID,
		RequestPayloadHash: input.RequestPayloadHash,
		ForceCacheBilling:  input.ForceCacheBilling,
		CyberBlocked:       input.CyberBlocked,
		APIKeyService:      input.APIKeyService,
		QuotaPlatform:      input.QuotaPlatform,
		ChannelUsageFields: input.ChannelUsageFields,
	}, &recordUsageOpts{
		LongContextThreshold:  input.LongContextThreshold,
		LongContextMultiplier: input.LongContextMultiplier,
	})
}

// recordUsageCoreInput 是 recordUsageCore 的公共输入字段，从两种输入结构体中提取。
type recordUsageCoreInput = RecordUsageInput

// responseModelBillingCostEpsilon 吸收两次成本计算之间的浮点末位误差，
// 避免同价模型因浮点误差被判成"更贵"而白白放弃采纳。
const responseModelBillingCostEpsilon = 1e-12

// responseModelBillingDeclaration 返回可用于计费的上游响应模型；返回空字符串表示
// 必须沿用基线计费模型。两条计费主干（Anthropic 系 / OpenAI 系）共用本准入判断。
//
// 渠道把 billing_model_source 设为 response_model，等于把"按哪个模型计价"的一部分
// 决定权交给上游，因此准入条件必须收紧：
//   - 只在渠道显式开启该模式时生效，其余模式一律不看响应模型；
//   - 一次请求内出现过互相冲突的模型声明时不采纳（无法确定上游究竟服务了哪个模型）；
//   - 图片 / 视频 / 网页搜索 / 语音 / 搜索附加费这类按次按量计费的请求不采纳：它们按张、
//     按秒、按次定价，与本模式的 token 定价准入检查不是同一套价格表，混用会让一个只验过
//     token 价的模型名去决定媒体单价。新增按次计费形态时必须同步扩这个入参。
//
// 调用方还必须额外满足两条：模型能被价格表确定性识别（见
// hasIdentifiedResponseModelPricing / hasIdentifiedOpenAIResponsePricing），以及通过
// responseModelBillingAdoptable 的成本准入。
func responseModelBillingDeclaration(source, responseModel string, conflict, mediaBilled bool) string {
	if source != BillingModelSourceResponse || conflict || mediaBilled {
		return ""
	}
	return strings.TrimSpace(responseModel)
}

// responseModelBillingAdoptable 判定按响应模型重算出的成本能否取代基线成本。
// 三条不变式，任一不满足都必须沿用基线（即开启本模式前的既有行为）：
//
//  1. 不得更贵——上游声明永远不能抬高用户费用；epsilon 吸收两次计算之间的浮点末位误差。
//  2. 不得把一笔本应计费的请求归零。价格表里存在把 token 价显式写成 0 的条目
//     （TokenPricingAbsent 只在 input/output 价**都缺失**时才为真，显式 0 算"有价"因而
//     能通过确定性识别那道门），放任归零等于让上游自报一个免费模型名就能白嫖。
//     基线本身就是 0 时不受影响，采纳与否都不改变金额。
//  3. 不得把计费从管理员显式配置的渠道定价切到全局价格表。渠道定价查表只做精确键与
//     前缀通配、**不剥日期后缀**，而全局价格表的确定性识别**会剥** 8 位日期后缀；上游
//     普遍自报带日期的模型 ID（如 claude-opus-4-5-20251101），若允许跨源比较，渠道加价
//     会被这类自报名字静默绕过。管理员若确实想让降级目标享受折扣，为它显式配一条渠道
//     定价即可——那是一次可审计的显式授权。
func responseModelBillingAdoptable(baseline, response *CostBreakdown, baselineChannelPriced, responseChannelPriced bool) bool {
	if baseline == nil || response == nil {
		return false
	}
	if response.TotalCost > baseline.TotalCost+responseModelBillingCostEpsilon {
		return false
	}
	if response.TotalCost <= 0 && baseline.TotalCost > 0 {
		return false
	}
	return !baselineChannelPriced || responseChannelPriced
}

// logResponseModelBillingApplied 记录一次实际生效的响应模型计费切换。
// 本模式下的少收由上游声明驱动，必须留下可审计痕迹；计费基准未变时不记录，避免刷屏。
func logResponseModelBillingApplied(component string, account *Account, requestID, baselineModel, responseModel string, baselineCost, responseCost *CostBreakdown) {
	baselineModel = strings.TrimSpace(baselineModel)
	responseModel = strings.TrimSpace(responseModel)
	if strings.EqualFold(baselineModel, responseModel) {
		return
	}
	attrs := []any{
		"component", component,
		"request_id", strings.TrimSpace(requestID),
		"baseline_model", baselineModel,
		"response_model", responseModel,
	}
	if baselineCost != nil && responseCost != nil {
		attrs = append(attrs, "baseline_cost", baselineCost.TotalCost, "billed_cost", responseCost.TotalCost)
	}
	if account != nil {
		attrs = append(attrs, "platform", account.Platform, "account_id", account.ID)
	}
	slog.Info("billing.response_model_applied", attrs...)
}

// usagePricingContext 把组合分组的定价作用域限定到本次请求实际服务的平台。后扣运行在
// worker 池的 background ctx 上，取不到请求期的目标平台；handler 已在请求 ctx 内把它算定
// 为 QuotaPlatform（账号池请求为选中账号的平台）。各平台渠道定价严格独立，不能按组合
// 分组的回退顺序取到其他平台的价格。
func usagePricingContext(ctx context.Context, apiKey *APIKey, quotaPlatform string) context.Context {
	if ctx == nil || apiKey == nil || apiKey.Group == nil || apiKey.Group.Platform != PlatformComposite {
		return ctx
	}
	if _, ok := ResolvedTargetPlatformFromContext(ctx); ok {
		return ctx
	}
	if platform := strings.TrimSpace(quotaPlatform); isConcreteRequestPlatform(platform) {
		return WithResolvedTargetPlatform(ctx, platform)
	}
	return ctx
}

// recordUsageCore is shared by normal and legacy-long-context usage recording.
func (s *GatewayService) recordUsageCore(ctx context.Context, input *recordUsageCoreInput, opts *recordUsageOpts) error {
	result := input.Result
	// A detached worker carries the original request snapshot. Prefer an
	// already stamped result (e.g. a separately priced WebSocket turn).
	if result != nil && result.InputTokenProtection == nil {
		result.InputTokenProtection = InputTokenProtectionFromContext(ctx)
	}
	if err := validateForwardContinuationResults(result); err != nil {
		return err
	}
	if NeedsUsageMeasurementReview(result) {
		return ErrUsageMeasurementIncomplete
	}
	apiKey := input.APIKey
	user := input.User
	account := input.Account
	subscription := input.Subscription
	// 配额平台在入口即回退到选中账号平台，保证渠道定价作用域与末尾配额扣减同源。
	quotaPlatform := input.QuotaPlatform
	if quotaPlatform == "" {
		quotaPlatform = PlatformFromAPIKey(apiKey)
		if quotaPlatform == PlatformComposite && account != nil {
			quotaPlatform = account.Platform
		}
	}
	ctx = usagePricingContext(ctx, apiKey, quotaPlatform)
	isSubscriptionBilling, systemCustomResolution, err := resolveRecordUsageBillingIdentity(ctx, apiKey, user, subscription)
	if err != nil {
		return err
	}
	if shouldSkipPureGeminiUsageFailure(result) {
		return nil
	}
	billingModel := s.recordUsageBillingModel(ctx, apiKey, account, result, input.ChannelUsageFields)
	protection := result.InputTokenProtection

	for _, round := range forwardBillingRounds(result) {
		ApplyForwardImageBillingResolution(round)
		logServiceTierBillingDowngrade("service.gateway", account, round.RequestID, ApplyForwardServiceTierBillingResolution(round))
	}
	if len(result.ContinuationResults) > 0 {
		refreshForwardContinuationUsage(result)
	}
	// On protected requests the provider's original cache classification also
	// owns the account quota and cost, even when the customer's key forces reads.
	providerResult := result
	if protection != nil {
		result = cloneForwardBillingResult(result)
	}
	cacheTTLOverridden := false
	for _, result := range forwardBillingRounds(result) {
		applyMissingInputTokenEstimate(ctx, result, account)

		// 强制缓存计费：将 input_tokens 转为 cache_read_input_tokens
		// 用于粘性会话切换时的特殊计费处理
		// Gemini 实测模式必须保留上游输入与缓存分类，换号不能伪造缓存命中。
		if input.ForceCacheBilling && !result.RequireMeasuredUsage && result.Usage.InputTokens > 0 {
			logger.LegacyPrintf("service.gateway", "force_cache_billing: %d input_tokens → cache_read_input_tokens (account=%d)",
				result.Usage.InputTokens, account.ID)
			result.Usage.CacheReadInputTokens += result.Usage.InputTokens
			result.Usage.InputTokens = 0
		}

		// Cache TTL Override: 确保计费时 token 分类与账号设置一致。
		// 账号级设置优先；全局 1h 请求注入开启时，默认把 usage 计费归回 5m。
		claudeMaxOutcome := applyClaudeMaxCacheBillingPolicyToUsage(&result.Usage, input.ParsedRequest, apiKey.Group, result.Model, account.ID)
		roundTTLOverridden := false
		if !claudeMaxOutcome.SkipTTLOverride {
			if overrideTarget, ok := s.resolveCacheTTLUsageOverrideTarget(ctx, account); ok {
				applyCacheTTLOverride(&result.Usage, overrideTarget)
				roundTTLOverridden = (result.Usage.CacheCreation5mTokens + result.Usage.CacheCreation1hTokens) > 0
			}
		}
		if !claudeMaxOutcome.SkipTTLOverride && !roundTTLOverridden && result.CacheCreationTTLTarget != "" {
			applyCacheTTLHintForAggregateCreation(&result.Usage, result.CacheCreationTTLTarget)
		}

		cacheTTLOverridden = cacheTTLOverridden || roundTTLOverridden
	}
	if len(result.ContinuationResults) > 0 {
		refreshForwardContinuationUsage(result)
	}

	multiplier, imageMultiplier, pricingAt := s.recordUsageMultipliers(ctx, apiKey, user, input.PricingAt)
	cacheStorageCost := s.cacheStorageCost(result, billingModel)

	// 确定 RequestedModel（渠道映射前的原始模型）
	requestedModel := result.Model
	if input.OriginalModel != "" {
		requestedModel = input.OriginalModel
	}
	requestedModel = requestedModelForUsage(ctx, requestedModel)

	// 计算费用。调度阶段已做前置价格准入；这里再次校验，防止异步计费或
	// 非标准调用路径把意外的价格缺失静默记录为 $0。
	billingResult := customerBillingForwardResultForAccount(result, account)
	cost, err := s.calculateRecordUsageCostWithResponseModel(ctx, input, billingResult, billingModel, multiplier, imageMultiplier, pricingAt, opts, true)
	if err != nil {
		return err
	}
	if err := ValidateUsageBillingActualCost(cost.ActualCost); err != nil {
		return err
	}
	originalCost := cost
	// Customer counting and delivery projections must not discount account
	// costs or account quota. Re-run with the original upstream usage.
	accountTotalCost := cost.TotalCost
	var accountQuotaTotalCost *float64
	if !sameForwardBillingUsage(billingResult, result) {
		rawCost, rawErr := s.calculateRecordUsageCostWithResponseModel(ctx, input, result, billingModel, multiplier, imageMultiplier, pricingAt, opts, false)
		if rawErr != nil {
			return rawErr
		}
		if err := ValidateUsageBillingActualCost(rawCost.TotalCost); err != nil {
			return err
		}
		accountTotalCost = rawCost.TotalCost
		accountQuotaTotalCost = &accountTotalCost
		// A lower token count can enter a more expensive volume-discount tier.
		// Keep the customer token projection, but cap the complete price breakdown
		// at the unchanged-usage baseline so the policy can never add a charge.
		if cost.TotalCost > rawCost.TotalCost || cost.ActualCost > rawCost.ActualCost {
			if err := ValidateUsageBillingActualCost(rawCost.ActualCost); err != nil {
				return err
			}
			cost = rawCost
		}
	}

	if protection != nil {
		price := func(round *ForwardResult) (*CostBreakdown, error) {
			return s.calculateRecordUsageCostWithResponseModel(ctx, input, round, billingModel, multiplier, imageMultiplier, pricingAt, opts, false)
		}
		projected, protectedCost, err := protectForwardBilling(billingResult, providerResult, protection, originalCost, price)
		if err != nil {
			return err
		}
		if projected == billingResult {
			// No customer input adjustment was applied.
			protection = nil
			providerResult = result
		} else {
			cost = lessExpensiveForwardCost(cost, protectedCost)
			accountQuotaTotalCost = &accountTotalCost
			billingResult = projected
		}
		if !sameForwardBillingUsage(providerResult, result) {
			providerCost, err := price(providerResult)
			if err != nil {
				return err
			}
			if err := ValidateUsageBillingActualCost(providerCost.TotalCost); err != nil {
				return err
			}
			accountTotalCost = providerCost.TotalCost
			accountQuotaTotalCost = &accountTotalCost
		}
	}

	// 判断计费方式：订阅模式 vs 余额模式。系统自定义月卡的 API key
	// 已克隆成来源分组，因此必须使用上面的双重身份判定，不能再看来源分组类型。
	billingType := BillingTypeBalance
	if isSubscriptionBilling {
		billingType = BillingTypeSubscription
	}

	// 创建使用日志
	accountRateMultiplier := account.BillingRateMultiplier()
	usageLog := s.buildRecordUsageLog(ctx, input, providerResult, apiKey, user, account, subscription,
		requestedModel, multiplier, imageMultiplier, accountRateMultiplier, billingType, cacheTTLOverridden, cost, billingResult, protection)
	if systemCustomResolution != nil {
		usageLog.GroupID = optionalInt64Ptr(systemCustomResolution.BillingGroupID)
		usageLog.SourceGroupID = optionalInt64Ptr(systemCustomResolution.SourceGroupID)
	}

	// 计算账号统计定价费用（使用最终上游模型匹配自定义规则）。纯存储费不是一次模型请求，
	// 账号统计成本回落 total_cost（官方存储价）。
	if apiKey.GroupID != nil && len(result.ContinuationResults) > 0 {
		if err := s.applyForwardContinuationAccountStatsCost(ctx, usageLog, input, providerResult, billingModel, multiplier, imageMultiplier, pricingAt, opts); err != nil {
			return err
		}
	} else if apiKey.GroupID != nil && !isCacheStorageOnlyResult(result) {
		applyAccountStatsCost(ctx, usageLog, s.channelService, s.billingService,
			account.ID, *apiKey.GroupID, result.UpstreamModel, result.Model,
			// Anthropic's input_tokens excludes cache_read and cache_creation (billed separately);
			// OpenAI gateway uses actualInputTokens which also excludes cache_read for the same reason.
			providerResult.Usage.billingUsageTokens(),
			accountTotalCost-cacheStorageCost, pricingAt,
			accountStatsLongContextPricingEnabled(nil), result.upstreamPriceFactor(),
		)
		addCacheStorageToAccountStatsCost(usageLog, cacheStorageCost)
	}
	if accountQuotaTotalCost != nil && usageLog.AccountStatsCost == nil {
		// Nil normally falls back to customer total_cost in account reports. A
		// discount needs an explicit raw baseline even without channel pricing.
		usageLog.AccountStatsCost = &accountTotalCost
	}

	simpleModeKeyRateLimitOnly := simpleModeKeyRateLimitBillingEnabled(s.cfg, apiKey)
	if s.cfg != nil && s.cfg.RunMode == config.RunModeSimple && !simpleModeKeyRateLimitOnly {
		writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.gateway")
		logger.LegacyPrintf("service.gateway", "[SIMPLE MODE] Usage recorded (not billed): user=%d, tokens=%d", usageLog.UserID, usageLog.TotalTokens())
		s.deferredService.ScheduleLastUsedUpdate(account.ID)
		return nil
	}

	requestID := usageLog.RequestID
	_, billingErr := applyUsageBilling(ctx, requestID, usageLog, &postUsageBillingParams{
		Cost:                       cost,
		AccountQuotaTotalCost:      accountQuotaTotalCost,
		User:                       user,
		APIKey:                     apiKey,
		Account:                    account,
		Subscription:               subscription,
		RequestPayloadHash:         resolveUsageBillingPayloadFingerprint(ctx, input.RequestPayloadHash),
		IsSubscriptionBill:         isSubscriptionBilling && !simpleModeKeyRateLimitOnly,
		AccountRateMultiplier:      accountRateMultiplier,
		APIKeyService:              input.APIKeyService,
		Platform:                   quotaPlatform,
		SimpleModeKeyRateLimitOnly: simpleModeKeyRateLimitOnly,
	}, s.billingDeps(), s.usageBillingRepo)

	if usageLog.durablePersistenceAttempted {
		// Committed snapshots are the sole source of usage detail. Recovery is
		// durable across timeouts/restarts and never repeats settlement.
		return billingErr
	}
	if billingErr != nil {
		if s.usageBillingRepo != nil {
			usageLog.ActualCost = 0
			writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.gateway")
		}
		return billingErr
	}
	if s.usageBillingRepo == nil {
		writeUsageOutcomeBestEffort(ctx, s.usageLogRepo, usageLog, "service.gateway")
		return nil
	}
	writeUsageLogBestEffort(ctx, s.usageLogRepo, usageLog, "service.gateway")

	return nil
}

// recordUsageMultipliers 返回 token / 图片售价倍率（用户专属 > 分组默认 > 系统默认，token 倍率叠加高峰因子）
// 与计价时刻；pricingAt 为零值时取当前时刻。
func (s *GatewayService) recordUsageMultipliers(ctx context.Context, apiKey *APIKey, user *User, pricingAt time.Time) (float64, float64, time.Time) {
	multiplier := 1.0
	if s.cfg != nil {
		multiplier = s.cfg.Default.RateMultiplier
	}
	if apiKey.GroupID != nil && apiKey.Group != nil {
		multiplier = apiKey.Group.RateMultiplier
		if user != nil {
			multiplier = s.ResolveUserGroupRateMultiplier(ctx, user.ID, *apiKey.GroupID, multiplier)
		}
	}
	// 高峰因子按请求时刻现算，不并入 getUserGroupRateMultiplier，以免污染 user:group 倍率缓存。
	if pricingAt.IsZero() {
		pricingAt = timezone.Now()
	}
	multiplier, imageMultiplier := computePeakAwareMultipliers(apiKey, multiplier, pricingAt)
	return multiplier, imageMultiplier, pricingAt
}

// recordUsageBillingModel 按计费模型来源、composite 规则与无价兜底确定计费模型。
// account 用于识别托管模型上游（CN 供应商 / OpenCode Go / Ollama Cloud，见
// accountServesHostedModels）：其请求名只是入站别名，计费须按实际转发的模型。
func (s *GatewayService) recordUsageBillingModel(ctx context.Context, apiKey *APIKey, account *Account, result *ForwardResult, fields ChannelUsageFields) string {
	isCompositeGroup := apiKey != nil && apiKey.Group != nil && apiKey.Group.Platform == PlatformComposite
	concreteBillingModel := forwardResultBillingModel(result.Model, result.UpstreamModel)
	hostedModels := accountServesHostedModels(account)
	if hostedModels {
		// 托管模型上游（composite 跨族池经 generic 链转发的 CN / Ollama Cloud 账号）
		// 按实际转发的模型计费，与 OpenAI 链 result.BillingModel 同口径。
		concreteBillingModel = forwardResultBillingModel(result.UpstreamModel, result.Model)
	} else if isCompositeGroup && strings.TrimSpace(result.UpstreamModel) != "" &&
		!strings.EqualFold(strings.TrimSpace(result.Model), strings.TrimSpace(result.UpstreamModel)) &&
		(s.billingService == nil || !s.billingService.HasIdentifiedPositiveTokenPricing(result.Model)) {
		// composite 账号池/账号映射不改写请求体 model：result.Model 仍是未识别公开别名
		//（如 haiku-pro）或 $0 占位条目（如 gemini-flash-experimental）时，实际转发模型
		// 在 UpstreamModel；真实已识别标准模型（如 claude-sonnet-4-5）保持按请求模型计费。
		concreteBillingModel = strings.TrimSpace(result.UpstreamModel)
	}
	billingModel := concreteBillingModel
	if isCompositeGroup && fields.BillingModelSource == "" {
		if source := customGroupSourceModelFromContext(ctx); source != "" {
			billingModel = source
		}
	}
	if fields.BillingModelSource == BillingModelSourceChannelMapped && fields.ChannelMappedModel != "" &&
		(!hostedModels || fields.ChannelMappedModel != fields.OriginalModel) {
		billingModel = billingModelFromMappedUsageField(ctx, fields.ChannelMappedModel)
	}
	requestedBillingModel := billingModelFromOriginalUsageField(ctx, fields.OriginalModel)
	if fields.BillingModelSource == BillingModelSourceRequested && requestedBillingModel != "" {
		billingModel = requestedBillingModel
	}
	// composite 分组的公开别名（如 all/claude）会经 OriginalModel/ChannelMappedModel
	// 进入上面的来源覆盖：任意别名查无价会静默落 $0，含家族词的别名则被价格表的
	// 家族模糊匹配错计（如 Opus 流量按 Sonnet 兜底价）。除非管理员为别名显式配置了
	// 渠道定价（OpenRouter 式自定价），composite 请求一律按实际转发的具体模型计费。
	if isCompositeGroup {
		billingModel = s.compositeBillableModel(ctx, apiKey, billingModel, concreteBillingModel)
	}
	billingModel = groupAliasBillingModel(apiKey.Group, billingModel, func(alias string) bool {
		return s.resolver.hasConfiguredModelPricing(ctx, PricingInput{Model: alias, GroupID: apiKey.GroupID, Group: apiKey.Group})
	})
	// 通用兜底（与 OpenAI 路径的 usageBillingModelCandidates 语义对齐）：
	// 选定模型查不到任何价格时回退到实际转发的具体模型。已定价流量不受影响。
	billingModel = s.billableModelWithFallback(ctx, apiKey, billingModel, result.UpstreamModel, result.Model)
	if hostedModels {
		// 与 OpenAI 链 filterCNProviderBillingModelCandidates 一致：claude-* 名不会被
		// 托管上游真正服务，未显式配置分组/渠道单价（含带单价的 "*" 卡，排除纯倍率卡）时
		// 不得落入全局 Claude 价卡；候选全部落空则走零成本告警。
		billingModel = firstUsageBillingModel(dropUnpricedClaudeBillingCandidates(
			usageBillingModelCandidates(billingModel, concreteBillingModel),
			func(model string) bool {
				return hasExplicitChannelOrGroupRate(s.resolveChannelPricing(ctx, model, apiKey))
			},
		))
	}
	return billingModel
}

// cacheStoragePrice 返回计费模型的显式缓存存储单价；计费模型未配置时依次回退到实际转发模型与请求模型。
func (s *GatewayService) cacheStoragePrice(result *ForwardResult, billingModel string) float64 {
	if s.billingService == nil {
		return 0
	}
	for _, model := range []string{billingModel, result.UpstreamModel, result.Model} {
		if strings.TrimSpace(model) == "" {
			continue
		}
		if price := s.billingService.CacheStoragePricePerTokenHour(model); price > 0 {
			return price
		}
	}
	return 0
}

// cacheStorageCost 返回 result 的显式缓存存储费（USD，倍率前）。
func (s *GatewayService) cacheStorageCost(result *ForwardResult, billingModel string) float64 {
	if result.CacheStorageTokenHours <= 0 {
		return 0
	}
	return result.CacheStorageTokenHours * s.cacheStoragePrice(result, billingModel)
}

// isCacheStorageOnlyResult 判断 result 是否只有显式缓存存储费（延长有效期）：不含 token 用量，不算一次模型请求。
func isCacheStorageOnlyResult(result *ForwardResult) bool {
	u := result.Usage
	return result.CacheStorageTokenHours > 0 && u.InputTokens == 0 && u.OutputTokens == 0 &&
		u.CacheCreationInputTokens == 0 && u.CacheReadInputTokens == 0 && u.ImageOutputTokens == 0 &&
		result.ImageCount == 0 && result.AudioUsage == nil && result.SearchCount == 0
}

// CacheStoragePriced 判断 RecordUsage 对 input.Result 采用的计费模型（含回退候选）是否配置了显式缓存存储单价。
func (s *GatewayService) CacheStoragePriced(ctx context.Context, input *RecordUsageInput) bool {
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Account, input.Result, input.ChannelUsageFields)
	return s.cacheStoragePrice(input.Result, billingModel) > 0
}

// QuoteUsageCost 按与 RecordUsage 相同的倍率、计费模型与定价计算 input.Result 的应付金额（倍率后 USD），不记录也不扣费。
func (s *GatewayService) QuoteUsageCost(ctx context.Context, input *RecordUsageInput) float64 {
	user := input.User
	if user == nil {
		user = input.APIKey.User
	}
	multiplier, imageMultiplier, pricingAt := s.recordUsageMultipliers(ctx, input.APIKey, user, input.PricingAt)
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Account, input.Result, input.ChannelUsageFields)
	result := input.Result
	protection := result.InputTokenProtection
	if protection == nil {
		protection = InputTokenProtectionFromContext(ctx)
	}
	price := func(round *ForwardResult) (*CostBreakdown, error) {
		return s.calculateRecordUsageCost(ctx, round, input.APIKey, billingModel, multiplier, imageMultiplier, pricingAt), nil
	}
	cost, _ := price(result)
	if cost == nil {
		return 0
	}
	if protection != nil {
		if validateForwardContinuationResults(result) != nil {
			return 0
		}
		_, projected, err := protectForwardBilling(result, result, protection, cost, price)
		if err != nil {
			return 0
		}
		return projected.ActualCost
	}
	return cost.ActualCost
}

// addCacheStorageToAccountStatsCost 把显式缓存存储费按官方价叠加到账号统计成本。
// 账号统计定价只覆盖 token 部分；统计成本为空时成本统计回落 total_cost，其中已含存储费。
func addCacheStorageToAccountStatsCost(usageLog *UsageLog, storageCost float64) {
	if usageLog == nil || usageLog.AccountStatsCost == nil || storageCost <= 0 {
		return
	}
	cost := *usageLog.AccountStatsCost + storageCost
	usageLog.AccountStatsCost = &cost
}

// calculateRecordUsageCostWithResponseModel uses one model-selection rule for
// both customer pricing and the original-usage account baseline. Only the
// customer calculation emits the applied-pricing diagnostic.
func (s *GatewayService) calculateRecordUsageCostWithResponseModel(
	ctx context.Context, input *recordUsageCoreInput, result *ForwardResult, billingModel string,
	multiplier, imageMultiplier float64, pricingAt time.Time, opts *recordUsageOpts, logApplied bool,
) (*CostBreakdown, error) {
	if err := validateForwardContinuationResults(result); err != nil {
		return nil, err
	}
	if len(result.ContinuationResults) > 0 {
		total := &CostBreakdown{}
		for _, round := range result.ContinuationResults {
			cost, err := s.calculateRecordUsageCostWithResponseModel(ctx, input, round, billingModel, multiplier, imageMultiplier, pricingAt, opts, logApplied)
			if err != nil {
				return nil, err
			}
			addContinuationCost(total, cost)
		}
		return total, nil
	}
	apiKey := input.APIKey
	cost, err := s.calculateRecordUsageCostChecked(ctx, result, apiKey, billingModel, multiplier, imageMultiplier, pricingAt, opts)
	if err != nil {
		return nil, err
	}
	if responseModel := responseModelBillingDeclaration(
		input.BillingModelSource, result.UpstreamResponseModel, result.UpstreamResponseModelConflict,
		result.ImageCount > 0 || result.AudioUsage != nil || result.SearchCount > 0 || result.CacheStorageTokenHours > 0,
	); responseModel != "" && !strings.EqualFold(responseModel, strings.TrimSpace(billingModel)) {
		if identified, responseChannelPriced := s.hasIdentifiedResponseModelPricing(ctx, responseModel, apiKey); identified &&
			(!accountServesHostedModels(input.Account) || !strings.Contains(strings.ToLower(responseModel), "claude") || responseChannelPriced) {
			responseCost := s.calculateRecordUsageCost(ctx, result, apiKey, responseModel, multiplier, imageMultiplier, pricingAt, opts)
			baselineChannelPriced := s.resolveChannelPricing(ctx, billingModel, apiKey) != nil
			if responseModelBillingAdoptable(cost, responseCost, baselineChannelPriced, responseChannelPriced) {
				if logApplied {
					logResponseModelBillingApplied("service.gateway", input.Account, result.RequestID, billingModel, responseModel, cost, responseCost)
				}
				cost = responseCost
			}
		}
	}
	return cost, nil
}

// upstreamPriceFactorApplies 判断上游端点价格倍数是否作用于本次 token 费用：只作用于默认模型价（LiteLLM/fallback）。
// 管理员配置的分组价、渠道价视为最终价，不再叠加倍数，与账号统计成本只在默认价档位加价的口径一致。
func (s *GatewayService) upstreamPriceFactorApplies(ctx context.Context, result *ForwardResult, apiKey *APIKey, billingModel string) bool {
	if result.upstreamPriceFactor() == 1 {
		return false
	}
	return s.resolveChannelPricing(ctx, billingModel, apiKey) == nil
}

// applyUpstreamPriceFactor 把上游端点价格倍数作用于按 token 计费的费用，按次等其他计费模式不受影响。
func applyUpstreamPriceFactor(cost *CostBreakdown, result *ForwardResult) {
	if cost == nil || (cost.BillingMode != "" && cost.BillingMode != string(BillingModeToken)) {
		return
	}
	applyCostBreakdownMultiplier(cost, result.upstreamPriceFactor())
}

// calculateRecordUsageCost 根据请求类型计算费用。
func (s *GatewayService) calculateRecordUsageCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	imageMultiplier float64,
	pricingAt time.Time,
	opts ...*recordUsageOpts,
) *CostBreakdown {
	if len(result.ContinuationResults) > 0 {
		if validateForwardContinuationResults(result) != nil {
			return &CostBreakdown{}
		}
		total := &CostBreakdown{}
		for _, round := range result.ContinuationResults {
			addContinuationCost(total, s.calculateRecordUsageCost(ctx, round, apiKey, billingModel, multiplier, imageMultiplier, pricingAt, opts...))
		}
		return total
	}
	var recordOpts *recordUsageOpts
	if len(opts) > 0 {
		recordOpts = opts[0]
	}
	// 图片生成：渠道定价为 token 计费时走 token 路径，否则走图片计费。
	// 分组按张计费开关只对专用图片端点生效，混合请求仍按 token 计费。
	if result.ImageCount > 0 {
		if !imageCountBillingApplies(apiKey, result.ImageEndpoint) {
			if resolved := s.resolveChannelPricing(ctx, billingModel, apiKey); resolved != nil && resolved.Mode == BillingModeToken {
				// Explicit group/channel pricing is final; do not apply the upstream factor.
				cost := s.calculateTokenCost(ctx, result, apiKey, billingModel, multiplier, pricingAt, recordOpts)
				applyIndependentImageTokenRate(apiKey, cost, multiplier, imageMultiplier)
				return cost
			}
		}
		return s.calculateImageCost(ctx, result, apiKey, billingModel, imageMultiplier)
	}

	// Voice audio (TTS / STT / realtime) when present on the forward result.
	if result.AudioUsage != nil {
		if resolved := s.resolveChannelPricing(ctx, billingModel, apiKey); resolved != nil &&
			resolved.Mode == BillingModePerRequest {
			gid := apiKey.Group.ID
			cost, err := s.billingService.CalculateCostUnified(CostInput{
				Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
				UsageUnits: result.AudioUsage.DurationOrUnits, SizeTier: result.AudioUsage.Mode,
				RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
				ReasoningEffort: optionalStringValue(result.ReasoningEffort),
			})
			if err == nil {
				return cost
			}
		}
		cfg := groupAudioPriceConfigFromAPIKey(apiKey)
		return s.billingService.CalculateAudioCost(result.AudioUsage.Mode, result.AudioUsage.DurationOrUnits, cfg, multiplier)
	}

	// Token 计费；SearchCount 为叠加 surcharge（不替代 token）。
	// 纯存储费不是一次模型请求，不计 token / 按次费用。
	var tokenCost *CostBreakdown
	if isCacheStorageOnlyResult(result) {
		tokenCost = &CostBreakdown{}
	} else {
		tokenCost = s.calculateTokenCost(ctx, result, apiKey, billingModel, multiplier, pricingAt, recordOpts)
		if s.upstreamPriceFactorApplies(ctx, result, apiKey, billingModel) {
			applyUpstreamPriceFactor(tokenCost, result)
		}
	}
	searchCount := result.SearchCount
	var price *float64
	if searchCount > 0 {
		price = groupSearchPricePer1kFromAPIKey(apiKey)
	} else if result.geminiGroundingQueryCount > 0 {
		price = configuredGeminiGroundingPrice(apiKey)
		if price != nil {
			searchCount = result.geminiGroundingQueryCount
		}
	}
	if searchCount > 0 {
		if price != nil && *price == 0 {
			logger.LegacyPrintf("service.gateway", "[Billing] search_price_per_1k explicit 0; search free group_model=%s count=%d", billingModel, searchCount)
		}
		searchCost := s.billingService.CalculateSearchCost(searchCount, price, multiplier)
		if searchCost != nil && (searchCost.TotalCost > 0 || searchCost.ActualCost > 0) {
			if tokenCost == nil {
				return searchCost
			}
			tokenCost.TotalCost += searchCost.TotalCost
			tokenCost.ActualCost += searchCost.ActualCost
		}
	}
	// 显式缓存存储费同为叠加 surcharge，与 token 费用使用同一计费模型与倍率。
	if storageCost := s.cacheStorageCost(result, billingModel); storageCost > 0 {
		if tokenCost == nil {
			tokenCost = &CostBreakdown{}
		}
		tokenCost.TotalCost += storageCost
		tokenCost.ActualCost += storageCost * multiplier
	}
	return tokenCost
}

func (s *GatewayService) calculateRecordUsageCostChecked(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	imageMultiplier float64,
	pricingAt time.Time,
	opts *recordUsageOpts,
) (*CostBreakdown, error) {
	if result == nil {
		return nil, fmt.Errorf("calculate usage cost: nil forward result")
	}
	if err := validateForwardContinuationResults(result); err != nil {
		return nil, err
	}
	if result.Usage == (ClaudeUsage{}) && continuationRoundFailedWithoutOutput(result.Outcome, result.DeliveredOutputTokens) {
		return &CostBreakdown{}, nil
	}
	if result.ImageCount <= 0 || !apiKeyHasConfiguredImagePrice(apiKey, NormalizeImageBillingTierOrDefault(result.ImageSize)) {
		var groupID *int64
		if apiKey != nil {
			groupID = apiKey.GroupID
		}
		group := pricingAdmissionGroupFromContext(ctx, groupID)
		if group == nil && apiKey != nil && apiKey.Group != nil && groupID != nil && apiKey.Group.ID == *groupID {
			group = apiKey.Group
		}
		if err := ensureModelPricingAvailableWithServices(ctx, s.resolver, s.billingService, groupID, group, billingModel, result.UpstreamModel, result.Model); err != nil {
			return nil, err
		}
	}
	return s.calculateRecordUsageCost(ctx, result, apiKey, billingModel, multiplier, imageMultiplier, pricingAt, opts), nil
}

// channelModelPricingHasExplicitRate 判断渠道/分组定价卡片是否显式配置了单价（而非仅配置倍率）。
func channelModelPricingHasExplicitRate(chPricing *ChannelModelPricing) bool {
	if chPricing == nil {
		return false
	}
	if channelModelPricingHasTopLevelTokenRate(chPricing) || chPricing.PerRequestPrice != nil {
		return true
	}
	for i := range chPricing.Intervals {
		if intervalHasConcreteTokenRate(&chPricing.Intervals[i]) || chPricing.Intervals[i].PerRequestPrice != nil {
			return true
		}
	}
	return false
}

// hasExplicitChannelOrGroupRate 判断解析到的定价是否来自显式填写了单价（含按次价与区间单价、
// 排除纯倍率卡）的分组或渠道定价卡。用于托管模型上游对 claude-* 的门禁：只要分组/渠道显式给了
// 单价（包括带单价的 "*" 统一计价卡），计费就走该卡而不会落入全局 Claude 目录价。
func hasExplicitChannelOrGroupRate(resolved *ResolvedPricing) bool {
	if resolved == nil || (resolved.Source != PricingSourceGroup && resolved.Source != PricingSourceChannel) {
		return false
	}
	return channelModelPricingHasExplicitRate(resolved.channelPricing)
}

// compositeAliasHasExplicitChannelPrice 判断公开别名是否具备针对该模型显式配置的渠道/分组定价
// （排除裸 "*" 全局通配卡片与无单价的纯倍率卡片，避免 "*" 卡片把别名误留作计费模型）。
// 与 lookupChannelPricingNormalized 对齐：同时支持字面名、Codex 归一化名与剥 ":tag" 名。
func compositeAliasHasExplicitChannelPrice(resolved *ResolvedPricing, model string) bool {
	if !hasExplicitChannelOrGroupRate(resolved) {
		return false
	}
	chPricing := resolved.channelPricing
	targets := make([]string, 0, 3)
	appendTarget := func(name string) {
		normalized := normalizeChannelPricingModelName(name)
		if normalized == "" {
			return
		}
		for _, existing := range targets {
			if existing == normalized {
				return
			}
		}
		targets = append(targets, normalized)
	}
	appendTarget(model)
	if codexNorm := normalizeKnownOpenAICodexModel(model); codexNorm != "" {
		appendTarget(codexNorm)
	}
	if stripped, ok := normalizePricingModelNameForLookup(model); ok {
		appendTarget(stripped)
	}
	for _, pattern := range chPricing.Models {
		p := normalizeChannelPricingModelName(pattern)
		if p == "" || p == "*" {
			continue
		}
		for _, target := range targets {
			if p == target {
				return true
			}
			if strings.HasSuffix(p, "*") && strings.HasPrefix(target, strings.TrimSuffix(p, "*")) {
				return true
			}
		}
	}
	return false
}

// compositeBillableModel 决定 composite 分组请求的计费模型：来源覆盖把计费模型
// 换成公开别名等非具体模型时，只有管理员为该名字显式配置了渠道定价才按其计费
// （OpenRouter 式自定价），否则回退到实际转发的具体模型，避免别名落入价格表的
// 家族模糊匹配（错价）或查无价（$0）。未发生来源覆盖时原样返回。
func (s *GatewayService) compositeBillableModel(ctx context.Context, apiKey *APIKey, billingModel, concreteBillingModel string) string {
	if concreteBillingModel == "" || billingModel == concreteBillingModel {
		return billingModel
	}
	if compositeAliasHasExplicitChannelPrice(s.resolveChannelPricing(ctx, billingModel, apiKey), billingModel) {
		return billingModel
	}
	logger.LegacyPrintf("service.gateway", "[Billing] composite billing model %q has no explicit channel pricing, billing by concrete model %q", billingModel, concreteBillingModel)
	return concreteBillingModel
}

// billableModelWithFallback 在选定计费模型（可能是 composite 公开别名或未定价的映射名）
// 查不到任何价格（渠道价与全局价均无）时，按序回退到实际转发的具体模型，避免静默 $0 计费。
// 所有候选都无价时保持原值，走既有的 warn + 零成本路径。
func (s *GatewayService) billableModelWithFallback(ctx context.Context, apiKey *APIKey, billingModel string, fallbacks ...string) string {
	if s.hasResolvableTokenPricing(ctx, billingModel, apiKey) {
		return billingModel
	}
	for _, fallback := range fallbacks {
		fallback = strings.TrimSpace(fallback)
		if fallback == "" || fallback == billingModel {
			continue
		}
		if s.hasResolvableTokenPricing(ctx, fallback, apiKey) {
			logger.LegacyPrintf("service.gateway", "[Billing] billing model %q has no pricing, falling back to concrete model %q", billingModel, fallback)
			return fallback
		}
	}
	return billingModel
}

// hasResolvableTokenPricing 判断模型是否能在渠道定价或全局价格表中解析出 token 价格。
func (s *GatewayService) hasResolvableTokenPricing(ctx context.Context, model string, apiKey *APIKey) bool {
	if strings.TrimSpace(model) == "" {
		return false
	}
	if s.resolveChannelPricing(ctx, model, apiKey) != nil {
		return true
	}
	if s.billingService == nil {
		return false
	}
	_, err := s.billingService.GetModelPricing(model)
	return err == nil
}

// hasIdentifiedResponseModelPricing 判断上游自报的响应模型是否可以作为计费基准，
// 并回传它是否解析到了渠道级定价（供 responseModelBillingAdoptable 的跨定价源守卫使用，
// 避免为此再解析一次）。
// 与 hasResolvableTokenPricing 的区别是刻意更严：只接受管理员为该模型显式配置的
// 渠道定价，或价格表中能被确定性识别的条目；不接受按子串猜出来的系列兜底价。
// 详见 responseModelBillingDeclaration 的说明。
func (s *GatewayService) hasIdentifiedResponseModelPricing(ctx context.Context, model string, apiKey *APIKey) (identified bool, channelPriced bool) {
	if strings.TrimSpace(model) == "" {
		return false, false
	}
	if s.resolveChannelPricing(ctx, model, apiKey) != nil {
		return true, true
	}
	return s.billingService.HasIdentifiedTokenPricing(model), false
}

// resolveChannelPricing 检查指定模型是否存在渠道级别定价。
// 返回非 nil 的 ResolvedPricing 表示有渠道定价，nil 表示走默认定价路径。
func (s *GatewayService) resolveChannelPricing(ctx context.Context, billingModel string, apiKey *APIKey) *ResolvedPricing {
	if s.resolver == nil || apiKey.Group == nil {
		return nil
	}
	gid := apiKey.Group.ID
	resolved := s.resolver.Resolve(ctx, PricingInput{Model: billingModel, GroupID: &gid, Group: apiKey.Group})
	if resolved.Source == PricingSourceGroup || resolved.Source == PricingSourceChannel {
		return resolved
	}
	return nil
}

// calculateImageCost 计算图片生成费用：渠道级别定价优先，否则走按次计费。
func (s *GatewayService) calculateImageCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
) *CostBreakdown {
	sizeTier := NormalizeImageBillingTierOrDefault(result.ImageSize)
	forcePerImage := imageCountBillingApplies(apiKey, result.ImageEndpoint)
	resolved := s.resolveChannelPricing(ctx, billingModel, apiKey)
	// 分组定价只有按次/图片模式才能按张结算。token 模式缺少 token 输入时会算出
	// $0，必须回落到分组图片价或默认图片价，避免开关开启后图片完全免费。
	if resolved != nil && resolved.Source == PricingSourceGroup &&
		(resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage) {
		gid := apiKey.Group.ID
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
			RequestCount: result.ImageCount, SizeTier: sizeTier,
			RateMultiplier: multiplier, Resolver: s.resolver, Resolved: resolved,
			ReasoningEffort: optionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			return cost
		}
	}
	groupConfig := imagePriceConfigFromAPIKey(apiKey)
	if apiKeyHasConfiguredImagePrice(apiKey, sizeTier) {
		return s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
	}
	if resolved != nil && resolved.Source == PricingSourceChannel {
		tokens := UsageTokens{
			InputTokens:       result.Usage.InputTokens,
			OutputTokens:      result.Usage.OutputTokens,
			ImageOutputTokens: result.Usage.ImageOutputTokens,
		}
		switch {
		case resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage:
			// 按次/图片模式按请求张数结算。Tokens 不参与计价，但尺寸档未命中时
			// calculatePerRequestCost 要用它匹配按上下文分档的单价，不能省略。
			gid := apiKey.Group.ID
			cost, err := s.billingService.CalculateCostUnified(CostInput{
				Ctx:             ctx,
				Model:           billingModel,
				GroupID:         &gid,
				Group:           apiKey.Group,
				Tokens:          tokens,
				RequestCount:    result.ImageCount,
				SizeTier:        sizeTier,
				ReasoningEffort: optionalStringValue(result.ReasoningEffort),
				RateMultiplier:  multiplier,
				Resolver:        s.resolver,
				Resolved:        resolved,
			})
			if err != nil {
				logger.LegacyPrintf("service.gateway", "Calculate image channel cost failed: %v", err)
				return &CostBreakdown{ActualCost: 0}
			}
			return cost
		case !forcePerImage:
			// token 模式且开关未强制按张：保持原 token 计费。
			gid := apiKey.Group.ID
			cost, err := s.billingService.CalculateCostUnified(CostInput{
				Ctx:             ctx,
				Model:           billingModel,
				GroupID:         &gid,
				Group:           apiKey.Group,
				Tokens:          tokens,
				RequestCount:    result.ImageCount,
				SizeTier:        sizeTier,
				ReasoningEffort: optionalStringValue(result.ReasoningEffort),
				RateMultiplier:  multiplier,
				Resolver:        s.resolver,
				Resolved:        resolved,
			})
			if err != nil {
				logger.LegacyPrintf("service.gateway", "Calculate image token cost failed: %v", err)
				return &CostBreakdown{ActualCost: 0}
			}
			return cost
		}
		// token 模式 + 开关强制按张：跳过 token 分支，落到下面的按张计费。
	}

	return s.billingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
}

func (usage ClaudeUsage) billingUsageTokens() UsageTokens {
	creationTokens := usage.CacheCreationInputTokens
	if creationTokens <= 0 {
		creationTokens = max(usage.CacheCreation5mTokens, 0) + max(usage.CacheCreation1hTokens, 0)
	}
	tokens := UsageTokens{
		InputTokens:           usage.InputTokens,
		OutputTokens:          usage.OutputTokens,
		CacheCreationTokens:   creationTokens,
		CacheReadTokens:       usage.CacheReadInputTokens,
		CacheCreation5mTokens: usage.CacheCreation5mTokens,
		CacheCreation1hTokens: usage.CacheCreation1hTokens,
		ImageOutputTokens:     usage.ImageOutputTokens,
	}
	return tokens
}

// calculateTokenCost 计算 Token 计费：路径选择（分组/渠道定价 → 内置定价）
// 统一交给 BillingService.CalculateTokenCostForRequest，与模型广场的阶梯表查询同源。
func (s *GatewayService) calculateTokenCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *APIKey,
	billingModel string,
	multiplier float64,
	pricingAt time.Time,
	opts *recordUsageOpts,
) *CostBreakdown {
	tokens := result.Usage.billingUsageTokens()

	var resolved *ResolvedPricing
	if s.resolver != nil && apiKey.Group != nil {
		gid := apiKey.Group.ID
		resolved = s.resolver.Resolve(ctx, PricingInput{Model: billingModel, GroupID: &gid, Group: apiKey.Group})
	}
	var legacy *LegacyLongContextRule
	if opts != nil && opts.LongContextThreshold > 0 {
		legacy = &LegacyLongContextRule{Threshold: opts.LongContextThreshold, Multiplier: opts.LongContextMultiplier}
	}

	cost, err := s.billingService.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:               ctx,
		Model:             billingModel,
		Group:             apiKey.Group,
		Tokens:            tokens,
		RateMultiplier:    multiplier,
		PricingAt:         pricingAt,
		ServiceTier:       optionalStringValue(result.ServiceTier),
		ReasoningEffort:   optionalStringValue(result.ReasoningEffort),
		Resolver:          s.resolver,
		Resolved:          resolved,
		LegacyLongContext: legacy,
	})
	if err != nil {
		logger.LegacyPrintf("service.gateway", "Calculate cost failed: %v", err)
		return &CostBreakdown{ActualCost: 0}
	}
	return cost
}

// buildRecordUsageLog 构建使用日志并设置计费模式。
func (s *GatewayService) buildRecordUsageLog(
	ctx context.Context,
	input *recordUsageCoreInput,
	result *ForwardResult,
	apiKey *APIKey,
	user *User,
	account *Account,
	subscription *UserSubscription,
	requestedModel string,
	multiplier float64,
	imageMultiplier float64,
	accountRateMultiplier float64,
	billingType int8,
	cacheTTLOverridden bool,
	cost *CostBreakdown,
	customerResult *ForwardResult,
	protection *InputTokenProtection,
) *UsageLog {
	durationMs := int(result.Duration.Milliseconds())
	requestID := resolveUsageBillingRequestID(ctx, result.RequestID)
	sentModel := upstreamSentModel(result.Model, result.UpstreamModel)
	if result.geminiImageOutputObserved && result.ImageCount > 0 && result.Usage.ImageOutputTokens <= 0 &&
		cost != nil && cost.BillingMode == string(BillingModeToken) {
		slog.Warn("gemini_image_output_tokens_missing",
			"account_id", account.ID,
			"request_id", requestID,
			"sent_model", sentModel,
			"image_count", result.ImageCount,
			"output_tokens", result.Usage.OutputTokens,
		)
	}
	if result.UpstreamResponseModelConflict {
		slog.Warn("upstream_response_model_conflict",
			"platform", account.Platform,
			"account_id", account.ID,
			"request_id", requestID,
			"sent_model", sentModel,
			"selected_response_model", strings.TrimSpace(result.UpstreamResponseModel),
		)
	}
	usageOutcome := withContinuationAudit(ensureResponseOutcomeForUsageLog(result.Outcome, result.AntiTruncationRounds), forwardContinuationAudit(result, customerResult, protection != nil))
	var policy string
	var candidate int
	if protection != nil {
		policy, candidate = "group_input_token_protection", protection.Limit
	} else if evidence := result.GeminiInputCounting; evidence != nil && customerResult.InputTokenProtection == nil && customerResult.Usage.InputTokens != result.Usage.InputTokens {
		policy, candidate = evidence.Policy, evidence.CandidateInputTokens
	}
	if policy != "" {
		// Preserve collector version zero for scalar-only policy evidence.
		var audit ResponseOutcome
		if usageOutcome != nil {
			audit = *usageOutcome
		}
		rawInput := result.Usage.InputTokens
		audit.UpstreamInputTokens = &rawInput
		audit.InputTokenPolicy = policy
		audit.InputTokenPolicyCount = &candidate
		usageOutcome = &audit
	}

	cacheUsage := result.Usage
	if protection != nil {
		cacheUsage = customerResult.Usage
	}
	usageLog := &UsageLog{
		UserID:                   user.ID,
		APIKeyID:                 apiKey.ID,
		CategoryDefaultGroupID:   apiKey.CategoryDefaultGroupID,
		AccountID:                account.ID,
		RequestID:                requestID,
		UpstreamRequestID:        usageUpstreamRequestIDForResult(account, result),
		Model:                    result.Model,
		RequestedModel:           requestedModel,
		UpstreamModel:            optionalTrimmedStringPtr(result.UpstreamModel),
		UpstreamResponseModel:    optionalTrimmedStringPtr(result.UpstreamResponseModel),
		UpstreamModelMismatch:    upstreamModelMismatch(sentModel, result.UpstreamResponseModel),
		ServiceTier:              result.ServiceTier,
		ReasoningEffort:          result.ReasoningEffort,
		RequestedReasoningEffort: coalesceRequestedReasoningEffort(result.RequestedReasoningEffort, result.ReasoningEffort),
		InboundEndpoint:          optionalTrimmedStringPtr(input.InboundEndpoint),
		UpstreamEndpoint:         optionalTrimmedStringPtr(input.UpstreamEndpoint),
		InputTokens:              customerResult.Usage.InputTokens,
		OutputTokens:             customerResult.Usage.OutputTokens,
		InputTokensSource:        customerResult.InputTokensSource.Normalize(),
		OutputTokensSource:       recordedOutputTokensSource(result),
		UpstreamOutputTokens:     result.Usage.OutputTokens,
		CacheCreationTokens:      cacheUsage.CacheCreationInputTokens,
		CacheReadTokens:          cacheUsage.CacheReadInputTokens,
		CacheCreation5mTokens:    cacheUsage.CacheCreation5mTokens,
		CacheCreation1hTokens:    cacheUsage.CacheCreation1hTokens,
		ImageOutputTokens:        result.Usage.ImageOutputTokens,
		RateMultiplier:           multiplier,
		AccountRateMultiplier:    &accountRateMultiplier,
		BillingType:              billingType,
		BillingMode:              resolveBillingMode(result, cost),
		Stream:                   result.Stream,
		DurationMs:               &durationMs,
		FirstTokenMs:             result.FirstTokenMs,
		ImageCount:               result.ImageCount,
		ImageSize:                optionalTrimmedStringPtr(result.ImageSize),
		ImageInputSize:           optionalTrimmedStringPtr(result.ImageInputSize),
		ImageOutputSize:          optionalTrimmedStringPtr(result.ImageOutputSize),
		ImageSizeSource:          optionalTrimmedStringPtr(result.ImageSizeSource),
		ImageSizeBreakdown:       result.ImageSizeBreakdown,
		CacheTTLOverridden:       cacheTTLOverridden,
		ChannelID:                optionalInt64Ptr(input.ChannelID),
		ModelMappingChain:        optionalTrimmedStringPtr(input.ModelMappingChain),
		UserAgent:                optionalTrimmedStringPtr(input.UserAgent),
		IPAddress:                optionalTrimmedStringPtr(input.IPAddress),
		SessionID:                optionalTrimmedStringPtr(input.SessionID),
		Outcome:                  usageOutcome,
		AntiTruncationRounds:     result.AntiTruncationRounds,
		GroupID:                  apiKey.GroupID,
		CustomGroupID:            apiKey.CustomGroupID,
		SubscriptionID:           optionalSubscriptionID(subscription),
		CreatedAt:                time.Now(),
	}
	if result.GeminiUsageFallback != nil && result.GeminiUsageFallback.InterruptedOutputZero && result.OutputTokensSource == UsageTokenSourceEstimated {
		usageLog.UpstreamOutputTokens = 0 // The upstream stream only reported a provisional zero.
	}

	if result.ImageCount > 0 {
		usageLog.RateMultiplier = imageUsageRateMultiplier(apiKey, cost, multiplier, imageMultiplier)
	}
	if cost != nil {
		usageLog.InputCost = cost.InputCost
		usageLog.OutputCost = cost.OutputCost
		usageLog.ImageOutputCost = cost.ImageOutputCost
		usageLog.CacheCreationCost = cost.CacheCreationCost
		usageLog.CacheReadCost = cost.CacheReadCost
		usageLog.TotalCost = cost.TotalCost
		usageLog.ActualCost = cost.ActualCost
		usageLog.LongContextBillingApplied = cost.LongContextBillingApplied
	}

	return usageLog
}

// resolveBillingMode 根据计费结果和请求类型确定计费模式。
func resolveBillingMode(result *ForwardResult, cost *CostBreakdown) *string {
	var mode string
	switch {
	case cost != nil && cost.BillingMode != "":
		mode = cost.BillingMode
	case result.ImageCount > 0:
		mode = string(BillingModeImage)
	default:
		mode = string(BillingModeToken)
	}
	return &mode
}

func optionalSubscriptionID(subscription *UserSubscription) *int64 {
	if subscription != nil {
		return &subscription.ID
	}
	return nil
}
