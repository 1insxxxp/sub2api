//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAnthropicDefaultCacheTTL(t *testing.T) {
	for _, tc := range []struct {
		name, ttl, body, path, want string
	}{
		{"missing TTL uses account default", "1h", `{"messages":[{"role":"user","content":[{"type":"text","text":"hello","cache_control":{"type":"ephemeral"}}]}]}`, "messages.0.content.0.cache_control.ttl", "1h"},
		{"client 5m wins", "1h", `{"cache_control":{"type":"ephemeral","ttl":"5m"}}`, "cache_control.ttl", "5m"},
		{"client 1h wins", "5m", `{"cache_control":{"type":"ephemeral","ttl":"1h"}}`, "cache_control.ttl", "1h"},
		{"unmarked request gets default breakpoint", "1h", `{"messages":[{"role":"user","content":"hello"}]}`, "messages.0.content.0.cache_control.ttl", "1h"},
		{"short default", "5m", `{"cache_control":{"type":"ephemeral"}}`, "cache_control.ttl", "5m"},
		{"tool schema is data", "1h", `{"tools":[{"name":"test","input_schema":{"cache_control":{"type":"ephemeral"}},"cache_control":{"type":"ephemeral"}}]}`, "tools.0.input_schema.cache_control.ttl", ""},
		{"later default respects earlier client 5m", "1h", `{"system":[{"type":"text","text":"prefix","cache_control":{"type":"ephemeral","ttl":"5m"}}],"cache_control":{"type":"ephemeral"}}`, "cache_control.ttl", "5m"},
		{"earlier default respects later client 1h", "5m", `{"tools":[{"name":"test","cache_control":{"type":"ephemeral"}}],"cache_control":{"type":"ephemeral","ttl":"1h"}}`, "tools.0.cache_control.ttl", "1h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &Account{Platform: PlatformAnthropic, Extra: map[string]any{"anthropic_default_cache_ttl": tc.ttl}}
			out := applyAnthropicDefaultCacheTTL([]byte(tc.body), account)
			require.Equal(t, tc.want, gjson.GetBytes(out, tc.path).String())
			require.Equal(t, string(out), string(applyAnthropicDefaultCacheTTL(out, account)), "must be idempotent")
		})
	}
}

func TestAnthropicDefaultCacheTTL_Forwarding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, defaultTTL := range []string{"5m", "1h"} {
		for _, endpoint := range []string{"messages", "chat/completions", "responses", "messages/count_tokens"} {
			for _, passthrough := range []bool{false, true} {
				for _, clientTTL := range []string{"", "5m", "1h"} {
					t.Run(fmt.Sprintf("%s/default=%s/passthrough=%t/client=%s", endpoint, defaultTTL, passthrough, clientTTL), func(t *testing.T) {
						account := newAnthropicAPIKeyAccountForTest()
						account.Extra[anthropicDefaultCacheTTLKey] = defaultTTL
						account.Extra["anthropic_passthrough"] = passthrough
						cache := ""
						if clientTTL != "" {
							cache = fmt.Sprintf(`,"cache_control":{"type":"ephemeral","ttl":%q}`, clientTTL)
						}
						input := `"messages":[{"role":"user","content":"hello"}]`
						if endpoint == "responses" {
							input = `"input":"hello"`
						}
						body := []byte(fmt.Sprintf(`{"model":"claude-sonnet-4-5","stream":true,"max_tokens":2048,%s%s}`, input, cache))
						upstream := &anthropicHTTPUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
						if endpoint == "messages/count_tokens" {
							upstream.resp = &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"input_tokens":10}`))}
						}
						svc := &GatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream, tlsFPProfileService: &TLSFingerprintProfileService{}}
						c, _ := gin.CreateTestContext(httptest.NewRecorder())
						c.Request = httptest.NewRequest(http.MethodPost, "/v1/"+endpoint, strings.NewReader(string(body)))
						parsed, err := ParseGatewayRequest(NewRequestBodyRef(body), PlatformAnthropic)
						require.NoError(t, err)
						accepted := 0
						parsed.OnUpstreamAccepted = func() { accepted++ }
						switch endpoint {
						case "messages":
							_, err = svc.Forward(context.Background(), c, account, parsed)
						case "chat/completions":
							_, err = svc.ForwardAsChatCompletions(context.Background(), c, account, body, parsed)
						case "responses":
							_, err = svc.ForwardAsResponses(context.Background(), c, account, body, parsed)
						case "messages/count_tokens":
							err = svc.ForwardCountTokens(context.Background(), c, account, parsed)
						}
						require.NoError(t, err)
						want, path := clientTTL, "cache_control.ttl"
						if want == "" {
							want, path = defaultTTL, "messages.0.content.0.cache_control.ttl"
							if endpoint == "chat/completions" {
								path = "cache_control.ttl"
							}
						}
						require.Equal(t, want, gjson.GetBytes(upstream.lastBody, path).String(), string(upstream.lastBody))
						require.Equal(t, string(body), string(parsed.Body.Bytes()), "account defaults must not leak into another retry")
						if endpoint == "messages" && !passthrough {
							require.Equal(t, 1, accepted, "keep the upstream acceptance callback")
						}
					})
				}
			}
		}
	}
}

func TestAnthropicDefaultCacheTTL_UnconfiguredAndOtherPlatforms(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"hello"}]}`)
	for _, account := range []*Account{nil, {Platform: PlatformAnthropic}, {Platform: PlatformGemini, Extra: map[string]any{"anthropic_default_cache_ttl": "1h"}}} {
		require.Equal(t, body, applyAnthropicDefaultCacheTTL(body, account))
	}
}

func TestAnthropicDefaultCacheTTL_OAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, defaultTTL := range []string{"5m", "1h"} {
		for _, clientTTL := range []string{"", "5m", "1h"} {
			t.Run(defaultTTL+"/client="+clientTTL, func(t *testing.T) {
				account := newAnthropicOAuthAccountForPartialUsageTest()
				account.Extra = map[string]any{anthropicDefaultCacheTTLKey: defaultTTL}
				cache := `"cache_control":{"type":"ephemeral"}`
				if clientTTL != "" {
					cache = fmt.Sprintf(`"cache_control":{"type":"ephemeral","ttl":%q}`, clientTTL)
				}
				body := []byte(fmt.Sprintf(`{"model":"claude-opus-4-6","max_tokens":100,"stream":true,"messages":[{"role":"user","content":[{"type":"text","text":"hello",%s}]}]}`, cache))
				upstream := &anthropicHTTPUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
				svc := &GatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream, tlsFPProfileService: &TLSFingerprintProfileService{}}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body)))
				_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, nil)
				require.NoError(t, err)
				want := clientTTL
				if want == "" {
					want = defaultTTL
				}
				messages := gjson.GetBytes(upstream.lastBody, "messages").Array()
				require.NotEmpty(t, messages)
				require.Equal(t, want, messages[len(messages)-1].Get("content.0.cache_control.ttl").String(), string(upstream.lastBody))
				requireCacheTTLOrderAccepted(t, upstream.lastBody)
			})
		}
	}
}

