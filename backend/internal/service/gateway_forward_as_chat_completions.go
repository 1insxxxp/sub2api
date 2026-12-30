package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

// ForwardAsChatCompletions accepts an OpenAI Chat Completions API request body,
// converts it to Anthropic Messages format (chained via Responses format),
// forwards to the Anthropic upstream, and converts the response back to Chat
// Completions format. This enables Chat Completions clients to access Anthropic
// models through Anthropic platform groups.
func (s *GatewayService) ForwardAsChatCompletions(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *ParsedRequest,
) (*ForwardResult, error) {
	if accountContinuationShouldManage(ctx, account) {
		return runForwardWithAccountContinuation(ctx, c, account, body, AccountContinuationChat, accountContinuationBodyModel(body), accountContinuationBodyStream(body),
			func(roundCtx context.Context, roundBody []byte) (*ForwardResult, error) {
				return s.ForwardAsChatCompletions(roundCtx, c, account, roundBody, parsed)
			})
	}

	startTime := time.Now()
	if err := rejectGeminiAccountOnAnthropicChain(account); err != nil {
		return nil, err
	}

	// 1. Parse Chat Completions request
	var ccReq apicompat.ChatCompletionsRequest
	if err := json.Unmarshal(chatBodyForAnthropicCacheDecode(body), &ccReq); err != nil {
		return nil, fmt.Errorf("parse chat completions request: %w", err)
	}
	routeModel := ccReq.Model
	originalModel := gatewayPublicModel(c.Request.Context(), routeModel)
	clientStream := ccReq.Stream
	var group *Group
	if parsed != nil {
		group = s.groupForReasoningEffort(ctx, parsed.GroupID)
	}

	// Resolve the final upstream model before model-specific conversion.
	mappedModel := routeModel
	if account.Type == AccountTypeAPIKey || account.Type == AccountTypeServiceAccount {
		mappedModel = account.GetMappedModel(routeModel)
	}
	if mappedModel == routeModel && account.Platform == PlatformAnthropic && account.Type == AccountTypeServiceAccount {
		normalized := normalizeVertexAnthropicModelID(claude.NormalizeModelID(routeModel))
		if normalized != routeModel {
			mappedModel = normalized
		}
	} else if mappedModel == routeModel && account.Platform == PlatformAnthropic && account.Type != AccountTypeAPIKey {
		normalized := claude.NormalizeModelID(routeModel)
		if normalized != routeModel {
			mappedModel = normalized
		}
	}

	// Convert CC → Responses → Anthropic (chained conversion).
	// Claude refuses (reasoning_extraction) when earlier turns show reasoning as
	// visible text, so it is dropped here; other upstreams still get it back.
	if rejectsVisibleHistoryReasoning(mappedModel) {
		dropChatHistoryReasoning(ccReq.Messages)
	}
	responsesReq, err := apicompat.ChatCompletionsToResponsesWithOptions(&ccReq, apicompat.ChatCompletionsToResponsesOptions{
		// Preserve the client budget across the intermediate Responses format.
		MinOutputTokens:         0,
		ReplayAnthropicThinking: chatReplaysAnthropicThinking(mappedModel),
		PreserveCacheControl:    true,
	})
	if err != nil {
		writeChatInputAudioValidationError(c, err)
		return nil, fmt.Errorf("convert chat completions to responses: %w", err)
	}
	if err := validateClaude55Request(body, mappedModel); err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	responsesReq.Model = mappedModel
	omitGeneratedEffort, err := prepareChatAnthropicReasoning(body, responsesReq, group)
	if err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	anthropicReq, err := apicompat.ResponsesToAnthropicRequestWithDefaultMaxTokens(responsesReq, defaultAnthropicOutputTokens(account, mappedModel))
	if err != nil {
		if isClaude55SignedThinkingModel(mappedModel) {
			writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		}
		return nil, fmt.Errorf("convert responses to anthropic: %w", err)
	}
	if omitGeneratedEffort {
		anthropicReq.OutputConfig = nil
	}
	// 3. Force upstream streaming
	anthropicReq.Stream = true
	reqStream := true

	// 4. Enable top-level automatic prompt caching for Claude API-key upstreams
	applyChatCompletionsAnthropicAutoCache(account, mappedModel, body, anthropicReq)

	logger.L().Debug("gateway forward_as_chat_completions: model mapping applied",
		zap.Int64("account_id", account.ID),
		zap.String("original_model", originalModel),
		zap.String("mapped_model", mappedModel),
		zap.Bool("client_stream", clientStream),
	)

	// 5. Marshal Anthropic request body
	anthropicBody, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal anthropic request: %w", err)
	}
	anthropicBody, err = applyChatCompletionsAnthropicControls(body, anthropicBody)
	if err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	anthropicBody = applyAnthropicDefaultCacheTTL(anthropicBody, account)
	if rewritten, applied := applyGroupDefaultReasoningEffort(anthropicBody, group, account); applied {
		anthropicBody = rewritten
		logger.LegacyPrintf("service.gateway", "Applied group default reasoning effort for chat completions: group=%d effort=%s", group.ID, group.DefaultReasoningEffort)
	}
	if err := validateClaude55Request(anthropicBody, mappedModel); err != nil {
		writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	if !account.IsOAuth() {
		// OAuth accounts get their id from the mimicry below.
		anthropicBody = withChatCompletionsMetadataUserID(body, anthropicBody)
		if account.Platform == PlatformAnthropic && account.Type == AccountTypeAPIKey && isClaudeAnthropicModel(mappedModel) {
			anthropicBody = withClaudeChatSessionFallback(c, anthropicBody)
		}
	}

	// 6. Apply Claude Code mimicry for OAuth accounts.
	// Chat Completions 协议进来的请求永远不是 Claude Code 客户端，所以对 OAuth 账号
	// 必须完整执行 /v1/messages 主路径上的伪装链路（system 重写 + normalize + metadata 注入），
	// 否则会被 Anthropic 判为第三方应用并扣 extra usage。
	// 见 applyClaudeCodeOAuthMimicryToBody 的 godoc。
	isClaudeCode := false
	shouldMimicClaudeCode := account.IsOAuth() && !isClaudeCode

	if shouldMimicClaudeCode {
		anthropicBody = s.applyClaudeCodeOAuthMimicryToBody(ctx, c, account, anthropicBody, json.RawMessage(gjson.GetBytes(anthropicBody, "system").Raw), mappedModel)
	}
	if injected, _, injectErr := ApplyAccountModelSystemPrompt(anthropicBody, account, mappedModel, ModelSystemPromptClaude); injectErr != nil {
		return nil, fmt.Errorf("inject account model system prompt: %w", injectErr)
	} else {
		anthropicBody = injected
	}

	// 7. Enforce cache_control block limit
	anthropicBody = enforceCacheControlLimit(anthropicBody)

	// 8. Token acquisition and generation share the caller lifetime.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	token, tokenType, err := s.GetAccessToken(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("get access token: %w", err)
	}

	// 9. Get proxy URL
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	upstreamCtx, releaseUpstreamCtx := context.WithCancel(ctx)
	defer releaseUpstreamCtx()
	// 10. Build and send the request, recovering a concurrent token rotation once.
	var upstreamReq *http.Request
	var forwardedBody []byte
	var resp *http.Response
	for retriedRotatedToken, retriedSignature := false, false; ; {
		upstreamReq, forwardedBody, err = s.buildUpstreamRequest(upstreamCtx, c, account, anthropicBody, token, tokenType, mappedModel, reqStream, shouldMimicClaudeCode)
		if err != nil {
			return nil, fmt.Errorf("build upstream request: %w", err)
		}
		resp, err = s.httpUpstream.DoWithTLS(upstreamReq, proxyURL, account.ID, account.Concurrency, s.tlsFPProfileService.ResolveTLSProfile(account))
		if err != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil, s.handleUpstreamTransportError(ctx, c, account, err, OpsUpstreamErrorEvent{
				UpstreamURL: safeUpstreamURL(upstreamReq.URL.String()),
			})
		}
		if resp.StatusCode == http.StatusUnauthorized && !retriedRotatedToken {
			if rotatedToken := s.rotatedClaudeAccessToken(ctx, account, token); rotatedToken != "" {
				_ = resp.Body.Close()
				token = rotatedToken
				retriedRotatedToken = true
				continue
			}
		}
		if resp.StatusCode == http.StatusBadRequest && !retriedSignature {
			// A replayed signature the upstream rejects: retry once without thinking blocks.
			// This does not read the rectifier switches (Enabled, ThinkingSignatureEnabled,
			// APIKeySignatureEnabled): main never sent these blocks on this path, so an API key
			// account on default settings would otherwise get a 400 that main did not produce.
			if deletions := thinkingBlockDeletions(anthropicBody); len(deletions) > 0 {
				respBody, _ := s.readUpstreamErrorBody(resp)
				_ = resp.Body.Close()
				resp.Body = io.NopCloser(bytes.NewReader(respBody))
				// settingService only supplies the custom API key keywords and may be nil.
				if s.isThinkingBlockSignatureError(respBody) || (s.settingService != nil && s.isSignatureErrorPattern(ctx, account, respBody)) {
					if retryBody, ok := applyJSONSpanEdits(anthropicBody, deletions); ok {
						anthropicBody = retryBody
						retriedSignature = true
						continue
					}
				}
			}
		}
		break
	}
	defer func() { _ = resp.Body.Close() }()

	cacheCreationTTLTarget, _ := cacheTTLTargetFromAnthropicRequestBody(forwardedBody)
	// Bill the final Anthropic effort after conversion and account normalization.
	// For example, OpenAI xhigh is forwarded as output_config.effort=max.
	reasoningEffort := NormalizeClaudeOutputEffort(gjson.GetBytes(forwardedBody, "output_config.effort").String())
	reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, forwardedBody, mappedModel)
	if gjson.GetBytes(forwardedBody, "thinking.type").String() == "disabled" {
		reasoningEffort = nil
	}

	// Unblock adapters waiting between SSE events when the client cancels.
	// Capture the body before error handling can replace it.
	responseBody := resp.Body
	stopCloseOnCancel := context.AfterFunc(upstreamCtx, func() { _ = responseBody.Close() })
	defer stopCloseOnCancel()

	// 12. Handle error response with failover
	if failoverErr := s.handleUpstreamModelNotFound(ctx, c, account, resp, originalModel, OpsUpstreamErrorEvent{
		UpstreamURL: safeUpstreamURL(upstreamReq.URL.String()),
	}); failoverErr != nil {
		return nil, failoverErr
	}
	if resp.StatusCode >= 400 {
		respBody, _ := s.readUpstreamErrorBody(resp)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(respBody))

		upstreamMsg := strings.TrimSpace(extractUpstreamErrorMessage(respBody))
		upstreamMsg = sanitizeUpstreamErrorMessage(upstreamMsg)

		safeguardHit := MarkClaudeSafeguardError(c, claudeAccountPlatform(account), resp.StatusCode, respBody, nil)

		// Apply account policies even for statuses outside the default failover list.
		shouldDisable := false
		if !safeguardHit && s.rateLimitService != nil {
			shouldDisable = s.rateLimitService.HandleUpstreamError(ctx, account, resp.StatusCode, resp.Header, respBody, mappedModel)
		}
		if !safeguardHit && (shouldDisable || s.shouldFailoverUpstreamError(resp.StatusCode)) {
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				ProxyID:            opsUpstreamProxyID(account),
				ProxyName:          opsUpstreamProxyName(account),
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			return nil, &UpstreamFailoverError{
				StatusCode:             resp.StatusCode,
				ResponseBody:           respBody,
				RetryableOnSameAccount: !shouldDisable && account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode),
			}
		}

		// Non-failover error: keep the upstream status in Ops, but do not leak
		// upstream-only statuses or messages (for example 410 Gone from a
		// migrated base URL) to the client. Configured passthrough rules win.
		setOpsUpstreamError(c, resp.StatusCode, upstreamMsg, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			ProxyID:            opsUpstreamProxyID(account),
			ProxyName:          opsUpstreamProxyName(account),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: resp.StatusCode,
			UpstreamRequestID:  resp.Header.Get("x-request-id"),
			Kind:               "http_error",
			Message:            upstreamMsg,
		})
		if status, errType, errMsg, matched := applyErrorPassthroughRule(
			c, account.Platform, resp.StatusCode, respBody,
			http.StatusBadGateway, "server_error", "Upstream request failed",
		); matched {
			writeGatewayCCError(c, status, errType, errMsg)
			return nil, fmt.Errorf("upstream error: %d (passthrough rule matched)", resp.StatusCode)
		}

		statusCode, message := mapCompatClientError(resp.StatusCode, upstreamMsg)
		if account != nil && account.IsBedrock() && isBedrockContentFilterError(resp.StatusCode, respBody) && upstreamMsg != "" {
			statusCode, message = http.StatusBadRequest, upstreamMsg
		}
		errType := "server_error"
		if statusCode == http.StatusBadRequest && GetOpsCyberPolicy(c) != nil {
			errType = "invalid_request_error"
		}
		writeGatewayCCError(c, statusCode, errType, message)
		return nil, fmt.Errorf("upstream error: %d %s", resp.StatusCode, upstreamMsg)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 && s.rateLimitService != nil && account.IsAnthropicOAuthOrSetupToken() {
		s.rateLimitService.UpdateSessionWindow(ctx, account, resp.Header)
	}

	// 13. Handle normal response
	// Read Anthropic SSE → convert to Responses events → convert to CC format
	var result *ForwardResult
	var handleErr error
	if clientStream {
		writerSizeBeforeStream := c.Writer.Size()
		result, handleErr = s.handleCCStreamingFromAnthropicWithContinuation(resp, c, originalModel, mappedModel, cacheCreationTTLTarget, reasoningEffort, startTime, domain.AntiTruncationPolicy{}, nil)
		var sseErr *sseStreamErrorEventError
		switch {
		case result == nil && !IsResponseCommitted(c) && errors.As(handleErr, &sseErr):
			return nil, s.sseStreamErrorEventFailover(ctx, c, account, resp, sseErr.RawData, mappedModel, c.Writer.Size() != writerSizeBeforeStream)
		case errors.Is(handleErr, errAnthropicNativeStreamIdle) && s.rateLimitService != nil:
			s.rateLimitService.HandleStreamTimeout(ctx, account, originalModel)
		}

	} else {
		result, handleErr = s.handleCCBufferedFromAnthropic(resp, c, originalModel, mappedModel, cacheCreationTTLTarget, reasoningEffort, startTime)
	}

	prepareAnthropicInputTokenEstimate(result, forwardedBody)
	if result != nil && result.ClientDisconnect {
		logger.FromContext(ctx).Info("gateway.cc.client_disconnected_upstream_stopped",
			zap.Int64("account_id", account.ID),
			zap.String("model", originalModel),
			zap.String("upstream_request_id", result.RequestID),
			zap.Int64("duration_ms", result.Duration.Milliseconds()),
			zap.Int("observed_input_tokens", result.Usage.InputTokens),
			zap.Int("observed_output_tokens", result.Usage.OutputTokens))
	}
	return result, handleErr
}

