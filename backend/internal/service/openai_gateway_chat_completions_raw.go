package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"go.uber.org/zap"
)

// openaiCCRawAllowedHeaders 是 CC 直转路径专用的客户端 header 透传白名单。
//
// **关键**：不能复用 openaiAllowedHeaders——后者含 Codex 客户端专属 header
// （originator / session_id / x-codex-turn-state / x-codex-turn-metadata / conversation_id），
// 这些在 ChatGPT OAuth 上游是必需的，但透传给 DeepSeek/Kimi/GLM 等第三方
// OpenAI 兼容上游会造成：
//   - 完全忽略（多数友好厂商）——隐性污染上游统计
//   - 400 "unknown parameter"（严格上游）——可见错误
//
// 这里仅放行通用 HTTP header；content-type / authorization / accept 由上下文
// 显式设置，不依赖透传。
//
// 参见决策记录：
// pensieve/short-term/maxims/dont-reuse-shared-headers-whitelist-across-different-upstream-trust-domains
var openaiCCRawAllowedHeaders = map[string]bool{
	"accept-language": true,
	"user-agent":      true,
}

// forwardAsRawChatCompletions 直转客户端的 Chat Completions 请求到上游
// `{base_url}/v1/chat/completions`，**不**做 CC↔Responses 协议转换。
//
// 适用场景：account.platform=openai && account.type=apikey && 上游已被探测确认
// 不支持 /v1/responses 端点（如 GLM/Qwen 等第三方 OpenAI 兼容上游）；CN 供应商
// 固定 chat_completions 协议也走此路径。
//
// 与 ForwardAsChatCompletions 的关键差异：
//
//   - 不调用 apicompat.ChatCompletionsToResponses，body 仅做模型 ID 改写
//   - 上游 URL 拼到 /v1/chat/completions 而非 /v1/responses
//   - 流式响应 SSE 直接透传给客户端（上游 chunk 已是 CC 格式）
//   - 非流式响应 JSON 直接透传，仅按需提取 usage
//   - 不应用 codex OAuth transform（APIKey 路径无 OAuth）
//   - 不注入 prompt_cache_key（OAuth 专属机制）
//
// 调用入口：openai_gateway_chat_completions.go::ForwardAsChatCompletions
// 在函数顶部按 openai_compat.ShouldUseResponsesAPI 分流。
func (s *OpenAIGatewayService) forwardAsRawChatCompletions(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	defaultMappedModel string,
) (*OpenAIForwardResult, error) {
	return s.forwardAsRawChatCompletionsWithStartTime(ctx, c, account, body, defaultMappedModel, time.Now())
}

