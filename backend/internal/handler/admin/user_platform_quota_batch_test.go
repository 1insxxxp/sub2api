//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type batchQuotaRepoStub struct {
	service.UserPlatformQuotaRepository
	ids     []int64
	records []service.UserPlatformQuotaRecord
	err     error
}

func (f *batchQuotaRepoStub) ListByUsers(_ context.Context, ids []int64) ([]service.UserPlatformQuotaRecord, error) {
	f.ids = ids
	return f.records, f.err
}

func invokeBatchQuotaHandler(t *testing.T, repo service.UserPlatformQuotaRepository, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := &UserHandler{userPlatformQuotaRepo: repo}
	batch, ok := any(h).(interface{ GetBatchUserPlatformQuotas(*gin.Context) })
	require.True(t, ok, "user handler must expose batch quota reads")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	batch.GetBatchUserPlatformQuotas(c)
	return w
}

func TestBatchUserPlatformQuotasDeduplicatesAndResetsExpiredViews(t *testing.T) {
	old := time.Now().AddDate(0, 0, -5)
	repo := &batchQuotaRepoStub{records: []service.UserPlatformQuotaRecord{
		{UserID: 7, Platform: "gemini", DailyUsageUSD: 10, DailyWindowStart: &old},
		{UserID: 99, Platform: "openai", DailyUsageUSD: 100},
	}}
	w := invokeBatchQuotaHandler(t, repo, `{"user_ids":[7,8,7]}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, []int64{7, 8}, repo.ids)
	var body struct {
		Data struct {
			Quotas map[string][]map[string]any `json:"platform_quotas"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Data.Quotas, 2)
	require.Len(t, body.Data.Quotas["7"], 1)
	require.Equal(t, float64(0), body.Data.Quotas["7"][0]["daily_usage_usd"])
	require.Empty(t, body.Data.Quotas["8"])
	require.NotContains(t, body.Data.Quotas, "99")
}

func TestBatchUserPlatformQuotasRejectsInvalidIDs(t *testing.T) {
	for _, body := range []string{`{}`, `{"user_ids":[]}`, `{"user_ids":[0]}`, `{"user_ids":[-1]}`, `invalid`} {
		t.Run(body, func(t *testing.T) {
			repo := &batchQuotaRepoStub{}
			w := invokeBatchQuotaHandler(t, repo, body)
			require.Equal(t, http.StatusBadRequest, w.Code)
			require.Nil(t, repo.ids)
		})
	}
}

func TestBatchUserPlatformQuotasDoesNotHideDatabaseFailure(t *testing.T) {
	w := invokeBatchQuotaHandler(t, &batchQuotaRepoStub{err: errors.New("read failed")}, `{"user_ids":[7]}`)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestBatchUserPlatformQuotasBoundsRequestSize(t *testing.T) {
	ids := make([]string, 1001)
	for i := range ids {
		ids[i] = strconv.Itoa(i + 1)
	}
	repo := &batchQuotaRepoStub{}
	w := invokeBatchQuotaHandler(t, repo, `{"user_ids":[`+strings.Join(ids, ",")+`]}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Nil(t, repo.ids)
}

func TestBatchUserPlatformQuotasMissingRepository(t *testing.T) {
	w := invokeBatchQuotaHandler(t, nil, `{"user_ids":[7]}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"7":[]`)
}

func TestBatchUserPlatformQuotasUnsupportedRepository(t *testing.T) {
	w := invokeBatchQuotaHandler(t, &struct {
		service.UserPlatformQuotaRepository
	}{}, `{"user_ids":[7]}`)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
}
