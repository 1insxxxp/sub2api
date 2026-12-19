package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountMaximumInputSelection(t *testing.T) {
	ctx := WithAccountInputEstimate(context.Background(), func(string) int { return 101 })
	a := &Account{ID: 1, Extra: map[string]any{"max_input_tokens": float64(100)}}
	b := &Account{ID: 2}
	released := false
	result, err := selectWithMinimumInput(ctx, "gemini", nil, func(excluded map[int64]struct{}) (*AccountSelectionResult, error) {
		if _, ok := excluded[1]; !ok {
			return &AccountSelectionResult{Account: a, ReleaseFunc: func() { released = true }}, nil
		}
		return &AccountSelectionResult{Account: b}, nil
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), result.Account.ID)
	require.True(t, released)
	require.True(t, AccountMeetsMinimumInput(WithAccountInputEstimate(context.Background(), func(string) int { return 100 }), a, "gemini"))
	require.True(t, AccountMeetsMinimumInput(ctx, b, "gemini"))
}

func TestAccountMaximumInputValidation(t *testing.T) {
	for _, v := range []any{-1, 1.5, "100", 10000001} {
		require.Error(t, ValidateAccountMinimumInput(map[string]any{"max_input_tokens": v}))
	}
	for _, v := range []any{0, 100, 10000000} {
		require.NoError(t, ValidateAccountMinimumInput(map[string]any{"max_input_tokens": v}))
	}
	require.Error(t, ValidateAccountMinimumInput(map[string]any{"min_input_tokens": 101, "max_input_tokens": 100}))
}

func TestMaximumInputAdvancedSchedulerExplainsLimit(t *testing.T) {
	ctx := WithAccountInputEstimate(context.Background(), func(string) int { return 101 })
	account := &Account{ID: 1, Extra: map[string]any{"max_input_tokens": 100}}
	compatible, reason := (&defaultOpenAIAccountScheduler{}).isAccountRequestCompatibleReason(ctx, account, OpenAIAccountScheduleRequest{RequestedModel: "gpt-4o"})
	require.False(t, compatible)
	require.Equal(t, "maximum_input_tokens", reason)
}