func (s *OpenAIGatewayService) forwardAsRawChatCompletionsWithStartTime(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	defaultMappedModel string,
	startTime time.Time,
) (result *OpenAIForwardResult, returnErr error) {
	if diagnosticRequestedReasoningEffortFromContext(ctx) == nil {
		ctx = WithRawRequestedReasoningEffort(ctx, body)
	}

	// 1. Parse minimal fields needed for routing/billing
	originalModel := gjson.GetBytes(body, "model").String()
	if originalModel == "" {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", "model is required")
		return nil, fmt.Errorf("missing model in request")
	}
	clientStream := gjson.GetBytes(body, "stream").Bool()

	// 2. Resolve model mapping (same as ForwardAsChatCompletions)
	billingModel := resolveOpenAIForwardModel(account, originalModel, defaultMappedModel)
	upstreamModel := normalizeOpenAIModelForUpstream(account, billingModel)
	if err := validateGPT61CompatRequest(body, upstreamModel); err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	SetOpsUpstreamModel(c, upstreamModel)
	grokCacheIdentity := ""
	if account.Platform == PlatformGrok {
		// Resolve before image bridging or other body rewrites so the fallback is
		// anchored to the client's stable conversation prefix.
		grokCacheIdentity = resolveGrokCacheIdentity(c, body, "", upstreamModel)
	}
	if openai.RequiresResponsesForToolCalls(upstreamModel) && (len(gjson.GetBytes(body, "tools").Array()) > 0 || len(gjson.GetBytes(body, "functions").Array()) > 0) {
		err := fmt.Errorf("%s requires Responses for tool calls; this account only supports Chat Completions", normalizeKnownOpenAICodexModel(upstreamModel))
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	if openai.IsGPT6SolOrLunaModelSpelling(upstreamModel) && (len(gjson.GetBytes(body, "tools").Array()) > 0 || len(gjson.GetBytes(body, "functions").Array()) > 0) && gjson.GetBytes(body, "reasoning_effort").String() != "none" {
		err := fmt.Errorf("%s requires Responses for tool calls with reasoning; this account only supports Chat Completions. Use reasoning_effort=none or a Responses-capable account", upstreamModel)
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	// 3. Rewrite model in body (no protocol conversion)
	upstreamBody := body
	if upstreamModel != originalModel {
		upstreamBody = ReplaceModelInBody(body, upstreamModel)
	}
	if injectedBody, applied, injectErr := ApplyAccountModelSystemPrompt(upstreamBody, account, upstreamModel, ModelSystemPromptOpenAIChat); injectErr != nil {
		return nil, fmt.Errorf("inject account model system prompt: %w", injectErr)
	} else if applied {
		upstreamBody = injectedBody
	}
	if normalizedBody, normalized := NormalizeGLMOpenAIReasoningEffort(upstreamBody, upstreamModel); normalized {
		upstreamBody = normalizedBody
	}
	if cappedBody, changed, policyErr := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, upstreamModel, upstreamBody); policyErr != nil {
		if IsReasoningEffortPolicyDenied(policyErr) {
			MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
			writeChatCompletionsError(c, http.StatusForbidden, "permission_error", policyErr.Error())
		}
		return nil, policyErr
	} else if changed {
		upstreamBody = cappedBody
	}

	// 4. Apply OpenAI fast policy on the CC body
	if openai.GPT63ModelID(upstreamModel) != "" {
		normalized, _, err := normalizeGPT6ResponsesSampling(upstreamBody, upstreamModel)
		if err != nil {
			return nil, err
		}
		upstreamBody = normalized
	}
	updatedBody, policyErr := s.applyOpenAIFastPolicyToBody(ctx, account, upstreamModel, upstreamBody)
	if policyErr != nil {
		var blocked *OpenAIFastBlockedError
		if errors.As(policyErr, &blocked) {
			MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
			writeChatCompletionsError(c, http.StatusForbidden, "permission_error", blocked.Message)
		}
		return nil, policyErr
	}
	upstreamBody = updatedBody
	// Keep the final outbound tier separate from the observed response tier so
	// usage recording can apply the selected credential's response contract.
	serviceTier := extractOpenAIServiceTierFromBody(upstreamBody)
	if account.Platform == PlatformGrok {
		strippedBody, stripErr := stripRedundantGrokChatViewImageTool(upstreamBody)
		if stripErr != nil {
			return nil, fmt.Errorf("strip redundant Grok Chat view_image tool: %w", stripErr)
		}
		upstreamBody = strippedBody
	}

	// Grok Composer does not accept image_url parts directly, but Grok Build
	// can describe the images first. Bridge only this exact failure mode.
	credentialCtx, releaseCredentialCtx := detachUpstreamContext(ctx)
	token, tokenKind, err := s.getRequestCredential(credentialCtx, c, account)
	releaseCredentialCtx()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("account %d missing %s credential", account.ID, tokenKind)
	}

	var bridgeUsage OpenAIUsage
	if account.Platform == PlatformGrok {
		bridgedBody, usage, bridged, bridgeErr := s.bridgeGrokComposerImageInputs(ctx, c, account, upstreamBody, token)
		if bridgeErr != nil {
			var failoverErr *UpstreamFailoverError
			if !errors.As(bridgeErr, &failoverErr) && c != nil && c.Writer != nil && !c.Writer.Written() {
				writeChatCompletionsError(c, http.StatusBadGateway, "upstream_error", bridgeErr.Error())
			}
			return nil, bridgeErr
		}
		if bridged {
			upstreamBody = bridgedBody
			addOpenAIUsage(&bridgeUsage, usage)
		}
	}

	if clientStream {
		var usageErr error
		upstreamBody, usageErr = ensureOpenAIChatStreamUsage(upstreamBody)
		if usageErr != nil {
			return nil, fmt.Errorf("enable stream usage: %w", usageErr)
		}
	}
	if account.Platform == PlatformGrok {
		upstreamBody, err = stripGrokChatPromptCacheKey(upstreamBody)
		if err != nil {
			return nil, fmt.Errorf("remove Responses-only Grok prompt cache key: %w", err)
		}
		upstreamBody, err = normalizeGrokChatReasoningEffort(upstreamBody, upstreamModel)
		if err != nil {
			return nil, fmt.Errorf("normalize Grok chat reasoning effort: %w", err)
		}
		upstreamBody, err = sanitizeGrokUnsupportedFields(upstreamBody)
		if err != nil {
			return nil, fmt.Errorf("sanitize Grok unsupported fields: %w", err)
		}
	}
	upstreamBody = applyRawChatCompletionsReasoningCompatRequest(account, upstreamModel, upstreamBody)
	upstreamBody = clampOllamaCloudUpstreamMaxTokens(account, upstreamBody)

	logger.L().Debug("openai chat_completions raw: forwarding without protocol conversion",
		zap.Int64("account_id", account.ID),
		zap.String("original_model", originalModel),
		zap.String("billing_model", billingModel),
		zap.String("upstream_model", upstreamModel),
		zap.Bool("stream", clientStream),
	)

	// 5. Build and send upstream request via the shared CC pipeline
	targetURL, err := s.rawChatCompletionsURL(account)
	if err != nil {
		return nil, err
	}
	upstreamBody, err = normalizeStrictChatDeveloperRoles(account, targetURL, upstreamBody)
	if err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	if cappedBody, changed, policyErr := applyFinalOpenAIReasoningEffortCeiling(ctx, account, upstreamBody, upstreamModel); policyErr != nil {
		if IsReasoningEffortPolicyDenied(policyErr) {
			MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
			writeChatCompletionsError(c, http.StatusForbidden, "permission_error", policyErr.Error())
		}
		return nil, policyErr
	} else if changed {
		upstreamBody = cappedBody
	}
	SetActualOpenAIUpstreamEndpoint(c, grokChatRawEndpoint)
	customUA := account.GetOpenAIUserAgent()
	if customUA == "" && account.IsGrokOAuth() {
		customUA = defaultGrokUpstreamUserAgent()
	}
	// Record the final provider-normalized effort, so usage and pricing match
	// the outbound request (for example GLM xhigh is forwarded as max).
	reasoningEffort := extractOpenAIReasoningEffortFromBody(upstreamBody, upstreamModel, billingModel, originalModel)
	reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, upstreamBody, upstreamModel)
	ctx, chatCapture := newOpenAIChatUsageCapture(ctx)
	chatCapture.opsContext = c
	defer func() { chatCapture.recordOpsDiagnostic(account, clientStream, result, returnErr) }()
	chatCapture.evidence.ExtraUsage = bridgeUsage
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), openAIChatCaptureKey{}, chatCapture))
	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(ctx)
	defer releaseUpstreamCtx()
	resp, err := s.sendCCUpstreamRequest(upstreamCtx, c, account, targetURL, upstreamBody, clientStream, token, customUA, grokCacheIdentity)
	if err != nil {
		if errors.Is(err, context.Canceled) && errors.Is(c.Request.Context().Err(), context.Canceled) &&
			chatCapture.current != nil && chatCapture.current.AccountID == account.ID {
			chatCapture.markError(err, true, false)
			evidence := chatCapture.snapshot()
			outcome := chatCapture.outcome.Snapshot()
			return &OpenAIForwardResult{
				ChatUsage: evidence, Outcome: &outcome, ClientDisconnect: true,
				Usage: bridgeUsage,
				Model: originalModel, BillingModel: billingModel, UpstreamModel: upstreamModel,
				ReasoningEffort: reasoningEffort, ServiceTier: serviceTier,
				UpstreamEndpoint: grokChatRawEndpoint, Stream: clientStream, Duration: time.Since(startTime),
			}, err
		}
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// 7. Handle error response with failover
	if resp.StatusCode >= 400 {
		respBody, upstreamMsg := s.readOpenAIUpstreamError(resp)
		if shouldFallbackOpenAIAccountToGeminiNative(account, upstreamModel, resp.StatusCode, respBody, false) {
			if s.geminiCompatForwarder != nil {
				// The native adapter owns the final diagnostic even when it returns
				// nil on failure. Do not append this abandoned protocol error after
				// its inference event, or retain Gin through the handed-off context.
				chatCapture.opsRecorded = true
				chatCapture.opsContext = nil
			}
			return s.forwardOpenAIAccountGeminiNativeFallback(ctx, c, account, body, upstreamModel, clientStream)
		}
		if account.Platform == PlatformGrok {
			kind := "http_error"
			if s.shouldFailoverGrokUpstreamError(resp.StatusCode, respBody) {
				kind = "failover"
			}
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				ProxyID:            opsUpstreamProxyID(account),
				ProxyName:          opsUpstreamProxyName(account),
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  firstNonEmpty(resp.Header.Get("x-request-id"), resp.Header.Get("xai-request-id")),
				Kind:               kind,
				Message:            upstreamMsg,
			})
			s.handleGrokAccountUpstreamError(withGrokTeamRateLimitModel(ctx, upstreamModel), account, resp.StatusCode, resp.Header, respBody)
			if s.shouldFailoverGrokUpstreamError(resp.StatusCode, respBody) {
				retryable, retryDelay, retryDeadline, retryMax := grokSameAccountRetryMetadata(account, resp.StatusCode, respBody)
				return nil, &UpstreamFailoverError{
					StatusCode:               resp.StatusCode,
					ResponseBody:             respBody,
					ResponseHeaders:          resp.Header.Clone(),
					RetryableOnSameAccount:   retryable,
					RequestScopedTransient:   retryable && resp.StatusCode == http.StatusTooManyRequests,
					SameAccountRetryDelay:    retryDelay,
					SameAccountRetryDeadline: retryDeadline,
					SameAccountRetryMax:      retryMax,
				}
			}
			return s.handleChatCompletionsErrorResponse(resp, c, account, billingModel)
		}
		if foErr := s.failoverOpenAIUpstreamHTTPError(ctx, c, account, resp, respBody, upstreamMsg, upstreamModel); foErr != nil {
			return nil, foErr
		}
		return s.handleChatCompletionsErrorResponse(resp, c, account, billingModel)
	}

	if account.Platform == PlatformGrok {
		s.updateGrokUsageFromResponse(withGrokTeamRateLimitModel(ctx, upstreamModel), account, resp.Header, resp.StatusCode)
	}

	// 8. Forward response
	var forwardErr error
	if clientStream {
		result, forwardErr = s.streamRawChatCompletions(c, resp, account, originalModel, billingModel, upstreamModel, reasoningEffort, serviceTier, startTime, len(body), domain.AntiTruncationPolicy{}, nil)
	} else {
		result, forwardErr = s.bufferRawChatCompletions(c, resp, account, originalModel, billingModel, upstreamModel, reasoningEffort, serviceTier, startTime)
	}
	if result != nil {
		addOpenAIUsage(&result.Usage, bridgeUsage)
		if result.ChatUsage != nil {
			result.ChatUsage.ExtraUsage = bridgeUsage
		}
		result.UpstreamEndpoint = grokChatRawEndpoint
	}
	return result, forwardErr
}

