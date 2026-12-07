package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/tidwall/gjson"
	"golang.org/x/sync/singleflight"
)

const (
	UpstreamAccountBalanceExtraKey            = "upstream_account_balance"
	UpstreamAccountBalanceOK                  = "ok"
	UpstreamAccountBalanceFailed              = "failed"
	UpstreamAccountBalanceUnsupported         = "unsupported"
	upstreamAccountBalanceMaxBatchSize        = 50
	upstreamAccountBalanceConcurrency         = 4
	upstreamAccountBalanceTimeout             = 10 * time.Second
	upstreamAccountBalanceMaxBody             = 256 << 10
	upstreamAccountBalanceFreshFor            = 30 * time.Minute
	upstreamAccountBalanceUnsupportedFreshFor = 8 * time.Hour
	upstreamAccountBalanceFailedFreshFor      = 5 * time.Minute
	newAPIUnlimitedQuotaSentinel              = 100_000_000.0
)

type upstreamAccountBalanceAccountRepo interface {
	GetByIDs(ctx context.Context, ids []int64) ([]*Account, error)
	GetByID(ctx context.Context, id int64) (*Account, error)
	UpdateExtra(ctx context.Context, id int64, updates map[string]any) error
}

type upstreamAccountBalanceProxyRepo interface {
	GetByID(ctx context.Context, id int64) (*Proxy, error)
}

// UpstreamAccountBalanceSnapshot is a credential-free snapshot for the admin UI.
type UpstreamAccountBalanceSnapshot struct {
	Status     string    `json:"status"`
	Balance    *float64  `json:"balance,omitempty"`
	Unit       string    `json:"unit,omitempty"`
	Mode       string    `json:"mode,omitempty"`
	Scope      string    `json:"scope,omitempty"`
	Source     string    `json:"source,omitempty"`
	Unlimited  bool      `json:"unlimited,omitempty"`
	FetchedAt  time.Time `json:"fetched_at"`
	HTTPStatus int       `json:"http_status,omitempty"`
	Error      string    `json:"error,omitempty"`
	Identity   string    `json:"-"`
}

type UpstreamAccountBalanceItem struct {
	AccountID int64                           `json:"account_id"`
	Snapshot  *UpstreamAccountBalanceSnapshot `json:"snapshot,omitempty"`
	Error     string                          `json:"error,omitempty"`
}

type upstreamAccountBalanceValue struct {
	Balance   *float64
	Unit      string
	Mode      string
	Scope     string
	Source    string
	Unlimited bool
}

// UpstreamAccountBalanceService queries standard Sub2API and NewAPI balance endpoints.
type UpstreamAccountBalanceService struct {
	accountRepo  upstreamAccountBalanceAccountRepo
	proxyRepo    upstreamAccountBalanceProxyRepo
	httpUpstream HTTPUpstream
	cfg          *config.Config
	flight       singleflight.Group
	slots        chan struct{}
	now          func() time.Time
}

func NewUpstreamAccountBalanceService(
	accountRepo upstreamAccountBalanceAccountRepo,
	proxyRepo upstreamAccountBalanceProxyRepo,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
) *UpstreamAccountBalanceService {
	return &UpstreamAccountBalanceService{
		accountRepo:  accountRepo,
		proxyRepo:    proxyRepo,
		httpUpstream: httpUpstream,
		cfg:          cfg,
		slots:        make(chan struct{}, upstreamAccountBalanceConcurrency),
		now:          time.Now,
	}
}

