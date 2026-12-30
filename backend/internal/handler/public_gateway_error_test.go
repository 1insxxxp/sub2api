package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/service"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type publicGatewaySettingsRepo struct {
	service.SettingRepository
	settings string
	reads    int
}

func TestPublicGatewayWriterDelegatesDeadlinesThroughOpsWriter(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	inner := &deadlineTrackingResponseWriter{ResponseWriter: c.Writer}
	public := &publicGatewayWriter{ResponseWriter: inner, context: c}
	ops := acquireOpsCaptureWriter(public)
	defer releaseOpsCaptureWriter(ops)
	deadline := time.Now().Add(time.Second)
	require.NoError(t, http.NewResponseController(ops).SetReadDeadline(deadline))
	require.Equal(t, deadline, inner.readDeadline)
	require.NoError(t, http.NewResponseController(ops).SetWriteDeadline(deadline))
	require.Equal(t, deadline, inner.writeDeadline)
}

func TestPublicGatewayIngressErrorsCleanProseWithoutRemapping(t *testing.T) {
	for _, body := range []string{
		`{"code":"API_KEY_REQUIRED","message":"密钥无效🚨 SixAI XyRelay invalid key"}`,
		`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"分组异常🙂 SixAI XyRelay permission denied"}}`,
	} {
		engine := gin.New()
		engine.Use(PublicGatewayErrorMiddleware(true))
		engine.GET("/v1/test", func(c *gin.Context) { c.Data(403, "application/json", []byte(body)) })
		out := httptest.NewRecorder()
		engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
		require.Equal(t, 403, out.Code)
		for _, forbidden := range []string{"密钥", "分组", "🚨", "🙂", "SixAI", "XyRelay"} {
			require.NotContains(t, out.Body.String(), forbidden)
		}
		var original, cleaned map[string]any
		require.NoError(t, json.Unmarshal([]byte(body), &original))
		require.NoError(t, json.Unmarshal(out.Body.Bytes(), &cleaned))
		if nested, ok := original["error"].(map[string]any); ok {
			nested["message"] = "error permission denied"
		} else {
			original["message"] = "error invalid key"
		}
		require.Equal(t, original, cleaned)
	}
}

func (r *publicGatewaySettingsRepo) GetValue(context.Context, string) (string, error) {
	r.reads++
	return r.settings, nil
}

func TestPublicGatewayConfiguredErrors(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{{ID: "custom", Name: "自定义中断提示", Enabled: true, Pattern: "incomplete_stream", Status: 503, Code: "stream_interrupted", Message: "生成中断，请重试。"}}
	// A catch-all makes trusted local error precedence observable.
	settings.Fallback = service.PublicGatewayError{Status: 502, Code: "custom_failure", Message: "请稍后再试。"}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	for _, tc := range []struct {
		name, path string
		status     int
		body, want string
		wantStatus int
		wantReads  int
	}{
		{"http", "/v1/chat/completions", 502, `{"error":{"message":"incomplete_stream private.invalid"}}`, "stream_interrupted", 503, 1},
		{"gemini", "/v1beta/models/test", 502, `{"error":{"code":502,"message":"incomplete_stream private.invalid"}}`, "INTERNAL", 503, 1},
		{"sse", "/v1/chat/completions", 200, "data: {\"error\":{\"code\":\"incomplete_stream\",\"message\":\"private.invalid\"}}\n\n", "stream_interrupted", 200, 1},
		{"responses", "/v1/responses", 200, "event: response.failed\ndata: {\"type\":\"response.failed\",\"response\":{\"error\":{\"code\":\"incomplete_stream\"}}}\n\n", "stream_interrupted", 200, 1},
		{"async task", "/v1/videos/job", 200, `{"status":"failed","error":{"code":"incomplete_stream","message":"private.invalid"}}`, "stream_interrupted", 200, 1},
		{"success", "/v1/chat/completions", 200, `{"choices":[{"message":{"content":"hello"}}]}`, "hello", 200, 0},
		{"successful stream", "/v1/chat/completions", 200, "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\n", "hello", 200, 0},
		{"local balance", "/v1/chat/completions", 402, `{"error":{"code":"INSUFFICIENT_BALANCE","message":"insufficient balance"}}`, "insufficient_balance", 402, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			svc := service.NewSettingService(repo, &config.Config{})
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false, svc))
			engine.GET(tc.path, func(c *gin.Context) {
				if tc.name == "sse" || tc.name == "responses" || tc.name == "successful stream" {
					c.Data(tc.status, "text/event-stream", []byte(tc.body))
					return
				}
				c.Data(tc.status, "application/json", []byte(tc.body))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.Equal(t, tc.wantStatus, out.Code)
			require.Contains(t, out.Body.String(), tc.want)
			require.NotContains(t, out.Body.String(), "private.invalid")
			require.Equal(t, tc.wantReads, repo.reads)
		})
	}
}

