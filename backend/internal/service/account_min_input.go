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
type accountInputMaximumEstimateKey struct{}

var ErrInvalidMinimumInput = errors.New("input limits must be integers from 0 to 10000000 with minimum no greater than maximum")

func ValidateAccountMinimumInput(extra map[string]any) error {
	var bounds [2]int
	for i, key := range []string{"min_input_tokens", "max_input_tokens"} {
		raw, exists := extra[key]
		if !exists {
			continue
		}
		var v float64
		switch value := raw.(type) {
		case float64:
			v = value
		case int:
			v = float64(value)
		case int64:
			v = float64(value)
		default:
			return ErrInvalidMinimumInput
		}
		if v < 0 || v > 10000000 || math.Trunc(v) != v {
			return ErrInvalidMinimumInput
		}
		bounds[i] = int(v)
	}
	if bounds[0] > 0 && bounds[1] > 0 && bounds[0] > bounds[1] {
		return ErrInvalidMinimumInput
	}
	return nil
}

func validateAccountInputLimitUpdate(existing, updates map[string]any) error {
	_, hasMin := updates["min_input_tokens"]
	_, hasMax := updates["max_input_tokens"]
	if !hasMin && !hasMax {
		return nil
	}
	effective := map[string]any{}
	for _, key := range []string{"min_input_tokens", "max_input_tokens"} {
		if value, ok := updates[key]; ok {
			effective[key] = value
		} else if value, ok := existing[key]; ok {
			effective[key] = value
		}
	}
	return ValidateAccountMinimumInput(effective)
}

var ErrMinimumInputNoAccount = errors.New("no account satisfies estimated input token limits")

// WithAccountInputEstimate installs a request-local estimator. The callback must
// not retain the request body after the request completes.
func WithAccountInputEstimate(ctx context.Context, estimate func(string) int) context.Context {
	return context.WithValue(ctx, accountInputEstimateKey{}, estimate)
}

func accountInputLimitTokens(account *Account, key string) int {
	if account == nil {
		return 0
	}
	switch value := account.Extra[key].(type) {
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

// AccountMeetsMinimumInput reports whether the request satisfies the account's
// configured estimated-input bounds.
func AccountMeetsMinimumInput(ctx context.Context, account *Account, model string) bool {
	return accountInputLimitReason(ctx, account, model) == ""
}

// AccountInputLimitReason identifies which configured bound a request exceeds.
func AccountInputLimitReason(ctx context.Context, account *Account, model string) string {
	return accountInputLimitReason(ctx, account, model)
}

func accountInputLimitReason(ctx context.Context, account *Account, model string) string {
	minimum := accountInputLimitTokens(account, "min_input_tokens")
	maximum := accountInputLimitTokens(account, "max_input_tokens")
	if (minimum == 0 && maximum == 0) || ctx == nil {
		return ""
	}
	estimate, ok := ctx.Value(accountInputEstimateKey{}).(func(string) int)
	if !ok {
		return ""
	}
	count := estimate(model)
	if minimum > 0 && count < minimum {
		return "minimum_input_tokens"
	}
	if maxEstimate, ok := ctx.Value(accountInputMaximumEstimateKey{}).(func(string) int); ok {
		count = maxEstimate(model)
	}
	if maximum > 0 && count > maximum {
		return "maximum_input_tokens"
	}
	return ""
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
			_ = part.Close()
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
