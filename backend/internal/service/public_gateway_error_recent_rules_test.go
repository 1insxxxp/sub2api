package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPublicGatewayGeminiRulesRetainDiagnosticBeforeSanitizing(t *testing.T) {
	for _, mode := range []string{"native", "messages", "chat", "responses", "custom code skipped"} {
		t.Run(mode, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/test", nil)
			svc := &GeminiMessagesCompatService{}
			account := &Account{ID: 1, Platform: PlatformGemini, Type: AccountTypeAPIKey}
			body := []byte(`{"error":{"code":400,"message":"antigravity auth missing project_id https://private.invalid?key=secret","status":"INVALID_ARGUMENT"}}`)
			var err error
			switch mode {
			case "native":
				err = svc.writeGeminiNativeUpstreamError(c, account, &http.Response{StatusCode: 400, Header: http.Header{}}, body, "request", false)
			case "messages":
				err = svc.writeGeminiMappedError(c, account, 400, "request", body)
			case "chat":
				err = svc.writeGeminiOpenAIMappedError(c, geminiOpenAIProtocolChatCompletions, account, 400, "request", body)
			case "responses":
				err = svc.writeGeminiOpenAIMappedError(c, geminiOpenAIProtocolResponses, account, 400, "request", body)
			case "custom code skipped":
				err = svc.writeGeminiCustomCodeSkippedError(c, account, 400, "request", body, func() {})
			}
			require.Error(t, err)
			diagnostic := PublicGatewayUpstreamDiagnostic(c)
			matched := ClassifyPublicGatewayError(c.GetInt(OpsUpstreamStatusCodeKey), diagnostic)
			require.Equal(t, "service_unavailable", matched.Code)
			require.Equal(t, "上游凭证或项目异常", matched.Message)
			for _, forbidden := range []string{"antigravity", "auth missing project_id", "private.invalid", "secret"} {
				require.NotContains(t, c.GetString(OpsUpstreamErrorMessageKey), forbidden)
				require.NotContains(t, recorder.Body.String(), forbidden)
			}
		})
	}
}

func TestPublicGatewayDiagnosticClearsBetweenAttemptsAndTurns(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	setOpsUpstreamError(c, 400, "auth missing project_id", "")
	require.Equal(t, "auth missing project_id", PublicGatewayUpstreamDiagnostic(c))
	setOpsUpstreamError(c, 503, "service is busy", "")
	require.Equal(t, "service is busy", PublicGatewayUpstreamDiagnostic(c))
	BeginOpsStreamTurn(c, 2)
	require.Empty(t, PublicGatewayUpstreamDiagnostic(c))
	c.Set(OpsUpstreamErrorMessageKey, "legacy recorder diagnostic")
	require.Equal(t, "legacy recorder diagnostic", PublicGatewayUpstreamDiagnostic(c))
	require.Empty(t, PublicGatewayUpstreamDiagnostic(nil))
}

func TestClearOpsUpstreamErrorPreservesAttemptHistory(t *testing.T) {
	ClearOpsUpstreamError(nil)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	ClearOpsUpstreamError(c)
	for _, key := range []string{OpsUpstreamStatusCodeKey, OpsUpstreamErrorMessageKey, OpsUpstreamErrorDetailKey} {
		_, exists := c.Get(key)
		require.False(t, exists, "must not invent upstream evidence for %s", key)
	}
	setOpsUpstreamError(c, 429, "Resource has been exhausted", "previous attempt")
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{AccountID: 1, UpstreamStatusCode: 429, Message: "previous attempt"})
	ClearOpsUpstreamError(c)
	require.Zero(t, c.GetInt(OpsUpstreamStatusCodeKey))
	require.Empty(t, c.GetString(OpsUpstreamErrorMessageKey))
	require.Empty(t, c.GetString(OpsUpstreamErrorDetailKey))
	require.Empty(t, PublicGatewayUpstreamDiagnostic(c))
	history, exists := c.Get(OpsUpstreamErrorsKey)
	require.True(t, exists)
	events, ok := history.([]*OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 1)
	require.Equal(t, int64(1), events[0].AccountID)
	require.Equal(t, 429, events[0].UpstreamStatusCode)
	require.Equal(t, "previous attempt", events[0].Message)
}

