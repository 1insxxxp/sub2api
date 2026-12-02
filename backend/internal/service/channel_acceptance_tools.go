package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type acceptanceToolTurn struct {
	raw, client *acceptanceEvidenceParser
}

type acceptanceToolFollowupGateKey struct{}

// The client-visible assistant turn is needed only in memory for tool results.
// Do not persist call IDs, signatures, or reasoning in report evidence.
type acceptanceToolHistory struct {
	parts     []any
	chatCalls map[int64]map[string]any
	size      int
	invalid   bool
}

func (h *acceptanceToolHistory) keep(v any) bool {
	b, err := json.Marshal(v)
	h.size += len(b)
	h.invalid = h.invalid || err != nil || h.size > 64<<10
	return !h.invalid
}

func (h *acceptanceToolHistory) observeGemini(candidate map[string]any, parts []any) {
	if index := acceptanceNumber(candidate["index"]); index != nil && *index != 0 {
		h.invalid = true
	}
	if len(parts) > 0 && h.keep(parts) {
		h.parts = append(h.parts, parts...)
	}
}

func (h *acceptanceToolHistory) observeChat(choice, delta map[string]any) {
	if index := acceptanceNumber(choice["index"]); index != nil && *index != 0 {
		h.invalid = true
	}
	calls, _ := delta["tool_calls"].([]any)
	for i, item := range calls {
		call := acceptanceObject(item)
		key := int64(i)
		if index := acceptanceNumber(call["index"]); index != nil {
			key = *index
		}
		if !h.keep(call) {
			return
		}
		if h.chatCalls == nil {
			h.chatCalls = map[int64]map[string]any{}
		}
		if h.chatCalls[key] == nil {
			h.chatCalls[key] = map[string]any{}
		}
		for _, field := range []string{"id", "extra_content", "thought_signature"} {
			if value := call[field]; value != nil {
				h.chatCalls[key][field] = value
			}
		}
	}
}

func acceptanceCheckToolCall(sample AcceptanceSample, r *AcceptanceResult, raw, client *acceptanceEvidenceParser) {
	switch {
	case !client.completed || client.truncated || raw.truncated:
		toolFinding(r, "tool_call_inconclusive", "warning", "首轮调用响应不完整，无法验证工具调用")
	case client.toolMatches(sample.Expected):
		toolFinding(r, "tool_call_received", "info", "客户端收到正确的函数名和参数；这不代表工具结果能回传")
		if !sample.ToolRoundTrip {
			toolFinding(r, "tool_round_trip_unmeasured", "info", "此样本只检查首轮调用，未执行工具回传")
		}
	case raw.completed && raw.toolMatches(sample.Expected):
		r.Status = "anomaly"
		toolFinding(r, "client_tool_call_lost", "warning", "上游返回了正确的工具调用，但客户端未收到等价的函数名和参数")
	case raw.completed && raw.hasTool:
		r.Status = "anomaly"
		toolFinding(r, "challenge_mismatch", "warning", "上游发出了工具调用，但函数名或参数与本轮样本不符")
	default:
		if r.Status == "passed" {
			r.Status = "inconclusive"
		}
		toolFinding(r, "tool_call_not_observed", "warning", "本次未观察到有效工具调用，不能据此认定模型不支持工具")
	}
}

func toolFinding(r *AcceptanceResult, code, level, message string) {
	r.Findings = append(r.Findings, AcceptanceFinding{Code: code, Level: level, Message: message})
}

func acceptanceToolCost(sample AcceptanceSample, r *AcceptanceResult) *float64 {
	if r.CostUSD != nil || !r.UpstreamUsageFinal {
		return r.CostUSD
	}
	return AcceptanceCalculatedCost(sample.Snapshot.Price, r.RawUsage)
}

