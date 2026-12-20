//go:build unit

package routes

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUserQuotaBatchRouteReachesValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	registerUserManagementRoutes(router.Group("/api/v1/admin"), &handler.Handlers{
		Admin: &handler.AdminHandlers{User: &adminhandler.UserHandler{}, UserAttribute: &adminhandler.UserAttributeHandler{}},
	})
	request := httptest.NewRequest("POST", "/api/v1/admin/users/platform-quotas/batch", strings.NewReader(`{"user_ids":[]}`))
	request.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, request)
	require.Equal(t, 400, w.Code, "the route must reach the batch handler without colliding with :id")
}
