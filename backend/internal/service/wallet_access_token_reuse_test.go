package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type walletAccessTokenReuseStub struct {
	upstreamBillingProbeAccountRepo
	token string
	found bool
	err   error
	calls int
}

func (r *walletAccessTokenReuseStub) FindReusableWalletAccessToken(context.Context, string) (string, bool, error) {
	r.calls++
	return r.token, r.found, r.err
}

func TestCreateAccountInheritsWalletAccessTokenWhenMissing(t *testing.T) {
	repo := &walletAccessTokenReuseStub{token: "saved-wallet-token", found: true}
	svc := &adminServiceImpl{accountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name: "imported account", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials:          map[string]any{"base_url": "HTTPS://Example.com/v1/", "api_key": "model-key", "wallet_access_token": "  "},
		SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	require.Equal(t, "saved-wallet-token", created.Credentials[walletAccessTokenCredentialKey])
	require.Equal(t, 1, repo.calls)
}

func TestCreateAccountKeepsExplicitWalletToken(t *testing.T) {
	repo := &walletAccessTokenReuseStub{token: "saved-wallet-token", found: true}
	svc := &adminServiceImpl{accountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name: "imported account", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials:          map[string]any{"base_url": "https://example.com/v1", "wallet_access_token": "new-wallet-token"},
		SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	require.Equal(t, "new-wallet-token", created.Credentials[walletAccessTokenCredentialKey])
	require.Zero(t, repo.calls)
}

func TestCreateAccountDoesNotInheritWalletTokenForOtherCredentialTypes(t *testing.T) {
	repo := &walletAccessTokenReuseStub{token: "saved-wallet-token", found: true}
	svc := &adminServiceImpl{accountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name: "oauth account", Platform: PlatformOpenAI, Type: AccountTypeOAuth,
		Credentials:          map[string]any{"base_url": "https://example.com/v1"},
		SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	require.NotContains(t, created.Credentials, walletAccessTokenCredentialKey)
	require.Zero(t, repo.calls)
}

func TestCreateAccountFailsClosedWhenWalletTokenLookupFails(t *testing.T) {
	repo := &walletAccessTokenReuseStub{err: errors.New("lookup failed")}
	svc := &adminServiceImpl{accountRepo: repo}

	_, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name: "imported account", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials:          map[string]any{"base_url": "https://example.com/v1"},
		SkipDefaultGroupBind: true,
	})
	require.ErrorContains(t, err, "lookup failed")
	require.Equal(t, 1, repo.calls)
}