func ccRequestCanceled(c *gin.Context) bool {
	return c != nil && c.Request != nil && c.Request.Context().Err() != nil
}

// The Responses intermediate has no Anthropic thinking control. Restore explicit
// opt-out before group defaults can enable native thinking alongside preset text.
func applyChatCompletionsThinkingDisabled(body []byte, req *apicompat.AnthropicRequest) {
	if gjson.GetBytes(body, "thinking.type").String() != "disabled" {
		return
	}
	req.Thinking = &apicompat.AnthropicThinking{Type: "disabled"}
	req.OutputConfig = nil
}

// extractCCReasoningEffortFromBody reads reasoning effort from a Chat Completions
// request body. It checks both nested (reasoning.effort) and flat (reasoning_effort)
// formats used by OpenAI-compatible clients.
func extractCCReasoningEffortFromBody(body []byte, modelCandidates ...string) *string {
	raw := strings.TrimSpace(gjson.GetBytes(body, "reasoning.effort").String())
	if raw == "" {
		raw = strings.TrimSpace(gjson.GetBytes(body, "reasoning_effort").String())
	}
	if raw == "" {
		return nil
	}
	model := firstNonEmpty(modelCandidates...)
	if model == "" {
		model = strings.TrimSpace(gjson.GetBytes(body, "model").String())
	}
	normalized := normalizeOpenAIUsageReasoningEffort(raw, model)
	if normalized == "" {
		return nil
	}
	return &normalized
}

