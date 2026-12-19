package admin

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHandler) PreviewModelPricing(c *gin.Context) {
	if !h.requireFullAdmin(c) {
		return
	}
	var draft service.AccountModelPricingDraft
	if err := c.ShouldBindJSON(&draft); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid account pricing draft")
		return
	}
	svc, ok := h.adminService.(service.AccountModelPricingAdminService)
	if !ok {
		response.Error(c, http.StatusServiceUnavailable, "Account pricing is unavailable")
		return
	}
	preview, err := svc.PreviewAccountModelPricing(c.Request.Context(), draft)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preview)
}
