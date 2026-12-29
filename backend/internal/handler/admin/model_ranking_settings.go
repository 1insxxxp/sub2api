package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type modelRankingSettingsResponse struct {
	GeminiGroupIDs []int64            `json:"gemini_group_ids"`
	ClaudeGroupIDs []int64            `json:"claude_group_ids"`
	ModelWeights   map[string]float64 `json:"model_weights"`
}

type updateModelRankingSettingsRequest struct {
	GeminiGroupIDs []int64            `json:"gemini_group_ids"`
	ClaudeGroupIDs []int64            `json:"claude_group_ids"`
	ModelWeights   map[string]float64 `json:"model_weights"`
}

func requireSuperAdmin(c *gin.Context) bool {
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

// GetModelRankingSettings returns the ranking-only configuration used by the
// model ranking page. It is intentionally restricted to the super admin.
func (h *SettingHandler) GetModelRankingSettings(c *gin.Context) {
	if !requireSuperAdmin(c) {
		return
	}
	if h == nil || h.settingService == nil {
		response.InternalError(c, "Setting service is not configured")
		return
	}
	settings := h.settingService.GetModelRankingSettings(c.Request.Context())
	response.Success(c, modelRankingSettingsResponse{
		GeminiGroupIDs: append([]int64(nil), settings.GeminiGroupIDs...),
		ClaudeGroupIDs: append([]int64(nil), settings.ClaudeGroupIDs...),
		ModelWeights:   settings.ModelWeights,
	})
}

// UpdateModelRankingSettings updates the ranking scope and per-model weights.
func (h *SettingHandler) UpdateModelRankingSettings(c *gin.Context) {
	if !requireSuperAdmin(c) {
		return
	}
	if h == nil || h.settingService == nil {
		response.InternalError(c, "Setting service is not configured")
		return
	}
	var req updateModelRankingSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := h.settingService.UpdateModelRankingSettings(c.Request.Context(), req.GeminiGroupIDs, req.ClaudeGroupIDs, req.ModelWeights); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	settings := h.settingService.GetModelRankingSettings(c.Request.Context())
	response.Success(c, modelRankingSettingsResponse{
		GeminiGroupIDs: append([]int64(nil), settings.GeminiGroupIDs...),
		ClaudeGroupIDs: append([]int64(nil), settings.ClaudeGroupIDs...),
		ModelWeights:   settings.ModelWeights,
	})
}