// RefreshAccounts refreshes a bounded set without making the account-list request wait.
func (s *UpstreamAccountBalanceService) RefreshAccounts(ctx context.Context, accountIDs []int64, force bool) ([]UpstreamAccountBalanceItem, error) {
	if s == nil || s.accountRepo == nil || s.httpUpstream == nil {
		return nil, errors.New("upstream balance service unavailable")
	}
	ids := uniqueUpstreamBalanceIDs(accountIDs)
	if len(ids) > upstreamAccountBalanceMaxBatchSize {
		return nil, fmt.Errorf("at most %d accounts can be refreshed in one request", upstreamAccountBalanceMaxBatchSize)
	}
	if len(ids) == 0 {
		return []UpstreamAccountBalanceItem{}, nil
	}
	// Include the wait behind probes from other callers, so completed rows can
	// be returned before the browser's batch deadline.
	waves := (len(ids) + upstreamAccountBalanceConcurrency - 1) / upstreamAccountBalanceConcurrency
	ctx, cancel := context.WithTimeout(ctx, time.Duration(waves)*upstreamAccountBalanceTimeout+5*time.Second)
	defer cancel()
	accounts, err := s.accountRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load accounts for upstream balance refresh: %w", err)
	}
	byID := make(map[int64]*Account, len(accounts))
	for _, account := range accounts {
		if account != nil {
			byID[account.ID] = account
		}
	}
	results := make([]UpstreamAccountBalanceItem, len(ids))
	var wg sync.WaitGroup
	for index, id := range ids {
		index, id := index, id
		results[index].AccountID = id
		wg.Add(1)
		go func() {
			defer wg.Done()
			account := byID[id]
			if account == nil {
				results[index].Error = "账号不存在"
				return
			}
			snapshot, refreshErr := s.refreshAccount(ctx, account, force)
			if refreshErr != nil {
				results[index].Error = safeUpstreamBalanceError(refreshErr)
				return
			}
			results[index].Snapshot = snapshot
		}()
	}
	wg.Wait()
	return results, nil
}

func (s *UpstreamAccountBalanceService) refreshAccount(ctx context.Context, account *Account, force bool) (*UpstreamAccountBalanceSnapshot, error) {
	key := "upstream_account_balance:" + strconv.FormatInt(account.ID, 10)
	if force {
		key += ":force"
	}
	resultCh := s.flight.DoChan(key, func() (any, error) {
		return s.refreshAccountOnce(ctx, account, force)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-resultCh:
		if result.Err != nil {
			return nil, result.Err
		}
		snapshot, ok := result.Val.(*UpstreamAccountBalanceSnapshot)
		if !ok || snapshot == nil {
			return nil, errors.New("invalid upstream balance result")
		}
		copy := *snapshot
		if snapshot.Balance != nil {
			balance := *snapshot.Balance
			copy.Balance = &balance
		}
		return &copy, nil
	}
}

func (s *UpstreamAccountBalanceService) refreshAccountOnce(ctx context.Context, account *Account, force bool) (*UpstreamAccountBalanceSnapshot, error) {
	identity, baseURL, apiKey, err := upstreamAccountBalanceCredentials(account)
	if err != nil {
		return s.persistStatus(ctx, account.ID, &UpstreamAccountBalanceSnapshot{
			Status:    UpstreamAccountBalanceUnsupported,
			Error:     safeUpstreamBalanceError(err),
			FetchedAt: s.currentTime(),
		})
	}
	previous := decodeUpstreamAccountBalanceSnapshot(account.Extra)
	if !force && previous != nil && previous.Identity == identity && upstreamBalanceSnapshotFresh(previous, s.currentTime()) {
		return previous, nil
	}
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-s.slots }()

	proxyURL, err := s.resolveProxyURL(ctx, account)
	if err != nil {
		return s.persistStatus(ctx, account.ID, &UpstreamAccountBalanceSnapshot{
			Status: UpstreamAccountBalanceFailed, Error: safeUpstreamBalanceError(err),
			FetchedAt: s.currentTime(), Identity: identity,
		})
	}

	probeCtx, cancel := context.WithTimeout(ctx, upstreamAccountBalanceTimeout)
	defer cancel()
	value, statusCode, err := s.queryUpstream(probeCtx, account, baseURL, apiKey, proxyURL)
	snapshot := &UpstreamAccountBalanceSnapshot{
		FetchedAt: s.currentTime(), HTTPStatus: statusCode, Identity: identity,
	}
	if err != nil {
		if errors.Is(err, errUpstreamAccountBalanceUnsupported) {
			snapshot.Status = UpstreamAccountBalanceUnsupported
		} else {
			snapshot.Status = UpstreamAccountBalanceFailed
		}
		snapshot.Error = safeUpstreamBalanceError(err)
		return s.persistStatus(ctx, account.ID, snapshot)
	}
	snapshot.Status = UpstreamAccountBalanceOK
	snapshot.Balance = value.Balance
	snapshot.Unit = value.Unit
	snapshot.Mode = value.Mode
	snapshot.Scope = value.Scope
	snapshot.Source = value.Source
	snapshot.Unlimited = value.Unlimited
	return s.persistStatus(ctx, account.ID, snapshot)
}

