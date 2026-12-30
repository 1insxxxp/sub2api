package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// ForwardAsChatCompletions serves OpenAI Chat Completions clients through
// Gemini accounts. It keeps the client-facing response in Chat Completions
// format while routing the upstream call through Gemini native endpoints.
func (s *GeminiMessagesCompatService) ForwardAsChatCompletions(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
) (*ForwardResult, error) {
	if accountContinuationShouldManage(ctx, account) {
		return runForwardWithAccountContinuation(ctx, c, account, body, AccountContinuationChat, accountContinuationBodyModel(body), accountContinuationBodyStream(body),
			func(roundCtx context.Context, roundBody []byte) (*ForwardResult, error) {
				return s.ForwardAsChatCompletions(roundCtx, c, account, roundBody)
			})
	}

	startTime := time.Now()

	var ccReq apicompat.ChatCompletionsRequest
	var seed *int64
	if raw := gjson.GetBytes(body, "seed"); raw.Exists() {
		if err := json.Unmarshal([]byte(raw.Raw), &seed); err != nil {
			return nil, s.writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", "Invalid seed")
		}
	}
	if err := json.Unmarshal(body, &ccReq); err != nil {
		return nil, s.writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
	}
	if strings.TrimSpace(ccReq.Model) == "" {
		return nil, s.writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", "model is required")
	}

	originalModel := ccReq.Model
	clientStream := ccReq.Stream
	// Match the OpenAI-compatible relay behavior used by CPA/New API. Streaming
	// clients receive a terminal usage event by default, while an explicit
	// include_usage=false still opts out.
	includeUsage := ccReq.StreamOptions == nil || ccReq.StreamOptions.IncludeUsage

	// 历史推理内容不回传给 Gemini：Gemini 的思考连续性由 thoughtSignature 承载。
	dropChatHistoryReasoning(ccReq.Messages)

	responsesReq, err := apicompat.ChatCompletionsToResponsesForGeminiWithMinOutputTokens(&ccReq, 0)
	if err != nil {
		if writeChatInputAudioValidationError(c, err) {
			return nil, err
		}
		return nil, s.writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
	}

	anthropicReq, err := apicompat.ResponsesToAnthropicRequestWithDefaultMaxTokens(responsesReq, 0)
	if err != nil {
		return nil, s.writeChatCompletionsError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
	}
	anthropicReq.Stream = clientStream

	claudeBody, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal chat completions compat request: %w", err)
	}

	return s.forwardClaudeBodyAsOpenAI(ctx, c, account, claudeBody, originalModel, clientStream, startTime, geminiOpenAIForwardOptions{
		protocol:       geminiOpenAIProtocolChatCompletions,
		responseFormat: ccReq.ResponseFormat,
		includeUsage:   includeUsage,
		seed:           seed,
	})
}

func (s *GeminiMessagesCompatService) writeGeminiOpenAIError(c *gin.Context, protocol geminiOpenAIProtocol, status int, errType, message string) error {
	if protocol == geminiOpenAIProtocolResponses {
		return s.writeGeminiResponsesError(c, status, errType, errType, "", message)
	}
	return s.writeChatCompletionsError(c, status, errType, message)
}

