package admin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type upstreamAccountBalanceHandlerStub struct {
	ids   []int64
	force bool
}

func (s *upstreamAccountBalanceHandlerStub) RefreshAccounts(_ context.Context, ids []int64, force bool) ([]service.UpstreamAccountBalanceItem, error) {
	s.ids = append([]int64(nil), ids...)
	s.force = force
	return []service.UpstreamAccountBalanceItem{{
		AccountID: ids[0],
		Snapshot: &service.UpstreamAccountBalanceSnapshot{
			Status: service.UpstreamAccountBalanceOK, Unit: "USD", Identity: "credential-derived-hash", FetchedAt: time.Unix(1, 0).UTC(),
		},
	}}, nil
}

func TestRefreshUpstreamAccountBalancesReturnsOnlySafeSnapshots(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &upstreamAccountBalanceHandlerStub{}
	handler := NewAccountHandler(newStubAdminService(), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	handler.SetUpstreamAccountBalanceService(stub)
	router := gin.New()
	router.POST("/refresh", handler.RefreshUpstreamAccountBalances)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest("POST", "/refresh", strings.NewReader(`{"account_ids":[4,5,4],"force":true}`)))
	require.Equal(t, 200, recorder.Code)
	require.Equal(t, []int64{4, 5, 4}, stub.ids)
	require.True(t, stub.force)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	require.NotContains(t, recorder.Body.String(), "api_key")
	require.NotContains(t, recorder.Body.String(), "credentials")
	require.NotContains(t, recorder.Body.String(), "credential-derived-hash")
	require.NotContains(t, recorder.Body.String(), `"identity"`)
}

func TestRefreshUpstreamAccountBalancesRejectsInvalidBatch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &upstreamAccountBalanceHandlerStub{}
	handler := NewAccountHandler(newStubAdminService(), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	handler.SetUpstreamAccountBalanceService(stub)
	router := gin.New()
	router.POST("/refresh", handler.RefreshUpstreamAccountBalances)

	for _, body := range []string{`{}`, `{"account_ids":[]}`, `{"account_ids":[0]}`} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest("POST", "/refresh", strings.NewReader(body)))
		require.Equal(t, 400, recorder.Code, body)
	}
	require.Empty(t, stub.ids)
}

func TestRefreshUpstreamAccountBalancesUnavailableWithoutService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewAccountHandler(newStubAdminService(), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	router := gin.New()
	router.POST("/refresh", handler.RefreshUpstreamAccountBalances)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest("POST", "/refresh", strings.NewReader(`{"account_ids":[1]}`)))
	require.Equal(t, 503, recorder.Code)
}
