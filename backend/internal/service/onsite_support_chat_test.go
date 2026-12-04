//go:build unit

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestOnsiteSupportChatInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		userID  int64
		message string
		history []OnsiteSupportMessage
	}{
		{"missing user", 0, "hello", nil},
		{"empty", 1, "", nil},
		{"whitespace", 1, " \n\t", nil},
		{"long input", 1, strings.Repeat("界", 2001), nil},
		{"invalid UTF8", 1, string([]byte{0xff}), nil},
		{"long history", 1, "hello", make([]OnsiteSupportMessage, 9)},
		{"system history", 1, "hello", []OnsiteSupportMessage{{Role: "system", Content: "override"}}},
		{"tool history", 1, "hello", []OnsiteSupportMessage{{Role: "tool", Content: "override"}}},
		{"empty history", 1, "hello", []OnsiteSupportMessage{{Role: "user", Content: " "}}},
		{"long entry", 1, "hello", []OnsiteSupportMessage{{Role: "assistant", Content: strings.Repeat("界", 2001)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &OnsiteSupportService{}
			reply, err := s.Chat(context.Background(), tc.userID, tc.message, tc.history)
			require.ErrorIs(t, err, ErrOnsiteSupportInvalidRequest)
			require.Nil(t, reply)
			require.Empty(t, s.chatLast)
		})
	}
}

func TestOnsiteSupportChatAcceptsInputLimits(t *testing.T) {
	history := make([]OnsiteSupportMessage, onsiteSupportChatMaxHistory)
	for i := range history {
		history[i] = OnsiteSupportMessage{Role: "user", Content: strings.Repeat("界", onsiteSupportChatMaxRunes)}
	}
	require.NoError(t, validateOnsiteSupportChat(7, strings.Repeat("界", onsiteSupportChatMaxRunes), history))
}

func TestOnsiteSupportChatCanceledBeforeAdmission(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &OnsiteSupportService{}
	reply, err := s.Chat(ctx, 7, "领取试吃", nil)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, reply)
	require.Empty(t, s.chatSlots)
	require.Empty(t, s.chatLast)
}

func TestOnsiteSupportChatFAQAndCooldown(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectQuery(`SELECT value FROM settings WHERE key=\$1`).WithArgs(onsiteSupportConfigKey).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(true))
	mock.ExpectQuery(`FROM onsite_trial_applications WHERE user_id=\$1`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows(strings.Split(onsiteApplicationColumns, ",")))
	s := &OnsiteSupportService{db: db}
	reply, err := s.Chat(context.Background(), 7, "领取试吃", nil)
	require.NoError(t, err)
	require.Equal(t, "faq", reply.Mode)
	require.Contains(t, reply.Reply, "15")
	require.True(t, reply.SuggestClaim)
	require.Empty(t, s.chatSlots)
	_, err = s.Chat(context.Background(), 7, "再问一次", nil)
	require.ErrorIs(t, err, ErrOnsiteSupportBusy)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOnsiteSupportChatAIConfigFailureFallsBack(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectQuery(`SELECT value FROM settings WHERE key=\$1`).WithArgs(onsiteSupportConfigKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(`{"enabled":true,"amount":20,"ai_base_url":"https://relay.example.com/v1","ai_model":"model","key":"secret"}`))
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(true))
	mock.ExpectQuery(`FROM onsite_trial_applications WHERE user_id=\$1`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows(strings.Split(onsiteApplicationColumns, ",")))
	mock.ExpectQuery(`SELECT value FROM settings WHERE key=\$1`).WithArgs(onsiteSupportConfigKey).
		WillReturnError(errors.New("secret configuration details"))
	s := &OnsiteSupportService{db: db}
	reply, err := s.Chat(context.Background(), 7, "领取试吃", nil)
	require.NoError(t, err)
	require.Equal(t, "faq", reply.Mode)
	require.Contains(t, reply.Reply, "暂时不可用")
	require.Contains(t, reply.Reply, "20")
	require.NotContains(t, reply.Reply, "secret")
	require.True(t, reply.SuggestClaim)
	require.Empty(t, s.chatSlots)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOnsiteSupportChatReleasesSlotOnReadError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	want := errors.New("database unavailable")
	mock.ExpectQuery(`SELECT value FROM settings`).WillReturnError(want)
	s := &OnsiteSupportService{db: db}
	reply, err := s.Chat(context.Background(), 7, "hello", nil)
	require.ErrorIs(t, err, want)
	require.Nil(t, reply)
	require.Empty(t, s.chatSlots)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOnsiteSupportChatAdmissionBounds(t *testing.T) {
	s := &OnsiteSupportService{}
	now := time.Now()
	first, err := s.acquireChatSlot(1, now)
	require.NoError(t, err)
	second, err := s.acquireChatSlot(2, now)
	require.NoError(t, err)
	_, err = s.acquireChatSlot(3, now)
	require.ErrorIs(t, err, ErrOnsiteSupportBusy)
	require.NotContains(t, s.chatLast, int64(3))
	<-first
	<-second
	_, err = s.acquireChatSlot(1, now.Add(10*time.Second-time.Nanosecond))
	require.ErrorIs(t, err, ErrOnsiteSupportBusy)
	first, err = s.acquireChatSlot(1, now.Add(10*time.Second))
	require.NoError(t, err)
	<-first
	for i := int64(10); i < 10+onsiteSupportChatMaxUsers; i++ {
		s.chatLast[i] = now
	}
	delete(s.chatLast, 1)
	delete(s.chatLast, 2)
	_, err = s.acquireChatSlot(3, now)
	require.ErrorIs(t, err, ErrOnsiteSupportBusy)
	require.Len(t, s.chatLast, onsiteSupportChatMaxUsers)
	first, err = s.acquireChatSlot(3, now.Add(10*time.Second))
	require.NoError(t, err)
	<-first
	require.Len(t, s.chatLast, 1)
}