func TestPublicGatewayVideoReadCapabilityErrorIsExact(t *testing.T) {
	for _, tail := range []string{"", " (private account details)"} {
		engine := gin.New()
		engine.Use(PublicGatewayErrorMiddleware(true), PublicGatewayErrorsAfterIngress())
		engine.POST("/v1/responses", func(c *gin.Context) {
			service.SetOpsUpstreamError(c, 422, service.OpenAIVideoReadToolUnsupportedMessage+tail, "")
			c.JSON(422, gin.H{"error": gin.H{"type": "invalid_request_error", "message": service.OpenAIVideoReadToolUnsupportedMessage + tail}})
		})
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest("POST", "/v1/responses", nil))
		if tail == "" {
			require.Equal(t, 422, rec.Code)
			require.Contains(t, rec.Body.String(), "video_read_unsupported")
		} else {
			require.NotContains(t, rec.Body.String(), "private account details")
			require.NotContains(t, rec.Body.String(), "video_read_unsupported")
		}
	}
}

func TestPublicGatewayStreamRulesUseOriginalUpstreamError(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{{ID: "quota", Name: "quota", Enabled: true, UpstreamStatuses: []int{400}, Pattern: "Resource has been exhausted", Status: 503, Code: "quota_exhausted", Message: "quota exhausted"}}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	for _, frame := range []string{
		"data: {\"error\":{\"type\":\"api_error\",\"message\":\"Upstream request failed\"}}\n\n",
		"event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"message\":\"Upstream request failed\"}}\n\n",
		"data: {\"error\":{\"code\":502,\"status\":\"INTERNAL\",\"message\":\"Upstream request failed\"}}\n\n",
		"event: response.failed\ndata: {\"type\":\"response.failed\",\"response\":{\"error\":{\"message\":\"Upstream request failed\"}}}\n\n",
	} {
		t.Run(frame, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false, service.NewSettingService(repo, &config.Config{})))
			engine.GET("/v1/test", func(c *gin.Context) {
				service.SetOpsUpstreamError(c, 400, "Resource has been exhausted kiro private.invalid", "")
				c.Data(200, "text/event-stream", []byte(frame))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
			require.Contains(t, out.Body.String(), `"message":"quota exhausted"`)
			require.NotContains(t, out.Body.String(), "kiro")
			require.NotContains(t, out.Body.String(), "private.invalid")
			require.Equal(t, 1, repo.reads)
		})
	}
}

