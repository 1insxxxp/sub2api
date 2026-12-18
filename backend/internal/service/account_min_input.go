package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"sync"

	"github.com/tidwall/gjson"
)

type accountInputEstimateKey struct{}

var ErrInvalidMinimumInput = errors.New("min_input_tokens must be an integer from 0 to 10000000")

func ValidateAccountMinimumInput(extra map[string]any) error {
	raw, exists := extra["min_input_tokens"]
	if !exists {
		return nil
	}
	switch value := raw.(type) {
	case float64:
		if value >= 0 && value <= 10000000 && math.Trunc(value) == value {
			return nil
		}
	case int:
		if value >= 0 && value <= 10000000 {
			return nil
		}
	case int64:
		if value >= 0 && value <= 10000000 {
			return nil
		}
	}
	return ErrInvalidMinimumInput
}

var ErrMinimumInputNoAccount = errors.New("no account satisfies minimum estimated input tokens")

// WithAccountInputEstimate installs a request-local estimator. The callback must
// not retain the request body after the request completes.
func WithAccountInputEstimate(ctx context.Context, estimate func(string) int) context.Context {
	return context.WithValue(ctx, accountInputEstimateKey{}, estimate)
}

func accountMinimumInputTokens(account *Account) int {
	if account == nil {
		return 0
	}
	switch value := account.Extra["min_input_tokens"].(type) {
	case float64:
		if value > 0 && value <= 10000000 && math.Trunc(value) == value {
			return int(value)
		}
	case int:
		if value > 0 && value <= 10000000 {
			return value
		}
	case int64:
		if value > 0 && value <= 10000000 {
			return int(value)
		}
	}
	return 0
}

// AccountMeetsMinimumInput reports whether the request satisfies this account's
// configured estimated-input threshold.
func AccountMeetsMinimumInput(ctx context.Context, account *Account, model string) bool {
	minimum := accountMinimumInputTokens(account)
	if minimum == 0 || ctx == nil {
		return true
	}
	estimate, ok := ctx.Value(accountInputEstimateKey{}).(func(string) int)
	return !ok || estimate(model) >= minimum
}

func selectWithMinimumInput(ctx context.Context, model string, excluded map[int64]struct{}, selectAccount func(map[int64]struct{}) (*AccountSelectionResult, error)) (*AccountSelectionResult, error) {
	estimate, _ := ctx.Value(accountInputEstimateKey{}).(func(string) int)
	if estimate == nil {
		return selectAccount(excluded)
	}
	var skipped map[int64]struct{}
	for {
		ids := excluded
		if skipped != nil {
			ids = skipped
		}
		result, err := selectAccount(ids)
		if err != nil {
			if len(skipped) > 0 && errors.Is(err, ErrNoAvailableAccounts) {
				return nil, errors.Join(ErrMinimumInputNoAccount, err)
			}
			return result, err
		}
		if result == nil || result.Account == nil {
			return result, nil
		}
		if AccountMeetsMinimumInput(ctx, result.Account, model) {
			return result, nil
		}
		if result.ReleaseFunc != nil {
			result.ReleaseFunc()
		}
		if skipped == nil {
			skipped = make(map[int64]struct{}, len(excluded)+1)
			for id := range excluded {
				skipped[id] = struct{}{}
			}
		}
		if _, exists := skipped[result.Account.ID]; exists {
			return nil, ErrMinimumInputNoAccount
		}
		skipped[result.Account.ID] = struct{}{}
	}
}

// WithAccountInputRequest estimates inline input using the model's local BPE.
// Media payloads and remote references are excluded.
func WithAccountInputRequest(ctx context.Context, body []byte) context.Context {
	return WithAccountInputRequestContentType(ctx, body, "application/json")
}

// WithAccountInputRequestContentType also extracts text prompts from multipart
// image requests without treating binary files as text.
func WithAccountInputRequestContentType(ctx context.Context, body []byte, contentType string) context.Context {
	if mediaType, params, err := mime.ParseMediaType(contentType); err == nil && mediaType == "multipart/form-data" {
		var prompt string
		reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
		for {
			part, err := reader.NextPart()
			if err != nil {
				break
			}
			if part.FormName() == "prompt" && part.FileName() == "" {
				value, err := io.ReadAll(part)
				if err == nil {
					prompt = string(value)
				}
			}
			part.Close()
		}
		// The callback retains only the prompt, never a copy of uploaded files.
		body = nil
		return WithAccountInputEstimate(ctx, func(model string) int {
			codec, err := openAIInputTokensCodecForModel(model)
			if err != nil {
				return 0
			}
			count, _ := countInflightText(codec, prompt)
			return count
		})
	}
	var mu sync.Mutex
	cache := map[string]int{}
	// Request contexts may be retained by asynchronous settlement. Release the
	// original body on cancellation, even when no account needed an estimate.
	if ctx.Done() != nil {
		context.AfterFunc(ctx, func() {
			mu.Lock()
			body = nil
			mu.Unlock()
		})
	}
	return WithAccountInputEstimate(ctx, func(model string) int {
		mu.Lock()
		defer mu.Unlock()
		if value, ok := cache[model]; ok {
			return value
		}
		count, _ := estimateInflightInputTokens(model, body)
		// Generation endpoints may use top-level prompt or text fields.
		for _, field := range []string{"prompt", "text"} {
			if value := gjson.GetBytes(body, field); value.Type == gjson.String {
				if codec, err := openAIInputTokensCodecForModel(model); err == nil {
					textCount, _ := countInflightText(codec, value.String())
					count += textCount
				}
			}
		}
		cache[model] = count
		return count
	})
}