func TestPublicGatewayRecentUpstreamRules(t *testing.T) {
	policy, err := CompilePublicGatewayErrorSettings(DefaultPublicGatewayErrorSettings())
	require.NoError(t, err)
	for _, tc := range []struct {
		status     int
		diagnostic string
		code       string
		output     int
	}{
		{400, `upstream returned 429 RESOURCE_EXHAUSTED: Resource has been exhausted`, "upstream_resource_exhausted", 503},
		{429, "resource exhausted", "upstream_resource_exhausted", 503},
		{429, "insufficient_user_quota: 用户额度不足, 剩余额度: 0", "upstream_balance_depleted", 503},
		{402, "用户额度不足", "upstream_balance_depleted", 503},
		{403, "余额不足", "upstream_balance_depleted", 503},
		{429, "The service is busy. Please retry in a moment.", "upstream_busy", 503},
		{429, "当前请求较多，请稍后重试。", "upstream_busy", 503},
		{429, "All credentials for model private-model are cooling down via provider kiro", "upstream_busy", 503},
		{503, "auth_unavailable: no auth available (providers=kiro; model=private-model)", "upstream_channels_unavailable", 503},
		{503, "No available channel for model private-model under group private-group", "upstream_channels_unavailable", 503},
		{503, "system cpu overloaded (current: 93.5%, threshold: 90%)", "upstream_cpu_overloaded", 503},
		{529, "system CPU overloaded", "upstream_cpu_overloaded", 503},
		{502, "Upstream HTTP/2 stream failed", "upstream_stream_interrupted", 502},
		{502, "Gemini upstream stream ended before completion", "upstream_stream_interrupted", 502},
		{522, "Connection timed out", "upstream_edge_timeout", 504},
		{524, "A timeout occurred", "upstream_edge_timeout", 504},
		{400, "This service has been disabled in this account", "upstream_account_unavailable", 502},
		{403, "This service has been disabled in this account", "upstream_account_unavailable", 502},
		{502, "terms of use violation", "upstream_account_unavailable", 502},
		{400, "account is suspended", "upstream_account_unavailable", 502},
		{403, "insufficient account balance", "upstream_balance_depleted", 503},
	} {
		t.Run(tc.diagnostic, func(t *testing.T) {
			got := policy.Classify(tc.status, tc.diagnostic)
			require.Equal(t, tc.code, got.Code)
			require.Equal(t, tc.output, got.Status)
			require.NotEmpty(t, got.RuleID)
			require.Contains(t, got.Message, "上游")
			require.NotContains(t, got.Message, "kiro")
			require.NotContains(t, got.Message, "private-")
			require.Empty(t, policy.Classify(418, tc.diagnostic).RuleID, "source status remains part of the match")
		})
	}
}

func TestPublicGatewayRecentRulesMatchMigration(t *testing.T) {
	raw, err := migrations.FS.ReadFile("298_public_gateway_error_recent_rules.sql")
	require.NoError(t, err)
	parts := strings.Split(string(raw), "$rules$")
	require.Len(t, parts, 3)
	var added []PublicGatewayErrorRule
	require.NoError(t, json.Unmarshal([]byte(parts[1]), &added))
	require.Len(t, added, 8)
	defaults := DefaultPublicGatewayErrorSettings()
	for _, rule := range added {
		found := false
		for _, candidate := range defaults.Rules {
			if candidate.ID == rule.ID {
				// Migration assigns priorities relative to the saved policy.
				candidate.Priority = 0
				require.Equal(t, candidate, rule)
				found = true
				break
			}
		}
		require.True(t, found, "missing default rule %s", rule.ID)
	}
}