func TestPublicGatewayFailoverPassthroughRetainsOriginalError(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{{ID: "quota", Name: "quota", Enabled: true, UpstreamStatuses: []int{429}, Pattern: "Resource has been exhausted", Status: 503, Code: "quota_exhausted", Message: "quota exhausted"}}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	customMessage := "Upstream request failed"
	passthroughStatus := 502
	passthrough := service.NewErrorPassthroughService(&errorPassthroughRepoStub{rules: []*model.ErrorPassthroughRule{{
		ID: 1, Name: "passthrough", Enabled: true, ErrorCodes: []int{429}, MatchMode: model.MatchModeAny,
		ResponseCode: &passthroughStatus, CustomMessage: &customMessage, SkipMonitoring: true,
	}}}, nil)
	for _, tc := range []struct {
		name   string
		handle func(*gin.Context, *service.UpstreamFailoverError)
	}{
		{"messages", func(c *gin.Context, e *service.UpstreamFailoverError) {
			h := &GatewayHandler{errorPassthroughService: passthrough}
			h.handleFailoverExhausted(c, e, service.PlatformAnthropic, true)
		}},
		{"gemini", func(c *gin.Context, e *service.UpstreamFailoverError) {
			h := &GatewayHandler{errorPassthroughService: passthrough}
			h.handleGeminiFailoverExhausted(c, e)
		}},
		{"openai", func(c *gin.Context, e *service.UpstreamFailoverError) {
			h := &OpenAIGatewayHandler{errorPassthroughService: passthrough}
			h.handleFailoverExhausted(c, e, true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false, service.NewSettingService(repo, &config.Config{})))
			engine.GET("/v1/test", func(c *gin.Context) {
				if tc.name != "gemini" {
					c.Header("Content-Type", "text/event-stream")
				}
				tc.handle(c, &service.UpstreamFailoverError{StatusCode: 429, ResponseBody: []byte(`{"error":{"message":"Resource has been exhausted kiro private.invalid"}}`)})
				require.Equal(t, 429, c.GetInt(service.OpsUpstreamStatusCodeKey))
				require.Contains(t, c.GetString(service.OpsUpstreamErrorMessageKey), "Resource has been exhausted")
				require.True(t, c.GetBool(service.OpsSkipPassthroughKey))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
			require.Contains(t, out.Body.String(), `"message":"quota exhausted"`)
			require.NotContains(t, out.Body.String(), "kiro")
			require.NotContains(t, out.Body.String(), "private.invalid")
		})
	}
}

func TestPublicGatewayRulesPreferOriginalDiagnostic(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{
		{ID: "rate", Name: "generic", Enabled: true, Priority: 10, UpstreamStatuses: []int{429}, Pattern: "rate limit exceeded", Status: 429, Code: "rate_limit", Message: "retry later"},
		{ID: "quota", Name: "specific", Enabled: true, Priority: 20, UpstreamStatuses: []int{429}, Pattern: "Resource has been exhausted", Status: 503, Code: "quota_exhausted", Message: "quota exhausted"},
	}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"http", "application/json", `{"error":{"code":"rate_limit_exceeded","message":"rate limit exceeded"}}`, 502},
		{"async", "application/json", `{"status":"failed","error":{"code":"rate_limit_exceeded","message":"rate limit exceeded"}}`, 200},
		{"sse", "text/event-stream", "data: {\"error\":{\"code\":\"rate_limit_exceeded\",\"message\":\"rate limit exceeded\"}}\n\n", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false, service.NewSettingService(repo, &config.Config{})))
			engine.GET("/v1/test", func(c *gin.Context) {
				service.SetOpsUpstreamError(c, 429, "Resource has been exhausted kiro", "")
				c.Data(tc.status, tc.contentType, []byte(tc.body))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
			require.Contains(t, out.Body.String(), `"message":"quota exhausted"`)
			require.NotContains(t, out.Body.String(), "kiro")
		})
	}
}

func TestPublicGatewayRulesUsePrivateDiagnosticAfterOpsSanitizing(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"http", "application/json", `{"error":{"message":"Upstream request failed"}}`, 502},
		{"async", "application/json", `{"status":"failed","error":{"message":"Upstream request failed"}}`, 200},
		{"sse", "text/event-stream", "data: {\"error\":{\"message\":\"Upstream request failed\"}}\n\n", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false))
			engine.GET("/v1/test", func(c *gin.Context) {
				service.SetOpsUpstreamError(c, 400, "antigravity auth missing project_id https://private.invalid", "")
				c.Set(service.OpsUpstreamErrorMessageKey, "error error")
				c.Data(tc.status, tc.contentType, []byte(tc.body))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
			require.Contains(t, out.Body.String(), `"message":"上游凭证或项目异常"`)
			require.NotContains(t, out.Body.String(), "antigravity")
			require.NotContains(t, out.Body.String(), "project_id")
			require.NotContains(t, out.Body.String(), "private.invalid")
		})
	}
}

func TestPublicGatewayRulesDoNotReusePreviousAccountFailure(t *testing.T) {
	engine := gin.New()
	engine.Use(PublicGatewayErrorMiddleware(false))
	engine.GET("/v1/test", func(c *gin.Context) {
		setOpsSelectedAccount(c, 1, service.PlatformGemini)
		service.SetOpsUpstreamError(c, 429, "Resource has been exhausted", "previous attempt")
		setOpsSelectedAccount(c, 2, service.PlatformGemini)
		c.Data(200, "text/event-stream", []byte("data: {\"error\":{\"code\":400,\"status\":\"INVALID_ARGUMENT\",\"message\":\"invalid_schema\"}}\n\n"))
	})
	out := httptest.NewRecorder()
	engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
	require.Contains(t, out.Body.String(), "工具或请求结构错误")
	require.NotContains(t, out.Body.String(), "上游资源不足")
}

func TestPublicGatewayRulesPreserveErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"http", "application/json", `{"error":{"code":"content_policy_violation","message":"blocked"}}`, 403},
		{"async", "application/json", `{"status":"failed","error":{"code":"content_policy_violation","message":"blocked"}}`, 200},
		{"sse", "text/event-stream", "data: {\"error\":{\"code\":\"content_policy_violation\",\"message\":\"blocked\"}}\n\n", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false))
			engine.GET("/v1/test", func(c *gin.Context) {
				service.SetOpsUpstreamError(c, 403, "blocked", "")
				c.Data(tc.status, tc.contentType, []byte(tc.body))
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/test", nil))
			require.Contains(t, out.Body.String(), `"code":"content_policy_violation"`)
			require.Contains(t, out.Body.String(), "请求触发内容限制，请修改提示词后重试。")
		})
	}
}

func TestPublicGatewayBadRequestDiagnosticsAcrossProtocols(t *testing.T) {
	for _, tc := range []struct {
		name, path, contentType, body string
		status                        int
	}{
		{"chat", "/v1/chat/completions", "application/json", `{"error":{"code":400,"message":"temperature must be between 0 and 2; api_key=privateSecret"}}`, 400},
		{"messages", "/v1/messages", "application/json", `{"error":{"message":"temperature must be between 0 and 2; api_key=privateSecret"}}`, 400},
		{"gemini", "/v1beta/models/test:generateContent", "application/json", `{"error":{"code":400,"status":"INVALID_ARGUMENT","message":"temperature must be between 0 and 2; api_key=privateSecret"}}`, 400},
		{"stream", "/v1/chat/completions", "text/event-stream", "data: {\"error\":{\"code\":400,\"message\":\"temperature must be between 0 and 2; api_key=privateSecret\"}}\n\n", 200},
		{"responses", "/v1/responses", "text/event-stream", "event: response.failed\ndata: {\"type\":\"response.failed\",\"response\":{\"error\":{\"status_code\":400,\"message\":\"temperature must be between 0 and 2; api_key=privateSecret\"}}}\n\n", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false))
			engine.GET(tc.path, func(c *gin.Context) { c.Data(tc.status, tc.contentType, []byte(tc.body)) })
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.Equal(t, tc.status, out.Code)
			require.Contains(t, out.Body.String(), "temperature must be between 0 and 2")
			require.NotContains(t, out.Body.String(), "privateSecret")
		})
	}
}

func TestPublicGatewayLocallyClassifiedResponsesErrors(t *testing.T) {
	for _, tc := range []struct {
		name, path, code, message, forbidden string
		status                               int
	}{
		{
			name:      "reasoning policy denial",
			path:      "/v1/responses",
			code:      "reasoning_effort_denied",
			message:   "Requested reasoning effort is not allowed for this group",
			forbidden: "account_id=private",
			status:    http.StatusForbidden,
		},
		{
			name:      "previous response requires full input",
			path:      "/v1/responses",
			code:      "invalid_request",
			message:   "This account cannot continue previous_response_id. Send the full conversation without previous_response_id.",
			forbidden: "upstream-secret",
			status:    http.StatusBadRequest,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false))
			engine.POST(tc.path, func(c *gin.Context) {
				markLocalGatewayError(c, tc.status, tc.code, tc.message)
				c.JSON(tc.status, gin.H{"error": gin.H{"message": tc.message + " " + tc.forbidden}})
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodPost, tc.path, nil))

			require.Equal(t, tc.status, out.Code)
			require.Contains(t, out.Body.String(), tc.code)
			require.Contains(t, out.Body.String(), tc.message)
			require.NotContains(t, out.Body.String(), tc.forbidden)
		})
	}
}