// chatReplaysAnthropicThinking reports whether Chat carries signed thinking blocks for the
// upstream model: one that signs them, under a name /v1/messages also treats as Claude.
// A prefixed spelling such as anthropic/claude-opus-5-5 passes the first test only.
func chatReplaysAnthropicThinking(mappedModel string) bool {
	return isClaude55SignedThinkingModel(mappedModel) && ShouldPreFilterThinkingBlocks(mappedModel)
}

// thinkingBlockDeletions returns the edits that delete the thinking and redacted_thinking
// blocks of an Anthropic request, and any message left empty, each with one adjacent comma.
// It only reads body. Applying the edits leaves every other byte as first sent.
func thinkingBlockDeletions(body []byte) []jsonSpanEdit {
	view := openAIWSPayloadStringView(body)
	var edits []jsonSpanEdit
	deleteItems := func(items []gjson.Result, drop func(gjson.Result) bool) {
		kept := false
		for i, item := range items {
			if !drop(item) {
				kept = true
				continue
			}
			start, end := item.Index, item.Index+len(item.Raw)
			if kept {
				start = items[i-1].Index + len(items[i-1].Raw)
			} else if i+1 < len(items) {
				end = items[i+1].Index
			}
			edits = append(edits, jsonSpanEdit{start: start, end: end, originalRaw: view[start:end]})
		}
	}
	isThinking := func(block gjson.Result) bool {
		t := block.Get("type").String()
		return t == "thinking" || t == "redacted_thinking"
	}
	deleteItems(gjson.Get(view, "messages").Array(), func(msg gjson.Result) bool {
		content := msg.Get("content")
		if !content.IsArray() {
			return false
		}
		blocks := content.Array()
		if len(blocks) > 0 && !slices.ContainsFunc(blocks, func(b gjson.Result) bool { return !isThinking(b) }) {
			return true
		}
		deleteItems(blocks, isThinking)
		return false
	})
	return edits
}