func (e *AccountAcceptanceExecutor) executeToolRoundTrip(ctx context.Context, sample AcceptanceSample) (*AcceptanceResult, error) {
	timeout := sample.TimeoutSeconds
	if timeout <= 0 || timeout > 360 {
		timeout = 180
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()
	var first, next acceptanceToolTurn
	r, err := e.executeAcceptanceTurn(ctx, sample, nil, &first)
	if err != nil || r == nil {
		return r, err
	}
	r.CostUSD = acceptanceToolCost(sample, r)
	if !acceptanceHasToolCall(r) {
		return r, nil
	}
	value := "acceptance-result-" + uuid.NewString()
	body, ok := acceptanceToolResultBody(sample, first.client, value)
	gate, _ := ctx.Value(acceptanceToolFollowupGateKey{}).(func(context.Context) bool)
	if !ok || ctx.Err() != nil || (gate != nil && !gate(ctx)) {
		if r.Status == "passed" {
			r.Status = "inconclusive"
		}
		toolFinding(r, "tool_round_trip_inconclusive", "warning", "未发送工具结果：调用缺少可回传的关联信息，或任务已停止")
		return r, nil
	}
	followup := sample
	followup.Category, followup.Expected = "tool_result", ""
	second, err := e.executeAcceptanceTurn(ctx, followup, body, &next)
	if err != nil || second == nil {
		r.CostUSD = nil
		if r.Status == "passed" {
			r.Status = "inconclusive"
		}
		toolFinding(r, "tool_round_trip_inconclusive", "warning", "工具结果回传未完成，无法确认闭环")
		return r, nil
	}
	r.DurationMS += second.DurationMS
	if cost := acceptanceToolCost(sample, second); r.CostUSD != nil && cost != nil {
		total := *r.CostUSD + *cost
		r.CostUSD = &total
	} else {
		r.CostUSD = nil
	}
	r.EffectiveParameters["tool_followup_http_status"] = second.HTTPStatus
	r.EffectiveParameters["tool_followup_upstream_usage"] = second.RawUsage
	r.EffectiveParameters["tool_followup_client_usage"] = second.ClientUsage
	r.EffectiveParameters["tool_followup_billing_usage"] = second.BillingUsage
	for _, f := range second.Findings {
		toolFinding(r, "tool_followup_"+f.Code, f.Level, "工具回传轮："+f.Message)
	}
	switch {
	case next.client == nil || second.Status == "error" || second.Status == "cancelled" || !next.client.completed || next.client.truncated:
		if r.Status == "passed" {
			r.Status = "inconclusive"
		}
		toolFinding(r, "tool_round_trip_inconclusive", "warning", "回传工具结果后请求被拒绝或未正常完成，首轮调用不等于闭环通过")
	case !next.client.hasTool && (next.client.finishReason == "stop" || next.client.finishReason == "STOP") && strings.TrimSpace(next.client.excerpt) == value:
		if r.Status == "passed" && second.Status != "passed" {
			r.Status = second.Status
		}
		toolFinding(r, "tool_round_trip_passed", "info", "工具闭环通过：模型在回传后用正文准确返回了仅工具结果中出现的随机值；用量另行判定")
	default:
		r.Status = "anomaly"
		if !next.raw.hasTool && next.raw.completed && strings.TrimSpace(next.raw.excerpt) == value {
			toolFinding(r, "client_tool_result_text_lost", "warning", "上游在回传后正确使用了工具结果，但客户端未收到等价正文")
		} else {
			toolFinding(r, "tool_round_trip_mismatch", "warning", "回传后未得到预期的最终正文，本次未验证工具闭环")
		}
	}
	return r, nil
}

func acceptanceHasToolCall(r *AcceptanceResult) bool {
	for _, f := range r.Findings {
		if f.Code == "tool_call_received" {
			return true
		}
	}
	return false
}

func acceptanceToolResultBody(sample AcceptanceSample, p *acceptanceEvidenceParser, value string) ([]byte, bool) {
	if p == nil || p.toolHistory == nil || p.toolHistory.invalid || len(p.tools) != 1 {
		return nil, false
	}
	h := p.toolHistory
	b, err := acceptanceRequestBody(sample)
	var body map[string]any
	if err != nil || json.Unmarshal(b, &body) != nil {
		return nil, false
	}
	switch sample.Protocol {
	case "gemini":
		var call map[string]any
		for _, part := range h.parts {
			if f := acceptanceObject(acceptanceObject(part)["functionCall"]); f != nil {
				if call != nil {
					return nil, false
				}
				call = f
			}
		}
		if call == nil {
			return nil, false
		}
		response := map[string]any{"name": "acceptance_echo", "response": map[string]string{"value": value}}
		if id := acceptanceString(call["id"]); id != "" {
			response["id"] = id
		}
		contents, ok := body["contents"].([]any)
		if !ok {
			return nil, false
		}
		body["contents"] = append(contents,
			map[string]any{"role": "model", "parts": h.parts},
			map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": response}}})
	case "chat":
		if len(h.chatCalls) != 1 || len(p.excerpt) >= acceptanceExcerptLimit {
			return nil, false
		}
		var call map[string]any
		for _, c := range h.chatCalls {
			call = c
		}
		id := acceptanceString(call["id"])
		if id == "" {
			return nil, false
		}
		for _, t := range p.tools {
			call["function"] = map[string]string{"name": t.name, "arguments": t.args}
		}
		call["type"] = "function"
		messages, ok := body["messages"].([]any)
		if !ok {
			return nil, false
		}
		body["messages"] = append(messages,
			map[string]any{"role": "assistant", "content": p.excerpt, "tool_calls": []any{call}},
			map[string]any{"role": "tool", "tool_call_id": id, "content": value})
	default:
		return nil, false
	}
	b, err = json.Marshal(body)
	return b, err == nil
}
