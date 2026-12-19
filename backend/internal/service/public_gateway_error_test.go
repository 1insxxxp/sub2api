package service

import (
	"strings"
	"testing"
)

func TestPublicGatewayErrorClassification(t *testing.T) {
	cases := []struct {
		status  int
		input   string
		want    int
		message string
	}{
		{400, "antigravity auth missing project_id: http 403", 502, "service unavailable"},
		{400, "This service has been disabled in this account", 502, "service unavailable"},
		{400, "一次最多支持 3 张图片，请减少后重试。", 400, "too many images"},
		{400, "UNSUPPORTED_CONTENT_TYPE", 400, "unsupported content type"},
		{400, "invalid_schema", 400, "invalid tool request"},
		{401, "invalid authentication credentials", 502, "upstream authentication failed"},
		{402, "prepayment credits are depleted", 502, "upstream quota exhausted"},
		{403, "Upstream access forbidden", 502, "upstream access denied"},
		{403, "Insufficient account balance", 502, "upstream insufficient balance"},
		{404, "Model alpha is not supported by any configured account", 404, "model not found"},
		{413, "REQUEST_TOO_LARGE", 413, "request too large"},
		{422, "Request failed. status_code=422", 422, "invalid request"},
		{429, "Upstream rate limit exceeded", 429, "rate limit exceeded"},
		{429, "Concurrency limit exceeded", 429, "concurrency limit exceeded"},
		{429, "Service temporarily unavailable at vendor.invalid", 503, "service overloaded"},
		{500, "当前无可用凭证", 502, "no available credentials"},
		{502, "NATIVE_TURN_TIMEOUT", 504, "response timeout"},
		{502, "Upstream inference interrupted", 502, "upstream request failed"},
		{503, "No available accounts", 503, "no available resources"},
		{503, "The service is temporarily unavailable.", 503, "no available resources"},
		{503, "Service temporarily unavailable", 503, "service overloaded"},
		{504, "The model did not respond in time", 504, "model response timeout"},
		{524, "Recovered upstream error 524", 504, "upstream connection timeout"},
		{400, "max_tokens must be greater than thinking.budget_tokens", 400, "invalid request: max_tokens must be greater than thinking.budget_tokens"},
		{400, "", 400, "invalid request"},
		{500, "UNSUPPORTED_CONTENT_TYPE", 502, "request failed"},
	}
	for _, c := range cases {
		got := ClassifyPublicGatewayError(c.status, c.input)
		if got.Status != c.want || got.Message != c.message {
			t.Errorf("%d %q: got %+v, want %d %q", c.status, c.input, got, c.want, c.message)
		}
	}
}

func TestPublicGatewayBadRequestDiagnosticPrivacy(t *testing.T) {
	raw := `Invalid input[8].tools[1].parameters; Vertex https://private.invalid/path?key=privateKey; api_key=privateSecret; request_body={"messages":[{"content":"PRIVATE_CHAT"}]}`
	got := ClassifyPublicGatewayError(400, raw)
	if !strings.Contains(got.Message, "input[8].tools[1].parameters") {
		t.Fatalf("lost request diagnostic: %s", got.Message)
	}
	for _, secret := range []string{"Vertex", "private.invalid", "privateKey", "privateSecret", "PRIVATE_CHAT"} {
		if strings.Contains(got.Message, secret) {
			t.Fatalf("leaked %q: %s", secret, got.Message)
		}
	}
	if got := ClassifyPublicGatewayError(400, strings.Repeat("长", 3000)); len([]rune(got.Message)) > 2048 {
		t.Fatal("unbounded public diagnostic")
	}
}

func TestPublicGatewayBadRequestFallbackConfiguration(t *testing.T) {
	settings := DefaultPublicGatewayErrorSettings()
	settings.BadRequestFallback.Message = "请检查请求"
	policy, err := CompilePublicGatewayErrorSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	if got := policy.Classify(400, "temperature must be between 0 and 2"); got.Message != "invalid request: temperature must be between 0 and 2" {
		t.Fatalf("lost configured prefix or diagnostic: %+v", got)
	}
	settings.BadRequestFallback.Status = 409
	policy, err = CompilePublicGatewayErrorSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	if got := policy.Classify(400, "temperature out of range"); got.Status != 409 || got.Message != "invalid request" {
		t.Fatalf("changed explicit status override: %+v", got)
	}
}

func TestPublicGatewayBadRequestUserHistory(t *testing.T) {
	entry := &OpsErrorLog{StatusCode: 400, Phase: "upstream", Type: "invalid_request_error", Message: "max_tokens must be positive; api_key=privateSecret"}
	for _, message := range []string{
		ToUserErrorRequest(entry).Message,
		ToUserErrorRequestDetail(&OpsErrorLogDetail{OpsErrorLog: *entry, UpstreamErrorMessage: entry.Message}).Message,
	} {
		if !strings.Contains(message, "max_tokens must be positive") || strings.Contains(message, "privateSecret") {
			t.Fatalf("invalid user-visible diagnostic: %s", message)
		}
	}
}

func TestPublicGatewayErrorEvent(t *testing.T) {
	payload := []byte(`{"type":"response.failed","sequence_number":9,"response":{"id":"resp_1","error":{"message":"antigravity auth missing project_id","vendor":"hidden"},"model":"secret-provider"}}`)
	got, ok := PublicGatewayErrorEvent("", payload)
	if !ok || strings.Contains(string(got), "antigravity") || strings.Contains(string(got), "secret-provider") || !strings.Contains(string(got), "service_unavailable") || strings.Contains(string(got), "resp_1") {
		t.Fatalf("%s", got)
	}
	success := []byte(`{"type":"response.output_text.delta","delta":"vendor.invalid"}`)
	if _, ok := PublicGatewayErrorEvent("", success); ok {
		t.Fatal("success classified as error")
	}
}