// handleCCBufferedFromAnthropic reads Anthropic SSE events, assembles the full
// response, then converts Anthropic → Responses → Chat Completions.
func (s *GatewayService) handleCCBufferedFromAnthropic(
	resp *http.Response,
	c *gin.Context,
	originalModel string,
	mappedModel string,
	cacheCreationTTLTarget string,
	reasoningEffort *string,
	startTime time.Time,
) (*ForwardResult, error) {
	observer := beginUpstreamResponseModelObservation(c)
	requestID := resp.Header.Get("x-request-id")
	outcomeCollector := NewResponseOutcomeCollector(http.StatusOK, resp.StatusCode)

	scanner := bufio.NewScanner(resp.Body)
	maxLineSize := defaultMaxLineSize
	if s.cfg != nil && s.cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = s.cfg.Gateway.MaxLineSize
	}
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
	scanner.Split(newBoundedSSESplit(s.cfg, maxLineSize, nil))

	var finalResp *apicompat.AnthropicResponse
	var usage ClaudeUsage
	resultWithUsage := func(clientDisconnected bool) *ForwardResult {
		outcome := outcomeCollector.Snapshot()
		result := &ForwardResult{
			UpstreamResponseModel:         observer.Model(),
			UpstreamResponseModelConflict: observer.Conflict(),
			UpstreamResponseServiceTier:   observer.ServiceTier(),
			RequestID:                     requestID,
			UpstreamHeaders:               resp.Header,
			Usage:                         usage,
			Model:                         originalModel,
			CacheCreationTTLTarget:        cacheCreationTTLTarget,
			UpstreamModel:                 mappedModel,
			ReasoningEffort:               reasoningEffort,
			Stream:                        false,
			Duration:                      time.Since(startTime),
			ClientDisconnect:              clientDisconnected,
			Outcome:                       &outcome,
		}
		if clientDisconnected {
			// Buffered clients received no response body and have no stream collector.
			zero := 0
			result.DeliveredOutputTokens = &zero
		}
		return result
	}
	streamStatus := &anthropicCompatStream{body: resp.Body}

	for !ccRequestCanceled(c) && scanner.Scan() {
		if ccRequestCanceled(c) {
			break
		}
		line := scanner.Text()
		// SSE 规范允许 `event:xxx`（冒号后无空格）：Kimi 等 Anthropic 兼容上游
		// 返回紧凑格式，严格匹配 "event: " 会丢弃全部事件（#4653 同根因）。
		if _, ok := extractOpenAISSEEventLine(line); !ok {
			continue
		}

		if !scanner.Scan() || ccRequestCanceled(c) {
			break
		}
		payload, ok := extractOpenAISSEDataLine(scanner.Text())
		if !ok {
			continue
		}
		outcomeCollector.ObserveAnthropicSSEData(payload)

		var event apicompat.AnthropicStreamEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			continue
		}

		observer.ObserveAnthropic([]byte(payload))
		MarkClaudeRefusalPayload(c, "", []byte(payload), &usage)
		streamStatus.observe(&event, payload)
		if streamStatus.upstreamErrType != "" {
			break
		}

		// message_start carries the initial response structure and cache usage
		if event.Type == "message_start" && event.Message != nil {
			finalResp = event.Message
			mergeAnthropicUsage(&usage, event.Message.Usage)
		}

		// message_delta carries final usage and stop_reason
		if event.Type == "message_delta" {
			if event.Usage != nil {
				mergeAnthropicUsage(&usage, *event.Usage)
			}
			if event.Delta != nil && event.Delta.StopReason != "" && finalResp != nil {
				finalResp.StopReason = apicompat.AnthropicStopReasonPtr(event.Delta.StopReason)
			}
		}
		if event.Type == "content_block_start" && event.ContentBlock != nil && finalResp != nil {
			finalResp.Content = append(finalResp.Content, *event.ContentBlock)
		}
		if event.Type == "content_block_delta" && event.Delta != nil && finalResp != nil && event.Index != nil {
			idx := *event.Index
			if idx >= 0 && idx < len(finalResp.Content) {
				switch event.Delta.Type {
				case "text_delta":
					finalResp.Content[idx].Text += event.Delta.Text
				case "thinking_delta":
					finalResp.Content[idx].Thinking += event.Delta.Thinking
				case "signature_delta":
					finalResp.Content[idx].Signature += event.Delta.Signature
				case "input_json_delta":
					finalResp.Content[idx].Input = appendRawJSON(finalResp.Content[idx].Input, event.Delta.PartialJSON)
				}
			}
		}
	}

	if ccRequestCanceled(c) {
		outcomeCollector.MarkStreamError(c.Request.Context().Err(), true)
		if finalResp == nil {
			return nil, c.Request.Context().Err()
		}
		// Return observed usage for settlement; an error would make the CC
		// handler discard it. The outcome records cancellation, not success.
		return resultWithUsage(true), nil
	}

	if err := scanner.Err(); err != nil {
		outcomeCollector.MarkStreamError(err, false)
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			logger.L().Warn("forward_as_cc buffered: read error",
				zap.Error(err),
				zap.String("request_id", requestID),
			)
		}
	} else if !outcomeCollector.Snapshot().StreamCompleted {
		outcomeCollector.MarkStreamError(errors.New("missing terminal event"), false)
	}

	streamStatus.readErr = scanner.Err()
	if failure := streamStatus.failure(); failure != nil {
		_ = resp.Body.Close()
		writeGatewayCCError(c, http.StatusBadGateway, "server_error", failure.message)
		return resultWithUsage(false), failure.err
	}

	if finalResp == nil {
		writeGatewayCCError(c, http.StatusBadGateway, "server_error", "Upstream stream ended without a response")
		return nil, fmt.Errorf("upstream stream ended without response")
	}

	// Update usage from accumulated delta
	normalizeAnthropicEventUsageForResponses(&apicompat.AnthropicStreamEvent{Message: finalResp}, usage)

	// Chain: Anthropic → Responses → Chat Completions
	if chatReplaysAnthropicThinking(mappedModel) {
		finalResp.Model = mappedModel
	}
	responsesResp := apicompat.AnthropicToResponsesResponse(finalResp)
	ccResp := apicompat.ResponsesToChatCompletionsWithOptions(responsesResp, originalModel, apicompat.ResponsesToChatCompletionsOptions{
		AnthropicReasoningDetails: chatReplaysAnthropicThinking(mappedModel),
	})

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	// 非流式响应必须是 application/json。上游被强制流式后会返回
	// Content-Type: text/event-stream，经 WriteFilteredHeaders 透传后会污染
	// 响应头；而 c.Data/c.JSON 走 Gin 的 writeContentType（仅当头不存在时才设置），
	// 无法覆盖已存在的 SSE 头。这里显式 Set 强制改回 JSON，避免下游中间层
	// （如 new-api）按 Content-Type 误判为流式。
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	if ccRequestCanceled(c) {
		outcomeCollector.MarkStreamError(c.Request.Context().Err(), true)
		return resultWithUsage(true), nil
	}
	// Marshal then bytes-replace so tool name mapping is reversed at byte level
	// (parity with Parrot non-stream flow that marshals → restore → emit).
	if respBytes, err := json.Marshal(ccResp); err == nil {
		respBytes = reverseToolNamesIfPresent(c, respBytes)
		c.Data(http.StatusOK, "application/json; charset=utf-8", respBytes)
	} else {
		c.JSON(http.StatusOK, ccResp)
	}

	return resultWithUsage(false), nil
}

