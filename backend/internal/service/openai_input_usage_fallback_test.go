//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplyMissingOpenAIResponsesInputEstimateUsesOriginalChatBody(t *testing.T) {
	result := &OpenAIForwardResult{
		UpstreamEndpoint: "/v1/responses",
		UpstreamModel:    "gemini-4-argon",
		Outcome:          &ResponseOutcome{HasText: true},
	}
	body := []byte(`{"model":"gemini-4-argon","messages":[{"role":"user","content":"hello from the original request"}]}`)

	ApplyMissingOpenAIResponsesInputEstimate(result, body)

	require.Positive(t, result.Usage.InputTokens)
	require.Equal(t, UsageTokenSourceEstimated, result.InputTokensSource)
}

func TestApplyMissingOpenAIResponsesInputEstimateRequiresGenerationAndResponsesRoute(t *testing.T) {
	body := []byte(`{"model":"gemini-4-argon","messages":[{"role":"user","content":"hello"}]}`)

	noOutput := &OpenAIForwardResult{UpstreamEndpoint: "/v1/responses", UpstreamModel: "gemini-4-argon"}
	ApplyMissingOpenAIResponsesInputEstimate(noOutput, body)
	require.Zero(t, noOutput.Usage.InputTokens)

	rawChat := &OpenAIForwardResult{
		UpstreamEndpoint: "/v1/chat/completions",
		UpstreamModel:    "gemini-4-argon",
		Outcome:          &ResponseOutcome{HasText: true},
	}
	ApplyMissingOpenAIResponsesInputEstimate(rawChat, body)
	require.Zero(t, rawChat.Usage.InputTokens)
}

func TestApplyMissingOpenAIResponsesInputEstimatePreservesProviderInput(t *testing.T) {
	result := &OpenAIForwardResult{
		UpstreamEndpoint:  "/v1/responses",
		UpstreamModel:     "gemini-4-argon",
		Usage:             OpenAIUsage{InputTokens: 1234},
		InputTokensSource: UsageTokenSourceUpstream,
		Outcome:           &ResponseOutcome{HasText: true},
	}
	body := []byte(`{"model":"gemini-4-argon","messages":[{"role":"user","content":"hello"}]}`)

	ApplyMissingOpenAIResponsesInputEstimate(result, body)

	require.Equal(t, 1234, result.Usage.InputTokens)
	require.Equal(t, UsageTokenSourceUpstream, result.InputTokensSource)
}