func (s *GeminiMessagesCompatService) forwardClaudeBodyAsOpenAI(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	claudeBody []byte,
	originalModel string,
	clientStream bool,
	startTime time.Time,
	opts geminiOpenAIForwardOptions,
) (result *ForwardResult, returnErr error) {
	var req struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	if err := json.Unmarshal(claudeBody, &req); err != nil {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "invalid_request_error", "model is required")
	}

	mappedModel := req.Model
	if account.Type == AccountTypeAPIKey || account.Type == AccountTypeServiceAccount {
		mappedModel = account.GetMappedModel(req.Model)
	}

	geminiReq, err := convertClaudeMessagesToGeminiGenerateContent(claudeBody, mappedModel)
	if err != nil {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "invalid_request_error", err.Error())
	}
	if injectedBody, applied, injectErr := ApplyAccountModelSystemPrompt(geminiReq, account, mappedModel, ModelSystemPromptGemini); injectErr != nil {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "invalid_request_error", injectErr.Error())
	} else if applied {
		geminiReq = injectedBody
	}
	if geminiImageGenerationDenied(c, geminiReq, originalModel, req.Model, mappedModel) {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "invalid_request_error", ImageGenerationPermissionMessage())
	}
	geminiReq = ensureGeminiFunctionCallThoughtSignatures(geminiReq)
	geminiReq = applyGeminiCompatThinkingConfig(geminiReq, claudeBody, mappedModel, clientStream)
	geminiReq = applyGeminiChatResponseFormat(geminiReq, opts.responseFormat, mappedModel)
	if opts.seed != nil {
		geminiReq, err = sjson.SetBytes(geminiReq, "generationConfig.seed", *opts.seed)
		if err != nil {
			return nil, fmt.Errorf("set Gemini sampling seed: %w", err)
		}
	}

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	useUpstreamStream := clientStream
	if account.Type == AccountTypeOAuth && !clientStream && strings.TrimSpace(account.GetCredential("project_id")) != "" {
		useUpstreamStream = true
	}

	requestContext := ctx
	firstOutputGuard := (*modelFirstOutputGuard)(nil)
	firstOutputPolicy := ModelFirstOutputTimeoutPolicy{}
	if isImageGenerationModel(originalModel) || isImageGenerationModel(mappedModel) {
		stopModelFirstOutputTraversal(ctx)
	}
	if clientStream && !isImageGenerationModel(originalModel) && !isImageGenerationModel(mappedModel) {
		requestContext, firstOutputGuard, firstOutputPolicy = newModelFirstOutputGuard(ctx, c, s.settingService, account.Platform, originalModel)
		if firstOutputGuard == nil {
			stopKeepalive := startModelFirstOutputKeepalive(c, 15*time.Second)
			defer stopKeepalive()
		}
		if firstOutputGuard != nil {
			defer func() {
				returnErr = preferNextAccountBeforeFirstOutput(returnErr, firstOutputGuard)
				firstOutputGuard.Close()
			}()
			if modelFirstOutputBudgetExhausted(c, time.Now()) {
				return nil, newModelFirstOutputTimeoutFailoverError(c, account, originalModel, firstOutputPolicy, nil)
			}
		}
	}

	buildReq, requestIDHeader := s.buildGeminiChatCompletionsUpstreamRequestFunc(
		account,
		mappedModel,
		geminiReq,
		clientStream,
		useUpstreamStream,
	)

	var resp *http.Response
	var upstreamAttempt *GeminiUpstreamAttempt
	defer func() { finishGeminiUpstreamAttempt(upstreamAttempt, result, returnErr) }()
	// checkedPolicy 是循环内对当前 resp 的错误策略检查结果，未检查时为 nil。
	var checkedPolicy *ErrorPolicyResult
	maxAttempts := s.geminiMaxAttemptsPerAccount()
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		upstreamReq, idHeader, err := buildReq(requestContext)
		if firstOutputGuard != nil {
			if ctx.Err() != nil && !ModelFirstOutputTraversalBudgetExceeded(ctx) {
				return nil, ctx.Err()
			}
			// Credential refresh may consume the entire attempt before an HTTP
			// request exists. Do not send late credentials after its deadline.
			if firstOutputGuard.TimedOut() || modelFirstOutputBudgetExhausted(c, time.Now()) {
				return nil, newModelFirstOutputTimeoutFailoverError(c, account, originalModel, firstOutputPolicy, nil)
			}
		}
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			if failoverErr := s.handleVertexServiceAccountNotFound(ctx, c, account, err); failoverErr != nil {
				return nil, failoverErr
			}
			return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadGateway, "upstream_error", err.Error())
		}
		requestIDHeader = idHeader

		resp, upstreamAttempt, err = s.sendGeminiInference(c, upstreamReq, proxyURL, account, mappedModel, useUpstreamStream)
		if err != nil {
			if firstOutputGuard != nil && firstOutputGuard.TimedOut() && (ctx.Err() == nil || ModelFirstOutputTraversalBudgetExceeded(ctx)) {
				return nil, newModelFirstOutputTimeoutFailoverError(c, account, originalModel, firstOutputPolicy, nil)
			}
			return nil, s.handleUpstreamTransportError(ctx, c, account, err)
		}

		checked, rebuilt := s.checkErrorPolicyInLoop(ctx, account, resp, mappedModel)
		resp = rebuilt
		checkedPolicy = checked
		if checked != nil && *checked != ErrorPolicyNone {
			break
		}

		if firstOutputGuard == nil && resp.StatusCode >= 400 && s.shouldRetryGeminiUpstreamError(account, resp.StatusCode) {
			respBody := s.readUpstreamErrorBody(resp)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusForbidden && isGeminiInsufficientScope(resp.Header, respBody) {
				resp = &http.Response{
					StatusCode: resp.StatusCode,
					Header:     resp.Header.Clone(),
					Body:       io.NopCloser(bytes.NewReader(respBody)),
				}
				break
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				s.handleGeminiUpstreamErrorForModel(ctx, account, resp.StatusCode, resp.Header, respBody, originalModel)
			}
			retryLimit := geminiRetryLimit(resp.StatusCode, maxAttempts)
			if attempt < retryLimit && !GeminiLargeRequestSwitchOn503(ctx, resp.StatusCode) && GeminiLargeRequestRetryAllowed(ctx, 0) {
				upstreamReqID := resp.Header.Get(requestIDHeader)
				if upstreamReqID == "" {
					upstreamReqID = resp.Header.Get("x-goog-request-id")
				}
				upstreamMsg := strings.TrimSpace(extractUpstreamErrorMessage(respBody))
				upstreamMsg = sanitizeUpstreamErrorMessage(upstreamMsg)
				appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
					ProxyID:            opsUpstreamProxyID(account),
					ProxyName:          opsUpstreamProxyName(account),
					Platform:           account.Platform,
					AccountID:          account.ID,
					AccountName:        account.Name,
					UpstreamStatusCode: resp.StatusCode,
					UpstreamRequestID:  upstreamReqID,
					Kind:               "retry",
					Message:            upstreamMsg,
				})
				logger.LegacyPrintf("service.gemini_chat_completions", "Gemini account %d: upstream status %d, retry %d/%d", account.ID, resp.StatusCode, attempt, retryLimit)
				upstreamAttempt.End(fmt.Errorf("gemini upstream HTTP status %d", resp.StatusCode))
				if err := sleepGeminiBackoff(ctx, attempt); err != nil {
					return nil, err
				}
				continue
			}
			resp = &http.Response{
				StatusCode: resp.StatusCode,
				Header:     resp.Header.Clone(),
				Body:       io.NopCloser(bytes.NewReader(respBody)),
			}
			break
		}

		break
	}
	defer func() { _ = resp.Body.Close() }()

	requestID := resp.Header.Get(requestIDHeader)
	if requestID == "" {
		requestID = resp.Header.Get("x-goog-request-id")
	}
	if requestID != "" {
		c.Header("x-request-id", requestID)
	}

	reasoningEffort := extractGeminiReasoningEffortFromBody(geminiReq)

	if resp.StatusCode >= 400 {
		respBody := s.readUpstreamErrorBody(resp)
		if failoverErr := s.handleGeminiModelNotFound(ctx, c, account, resp, respBody, originalModel); failoverErr != nil {
			return nil, failoverErr
		}
		policy := ErrorPolicyNone
		if s.rateLimitService != nil {
			policy = s.finalErrorPolicy(ctx, account, resp.StatusCode, respBody, mappedModel, checkedPolicy)
		}
		// 与 messages 兼容层一致：只有 None / Matched 才走账号状态处理。
		// Skipped（池模式、或自定义错误码未命中）与 TempUnscheduled 已由策略层裁决完毕。
		if policy == ErrorPolicyNone || policy == ErrorPolicyMatched {
			s.handleGeminiUpstreamErrorForModel(ctx, account, resp.StatusCode, resp.Header, respBody, originalModel)
		}
		evBody := unwrapIfNeeded(account.Type == AccountTypeOAuth, respBody)

		if s.shouldFailoverGeminiUpstreamError(resp.StatusCode) {
			upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(evBody)))
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				ProxyID:            opsUpstreamProxyID(account),
				ProxyName:          opsUpstreamProxyName(account),
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  requestID,
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			return nil, &UpstreamFailoverError{
				StatusCode:             resp.StatusCode,
				ResponseBody:           evBody,
				RetryableOnSameAccount: account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode),
			}
		}

		if policy == ErrorPolicySkipped && account.IsCustomErrorCodesEnabled() {
			return nil, s.writeGeminiCustomCodeSkippedError(c, account, resp.StatusCode, requestID, evBody, func() {
				_ = s.writeGeminiOpenAIError(c, opts.protocol, http.StatusInternalServerError, "api_error", geminiCustomCodeSkippedClientMessage)
			})
		}
		return nil, s.writeGeminiOpenAIMappedError(c, opts.protocol, account, resp.StatusCode, requestID, evBody)
	}

	var usage *ClaudeUsage
	var firstTokenMs *int
	var streamOutcome *ResponseOutcome
	var clientDisconnect bool
	var streamFinished bool
	var forwardErr error
	if clientStream {
		streamRes, streamErr := s.handleOpenAIStreamingResponseFromGemini(requestContext, c, resp, startTime, originalModel, account, account.Type == AccountTypeOAuth, opts, firstOutputGuard, firstOutputPolicy)
		if streamRes != nil {
			usage = streamRes.usage
			firstTokenMs = streamRes.firstTokenMs
			clientDisconnect = streamRes.clientDisconnect
			streamFinished = streamRes.finished
			streamOutcome = &streamRes.outcome
		}
		if streamErr != nil {
			if streamRes == nil {
				return nil, streamErr
			}
			forwardErr = streamErr
		}
	} else if useUpstreamStream {
		collected, usageObj, stats, err := collectGeminiSSEObserved(s.cfg, resp.Body, account.Type == AccountTypeOAuth, func(raw []byte) { ObserveGeminiUpstreamAttemptUsage(c, raw) })
		if err != nil {
			return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadGateway, "upstream_error", "Failed to read upstream stream")
		}
		collectedBytes, _ := json.Marshal(collected)
		usageObj2, err := s.writeBufferedGeminiOpenAIResponse(ctx, c, collected, collectedBytes, originalModel, usageObj, stats.nativeUsage, opts)
		if err != nil {
			return nil, err
		}
		usage = usageObj2
	} else {
		usageResp, err := s.handleOpenAINonStreamingResponseFromGemini(ctx, c, resp, originalModel, account.Type == AccountTypeOAuth, opts)
		if err != nil {
			return nil, err
		}
		usage = usageResp
	}

	if usage == nil {
		usage = &ClaudeUsage{}
	}

	imageCount := 0
	imageInputSize := s.extractImageInputSize(claudeBody)
	imageSize := normalizeOpenAIImageSizeTier(imageInputSize)
	if isImageGenerationModel(originalModel) {
		imageCount = 1
	}
	// Do not apply the image-model fallback to an unfinished disconnected stream.
	if clientDisconnect && !streamFinished {
		imageCount = observedGeminiImageOutputs(c)
	}

	return &ForwardResult{
		RequestID:               requestID,
		UpstreamHeaders:         resp.Header,
		Usage:                   *usage,
		Model:                   originalModel,
		UpstreamModel:           mappedModel,
		Stream:                  clientStream,
		Duration:                time.Since(startTime),
		FirstTokenMs:            firstTokenMs,
		ReasoningEffort:         reasoningEffort,
		ImageEndpoint:           imageCount > 0,
		ImageCount:              imageCount,
		ImageSize:               imageSize,
		ImageInputSize:          imageInputSize,
		ClientDisconnect:        clientDisconnect,
		Outcome:                 streamOutcome,
		UpstreamPriceMultiplier: VertexUpstreamPriceMultiplier(account, mappedModel, ""),
	}, forwardErr
}

