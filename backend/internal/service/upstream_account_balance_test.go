package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"

	"github.com/stretchr/testify/require"
)

func TestUpstreamAccountBalanceParsesOnlySub2APIWallet(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		want   float64
		wallet bool
	}{
		{
			name:   "wallet",
			body:   `{"mode":"unrestricted","planName":"钱包余额","balance":4.25,"remaining":99,"unit":"USD"}`,
			want:   4.25,
			wallet: true,
		},
		{name: "zero wallet", body: `{"mode":"unrestricted","balance":0}`, wallet: true},
		{
			name: "subscription",
			body: `{"mode":"unrestricted","planName":"Gemini Ultra","remaining":10,"unit":"USD"}`,
		},
		{
			name: "key quota",
			body: `{"mode":"quota_limited","quota":{"limit":12,"used":8.25,"remaining":3.75,"unit":"USD"},"remaining":3.75,"balance":3.75,"unit":"USD"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSub2APIUsageBalance([]byte(tt.body))
			if !tt.wallet {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got.Balance)
			require.Equal(t, tt.want, *got.Balance)
			require.Equal(t, "wallet", got.Scope)
		})
	}
}

func TestUpstreamAccountBalanceDoesNotTreatMissingRemainingAsZero(t *testing.T) {
	_, err := parseSub2APIUsageBalance([]byte(`{"mode":"quota_limited","rate_limits":[{"window":"5h","remaining":2}]}`))
	require.Error(t, err)
}

type upstreamAccountBalanceTestRepo struct {
	mu      sync.Mutex
	account *Account
}

func (r *upstreamAccountBalanceTestRepo) GetByIDs(_ context.Context, ids []int64) ([]*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]*Account, 0, len(ids))
	for _, id := range ids {
		if r.account != nil && r.account.ID == id {
			result = append(result, cloneUpstreamBalanceTestAccount(r.account))
		}
	}
	return result, nil
}

func (r *upstreamAccountBalanceTestRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.account == nil || r.account.ID != id {
		return nil, ErrAccountNotFound
	}
	return cloneUpstreamBalanceTestAccount(r.account), nil
}

func (r *upstreamAccountBalanceTestRepo) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.account == nil || r.account.ID != id {
		return ErrAccountNotFound
	}
	if r.account.Extra == nil {
		r.account.Extra = make(map[string]any)
	}
	for key, value := range updates {
		r.account.Extra[key] = value
	}
	return nil
}

func cloneUpstreamBalanceTestAccount(account *Account) *Account {
	copy := *account
	if account.Extra != nil {
		copy.Extra = make(map[string]any, len(account.Extra))
		for key, value := range account.Extra {
			copy.Extra[key] = value
		}
	}
	return &copy
}

type upstreamAccountBalanceTestHTTP struct {
	client   *http.Client
	publicDo func(*http.Request, string, int64, int) (*http.Response, error)
}

func (h upstreamAccountBalanceTestHTTP) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return h.client.Do(req)
}

func (h upstreamAccountBalanceTestHTTP) DoWithTLS(req *http.Request, proxyURL string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return h.Do(req, proxyURL, accountID, concurrency)
}

func (h upstreamAccountBalanceTestHTTP) DoPublicHost(req *http.Request, proxyURL string, accountID int64, concurrency int) (*http.Response, error) {
	if h.publicDo != nil {
		return h.publicDo(req, proxyURL, accountID, concurrency)
	}
	return h.Do(req, proxyURL, accountID, concurrency)
}

func TestUpstreamAccountBalanceRefreshesAndCachesSnapshotWithoutCredentials(t *testing.T) {
	var requests atomic.Int64
	var publicHostsOnly atomic.Bool
	var safeTransportCalls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		require.Equal(t, "/v1/usage", r.URL.Path)
		require.Equal(t, "Bearer secret-upstream-key", r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, `{"mode":"unrestricted","balance":7.5,"unit":"USD"}`)
	}))
	defer server.Close()

	account := &Account{
		ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": server.URL, "api_key": "secret-upstream-key"},
	}
	repo := &upstreamAccountBalanceTestRepo{account: account}
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	httpUpstream := upstreamAccountBalanceTestHTTP{
		client: server.Client(),
		publicDo: func(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
			safeTransportCalls.Add(1)
			publicHostsOnly.Store(HTTPUpstreamPublicHostsOnly(req.Context()))
			return server.Client().Do(req)
		},
	}
	svc := NewUpstreamAccountBalanceService(repo, nil, httpUpstream, cfg)
	items, err := svc.RefreshAccounts(context.Background(), []int64{42}, false)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, UpstreamAccountBalanceOK, items[0].Snapshot.Status)
	require.Equal(t, 7.5, *items[0].Snapshot.Balance)
	require.True(t, publicHostsOnly.Load(), "balance probes must reject private or rebinding destinations")
	require.EqualValues(t, 1, safeTransportCalls.Load(), "balance probes must use a transport that pins validated addresses")
	require.NotContains(t, fmt.Sprint(repo.account.Extra), "secret-upstream-key")

	items, err = svc.RefreshAccounts(context.Background(), []int64{42}, false)
	require.NoError(t, err)
	require.Equal(t, 1, int(requests.Load()), "a fresh snapshot should prevent another upstream request")
	require.Equal(t, UpstreamAccountBalanceOK, items[0].Snapshot.Status)
}

func TestForceUpstreamAccountBalanceRefreshDoesNotJoinOrdinaryProbe(t *testing.T) {
	var requests atomic.Int64
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		started <- struct{}{}
		<-release
		_, _ = io.WriteString(w, `{"mode":"unrestricted","balance":7.5,"unit":"USD"}`)
	}))
	defer server.Close()

	account := &Account{
		ID: 45, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": server.URL, "api_key": "secret-upstream-key"},
	}
	repo := &upstreamAccountBalanceTestRepo{account: account}
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	svc := NewUpstreamAccountBalanceService(repo, nil, upstreamAccountBalanceTestHTTP{client: server.Client()}, cfg)

	ordinaryDone := make(chan error, 1)
	go func() {
		_, err := svc.RefreshAccounts(context.Background(), []int64{45}, false)
		ordinaryDone <- err
	}()
	<-started

	forcedDone := make(chan error, 1)
	go func() {
		_, err := svc.RefreshAccounts(context.Background(), []int64{45}, true)
		forcedDone <- err
	}()

	secondProbeStarted := false
	select {
	case <-started:
		secondProbeStarted = true
	case <-time.After(150 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-ordinaryDone)
	require.NoError(t, <-forcedDone)
	require.True(t, secondProbeStarted, "a forced refresh must not reuse an in-flight non-forced result")
	require.EqualValues(t, 2, requests.Load())
}

func TestUpstreamAccountBalanceAuthenticationFailureIsNotZero(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "secret internal upstream diagnostic", http.StatusForbidden)
	}))
	defer server.Close()

	account := &Account{
		ID: 43, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": server.URL, "api_key": "secret-upstream-key"},
	}
	repo := &upstreamAccountBalanceTestRepo{account: account}
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	svc := NewUpstreamAccountBalanceService(repo, nil, upstreamAccountBalanceTestHTTP{client: server.Client()}, cfg)
	items, err := svc.RefreshAccounts(context.Background(), []int64{43}, false)
	require.NoError(t, err)
	require.Equal(t, UpstreamAccountBalanceFailed, items[0].Snapshot.Status)
	require.Nil(t, items[0].Snapshot.Balance)
	require.NotContains(t, items[0].Snapshot.Error, "secret")
	require.NotContains(t, fmt.Sprint(repo.account.Extra), "secret-upstream-key")
}

func TestUpstreamAccountBalanceRejectsAmbiguousNewAPIBilling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/usage":
			http.NotFound(w, r)
		case "/v1/dashboard/billing/subscription":
			_, _ = io.WriteString(w, `{"has_payment_method":true,"hard_limit_usd":8}`)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	account := &Account{
		ID: 44, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": server.URL, "api_key": "secret-upstream-key"},
	}
	repo := &upstreamAccountBalanceTestRepo{account: account}
	cfg := &config.Config{}
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	svc := NewUpstreamAccountBalanceService(repo, nil, upstreamAccountBalanceTestHTTP{client: server.Client()}, cfg)
	svc.now = func() time.Time { return time.Date(2026, time.June, 14, 12, 0, 0, 0, time.UTC) }
	items, err := svc.RefreshAccounts(context.Background(), []int64{44}, true)
	require.NoError(t, err)
	require.Equal(t, UpstreamAccountBalanceUnsupported, items[0].Snapshot.Status)
	require.Nil(t, items[0].Snapshot.Balance)
}

func TestUpstreamAccountBalancePreservesGroupErrorsWithoutQueryingKeyQuota(t *testing.T) {
	const groupDenied = `{"error":{"message":"No permission to access group private-group (request id: private-id)"}}`
	for _, tc := range []struct {
		name, native, billing       string
		nativeStatus, billingStatus int
		wantError                   string
		wantCalls                   int
	}{
		{"deleted group", `{"code":"GROUP_DELETED","message":"sensitive"}`, "", 403, 0, "密钥所属的上游分组已删除", 1},
		{"denied group", "", groupDenied, 404, 403, "当前密钥无权访问上游分组", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				require.Equal(t, "Bearer sample-key", r.Header.Get("Authorization"))
				switch r.URL.Path {
				case "/relay/v1/usage":
					w.WriteHeader(tc.nativeStatus)
					_, _ = io.WriteString(w, tc.native)
				case "/relay/v1/dashboard/billing/subscription":
					w.WriteHeader(tc.billingStatus)
					_, _ = io.WriteString(w, tc.billing)
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			account := &Account{ID: 42, Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": server.URL + "/relay/v1/", "api_key": "sample-key"}}
			cfg := &config.Config{}
			cfg.Security.URLAllowlist.AllowInsecureHTTP = true
			svc := NewUpstreamAccountBalanceService(&upstreamAccountBalanceTestRepo{account: account}, nil, upstreamAccountBalanceTestHTTP{client: server.Client()}, cfg)
			items, err := svc.RefreshAccounts(context.Background(), []int64{42}, true)
			require.NoError(t, err)
			got := items[0].Snapshot
			require.NotNil(t, got)
			require.Equal(t, tc.wantError, got.Error)
			require.EqualValues(t, tc.wantCalls, calls.Load())
			require.Equal(t, UpstreamAccountBalanceFailed, got.Status)
			require.Nil(t, got.Balance)
		})
	}
}
