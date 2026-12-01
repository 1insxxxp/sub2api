package service

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestPublicUpstreamWords(t *testing.T) {
	for input, want := range map[string]string{
		"星河渠道 XyRelay SiXAi API request timed out":                         "error error request timed out",
		"AI cursor VERTEX auth missing project_id":                         "error error error error",
		"capacity failed max_tokens":                                       "capacity failed max_tokens",
		"上游，错误！":                                                           "error",
		"XyRelay123":                                                       "error",
		"The requested model is unavailable on this account":               "The requested model is unavailable on this account",
		"Model not found; inspect [upstream-url]":                          "Model not found; inspect [upstream-url]",
		"Rate limit reached for gpt-5.4":                                   "Rate limit reached for gpt-5.4",
		"中文🙂🚨👨‍💻❤️ request failed ✅":                                       "request failed",
		"kiro cursor vertex aistudio vet debin antigravity sixai api ai":   "error error error error error error error error error error",
		"UnknownBrand.com: invalid thinking.budget_tokens":                 "error: invalid thinking.budget_tokens",
		"temperature must be between 0 and 2; max_tokens must be positive": "temperature must be between 0 and 2; max_tokens must be positive",
	} {
		if got := PublicUpstreamMessage(input); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestPublicUpstreamWordsOnStreamError(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"status":"failed","error":{"code":"invalid_value","param":"input[2]","message":"星河 XyRelay Cursor API timeout"}}}`)
	got, changed := sanitizeOpenAIResponseFailedEventForClient(payload, "response.failed", false)
	if !changed || gjson.GetBytes(got, "response.error.message").String() != "error error timeout" ||
		gjson.GetBytes(got, "response.error.param").String() != "input[2]" ||
		gjson.GetBytes(got, "response.error.code").String() != "invalid_value" {
		t.Fatalf("unexpected payload: %s", got)
	}
}

func TestPublicUpstreamBodyPreservesReasonCodes(t *testing.T) {
	input := []byte(`{"error":{"message":"sixai quota exhausted","details":[{"reason":"MODEL_CAPACITY_EXHAUSTED"},{"reason":"sixai request failed"}]}}`)
	got := publicUpstreamBody(input)
	if gjson.GetBytes(got, "error.message").String() != "error quota exhausted" ||
		gjson.GetBytes(got, "error.details.0.reason").String() != "MODEL_CAPACITY_EXHAUSTED" ||
		gjson.GetBytes(got, "error.details.1.reason").String() != "error request failed" {
		t.Fatalf("unexpected payload: %s", got)
	}
}
