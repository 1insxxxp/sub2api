package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterOnsiteSupportRoutes(v1 *gin.RouterGroup, h *handler.Handlers, jwtAuth middleware.JWTAuthMiddleware,
	audit middleware.AuditLogMiddleware, settings *service.SettingService, limiter *middleware.PanelRateLimiter) {
	if h == nil || h.OnsiteSupport == nil {
		return
	}
	support := v1.Group("/support")
	support.Use(gin.HandlerFunc(jwtAuth), limiter.Global())
	support.GET("", h.OnsiteSupport.Status)
	support.POST("/claim", h.OnsiteSupport.Claim)
	support.POST("/chat", h.OnsiteSupport.Chat)
	trials := v1.Group("/admin/trials")
	trials.Use(gin.HandlerFunc(jwtAuth), limiter.Global(), gin.HandlerFunc(audit), middleware.AdminComplianceGuard(settings))
	trials.GET("", h.OnsiteSupport.List)
	trials.GET("/config", h.OnsiteSupport.Config)
	trials.PUT("/config", h.OnsiteSupport.UpdateConfig)
	trials.GET("/review-policy", h.OnsiteSupport.TrialPolicy)
	trials.PUT("/review-policy", h.OnsiteSupport.SaveTrialPolicy)
	trials.GET("/review-policy/preview", h.OnsiteSupport.PreviewTrialPolicy)
	trials.POST("/review-policy/apply", h.OnsiteSupport.ApplyTrialPolicy)
	trials.GET("/:id", h.OnsiteSupport.Detail)
	trials.POST("/:id/review", h.OnsiteSupport.Review)
}
