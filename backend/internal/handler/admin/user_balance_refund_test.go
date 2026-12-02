//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type manualRefundHandlerService struct {
	scopedUserResponseService
	refundCalls int
	userID      int64
	sourceID    int64
	amount      float64
	requestID   string
	notes       string
	page        int
	pageSize    int
	err         error
}

func (s *manualRefundHandlerService) RefundUserBalance(_ context.Context, userID, sourceID int64, amount float64, requestID, notes string) (*service.User, error) {
	s.refundCalls++
	s.userID, s.sourceID, s.amount = userID, sourceID, amount
	s.requestID, s.notes = requestID, notes
	return s.user(), s.err
}

func (s *manualRefundHandlerService) ListRefundableRecharges(_ context.Context, userID int64, page, pageSize int) ([]service.RefundableRecharge, int64, error) {
	s.userID, s.page, s.pageSize = userID, page, pageSize
	return []service.RefundableRecharge{{ID: 18, Amount: 100, RefundedAmount: 40, RefundableAmount: 60, Refundable: true, RebateStatus: "known"}}, 1, s.err
}

func TestManualBalanceRefundHandlerUsesSourceAndProjectsReplay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := service.DefaultIdempotencyCoordinator()
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	for _, restricted := range []bool{false, true} {
		t.Run(map[bool]string{false: "full admin", true: "balance writer"}[restricted], func(t *testing.T) {
			cfg := service.DefaultIdempotencyConfig()
			cfg.ObserveOnly = false
			service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(newMemoryIdempotencyRepoStub(), cfg))
			svc := &manualRefundHandlerService{}
			h := NewUserHandler(svc, nil, nil, nil, nil, nil, nil)
			r := gin.New()
			if restricted {
				r.Use(func(c *gin.Context) {
					c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{
						KeyID: "refund-writer", Policy: adminaccess.Policy{GlobalPermissions: []string{"users.balance.write"}},
					}))
				})
			}
			r.POST("/users/:id/balance", h.UpdateBalance)
			for i := 0; i < 2; i++ {
				req := httptest.NewRequest("POST", "/users/7/balance", strings.NewReader(`{"balance":40,"operation":"subtract","source_recharge_id":18,"refund_request_id":"refund-1","notes":"original credit"}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", "refund-1")
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, 200, w.Code, w.Body.String())
				if i == 1 {
					require.Equal(t, "true", w.Header().Get("X-Idempotency-Replayed"))
				}
				var response struct {
					Data map[string]json.RawMessage `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
				if restricted {
					require.Len(t, response.Data, 1)
					require.JSONEq(t, `7`, string(response.Data["id"]))
				} else {
					require.Contains(t, response.Data, "balance")
				}
			}
			require.Equal(t, 1, svc.refundCalls)
			require.Zero(t, svc.writes, "refund must not use the unlinked balance adjustment")
			require.Equal(t, int64(7), svc.userID)
			require.Equal(t, int64(18), svc.sourceID)
			require.Equal(t, 40.0, svc.amount)
			require.Equal(t, "refund-1", svc.requestID)
			require.Equal(t, "original credit", svc.notes)
		})
	}
}

func TestManualBalanceRefundHandlerRejectsUnlinkedRefund(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &manualRefundHandlerService{}
	h := NewUserHandler(svc, nil, nil, nil, nil, nil, nil)
	r := gin.New()
	r.POST("/users/:id/balance", h.UpdateBalance)
	req := httptest.NewRequest("POST", "/users/7/balance", strings.NewReader(`{"balance":40,"operation":"subtract","refund_request_id":"refund-1"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, 400, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "MANUAL_REFUND_SOURCE_REQUIRED")
	require.Zero(t, svc.refundCalls)
	require.Zero(t, svc.writes)
}

func TestManualBalanceRefundHandlerListsSourcesAndErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &manualRefundHandlerService{}
	h := NewUserHandler(svc, nil, nil, nil, nil, nil, nil)
	r := gin.New()
	r.GET("/users/:id/refundable-recharges", h.GetRefundableRecharges)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/users/7/refundable-recharges?page=2&page_size=15", nil))
	require.Equal(t, 200, w.Code, w.Body.String())
	require.Equal(t, int64(7), svc.userID)
	require.Equal(t, 2, svc.page)
	require.Equal(t, 15, svc.pageSize)
	require.Contains(t, w.Body.String(), `"refundable_amount":60`)
	require.Contains(t, w.Body.String(), `"total":1`)
	svc.err = service.ErrManualRefundPending
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/users/7/refundable-recharges", nil))
	require.Equal(t, 409, w.Code, w.Body.String())
	for _, id := range []string{"bad", "0", "-1"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/users/"+id+"/refundable-recharges", nil))
		require.Equal(t, 400, w.Code)
	}
}
