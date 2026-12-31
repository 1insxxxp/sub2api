package handler

import (
	"errors"
	"net/http"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/gemini"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// CategoryDefaultRuntimeError records pre-routing failures and returns only public diagnostics.
func CategoryDefaultRuntimeError(c *gin.Context, model string, err error) (status int, code, message string) {
	c.Set(opsModelKey, strings.TrimSpace(model))
	switch {
	case errors.Is(err, service.ErrCategoryDefaultModelConflict):
		message = "模型调用名重名冲突，请联系管理员调整关联来源"
	case errors.Is(err, service.ErrCategoryDefaultPendingSync):
		message = "此模型的路由配置尚未在当前实例生效，请稍后重试或联系管理员"
	case errors.Is(err, service.ErrCategoryDefaultNoCapacity):
		markOpsRoutingCapacityLimited(c)
		message = service.ErrCategoryDefaultNoCapacity.Message
	case errors.Is(err, service.ErrCategoryDefaultSourceUnavailable):
		message = "来源分组暂不可用，请稍后重试或联系管理员"
	case errors.Is(err, service.ErrCategoryDefaultNotFound):
		message = "默认分组已关闭或不存在，请使用具体分组调用"
	case errors.Is(err, service.ErrCategoryDefaultModelNotAllowed), errors.Is(err, service.ErrGroupNotAllowed):
		message = "当前密钥无法使用该模型，请核对完整模型名和分组权限"
	default:
		return http.StatusServiceUnavailable, "CATEGORY_DEFAULT_UNAVAILABLE", "默认分组查询失败，请稍后重试"
	}
	return infraerrors.Code(err), infraerrors.Reason(err), message
}

// CategoryDefaultCodexModels is a local manifest: it must not request a source
// account's upstream catalogue or accidentally add unpublished model names.
func (h *GatewayHandler) CategoryDefaultCodexModels(c *gin.Context) {
	key, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.Group == nil || !key.Group.IsCategoryDefault || h.apiKeyService == nil {
		h.errorResponse(c, http.StatusServiceUnavailable, "service_unavailable_error", "默认分组暂不可用")
		return
	}
	models, err := h.apiKeyService.ListCategoryDefaultGroupModels(c.Request.Context(), key, "")
	if err != nil {
		h.errorResponse(c, http.StatusServiceUnavailable, "service_unavailable_error", "默认分组暂不可用")
		return
	}
	manifest, err := service.BuildCodexModelsManifest(models)
	if err != nil {
		h.errorResponse(c, http.StatusServiceUnavailable, "service_unavailable_error", "默认分组暂不可用")
		return
	}
	c.Data(http.StatusOK, "application/json", manifest)
}

func (h *GatewayHandler) categoryDefaultModels(c *gin.Context, key *service.APIKey, google bool) {
	if h.apiKeyService == nil {
		h.categoryDefaultModelsError(c, google)
		return
	}
	platform := ""
	if google {
		platform = service.PlatformGemini
	}
	models, err := h.apiKeyService.ListCategoryDefaultGroupModels(c.Request.Context(), key, platform)
	if err != nil {
		h.categoryDefaultModelsError(c, google)
		return
	}
	if google {
		requested := strings.TrimPrefix(strings.TrimSpace(c.Param("model")), "models/")
		if requested != "" {
			for _, model := range models {
				if strings.EqualFold(model, requested) {
					c.JSON(http.StatusOK, gemini.FallbackModel(model))
					return
				}
			}
			googleError(c, http.StatusNotFound, "Model is not available for this default group")
			return
		}
		c.JSON(http.StatusOK, customGroupGeminiModels(models))
		return
	}
	writeOpenAIModelsList(c, models)
}

func (h *GatewayHandler) categoryDefaultModelsError(c *gin.Context, google bool) {
	if google {
		googleError(c, http.StatusServiceUnavailable, "默认分组暂不可用")
		return
	}
	h.errorResponse(c, http.StatusServiceUnavailable, "service_unavailable_error", "默认分组暂不可用")
}