func (s *GeminiMessagesCompatService) buildGeminiChatCompletionsUpstreamRequestFunc(
	account *Account,
	mappedModel string,
	geminiReq []byte,
	clientStream bool,
	useUpstreamStream bool,
) (func(context.Context) (*http.Request, string, error), string) {
	switch account.Type {
	case AccountTypeAPIKey:
		return func(ctx context.Context) (*http.Request, string, error) {
			apiKey := account.GetCredential("api_key")
			if strings.TrimSpace(apiKey) == "" {
				return nil, "", errors.New("gemini api_key not configured")
			}

			baseURL := account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
			normalizedBaseURL, err := s.validateUpstreamBaseURL(baseURL)
			if err != nil {
				return nil, "", err
			}

			action := "generateContent"
			if clientStream {
				action = "streamGenerateContent"
			}
			fullURL, err := buildGeminiAIStudioModelActionURL(normalizedBaseURL, mappedModel, action, clientStream)
			if err != nil {
				return nil, "", err
			}

			restGeminiReq := normalizeGeminiRequestForAIStudio(geminiReq)
			upstreamReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(restGeminiReq))
			if err != nil {
				return nil, "", err
			}
			upstreamReq.Header.Set("Content-Type", "application/json")
			upstreamReq.Header.Set("x-goog-api-key", apiKey)
			return upstreamReq, "x-request-id", nil
		}, "x-request-id"

	case AccountTypeOAuth:
		return func(ctx context.Context) (*http.Request, string, error) {
			if s.tokenProvider == nil {
				return nil, "", errors.New("gemini token provider not configured")
			}
			accessToken, err := s.tokenProvider.GetAccessToken(ctx, account)
			if err != nil {
				return nil, "", err
			}

			projectID := strings.TrimSpace(account.GetCredential("project_id"))
			action := "generateContent"
			if useUpstreamStream {
				action = "streamGenerateContent"
			}

			if projectID != "" {
				baseURL, err := s.validateUpstreamBaseURL(geminicli.GeminiCliBaseURL)
				if err != nil {
					return nil, "", err
				}
				fullURL := fmt.Sprintf("%s/v1internal:%s", strings.TrimRight(baseURL, "/"), action)
				if useUpstreamStream {
					fullURL += "?alt=sse"
				}

				// request 按原字节嵌入，保留 responseJsonSchema 等 schema 的属性顺序与数值字面量。
				if !json.Valid(geminiReq) {
					return nil, "", errors.New("failed to parse gemini request: invalid JSON")
				}
				wrapperBytes, err := json.Marshal(map[string]any{
					"model":   mappedModel,
					"project": projectID,
				})
				if err != nil {
					return nil, "", err
				}
				wrappedBytes, err := sjson.SetRawBytes(wrapperBytes, "request", geminiReq)
				if err != nil {
					return nil, "", err
				}

				upstreamReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(wrappedBytes))
				if err != nil {
					return nil, "", err
				}
				upstreamReq.Header.Set("Content-Type", "application/json")
				upstreamReq.Header.Set("Authorization", "Bearer "+accessToken)
				upstreamReq.Header.Set("User-Agent", geminicli.GeminiCLIUserAgent)
				return upstreamReq, "x-request-id", nil
			}

			baseURL := account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
			normalizedBaseURL, err := s.validateUpstreamBaseURL(baseURL)
			if err != nil {
				return nil, "", err
			}

			fullURL, err := buildGeminiAIStudioModelActionURL(normalizedBaseURL, mappedModel, action, useUpstreamStream)
			if err != nil {
				return nil, "", err
			}

			restGeminiReq := normalizeGeminiRequestForAIStudio(geminiReq)
			upstreamReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(restGeminiReq))
			if err != nil {
				return nil, "", err
			}
			upstreamReq.Header.Set("Content-Type", "application/json")
			upstreamReq.Header.Set("Authorization", "Bearer "+accessToken)
			return upstreamReq, "x-request-id", nil
		}, "x-request-id"

	case AccountTypeServiceAccount:
		return func(ctx context.Context) (*http.Request, string, error) {
			action := "generateContent"
			if clientStream {
				action = "streamGenerateContent"
			}
			fullURL, err := buildVertexGeminiAccountURL(account, mappedModel, action, clientStream, "")
			if err != nil {
				return nil, "", err
			}

			restGeminiReq := normalizeGeminiRequestForAIStudio(geminiReq)
			upstreamReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(restGeminiReq))
			if err != nil {
				return nil, "", err
			}
			upstreamReq.Header.Set("Content-Type", "application/json")
			if err := setVertexGeminiAuth(ctx, upstreamReq, account, s.tokenProvider); err != nil {
				return nil, "", err
			}
			return upstreamReq, "x-request-id", nil
		}, "x-request-id"

	default:
		return func(context.Context) (*http.Request, string, error) {
			return nil, "", fmt.Errorf("unsupported account type: %s", account.Type)
		}, "x-request-id"
	}
}

