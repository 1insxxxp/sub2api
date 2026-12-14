package service

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/googleapi"
	"github.com/tidwall/gjson"
)

type PublicGatewayError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

var publicGatewayErrorRules = []struct {
	upstreamStatuses []int
	pattern          *regexp.Regexp
	status           int
	code, message    string
}{
	{[]int{400, 403, 502}, regexp.MustCompile(`(?i)(?:service has been disabled in this account|terms of use violation|account (?:is )?(?:disabled|suspended|deactivated))`), 502, "upstream_account_unavailable", "上游账号暂不可用，请稍后重试或联系支持。"},
	{[]int{400}, regexp.MustCompile(`(?i)(?:auth missing project_id|service has been disabled in this account)`), 502, "service_unavailable", "上游凭证或项目异常"},
	{[]int{400}, regexp.MustCompile(`(?i)(?:一次最多支持\s*3\s*张图片)`), 400, "too_many_images", "图片数量错误"},
	{[]int{400}, regexp.MustCompile(`(?i)(?:unsupported_content_type|unsupported content type)`), 400, "unsupported_content_type", "内容类型不支持"},
	{[]int{400}, regexp.MustCompile(`(?i)(?:thought.?signature|invalid_schema|invalid tool (input|schema|arguments?)|工具参数错误)`), 400, "invalid_tool_request", "工具或请求结构错误"},
	{[]int{401}, regexp.MustCompile(`(?i)(?:invalid authentication credentials)`), 502, "upstream_authentication_failed", "上游认证失败"},
	{[]int{402}, regexp.MustCompile(`(?i)(?:prepayment credits are depleted)`), 502, "upstream_quota_exhausted", "上游额度耗尽"},
	{[]int{402, 403, 429}, regexp.MustCompile(`(?i)(?:insufficient_user_quota|insufficient (?:account )?balance|用户额度不足|余额不足|quota (?:is )?(?:exhausted|depleted))`), 503, "upstream_balance_depleted", "上游可用额度不足，请稍后重试或联系支持。"},
	{[]int{403}, regexp.MustCompile(`(?i)(?:insufficient (account )?balance)`), 502, "upstream_insufficient_balance", "余额不足"},
	{[]int{403}, regexp.MustCompile(`(?i)(?:upstream access forbidden)`), 502, "upstream_access_denied", "上游访问被拒绝"},
	{[]int{404}, regexp.MustCompile(`(?i)(?:model .{0,160}(is not supported by any configured account|is not available for this group)|model_not_found)`), 404, "model_not_found", "模型不可用"},
	{[]int{413}, regexp.MustCompile(`(?i)(?:request_too_large|request body is too large)`), 413, "request_too_large", "请求体过大"},
	{[]int{422}, regexp.MustCompile(`(?i)(?:request failed\. status_code=422)`), 422, "invalid_request", "请求参数错误"},
	{[]int{429}, regexp.MustCompile(`(?i)(?:concurrency limit exceeded|排队的请求已达上限)`), 429, "concurrency_limit_exceeded", "并发超限"},
	{[]int{429}, regexp.MustCompile(`(?i)(?:rate limit exceeded|rate_limit_exceeded)`), 429, "rate_limit_exceeded", "上游限流"},
	{[]int{503}, regexp.MustCompile(`(?i)(?:no available accounts|the service is temporarily unavailable|没有可用的上游资源)`), 503, "no_available_resources", "没有可用上游资源"},
	{[]int{429, 503}, regexp.MustCompile(`(?i)(?:service temporarily unavailable)`), 503, "service_overloaded", "服务繁忙"},
	{[]int{500}, regexp.MustCompile(`(?i)(?:当前无可用凭证)`), 502, "no_available_credentials", "没有可用凭证"},
	{[]int{500, 502}, regexp.MustCompile(`(?i)(?:upstream timeout|native_turn_timeout)`), 504, "response_timeout", "上游响应超时"},
	{[]int{502}, regexp.MustCompile(`(?i)(?:upstream inference interrupted|recovered upstream error 502)`), 502, "upstream_request_failed", "上游请求失败"},
	{[]int{504}, regexp.MustCompile(`(?i)(?:the model did not respond in time)`), 504, "model_response_timeout", "模型响应超时"},
	{[]int{524}, regexp.MustCompile(`(?i)(?:recovered upstream error 524)`), 504, "upstream_connection_timeout", "上游连接超时"},
	{[]int{400, 403, 422, 451, 502}, regexp.MustCompile(`(?i)(?:cyber_policy|content_policy_violation|请求触发敏感词拦截)`), 403, "content_policy_violation", "请求触发内容限制，请修改提示词后重试。"},
	{[]int{400, 429}, regexp.MustCompile(`(?i)(?:resource(?: has been)? exhausted|resource_exhausted)`), 503, "upstream_resource_exhausted", "上游资源不足或触发配额限制，请稍后重试。"},
	{[]int{429}, regexp.MustCompile(`(?i)(?:service is busy|当前请求较多|all credentials .{0,256}cooling down)`), 503, "upstream_busy", "上游当前请求较多，请稍后重试。"},
	{[]int{503}, regexp.MustCompile(`(?i)(?:no available channels?|auth_unavailable|no (?:auth|credentials) available)`), 503, "upstream_channels_unavailable", "上游暂无可用服务，请稍后重试。"},
	{[]int{503, 529}, regexp.MustCompile(`(?i)(?:system cpu overloaded|cpu (?:is )?overloaded)`), 503, "upstream_cpu_overloaded", "上游服务负载过高，请稍后重试。"},
	{[]int{502}, regexp.MustCompile(`(?i)(?:http/2 stream (?:failed|error)|stream ended before completion|incomplete_stream)`), 502, "upstream_stream_interrupted", "上游生成中断，请重试。如持续出现，请联系支持。"},
	{[]int{522, 524}, regexp.MustCompile(`(?i)(?:time.?out|timed out|error code[:= ]+(?:522|524))`), 504, "upstream_edge_timeout", "上游连接超时，请稍后重试。"},
}

