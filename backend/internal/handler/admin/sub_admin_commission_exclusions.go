package admin

import (
	"context"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *SubAdminCommissionHandler) ListExcludedUserIDs(c *gin.Context) {
	h.listIntervalUserIDs(c, subAdminCommissionService.ListExcludedUserIDs)
}

func (h *SubAdminCommissionHandler) ListIncludedUserIDs(c *gin.Context) {
	h.listIntervalUserIDs(c, subAdminCommissionService.ListIncludedUserIDs)
}

func (h *SubAdminCommissionHandler) listIntervalUserIDs(c *gin.Context, list func(subAdminCommissionService, context.Context, []int64) ([]int64, error)) {
	if _, ok := requireCommissionAdmin(c); !ok || !h.ensureService(c) {
		return
	}
	raw := strings.TrimSpace(c.Query("user_ids"))
	if raw == "" {
		response.BadRequest(c, "user_ids is required")
		return
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	seen := map[int64]bool{}
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "user_ids must contain positive integers")
			return
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) > 100 {
		response.BadRequest(c, "too many user_ids")
		return
	}
	result, err := list(h.service, c.Request.Context(), ids)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"user_ids": result})
}

type commissionIntervalResponse struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	UserEmail string `json:"user_email"`
	Username  string `json:"username"`
	Notes     string `json:"notes"`
	StartedAt string `json:"started_at"`
}

func commissionIntervalDTO(entry service.SubAdminCommissionInterval) commissionIntervalResponse {
	return commissionIntervalResponse{
		ID: entry.ID, UserID: entry.UserID, UserEmail: entry.UserEmail,
		Username: entry.Username, Notes: entry.Notes, StartedAt: formatCommissionTime(entry.StartedAt),
	}
}

func requireCommissionAdmin(c *gin.Context) (middleware.AuthSubject, bool) {
	subject, ok := requireSubAdminCommissionSubject(c)
	if !ok {
		return middleware.AuthSubject{}, false
	}
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok || role != service.RoleAdmin {
		response.Forbidden(c, "Admin access required")
		return middleware.AuthSubject{}, false
	}
	return subject, true
}

func (h *SubAdminCommissionHandler) ListExclusions(c *gin.Context) {
	h.listIntervals(c, subAdminCommissionService.ListExclusions)
}

func (h *SubAdminCommissionHandler) ListInclusions(c *gin.Context) {
	h.listIntervals(c, subAdminCommissionService.ListInclusions)
}

func (h *SubAdminCommissionHandler) listIntervals(c *gin.Context, list func(subAdminCommissionService, context.Context, pagination.PaginationParams) ([]service.SubAdminCommissionInterval, pagination.PaginationResult, error)) {
	if _, ok := requireCommissionAdmin(c); !ok || !h.ensureService(c) {
		return
	}
	page, pageSize := response.ParsePagination(c)
	entries, result, err := list(h.service, c.Request.Context(), pagination.PaginationParams{Page: page, PageSize: pageSize})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]commissionIntervalResponse, 0, len(entries))
	for _, entry := range entries {
		items = append(items, commissionIntervalDTO(entry))
	}
	response.Paginated(c, items, result.Total, result.Page, result.PageSize)
}

func (h *SubAdminCommissionHandler) AddExclusion(c *gin.Context) {
	h.addInterval(c, subAdminCommissionService.AddExclusion)
}

func (h *SubAdminCommissionHandler) AddInclusion(c *gin.Context) {
	h.addInterval(c, subAdminCommissionService.AddInclusion)
}

func (h *SubAdminCommissionHandler) addInterval(c *gin.Context, add func(subAdminCommissionService, context.Context, int64, int64) (*service.SubAdminCommissionInterval, error)) {
	subject, ok := requireCommissionAdmin(c)
	if !ok || !h.ensureService(c) {
		return
	}
	var req struct {
		UserID int64 `json:"user_id" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "A positive user_id is required")
		return
	}
	entry, err := add(h.service, c.Request.Context(), req.UserID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, commissionIntervalDTO(*entry))
}

func (h *SubAdminCommissionHandler) RemoveExclusion(c *gin.Context) {
	h.removeInterval(c, subAdminCommissionService.RemoveExclusion)
}

func (h *SubAdminCommissionHandler) RemoveInclusion(c *gin.Context) {
	h.removeInterval(c, subAdminCommissionService.RemoveInclusion)
}

func (h *SubAdminCommissionHandler) removeInterval(c *gin.Context, remove func(subAdminCommissionService, context.Context, int64) error) {
	if _, ok := requireCommissionAdmin(c); !ok || !h.ensureService(c) {
		return
	}
	userID, ok := parsePositiveInt64Param(c, "user_id")
	if !ok {
		return
	}
	if err := remove(h.service, c.Request.Context(), userID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "success"})
}