type anthropicBufferedEvent struct {
	event   apicompat.AnthropicStreamEvent
	payload string
}

func (s *GatewayService) handleCCStreamingFromAnthropicWithContinuation(
	resp *http.Response,
	c *gin.Context,
	originalModel string,
	mappedModel string,
	cacheCreationTTLTarget string,
	reasoningEffort *string,
	startTime time.Time,
	antiTruncationPolicy domain.AntiTruncationPolicy,
	continueRequest func(context.Context, string, int) (*http.Response, error),
) (*ForwardResult, error) {
	observer := beginUpstreamResponseModelObservation(c)
	requestID := resp.Header.Get("x-request-id")
	outcomeCollector := NewResponseOutcomeCollector(http.StatusOK, resp.StatusCode)

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	// Use Anthropic→Responses state machine, then convert Responses→CC
	anthState := apicompat.NewAnthropicEventToResponsesState()
	anthState.Model = originalModel
	anthState.PreserveThinkingSignatures = chatReplaysAnthropicThinking(mappedModel)
	ccState := apicompat.NewResponsesEventToChatState()
	ccState.Model = originalModel
	ccState.AnthropicReasoningDetails = chatReplaysAnthropicThinking(mappedModel)
	toolNameRestorer := newToolNameStreamRestorer(toolNameRewriteFromContext(c))

	var usage ClaudeUsage
	var completedUsage ClaudeUsage
	var roundUsage ClaudeUsage
	var firstTokenMs *int
	firstChunk := true
	clientDisconnected := false
	writerSizeBeforeStream := c.Writer.Size()
	var stream *anthropicCompatStream
	defer func() {
		if stream != nil {
			stream.stop()
		}
	}()
	antiTruncationRounds := 0
	budgetOutputTokens := 0
	var assistantText strings.Builder
	maxRounds := antiTruncationPolicy.MaxRounds
	if maxRounds <= 0 {
		maxRounds = 1
	}
	maxDuration := time.Duration(antiTruncationPolicy.MaxDurationSeconds) * time.Second
	if maxDuration <= 0 {
		maxDuration = 180 * time.Second
	}
	maxOutputTokens := antiTruncationPolicy.MaxOutputTokens
	requestCtx := context.Background()
	if c.Request != nil {
		requestCtx = c.Request.Context()
	}
	deadlineCtx := requestCtx
	var responseBodyMu sync.Mutex
	closeResponseBody := func() {
		responseBodyMu.Lock()
		body := resp.Body
		responseBodyMu.Unlock()
		if body != nil {
			_ = body.Close()
		}
	}
	stopCloseOnCancel := context.AfterFunc(deadlineCtx, closeResponseBody)
	defer func() { stopCloseOnCancel() }()

	resultWithUsage := func() *ForwardResult {
		outcome := outcomeCollector.Snapshot()
		return &ForwardResult{
			RequestID:                     requestID,
			UpstreamHeaders:               resp.Header,
			Usage:                         usage,
			Model:                         originalModel,
			CacheCreationTTLTarget:        cacheCreationTTLTarget,
			UpstreamModel:                 mappedModel,
			ReasoningEffort:               reasoningEffort,
			Stream:                        true,
			Duration:                      time.Since(startTime),
			FirstTokenMs:                  firstTokenMs,
			AntiTruncationRounds:          antiTruncationRounds,
			ClientDisconnect:              clientDisconnected,
			Outcome:                       &outcome,
			UpstreamResponseModel:         observer.Model(),
			UpstreamResponseModelConflict: observer.Conflict(),
			UpstreamResponseServiceTier:   observer.ServiceTier(),
		}
	}

	writeChunk := func(chunk apicompat.ChatCompletionsChunk) bool {
		if clientDisconnected || ccRequestCanceled(c) {
			clientDisconnected = true
			return true
		}
		sse, err := apicompat.ChatChunkToSSE(chunk)
		if err != nil {
			return false
		}
		// Reverse tool name mapping: fake → real, per-chunk bytes.Replace.
		// c 可能持有请求侧注入的 ToolNameRewrite；无则仅做静态前缀还原。
		out := reverseToolNamesIfPresentString(c, sse)
		if _, err := fmt.Fprint(c.Writer, out); err != nil {
			clientDisconnected = true
			stream.markClientDisconnected()
			logger.L().Info("forward_as_cc stream: client disconnected, stopping upstream",
				zap.String("upstream_request_id", requestID),
			)
			return true
		}
		return false
	}

	refreshUsage := func() {
		usage = completedUsage
		addClaudeUsage(&usage, roundUsage)
	}
	writeEvent := func(event *apicompat.AnthropicStreamEvent) bool {
		responsesEvents := apicompat.AnthropicEventToResponsesEvents(event, anthState)
		for _, resEvt := range responsesEvents {
			ccChunks := apicompat.ResponsesEventToChatChunks(&resEvt, ccState)
			for _, chunk := range ccChunks {
				if writeChunk(chunk) {
					return true
				}
			}
		}
		c.Writer.Flush()
		clientDisconnected = ccRequestCanceled(c)
		return clientDisconnected
	}
	processAnthropicEvent := func(event *apicompat.AnthropicStreamEvent, payload string, usageAlreadyMerged bool) bool {
		if event == nil {
			return false
		}
		outcomeCollector.ObserveAnthropicSSEData(payload)
		if event.Type == "ping" {
			if _, err := fmt.Fprint(c.Writer, ": ping\n\n"); err != nil {
				clientDisconnected = true
				stream.markClientDisconnected()
				return true
			}
			c.Writer.Flush()
			return false
		}
		if firstChunk {
			firstChunk = false
			ms := int(time.Since(startTime).Milliseconds())
			firstTokenMs = &ms
		}

		// Extract usage from message_delta
		if !usageAlreadyMerged && event.Type == "message_delta" && event.Usage != nil {
			mergeAnthropicUsage(&roundUsage, *event.Usage)
			refreshUsage()
		}
		// Also capture usage from message_start (carries cache fields)
		if !usageAlreadyMerged && event.Type == "message_start" && event.Message != nil {
			mergeAnthropicUsage(&roundUsage, event.Message.Usage)
			refreshUsage()
		}
		if clientDisconnected || ccRequestCanceled(c) {
			clientDisconnected = true
			return true
		}

		// Keep the outward Responses/Chat usage on the same normalized buckets used
		// for billing, including converter handlers that consume event usage.
		syncAnthropicResponsesUsage(anthState, usage)
		normalizeAnthropicEventUsageForResponses(event, usage)
		if applyClaudeChatOutputUsageFallback(anthState, usage, assistantText.String(), 0) {
			ccState.IncludeUsage = true
		}

		if toolNameRestorer == nil {
			return writeEvent(event)
		}
		raw := streamEventBytes(payload)
		var restored [2][]byte
		n := toolNameRestorer.restoreInto(raw, &restored)
		for _, data := range restored[:n] {
			// Keep the normalized usage on unchanged message events.
			next := event
			if !bytes.Equal(raw, data) {
				next = new(apicompat.AnthropicStreamEvent)
				if err := json.Unmarshal(data, next); err != nil {
					continue
				}
			}
			if writeEvent(next) {
				return true
			}
		}
		return false
	}

	var streamErr error
	var finalTerminal []anthropicBufferedEvent
	continuationSafe := continueRequest != nil
	for {
		stream = newAnthropicCompatStream(s.cfg, c, resp, "forward_as_cc", requestID)
		roundTerminal := make([]anthropicBufferedEvent, 0, 2)
		roundStopReason := ""
		sawSemanticText := false
		sawMessageStop := false
		var roundAssistantText strings.Builder
		for !ccRequestCanceled(c) {
			line, ok := stream.nextLine()
			if !ok {
				break
			}
			if deadlineCtx.Err() != nil {
				streamErr = deadlineCtx.Err()
				break
			}
			if _, ok := extractOpenAISSEEventLine(line); !ok {
				continue
			}
			dataLine, ok := stream.nextLine()
			if !ok || ccRequestCanceled(c) {
				break
			}
			payload, ok := extractOpenAISSEDataLine(dataLine)
			if !ok {
				continue
			}
			var event apicompat.AnthropicStreamEvent
			if err := json.Unmarshal([]byte(payload), &event); err != nil {
				continue
			}
			// Preserve received usage even when the client did not request a usage chunk.
			ccState.IncludeUsage = ccState.IncludeUsage || anthropicChatStreamHasUsage(&event, payload)
			observer.ObserveAnthropic([]byte(payload))
			stream.observe(&event, payload)
			if stream.upstreamErrType != "" {
				break
			}

			switch event.Type {
			case "content_block_start":
				if event.ContentBlock != nil && event.ContentBlock.Type == "text" && event.ContentBlock.Text != "" {
					_, _ = assistantText.WriteString(event.ContentBlock.Text)
				} else if event.ContentBlock != nil && event.ContentBlock.Type != "text" {
					continuationSafe = false
				}
			case "content_block_delta":
				if event.Delta == nil || event.Delta.Type != "text_delta" {
					continuationSafe = false
				} else if event.Delta.Text != "" {
					sawSemanticText = true
					_, _ = assistantText.WriteString(event.Delta.Text)
					_, _ = roundAssistantText.WriteString(event.Delta.Text)
				}
			case "message_delta":
				if event.Delta != nil {
					roundStopReason = event.Delta.StopReason
				}
				if continueRequest != nil {
					if event.Usage != nil {
						mergeAnthropicUsage(&roundUsage, *event.Usage)
						refreshUsage()
					}
					roundTerminal = append(roundTerminal, anthropicBufferedEvent{event: event, payload: payload})
					continue
				}
			case "message_stop":
				sawMessageStop = true
				if continueRequest != nil {
					roundTerminal = append(roundTerminal, anthropicBufferedEvent{event: event, payload: payload})
					continue
				}
			}
			if processAnthropicEvent(&event, payload, false) {
				outcomeCollector.MarkStreamError(errors.New("client disconnected"), true)
				return resultWithUsage(), nil
			}
		}
		if stream.readErr != nil && !errors.Is(stream.readErr, io.EOF) {
			streamErr = stream.readErr
		}
		if stream.clientDisconnected {
			clientDisconnected = true
		}
		if !clientDisconnected && !ccRequestCanceled(c) {
			flushToolNameCarry(c, c.Writer.Size() != writerSizeBeforeStream, toolNameRestorer, func(event *apicompat.AnthropicStreamEvent) {
				if !clientDisconnected {
					writeEvent(event)
				}
			})
		}
		if stream.upstreamErrType != "" {
			streamErr = &sseStreamErrorEventError{RawData: stream.upstreamErrPayload}
		}
		if deadlineCtx.Err() != nil {
			streamErr = deadlineCtx.Err()
		}
		roundOutputTokens := roundUsage.OutputTokens
		if roundOutputTokens <= 0 && roundAssistantText.Len() > 0 {
			roundOutputTokens = (len([]rune(roundAssistantText.String())) + 3) / 4
		}
		budgetOutputTokens += roundOutputTokens
		cleanEOF := streamErr == nil && !clientDisconnected && !ccRequestCanceled(c)
		shouldContinue := continuationSafe && cleanEOF && sawSemanticText &&
			(roundStopReason == "max_tokens" || (roundStopReason == "" && !sawMessageStop)) &&
			antiTruncationRounds < maxRounds && deadlineCtx.Err() == nil &&
			requestCtx.Err() == nil
		if shouldContinue && maxOutputTokens > 0 {
			remaining := maxOutputTokens - budgetOutputTokens
			if remaining <= 0 {
				shouldContinue = false
			}
		}
		if shouldContinue {
			remaining := 0
			if maxOutputTokens > 0 {
				remaining = maxOutputTokens - budgetOutputTokens
			}
			completedUsage = usage
			roundUsage = ClaudeUsage{}
			refreshUsage()
			// The duration budget belongs to additional rounds only.
			if antiTruncationRounds == 0 {
				stopCloseOnCancel()
				var deadlineCancel context.CancelFunc
				deadlineCtx, deadlineCancel = context.WithTimeout(requestCtx, maxDuration)
				defer deadlineCancel()
				stopCloseOnCancel = context.AfterFunc(deadlineCtx, closeResponseBody)
			}
			nextResp, err := continueRequest(deadlineCtx, assistantText.String(), remaining)
			if err != nil {
				streamErr = err
				finalTerminal = roundTerminal
				break
			}
			if nextResp == nil || nextResp.Body == nil || nextResp.StatusCode >= 400 {
				if nextResp != nil && nextResp.Body != nil {
					_ = nextResp.Body.Close()
				}
				streamErr = fmt.Errorf("anthropic continuation request failed")
				finalTerminal = roundTerminal
				break
			}
			stream.stop()
			stream = nil
			antiTruncationRounds++
			requestID = firstNonEmpty(nextResp.Header.Get("x-request-id"), requestID)
			responseBodyMu.Lock()
			oldBody := resp.Body
			resp = nextResp
			responseBodyMu.Unlock()
			if oldBody != nil {
				_ = oldBody.Close()
			}
			outcomeCollector = NewResponseOutcomeCollector(http.StatusOK, nextResp.StatusCode)
			firstChunk = false
			continue
		}
		finalTerminal = roundTerminal
		break
	}
	for _, terminal := range finalTerminal {
		// Deferred message_delta usage was already merged while scanning. A
		// failed continuation has also moved that round into completedUsage;
		// merging it again here would charge the first round's output twice.
		if processAnthropicEvent(&terminal.event, terminal.payload, true) {
			clientDisconnected = true
			break
		}
	}

	if ccRequestCanceled(c) {
		clientDisconnected = true
		outcomeCollector.MarkStreamError(c.Request.Context().Err(), true)
		// Preserve partial input/cache usage and the delivered-output fallback.
		return resultWithUsage(), nil
	}

	if clientDisconnected {
		outcomeCollector.MarkStreamError(errors.New("client disconnected"), true)
		return resultWithUsage(), nil
	}
	var failure *anthropicCompatStreamFailure
	if stream != nil {
		failure = stream.failure()
	}
	if failure == nil && streamErr != nil && (stream == nil || !stream.sawTerminal) {
		failure = &anthropicCompatStreamFailure{err: streamErr, errType: "stream_read_error", message: "upstream stream interrupted"}
	}
	if failure != nil {
		outcomeCollector.MarkStreamError(failure.err, false)
		return finishAnthropicCompatStreamFailure(c, writerSizeBeforeStream, failure, resultWithUsage(), func() {
			writeAnthropicCompatCCStreamFailure(c, failure)
		})
	}

	// If the Anthropic-compatible upstream omitted output usage or explicitly
	// reported zero despite delivering text, keep the raw provider usage in the
	// ForwardResult but provide the downstream Chat Completions client with the
	// same conservative text estimate used by continuation budgeting.
	if applyClaudeChatOutputUsageFallback(anthState, usage, assistantText.String(), budgetOutputTokens) {
		ccState.IncludeUsage = true
	}

	// Finalize both state machines
	if !clientDisconnected {
		finalResEvents := apicompat.FinalizeAnthropicResponsesStream(anthState)
		for _, resEvt := range finalResEvents {
			ccChunks := apicompat.ResponsesEventToChatChunks(&resEvt, ccState)
			for _, chunk := range ccChunks {
				writeChunk(chunk) //nolint:errcheck
			}
		}
		finalCCChunks := apicompat.FinalizeResponsesChatStream(ccState)
		for _, chunk := range finalCCChunks {
			writeChunk(chunk) //nolint:errcheck
		}
		if !clientDisconnected {
			if ccRequestCanceled(c) {
				clientDisconnected = true
			} else if _, err := fmt.Fprint(c.Writer, "data: [DONE]\n\n"); err != nil {
				clientDisconnected = true
			} else {
				c.Writer.Flush()
				clientDisconnected = ccRequestCanceled(c)
			}
		}
	}

	if clientDisconnected {
		outcomeCollector.MarkStreamError(errors.New("client disconnected"), true)
	}
	return resultWithUsage(), nil
}