func ClassifyPublicGatewayError(status int, diagnostic string) PublicGatewayError {
	return defaultPublicGatewayErrorPolicy.Classify(status, diagnostic).PublicGatewayError
}

func (e PublicGatewayError) Type() string {
	switch e.Status {
	case 400, 404, 413, 422:
		return "invalid_request_error"
	case 403:
		return "permission_error"
	case 429:
		return "rate_limit_error"
	case 503:
		return "overloaded_error"
	default:
		return "api_error"
	}
}

// PublicGatewayErrorEvent rebuilds protocol error events from fixed public fields.
func PublicGatewayErrorEvent(eventName string, payload []byte, upstreamStatus ...int) ([]byte, bool) {
	return publicGatewayErrorEvent(eventName, payload, nil, upstreamStatus...)
}

func PublicGatewayErrorEventContext(ctx context.Context, eventName string, payload []byte, upstreamStatus ...int) ([]byte, bool) {
	status := 0
	if len(upstreamStatus) > 0 {
		status = upstreamStatus[0]
	}
	return PublicGatewayErrorEventWithUpstreamContext(ctx, eventName, payload, status, "")
}

// Preserve the original failure for matching after a protocol adapter has
// replaced its diagnostic or status. Only the configured public fields leave here.
func PublicGatewayErrorEventWithUpstreamContext(ctx context.Context, eventName string, payload []byte, upstreamStatus int, upstreamDiagnostic string) ([]byte, bool) {
	// Successful frames avoid both policy loading and shared-store I/O.
	return publicGatewayErrorEventWithClassifier(eventName, payload, func(status int, _ string, diagnostic string) PublicGatewayError {
		if upstreamStatus >= 400 && upstreamStatus <= 599 {
			status = upstreamStatus
		}
		return ClassifyPublicGatewayErrorWithUpstreamContext(ctx, status, diagnostic, upstreamDiagnostic)
	}, upstreamStatus)
}

// OpenAI Responses WebSocket clients use these codes to choose how to retry.
// Keep the protocol signal while rebuilding the entire public error envelope.
func publicOpenAIWSErrorEvent(ctx context.Context, payload []byte) ([]byte, bool) {
	return publicGatewayErrorEventWithClassifier("", payload, func(status int, code, diagnostic string) PublicGatewayError {
		switch strings.ToLower(strings.TrimSpace(code)) {
		case "previous_response_not_found":
			return PublicGatewayError{400, "previous_response_not_found", "Previous response not found. Retry with full input and omit previous_response_id."}
		case "", "server_is_overloaded", "slow_down", openAICapacityShedRetryableClientCode:
			if isOpenAIUpstreamCapacityShedEvent(payload) {
				return PublicGatewayError{502, openAICapacityShedRetryableClientCode, "Request failed. Please retry."}
			}
		}
		return ClassifyPublicGatewayErrorContext(ctx, status, diagnostic)
	})
}