func (s *UpstreamAccountBalanceService) queryUpstream(ctx context.Context, account *Account, baseURL, apiKey, proxyURL string) (*upstreamAccountBalanceValue, int, error) {
	body, status, err := s.getUpstreamJSON(ctx, account, baseURL, "/v1/usage", nil, apiKey, proxyURL)
	if err == nil && status >= 200 && status < 300 {
		if value, parseErr := parseSub2APIUsageBalance(body); parseErr == nil {
			return value, status, nil
		}
	}
	if err != nil {
		return nil, status, err
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return nil, status, upstreamBalanceAccessError(body, status)
	}
	if status != http.StatusNotFound && status != http.StatusMethodNotAllowed && (status < 200 || status >= 300) {
		return nil, status, fmt.Errorf("upstream returned HTTP %d", status)
	}

	value, status, err := s.queryNewAPIBilling(ctx, account, baseURL, apiKey, proxyURL)
	if !errors.Is(err, errUpstreamAccountBalanceUnsupported) && status != http.StatusForbidden {
		return value, status, err
	}
	if errors.Is(err, errUpstreamBalanceGroupDeleted) {
		return nil, status, err
	}
	token, tokenStatus, tokenErr := s.getUpstreamJSON(ctx, account, baseURL, newAPITokenUsagePath, nil, apiKey, proxyURL)
	if tokenErr == nil && tokenStatus == http.StatusOK {
		if value, parseErr := parseNewAPITokenUsage(token); parseErr == nil {
			return value, tokenStatus, nil
		}
	}
	return nil, status, err
}

const newAPITokenUsagePath = "/api/usage/token/"

func (s *UpstreamAccountBalanceService) queryNewAPIBilling(ctx context.Context, account *Account, baseURL, apiKey, proxyURL string) (*upstreamAccountBalanceValue, int, error) {
	subscription, subscriptionStatus, subErr := s.getUpstreamJSON(ctx, account, baseURL, "/v1/dashboard/billing/subscription", nil, apiKey, proxyURL)
	if subErr != nil {
		return nil, subscriptionStatus, subErr
	}
	if subscriptionStatus == http.StatusUnauthorized || subscriptionStatus == http.StatusForbidden {
		return nil, subscriptionStatus, upstreamBalanceAccessError(subscription, subscriptionStatus)
	}
	if subscriptionStatus == http.StatusNotFound || subscriptionStatus == http.StatusMethodNotAllowed {
		return nil, subscriptionStatus, errUpstreamAccountBalanceUnsupported
	}
	if subscriptionStatus < 200 || subscriptionStatus >= 300 {
		return nil, subscriptionStatus, fmt.Errorf("upstream returned HTTP %d", subscriptionStatus)
	}
	query := url.Values{}
	now := s.currentTime()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	if hasPaymentMethod := gjson.GetBytes(subscription, "has_payment_method"); hasPaymentMethod.Exists() && !hasPaymentMethod.Bool() {
		start = now.AddDate(0, 0, -100)
	}
	query.Set("start_date", start.Format("2006-01-02"))
	query.Set("end_date", now.Format("2006-01-02"))
	usage, usageStatus, usageErr := s.getUpstreamJSON(ctx, account, baseURL, "/v1/dashboard/billing/usage", query, apiKey, proxyURL)
	if usageErr != nil {
		return nil, usageStatus, usageErr
	}
	if usageStatus == http.StatusUnauthorized || usageStatus == http.StatusForbidden {
		return nil, usageStatus, upstreamBalanceAccessError(usage, usageStatus)
	}
	if usageStatus == http.StatusNotFound || usageStatus == http.StatusMethodNotAllowed {
		return nil, usageStatus, errUpstreamAccountBalanceUnsupported
	}
	if usageStatus < 200 || usageStatus >= 300 {
		return nil, usageStatus, fmt.Errorf("upstream returned HTTP %d", usageStatus)
	}
	value, parseErr := parseNewAPIBillingBalance(subscription, usage)
	if parseErr != nil {
		return nil, usageStatus, errUpstreamAccountBalanceUnsupported
	}
	return value, usageStatus, nil
}

