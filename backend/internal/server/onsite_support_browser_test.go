//go:build unit

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOnsiteSupportSharesCheckinBrowserSigner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	cfg.JWT.Secret = "shared-browser-test-secret"
	expected, _ := gin.CreateTestContext(httptest.NewRecorder())
	handler.BrowserCookieSigner(cfg.JWT.Secret)(expected)
	const signerContext = "sub2api.browserCookieKey"
	want := expected.MustGet(signerContext)

	jwt := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		key, ok := c.Get(signerContext)
		require.True(t, ok, "browser signer missing on %s", c.FullPath())
		require.Equal(t, want, key, "browser signer differs on %s", c.FullPath())
		c.AbortWithStatus(http.StatusNoContent)
	})
	noop := func(c *gin.Context) { c.Next() }
	router := gin.New()
	h := &handler.Handlers{
		Admin:         &handler.AdminHandlers{},
		MCPOAuth:      &handler.MCPOAuthHandler{},
		OnsiteSupport: handler.NewOnsiteSupportHandler(nil),
	}
	registerRoutes(router, h, jwt, middleware.OptionalJWTAuthMiddleware(noop),
		middleware.AdminAuthMiddleware(noop), middleware.AdminWorkbenchAuthMiddleware(noop),
		middleware.APIKeyAuthMiddleware(noop), middleware.AuditLogMiddleware(noop),
		middleware.StepUpAuthMiddleware(noop), nil, nil, nil, nil, nil, cfg, nil)

	for _, request := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/user/checkin/status"},
		{http.MethodPost, "/api/v1/user/checkin"},
		{http.MethodGet, "/api/v1/support"},
		{http.MethodPost, "/api/v1/support/claim"},
		{http.MethodPost, "/api/v1/support/chat"},
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(request.method, request.path, nil))
		require.Equal(t, http.StatusNoContent, recorder.Code, request.path)
	}
}