func (s *GeminiMessagesCompatService) handleOpenAINonStreamingResponseFromGemini(
	ctx context.Context,
	c *gin.Context,
	resp *http.Response,
	originalModel string,
	isOAuth bool,
	opts geminiOpenAIForwardOptions,
) (*ClaudeUsage, error) {
	respBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return nil, err
	}
	if isOAuth {
		if unwrappedBody, uwErr := unwrapGeminiResponse(respBody); uwErr == nil {
			respBody = unwrappedBody
		}
	}

	ObserveGeminiUpstreamAttemptUsage(c, respBody)
	var geminiResp map[string]any
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadGateway, "upstream_error", "Failed to parse upstream response")
	}
	responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	return s.writeBufferedGeminiOpenAIResponse(ctx, c, geminiResp, respBody, originalModel, nil, nil, opts)
}

func (s *GeminiMessagesCompatService) writeBufferedGeminiOpenAIResponse(ctx context.Context, c *gin.Context, geminiResp map[string]any, raw []byte, model string, usageOverride *ClaudeUsage, nativeUsage *geminiNativeOutputUsage, opts geminiOpenAIForwardOptions) (*ClaudeUsage, error) {
	if reason, blocked := extractGeminiPromptFeedbackBlockReason(geminiResp); blocked {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadRequest, "content_filter", "Gemini rejected the prompt ("+reason+"). Review the text and attached media, then try again.")
	}
	if opts.protocol == geminiOpenAIProtocolResponses {
		response, usage, err := geminiResponseToResponses(geminiResp, model, raw, usageOverride)
		if err != nil {
			return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadGateway, "upstream_error", "Failed to parse upstream response")
		}
		if response.Usage != nil && usage != nil {
			discount := usage.InputTokens - geminiInputCountingClientUsage(c, usage).InputTokens
			response.Usage.InputTokens -= discount
			response.Usage.TotalTokens -= discount
		}
		return usage, s.writeGeminiResponsesJSON(ctx, c, response, opts)
	}
	finishReason := extractGeminiFinishReason(geminiResp)
	if strings.TrimSpace(finishReason) == "" {
		return nil, newGeminiChatFailover("incomplete_stream", "Gemini upstream response ended before a terminal event")
	}
	chatResp, usage, err := geminiResponseToChatCompletions(geminiResp, model, raw, usageOverride, nativeUsage)
	if err != nil {
		return nil, s.writeGeminiOpenAIError(c, opts.protocol, http.StatusBadGateway, "upstream_error", "Failed to parse upstream response")
	}
	if !chatCompletionsResponseHasVisibleOutput(chatResp) {
		return nil, s.handleEmptyGeminiOpenAIResponse(c, opts.protocol, finishReason)
	}
	projectGeminiInputCountingChatUsage(c, chatResp, usage)
	c.JSON(http.StatusOK, chatResp)
	return usage, nil
}

func geminiResponseToChatCompletions(
	geminiResp map[string]any,
	originalModel string,
	rawData []byte,
	usageOverride *ClaudeUsage,
	outputUsage *geminiNativeOutputUsage,
) (*apicompat.ChatCompletionsResponse, *ClaudeUsage, error) {
	responsesResp, usage, err := geminiResponseToResponses(geminiResp, originalModel, rawData, usageOverride)
	if err != nil {
		return nil, nil, err
	}
	chatResp := apicompat.ResponsesToChatCompletions(responsesResp, originalModel)
	if chatResp.Usage != nil && chatResp.Usage.CompletionTokens <= 0 {
		if outputUsage == nil {
			outputUsage = &geminiNativeOutputUsage{}
			outputUsage.observe(rawData)
		}
		chatResp.Usage.CompletionTokens = outputUsage.chatOutputTokens(chatResp.Usage.CompletionTokens)
		chatResp.Usage.TotalTokens = chatResp.Usage.PromptTokens + chatResp.Usage.CompletionTokens
	}
	return chatResp, usage, nil
}

func chatCompletionsResponseHasVisibleOutput(resp *apicompat.ChatCompletionsResponse) bool {
	if resp == nil {
		return false
	}
	for _, choice := range resp.Choices {
		if len(choice.Message.ToolCalls) > 0 || choice.Message.FunctionCall != nil {
			return true
		}
		var text string
		if err := json.Unmarshal(choice.Message.Content, &text); err == nil && strings.TrimSpace(text) != "" {
			return true
		}
	}
	return false
}

func extractGeminiPromptFeedbackBlockReason(geminiResp map[string]any) (string, bool) {
	if geminiResp == nil {
		return "", false
	}
	if candidates, ok := geminiResp["candidates"].([]any); ok && len(candidates) > 0 {
		return "", false
	}
	feedback, ok := geminiResp["promptFeedback"].(map[string]any)
	if !ok {
		return "", false
	}
	reason, _ := feedback["blockReason"].(string)
	reason = strings.ToUpper(strings.TrimSpace(reason))
	if reason == "" {
		return "", false
	}
	return reason, true
}

