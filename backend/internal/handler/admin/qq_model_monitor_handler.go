package admin

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const qqModelMonitorRequestMaxBytes = 64 * 1024

type QQModelMonitorHandler struct {
	service *service.QQModelMonitorService
	secret  string
}

func NewQQModelMonitorHandler(settings *service.SettingService, cfg *config.Config) *QQModelMonitorHandler {
	secret := ""
	if cfg != nil {
		secret = strings.TrimSpace(cfg.QQModelMonitor.SharedSecret)
	}
	return &QQModelMonitorHandler{service: service.NewQQModelMonitorService(settings), secret: secret}
}

func (h *QQModelMonitorHandler) admin(c *gin.Context) bool {
	c.Header("Cache-Control", "private, no-store")
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return false
	}
	if role != service.RoleAdmin {
		response.Forbidden(c, "admin access required")
		return false
	}
	if h == nil || h.service == nil {
		response.Error(c, http.StatusServiceUnavailable, "QQ model monitor unavailable")
		return false
	}
	return true
}

func (h *QQModelMonitorHandler) bot(c *gin.Context) bool {
	c.Header("Cache-Control", "no-store")
	provided := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
	if h == nil || len(h.secret) < 32 || provided == "" || !constantTimeSecretEqual(h.secret, provided) {
		response.Unauthorized(c, "unauthorized")
		return false
	}
	if h.service == nil {
		response.Error(c, http.StatusServiceUnavailable, "QQ model monitor unavailable")
		return false
	}
	return true
}

func constantTimeSecretEqual(expected, provided string) bool {
	a, b := sha256.Sum256([]byte(expected)), sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func (h *QQModelMonitorHandler) Config(c *gin.Context) {
	if !h.admin(c) {
		return
	}
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to load QQ monitor config")
		return
	}
	response.Success(c, cfg)
}

func decodeQQMonitorBody(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, qqModelMonitorRequestMaxBytes)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil {
		response.BadRequest(c, "invalid QQ monitor request")
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		response.BadRequest(c, "invalid QQ monitor request")
		return false
	}
	return true
}

func (h *QQModelMonitorHandler) SaveConfig(c *gin.Context) {
	if !h.admin(c) {
		return
	}
	var req struct {
		Groups []service.QQModelMonitorGroup `json:"groups"`
	}
	if !decodeQQMonitorBody(c, &req) {
		return
	}
	cfg, err := h.service.SaveConfig(c.Request.Context(), req.Groups)
	if err != nil {
		response.BadRequest(c, "invalid QQ monitor config")
		return
	}
	middleware.SetAuditAction(c, "admin.qq_model_monitor.config.update")
	response.Success(c, cfg)
}

func (h *QQModelMonitorHandler) Status(c *gin.Context) {
	if !h.admin(c) {
		return
	}
	status, err := h.service.GetStatus(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to load QQ monitor status")
		return
	}
	response.Success(c, status)
}

func (h *QQModelMonitorHandler) BotConfig(c *gin.Context) {
	if !h.bot(c) {
		return
	}
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to load QQ monitor config")
		return
	}
	response.Success(c, cfg)
}

func (h *QQModelMonitorHandler) BotStatus(c *gin.Context) {
	if !h.bot(c) {
		return
	}
	var status service.QQModelMonitorStatus
	if !decodeQQMonitorBody(c, &status) {
		return
	}
	if err := h.service.SaveStatus(c.Request.Context(), status); err != nil {
		response.BadRequest(c, "invalid QQ monitor status")
		return
	}
	response.Success(c, gin.H{"saved": true})
}
