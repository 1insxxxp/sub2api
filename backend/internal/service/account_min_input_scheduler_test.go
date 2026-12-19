//go:build unit

package service

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAccountMinimumInputWithRealGatewayScheduler(t *testing.T) {
	f := newLoadAwareRestrictionFixture(t, false, nil, nil)
	repo := f.svc.accountRepo.(*mockAccountRepoForPlatform)
	repo.accounts[0].Extra = map[string]any{"min_input_tokens": float64(100)}
	ctx := WithAccountInputRequest(f.ctx, []byte(`{"messages":[{"role":"user","content":"Hi"}]}`))
	result, err := f.svc.SelectAccountWithLoadAwareness(ctx, &f.groupID, "", "claude-fable-5-1", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), result.Account.ID)
	if result.ReleaseFunc != nil {
		result.ReleaseFunc()
	}
}

func TestAccountMaximumInputWithRealGatewayScheduler(t *testing.T) {
	f := newLoadAwareRestrictionFixture(t, false, nil, nil)
	repo := f.svc.accountRepo.(*mockAccountRepoForPlatform)
	repo.accounts[0].Extra = map[string]any{"max_input_tokens": 2}
	ctx := WithAccountInputRequest(f.ctx, []byte(`{"messages":[{"role":"user","content":"A long input with several words"}]}`))
	result, err := f.svc.SelectAccountWithLoadAwareness(ctx, &f.groupID, "", "claude-fable-5-1", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), result.Account.ID)
	if result.ReleaseFunc != nil {
		result.ReleaseFunc()
	}
}