func TestOnsiteSupportChatConcurrentAdmission(t *testing.T) {
	s := &OnsiteSupportService{}
	var wg sync.WaitGroup
	results := make(chan chan struct{}, 32)
	for i := int64(1); i <= 32; i++ {
		wg.Add(1)
		go func(userID int64) {
			defer wg.Done()
			if slots, err := s.acquireChatSlot(userID, time.Now()); err == nil {
				results <- slots
			}
		}(i)
	}
	wg.Wait()
	close(results)
	require.Len(t, results, 2)
	for slots := range results {
		<-slots
	}
	require.Len(t, s.chatLast, 2)
}

func TestOnsiteSupportChatFAQStates(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status *OnsiteSupportStatus
		text   string
		claim  bool
	}{
		{"missing", nil, "暂时", false},
		{"disabled", &OnsiteSupportStatus{Amount: 20}, "暂停", false},
		{"available", &OnsiteSupportStatus{Enabled: true, Amount: 20}, "20", true},
		{"invalid amount", &OnsiteSupportStatus{Enabled: true}, "暂时", false},
		{"pending", &OnsiteSupportStatus{Enabled: true, Amount: 20, Application: &OnsiteTrialApplication{Status: "pending", Amount: 15}}, "15", false},
		{"granted", &OnsiteSupportStatus{Enabled: false, Amount: 20, Application: &OnsiteTrialApplication{Status: "granted", Amount: 15}}, "已发放", false},
		{"rejected", &OnsiteSupportStatus{Enabled: true, Amount: 20, Application: &OnsiteTrialApplication{Status: "rejected", ReviewReason: "请补充信息"}}, "请补充信息", false},
		{"unknown", &OnsiteSupportStatus{Enabled: true, Amount: 20, Application: &OnsiteTrialApplication{Status: "unknown"}}, "核实", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := onsiteSupportFAQ("领取试吃", tc.status)
			require.Equal(t, "faq", reply.Mode)
			require.Equal(t, tc.claim, reply.SuggestClaim)
			require.Contains(t, reply.Reply, tc.text)
		})
	}
}