func TestAnthropicDefaultCacheTTL_OAuthSystem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, endpoint := range []string{"chat/completions", "responses"} {
		t.Run(endpoint, func(t *testing.T) {
			account := newAnthropicOAuthAccountForPartialUsageTest()
			account.Extra = map[string]any{anthropicDefaultCacheTTLKey: "1h"}
			system := `{"type":"text","text":"stable instructions","cache_control":{"type":"ephemeral"}}`
			body := []byte(`{"model":"claude-opus-4-6","max_tokens":100,"stream":true,"messages":[{"role":"system","content":[` + system + `]},{"role":"user","content":"hello"}]}`)
			if endpoint == "responses" {
				body = []byte(`{"model":"claude-opus-4-6","max_output_tokens":100,"stream":true,"input":[{"type":"message","role":"developer","content":[{"type":"input_text","text":"stable instructions","cache_control":{"type":"ephemeral"}}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"hello"}]}]}`)
			}
			upstream := &anthropicHTTPUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
			svc := &GatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream, tlsFPProfileService: &TLSFingerprintProfileService{}}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/"+endpoint, strings.NewReader(string(body)))
			var err error
			if endpoint == "responses" {
				_, err = svc.ForwardAsResponses(context.Background(), c, account, body, nil)
			} else {
				_, err = svc.ForwardAsChatCompletions(context.Background(), c, account, body, nil)
			}
			require.NoError(t, err)
			require.Equal(t, "1h", gjson.GetBytes(upstream.lastBody, "messages.0.content.0.cache_control.ttl").String(), string(upstream.lastBody))
			requireCacheTTLOrderAccepted(t, upstream.lastBody)
		})
	}
}

func TestValidateAnthropicDefaultCacheTTLExtra(t *testing.T) {
	for _, value := range []any{nil, "", "5m", "1h"} {
		require.NoError(t, ValidateAnthropicDefaultCacheTTLExtra(map[string]any{"anthropic_default_cache_ttl": value}))
	}
	for _, value := range []any{true, 5, "2h", " 5m "} {
		require.Error(t, ValidateAnthropicDefaultCacheTTLExtra(map[string]any{"anthropic_default_cache_ttl": value}))
	}
}

func TestAnthropicDefaultCacheTTL_DisablesLegacyInjectionAndBillingFallback(t *testing.T) {
	repo := &gatewayTTLSettingRepo{data: map[string]string{SettingKeyEnableAnthropicCacheTTL1hInjection: "true"}}
	gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{})
	t.Cleanup(func() { gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{}) })
	svc := &GatewayService{settingService: NewSettingService(repo, nil)}
	account := &Account{Platform: PlatformAnthropic, Type: AccountTypeOAuth, Extra: map[string]any{"anthropic_default_cache_ttl": "1h"}}
	require.False(t, svc.shouldInjectAnthropicCacheTTL1h(context.Background(), account))
	_, override := svc.resolveCacheTTLUsageOverrideTarget(context.Background(), account)
	require.False(t, override)
	account.Extra["cache_ttl_override_enabled"] = true
	account.Extra["cache_ttl_override_target"] = "5m"
	target, override := svc.resolveCacheTTLUsageOverrideTarget(context.Background(), account)
	require.True(t, override)
	require.Equal(t, "5m", target)
}
