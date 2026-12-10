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
	Balance *float64
	Unit    string
	Mode    string
	Scope   string
	Source  string
}

const walletAccessTokenCredentialKey = "wallet_access_token"

// UpstreamAccountBalanceService queries verified upstream wallet balances.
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
	return s.persistStatus(ctx, account.ID, snapshot)
}

func (s *UpstreamAccountBalanceService) queryUpstream(ctx context.Context, account *Account, baseURL, apiKey, proxyURL string) (*upstreamAccountBalanceValue, int, error) {
	if walletToken := strings.TrimSpace(account.GetCredential(walletAccessTokenCredentialKey)); walletToken != "" {
		return s.queryNewAPIWallet(ctx, account, baseURL, walletToken, proxyURL)
	}
	body, status, err := s.getUpstreamJSON(ctx, account, baseURL, "/v1/usage", apiKey, proxyURL)
	if err == nil && status >= 200 && status < 300 {
		if value, parseErr := parseSub2APIUsageBalance(body); parseErr == nil {
			return value, status, nil
		}
		if gjson.ValidBytes(body) && gjson.GetBytes(body, "mode").Str != "" {
			return nil, status, errUpstreamAccountBalanceUnsupported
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

	// NewAPI's billing response can represent the key or the wallet, depending on server settings.
	// Only use it to preserve access diagnostics.
	body, status, err = s.getUpstreamJSON(ctx, account, baseURL, "/v1/dashboard/billing/subscription", apiKey, proxyURL)
	if err != nil {
		return nil, status, err
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return nil, status, upstreamBalanceAccessError(body, status)
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed || status >= 200 && status < 300 {
		return nil, status, errUpstreamAccountBalanceUnsupported
	}
	return nil, status, fmt.Errorf("upstream returned HTTP %d", status)
}

func (s *UpstreamAccountBalanceService) queryNewAPIWallet(ctx context.Context, account *Account, baseURL, walletToken, proxyURL string) (*upstreamAccountBalanceValue, int, error) {
	profile, profileStatus, err := s.getNewAPIJSON(ctx, account, baseURL, "/api/user/self", walletToken, proxyURL)
	if err != nil {
		return nil, profileStatus, err
	}
	if profileStatus == http.StatusUnauthorized || profileStatus == http.StatusForbidden {
		if gjson.ValidBytes(profile) && gjson.GetBytes(profile, "code").Str == "ACCESS_TOKEN_SCOPE_DENIED" {
			return nil, profileStatus, errors.New("钱包访问令牌缺少 profile:read 权限")
		}
		return nil, profileStatus, upstreamBalanceAccessError(profile, profileStatus)
	}
	if profileStatus < 200 || profileStatus >= 300 {
		return nil, profileStatus, fmt.Errorf("upstream returned HTTP %d", profileStatus)
	}
	quota := gjson.GetBytes(profile, "data.quota")
	if quota.Type != gjson.Number {
		return nil, profileStatus, errUpstreamAccountBalanceUnsupported
	}
	amount := quota.Float()
	unit := "quota_units"
	if statusBody, statusCode, statusErr := s.getNewAPIJSON(ctx, account, baseURL, "/api/status", "", proxyURL); statusErr == nil && statusCode >= 200 && statusCode < 300 {
		perUnit := gjson.GetBytes(statusBody, "data.quota_per_unit")
		displayType := strings.ToUpper(strings.TrimSpace(gjson.GetBytes(statusBody, "data.quota_display_type").String()))
		quotaPerUnit := perUnit.Float()
		if perUnit.Type == gjson.Number && quotaPerUnit > 0 && !math.IsInf(quotaPerUnit, 0) {
			switch displayType {
			case "USD":
				amount /= quotaPerUnit
				unit = "USD"
			case "CNY":
				rate := gjson.GetBytes(statusBody, "data.usd_exchange_rate")
				usdToCNY := rate.Float()
				if rate.Type == gjson.Number && usdToCNY > 0 && !math.IsInf(usdToCNY, 0) {
					amount = amount / quotaPerUnit * usdToCNY
					unit = "CNY"
				}
			}
		}
	}
	if unit != "USD" && unit != "CNY" {
		return nil, profileStatus, errUpstreamAccountBalanceUnsupported
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return nil, profileStatus, errors.New("invalid NewAPI wallet balance")
	}
	return &upstreamAccountBalanceValue{Balance: &amount, Unit: unit, Scope: "wallet", Source: "newapi_wallet"}, profileStatus, nil
}

func (s *UpstreamAccountBalanceService) getUpstreamJSON(
	ctx context.Context,
	account *Account,
	baseURL string,
	endpoint string,
	apiKey string,
	proxyURL string,
) ([]byte, int, error) {
	targetURL := buildOpenAIEndpointURL(baseURL, endpoint)
	return s.getUpstreamJSONURL(ctx, account, targetURL, apiKey, proxyURL)
}

func (s *UpstreamAccountBalanceService) getNewAPIJSON(ctx context.Context, account *Account, baseURL, endpoint, token, proxyURL string) ([]byte, int, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, 0, errors.New("invalid balance endpoint")
	}
	parsed.Path = strings.TrimSuffix(strings.TrimRight(parsed.Path, "/"), "/v1") + endpoint
	parsed.RawPath, parsed.RawQuery, parsed.Fragment = "", "", ""
	return s.getUpstreamJSONURL(ctx, account, parsed.String(), token, proxyURL)
}

func (s *UpstreamAccountBalanceService) getUpstreamJSONURL(ctx context.Context, account *Account, targetURL, token, proxyURL string) ([]byte, int, error) {
	target, err := cnValidateProbeURL(s.cfg, targetURL)
	if err != nil {
		return nil, 0, fmt.Errorf("balance endpoint rejected by URL security policy: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, upstreamAccountBalanceTimeout)
	defer cancel()
	callCtx = WithHTTPUpstreamPublicHostsOnly(callCtx)
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, errors.New("failed to build balance request")
	}
	req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileDefault)))
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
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
	defer func() { _ = response.Body.Close() }()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, upstreamAccountBalanceMaxBody+1))
	if readErr != nil || len(body) > upstreamAccountBalanceMaxBody {
		return nil, response.StatusCode, errors.New("failed to read upstream balance response")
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
		"scope":                        "wallet",
		"platform":                     account.Platform,
		"type":                         account.Type,
		"base_url":                     baseURL,
		"api_key":                      apiKey,
		walletAccessTokenCredentialKey: strings.TrimSpace(account.GetCredential(walletAccessTokenCredentialKey)),
		"proxy_id":                     account.ProxyID,
		"header_override_enabled":      account.Credentials[credKeyHeaderOverrideEnabled],
		"header_overrides":             account.Credentials[credKeyHeaderOverrides],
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
	field := gjson.GetBytes(body, "balance")
	if mode == "quota_limited" || gjson.GetBytes(body, "subscription").IsObject() || field.Type != gjson.Number {
		return nil, errUpstreamAccountBalanceUnsupported
	}
	balance := field.Float()
	if math.IsNaN(balance) || math.IsInf(balance, 0) {
		return nil, errors.New("invalid Sub2API wallet balance")
	}
	unit := strings.TrimSpace(gjson.GetBytes(body, "unit").String())
	if len(unit) > 32 {
		unit = unit[:32]
	}
	return &upstreamAccountBalanceValue{Balance: &balance, Unit: unit, Mode: mode, Scope: "wallet", Source: "sub2api_usage"}, nil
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
		if snapshot.Scope != "wallet" || snapshot.Balance == nil || snapshot.Unlimited {
			return false
		}
		if snapshot.Source == "newapi_wallet" && snapshot.Unit != "USD" && snapshot.Unit != "CNY" {
			return false
		}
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
		return "上游未提供可验证的钱包余额"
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
	case strings.Contains(message, "profile:read"):
		return "钱包访问令牌缺少 profile:read 权限"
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
