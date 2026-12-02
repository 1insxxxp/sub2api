package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOnsiteSupportConfigValidation(t *testing.T) {
	cfg := defaultOnsiteSupportConfig()
	require.True(t, cfg.Enabled)
	require.Equal(t, 15, cfg.Amount)
	require.NoError(t, cfg.validate())
	for _, amount := range []int{0, -1, 1001} {
		cfg.Amount = amount
		require.Error(t, cfg.validate())
	}
	cfg.Amount = 20
	cfg.AIBaseURL = "https://relay.example.com/v1"
	cfg.AIModel = "support-model"
	cfg.AIAPIKey = "secret"
	require.NoError(t, cfg.validate())
	for _, address := range []string{"https://u:secret@example.com/v1", "file:///tmp/x", "https://example.com/v1?key=secret", "http://127.0.0.1:8080"} {
		cfg.AIBaseURL = address
		require.Error(t, cfg.validate(), address)
	}
}

func TestOnsiteSupportUserProjectionProtectsRiskEvidence(t *testing.T) {
	reviewer := int64(123)
	now := time.Now()
	app := &OnsiteTrialApplication{ID: 7, UserID: 8, Status: "rejected", Amount: 15,
		ReviewedBy: &reviewer, ReviewedAt: &now, ReviewReason: "请联系管理员复核",
		RiskReasons:     []string{"browser", "ip"},
		RelatedAccounts: []OnsiteTrialRiskPeer{{UserID: 99, Email: "other@qq.com"}}}
	result := app.public()
	data, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(data), "other@qq.com")
	require.NotContains(t, string(data), "risk_reasons")
	require.NotContains(t, string(data), "related_accounts")
	require.NotContains(t, string(data), "reviewed_by")
	require.Contains(t, string(data), "请联系管理员复核")
	require.Len(t, app.RelatedAccounts, 1, "projection must not mutate administrator evidence")
}

func TestOnsiteSupportQQIdentity(t *testing.T) {
	for _, email := range []string{"123456@qq.com", " 123456@QQ.COM "} {
		require.True(t, onsiteTrialQQIdentity(email), email)
	}
	for _, email := range []string{"alias@qq.com", "123456@gmail.com", "@qq.com", "12 34@qq.com", "123@qq.com.evil"} {
		require.False(t, onsiteTrialQQIdentity(email), email)
	}
}

func TestOnsiteSupportFAQUsesActualStateAndAmount(t *testing.T) {
	status := &OnsiteSupportStatus{Enabled: true, Amount: 20}
	answer := onsiteSupportFAQ("怎么领取试吃", status)
	require.Equal(t, "faq", answer.Mode)
	require.True(t, answer.SuggestClaim)
	require.Contains(t, answer.Reply, "20")
	status.Application = &OnsiteTrialApplication{Status: "pending", Amount: 15}
	answer = onsiteSupportFAQ("试吃呢", status)
	require.False(t, answer.SuggestClaim)
	require.Contains(t, answer.Reply, "审核")
	status.Application.Status = "granted"
	require.Contains(t, onsiteSupportFAQ("领取试吃", status).Reply, "已发放")
	status.Application.Status = "rejected"
	status.Application.ReviewReason = "请补充信息"
	require.Contains(t, onsiteSupportFAQ("领取试吃", status).Reply, "请补充信息")
	status.Application = nil
	status.Enabled = false
	require.False(t, onsiteSupportFAQ("领取试吃", status).SuggestClaim)
}