func (s *UpstreamAccountBalanceService) getUpstreamJSON(
	ctx context.Context,
	account *Account,
	baseURL string,
	endpoint string,
	query url.Values,
	apiKey string,
	proxyURL string,
) ([]byte, int, error) {
	targetURL := buildOpenAIEndpointURL(baseURL, endpoint)
	if endpoint == newAPITokenUsagePath {
		base, parseErr := url.Parse(baseURL)
		if parseErr != nil {
			return nil, 0, errors.New("invalid balance endpoint")
		}
		base.Path = strings.TrimSuffix(strings.TrimRight(base.Path, "/"), "/v1") + endpoint
		base.RawPath = ""
		base.RawQuery = ""
		base.ForceQuery = false
		base.Fragment = ""
		targetURL = base.String()
	}
	target, err := cnValidateProbeURL(s.cfg, targetURL)
	if err != nil {
		return nil, 0, fmt.Errorf("balance endpoint rejected by URL security policy: %w", err)
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, 0, errors.New("invalid balance endpoint")
	}
	if endpoint == newAPITokenUsagePath {
		parsed.Path = strings.TrimRight(parsed.Path, "/") + "/"
		parsed.RawPath = ""
	}
	if len(query) > 0 {
		parsed.RawQuery = query.Encode()
	}
	callCtx, cancel := context.WithTimeout(ctx, upstreamAccountBalanceTimeout)
	defer cancel()
	callCtx = WithHTTPUpstreamPublicHostsOnly(callCtx)
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, 0, errors.New("failed to build balance request")
	}
	req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileDefault)))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	account.ApplyHeaderOverrides(req.Context(), req.Header)
	publicUpstream, ok := s.httpUpstream.(HTTPUpstreamPublicHost)
	if !ok {
		return nil, 0, errors.New("upstream transport does not support pinned public-host probes")
	}
	response, err := publicUpstream.DoPublicHost(req, proxyURL, account.ID, maxInt(account.Concurrency, 1))
	if err != nil {
		return nil, 0, fmt.Errorf("upstream balance request failed: %w", err)
	}
	if response == nil || response.Body == nil {
		return nil, 0, errors.New("upstream returned an empty response")
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, upstreamAccountBalanceMaxBody+1))
	if readErr != nil {
		return nil, response.StatusCode, errors.New("failed to read upstream balance response")
	}
	if len(body) > upstreamAccountBalanceMaxBody {
		return nil, response.StatusCode, errors.New("upstream balance response is too large")
	}
	return body, response.StatusCode, nil
}

func (s *UpstreamAccountBalanceService) resolveProxyURL(ctx context.Context, account *Account) (string, error) {
	if account.ProxyID == nil {
		return "", nil
	}
	if s.proxyRepo == nil {
		return "", errors.New("account proxy is unavailable")
	}
	proxy, err := s.proxyRepo.GetByID(ctx, *account.ProxyID)
	if err != nil || proxy == nil || proxy.ID != *account.ProxyID {
		return "", errors.New("account proxy is unavailable")
	}
	return proxy.URL(), nil
}

func (s *UpstreamAccountBalanceService) persistStatus(ctx context.Context, accountID int64, snapshot *UpstreamAccountBalanceSnapshot) (*UpstreamAccountBalanceSnapshot, error) {
	if snapshot == nil {
		return nil, errors.New("empty upstream balance snapshot")
	}
	current, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("reload account after balance query: %w", err)
	}
	if snapshot.Identity != "" {
		identity, _, _, identityErr := upstreamAccountBalanceCredentials(current)
		if identityErr != nil || identity != snapshot.Identity {
			return nil, errors.New("account configuration changed during balance query")
		}
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("encode upstream balance snapshot: %w", err)
	}
	var persisted map[string]any
	if err := json.Unmarshal(encoded, &persisted); err != nil {
		return nil, fmt.Errorf("decode upstream balance snapshot: %w", err)
	}
	if snapshot.Identity != "" {
		persisted["identity"] = snapshot.Identity
	}
	if err := s.accountRepo.UpdateExtra(ctx, accountID, map[string]any{UpstreamAccountBalanceExtraKey: persisted}); err != nil {
		return nil, fmt.Errorf("persist upstream balance snapshot: %w", err)
	}
	return snapshot, nil
}