func (s *OpenAIGatewayService) rawChatCompletionsURL(account *Account) (string, error) {
	if account.Platform == PlatformGrok {
		targetURL, err := buildGrokChatCompletionsURL(account, s.cfg, s.settingService)
		if err != nil {
			return "", fmt.Errorf("invalid grok base_url: %w", err)
		}
		return targetURL, nil
	}

	return s.openAIChatCompletionsTargetURL(account)
}

// streamRawChatCompletions 透传上游 CC SSE 流到客户端，并提取 usage（包括
// 末尾 [DONE] 之前的 chunk 中的 usage 字段，按 OpenAI CC 协议）。
//
// usage 字段仅在客户端请求 stream_options.include_usage=true 时出现于上游响应中。
// 网关会对上游强制打开 include_usage 以保证计费完整，并原样向下游透传 usage，
// 让级联代理或下游计费系统也能拿到完整用量。
func (s *OpenAIGatewayService) streamRawChatCompletions(
	c *gin.Context,
	resp *http.Response,
	account *Account,
	originalModel string,
	billingModel string,
	upstreamModel string,
	reasoningEffort *string,
	serviceTier *string,
	startTime time.Time,
	requestBodyLen int,
	antiTruncationPolicy domain.AntiTruncationPolicy,
	continueRequest func(context.Context, string, int) (*http.Response, error),
) (*OpenAIForwardResult, error) {
	observer := upstreamResponseModelObserverFromContext(c)
	if observer == nil {
		observer = beginUpstreamResponseModelObservation(c)
	}
	requestID := resp.Header.Get("x-request-id")
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()
	writeStreamHeaders := s.newStreamHeaderWriter(c, resp.Header)

	capture := ensureOpenAIChatUsageCapture(c, resp, account)
	var usage OpenAIUsage
	var firstTokenMs *int
	clientDisconnected := false
	clientOutputStarted := false
	flushPending := false
	flushToClient := func() {
		if flushPending && !clientDisconnected && clientOutputStarted {
			c.Writer.Flush()
		}
		flushPending = false
	}
	streamInterval := anthropicNativeStreamInterval(s.cfg)
	pendingLines := make([]string, 0, 8)
	refusalDetector := newOpenAIChatSilentRefusalDetector(requestBodyLen)
	var terminal openAIRawStreamTerminalState
	var scanErr error
	var antiTruncationRounds int
	var budgetOutputTokens int
	var assistantText strings.Builder
	continuationSafe := continueRequest != nil
	maxRounds := antiTruncationPolicy.MaxRounds
	if maxRounds <= 0 {
		maxRounds = 1
	}
	maxDuration := time.Duration(antiTruncationPolicy.MaxDurationSeconds) * time.Second
	if maxDuration <= 0 {
		maxDuration = 180 * time.Second
	}
	maxOutputTokens := antiTruncationPolicy.MaxOutputTokens
	deadlineCtx := c.Request.Context()
	var responseBodyMu sync.Mutex
	closeResponseBody := func() {
		responseBodyMu.Lock()
		body := resp.Body
		responseBodyMu.Unlock()
		if body != nil {
			_ = body.Close()
		}
	}
	stopCloseOnDeadline := context.AfterFunc(deadlineCtx, closeResponseBody)
	defer func() { stopCloseOnDeadline() }()

	writeLine := func(line string) {
		if clientDisconnected {
			return
		}
		if !clientOutputStarted && !refusalDetector.ShouldReleaseClientOutput() {
			pendingLines = append(pendingLines, line)
			return
		}
		if !clientOutputStarted {
			writeStreamHeaders()
			for _, pending := range pendingLines {
				if n, werr := c.Writer.WriteString(pending + "\n"); werr != nil || n != len(pending)+1 {
					clientDisconnected = true
					logger.L().Debug("openai chat_completions raw: client disconnected, continuing to drain upstream for billing",
						zap.Error(werr),
						zap.String("request_id", requestID),
					)
					return
				}
				capture.deliveredLine(pending)
			}
			pendingLines = pendingLines[:0]
			clientOutputStarted = true
		}
		if n, werr := c.Writer.WriteString(line + "\n"); werr != nil || n != len(line)+1 {
			clientDisconnected = true
			logger.L().Debug("openai chat_completions raw: client disconnected, continuing to drain upstream for billing",
				zap.Error(werr),
				zap.String("request_id", requestID),
			)
			return
		}
		capture.deliveredLine(line)
		flushPending = true
	}

	resultWithUsage := func() *OpenAIForwardResult {
		if clientDisconnected || errors.Is(c.Request.Context().Err(), context.Canceled) {
			capture.markError(context.Canceled, true, false)
		}
		evidence := capture.snapshot()
		outcome := capture.outcome.Snapshot()
		return &OpenAIForwardResult{
			ChatUsage:                     evidence,
			Outcome:                       &outcome,
			ClientDisconnect:              outcome.DisconnectSource == DisconnectSourceClient,
			RequestID:                     requestID,
			UpstreamHeaders:               resp.Header,
			Usage:                         usage,
			Model:                         originalModel,
			BillingModel:                  billingModel,
			UpstreamModel:                 upstreamModel,
			UpstreamResponseModel:         observedUpstreamResponseModel(c),
			UpstreamResponseModelConflict: observedUpstreamResponseModelConflict(c),
			UpstreamResponseServiceTier:   observedUpstreamResponseServiceTier(c),
			ReasoningEffort:               reasoningEffort,
			ServiceTier:                   resolvedOpenAIUpstreamServiceTier(c, serviceTier),
			Stream:                        true,
			Duration:                      time.Since(startTime),
			FirstTokenMs:                  firstTokenMs,
			AntiTruncationRounds:          antiTruncationRounds,
		}
	}

	for {
		terminal = openAIRawStreamTerminalState{}
		var roundUsage OpenAIUsage
		var roundAssistant strings.Builder
		finishReason := ""
		toolCallSeen := false
		semanticOutput := false
		terminalLines := make([]string, 0, 4)
		terminalContentLines := make([]string, 0, 1)
		var payloadErr error
		// Only the forwarding goroutine may flush the downstream writer.
		var upstreamBody io.Reader = &flushBeforeUpstreamRead{r: resp.Body, flush: flushToClient}
		if streamInterval > 0 {
			upstreamBody = resp.Body
		}
		scanner := s.newUpstreamSSEScanner(upstreamBody)
		var pump *anthropicNativeLinePump
		nextLine := func() (string, error) {
			if scanner.Scan() {
				return scanner.Text(), nil
			}
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return "", io.EOF
		}
		if streamInterval > 0 {
			pump = newAnthropicNativeLinePump(scanner, streamInterval, s.cfg)
			nextLine = pump.next
		}
		for {
			if pump != nil && len(pump.events) == 0 {
				flushToClient()
			}
			line, readErr := nextLine()
			if readErr != nil {
				if !errors.Is(readErr, io.EOF) {
					scanErr = readErr
				}
				break
			}
			refusalDetector.ObserveSSELine(line)
			terminalLine := false
			if payload, ok := extractOpenAISSEDataLine(line); ok {
				trimmedPayload := strings.TrimSpace(payload)
				terminal.ObserveDataLine(trimmedPayload)
				if trimmedPayload != "[DONE]" {
					observer.ObserveOpenAI([]byte(payload), strings.TrimSpace(gjson.Get(payload, "type").String()))
					usageOnlyChunk := isOpenAIChatUsageOnlyStreamChunk(payload)
					capture.observe(payload)
					roundUsage = capture.current.Usage
					// Some providers split final usage across frames. Only the
					// last usage-only frame with both measured fields is a
					// compatible terminal; early usage cannot mask later EOF.
					terminal.sawUsage = usageOnlyChunk && capture.current.InputReported && capture.current.OutputReported
					if openAIChatHasError(payload) {
						capture.rejectEmptyAttempt()
						payloadErr = errors.New("upstream chat stream returned an error")
						break
					}
					choices := gjson.Get(payload, "choices").Array()
					if len(choices) > 1 {
						continuationSafe = false
					}
					for _, choice := range choices {
						if choice.Get("index").Exists() && choice.Get("index").Int() != 0 {
							continuationSafe = false
						}
						if reason := strings.TrimSpace(choice.Get("finish_reason").String()); reason != "" {
							finishReason = reason
							terminalLine = true
						}
						delta := choice.Get("delta")
						if content := delta.Get("content"); content.Type == gjson.String && content.String() != "" {
							_, _ = roundAssistant.WriteString(content.String())
							semanticOutput = true
						}
						if delta.Get("tool_calls").Exists() || delta.Get("function_call").Exists() {
							toolCallSeen = true
						}
						if delta.Get("reasoning_content").Exists() || delta.Get("reasoning").Exists() {
							continuationSafe = false
						}
					}
					if firstTokenMs == nil && !usageOnlyChunk && openAIChatHasSemanticOutput(payload) {
						elapsed := int(time.Since(startTime).Milliseconds())
						firstTokenMs = &elapsed
					}
				} else {
					terminalLine = true
				}
				if isOpenAIChatUsageOnlyStreamChunk(payload) {
					terminalLine = true
				}
			}
			line = applyRawChatCompletionsReasoningCompatSSELine(account, upstreamModel, line)
			line = stripEmptyChatToolCallIdentityFromSSELine(line)
			line = s.replaceModelInSSELine(line, upstreamModel, originalModel)
			if terminalLine && strings.Contains(line, `"finish_reason"`) && strings.Contains(line, `"content"`) {
				terminalContentLines = append(terminalContentLines, stripChatFinishReasonFromSSELine(line))
			}
			if terminalLine && continueRequest != nil {
				terminalLines = append(terminalLines, line)
			} else if line == "" && len(terminalLines) > 0 {
				terminalLines = append(terminalLines, line)
			} else {
				writeLine(line)
			}
		}
		if pump != nil {
			pump.stop()
			// A stopped pump may still be blocked in Read after an early exit.
			_ = resp.Body.Close()
		}
		flushToClient()
		if errors.Is(scanErr, errAnthropicNativeStreamIdle) {
			if terminal.Terminated() {
				scanErr = nil
			} else if !clientDisconnected {
				logger.L().Warn("openai chat_completions raw: data interval timeout",
					zap.String("request_id", requestID),
					zap.String("model", originalModel),
					zap.Duration("interval", streamInterval),
				)
				if s.rateLimitService != nil && c.Request != nil {
					s.rateLimitService.HandleStreamTimeout(c.Request.Context(), account, originalModel)
				}
			}
		}
		if scanErr == nil {
			scanErr = payloadErr
		}
		addOpenAIUsage(&usage, roundUsage)
		roundBudgetTokens := roundUsage.OutputTokens
		if roundBudgetTokens <= 0 && roundAssistant.Len() > 0 {
			roundBudgetTokens = (len([]rune(roundAssistant.String())) + 3) / 4
		}
		budgetOutputTokens += roundBudgetTokens
		cleanEOF := scanErr == nil && !terminal.Terminated()
		shouldContinue := continueRequest != nil && continuationSafe && !clientDisconnected && c.Request.Context().Err() == nil && deadlineCtx.Err() == nil && !toolCallSeen && finishReason != "tool_calls" && semanticOutput &&
			!errors.Is(scanErr, context.Canceled) && !errors.Is(scanErr, context.DeadlineExceeded) &&
			(finishReason == "length" || (finishReason == "" && cleanEOF)) && antiTruncationRounds < maxRounds &&
			(maxOutputTokens <= 0 || budgetOutputTokens < maxOutputTokens)
		if shouldContinue {
			for _, line := range terminalContentLines {
				writeLine(line)
				writeLine("")
			}
			_, _ = assistantText.WriteString(roundAssistant.String())
			remaining := 0
			if maxOutputTokens > 0 {
				remaining = maxOutputTokens - budgetOutputTokens
			}
			if maxOutputTokens <= 0 || remaining > 0 {
				if terminal.Terminated() {
					capture.delivered.MarkCompleted(finishReason)
				}
				_ = resp.Body.Close()
				// The duration budget belongs to additional rounds only.
				if antiTruncationRounds == 0 {
					stopCloseOnDeadline()
					var deadlineCancel context.CancelFunc
					deadlineCtx, deadlineCancel = context.WithTimeout(c.Request.Context(), maxDuration)
					defer deadlineCancel()
					stopCloseOnDeadline = context.AfterFunc(deadlineCtx, closeResponseBody)
				}
				nextResp, nextErr := continueRequest(deadlineCtx, assistantText.String(), remaining)
				if nextErr != nil {
					capture.markError(nextErr, errors.Is(c.Request.Context().Err(), context.Canceled), deadlineCtx.Err() != nil)
					return resultWithUsage(), nextErr
				}
				if nextResp == nil || nextResp.StatusCode >= http.StatusBadRequest {
					if nextResp != nil {
						_, message := s.readOpenAIUpstreamError(nextResp)
						_ = nextResp.Body.Close()
						cause := fmt.Errorf("continuation upstream request failed: %s", message)
						capture.markError(cause, false, false)
						return resultWithUsage(), cause
					}
					cause := errors.New("continuation upstream request returned no response")
					capture.markError(cause, false, false)
					return resultWithUsage(), cause
				}
				responseBodyMu.Lock()
				resp = nextResp
				responseBodyMu.Unlock()
				if nextID := strings.TrimSpace(resp.Header.Get("x-request-id")); nextID != "" {
					requestID = nextID
				}
				antiTruncationRounds++
				continue
			}
		}
		usageLinePresent := hasCCStreamUsageLine(terminalLines)
		syntheticUsageWritten := false
		for _, line := range terminalLines {
			if payload, ok := extractOpenAISSEDataLine(line); ok && strings.TrimSpace(payload) == "[DONE]" && antiTruncationRounds > 0 && !usageLinePresent && !syntheticUsageWritten && (usage.InputTokens > 0 || usage.OutputTokens > 0) {
				writeLine(buildCCStreamUsageSSELine(usage))
				writeLine("")
				syntheticUsageWritten = true
			}
			if payload, ok := extractOpenAISSEDataLine(line); ok && gjson.Get(payload, "usage").Exists() {
				line = aggregateCCStreamUsageSSELine(line, usage)
			}
			writeLine(line)
		}
		if antiTruncationRounds > 0 && (usage.InputTokens > 0 || usage.OutputTokens > 0) && !usageLinePresent && !syntheticUsageWritten {
			writeLine(buildCCStreamUsageSSELine(usage))
			writeLine("")
		}
		break
	}

	if scanErr != nil && !errors.Is(scanErr, context.Canceled) && !errors.Is(scanErr, context.DeadlineExceeded) &&
		!errors.Is(scanErr, errAnthropicNativeStreamIdle) {
		logger.L().Warn("openai chat_completions raw: stream read error",
			zap.Error(scanErr),
			zap.String("request_id", requestID),
		)
	}

	// 客户端取消/断开后上游读失败与上游截断不可区分（取消会连带取消上游请求），
	// 沿用既有语义：按已收到的用量正常收尾计费，不判为上游故障。
	clientAborted := clientDisconnected || errors.Is(c.Request.Context().Err(), context.Canceled)
	if clientAborted {
		capture.markError(context.Canceled, true, false)
	}

	// 上游在任何终止信号之前结束：连接被 reset（scanErr != nil）或干净 EOF。
	// 两者都不能再记成功——此前统一返回 nil error，把上游截断伪装成
	// `HTTP 200 + usage 0/0`，客户端收到半截回答且 Ops 侧完全无感。
	if !clientAborted && (terminal.IsTruncated(clientOutputStarted) || scanErr != nil) {
		cause := scanErr
		if cause == nil {
			cause = ErrOpenAIUpstreamStreamTruncated
		}
		logger.L().Warn("openai chat_completions raw: upstream stream truncated before terminal chunk",
			zap.Error(cause),
			zap.String("request_id", requestID),
			zap.Int64("account_id", account.ID),
			zap.String("upstream_model", upstreamModel),
			zap.Bool("saw_sse_data", terminal.sawDataLine),
			zap.Bool("client_output_started", clientOutputStarted),
		)
		capture.markError(cause, false, errors.Is(deadlineCtx.Err(), context.DeadlineExceeded))
		if !clientOutputStarted {
			// 响应头尚未提交：可以透明换号重试，客户端不会看到半截流。
			return nil, newOpenAIRawStreamTruncatedFailoverError(c, account, requestID, cause)
		}
		// 已写出语义字节：无法再 failover，改为带类型的上游错误。handler 会据此
		// 补发 SSE error 帧并把本次请求计入 SLA 失败。
		recordOpenAIRawStreamTruncation(c, account, requestID, cause, "http_error")
		return resultWithUsage(), newOpenAIUpstreamStreamReadError(cause)
	}

	if scanErr == nil && !clientDisconnected && !clientOutputStarted {
		if refusalDetector.IsSilentRefusal() {
			return nil, newOpenAISilentRefusalFailoverError(c, account, requestID)
		}
		if len(pendingLines) > 0 {
			writeStreamHeaders()
			for _, pending := range pendingLines {
				if n, werr := c.Writer.WriteString(pending + "\n"); werr != nil || n != len(pending)+1 {
					clientDisconnected = true
					logger.L().Debug("openai chat_completions raw: client disconnected during final flush",
						zap.Error(werr),
						zap.String("request_id", requestID),
					)
					break
				}
				capture.deliveredLine(pending)
			}
			if !clientDisconnected {
				c.Writer.Flush()
				clientOutputStarted = true
			}
		}
	}

	if !clientAborted && !clientDisconnected && terminal.Terminated() {
		capture.markCompleted("completed")
	}
	return resultWithUsage(), nil
}

