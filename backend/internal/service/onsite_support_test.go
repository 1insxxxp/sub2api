package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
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
		RelatedAccounts: []OnsiteTrialRiskPeer{{UserID: 99, Email: "other@qq.com"}},
		RiskEvidence: &RiskReviewEvidence{Version: 1, CapturedAt: now, Rules: []RiskEvidenceRule{{
			Code: "browser", RelatedUserID: 99, RelatedEmail: "snapshot@qq.com",
			Items: []RiskEvidenceItem{{Kind: "browser", Value: "private-browser-hash"}},
		}}}}
	result := app.public()
	data, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(data), "other@qq.com")
	require.NotContains(t, string(data), "risk_reasons")
	require.NotContains(t, string(data), "related_accounts")
	require.NotContains(t, string(data), "reviewed_by")
	require.NotContains(t, string(data), "risk_evidence")
	require.NotContains(t, string(data), "snapshot@qq.com")
	require.NotContains(t, string(data), "private-browser-hash")
	require.Contains(t, string(data), "请联系管理员复核")
	require.Len(t, app.RelatedAccounts, 1, "projection must not mutate administrator evidence")
	require.NotNil(t, app.RiskEvidence)
	require.Len(t, app.RiskEvidence.Rules, 1)
}

func TestOnsiteSupportReadApplicationEvidence(t *testing.T) {
	now := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		stored    string
		want      *RiskReviewEvidence
		wantError bool
	}{
		{name: "historical", stored: `{}`},
		{name: "version zero", stored: `{"version":0,"rules":[{"code":"browser"}]}`},
		{name: "snapshot", stored: `{"version":1,"captured_at":"2026-12-04T01:00:00Z","rules":[{"code":"browser","related_user_id":99,"items":[{"kind":"browser","value":"saved-browser"}]}]}`,
			want: &RiskReviewEvidence{Version: 1, CapturedAt: now, Rules: []RiskEvidenceRule{{Code: "browser", RelatedUserID: 99, Items: []RiskEvidenceItem{{Kind: "browser", Value: "saved-browser"}}}}}},
		{name: "invalid snapshot", stored: `broken`, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			mock.ExpectQuery(`FROM onsite_trial_applications WHERE id=\$1`).WithArgs(int64(1)).
				WillReturnRows(sqlmock.NewRows(strings.Split(onsiteApplicationColumns, ",")).AddRow(
					1, 7, "7@qq.com", "pending", 15, now, now, nil, nil, "", nil, false, `[]`, `[]`, tc.stored)).RowsWillBeClosed()
			app, err := readOnsiteApplication(context.Background(), db, "id=$1", int64(1))
			if tc.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, app.RiskEvidence)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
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