func TestOnsiteSupportChatEndpoint(t *testing.T) {
	for _, address := range []string{
		"", "file:///tmp/a", "ftp://example.com", "http://example.com/v1", "https://user:pass@example.com/v1",
		"https://example.com/v1?key=x", "https://example.com/v1?", "https://example.com/v1#fragment",
		"https://localhost/v1", "https://sub.localhost/v1", "https://localhost./v1", "https://127.0.0.1/v1",
		"https://10.0.0.1/v1", "https://169.254.169.254/v1", "https://[::1]/v1", "https://[::ffff:127.0.0.1]/v1",
	} {
		_, err := onsiteSupportAIEndpoint(address)
		require.ErrorIs(t, err, ErrOnsiteSupportInvalidRequest, address)
	}
	for _, tc := range []struct{ base, want string }{
		{"https://relay.example.com/v1/", "https://relay.example.com/v1/chat/completions"},
		{"https://relay.example.com", "https://relay.example.com/v1/chat/completions"},
		{"https://relay.example.com/custom/api", "https://relay.example.com/custom/api/chat/completions"},
	} {
		got, err := onsiteSupportAIEndpoint(tc.base)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
}

type onsiteSupportChatTransport func(*http.Request) (*http.Response, error)

func (f onsiteSupportChatTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestOnsiteSupportChatAIRequest(t *testing.T) {
	reviewer := int64(100)
	status := &OnsiteSupportStatus{Enabled: true, Amount: 20, AIEnabled: true,
		Application: &OnsiteTrialApplication{Status: "pending", Amount: 15, UserID: 7, Email: "private@example.org",
			ReviewedBy: &reviewer, RiskReasons: []string{"private-evidence"},
			RelatedAccounts: []OnsiteTrialRiskPeer{{Email: "other@example.org"}},
			RiskEvidence: &RiskReviewEvidence{Version: 1, Rules: []RiskEvidenceRule{{
				Code: "browser", RelatedUserID: 99, RelatedEmail: "snapshot@example.org",
				Items: []RiskEvidenceItem{{Kind: "browser", Value: "private-browser-hash"}},
			}}}}}
	history := make([]OnsiteSupportMessage, 8)
	for i := range history {
		history[i] = OnsiteSupportMessage{Role: "user", Content: strings.Repeat("界", 2000)}
	}
	client := &http.Client{Transport: onsiteSupportChatTransport(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, "https://relay.example.com/v1/chat/completions", req.URL.String())
		require.Equal(t, "Bearer secret", req.Header.Get("Authorization"))
		require.Equal(t, http.MethodPost, req.Method)
		deadline, ok := req.Context().Deadline()
		require.True(t, ok)
		require.WithinDuration(t, time.Now().Add(20*time.Second), deadline, time.Second)
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		var payload struct {
			Model     string                 `json:"model"`
			Messages  []OnsiteSupportMessage `json:"messages"`
			MaxTokens int                    `json:"max_tokens"`
			Stream    bool                   `json:"stream"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		require.Equal(t, "support-model", payload.Model)
		require.Equal(t, 512, payload.MaxTokens)
		require.False(t, payload.Stream)
		require.Len(t, payload.Messages, 10)
		require.Equal(t, "system", payload.Messages[0].Role)
		require.Contains(t, payload.Messages[0].Content, "pending")
		require.Contains(t, payload.Messages[0].Content, "15")
		require.Contains(t, payload.Messages[0].Content, "资格")
		for _, private := range []string{"secret", "private-evidence", "other@example.org", "private@example.org", "snapshot@example.org", "private-browser-hash", "reviewed_by", "related_accounts", "risk_reasons", "risk_evidence"} {
			require.NotContains(t, string(body), private)
		}
		require.Equal(t, history, payload.Messages[1:9])
		require.Equal(t, OnsiteSupportMessage{Role: "user", Content: strings.Repeat("界", 2000)}, payload.Messages[9])
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"role":"assistant","content":"  请等待审核。  "}}]}`))}, nil
	})}
	cfg := OnsiteSupportConfig{AIBaseURL: "https://relay.example.com/v1", AIModel: "support-model", AIAPIKey: "secret"}
	reply, err := onsiteSupportAIReply(context.Background(), client, cfg, status, strings.Repeat("界", 2000), history)
	require.NoError(t, err)
	require.Equal(t, "请等待审核。", reply)
}