// ensureOpenAIChatStreamUsage 确保 raw Chat Completions 流式请求会让上游返回 usage。
// usage 也会继续向下游透传，支持级联代理和下游计费系统。
func ensureOpenAIChatStreamUsage(body []byte) ([]byte, error) {
	updated, err := sjson.SetBytes(body, "stream_options.include_usage", true)
	if err != nil {
		return body, err
	}
	return updated, nil
}

func isOpenAIChatUsageOnlyStreamChunk(payload string) bool {
	if strings.TrimSpace(payload) == "" {
		return false
	}
	if !gjson.Get(payload, "usage").Exists() {
		return false
	}
	choices := gjson.Get(payload, "choices")
	return choices.Exists() && choices.IsArray() && len(choices.Array()) == 0
}

// extractCCStreamUsage 从单个 CC 流式 chunk 的 payload 中提取 usage 字段。
// CC 协议中 usage 仅出现在末尾 chunk（且仅当 include_usage 生效时），
// 但上游可能在多个 chunk 中重复——总是用最新值。
func extractCCStreamUsage(payload string) *OpenAIUsage {
	usageResult := gjson.Get(payload, "usage")
	if !usageResult.Exists() || !usageResult.IsObject() {
		return nil
	}
	u, ok := openAIUsageFromGJSON(usageResult)
	if !ok {
		return nil
	}
	return &u
}

