//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type permission403Repo struct {
	rateLimitAccountRepoStub
	modelCalls []string
}

func (r *permission403Repo) SetModelRateLimit(_ context.Context, _ int64, model string, _ time.Time, _ ...string) error {
	r.modelCalls = append(r.modelCalls, model)
	return nil
}

func TestAPIKeyPermission403DoesNotDisableAccount(t *testing.T) {
	for _, platform := range []string{PlatformAnthropic, PlatformGemini, PlatformOpenAI, PlatformAntigravity} {
		t.Run(platform, func(t *testing.T) {
			repo := &permission403Repo{}
			svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
			account := &Account{ID: 53, Platform: platform, Type: AccountTypeAPIKey}
			body := []byte(`{"error":{"message":"The key does not have permission to access this model"}}`)
			svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, body, "gemini-4-hydrogen")
			require.Zero(t, repo.setErrorCalls)
			require.Zero(t, repo.tempCalls)
			require.Equal(t, []string{"gemini-4-hydrogen"}, repo.modelCalls)
		})
	}
}

func TestClaudeAPIKeyTestPermission403DoesNotDisableAccount(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	upstream := &anthropicHTTPUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"The key does not have permission to access this model"}}`)),
	}}
	svc := &AccountTestService{cfg: &config.Config{}, accountRepo: repo, httpUpstream: upstream}
	account := newAnthropicAPIKeyAccountForTest()
	c, _ := newTestContext()
	require.Error(t, svc.testClaudeAccountConnection(c, account, "gemini-4-hydrogen", ""))
	require.Zero(t, repo.setErrorCalls)
}

func TestAPIKeyUnknown403DoesNotDisableAccount(t *testing.T) {
	repo := &permission403Repo{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 54, Platform: PlatformAnthropic, Type: AccountTypeAPIKey}
	svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"forbidden"}}`), "model-a")
	require.Zero(t, repo.setErrorCalls)
	require.Zero(t, repo.tempCalls)
	require.Empty(t, repo.modelCalls)
}

func TestAPIKeyExplicitInvalidCredential403StillDisablesAccount(t *testing.T) {
	repo := &permission403Repo{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 55, Platform: PlatformAnthropic, Type: AccountTypeAPIKey}
	svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"invalid API key"}}`), "model-a")
	require.Equal(t, 1, repo.setErrorCalls)
	require.Empty(t, repo.modelCalls)
}

func TestAPIKeyInsufficientUserQuota403TemporarilyUnschedulable(t *testing.T) {
	repo := &permission403Repo{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 551, Platform: PlatformGemini, Type: AccountTypeAPIKey}
	body := []byte(`{"error":{"message":"Insufficient user quota, remaining quota: ¥-0.298018","type":"new_api_error","code":"insufficient_user_quota"}}`)

	svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, body, "gemini-3.1-pro-preview")

	require.Zero(t, repo.setErrorCalls)
	require.Equal(t, 1, repo.tempCalls)
	require.Empty(t, repo.modelCalls)
}

func TestAPIKey403EvidenceIgnoresEchoedRequest(t *testing.T) {
	body := []byte(`{"error":{"code":"forbidden"},"request":{"message":"account is suspended, model permission denied"}}`)
	require.False(t, accountForbiddenEvidence(body))
	require.False(t, modelForbiddenEvidence(body))
	require.True(t, accountForbiddenEvidence([]byte(`{"error":{"code":"invalid_api_key"}}`)))
}

func TestAPIKey403RespectsExplicitCustomErrorCode(t *testing.T) {
	repo := &permission403Repo{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 56, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"custom_error_codes_enabled": true,
		"custom_error_codes":         []any{float64(http.StatusForbidden)},
	}}
	svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"forbidden"}}`), "model-a")
	require.Equal(t, 1, repo.setErrorCalls)
	require.Empty(t, repo.modelCalls)
}

func TestModelPermission403OnlyBlocksAffectedModel(t *testing.T) {
	repo := &permission403Repo{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 57, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Credentials: map[string]any{
		"model_mapping": map[string]any{"public-a": "upstream-a"},
	}}
	svc.HandleUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"You do not have permission to use this model"}}`), "public-a")
	require.Equal(t, []string{"upstream-a"}, repo.modelCalls)
	account.Extra = map[string]any{modelRateLimitsKey: map[string]any{"upstream-a": map[string]any{
		"rate_limit_reset_at": time.Now().Add(time.Minute).UTC().Format(time.RFC3339),
	}}}
	require.False(t, account.IsSchedulableForModelWithContext(context.Background(), "public-a"))
	require.True(t, account.IsSchedulableForModelWithContext(context.Background(), "public-b"))
}

func TestClaudeAPIKeyTestCustom403StillSetsError(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	upstream := &anthropicHTTPUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"forbidden"}}`)),
	}}
	svc := &AccountTestService{cfg: &config.Config{}, accountRepo: repo, httpUpstream: upstream}
	account := newAnthropicAPIKeyAccountForTest()
	account.Credentials["custom_error_codes_enabled"] = true
	account.Credentials["custom_error_codes"] = []any{float64(http.StatusForbidden)}
	c, _ := newTestContext()
	require.Error(t, svc.testClaudeAccountConnection(c, account, "model-a", ""))
	require.Equal(t, 1, repo.setErrorCalls)
}

func TestOpenAIFastPathModelPermission403LeavesOtherModelsSchedulable(t *testing.T) {
	repo := &permission403Repo{}
	rateLimit := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	gateway := &OpenAIGatewayService{rateLimitService: rateLimit}
	account := &Account{ID: 58, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true}
	failover := gateway.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"No permission to access this model"}}`), "model-a")
	require.True(t, failover)
	require.Zero(t, repo.setErrorCalls)
	require.False(t, gateway.isOpenAIAccountRuntimeBlocked(account))
	require.False(t, gateway.isOpenAIAccountRequestRuntimeBlocked(account, "model-b", false))
	require.Equal(t, []string{"model-a"}, repo.modelCalls)
}

func TestOpenAIFastPathUnknown403DoesNotBlockAccount(t *testing.T) {
	repo := &permission403Repo{}
	rateLimit := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	gateway := &OpenAIGatewayService{rateLimitService: rateLimit}
	account := &Account{ID: 59, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true}
	failover := gateway.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusForbidden, http.Header{}, []byte(`{"error":{"message":"The key does not have permission"}}`), "model-a")
	require.True(t, failover)
	require.Zero(t, repo.setErrorCalls)
	require.False(t, gateway.isOpenAIAccountRuntimeBlocked(account))
	require.Empty(t, repo.modelCalls)
}
