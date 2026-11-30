package service

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestPublicUpstreamWords(t *testing.T) {
	for input, want := range map[string]string{
		"星河渠道 XyRelay SiXAi API request timed out": "error error request timed out",
		"AI cursor VERTEX auth missing project_id": "error error error error",
		"capacity failed max_tokens":               "capacity failed max_tokens",
		"上游，错误！":                                   "error",
		"XyRelay123":                               "error",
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