// bufferRawChatCompletions 透传上游 CC 非流式 JSON 响应。
func (s *OpenAIGatewayService) bufferRawChatCompletions(
	c *gin.Context,
	resp *http.Response,
	account *Account,
	originalModel string,
	billingModel string,
	upstreamModel string,
	reasoningEffort *string,
	serviceTier *string,
	startTime time.Time,
) (*OpenAIForwardResult, error) {
	requestID := resp.Header.Get("x-request-id")
	capture := ensureOpenAIChatUsageCapture(c, resp, account)
	resultWithUsage := func() *OpenAIForwardResult {
		evidence := capture.snapshot()
		outcome := capture.outcome.Snapshot()
		return &OpenAIForwardResult{
			ChatUsage: evidence, Outcome: &outcome,
			ClientDisconnect: outcome.DisconnectSource == DisconnectSourceClient,
			RequestID:        requestID, UpstreamHeaders: resp.Header, Usage: capture.current.Usage,
			Model: originalModel, BillingModel: billingModel, UpstreamModel: upstreamModel,
			UpstreamResponseModel:         observedUpstreamResponseModel(c),
			UpstreamResponseModelConflict: observedUpstreamResponseModelConflict(c),
			UpstreamResponseServiceTier:   observedUpstreamResponseServiceTier(c),
			ReasoningEffort:               reasoningEffort, ServiceTier: resolvedOpenAIUpstreamServiceTier(c, serviceTier),
			Stream: false, Duration: time.Since(startTime),
		}
	}

	// Preserve a complete JSON usage object even when the final read returns an
	// error. The shared reader intentionally discards bytes on error, which is
	// unsuitable for usage accounting after an accepted provider response.
	limit := resolveUpstreamResponseReadLimit(s.cfg)
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(respBody)) > limit {
		respBody = nil
		err = fmt.Errorf("%w: limit=%d", ErrUpstreamResponseBodyTooLarge, limit)
		setOpsUpstreamError(c, http.StatusBadGateway, "upstream response too large", "")
		openAITooLargeError(c)
	}
	capture.observe(string(respBody))
	if openAIChatHasError(string(respBody)) {
		capture.rejectEmptyAttempt()
	}
	observer := upstreamResponseModelObserverFromContext(c)
	if observer == nil {
		observer = beginUpstreamResponseModelObservation(c)
	}
	if gjson.ValidBytes(respBody) {
		observer.ObserveOpenAI(respBody, strings.TrimSpace(gjson.GetBytes(respBody, "type").String()))
	}
	if err != nil {
		clientCanceled := errors.Is(c.Request.Context().Err(), context.Canceled)
		capture.markError(err, clientCanceled, errors.Is(c.Request.Context().Err(), context.DeadlineExceeded) || errors.Is(err, ErrUpstreamResponseBodyTooLarge))
		if !clientCanceled && !errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
			writeChatCompletionsError(c, http.StatusBadGateway, "api_error", "Failed to read upstream response")
		}
		return resultWithUsage(), fmt.Errorf("read upstream body: %w", err)
	}
	if !gjson.ValidBytes(respBody) || openAIChatHasError(string(respBody)) {
		capture.rejectEmptyAttempt()
		err := errors.New("upstream chat returned an invalid or error response")
		capture.markError(err, false, false)
		writeChatCompletionsError(c, http.StatusBadGateway, "api_error", "Invalid upstream response")
		return resultWithUsage(), err
	}
	if errors.Is(c.Request.Context().Err(), context.Canceled) {
		capture.markError(context.Canceled, true, false)
		return resultWithUsage(), context.Canceled
	}
	usage := capture.current.Usage
	responseModel := gjson.GetBytes(respBody, "model").String()
	if requiresBillableGrokChatUsage(account, billingModel, upstreamModel, responseModel) && !hasBillableGrokChatUsage(usage) {
		upstreamRequestID := firstNonEmpty(requestID, resp.Header.Get("xai-request-id"))
		return nil, newGrokMissingUsageFailoverError(c, account, upstreamRequestID)
	}
	respBody = applyRawChatCompletionsReasoningCompatResponse(account, upstreamModel, respBody)
	respBody = s.replaceModelInResponseBody(respBody, upstreamModel, originalModel)

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		c.Writer.Header().Set("Content-Type", ct)
	} else {
		c.Writer.Header().Set("Content-Type", "application/json")
	}
	c.Writer.WriteHeader(http.StatusOK)
	n, writeErr := c.Writer.Write(respBody)
	if writeErr == nil && n != len(respBody) {
		writeErr = io.ErrShortWrite
	}
	if writeErr != nil {
		capture.markError(writeErr, true, false)
	} else {
		_ = capture.delivered.ObserveJSONPayload(ResponseOutcomeProtocolOpenAI, respBody)
		_ = capture.outcome.ObserveJSONPayload(ResponseOutcomeProtocolOpenAI, respBody)
		observeOpenAIChatReasoningAlias(capture.delivered, string(respBody))
		observeOpenAIChatReasoningAlias(capture.outcome, string(respBody))
		capture.delivered.ObserveEvent(n)
		capture.outcome.ObserveEvent(n)
		capture.markCompleted("http_response")
	}
	return resultWithUsage(), nil
}

// buildOpenAIChatCompletionsURL 拼接上游 Chat Completions 端点 URL。
//
//   - base 已是 /chat/completions：原样返回
//   - base 以 /v1 结尾：追加 /chat/completions
//   - base 以其他版本段结尾（如 /v4）：追加 /chat/completions
//   - 其他情况：追加 /v1/chat/completions
//
// 与 buildOpenAIResponsesURL 是姐妹函数。
func buildOpenAIChatCompletionsURL(base string) string {
	return buildOpenAIEndpointURL(base, "/v1/chat/completions")
}