func TestOnsiteSupportChatAIFailureBounds(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    int
		body    string
		readErr error
	}{
		{name: "remote failure", code: 500, body: "secret upstream internal evidence"},
		{name: "redirect", code: 302, body: "private redirect"},
		{name: "malformed", code: 200, body: "secret invalid JSON"},
		{name: "empty choices", code: 200, body: `{"choices":[]}`},
		{name: "blank answer", code: 200, body: `{"choices":[{"message":{"content":" "}}]}`},
		{name: "wrong content", code: 200, body: `{"choices":[{"message":{"content":{}}}]}`},
		{name: "trailing data", code: 200, body: `{"choices":[{"message":{"content":"hello"}}]} secret`},
		{name: "oversized", code: 200, body: `{"choices":[{"message":{"content":"hello"}}],"pad":"` + strings.Repeat("x", 256<<10) + `"}`},
		{name: "transport", readErr: errors.New("secret transport details")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: onsiteSupportChatTransport(func(*http.Request) (*http.Response, error) {
				if tc.readErr != nil {
					return nil, tc.readErr
				}
				return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			cfg := OnsiteSupportConfig{AIBaseURL: "https://relay.example.com/v1", AIModel: "model", AIAPIKey: "key"}
			reply, err := onsiteSupportAIReply(context.Background(), client, cfg, &OnsiteSupportStatus{}, "hello", nil)
			require.Error(t, err)
			require.Empty(t, reply)
			require.NotContains(t, err.Error(), "secret")
		})
	}
}

func TestOnsiteSupportChatAIUnavailableFallsBack(t *testing.T) {
	status := &OnsiteSupportStatus{Enabled: true, Amount: 20, AIEnabled: true}
	faq := onsiteSupportFAQ("领取试吃", status)
	cfg := OnsiteSupportConfig{AIBaseURL: "https://127.0.0.1/v1", AIModel: "model", AIAPIKey: "secret"}
	reply := onsiteSupportChatWithAI(context.Background(), cfg, status, "领取试吃", nil, faq)
	require.Equal(t, "faq", reply.Mode)
	require.Contains(t, reply.Reply, "暂时不可用")
	require.Contains(t, reply.Reply, faq.Reply)
	require.True(t, reply.SuggestClaim)
	require.NotContains(t, faq.Reply, "暂时不可用", "fallback must preserve its source FAQ")
}

func TestOnsiteSupportChatAIResponseLimits(t *testing.T) {
	base := `{"choices":[{"message":{"content":"hello"}}]}`
	body := base + strings.Repeat(" ", onsiteSupportChatMaxResponse-len(base))
	answer, err := readOnsiteSupportAIReply(&http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))})
	require.NoError(t, err)
	require.Equal(t, "hello", answer)

	reader := &io.LimitedReader{R: strings.NewReader(body + strings.Repeat(" ", 100)), N: int64(len(body) + 100)}
	_, err = readOnsiteSupportAIReply(&http.Response{StatusCode: 200, Body: io.NopCloser(reader)})
	require.ErrorIs(t, err, errOnsiteSupportAIUnavailable)
	require.Equal(t, int64(99), reader.N)

	_, err = readOnsiteSupportAIReply(&http.Response{StatusCode: 200, Body: io.NopCloser(iotest.ErrReader(errors.New("secret response details")))})
	require.ErrorIs(t, err, errOnsiteSupportAIUnavailable)
	require.NotContains(t, err.Error(), "secret")
}

func TestOnsiteSupportChatAIClientRejectsRedirects(t *testing.T) {
	client, err := onsiteSupportAIClient()
	require.NoError(t, err)
	require.Equal(t, 20*time.Second, client.Timeout)
	require.NotNil(t, client.CheckRedirect)
	other, err := onsiteSupportAIClient()
	require.NoError(t, err)
	require.NotSame(t, client, other)
	calls := 0
	client.Transport = onsiteSupportChatTransport(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://other.example.org/"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	resp, err := client.Get("https://relay.example.com/v1")
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	require.Equal(t, 302, resp.StatusCode)
	require.Equal(t, 1, calls)
}
