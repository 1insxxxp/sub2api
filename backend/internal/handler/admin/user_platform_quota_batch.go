package admin

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/quotaview"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *UserHandler) GetBatchUserPlatformQuotas(c *gin.Context) {
	var req struct {
		UserIDs []int64 `json:"user_ids" binding:"required,min=1,max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid user IDs")
		return
	}
	ids := make([]int64, 0, len(req.UserIDs))
	out := make(map[int64][]map[string]any, len(req.UserIDs))
	for _, id := range req.UserIDs {
		if id <= 0 {
			response.BadRequest(c, "Invalid user IDs")
			return
		}
		if _, exists := out[id]; !exists {
			ids = append(ids, id)
			out[id] = []map[string]any{}
		}
	}
	if h.userPlatformQuotaRepo != nil {
		reader, ok := h.userPlatformQuotaRepo.(service.UserPlatformQuotaBatchReader)
		if !ok {
			response.Error(c, 503, "Batch platform quota reads unavailable")
			return
		}
		records, err := reader.ListByUsers(c.Request.Context(), ids)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		now := time.Now().UTC()
		for _, record := range records {
			if _, requested := out[record.UserID]; requested {
				out[record.UserID] = append(out[record.UserID], quotaview.LazyZeroQuotaForResponse(record, now, true))
			}
		}
	}
	response.Success(c, gin.H{"platform_quotas": out})
}
