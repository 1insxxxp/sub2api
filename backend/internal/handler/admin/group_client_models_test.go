package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type clientModelsAdminService struct {
	service.AdminService
	group *service.Group
	err   error
}

func TestGroupClientModelProbe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	group := &service.Group{ID: 9, Name: "Gemini", Platform: service.PlatformGemini, Status: service.StatusActive, Hydrated: true}
	for _, test := range []struct {
		name       string
		body       string
		group      *service.Group
		restricted bool
		err        error
		status     int
	}{
		{name: "source shown to full admin", body: `{"model":"public/model"}`, group: group, status: 200},
		{name: "missing model", body: `{}`, group: group, status: 400},
		{name: "extra fields rejected", body: `{"model":"public/model","account_id":5}`, group: group, status: 400},
		{name: "invalid model", body: `{"model":"hidden"}`, group: group, err: service.ErrModelProbeInvalid, status: 400},
		{name: "safe failed result", body: `{"model":"public/model"}`, group: group, err: errors.New("api_key=secret upstream.example"), status: 200},
		{name: "restricted key", body: `{"model":"public/model"}`, group: group, restricted: true, status: 403},
		{name: "inactive", body: `{"model":"public/model"}`, group: &service.Group{ID: 9, Status: "inactive"}, status: 409},
		{name: "missing group", body: `{"model":"public/model"}`, status: 404},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := &GroupHandler{adminService: &clientModelsAdminService{group: test.group}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/9/client-models/probe", strings.NewReader(test.body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: "9"}}
			if test.restricted {
				c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{}))
			}
			called := false
			h.ProbeClientModel(func(ctx context.Context, got *service.Group, model string) (service.ModelProbeExecution, error) {
				called = true
				require.Same(t, group, got)
				require.NotEmpty(t, model)
				_, ok := ctx.Deadline()
				require.True(t, ok)
				return service.ModelProbeExecution{Status: "success", Source: &service.ModelProbeSource{AccountID: 71, AccountName: "source account", GroupID: 9, GroupName: "Gemini", UpstreamModel: "native-model"}}, test.err
			})(c)
			require.Equal(t, test.status, rec.Code, rec.Body.String())
			if test.status == 200 {
				require.True(t, called)
				var payload struct {
					Data struct {
						Status string                    `json:"status"`
						Source *service.ModelProbeSource `json:"source"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
				if test.err == nil {
					require.Equal(t, "success", payload.Data.Status)
					require.NotNil(t, payload.Data.Source)
					require.Equal(t, int64(71), payload.Data.Source.AccountID)
				} else {
					require.Equal(t, "failed", payload.Data.Status)
					require.NotContains(t, rec.Body.String(), "secret")
					require.NotContains(t, rec.Body.String(), "upstream.example")
				}
			}
		})
	}
}

func (s *clientModelsAdminService) GetGroup(context.Context, int64) (*service.Group, error) {
	return s.group, s.err
}

func TestGroupClientModels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	group := service.Group{ID: 9, Name: "Gemini", Platform: service.PlatformGemini, Status: service.StatusActive, Hydrated: true}
	for _, test := range []struct {
		name       string
		id         string
		group      *service.Group
		err        error
		restricted bool
		status     int
	}{
		{name: "public list handler", id: "9", group: &group, status: http.StatusOK},
		{name: "invalid ID", id: "x", group: &group, status: http.StatusBadRequest},
		{name: "zero ID", id: "0", group: &group, status: http.StatusBadRequest},
		{name: "missing group", id: "9", status: http.StatusNotFound},
		{name: "lookup error", id: "9", err: service.ErrGroupNotFound, status: http.StatusNotFound},
		{name: "mismatched group", id: "8", group: &group, status: http.StatusNotFound},
		{name: "inactive", id: "9", group: &service.Group{ID: 9, Status: "inactive"}, status: http.StatusConflict},
		{name: "user-dependent catalog", id: "9", group: &service.Group{ID: 9, Status: service.StatusActive, IsCategoryDefault: true}, status: http.StatusUnprocessableEntity},
		{name: "untrusted context", id: "9", group: &service.Group{ID: 9, Status: service.StatusActive, Platform: service.PlatformGemini}, status: http.StatusServiceUnavailable},
		{name: "restricted admin key", id: "9", group: &group, restricted: true, status: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := &GroupHandler{adminService: &clientModelsAdminService{group: test.group, err: test.err}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/"+test.id+"/client-models", nil)
			c.Params = gin.Params{{Key: "id", Value: test.id}}
			if test.restricted {
				c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{}))
			}
			called := false
			h.ClientModels(func(c *gin.Context) {
				called = true
				key, ok := middleware.GetAPIKeyFromContext(c)
				require.True(t, ok)
				require.Same(t, test.group, key.Group)
				require.Equal(t, int64(9), *key.GroupID)
				require.Zero(t, key.ID)
				require.Zero(t, key.UserID)
				require.Empty(t, key.Key)
				c.JSON(http.StatusOK, gin.H{"object": "list", "data": []gin.H{{"id": "public/model"}}})
			})(c)
			require.Equal(t, test.status, rec.Code, rec.Body.String())
			require.Equal(t, test.status == http.StatusOK, called)
			if called {
				require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
				require.JSONEq(t, `{"object":"list","data":[{"id":"public/model"}]}`, rec.Body.String())
			}
		})
	}
}
