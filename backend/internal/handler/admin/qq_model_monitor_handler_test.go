package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestQQModelMonitorAdminRequiresPrimaryAdminRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &QQModelMonitorHandler{}
	for _, tc := range []struct {
		name string
		role string
		want int
	}{
		{name: "missing role", want: http.StatusUnauthorized},
		{name: "subadmin", role: service.RoleSubAdmin, want: http.StatusForbidden},
		{name: "admin reaches service", role: service.RoleAdmin, want: http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.role != "" {
				c.Set(string(middleware.ContextKeyUserRole), tc.role)
			}
			h.Config(c)
			require.Equal(t, tc.want, rec.Code)
		})
	}
}

func TestQQModelMonitorBotRequiresBearerSecret(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &QQModelMonitorHandler{secret: strings.Repeat("s", 32)}
	for _, tc := range []struct {
		name string
		auth string
		want int
	}{
		{name: "missing", want: http.StatusUnauthorized},
		{name: "wrong", auth: "Bearer " + strings.Repeat("x", 32), want: http.StatusUnauthorized},
		{name: "correct", auth: "Bearer " + strings.Repeat("s", 32), want: http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.auth != "" {
				c.Request.Header.Set("Authorization", tc.auth)
			}
			h.BotConfig(c)
			require.Equal(t, tc.want, rec.Code)
			require.NotContains(t, rec.Body.String(), strings.Repeat("s", 32))
		})
	}
}

func TestDecodeQQMonitorBodyRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{`{"groups":[],"unexpected":true}`, `{"groups":[]} {}`} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
		var request struct {
			Groups []any `json:"groups"`
		}
		require.False(t, decodeQQMonitorBody(c, &request))
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}
}
