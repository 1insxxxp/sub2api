package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type qqMonitorHandlerRepo struct{ *testSettingRepo }

func (r *qqMonitorHandlerRepo) WithQQModelMonitorConfigTx(_ context.Context, fn func(service.SettingRepository) error) error {
	return fn(r)
}

func TestQQModelMonitorEnrollmentAndCatalogAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("b", 32)
	repo := &qqMonitorHandlerRepo{newTestSettingRepo()}
	h := &QQModelMonitorHandler{secret: secret, service: service.NewQQModelMonitorService(service.NewSettingService(repo, nil))}
	call := func(handler gin.HandlerFunc, role, token, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		c.Request.Header.Set("Authorization", token)
		if role != "" {
			c.Set(string(middleware.ContextKeyUserRole), role)
		}
		handler(c)
		return rec
	}
	reg := `{"group_id":"openID","origin":"qq_official:GroupMessage:openID","group_name":"测试"}`
	for _, handler := range []gin.HandlerFunc{h.BotRegister, h.BotModels} {
		require.Equal(t, http.StatusUnauthorized, call(handler, service.RoleAdmin, secret, reg).Code)
	}
	rec := call(h.BotRegister, "", "Bearer "+secret, reg)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"enabled":false,"models":[]`)
	require.Contains(t, call(h.Config, service.RoleAdmin, "", "").Body.String(), "openID")
	rec = call(h.SaveConfig, service.RoleAdmin, "", `{"groups":[]}`)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, http.StatusOK, call(h.BotModels, "", "Bearer "+secret, `{"models":["逆ais/one"]}`).Code)
	require.Equal(t, http.StatusForbidden, call(h.SyncedModels, service.RoleSubAdmin, "", "").Code)
	rec = call(h.SyncedModels, service.RoleAdmin, "", "")
	require.JSONEq(t, `{"code":0,"message":"success","data":{"models":["逆ais/one"]}}`, rec.Body.String())
}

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