func TestPublicGatewayConfiguredWSFailover(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message string
		want    string
	}{
		{"short reason", "请求繁忙，请稍后重试。", "请求繁忙，请稍后重试。"},
		{"long UTF8 reason", "请求繁忙 " + strings.Repeat("中", 45), "请求繁忙 " + strings.Repeat("中", 35)},
		{"long clean reason", strings.Repeat("request ", 30), strings.Repeat("request ", 15)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testPublicGatewayConfiguredWSFailover(t, tc.message, tc.want)
		})
	}
}

func testPublicGatewayConfiguredWSFailover(t *testing.T, message, want string) {
	t.Helper()
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{{ID: "rate_limit", Name: "上游限流", Enabled: true, UpstreamStatuses: []int{429}, Status: 503, Code: "retry_later", Message: message}}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	repo := &publicGatewaySettingsRepo{settings: string(raw)}
	svc := service.NewSettingService(repo, &config.Config{})
	reads := make(chan int, 1)
	router := gin.New()
	router.Use(PublicGatewayErrorMiddleware(false, svc))
	router.GET("/v1/responses", func(c *gin.Context) {
		conn, acceptErr := coderws.Accept(c.Writer, c.Request, nil)
		if acceptErr != nil {
			return
		}
		closeOpenAIWSFailoverExhausted(c, conn, &service.UpstreamFailoverError{StatusCode: 429})
		reads <- repo.reads
	})
	server := httptest.NewServer(router)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/v1/responses", nil)
	require.NoError(t, err)
	defer func() { _ = conn.CloseNow() }()
	_, _, err = conn.Read(ctx)
	var closeErr coderws.CloseError
	require.ErrorAs(t, err, &closeErr)
	require.Equal(t, coderws.StatusTryAgainLater, closeErr.Code)
	require.Equal(t, want, closeErr.Reason)
	select {
	case count := <-reads:
		require.Equal(t, 1, count)
	case <-ctx.Done():
		t.Fatal("websocket close did not finish")
	}
}

func TestPublicGatewayWSClientCloseReason(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Fallback.Message = "响应中断，请重试。"
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	for _, tc := range []struct {
		name   string
		status coderws.StatusCode
		cause  error
		want   string
		reads  int
	}{
		{"idle close", coderws.StatusNormalClosure, context.DeadlineExceeded, "", 0},
		{"client canceled", coderws.StatusGoingAway, context.Canceled, "", 0},
		{"upstream error", coderws.StatusInternalError, nil, "响应中断，请重试。", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			svc := service.NewSettingService(repo, &config.Config{})
			ctx := service.WithPublicGatewayErrorSettings(context.Background(), svc)
			var closeErr *service.OpenAIWSClientCloseError
			require.ErrorAs(t, service.NewOpenAIWSClientCloseError(tc.status, "private.invalid", tc.cause), &closeErr)
			require.Equal(t, tc.want, publicOpenAIWSClientCloseReason(ctx, closeErr))
			require.Equal(t, tc.reads, repo.reads)
		})
	}
}

func TestPublicGatewayErrorMiddleware(t *testing.T) {
	t.Run("HTTP error", func(t *testing.T) {
		engine := gin.New()
		engine.Use(PublicGatewayErrorMiddleware(false))
		engine.GET("/v1beta/models/x", func(c *gin.Context) {
			c.Header("Location", "https://upstream.invalid")
			c.JSON(400, gin.H{"error": gin.H{"code": 400, "status": "INVALID_ARGUMENT", "message": "antigravity auth missing project_id", "details": "hidden"}})
		})
		out := httptest.NewRecorder()
		engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1beta/models/x", nil))
		require.Equal(t, 502, out.Code)
		require.Empty(t, out.Header().Get("Location"))
		require.NotContains(t, out.Body.String(), "antigravity")
		require.Contains(t, out.Body.String(), "INTERNAL")
	})
	t.Run("unknown 400", func(t *testing.T) {
		engine := gin.New()
		engine.Use(PublicGatewayErrorMiddleware(false))
		engine.GET("/v1/chat/completions", func(c *gin.Context) {
			c.JSON(400, gin.H{"error": gin.H{"message": "max_tokens must be greater than thinking.budget_tokens; Vertex https://private.example"}})
		})
		out := httptest.NewRecorder()
		engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
		require.Equal(t, 400, out.Code)
		require.Contains(t, out.Body.String(), "max_tokens must be greater than thinking.budget_tokens")
		require.NotContains(t, out.Body.String(), "Vertex")
		require.NotContains(t, out.Body.String(), "private.example")
	})
	t.Run("split stream error", func(t *testing.T) {
		engine := gin.New()
		engine.Use(PublicGatewayErrorMiddleware(false))
		engine.GET("/v1/responses", func(c *gin.Context) {
			c.Header("Content-Type", "text/event-stream")
			_, _ = c.Writer.WriteString("data: {\"type\":\"response.output_text.delta\",\"delta\":\"hello\"}\n\n")
			c.Writer.Flush()
			_, _ = c.Writer.WriteString("event: error\r\ndata: {\"error\":{\"message\":\"antigravity ")
			c.Writer.Flush()
			_, _ = c.Writer.WriteString("auth missing project_id\"}}\r\n\r\n")
		})
		out := httptest.NewRecorder()
		engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/responses", nil))
		require.Equal(t, 200, out.Code)
		require.Contains(t, out.Body.String(), "hello")
		require.Contains(t, out.Body.String(), "service_unavailable")
		require.NotContains(t, out.Body.String(), "antigravity")
	})
}

