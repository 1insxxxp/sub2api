package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func callQQModelCatalog(t *testing.T, h *QQModelMonitorHandler, role, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/qq-model-monitor/models", strings.NewReader(body))
	if role != "" {
		c.Set(string(middleware.ContextKeyUserRole), role)
	}
	h.Models(c)
	return rec
}

func TestQQModelMonitorModelsMapsAndDeduplicatesUpstreamIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const apiKey = "sk-secret-that-must-not-be-returned"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/models", r.URL.Path)
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "Bearer "+apiKey, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"models":[{"id":"ais/gemini-4-argon"},{"id":"dev/gemini-4-argon"},{"id":"ais/gemini-4-argon"},{"object":"model"}]}`))
	}))
	defer upstream.Close()

	h := &QQModelMonitorHandler{service: service.NewQQModelMonitorService(nil), modelCatalogURL: upstream.URL + "/v1/models", modelCatalogClient: upstream.Client()}
	rec := callQQModelCatalog(t, h, service.RoleAdmin, `{"api_key":"`+apiKey+`"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	payload, err := json.Marshal(got.Data)
	require.NoError(t, err)
	require.JSONEq(t, `{"models":["ais/gemini-4-argon","dev/gemini-4-argon"]}`, string(payload))
	require.NotContains(t, rec.Body.String(), apiKey)
}

func TestQQModelMonitorModelsRejectsMissingKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true }))
	defer upstream.Close()
	h := &QQModelMonitorHandler{service: service.NewQQModelMonitorService(nil), modelCatalogURL: upstream.URL, modelCatalogClient: upstream.Client()}
	rec := callQQModelCatalog(t, h, service.RoleAdmin, `{}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.False(t, called)
}

func TestQQModelMonitorModelsHidesUpstreamErrorsAndRejectsNonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const apiKey = "sk-do-not-reflect-this-key"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "upstream leaked "+apiKey, http.StatusBadGateway)
	}))
	defer upstream.Close()
	h := &QQModelMonitorHandler{service: service.NewQQModelMonitorService(nil), modelCatalogURL: upstream.URL, modelCatalogClient: upstream.Client()}
	denied := callQQModelCatalog(t, h, service.RoleSubAdmin, `{"api_key":"`+apiKey+`"}`)
	require.Equal(t, http.StatusForbidden, denied.Code)
	failed := callQQModelCatalog(t, h, service.RoleAdmin, `{"api_key":"`+apiKey+`"}`)
	require.Equal(t, http.StatusBadGateway, failed.Code)
	require.NotContains(t, failed.Body.String(), apiKey)
	require.NotContains(t, failed.Body.String(), "upstream leaked")
}

func TestQQModelMonitorModelsParsesStandardOpenAIDataShape(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"ais/gemini-4-argon"},{"id":"dev/gemini-4-argon"}]}`))
	}))
	defer upstream.Close()

	h := &QQModelMonitorHandler{service: service.NewQQModelMonitorService(nil), modelCatalogURL: upstream.URL, modelCatalogClient: upstream.Client()}
	rec := callQQModelCatalog(t, h, service.RoleAdmin, `{"api_key":"test-key"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	payload, err := json.Marshal(got.Data)
	require.NoError(t, err)
	require.JSONEq(t, `{"models":["ais/gemini-4-argon","dev/gemini-4-argon"]}`, string(payload))
}
