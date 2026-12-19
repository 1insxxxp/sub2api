package admin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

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
		if _, ok := h.clientModelsGroup(c); !ok {
			return
		}
		if list == nil {
			response.Error(c, http.StatusServiceUnavailable, "Group model catalog is unavailable")
			return
		}
		list(c)
	}
}

func (h *GroupHandler) clientModelsGroup(c *gin.Context) (*service.Group, bool) {
	if adminaccess.RestrictedFromContext(c.Request.Context()) != nil {
		response.Forbidden(c, "Full administrator access is required")
		return nil, false
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid group ID")
		return nil, false
	}
	group, err := h.adminService.GetGroup(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return nil, false
	}
	if group == nil || group.ID != id {
		response.NotFound(c, "Group not found")
		return nil, false
	}
	if group.Status != service.StatusActive {
		response.Error(c, http.StatusConflict, "分组已停用，用户当前无法拉取模型列表")
		return nil, false
	}
	if group.IsCategoryDefault {
		response.Error(c, http.StatusUnprocessableEntity, "默认分组的模型列表取决于用户权限，请使用对应用户的 API 密钥拉取")
		return nil, false
	}
	key := &service.APIKey{GroupID: &group.ID, Group: group}
	if !middleware.SetAPIKeyAndGroupContext(c, key) {
		response.Error(c, http.StatusServiceUnavailable, "Group model catalog is unavailable")
		return nil, false
	}
	c.Header("Cache-Control", "no-store")
	return group, true
}

// ProbeClientModel is only registered behind full account-management access.
// Customer admission, wallet reservation and usage billing are never invoked.
func (h *GroupHandler) ProbeClientModel(execute func(context.Context, *service.Group, string) (service.ModelProbeExecution, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		group, ok := h.clientModelsGroup(c)
		if !ok {
			return
		}
		var req struct {
			Model string `json:"model"`
		}
		if !supportDecode(c, &req) {
			return
		}
		if req.Model == "" {
			probeError(c, service.ErrModelProbeInvalid)
			return
		}
		if execute == nil {
			response.Error(c, http.StatusServiceUnavailable, "Model probe is unavailable")
			return
		}
		middleware.SetAuditAction(c, "admin.group.client_model_probe")
		ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
		defer cancel()
		started := time.Now()
		execution, err := execute(ctx, group, req.Model)
		if errors.Is(err, service.ErrModelProbeInvalid) {
			probeError(c, err)
			return
		}
		result := service.ModelProbeResult{GroupID: group.ID, Model: req.Model, StartedAt: started,
			DurationMs: time.Since(started).Milliseconds(), Status: "failed", ErrorCode: "probe_failed"}
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), execution.Status == "timeout":
			result.Status, result.ErrorCode = "timeout", "probe_timeout"
		case ctx.Err() != nil, execution.Status == "cancelled":
			result.Status, result.ErrorCode = "cancelled", "probe_cancelled"
		case errors.Is(err, service.ErrModelProbeUnsupported), execution.Status == "unsupported":
			result.Status, result.ErrorCode = "unsupported", "probe_unsupported"
		case err == nil && execution.Status == "success":
			result.Status, result.ErrorCode = "success", ""
		}
		response.Success(c, struct {
			service.ModelProbeResult
			Source *service.ModelProbeSource `json:"source,omitempty"`
		}{result, execution.Source})
	}
}
