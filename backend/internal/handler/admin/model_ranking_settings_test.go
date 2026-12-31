//go:build unit

package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func rankingSettingsRouter(repo service.SettingRepository) *gin.Engine {
	h := &SettingHandler{settingService: service.NewSettingService(repo, nil)}
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin) })
	r.GET("/settings", h.GetModelRankingSettings)
	r.PUT("/settings", h.UpdateModelRankingSettings)
	return r
}

func TestModelRankingSettingsEmptyFamiliesAreArrays(t *testing.T) {
	r := rankingSettingsRouter(newTestSettingRepo())
	for _, tc := range []struct{ method, body, want string }{
		{http.MethodGet, "", `{"gemini_group_ids":[],"claude_group_ids":[],"model_weights":{}}`},
		{http.MethodPut, `{"gemini_group_ids":[19],"claude_group_ids":[],"model_weights":{"gemini-test":2}}`, `{"gemini_group_ids":[19],"claude_group_ids":[],"model_weights":{"gemini-test":2}}`},
		{http.MethodGet, "", `{"gemini_group_ids":[19],"claude_group_ids":[],"model_weights":{"gemini-test":2}}`},
		{http.MethodPut, `{"gemini_group_ids":[],"claude_group_ids":[22]}`, `{"gemini_group_ids":[],"claude_group_ids":[22],"model_weights":{}}`},
	} {
		t.Run(tc.method, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, "/settings", strings.NewReader(tc.body)))
			require.Equal(t, http.StatusOK, w.Code)
			require.JSONEq(t, `{"code":0,"message":"success","data":`+tc.want+`}`, w.Body.String())
		})
	}
}

type unavailableRankingSettings struct{ *testSettingRepo }

func (unavailableRankingSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return nil, errors.New("settings unavailable")
}

func TestModelRankingSettingsReadFailureIsNotEmptyConfiguration(t *testing.T) {
	r := rankingSettingsRouter(unavailableRankingSettings{newTestSettingRepo()})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/settings", nil))
	require.Equal(t, http.StatusInternalServerError, w.Code)
}