func (s *GeminiMessagesCompatService) handleEmptyGeminiOpenAIResponse(c *gin.Context, protocol geminiOpenAIProtocol, finishReason string) error {
	normalized := strings.ToUpper(strings.TrimSpace(finishReason))
	switch {
	case isGeminiContentFilterFinishReason(normalized):
		return s.writeGeminiOpenAIError(c, protocol, http.StatusBadRequest, "content_filter", "Gemini blocked the response for content safety")
	case normalized == "STOP":
		return newGeminiChatFailover("empty_response", "Gemini upstream returned no visible output")
	case normalized == "MAX_TOKENS":
		return s.writeGeminiOpenAIError(c, protocol, http.StatusBadGateway, "upstream_error", "Gemini exhausted output tokens before producing visible content")
	default:
		return s.writeGeminiOpenAIError(c, protocol, http.StatusBadGateway, "upstream_error", "Gemini finished without visible output")
	}
}

func (s *GeminiMessagesCompatService) handleChatCompletionsStreamingResponseFromGemini(args ...any) (*geminiStreamResult, error) {
	var (
		ctx               context.Context
		c                 *gin.Context
		resp              *http.Response
		startTime         time.Time
		originalModel     string
		account           *Account
		isOAuth           bool
		includeUsage      bool
		firstOutputGuard  *modelFirstOutputGuard
		firstOutputPolicy ModelFirstOutputTimeoutPolicy
	)
	switch len(args) {
	case 6:
		var ok bool
		c, ok = args[0].(*gin.Context)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream context")
		}
		resp, ok = args[1].(*http.Response)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream response")
		}
		startTime, ok = args[2].(time.Time)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream start time")
		}
		originalModel, ok = args[3].(string)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream model")
		}
		isOAuth, ok = args[4].(bool)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream OAuth flag")
		}
		includeUsage, ok = args[5].(bool)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream usage flag")
		}
		ctx = c.Request.Context()
	case 10:
		var ok bool
		ctx, ok = args[0].(context.Context)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream context")
		}
		c, ok = args[1].(*gin.Context)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream Gin context")
		}
		resp, ok = args[2].(*http.Response)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream response")
		}
		startTime, ok = args[3].(time.Time)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream start time")
		}
		originalModel, ok = args[4].(string)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream model")
		}
		account, _ = args[5].(*Account)
		isOAuth, ok = args[6].(bool)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream OAuth flag")
		}
		includeUsage, ok = args[7].(bool)
		if !ok {
			return nil, errors.New("invalid Gemini chat stream usage flag")
		}
		firstOutputGuard, _ = args[8].(*modelFirstOutputGuard)
		firstOutputPolicy, _ = args[9].(ModelFirstOutputTimeoutPolicy)
	default:
		return nil, fmt.Errorf("invalid Gemini chat stream argument count: %d", len(args))
	}
	return s.handleOpenAIStreamingResponseFromGemini(ctx, c, resp, startTime, originalModel, account, isOAuth, geminiOpenAIForwardOptions{
		protocol:     geminiOpenAIProtocolChatCompletions,
		includeUsage: includeUsage,
	}, firstOutputGuard, firstOutputPolicy)
}

