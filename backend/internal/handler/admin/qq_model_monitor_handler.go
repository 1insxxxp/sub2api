package admin

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	qqModelMonitorRequestMaxBytes  = 64 * 1024
	qqModelCatalogMaxResponseBytes = 2 * 1024 * 1024
	qqModelCatalogURL              = "https://api.passionapi.com/v1/models"
)

type QQModelMonitorHandler struct {
	service            *service.QQModelMonitorService
	secret             string
	modelCatalogURL    string
	modelCatalogClient *http.Client
}

func NewQQModelMonitorHandler(settings *service.SettingService, cfg *config.Config) *QQModelMonitorHandler {
	secret := ""
	if cfg != nil {
		secret = strings.TrimSpace(cfg.QQModelMonitor.SharedSecret)
	}
	return &QQModelMonitorHandler{service: service.NewQQModelMonitorService(settings), secret: secret, modelCatalogURL: qqModelCatalogURL, modelCatalogClient: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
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
	provided, bearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	if h == nil || !bearer || len(h.secret) < 32 || provided == "" || !constantTimeSecretEqual(h.secret, provided) {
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
	return decodeQQMonitorLimitedBody(c, dst, qqModelMonitorRequestMaxBytes)
}

func decodeQQMonitorLimitedBody(c *gin.Context, dst any, limit int64) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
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
		Version string                        `json:"version"`
		Groups  []service.QQModelMonitorGroup `json:"groups"`
	}
	if !decodeQQMonitorBody(c, &req) {
		return
	}
	if req.Groups == nil {
		response.BadRequest(c, "invalid QQ monitor config")
		return
	}
	cfg, err := h.service.SaveConfig(c.Request.Context(), req.Version, req.Groups)
	if err != nil {
		qqMonitorWriteError(c, err)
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

func qqMonitorWriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrQQModelMonitorConflict):
		response.Error(c, http.StatusConflict, "QQ monitor configuration has changed")
	case errors.Is(err, service.ErrQQModelMonitorInvalid):
		response.BadRequest(c, "invalid QQ monitor request")
	default:
		response.InternalError(c, "failed to update QQ monitor")
	}
}

func (h *QQModelMonitorHandler) BotRegister(c *gin.Context) {
	if !h.bot(c) {
		return
	}
	var req service.QQModelMonitorRegistration
	if !decodeQQMonitorBody(c, &req) {
		return
	}
	group, err := h.service.RegisterGroup(c.Request.Context(), req)
	if err != nil {
		qqMonitorWriteError(c, err)
		return
	}
	response.Success(c, group)
}

func (h *QQModelMonitorHandler) BotModels(c *gin.Context) {
	if !h.bot(c) {
		return
	}
	var req struct {
		Models []string `json:"models"`
	}
	if !decodeQQMonitorLimitedBody(c, &req, qqModelCatalogMaxResponseBytes) {
		return
	}
	if err := h.service.SaveModels(c.Request.Context(), req.Models); err != nil {
		qqMonitorWriteError(c, err)
		return
	}
	response.Success(c, gin.H{"saved": true})
}

func (h *QQModelMonitorHandler) SyncedModels(c *gin.Context) {
	if !h.admin(c) {
		return
	}
	models, err := h.service.GetModels(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to load QQ monitor models")
		return
	}
	response.Success(c, gin.H{"models": models})
}

// Models fetches model IDs from the fixed PassionAPI catalog using a caller-provided key.
// The key is only used to authorize this request and is never stored or returned.
func (h *QQModelMonitorHandler) Models(c *gin.Context) {
	if !h.admin(c) {
		return
	}
	var req struct {
		APIKey string `json:"api_key"`
	}
	if !decodeQQMonitorBody(c, &req) {
		return
	}
	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" || len(apiKey) > 512 {
		response.BadRequest(c, "valid api_key is required")
		return
	}
	client := h.modelCatalogClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	}
	endpoint := h.modelCatalogURL
	if endpoint == "" {
		endpoint = qqModelCatalogURL
	}
	upstreamReq, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	upstreamReq.Header.Set("Authorization", "Bearer "+apiKey)
	upstreamReq.Header.Set("Accept", "application/json")
	upstreamResp, err := client.Do(upstreamReq)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	defer func() { _ = upstreamResp.Body.Close() }()
	if upstreamResp.StatusCode < http.StatusOK || upstreamResp.StatusCode >= http.StatusMultipleChoices {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	body, err := io.ReadAll(io.LimitReader(upstreamResp.Body, qqModelCatalogMaxResponseBytes+1))
	if err != nil || len(body) > qqModelCatalogMaxResponseBytes {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	// OpenAI-compatible /v1/models APIs commonly return {data:[...]}; also
	// accept {models:[...]} for gateways that use that compatible wrapper.
	entries := payload.Data
	if entries == nil {
		entries = payload.Models
	}
	if entries == nil {
		response.Error(c, http.StatusBadGateway, "failed to load model catalog")
		return
	}
	models := make([]string, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, item := range entries {
		id := strings.TrimSpace(item.ID)
		if id == "" || len(id) > 160 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, id)
	}
	response.Success(c, gin.H{"models": models})
}
