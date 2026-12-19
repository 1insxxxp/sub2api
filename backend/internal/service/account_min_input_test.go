package service

import (
	"bytes"
	"context"
	"mime/multipart"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinimumInputSelectionSkipsOnlyThisRequest(t *testing.T) {
	ctx := WithAccountInputEstimate(context.Background(), func(string) int { return 50 })
	a := &Account{ID: 1, Extra: map[string]any{"min_input_tokens": float64(100)}}
	b := &Account{ID: 2}
	released := 0
	seen := map[int64]struct{}{9: {}}
	result, err := selectWithMinimumInput(ctx, "gemini-4", seen, func(excluded map[int64]struct{}) (*AccountSelectionResult, error) {
		if _, ok := excluded[a.ID]; !ok {
			return &AccountSelectionResult{Account: a, ReleaseFunc: func() { released++ }}, nil
		}
		return &AccountSelectionResult{Account: b}, nil
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), result.Account.ID)
	require.Equal(t, 1, released)
	require.NotContains(t, seen, int64(1))
}

func TestMinimumInputExhaustionAndEquality(t *testing.T) {
	ctx := WithAccountInputEstimate(context.Background(), func(string) int { return 50 })
	a := &Account{ID: 1, Extra: map[string]any{"min_input_tokens": float64(51)}}
	_, err := selectWithMinimumInput(ctx, "m", nil, func(excluded map[int64]struct{}) (*AccountSelectionResult, error) {
		if _, ok := excluded[1]; ok {
			return nil, ErrNoAvailableAccounts
		}
		return &AccountSelectionResult{Account: a}, nil
	})
	require.ErrorIs(t, err, ErrMinimumInputNoAccount)
	a.Extra["min_input_tokens"] = float64(50)
	result, err := selectWithMinimumInput(ctx, "m", nil, func(map[int64]struct{}) (*AccountSelectionResult, error) {
		return &AccountSelectionResult{Account: a}, nil
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), result.Account.ID)
}

func TestMinimumInputRequestEstimate(t *testing.T) {
	short := WithAccountInputRequest(context.Background(), []byte(`{"contents":[{"role":"user","parts":[{"text":"Reply with exact word: PONG"}]}]}`))
	estimator, ok := short.Value(accountInputEstimateKey{}).(func(string) int)
	require.True(t, ok)
	require.Greater(t, estimator("gemini-4-argon"), 0)
	require.Less(t, estimator("gemini-4-argon"), 100)
	long := WithAccountInputRequest(context.Background(), []byte(`{"messages":[{"role":"user","content":"`+strings.Repeat("word ", 150)+`"}]}`))
	longEstimator, ok := long.Value(accountInputEstimateKey{}).(func(string) int)
	require.True(t, ok)
	require.Greater(t, longEstimator("gemini-4-argon"), 100)
}

func TestValidateAccountMinimumInput(t *testing.T) {
	for _, value := range []any{float64(-1), float64(1.5), "100", float64(10000001)} {
		require.Error(t, ValidateAccountMinimumInput(map[string]any{"min_input_tokens": value}))
	}
	for _, value := range []any{float64(0), float64(100), float64(10000000)} {
		require.NoError(t, ValidateAccountMinimumInput(map[string]any{"min_input_tokens": value}))
	}
}

func TestMinimumInputMultipartCountsPromptNotFile(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("prompt", strings.Repeat("word ", 120)))
	file, err := writer.CreateFormFile("image", "test.png")
	require.NoError(t, err)
	_, err = file.Write(bytes.Repeat([]byte("binary"), 10000))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	ctx := WithAccountInputRequestContentType(context.Background(), body.Bytes(), writer.FormDataContentType())
	estimator, ok := ctx.Value(accountInputEstimateKey{}).(func(string) int)
	require.True(t, ok)
	count := estimator("gpt-image-2")
	require.Greater(t, count, 100)
	require.Less(t, count, 500)
}

func TestMinimumInputOpenAIAdvancedCandidateFilter(t *testing.T) {
	ctx := WithAccountInputEstimate(context.Background(), func(string) int { return 49 })
	scheduler := &defaultOpenAIAccountScheduler{}
	account := &Account{ID: 1, Extra: map[string]any{"min_input_tokens": float64(50)}}
	compatible, reason := scheduler.isAccountRequestCompatibleReason(ctx, account, OpenAIAccountScheduleRequest{RequestedModel: "gpt-4o"})
	require.False(t, compatible)
	require.Equal(t, "minimum_input_tokens", reason)
}

func TestMinimumInputPromptAndToolsBothCount(t *testing.T) {
	plain := WithAccountInputRequest(context.Background(), []byte(`{"prompt":"hello world"}`))
	withTool := WithAccountInputRequest(context.Background(), []byte(`{"prompt":"hello world", "tools":[]}`))
	plainEstimator, ok := plain.Value(accountInputEstimateKey{}).(func(string) int)
	require.True(t, ok)
	toolEstimator, ok := withTool.Value(accountInputEstimateKey{}).(func(string) int)
	require.True(t, ok)
	plainCount := plainEstimator("gpt-image-2")
	combined := toolEstimator("gpt-image-2")
	require.Greater(t, plainCount, 0)
	require.Greater(t, combined, plainCount)
}

func TestMinimumInputValidationCoversAdminServiceEntries(t *testing.T) {
	admin := &adminServiceImpl{}
	invalid := map[string]any{"min_input_tokens": -1}
	_, err := admin.CreateAccount(context.Background(), &CreateAccountInput{Extra: invalid})
	require.ErrorIs(t, err, ErrInvalidMinimumInput)
	_, err = admin.UpdateAccount(context.Background(), 1, &UpdateAccountInput{Extra: invalid})
	require.ErrorIs(t, err, ErrInvalidMinimumInput)
	err = admin.UpdateAccountExtra(context.Background(), 1, invalid)
	require.ErrorIs(t, err, ErrInvalidMinimumInput)
	_, err = admin.BulkUpdateAccounts(context.Background(), &BulkUpdateAccountsInput{Extra: invalid})
	require.ErrorIs(t, err, ErrInvalidMinimumInput)
}