func (s *GeminiMessagesCompatService) handleOpenAIStreamingResponseFromGemini(
	ctx context.Context,
	c *gin.Context,
	resp *http.Response,
	startTime time.Time,
	originalModel string,
	account *Account,
	isOAuth bool,
	opts geminiOpenAIForwardOptions,
	firstOutputGuard *modelFirstOutputGuard,
	firstOutputPolicy ModelFirstOutputTimeoutPolicy,
) (result *geminiStreamResult, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	imageCounter := beginGeminiImageOutputObservation(c)
	_, outcomeCollector := EnsureResponseOutcomeCollector(ctx, c, resp.StatusCode, resp.StatusCode)
	timing := geminiStreamPhaseTiming{start: startTime}
	clientDisconnected := false
	finishReason := ""
	defer func() {
		if clientDisconnected {
			outcomeCollector.MarkStreamError(context.Canceled, true)
		} else if err != nil {
			clientCanceled := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
				(c.Request != nil && c.Request.Context().Err() != nil)
			outcomeCollector.MarkStreamError(err, clientCanceled)
		} else if err == nil && !outcomeCollector.Snapshot().StreamCompleted {
			outcomeCollector.MarkStreamError(errors.New("missing terminal event"), false)
		}
		if result != nil {
			result.clientDisconnect = clientDisconnected
			result.finished = finishReason != ""
			result.outcome = outcomeCollector.Snapshot()
			timing.apply(&result.outcome)
		}
		markGeminiInterruptedStream(c, err, clientDisconnected)
	}()

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return nil, errors.New("streaming not supported")
	}

	anthState := apicompat.NewAnthropicEventToResponsesState()
	anthState.Model = originalModel
	var ccState *apicompat.ResponsesEventToChatState
	var clientToolRestorer *apicompat.ResponsesClientToolStreamRestorer
	if opts.protocol == geminiOpenAIProtocolChatCompletions {
		ccState = apicompat.NewResponsesEventToChatState()
		ccState.Model = originalModel
		ccState.IncludeUsage = opts.includeUsage
	} else {
		clientToolRestorer = apicompat.NewResponsesClientToolStreamRestorer(opts.clientToolMapping)
	}

	var usage ClaudeUsage
	var usageMetadata geminiUsageAccumulator
	var outputUsage geminiNativeOutputUsage
	var firstTokenMs *int
	streamStarted := false
	var finalResponse *apicompat.ResponsesResponse
	stateSaved := false

	writeChatChunk := func(chunk apicompat.ChatCompletionsChunk) bool {
		if clientDisconnected {
			return false
		}
		sse, err := apicompat.ChatChunkToSSE(chunk)
		if err != nil {
			return false
		}
		n, err := io.WriteString(c.Writer, sse)
		if err != nil {
			clientDisconnected = true
		} else if n == len(sse) {
			for _, choice := range chunk.Choices {
				delta := choice.Delta
				if (delta.Content != nil && *delta.Content != "") ||
					(delta.ReasoningContent != nil && *delta.ReasoningContent != "") ||
					(delta.Reasoning != nil && *delta.Reasoning != "") || len(delta.ToolCalls) > 0 {
					timing.mark(&timing.downstreamContent)
					break
				}
			}
		}
		return false
	}

	emitResponsesEvents := func(responsesEvents []apicompat.ResponsesStreamEvent) bool {
		if clientDisconnected {
			return false
		}
		for _, resEvt := range responsesEvents {
			if opts.protocol == geminiOpenAIProtocolResponses {
				payload, err := json.Marshal(resEvt)
				if err != nil {
					continue
				}
				payloads, _, err := clientToolRestorer.RestoreEvent(payload)
				if err != nil {
					continue
				}
				for _, restored := range payloads {
					eventType := gjson.GetBytes(restored, "type").String()
					if eventType == "response.completed" || eventType == "response.incomplete" {
						if respRaw := gjson.GetBytes(restored, "response"); respRaw.Exists() {
							var parsed apicompat.ResponsesResponse
							if json.Unmarshal([]byte(respRaw.Raw), &parsed) == nil {
								finalResponse = &parsed
							}
						}
						// Persist previous_response_id state before flushing the terminal event
						// so immediate follow-up turns never race ahead of the cache write.
						if opts.storeResponseState && !stateSaved && finalResponse != nil {
							s.saveGeminiResponsesState(ctx, c, finalResponse.ID, opts.resolvedInputItems, finalResponse.Output)
							stateSaved = true
						}
					}
					if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", eventType, restored); err != nil {
						clientDisconnected = true
						return true
					}
				}
				continue
			}
			chunks := apicompat.ResponsesEventToChatChunks(&resEvt, ccState)
			for _, chunk := range chunks {
				if disconnected := writeChatChunk(chunk); disconnected {
					return true
				}
			}
		}
		if len(responsesEvents) > 0 && !clientDisconnected {
			flusher.Flush()
		}
		return false
	}

	emitAnthropicEvent := func(evt *apicompat.AnthropicStreamEvent) bool {
		return emitResponsesEvents(apicompat.AnthropicEventToResponsesEvents(evt, anthState))
	}

	messageID := generateAnthropicMsgID()
	startStream := func() bool {
		if streamStarted {
			return false
		}
		if s.responseHeaderFilter != nil {
			responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
		}
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("X-Accel-Buffering", "no")
		c.Writer.WriteHeader(http.StatusOK)
		streamStarted = true
		ms := int(time.Since(startTime).Milliseconds())
		firstTokenMs = &ms

		if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
			Type: "message_start",
			Message: &apicompat.AnthropicResponse{
				ID:         messageID,
				Type:       "message",
				Role:       "assistant",
				Model:      originalModel,
				Content:    []apicompat.AnthropicContentBlock{},
				StopReason: nil, // JSON null
				Usage:      apicompat.AnthropicUsage{},
			},
		}) {
			return true
		}
		return false
	}

	sawToolUse := false
	nextBlockIndex := 0
	openBlockIndex := -1
	openBlockType := ""
	var seenText geminiTextDelta
	var seenThought geminiTextDelta
	openToolIndex := -1
	openToolName := ""
	var toolBoundary geminiToolCallBoundary
	var seenToolJSON geminiTextDelta
	var grounding geminiGroundingAccumulator

	closeOpenBlock := func() bool {
		if openBlockIndex < 0 {
			return false
		}
		disconnected := emitAnthropicEvent(&apicompat.AnthropicStreamEvent{Type: "content_block_stop"})
		openBlockIndex = -1
		openBlockType = ""
		return disconnected
	}
	closeOpenTool := func() bool {
		if openToolIndex < 0 {
			return false
		}
		disconnected := emitAnthropicEvent(&apicompat.AnthropicStreamEvent{Type: "content_block_stop"})
		openToolIndex = -1
		openToolName = ""
		seenToolJSON.reset()
		toolBoundary = geminiToolCallBoundary{}
		return disconnected
	}
	emitVisibleText := func(text string) bool {
		if strings.TrimSpace(text) == "" {
			return false
		}
		if openToolIndex >= 0 {
			if closeOpenTool() {
				return true
			}
		}
		delta := seenText.next(text)
		if delta == "" {
			return false
		}
		if firstOutputGuard != nil {
			firstOutputGuard.Stop()
		}
		if startStream() {
			return true
		}
		if openBlockType != "text" {
			if closeOpenBlock() {
				return true
			}
			idx := nextBlockIndex
			nextBlockIndex++
			openBlockIndex = idx
			openBlockType = "text"
			if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
				Type:  "content_block_start",
				Index: &idx,
				ContentBlock: &apicompat.AnthropicContentBlock{
					Type: "text",
					Text: "",
				},
			}) {
				return true
			}
		}
		return emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
			Type: "content_block_delta",
			Delta: &apicompat.AnthropicDelta{
				Type: "text_delta",
				Text: delta,
			},
		})
	}

	reader := newBoundedSSELineReader(resp.Body, s.cfg)
	var streamReadErr error
	for {
		line, err := reader.ReadLineString()
		if len(line) > 0 {
			trimmed := strings.TrimRight(line, "\r\n")
			if strings.HasPrefix(trimmed, "data:") {
				payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
				if payload != "" && payload != "[DONE]" {
					rawBytes := []byte(payload)
					if isOAuth {
						if innerBytes, uwErr := unwrapGeminiResponse(rawBytes); uwErr == nil {
							rawBytes = innerBytes
						}
					}
					timing.observeUpstream(rawBytes)
					outcomeCollector.ObserveEvent(len(rawBytes))
					_ = outcomeCollector.ObserveJSONPayload(ResponseOutcomeProtocolGemini, rawBytes)

					var geminiResp map[string]any
					if err := json.Unmarshal(rawBytes, &geminiResp); err == nil {
						ObserveGeminiUpstreamAttemptUsage(c, rawBytes)
						if fr := extractGeminiFinishReason(geminiResp); fr != "" {
							finishReason = fr
						}
						grounding.Observe(geminiResp)
						if u := usageMetadata.Observe(rawBytes); u != nil {
							usage = *u
						}
						if opts.includeUsage {
							outputUsage.observe(rawBytes)
						}

						for _, part := range extractGeminiParts(geminiResp) {
							if isGeminiThoughtPart(part) {
								if text, ok := part["text"].(string); ok {
									delta := seenThought.next(text)
									if delta != "" {
										// Reasoning is real output. Commit it immediately so a long
										// thinking phase neither buffers indefinitely nor times out.
										if firstOutputGuard != nil {
											firstOutputGuard.Stop()
										}
										if startStream() {
											return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
										}
										if openToolIndex >= 0 && closeOpenTool() {
											return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
										}
										if openBlockType != "thinking" {
											if closeOpenBlock() {
												return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
											}
											idx := nextBlockIndex
											nextBlockIndex++
											openBlockIndex = idx
											openBlockType = "thinking"
											if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
												Type:         "content_block_start",
												Index:        &idx,
												ContentBlock: &apicompat.AnthropicContentBlock{Type: "thinking"},
											}) {
												return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
											}
										}
										if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
											Type:  "content_block_delta",
											Delta: &apicompat.AnthropicDelta{Type: "thinking_delta", Thinking: delta},
										}) {
											return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
										}
									}
								}
								continue
							}
							if text, ok := part["text"].(string); ok && text != "" {
								if emitVisibleText(text) {
									return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
								}
								continue
							}
							if inlineData, ok := part["inlineData"].(map[string]any); ok {
								mimeType, _ := inlineData["mimeType"].(string)
								data, _ := inlineData["data"].(string)
								if isGeminiInlineImageMIMEType(mimeType) && isValidBase64(data) {
									writtenBefore := c.Writer.Size()
									if emitVisibleText(fmt.Sprintf("![image](data:%s;base64,%s)", mimeType, data)) {
										return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
									}
									if !clientDisconnected && c.Writer.Size() > writtenBefore {
										// Preserve Chat's existing one-image billing, counting only delivered output.
										imageCounter.count = 1
									}
									continue
								}
							}

							if fc, ok := part["functionCall"].(map[string]any); ok && fc != nil {
								name, _ := fc["name"].(string)
								if strings.TrimSpace(name) == "" {
									name = "tool"
								}
								if closeOpenBlock() {
									return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
								}
								argsJSONText := geminiToolCallArgsJSON(fc["args"])
								if openToolIndex >= 0 && toolBoundary.startsNewBlock(openToolName, seenToolJSON.seen.String(), argsJSONText, fc) {
									if closeOpenTool() {
										return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
									}
								}
								if openToolIndex < 0 {
									if firstOutputGuard != nil {
										firstOutputGuard.Stop()
									}
									if startStream() {
										return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
									}
									idx := nextBlockIndex
									nextBlockIndex++
									openToolIndex = idx
									openToolName = name
									sawToolUse = true
									if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
										Type:  "content_block_start",
										Index: &idx,
										ContentBlock: &apicompat.AnthropicContentBlock{
											Type:  "tool_use",
											ID:    "toolu_" + randomHex(8),
											Name:  name,
											Input: json.RawMessage(`{}`),
										},
									}) {
										return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
									}
								}

								delta := seenToolJSON.next(argsJSONText)
								toolBoundary.observe(fc)
								if delta != "" {
									if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
										Type: "content_block_delta",
										Delta: &apicompat.AnthropicDelta{
											Type:        "input_json_delta",
											PartialJSON: delta,
										},
									}) {
										return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
									}
								}
							}
						}
					}
				}
			}
		}

		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if firstOutputGuard != nil && firstOutputGuard.TimedOut() && !streamStarted {
				_ = resp.Body.Close()
				return nil, newModelFirstOutputTimeoutFailoverError(c, account, originalModel, firstOutputPolicy, resp.Header)
			}
			if geminiStreamAbortedWithBillableOutput(c, err, &usage) {
				logger.LegacyPrintf("service.gemini_messages_compat", "[GeminiAPI] Client disconnected during chat completions stream, billing collected usage: %v", err)
				clientDisconnected = true
				return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
				(c.Request != nil && c.Request.Context().Err() != nil) {
				clientDisconnected = geminiStreamClientDisconnected(c, err)
				return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, fmt.Errorf("stream read error: %w", err)
			}
			streamReadErr = err
			break
		}
	}
	if firstOutputGuard != nil && firstOutputGuard.TimedOut() && !streamStarted {
		_ = resp.Body.Close()
		return nil, newModelFirstOutputTimeoutFailoverError(c, account, originalModel, firstOutputPolicy, resp.Header)
	}
	if clientDisconnected {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}
	if streamReadErr != nil && streamStarted {
		streamErr := writeGeminiOpenAIStreamError(c, flusher, opts.protocol, "incomplete_stream", "Gemini upstream stream ended before completion")
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, errors.Join(streamErr, streamReadErr)
	}

	if strings.TrimSpace(finishReason) == "" {
		if ctxErr := ctx.Err(); ctxErr != nil {
			clientDisconnected = geminiStreamClientDisconnected(c, ctxErr)
			return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, ctxErr
		}
		message := "Gemini upstream stream is missing terminal event"
		if streamReadErr != nil {
			message += ": " + sanitizeUpstreamErrorMessage(streamReadErr.Error())
		}
		if !streamStarted {
			return nil, newGeminiChatFailover("incomplete_stream", message)
		}
		if closeOpenBlock() || closeOpenTool() {
			return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
		}
		streamErr := writeGeminiOpenAIStreamError(c, flusher, opts.protocol, "incomplete_stream", message)
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, streamErr
	}
	if !streamStarted {
		err := s.handleEmptyGeminiOpenAIResponse(c, opts.protocol, finishReason)
		var failover *UpstreamFailoverError
		if errors.As(err, &failover) {
			return nil, err
		}
		// Terminal provider failures can still report measured consumption. Keep
		// that evidence for settlement or pending review, independently of output.
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, err
	}

	groundingInfo := grounding.Build()
	if groundingInfo != nil {
		if annotations := geminiGroundingToResponsesAnnotations(groundingInfo, seenText.seen.String()); len(annotations) > 0 {
			if emitResponsesEvents(anthState.AppendTextAnnotations(annotations)) {
				return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
			}
		}
	}

	if closeOpenBlock() {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}
	if closeOpenTool() {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}

	if groundingInfo != nil {
		for _, wsItem := range geminiGroundingToResponsesWebSearchItems(groundingInfo) {
			if emitResponsesEvents(anthState.EmitWebSearchCall(wsItem)) {
				return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
			}
		}
	}

	stopReason := mapGeminiFinishReasonToClaudeStopReason(finishReason)
	if sawToolUse {
		stopReason = "tool_use"
	}
	customerUsage := geminiInputCountingClientUsage(c, &usage)
	if opts.includeUsage {
		customerUsage.OutputTokens = outputUsage.chatOutputTokens(customerUsage.OutputTokens)
	}
	anthState.InputTokens = customerUsage.InputTokens
	anthState.CacheReadInputTokens = customerUsage.CacheReadInputTokens
	if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{
		Type: "message_delta",
		Delta: &apicompat.AnthropicDelta{
			Type:       "message_delta",
			StopReason: stopReason,
		},
		Usage: &apicompat.AnthropicUsage{
			InputTokens:          customerUsage.InputTokens,
			OutputTokens:         customerUsage.OutputTokens,
			CacheReadInputTokens: customerUsage.CacheReadInputTokens,
		},
	}) {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}
	if emitAnthropicEvent(&apicompat.AnthropicStreamEvent{Type: "message_stop"}) {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}
	outcomeCollector.MarkCompleted(finishReason)

	if emitResponsesEvents(apicompat.FinalizeAnthropicResponsesStream(anthState)) {
		return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
	}
	if opts.protocol == geminiOpenAIProtocolChatCompletions {
		for _, chunk := range apicompat.FinalizeResponsesChatStream(ccState) {
			if disconnected := writeChatChunk(chunk); disconnected {
				return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
			}
		}
		if !clientDisconnected {
			_, _ = io.WriteString(c.Writer, "data: [DONE]\n\n")
			flusher.Flush()
		}
	} else if opts.storeResponseState && !stateSaved && !clientDisconnected && finalResponse != nil {
		s.saveGeminiResponsesState(ctx, c, finalResponse.ID, opts.resolvedInputItems, finalResponse.Output)
	}

	return &geminiStreamResult{usage: &usage, firstTokenMs: firstTokenMs}, nil
}