func TestPublicGatewayPreservesLocalImageTaskMetadata(t *testing.T) {
	engine := gin.New()
	engine.Use(PublicGatewayErrorMiddleware(false))
	engine.GET("/v1/images/tasks/:task_id", func(c *gin.Context) {
		c.JSON(200, gin.H{"id": "task-1", "task_id": "task-1", "object": "image.generation.task", "status": "failed", "http_status": 400, "created_at": 123, "error": gin.H{"message": "antigravity https://private.invalid"}})
	})
	engine.GET("/v1/images/batches/:id", func(c *gin.Context) {
		c.JSON(200, gin.H{"id": "batch-1", "object": "image.batch", "status": "failed", "item_count": 3})
	})
	task := httptest.NewRecorder()
	engine.ServeHTTP(task, httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task-1", nil))
	require.JSONEq(t, `{"id":"task-1","task_id":"task-1","object":"image.generation.task","status":"failed","http_status":400,"created_at":123,"error":{"code":"invalid_request","message":"参数异常: error [upstream-url]"}}`, task.Body.String())
	batch := httptest.NewRecorder()
	engine.ServeHTTP(batch, httptest.NewRequest(http.MethodGet, "/v1/images/batches/batch-1", nil))
	require.JSONEq(t, `{"id":"batch-1","object":"image.batch","status":"failed","item_count":3}`, batch.Body.String())
}

func TestPublicGatewayEmbeddedHTTPErrorUsesSavedSettings(t *testing.T) {
	settings := service.DefaultPublicGatewayErrorSettings()
	settings.Rules = []service.PublicGatewayErrorRule{{ID: "tool", Name: "工具参数", Enabled: true, UpstreamStatuses: []int{400}, Pattern: "invalid tool", Status: 422, Code: "invalid_tool_request", Message: "工具参数有误"}}
	settings.BadRequestFallback = service.PublicGatewayError{Status: 409, Code: "custom_bad_request", Message: "请检查请求"}
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	for _, tc := range []struct {
		diagnostic, code, message string
		status                    int
	}{
		{"unknown failure at private.invalid", "custom_bad_request", "请检查请求", 409},
		{"invalid tool at private.invalid", "invalid_tool_request", "工具参数有误", 422},
	} {
		t.Run(tc.code, func(t *testing.T) {
			repo := &publicGatewaySettingsRepo{settings: string(raw)}
			svc := service.NewSettingService(repo, &config.Config{})
			engine := gin.New()
			engine.Use(PublicGatewayErrorMiddleware(false, svc))
			engine.GET("/v1/chat/completions", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"error": gin.H{"code": "400", "message": tc.diagnostic}})
			})
			out := httptest.NewRecorder()
			engine.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
			require.Equal(t, tc.status, out.Code)
			require.Contains(t, out.Body.String(), tc.code)
			require.Contains(t, out.Body.String(), tc.message)
			require.NotContains(t, out.Body.String(), "private.invalid")
			require.Equal(t, 1, repo.reads)
		})
	}
}
