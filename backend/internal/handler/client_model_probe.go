package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"unicode"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// ExecuteClientModelProbe validates against the exact client-facing catalog,
// including prefixes, long-context aliases and system custom source groups.
func (h *GatewayHandler) ExecuteClientModelProbe(ctx context.Context, group *service.Group, model string) (service.ModelProbeExecution, error) {
	if h == nil || h.gatewayService == nil || group == nil {
		return service.ModelProbeExecution{}, service.ErrUserSupportUnavailable
	}
	if model == "" || len(model) > 256 || model != strings.TrimSpace(model) || strings.IndexFunc(model, unicode.IsControl) >= 0 {
		return service.ModelProbeExecution{}, service.ErrModelProbeInvalid
	}
	w := newModelProbeResponseWriter()
	w.limit = 4 << 20
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil).WithContext(ctx)
	if !middleware.SetAPIKeyAndGroupContext(c, &service.APIKey{GroupID: &group.ID, Group: group}) {
		return service.ModelProbeExecution{}, service.ErrModelProbeInvalid
	}
	h.Models(c)
	if c.Writer.Status() >= 400 || w.overflow {
		return service.ModelProbeExecution{}, service.ErrUserSupportUnavailable
	}
	var catalog struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(w.body, &catalog) != nil {
		return service.ModelProbeExecution{}, service.ErrUserSupportUnavailable
	}
	for _, item := range catalog.Data {
		if item.ID == model {
			return h.ExecuteForProbe(ctx, group, model)
		}
	}
	return service.ModelProbeExecution{}, service.ErrModelProbeInvalid
}
