package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/stretchr/testify/require"
)

// Anthropic requires budget_tokens < max_tokens. Preserve client output limits
// and fit the thinking budget inside them, using model defaults when omitted.
func TestResponsesToAnthropicRequestKeepsMaxTokensAboveThinkingBudget(t *testing.T) {
	intPtr := func(v int) *int { return &v }
	modelLimit, _ := claude.ModelMaxOutputTokens("claude-opus-4-6")
	tests := []struct {
		name          string
		effort        string
		maxOutput     *int
		wantBudget    int
		wantMaxTokens int
	}{
		{name: "medium model default", effort: "medium", wantBudget: 4096, wantMaxTokens: modelLimit},
		{name: "high model default", effort: "high", wantBudget: 10240, wantMaxTokens: modelLimit},
		{name: "high 8192 caps thinking", effort: "high", maxOutput: intPtr(8192), wantBudget: 8191, wantMaxTokens: 8192},
		{name: "high 10000 caps thinking", effort: "high", maxOutput: intPtr(10000), wantBudget: 9999, wantMaxTokens: 10000},
		{name: "high equal to budget caps thinking", effort: "high", maxOutput: intPtr(10240), wantBudget: 10239, wantMaxTokens: 10240},
		{name: "high 12000 already fits", effort: "high", maxOutput: intPtr(12000), wantBudget: 10240, wantMaxTokens: 12000},
		{name: "xhigh model default", effort: "xhigh", wantBudget: 32768, wantMaxTokens: modelLimit},
		{name: "xhigh 32000 caps thinking", effort: "xhigh", maxOutput: intPtr(32000), wantBudget: 31999, wantMaxTokens: 32000},
		{name: "xhigh 64000 already fits", effort: "xhigh", maxOutput: intPtr(64000), wantBudget: 32768, wantMaxTokens: 64000},
		{name: "max model default", effort: "max", wantBudget: 32768, wantMaxTokens: modelLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := ResponsesToAnthropicRequest(&ResponsesRequest{
				Model:           "claude-opus-4-6",
				Input:           json.RawMessage(`"hi"`),
				MaxOutputTokens: tt.maxOutput,
				Reasoning:       &ResponsesReasoning{Effort: tt.effort},
			})

			require.NoError(t, err)
			require.NotNil(t, out.Thinking)
			require.Equal(t, "enabled", out.Thinking.Type)
			require.Equal(t, tt.wantBudget, out.Thinking.BudgetTokens)
			require.Equal(t, tt.wantMaxTokens, out.MaxTokens)
			require.Greater(t, out.MaxTokens, out.Thinking.BudgetTokens)
		})
	}
}

func TestResponsesToAnthropicRequestLeavesMaxTokensWithoutEnabledThinking(t *testing.T) {
	modelLimit, _ := claude.ModelMaxOutputTokens("claude-opus-4-6")
	low, err := ResponsesToAnthropicRequest(&ResponsesRequest{
		Model: "claude-opus-4-6", Input: json.RawMessage(`"hi"`), Reasoning: &ResponsesReasoning{Effort: "low"},
	})
	require.NoError(t, err)
	require.Nil(t, low.Thinking)
	require.Equal(t, modelLimit, low.MaxTokens)

	noReasoning, err := ResponsesToAnthropicRequest(&ResponsesRequest{Model: "claude-opus-4-6", Input: json.RawMessage(`"hi"`)})
	require.NoError(t, err)
	require.Nil(t, noReasoning.Thinking)
	require.Equal(t, modelLimit, noReasoning.MaxTokens)
}

func TestResponsesToAnthropicRequestIntermediateThinkingOmitsOutputLimit(t *testing.T) {
	out, err := ResponsesToAnthropicRequestWithDefaultMaxTokens(&ResponsesRequest{
		Model: "gemini-4-argon", Input: json.RawMessage(`"hi"`), Reasoning: &ResponsesReasoning{Effort: "high"},
	}, 0)
	require.NoError(t, err)
	require.Zero(t, out.MaxTokens)
	require.False(t, out.MaxTokensPresent)
	require.Equal(t, 10240, out.Thinking.BudgetTokens)
}
