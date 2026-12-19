//go:build unit

package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMaximumInputPartialUpdateValidatesEffectiveBounds(t *testing.T) {
	for _, bulk := range []bool{false, true} {
		repo := &longContextBillingRepoStub{account: &Account{ID: 1, Extra: map[string]any{"min_input_tokens": 200}}}
		svc := &adminServiceImpl{accountRepo: repo}
		if bulk {
			_, err := svc.BulkUpdateAccounts(context.Background(), &BulkUpdateAccountsInput{AccountIDs: []int64{1}, Extra: map[string]any{"max_input_tokens": 100}})
			require.Error(t, err)
			require.Zero(t, repo.bulkUpdateCalls)
		} else {
			err := svc.UpdateAccountExtra(context.Background(), 1, map[string]any{"max_input_tokens": 100})
			require.Error(t, err)
			require.Zero(t, repo.updateExtraCalls)
		}
	}
}
