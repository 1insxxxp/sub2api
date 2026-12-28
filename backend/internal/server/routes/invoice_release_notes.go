package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterInvoiceAndReleaseNotesRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	settings *service.SettingService,
	limiter *middleware.PanelRateLimiter,
) {
	user := v1.Group("")
	user.Use(gin.HandlerFunc(jwtAuth))
	user.Use(middleware.BackendModeUserGuard(settings))
	user.Use(limiter.Global())
	if h != nil && h.Invoice != nil {
		invoices := user.Group("/invoices")
		invoices.GET("/orders", h.Invoice.ListEligibleOrders)
		invoices.GET("", h.Invoice.ListApplications)
		invoices.POST("", h.Invoice.CreateApplication)
	}
	if h != nil && h.ReleaseNotes != nil {
		user.GET("/release-notes", h.ReleaseNotes.ListPublished)
	}

	adminGroup := v1.Group("/admin")
	adminGroup.Use(gin.HandlerFunc(adminAuth))
	adminGroup.Use(limiter.Global())
	adminGroup.Use(gin.HandlerFunc(auditLog))
	adminGroup.Use(middleware.AdminComplianceGuard(settings))
	if h != nil && h.Admin != nil {
		if h.Admin.Invoice != nil {
			invoices := adminGroup.Group("/invoices")
			invoices.GET("", h.Admin.Invoice.List)
			invoices.POST("/:id/review", h.Admin.Invoice.Review)
		}
		if h.Admin.ReleaseNotes != nil {
			releaseNotes := adminGroup.Group("/release-notes")
			releaseNotes.GET("", h.Admin.ReleaseNotes.List)
			releaseNotes.PUT("/:id", h.Admin.ReleaseNotes.UpdateDraft)
			releaseNotes.POST("/:id/publish", h.Admin.ReleaseNotes.Publish)
		}
	}
}
