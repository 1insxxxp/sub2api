package admin

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// ClientModels runs the public model-list handler with a read-only group context.
// No customer key is created and no generation or billing endpoint is invoked.
func (h *GroupHandler) ClientModels(list gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if adminaccess.RestrictedFromContext(c.Request.Context()) != nil {
			response.Forbidden(c, "Full administrator access is required")
			return
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid group ID")
			return
		}
		group, err := h.adminService.GetGroup(c.Request.Context(), id)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if group == nil || group.ID != id {
			response.NotFound(c, "Group not found")
			return
		}
		if group.Status != service.StatusActive {
			response.Error(c, http.StatusConflict, "分组已停用，用户当前无法拉取模型列表")
			return
		}
		if group.IsCategoryDefault {
			response.Error(c, http.StatusUnprocessableEntity, "默认分组的模型列表取决于用户权限，请使用对应用户的 API 密钥拉取")
			return
		}
		key := &service.APIKey{GroupID: &group.ID, Group: group}
		if !middleware.SetAPIKeyAndGroupContext(c, key) || list == nil {
			response.Error(c, http.StatusServiceUnavailable, "Group model catalog is unavailable")
			return
		}
		c.Header("Cache-Control", "no-store")
		list(c)
	}
}