func upstreamAccountBalanceCredentials(account *Account) (identity, baseURL, apiKey string, err error) {
	if account == nil || (account.Type != AccountTypeAPIKey && account.Type != AccountTypeUpstream) {
		return "", "", "", errors.New("该账号类型不支持余额查询")
	}
	apiKey = strings.TrimSpace(account.GetCredential("api_key"))
	baseURL = strings.TrimSpace(account.GetCredential("base_url"))
	if baseURL == "" && account.IsAdaptiveAPIProtocol() {
		baseURL = strings.TrimSpace(account.GetCNProtocolBaseURL(APIProtocolChatCompletions))
	}
	if apiKey == "" || baseURL == "" {
		return "", "", "", errors.New("账号未配置上游 URL 或 API Key")
	}
	identityInput := map[string]any{
		"platform":                account.Platform,
		"type":                    account.Type,
		"base_url":                baseURL,
		"api_key":                 apiKey,
		"proxy_id":                account.ProxyID,
		"header_override_enabled": account.Credentials[credKeyHeaderOverrideEnabled],
		"header_overrides":        account.Credentials[credKeyHeaderOverrides],
	}
	encoded, _ := json.Marshal(identityInput)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), baseURL, apiKey, nil
}

func parseSub2APIUsageBalance(body []byte) (*upstreamAccountBalanceValue, error) {
	if !gjson.ValidBytes(body) {
		return nil, errors.New("invalid Sub2API usage response")
	}
	mode := strings.TrimSpace(gjson.GetBytes(body, "mode").String())
	for _, path := range []string{"remaining", "quota.remaining", "balance"} {
		field := gjson.GetBytes(body, path)
		if !field.Exists() || field.Type != gjson.Number {
			continue
		}
		balance := field.Float()
		if math.IsNaN(balance) || math.IsInf(balance, 0) {
			return nil, errors.New("invalid Sub2API usage balance")
		}
		unit := strings.TrimSpace(gjson.GetBytes(body, "unit").String())
		if unit == "" {
			unit = strings.TrimSpace(gjson.GetBytes(body, "quota.unit").String())
		}
		if len(unit) > 32 {
			unit = unit[:32]
		}
		var scope string
		switch {
		case mode == "quota_limited" || path == "quota.remaining":
			scope = "key"
		case gjson.GetBytes(body, "balance").Type == gjson.Number:
			scope = "wallet"
		case gjson.GetBytes(body, "subscription").IsObject() || (mode == "unrestricted" && gjson.GetBytes(body, "planName").Str != ""):
			scope = "subscription"
		}
		return &upstreamAccountBalanceValue{Balance: &balance, Unit: unit, Mode: mode, Scope: scope, Source: "sub2api_usage"}, nil
	}
	return nil, errors.New("Sub2API usage response has no account balance")
}

func parseNewAPIBillingBalance(subscriptionBody, usageBody []byte) (*upstreamAccountBalanceValue, error) {
	if !gjson.ValidBytes(subscriptionBody) || !gjson.ValidBytes(usageBody) {
		return nil, errors.New("invalid NewAPI billing response")
	}
	hardLimit := gjson.GetBytes(subscriptionBody, "hard_limit_usd")
	totalUsage := gjson.GetBytes(usageBody, "total_usage")
	if hardLimit.Type != gjson.Number || totalUsage.Type != gjson.Number {
		return nil, errors.New("NewAPI billing response is missing numeric quota fields")
	}
	limitValue, usageValue := hardLimit.Float(), totalUsage.Float()
	if math.IsNaN(limitValue) || math.IsInf(limitValue, 0) || math.IsNaN(usageValue) || math.IsInf(usageValue, 0) {
		return nil, errors.New("invalid NewAPI billing quota values")
	}
	if limitValue == newAPIUnlimitedQuotaSentinel {
		return &upstreamAccountBalanceValue{Unit: "upstream_credit", Scope: "key", Source: "newapi_billing", Unlimited: true}, nil
	}
	balance := limitValue - usageValue/100
	return &upstreamAccountBalanceValue{Balance: &balance, Unit: "upstream_credit", Source: "newapi_billing"}, nil
}

