package dto

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAccountFromServiceRedactsBalanceIdentityFingerprint(t *testing.T) {
	account := &service.Account{
		Extra: map[string]any{
			service.UpstreamAccountBalanceExtraKey: map[string]any{
				"status": "ok", "scope": "wallet", "balance": 1.25, "identity": "credential-derived-hash",
			},
		},
	}
	got := AccountFromServiceShallow(account)
	require.NotContains(t, got.Extra[service.UpstreamAccountBalanceExtraKey], "identity")
	require.NotContains(t, got.Extra[service.UpstreamAccountBalanceExtraKey], "credential-derived-hash")
	require.Contains(t, got.Extra[service.UpstreamAccountBalanceExtraKey], "balance")
}

func TestAccountFromServiceHidesLegacyNonWalletBalances(t *testing.T) {
	for _, scope := range []string{"key", "subscription", ""} {
		account := &service.Account{Extra: map[string]any{
			service.UpstreamAccountBalanceExtraKey: map[string]any{
				"status": "ok", "scope": scope, "balance": 1.25,
			},
		}}
		require.NotContains(t, AccountFromServiceShallow(account).Extra, service.UpstreamAccountBalanceExtraKey)
	}
}
