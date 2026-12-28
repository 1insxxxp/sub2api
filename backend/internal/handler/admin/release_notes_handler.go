package admin

import (
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ReleaseNotesHandler struct{ service *service.ReleaseNotesService }

func NewReleaseNotesHandler(releaseNotesService *service.ReleaseNotesService) *ReleaseNotesHandler {
	return &ReleaseNotesHandler{service: releaseNotesService}
}

func (h *ReleaseNotesHandler) requireSuperAdmin(c *gin.Context) bool {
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

func (h *ReleaseNotesHandler) List(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	items, err := h.service.ListForAdmin(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *ReleaseNotesHandler) UpdateDraft(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, ok := parseReleaseNoteID(c)
	if !ok {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		Title     string    `json:"title" binding:"required,max=200"`
		Content   string    `json:"content" binding:"max=20000"`
		UpdatedAt time.Time `json:"updated_at" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid release note")
		return
	}
	item, err := h.service.UpdateDraft(c.Request.Context(), id, subject.UserID, req.Title, req.Content, req.UpdatedAt)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware.SetAuditAction(c, "admin.release_notes.update")
	response.Success(c, item)
}

func (h *ReleaseNotesHandler) Publish(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, ok := parseReleaseNoteID(c)
	if !ok {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		UpdatedAt time.Time `json:"updated_at" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid release note revision")
		return
	}
	item, err := h.service.Publish(c.Request.Context(), id, subject.UserID, req.UpdatedAt)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	middleware.SetAuditAction(c, "admin.release_notes.publish")
	response.Success(c, item)
}

func parseReleaseNoteID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid release note ID")
		return 0, false
	}
	return id, true
}
