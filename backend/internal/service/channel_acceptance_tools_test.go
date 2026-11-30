package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAcceptanceToolRoundTrip(t *testing.T) {
	for _, protocol := range []string{"gemini", "chat"} {
		t.Run(protocol, func(t *testing.T) {
			a := &Account{ID: 7, Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test"}}
			snapshot := acceptanceExecutorSample(a, protocol, true).Snapshot
			snapshot.Platform, snapshot.AccountType = a.Platform, a.Type
			snapshot.Price = AcceptancePrice{InputPerMillion: 1, OutputPerMillion: 2, Source: "manual"}
			var sample AcceptanceSample
			for _, s := range acceptanceManifest(snapshot, []string{"tools"}, "nonce-1") {
				if s.Category == "tools" && s.Protocol == protocol {
					sample = s
				}
			}
			require.NotEmpty(t, sample.ID)
			u := &acceptanceExecutorHTTP{status: 200, contentType: "text/event-stream"}
			u.fn = func(r *http.Request) {
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				if u.calls == 1 {
					require.NotContains(t, string(body), `"mode":"ANY"`)
					u.body = `data: {"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"acceptance_echo","args":{"value":"nonce-1"}},"thoughtSignature":"fixture-signature"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":9,"totalTokenCount":109}}` + "\n\n"
					return
				}
				require.Equal(t, 2, u.calls)
				if protocol == "gemini" {
					require.Contains(t, string(body), `"thoughtSignature":"fixture-signature"`)
				}
				require.Contains(t, string(body), `"functionResponse"`)
				start := strings.Index(string(body), "acceptance-result-")
				require.NotEqual(t, -1, start)
				value := strings.SplitN(string(body[start:]), `"`, 2)[0]
				response, err := json.Marshal(map[string]any{"text": value})
				require.NoError(t, err)
				u.body = `data: {"candidates":[{"content":{"parts":[` + string(response) + `]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":130,"candidatesTokenCount":10,"totalTokenCount":140}}` + "\n\n"
			}
			e := NewAccountAcceptanceExecutor(&acceptanceExecutorAccounts{a: a}, nil, &GeminiMessagesCompatService{cfg: &config.Config{}, httpUpstream: u}, nil, nil, nil)
			result, err := e.Execute(context.Background(), sample)
			require.NoError(t, err)
			require.Equal(t, 2, u.calls)
			require.True(t, acceptanceHasFinding(result, "tool_round_trip_passed"), "%+v", result.Findings)
			require.NotNil(t, result.CostUSD)
			require.InDelta(t, 268.0/1e6, *result.CostUSD, 1e-12)
		})
	}
}

func TestAcceptanceToolRoundTripCompletionIsSeparateFromUsage(t *testing.T) {
	for _, tc := range []struct{ scenario, finding, status string }{
		{"old challenge", "tool_round_trip_mismatch", "anomaly"},
		{"no usage", "tool_round_trip_passed", "inconclusive"},
		{"http error", "tool_round_trip_inconclusive", "inconclusive"},
		{"cancelled before dispatch", "tool_round_trip_inconclusive", "inconclusive"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			a := &Account{ID: 7, Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test"}}
			s := acceptanceExecutorSample(a, "gemini", true)
			s.Category, s.Expected, s.ToolRoundTrip = "tools", "nonce-1", true
			s.Snapshot.Price = AcceptancePrice{InputPerMillion: 1, OutputPerMillion: 2, Source: "manual"}
			u := &acceptanceExecutorHTTP{status: 200, contentType: "text/event-stream", body: `data: {"candidates":[{"content":{"parts":[{"functionCall":{"name":"acceptance_echo","args":{"value":"nonce-1"}}}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":9,"totalTokenCount":109}}` + "\n\n"}
			u.fn = func(r *http.Request) {
				if u.calls == 1 {
					return
				}
				if tc.scenario == "http error" {
					u.status, u.body = 400, `{"error":{"message":"unexpected tool response"}}`
					return
				}
				value := s.Expected
				if tc.scenario == "no usage" {
					b, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					_, field, ok := strings.Cut(string(b), "acceptance-result-")
					require.True(t, ok)
					value = "acceptance-result-" + strings.SplitN(field, `"`, 2)[0]
				}
				u.body = `data: {"candidates":[{"content":{"parts":[{"text":"` + value + `"}]},"finishReason":"STOP"}]}` + "\n\n"
			}
			ctx := context.Background()
			if tc.scenario == "cancelled before dispatch" {
				ctx = context.WithValue(ctx, acceptanceToolFollowupGateKey{}, func(context.Context) bool { return false })
			}
			e := NewAccountAcceptanceExecutor(&acceptanceExecutorAccounts{a: a}, nil, &GeminiMessagesCompatService{cfg: &config.Config{}, httpUpstream: u}, nil, nil, nil)
			r, err := e.Execute(ctx, s)
			require.NoError(t, err)
			require.Equal(t, tc.status, r.Status, "%+v", r.Findings)
			require.True(t, acceptanceHasFinding(r, "tool_call_received"))
			require.True(t, acceptanceHasFinding(r, tc.finding), "%+v", r.Findings)
			if tc.scenario == "cancelled before dispatch" {
				require.Equal(t, 1, u.calls)
				require.NotNil(t, r.CostUSD)
			} else {
				require.Equal(t, 2, u.calls)
				require.Nil(t, r.CostUSD, "a partial charge must not release the two-turn reservation")
			}
		})
	}
}

func TestAcceptanceToolCallReportsConversionLoss(t *testing.T) {
	raw, client := newAcceptanceEvidenceParser(), newAcceptanceEvidenceParser()
	raw.Feed([]byte(`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"acceptance_echo","args":{"value":"expected"}}}]},"finishReason":"STOP"}]}`))
	client.Feed([]byte(`{"choices":[{"message":{"content":"expected"},"finish_reason":"stop"}]}`))
	raw.Finish()
	client.Finish()
	result := &AcceptanceResult{}
	acceptanceCheckToolCall(AcceptanceSample{Expected: "expected"}, result, raw, client)
	require.Equal(t, "anomaly", result.Status)
	require.True(t, acceptanceHasFinding(result, "client_tool_call_lost"))
}