func newGeminiChatFailover(code, message string) *UpstreamFailoverError {
	body, _ := json.Marshal(map[string]any{
		"error": map[string]any{
			"type":    "upstream_error",
			"code":    code,
			"message": message,
		},
	})
	return &UpstreamFailoverError{
		StatusCode:             http.StatusBadGateway,
		ResponseBody:           body,
		RetryableOnSameAccount: true,
		SameAccountRetryMax:    1,
		RequestScopedTransient: true,
	}
}

func writeGeminiOpenAIStreamError(c *gin.Context, flusher http.Flusher, protocol geminiOpenAIProtocol, code, message string) error {
	MarkOpsStreamFailure(c, "upstream_error", code, message, http.StatusBadGateway)
	payload, _ := json.Marshal(map[string]any{
		"error": map[string]any{
			"type":    "upstream_error",
			"code":    code,
			"message": message,
		},
	})
	if protocol == geminiOpenAIProtocolResponses {
		payload, _ = json.Marshal(map[string]string{"type": "error", "code": code, "message": message})
		_, _ = io.WriteString(c.Writer, "event: error\n")
	}
	_, _ = fmt.Fprintf(c.Writer, "data: %s\n\n", payload)
	flusher.Flush()
	MarkResponseCommitted(c)
	return errors.New(message)
}

