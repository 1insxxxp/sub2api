package service

import (
	"bytes"
	"net/http"
	"strings"
)

// ApplyMissingOpenAIResponsesInputEstimate repairs missing input accounting for
// the Chat Completions -> Responses bridge. Some OpenAI-compatible Responses
// providers return the generated content but omit usage (or omit the terminal
// event carrying usage). The original Chat request is safe to count locally;
// it excludes provider-side instructions and other injected request fields.
//
// Provider-reported input always wins. We only estimate when the request went
// through the Responses bridge and there is evidence that generation occurred.
func ApplyMissingOpenAIResponsesInputEstimate(result *OpenAIForwardResult, body []byte) {
	if result == nil || len(body) == 0 || !openAIResponsesBridgeEndpoint(result.UpstreamEndpoint) {
		return
	}
	if result.Usage.InputTokens > 0 || result.Usage.CacheReadInputTokens > 0 ||
		result.Usage.CacheCreationInputTokens > 0 || result.Usage.CacheCreation5mTokens > 0 ||
		result.Usage.CacheCreation1hTokens > 0 {
		return
	}
	if !openAIResultHasGenerationEvidence(result) {
		return
	}

	req, err := http.NewRequest(http.MethodPost, "https://local.invalid/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return
	}
	fallback := prepareOpenAIChatInputUsageFallback(req, 0, result.UpstreamModel)
	if !fallback.Known || fallback.Tokens <= 0 {
		return
	}
	result.Usage.InputTokens = fallback.Tokens
	result.InputTokensSource = UsageTokenSourceEstimated
}

func openAIResponsesBridgeEndpoint(endpoint string) bool {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	return endpoint == "/v1/responses" || strings.HasSuffix(endpoint, "/v1/responses")
}

func openAIResultHasGenerationEvidence(result *OpenAIForwardResult) bool {
	if result == nil {
		return false
	}
	if result.Usage.OutputTokens > 0 || (result.DeliveredOutputTokens != nil && *result.DeliveredOutputTokens > 0) {
		return true
	}
	return result.Outcome != nil && result.Outcome.HasEffectiveOutput()
}
