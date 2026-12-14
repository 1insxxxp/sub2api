package service

import (
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestPublicErrorCleaningAcrossOutputs(t *testing.T) {
	raw := "渠道异常🚨🙂 SixAI XyRelay vendor.invalid: max_tokens must be positive"
	settings := DefaultPublicGatewayErrorSettings()
	for _, format := range []string{"http", "sse", "responses", "gemini"} {
		t.Run(format, func(t *testing.T) {
			result, err := PreviewPublicGatewayError(settings, 400, raw, format)
			if err != nil {
				t.Fatal(err)
			}
			message := gjson.GetBytes(result.Payload, "error.message").String()
			if format == "responses" {
				message = gjson.GetBytes(result.Payload, "response.error.message").String()
			}
			assertCleanPublicError(t, strings.TrimPrefix(message, "参数异常: "))
			if !strings.Contains(message, "max_tokens must be positive") {
				t.Fatal(message)
			}
		})
	}
	entry := &OpsErrorLog{StatusCode: 400, Phase: "upstream", Type: "invalid_request_error", Message: raw}
	assertCleanPublicError(t, strings.TrimPrefix(ToUserErrorRequest(entry).Message, "参数异常: "))
	assertCleanPublicError(t, strings.TrimPrefix(ToUserErrorRequestDetail(&OpsErrorLogDetail{OpsErrorLog: *entry, UpstreamErrorMessage: raw}).Message, "参数异常: "))
	if entry.Message != raw {
		t.Fatal("modified administrator diagnostic")
	}
}

func TestPublicErrorCleaningMappedAndLocal(t *testing.T) {
	settings := DefaultPublicGatewayErrorSettings()
	settings.Rules = []PublicGatewayErrorRule{{ID: "test", Name: "cleaning", Enabled: true, Pattern: "test", Status: 429, Code: "rate_limit_exceeded", Message: "品牌渠道🚨 XyRelay rate limit exceeded"}}
	p, err := CompilePublicGatewayErrorSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Classify(429, "test").Message; got != "品牌渠道 rate limit exceeded" {
		t.Fatal(got)
	}
	if settings.Rules[0].Message != "品牌渠道🚨 XyRelay rate limit exceeded" {
		t.Fatal("modified administrator settings")
	}
	for _, code := range []string{"INVALID_API_KEY", "INSUFFICIENT_BALANCE"} {
		status := 401
		if code == "INSUFFICIENT_BALANCE" {
			status = 402
		}
		got, ok := PublicLocalGatewayError(status, code, "原始错误🚨")
		if !ok {
			t.Fatal("lost local error")
		}
		assertCleanPublicError(t, got.Message)
	}
	if got := ClassifyPublicGatewayError(400, "全部中文🚨").Message; got != "参数异常" {
		t.Fatal(got)
	}
	long := ClassifyPublicGatewayError(400, strings.Repeat("invalid input ", 300)).Message
	assertCleanPublicError(t, strings.TrimPrefix(long, "参数异常: "))
	if len([]rune(long)) != 2048 || !strings.HasSuffix(long, "...") {
		t.Fatalf("invalid truncation: %d", len([]rune(long)))
	}
}

func assertCleanPublicError(t *testing.T, message string) {
	t.Helper()
	if message == "" {
		t.Fatal("empty public error")
	}
	for _, r := range message {
		if r > 127 || r < 32 {
			t.Fatalf("non-ASCII prose: %q", message)
		}
	}
	for _, word := range []string{"SixAI", "XyRelay", "vendor.invalid"} {
		if strings.Contains(message, word) {
			t.Fatalf("leaked %s: %s", word, message)
		}
	}
}