func parseNewAPITokenUsage(body []byte) (*upstreamAccountBalanceValue, error) {
	if !gjson.ValidBytes(body) || gjson.GetBytes(body, "code").Type != gjson.True || gjson.GetBytes(body, "data.object").Str != "token_usage" {
		return nil, errUpstreamAccountBalanceUnsupported
	}
	value := &upstreamAccountBalanceValue{Unit: "quota_units", Scope: "key", Source: "newapi_token_usage"}
	switch gjson.GetBytes(body, "data.unlimited_quota").Type {
	case gjson.True:
		value.Unlimited = true
	case gjson.False:
		remaining := gjson.GetBytes(body, "data.total_available")
		amount := remaining.Float()
		if remaining.Type != gjson.Number || math.IsInf(amount, 0) || math.IsNaN(amount) {
			return nil, errUpstreamAccountBalanceUnsupported
		}
		value.Balance = &amount
	default:
		return nil, errUpstreamAccountBalanceUnsupported
	}
	return value, nil
}

var errUpstreamBalanceGroupDeleted = errors.New("密钥所属的上游分组已删除")
var errUpstreamBalanceGroupDenied = errors.New("当前密钥无权访问上游分组")

func upstreamBalanceAccessError(body []byte, status int) error {
	if status == http.StatusForbidden && gjson.ValidBytes(body) {
		if gjson.GetBytes(body, "code").Str == "GROUP_DELETED" || gjson.GetBytes(body, "error.code").Str == "GROUP_DELETED" {
			return errUpstreamBalanceGroupDeleted
		}
		message := strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "error.message").Str))
		if strings.HasPrefix(message, "no permission to access group ") {
			return errUpstreamBalanceGroupDenied
		}
	}
	return fmt.Errorf("upstream rejected credentials (HTTP %d)", status)
}

func decodeUpstreamAccountBalanceSnapshot(extra map[string]any) *UpstreamAccountBalanceSnapshot {
	if extra == nil || extra[UpstreamAccountBalanceExtraKey] == nil {
		return nil
	}
	encoded, err := json.Marshal(extra[UpstreamAccountBalanceExtraKey])
	if err != nil {
		return nil
	}
	var stored struct {
		UpstreamAccountBalanceSnapshot
		Identity string `json:"identity"`
	}
	if err := json.Unmarshal(encoded, &stored); err != nil || stored.Status == "" {
		return nil
	}
	stored.UpstreamAccountBalanceSnapshot.Identity = stored.Identity
	return &stored.UpstreamAccountBalanceSnapshot
}

func upstreamBalanceSnapshotFresh(snapshot *UpstreamAccountBalanceSnapshot, now time.Time) bool {
	if snapshot == nil || snapshot.FetchedAt.IsZero() || now.Before(snapshot.FetchedAt) {
		return false
	}
	ttl := upstreamAccountBalanceFailedFreshFor
	switch snapshot.Status {
	case UpstreamAccountBalanceOK:
		ttl = upstreamAccountBalanceFreshFor
	case UpstreamAccountBalanceUnsupported:
		ttl = upstreamAccountBalanceUnsupportedFreshFor
	}
	return now.Sub(snapshot.FetchedAt) < ttl
}

func safeUpstreamBalanceError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, errUpstreamAccountBalanceUnsupported) {
		return "上游未提供可识别的余额接口"
	}
	if errors.Is(err, errUpstreamBalanceGroupDeleted) || errors.Is(err, errUpstreamBalanceGroupDenied) {
		return err.Error()
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return "连接上游失败"
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "rejected credentials"):
		return "上游拒绝访问，请检查密钥或上游访问策略"
	case strings.Contains(message, "http "):
		return "上游接口返回错误状态"
	case strings.Contains(message, "timeout") || errors.Is(err, context.DeadlineExceeded):
		return "连接上游超时"
	case strings.Contains(message, "url security policy"):
		return "上游地址未通过出站安全校验"
	case strings.Contains(message, "proxy"):
		return "账号代理不可用"
	case strings.Contains(message, "configuration changed"):
		return "账号配置已变化，请重新查询"
	default:
		return "查询上游余额失败"
	}
}

func (s *UpstreamAccountBalanceService) currentTime() time.Time {
	if s != nil && s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}

func uniqueUpstreamBalanceIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

var errUpstreamAccountBalanceUnsupported = errors.New("upstream balance endpoint unsupported")
