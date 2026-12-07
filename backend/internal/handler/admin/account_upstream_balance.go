package admin

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const maxUpstreamBalanceRefreshIDs = 50

type refreshUpstreamAccountBalanceRequest struct {
	AccountIDs []int64 `json:"account_ids" binding:"required,min=1,max=50,dive,gt=0"`
	Force      bool    `json:"force"`
}

type refreshUpstreamAccountBalanceResponse struct {
	Items []service.UpstreamAccountBalanceItem `json:"items"`
}

// RefreshUpstreamAccountBalances refreshes snapshots for the supplied account IDs.
func (h *AccountHandler) RefreshUpstreamAccountBalances(c *gin.Context) {
	if h == nil || h.upstreamAccountBalance == nil {
		response.Error(c, http.StatusServiceUnavailable, "upstream balance service unavailable")
		return
	}
	var req refreshUpstreamAccountBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid account IDs")
		return
	}
	if len(req.AccountIDs) > maxUpstreamBalanceRefreshIDs {
		response.BadRequest(c, "too many account IDs")
		return
	}
	items, err := h.upstreamAccountBalance.RefreshAccounts(c.Request.Context(), req.AccountIDs, req.Force)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "failed to refresh upstream balances")
		return
	}
	response.Success(c, refreshUpstreamAccountBalanceResponse{Items: items})
}
