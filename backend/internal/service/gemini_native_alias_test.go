//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeminiForwardNative_RoutingAliasUsesRelayModel(t *testing.T) {
	for alias, target := range map[string]string{
		"gemini-4-argon": "[量]gemini-4-argon", "按量vet/gemini-4-argon": "[量]gemini-4-argon",
		"逆ais/gemini-3.8-flash": "gemini-3.8-flash-按量", "逆ais/gemini-4-hydrogen": "gemini-4-hydrogen-按量",
	} {
		t.Run(alias, func(t *testing.T) {
			svc, upstream := newGeminiVertexAPIKeyTestService()
			account := geminiSignalTestAccount()
			account.Credentials["model_mapping"] = map[string]any{alias: target}
			c, recorder := newGeminiNativeTestContext(t)
			result, err := svc.ForwardNative(context.Background(), c, account, alias, "generateContent", false, geminiSignalTestRequest())
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, 1, upstream.calls)
			require.Equal(t, "/v1beta/models/"+target+":generateContent", upstream.lastReq.URL.Path)
			require.Equal(t, "/v1beta/models/"+url.PathEscape(target)+":generateContent", upstream.lastReq.URL.EscapedPath())
			require.Equal(t, alias, result.Model)
			require.Equal(t, target, result.UpstreamModel)
		})
	}
}

func TestGeminiAccountConnection_StreamsMappedRelayModel(t *testing.T) {
	const alias, target = "逆ais/gemini-3.8-flash", "gemini-3.8-flash-按量"
	compat, upstream := newGeminiVertexAPIKeyTestService()
	upstream.response.Body = io.NopCloser(strings.NewReader("data: " + geminiVertexAPIKeyTestResponse + "\n\n"))
	svc := &AccountTestService{cfg: compat.cfg, httpUpstream: upstream}
	account := geminiSignalTestAccount()
	account.Credentials["model_mapping"] = map[string]any{alias: target}
	c, rec := newGeminiNativeTestContext(t)
	require.NoError(t, svc.testGeminiAccountConnection(c, account, alias, "hello"))
	require.Equal(t, 1, upstream.calls)
	require.Equal(t, "/v1beta/models/"+url.PathEscape(target)+":streamGenerateContent?alt=sse", upstream.lastReq.URL.RequestURI())
	require.Contains(t, rec.Body.String(), `"text":"hello"`)
}

func TestGeminiForwardNative_TaggedAliasDoesNotBroadenOtherProviders(t *testing.T) {
	const alias = "按量vet/gemini-4-argon"
	for _, provider := range []string{"vertex_express", "vertex_project", "oauth", "code_assist"} {
		t.Run(provider, func(t *testing.T) {
			svc, upstream := newGeminiVertexAPIKeyTestService()
			account := geminiSignalTestAccount()
			switch provider {
			case "vertex_express":
				account = geminiVertexAPIKeyTestAccount("")
			case "vertex_project":
				account = geminiVertexAPIKeyTestAccount("test-project")
			case "oauth", "code_assist":
				account.Type = AccountTypeOAuth
				if provider == "code_assist" {
					account.Credentials["project_id"] = "test-project"
				}
			}
			account.Credentials["model_mapping"] = map[string]any{alias: "[量]gemini-4-argon"}
			c, recorder := newGeminiNativeTestContext(t)
			result, err := svc.ForwardNative(context.Background(), c, account, alias, "generateContent", false, geminiSignalTestRequest())
			require.Error(t, err)
			require.Nil(t, result)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Zero(t, upstream.calls)
		})
	}
}

// Routing aliases are local identifiers, never literal model paths for another
// provider. This must also hold for Vertex and Code Assist, whose builders do
// not use the AI Studio URL guard.
func TestGeminiForwardNative_RoutingAliasRequiresSafeAccountMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const alias = "按量vet/gemini-4-argon"
	for _, provider := range []string{"api_key", "vertex_express", "vertex_project", "oauth", "code_assist"} {
		for _, target := range []string{"", "prefix/../gemini-4-argon", "gemini-4-argon?key=other"} {
			t.Run(provider+"/"+target, func(t *testing.T) {
				svc, upstream := newGeminiVertexAPIKeyTestService()
				account := geminiSignalTestAccount()
				switch provider {
				case "vertex_express":
					account = geminiVertexAPIKeyTestAccount("")
				case "vertex_project":
					account = geminiVertexAPIKeyTestAccount("test-project")
				case "oauth", "code_assist":
					account.Type = AccountTypeOAuth
					account.Credentials["access_token"] = "test-token"
					svc.tokenProvider = &GeminiTokenProvider{}
					if provider == "code_assist" {
						account.Credentials["project_id"] = "test-project"
					}
				}
				if target != "" {
					account.Credentials["model_mapping"] = map[string]any{alias: target}
				}
				c, recorder := newGeminiNativeTestContext(t)
				result, err := svc.ForwardNative(context.Background(), c, account, alias, "generateContent", false, geminiSignalTestRequest())
				require.Error(t, err)
				require.Nil(t, result)
				require.Equal(t, http.StatusBadRequest, recorder.Code)
				require.Zero(t, upstream.calls, "unresolved or unsafe aliases must not reach any upstream")
			})
		}
	}
}

func TestGeminiForwardNative_RoutingAliasUsesMappedModel(t *testing.T) {
	const alias = "按量vet/gemini-4-argon"
	for _, provider := range []string{"api_key", "vertex_express", "vertex_project"} {
		t.Run(provider, func(t *testing.T) {
			svc, upstream := newGeminiVertexAPIKeyTestService()
			account := geminiSignalTestAccount()
			if provider == "vertex_express" {
				account = geminiVertexAPIKeyTestAccount("")
			} else if provider == "vertex_project" {
				account = geminiVertexAPIKeyTestAccount("test-project")
			}
			account.Credentials["model_mapping"] = map[string]any{alias: "gemini-4-argon"}
			c, recorder := newGeminiNativeTestContext(t)
			result, err := svc.ForwardNative(context.Background(), c, account, alias, "generateContent", false, geminiSignalTestRequest())
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, 1, upstream.calls)
			require.Contains(t, upstream.lastReq.URL.Path, "/models/gemini-4-argon:generateContent")
			require.Equal(t, alias, result.Model)
			require.Equal(t, 10, result.Usage.InputTokens)
			require.Equal(t, 5, result.Usage.OutputTokens)
		})
	}
}
