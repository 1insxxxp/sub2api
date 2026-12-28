package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct{ service *service.InvoiceService }

func NewInvoiceHandler(invoiceService *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{service: invoiceService}
}

func (h *InvoiceHandler) requireSuperAdmin(c *gin.Context) bool {
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "User role not found")
		return false
	}
	if role != service.RoleAdmin {
		response.Forbidden(c, "Super administrator access required")
		return false
	}
	return true
}

func (h *InvoiceHandler) List(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	items, err := h.service.ListForAdmin(c.Request.Context(), strings.TrimSpace(c.Query("status")))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *InvoiceHandler) Review(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, ok := parseAdminInvoiceID(c)
	if !ok {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required,oneof=issued rejected"`
		Note   string `json:"note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid invoice review")
		return
	}
	item, err := h.service.Review(c.Request.Context(), id, subject.UserID, req.Status, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware.SetAuditAction(c, "admin.invoice.review."+req.Status)
	response.Success(c, item)
}

func parseAdminInvoiceID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid invoice application ID")
		return 0, false
	}
	return id, true
}