func (s *GeminiMessagesCompatService) writeGeminiOpenAIMappedError(
	c *gin.Context,
	protocol geminiOpenAIProtocol,
	account *Account,
	upstreamStatus int,
	upstreamRequestID string,
	body []byte,
) error {
	diagnostic := strings.TrimSpace(extractUpstreamErrorMessage(body))
	upstreamMsg := sanitizeUpstreamErrorMessage(diagnostic)
	setOpsUpstreamError(c, upstreamStatus, upstreamMsg, "")
	setPublicGatewayUpstreamDiagnostic(c, diagnostic)
	if account != nil {
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			ProxyID:            opsUpstreamProxyID(account),
			ProxyName:          opsUpstreamProxyName(account),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: upstreamStatus,
			UpstreamRequestID:  upstreamRequestID,
			Kind:               "http_error",
			Message:            upstreamMsg,
		})
	}

	if status, errType, errMsg, matched := applyErrorPassthroughRule(
		c,
		PlatformGemini,
		upstreamStatus,
		body,
		http.StatusBadGateway,
		"upstream_error",
		"Upstream request failed",
	); matched {
		return s.writeGeminiOpenAIError(c, protocol, status, errType, errMsg)
	}

	statusCode := http.StatusBadGateway
	errType := "upstream_error"
	errMsg := "Upstream request failed"
	if mapped := mapGeminiErrorBodyToClaudeError(body); mapped != nil {
		if mapped.Type != "" {
			errType = mapped.Type
		}
		if mapped.Message != "" {
			errMsg = PublicUpstreamMessage(mapped.Message)
		}
		if mapped.StatusCode > 0 {
			statusCode = mapped.StatusCode
		}
	}

	switch upstreamStatus {
	case http.StatusBadRequest:
		if statusCode == http.StatusBadGateway {
			statusCode = http.StatusBadRequest
		}
		if errType == "upstream_error" {
			errType = "invalid_request_error"
		}
		// 400 是确定性的请求错误：回传上游 message（已脱敏），客户端据此定位非法字段。
		if errMsg == "Upstream request failed" {
			if upstreamMsg != "" {
				errMsg = PublicUpstreamMessage(upstreamMsg)
			} else {
				errMsg = "Invalid request"
			}
		}
	case http.StatusNotFound:
		statusCode = http.StatusNotFound
		if errType == "upstream_error" {
			errType = "not_found_error"
		}
		if errMsg == "Upstream request failed" {
			errMsg = "Resource not found"
		}
	case http.StatusTooManyRequests:
		statusCode = http.StatusTooManyRequests
		if errType == "upstream_error" {
			errType = "rate_limit_error"
		}
		if errMsg == "Upstream request failed" {
			errMsg = "Upstream rate limit exceeded, please retry later"
		}
	case 529:
		statusCode = http.StatusServiceUnavailable
		if errType == "upstream_error" {
			errType = "overloaded_error"
		}
		if errMsg == "Upstream request failed" {
			errMsg = "Upstream service overloaded, please retry later"
		}
	}

	if upstreamMsg != "" && errMsg == "Upstream request failed" {
		errMsg = PublicUpstreamMessage(upstreamMsg)
	}
	return s.writeGeminiOpenAIError(c, protocol, statusCode, errType, errMsg)
}

func (s *GeminiMessagesCompatService) writeChatCompletionsError(c *gin.Context, status int, errType, message string) error {
	if gatewaySSEStarted(c) {
		writeGatewayCCError(c, status, errType, message)
		return fmt.Errorf("%s", message)
	}
	writeGeminiErrorJSON(c, status, "", gin.H{
		"error": gin.H{
			"type":    errType,
			"message": message,
		},
	})
	return fmt.Errorf("%s", message)
}