func publicGatewayErrorEvent(eventName string, payload []byte, policy *PublicGatewayErrorPolicy, upstreamStatus ...int) ([]byte, bool) {
	if policy == nil {
		policy = defaultPublicGatewayErrorPolicy
	}
	return publicGatewayErrorEventWithClassifier(eventName, payload, func(status int, _ string, diagnostic string) PublicGatewayError {
		return policy.Classify(status, diagnostic).PublicGatewayError
	}, upstreamStatus...)
}

func publicGatewayErrorEventWithClassifier(eventName string, payload []byte, classify func(status int, code, diagnostic string) PublicGatewayError, upstreamStatus ...int) ([]byte, bool) {
	parsed := gjson.ParseBytes(payload)
	kind := parsed.Get("type").String()
	if eventName == "response.failed" || kind == "response.failed" || parsed.Get("response.status").String() == "failed" {
		kind = "response.failed"
	} else if eventName == "error" || kind == "error" || (parsed.Get("error").Exists() && parsed.Get("error").Type != gjson.Null) {
		kind = "error"
	} else {
		return payload, false
	}
	source := parsed.Get("response.error")
	if !source.Exists() {
		source = parsed.Get("error")
	}
	if !source.IsObject() {
		source = parsed
	}
	status := int(source.Get("status_code").Int())
	if status == 0 {
		status = int(source.Get("code").Int())
	}
	if status == 0 {
		status = int(parsed.Get("status_code").Int())
	}
	if status == 0 && len(upstreamStatus) > 0 {
		status = upstreamStatus[0]
	}
	code := source.Get("code").String()
	diagnostic := code + " " + source.Get("type").String() + " " + source.Get("message").String()
	if source.Get("message").String() == "" {
		diagnostic += " " + extractUpstreamErrorMessage(payload)
	}
	e := classify(status, code, diagnostic)
	errorObject := map[string]any{"type": e.Type(), "code": e.Code, "message": e.Message}
	var output any = map[string]any{"type": "error", "error": errorObject}
	if kind == "response.failed" {
		response := map[string]any{"object": "response", "status": "failed", "output": []any{}, "error": errorObject}
		output = map[string]any{"type": kind, "sequence_number": parsed.Get("sequence_number").Int(), "response": response}
	} else if source.Get("code").Type == gjson.Number && source.Get("status").Exists() {
		output = map[string]any{"error": map[string]any{"code": e.Status, "status": googleapi.HTTPStatusToGoogleStatus(e.Status), "message": e.Message}}
	} else if parsed.Get("message").Exists() && !parsed.Get("error").Exists() {
		output = map[string]any{"type": "error", "code": e.Code, "message": e.Message, "sequence_number": parsed.Get("sequence_number").Int()}
	}
	safe, _ := json.Marshal(output)
	return safe, true
}

// PublicLocalGatewayError formats errors known to arise at the gateway.
func PublicLocalGatewayError(status int, code, message string) (output PublicGatewayError, ok bool) {
	defer func() {
		if ok {
			output.Message = cleanPublicErrorMessage(output.Message, true)
		}
	}()
	switch status {
	case 401:
		switch strings.ToUpper(code) {
		case "API_KEY_REQUIRED", "INVALID_API_KEY", "API_KEY_DISABLED", "USER_NOT_FOUND", "USER_INACTIVE":
			return PublicGatewayError{401, "authentication_error", "authentication failed; please check your key"}, true
		}
	case 402, 403:
		if status == 403 && message == "Seedance requires an OpenAI or composite group" {
			return PublicGatewayError{403, "permission_denied", "endpoint not supported for this group"}, true
		}
		switch strings.ToUpper(code) {
		case "INSUFFICIENT_BALANCE", "INSUFFICIENT_QUOTA":
			return PublicGatewayError{status, "insufficient_balance", "insufficient balance or quota; please check and retry"}, true
		}
	case 404:
		switch message {
		case "Images API is not supported for this platform",
			"Embeddings API is not supported for this platform",
			"Voice API is not supported for this platform",
			"Realtime API is not supported for this platform",
			"Web Search API is not supported for this platform",
			"X Search API is not supported for this platform",
			"Codex alpha search is only available for OpenAI and Composite groups",
			"Codex models manifest is only available for OpenAI and Composite groups",
			"Videos API is not supported for this platform",
			"Unsupported responses subpath":
			return PublicGatewayError{404, "not_found", message}, true
		}
	}
	return PublicGatewayError{}, false
}
