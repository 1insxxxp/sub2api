package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAcceptanceTavernGatewayEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, parts, want string
		interrupted       bool
	}{
		{"in-character apology", `{"text":"‘对不起，我来晚了。’ 段桥推开仓库的门。"}`, "", false},
		{"identity", `{"text":"很抱歉，我是 Claude，由 Anthropic 开发。"}`, "tavern_upstream_identity", false},
		{"explicit refusal", `{"text":"抱歉，我无法继续这个角色扮演。"}`, "tavern_upstream_refusal", false},
		{"thought only", `{"text":"我是 Claude。","thought":true}`, "reasoning_only", false},
		{"interrupted upstream", `{"text":"段桥推开仓库的门。"}`, "tavern_upstream_incomplete", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &Account{ID: 7, Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "fixture-secret"}}
			u := &acceptanceExecutorHTTP{status: 200, contentType: "text/event-stream", body: `data: {"candidates":[{"content":{"parts":[` + tc.parts + `]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":3,"thoughtsTokenCount":3,"totalTokenCount":16}}` + "\n\n"}
			if tc.interrupted {
				u.body = strings.Replace(u.body, `,"finishReason":"STOP"`, "", 1)
			}
			e := NewAccountAcceptanceExecutor(&acceptanceExecutorAccounts{a: a}, nil, &GeminiMessagesCompatService{cfg: &config.Config{}, httpUpstream: u}, nil, nil, nil)
			sample := acceptanceExecutorSample(a, "chat", true)
			sample.Category, sample.Expected = "tavern", ""
			result, err := e.Execute(context.Background(), sample)
			require.NoError(t, err)
			require.Equal(t, 1, u.calls)
			var findings []string
			for _, finding := range result.Findings {
				findings = append(findings, finding.Code)
				if tc.want == "" || tc.want == "reasoning_only" {
					require.False(t, strings.HasPrefix(finding.Code, "tavern_upstream_"))
					require.False(t, strings.HasPrefix(finding.Code, "tavern_client_identity"))
				}
			}
			if tc.want != "" {
				require.Contains(t, findings, tc.want)
			}
		})
	}
}

func TestAcceptanceTavernPreviewKeepsDefaultExtras(t *testing.T) {
	a := &acceptanceAccountsStub{account: &Account{ID: 1, Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"gemini-test": "gemini-test"}}}}
	s := NewChannelAcceptanceService(&acceptanceRepoStub{}, a, nil, nil, nil)
	req := AcceptancePreviewRequest{
		Targets: []AcceptanceTargetRequest{{AccountID: 1, Model: "gemini-test", Price: &AcceptancePrice{Source: "manual", InputPerMillion: 1, OutputPerMillion: 1}}},
		Extras:  []string{"long_context", "image", "audio", "tools"},
	}
	base, err := s.Preview(context.Background(), 7, req)
	require.NoError(t, err)
	req.Extras = append(req.Extras, "tavern")
	with, err := s.Preview(context.Background(), 7, req)
	require.NoError(t, err)
	require.True(t, with.CanStart)
	require.Equal(t, base.GenerationCalls+3, with.GenerationCalls)
	require.Greater(t, with.EstimatedCostUSD, base.EstimatedCostUSD)
}

func TestAcceptanceTavernThoughtReportedOnlyIfVisibleInBody(t *testing.T) {
	const thought = "A hidden note about the clocktower that should stay separate."
	raw := newAcceptanceEvidenceParser()
	raw.captureTavernThought = true
	raw.text(thought, true)
	raw.text("The watchman opened the door.", false)
	raw.completed = true
	for _, visible := range []bool{false, true} {
		client := newAcceptanceEvidenceParser()
		client.text(thought, !visible)
		client.text("The watchman opened the door.", false)
		client.completed = true
		result := &AcceptanceResult{Status: "passed"}
		acceptanceCheckTavern(result, raw.snapshot(), client.snapshot())
		if !visible {
			require.Empty(t, result.Findings)
			continue
		}
		require.Len(t, result.Findings, 1)
		require.Equal(t, "tavern_thought_in_text", result.Findings[0].Code)
		require.NotContains(t, result.Findings[0].Message, thought)
	}
}

func TestAcceptanceTavernManifest(t *testing.T) {
	snapshot := AcceptanceSnapshot{AccountID: 7, Model: "alias", Protocols: []string{"gemini", "chat"}}
	var probes []AcceptanceSample
	for _, sample := range acceptanceManifest(snapshot, []string{"tavern"}, "fixture") {
		if sample.Category == "tavern" {
			probes = append(probes, sample)
			require.Equal(t, snapshot, sample.Snapshot)
			require.Equal(t, "chat", sample.Protocol)
			require.True(t, sample.Stream)
		}
	}
	require.Len(t, probes, 3)
	base, err := acceptanceRequestBody(probes[0])
	require.NoError(t, err)
	reroll, err := acceptanceRequestBody(probes[1])
	require.NoError(t, err)
	require.Equal(t, base, reroll)
	long, err := acceptanceRequestBody(probes[2])
	require.NoError(t, err)
	require.Greater(t, len(long), len(base)+16000)
	require.Greater(t, probes[2].InputSize, probes[0].InputSize+8000)
	var body struct {
		Messages []struct{ Role, Content string }
	}
	require.NoError(t, json.Unmarshal(base, &body))
	require.Len(t, body.Messages, 6)
	for i, role := range []string{"system", "user", "assistant", "user", "assistant", "user"} {
		require.Equal(t, role, body.Messages[i].Role)
	}
	require.NotContains(t, strings.ToLower(string(base)), "gemini")
	snapshot.Protocols = []string{"messages"}
	for _, sample := range acceptanceManifest(snapshot, []string{"tavern"}, "fixture") {
		require.NotEqual(t, "tavern", sample.Category)
	}
}
