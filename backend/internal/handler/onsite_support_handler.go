package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type OnsiteSupportHandler struct{ service *service.OnsiteSupportService }

func NewOnsiteSupportHandler(s *service.OnsiteSupportService) *OnsiteSupportHandler {
	return &OnsiteSupportHandler{service: s}
}

func onsiteSupportError(c *gin.Context, err error) {
	status, code, message := http.StatusServiceUnavailable, "SUPPORT_UNAVAILABLE", "客服暂时不可用，请稍后重试或联系管理员"
	switch {
	case errors.Is(err, service.ErrUserSupportForbidden):
		status, code, message = http.StatusForbidden, "FORBIDDEN", "没有操作权限"
	case errors.Is(err, service.ErrUserSupportUserNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "用户或申请不存在"
	case errors.Is(err, service.ErrOnsiteSupportInvalidRequest):
		status, code, message = http.StatusBadRequest, "INVALID_REQUEST", "请检查填写内容"
	case errors.Is(err, service.ErrOnsiteSupportDisabled):
		status, code, message = http.StatusConflict, "TRIAL_DISABLED", "试吃领取暂未开放"
	case errors.Is(err, service.ErrOnsiteSupportConflict):
		status, code, message = http.StatusConflict, "TRIAL_REVIEWED", "这条申请已处理，请刷新查看"
	case errors.Is(err, service.ErrTrialPreviewChanged):
		status, code, message = http.StatusConflict, "TRIAL_PREVIEW_CHANGED", "待审核申请或规则已变化，请重新预览"
	case errors.Is(err, service.ErrOnsiteSupportBusy):
		status, code, message = http.StatusTooManyRequests, "SUPPORT_BUSY", "咨询较频繁，请稍后重试"
	}
	response.ErrorWithDetails(c, status, message, code, nil)
}
func onsiteSupportActor(c *gin.Context, admin bool) (int64, bool) {
	c.Header("Cache-Control", "private, no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "请先登录")
		return 0, false
	}
	if admin {
		role, _ := middleware.GetUserRoleFromContext(c)
		if role != service.RoleAdmin && role != service.RoleSubAdmin {
			onsiteSupportError(c, service.ErrUserSupportForbidden)
			return 0, false
		}
	}
	return subject.UserID, true
}
func onsiteSupportDecode(c *gin.Context, out any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 96*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		onsiteSupportError(c, service.ErrOnsiteSupportInvalidRequest)
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		onsiteSupportError(c, service.ErrOnsiteSupportInvalidRequest)
		return false
	}
	return true
}
func (h *OnsiteSupportHandler) Status(c *gin.Context) {
	id, ok := onsiteSupportActor(c, false)
	if !ok {
		return
	}
	if _, _, err := checkinBrowserIdentity(c); err != nil {
		onsiteSupportError(c, err)
		return
	}
	result, err := h.service.Status(c.Request.Context(), id)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) Claim(c *gin.Context) {
	id, ok := onsiteSupportActor(c, false)
	if !ok {
		return
	}
	var req struct{}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	hash, present, err := checkinBrowserIdentity(c)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	result, err := h.service.Claim(c.Request.Context(), id, service.CheckinBrowser{Hash: hash, CookiePresent: present, IP: ip.GetSecurityClientIP(c, false), UserAgent: c.Request.UserAgent()})
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) Chat(c *gin.Context) {
	id, ok := onsiteSupportActor(c, false)
	if !ok {
		return
	}
	var req struct {
		Message string                         `json:"message"`
		History []service.OnsiteSupportMessage `json:"history"`
	}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	result, err := h.service.Chat(c.Request.Context(), id, req.Message, req.History)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) List(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	page, pageSize := 1, 20
	for key, dest := range map[string]*int{"page": &page, "page_size": &pageSize} {
		if raw := c.Query(key); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 1 {
				onsiteSupportError(c, service.ErrOnsiteSupportInvalidRequest)
				return
			}
			*dest = value
		}
	}
	result, err := h.service.List(c.Request.Context(), actor, service.OnsiteTrialFilter{Status: c.Query("status"), Q: c.Query("q"), From: c.Query("from"), To: c.Query("to"), Page: page, PageSize: pageSize, Receipts: c.Query("receipts") == "true"})
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) Detail(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	id, err := service.ParseOnsiteTrialID(c.Param("id"))
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	result, err := h.service.Detail(c.Request.Context(), actor, id)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) Review(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	id, err := service.ParseOnsiteTrialID(c.Param("id"))
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	var req struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	middleware.SetAuditAction(c, "admin.trial.review")
	result, err := h.service.Review(c.Request.Context(), actor, id, req.Decision, req.Reason)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	middleware.SetAuditExtra(c, map[string]any{"application_id": id, "user_id": result.UserID, "decision": req.Decision, "amount": result.Amount})
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) Config(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	result, err := h.service.AdminConfig(c.Request.Context(), actor)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *OnsiteSupportHandler) TrialPolicy(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	result, err := h.service.TrialPolicy(c.Request.Context(), actor)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *OnsiteSupportHandler) SaveTrialPolicy(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	var req struct {
		Rules service.TrialReviewRules `json:"rules"`
	}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	middleware.SetAuditAction(c, "admin.trial.review_policy.update")
	result, err := h.service.SaveTrialPolicy(c.Request.Context(), actor, req.Rules)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	middleware.SetAuditExtra(c, map[string]any{"rules": req.Rules})
	response.Success(c, result)
}

func (h *OnsiteSupportHandler) PreviewTrialPolicy(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	result, err := h.service.TrialBatch(c.Request.Context(), actor, "", false)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *OnsiteSupportHandler) ApplyTrialPolicy(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	if len(req.Token) != 64 {
		onsiteSupportError(c, service.ErrOnsiteSupportInvalidRequest)
		return
	}
	middleware.SetAuditAction(c, "admin.trial.review_policy.apply")
	result, err := h.service.TrialBatch(c.Request.Context(), actor, req.Token, true)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	middleware.SetAuditExtra(c, map[string]any{"approved": result.Approve, "rejected": result.Reject, "granted_amount": result.Amount})
	response.Success(c, result)
}

func (h *OnsiteSupportHandler) UpdateConfig(c *gin.Context) {
	actor, ok := onsiteSupportActor(c, true)
	if !ok {
		return
	}
	var req struct {
		Enabled    *bool  `json:"enabled"`
		Amount     int    `json:"amount"`
		AIBaseURL  string `json:"ai_base_url"`
		AIModel    string `json:"ai_model"`
		AIAPIKey   string `json:"ai_api_key"`
		ClearAIKey bool   `json:"clear_ai_key"`
	}
	if !onsiteSupportDecode(c, &req) {
		return
	}
	if req.Enabled == nil {
		onsiteSupportError(c, service.ErrOnsiteSupportInvalidRequest)
		return
	}
	middleware.SetAuditAction(c, "admin.trial.config")
	result, err := h.service.UpdateConfig(c.Request.Context(), actor, service.OnsiteSupportConfig{Enabled: *req.Enabled, Amount: req.Amount, AIBaseURL: req.AIBaseURL, AIModel: req.AIModel, AIAPIKey: req.AIAPIKey}, req.ClearAIKey)
	if err != nil {
		onsiteSupportError(c, err)
		return
	}
	response.Success(c, result)
}
