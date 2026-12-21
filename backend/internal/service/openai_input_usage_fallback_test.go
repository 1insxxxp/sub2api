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

func TestApplyMissingOpenAIInputEstimateFromProtectionRequiresRequestAndGenerationEvidence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		usage      OpenAIUsage
		protection *InputTokenProtection
		output     int
		wsComplete bool
		wantInput  int
		wantSource UsageTokenSource
	}{
		{name: "reported zero with output", usage: OpenAIUsage{InputTokens: 0, OutputTokens: 8}, protection: &InputTokenProtection{Limit: 23}, output: 8, wantInput: 23, wantSource: UsageTokenSourceEstimated},
		{name: "completed websocket turn", usage: OpenAIUsage{}, protection: &InputTokenProtection{Limit: 23}, wsComplete: true, wantInput: 23, wantSource: UsageTokenSourceEstimated},
		{name: "no output", usage: OpenAIUsage{}, protection: &InputTokenProtection{Limit: 23}},
		{name: "pending request", usage: OpenAIUsage{OutputTokens: 8}, protection: &InputTokenProtection{Pending: true}, output: 8},
		{name: "empty request", usage: OpenAIUsage{OutputTokens: 8}, protection: &InputTokenProtection{Limit: 0}, output: 8},
		{name: "cache input already reported", usage: OpenAIUsage{CacheReadInputTokens: 3, OutputTokens: 8}, protection: &InputTokenProtection{Limit: 23}, output: 8},
		{name: "image output", usage: OpenAIUsage{ImageOutputTokens: 1}, protection: &InputTokenProtection{Limit: 23}, wantInput: 0, wantSource: UsageTokenSourceUpstream},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &OpenAIForwardResult{Usage: tc.usage, InputTokensSource: UsageTokenSourceUpstream}
			if tc.output > 0 {
				result.Outcome = &ResponseOutcome{HasText: true}
			}
			if tc.wsComplete {
				result.OpenAIWSMode = true
				result.UpstreamTerminalEvent = "response.completed"
			}
			applyMissingOpenAIInputEstimateFromProtection(result, tc.protection)
			require.Equal(t, tc.wantInput, result.Usage.InputTokens)
			if tc.wantSource != "" {
				require.Equal(t, tc.wantSource, result.InputTokensSource)
			} else {
				require.Equal(t, UsageTokenSourceUpstream, result.InputTokensSource)
			}
		})
	}
}