// applyClaudeChatOutputUsageFallback fills only the client-facing Responses
// state. The provider usage snapshot returned in ForwardResult remains raw so
// billing and diagnostics can distinguish upstream evidence from our estimate.
// A fallback requires semantic assistant text, so empty responses stay at zero.
func applyClaudeChatOutputUsageFallback(
	state *apicompat.AnthropicEventToResponsesState,
	providerUsage ClaudeUsage,
	deliveredText string,
	estimatedOutputTokens int,
) bool {
	if state == nil || providerUsage.OutputTokens > 0 || state.OutputTokens > 0 || deliveredText == "" {
		return false
	}
	if estimatedOutputTokens <= 0 {
		estimatedOutputTokens = (len([]rune(deliveredText)) + 3) / 4
	}
	if estimatedOutputTokens <= 0 {
		return false
	}
	state.OutputTokens = estimatedOutputTokens
	return true
}

// writeGatewayCCError writes an error in OpenAI Chat Completions format for
// the Anthropic-upstream CC forwarding path. When a slot-wait keepalive has
// already committed HTTP 200 text/event-stream headers, emit an SSE error
// data frame instead of raw JSON.
func writeGatewayCCError(c *gin.Context, statusCode int, errType, message string) {
	MarkResponseCommitted(c)
	if gatewaySSEStarted(c) {
		MarkOpsStreamError(c, errType, message, statusCode)
		payload, err := json.Marshal(gin.H{
			"error": gin.H{
				"type":    errType,
				"message": message,
			},
		})
		if err == nil {
			_, _ = io.WriteString(c.Writer, "data: "+string(payload)+"\n\n")
			c.Writer.Flush()
		}
		return
	}
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"type":    errType,
			"message": message,
		},
	})
}

// anthropicChatStreamHasUsage distinguishes an explicit zero-valued usage object
// from omitted/null usage before the Anthropic→Responses conversion loses that distinction.
func anthropicChatStreamHasUsage(event *apicompat.AnthropicStreamEvent, payload string) bool {
	switch event.Type {
	case "message_start":
		return event.Message != nil && gjson.Get(payload, "message.usage").IsObject()
	case "message_delta":
		return event.Usage != nil
	default:
		return false
	}
}
