package routes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSubAdminCommissionRoutesHideLogsAndProtectExclusions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := &handler.Handlers{Admin: &handler.AdminHandlers{SubAdminCommission: &adminhandler.SubAdminCommissionHandler{}}}
	adminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) })
	workbenchAuth := middleware.AdminWorkbenchAuthMiddleware(func(c *gin.Context) { c.Next() })
	audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
	RegisterAdminRoutes(router.Group("/api/v1"), h, adminAuth, workbenchAuth, audit, stepUp, nil, &middleware.PanelRateLimiter{})
	for _, list := range []string{"exclusions", "inclusions"} {
		for _, route := range []struct{ method, suffix string }{
			{http.MethodGet, ""}, {http.MethodGet, "/status?user_ids=7"},
			{http.MethodPost, ""}, {http.MethodDelete, "/7"},
		} {
			rec := httptest.NewRecorder()
			path := "/api/v1/admin/sub-admin-commissions/" + list + route.suffix
			router.ServeHTTP(rec, httptest.NewRequest(route.method, path, nil))
			require.Equal(t, http.StatusForbidden, rec.Code, "%s %s", route.method, path)
		}
	}
	for _, path := range []string{
		"/api/v1/admin/workbench/commission/exclusions",
		"/api/v1/admin/workbench/commission/inclusions",
		"/api/v1/admin/workbench/commission/days/2026-10-18/groups/1/logs",
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusNotFound, rec.Code, path)
	}
}

func TestSubAdminCommissionMonthlyReportRouteUsesWorkbenchAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, allowed := range []bool{false, true} {
		t.Run(fmt.Sprintf("workbench_allowed_%t", allowed), func(t *testing.T) {
			router := gin.New()
			h := &handler.Handlers{Admin: &handler.AdminHandlers{SubAdminCommission: &adminhandler.SubAdminCommissionHandler{}}}
			adminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) })
			workbenchAuth := middleware.AdminWorkbenchAuthMiddleware(func(c *gin.Context) {
				if !allowed {
					c.AbortWithStatus(http.StatusUnauthorized)
					return
				}
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
				c.Set(string(middleware.ContextKeyUserRole), "sub_admin")
				c.Next()
			})
			audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
			stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
			RegisterAdminRoutes(router.Group("/api/v1"), h, adminAuth, workbenchAuth, audit, stepUp, nil, &middleware.PanelRateLimiter{})
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/workbench/commission/monthly-report?month=2026-10", nil))
			if allowed {
				require.Equal(t, http.StatusServiceUnavailable, rec.Code)
			} else {
				require.Equal(t, http.StatusUnauthorized, rec.Code)
			}
		})
	}
}
