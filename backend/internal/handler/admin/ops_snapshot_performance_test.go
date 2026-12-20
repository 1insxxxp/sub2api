package admin

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type opsSnapshotPerformanceRepo struct {
	service.OpsRepository
	overviews atomic.Int32
	trends    atomic.Int32
	errors    atomic.Int32
	fail      atomic.Bool
	started   chan struct{}
	release   chan struct{}
	once      sync.Once
}

func (r *opsSnapshotPerformanceRepo) GetDashboardOverview(ctx context.Context, f *service.OpsDashboardFilter) (*service.OpsDashboardOverview, error) {
	r.overviews.Add(1)
	if r.started != nil {
		r.once.Do(func() { close(r.started) })
		select {
		case <-r.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if r.fail.Load() {
		return nil, errors.New("probe database error")
	}
	return &service.OpsDashboardOverview{StartTime: f.StartTime, EndTime: f.EndTime, SuccessCount: 7}, nil
}
func (r *opsSnapshotPerformanceRepo) GetThroughputTrend(context.Context, *service.OpsDashboardFilter, int) (*service.OpsThroughputTrendResponse, error) {
	r.trends.Add(1)
	return &service.OpsThroughputTrendResponse{}, nil
}
func (r *opsSnapshotPerformanceRepo) GetErrorTrend(context.Context, *service.OpsDashboardFilter, int) (*service.OpsErrorTrendResponse, error) {
	r.errors.Add(1)
	return &service.OpsErrorTrendResponse{}, nil
}
func (*opsSnapshotPerformanceRepo) GetLatestSystemMetrics(context.Context, int) (*service.OpsSystemMetricsSnapshot, error) {
	return nil, sql.ErrNoRows
}
func (*opsSnapshotPerformanceRepo) ListJobHeartbeats(context.Context) ([]*service.OpsJobHeartbeat, error) {
	return nil, nil
}

func opsSnapshotPerformanceRouter(t *testing.T, repo *opsSnapshotPerformanceRepo) *gin.Engine {
	t.Helper()
	previous := opsDashboardSnapshotV2Cache
	opsDashboardSnapshotV2Cache = newSnapshotCache(10 * time.Second)
	t.Cleanup(func() { opsDashboardSnapshotV2Cache = previous })
	h := NewOpsHandler(service.NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/snapshot", h.GetDashboardSnapshotV2)
	return router
}

func TestOpsSnapshotRelativeRangeReusesExistingTTL(t *testing.T) {
	repo := &opsSnapshotPerformanceRepo{}
	router := opsSnapshotPerformanceRouter(t, repo)
	request := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/snapshot"+query, nil))
		require.Equal(t, 200, w.Code)
		return w
	}
	first := request("?time_range=1h")
	time.Sleep(1100 * time.Millisecond)
	second := request("?time_range=1h")
	require.Equal(t, "hit", second.Header().Get("X-Snapshot-Cache"))
	require.Equal(t, first.Body.String(), second.Body.String())
	require.Equal(t, int32(1), repo.overviews.Load())
	request("?time_range=6h")
	request("?time_range=1h&platform=gemini")
	request("?time_range=1h&group_id=2")
	request("?time_range=1h&mode=raw")
	request("?start_time=2026-12-01T00:00:00Z&end_time=2026-12-01T01:00:00Z")
	require.Equal(t, int32(6), repo.overviews.Load(), "filters and explicit ranges must remain isolated")
	// Expiration still reloads a fresh relative window.
	opsDashboardSnapshotV2Cache.mu.Lock()
	for key, entry := range opsDashboardSnapshotV2Cache.items {
		entry.ExpiresAt = time.Now().Add(-time.Second)
		opsDashboardSnapshotV2Cache.items[key] = entry
	}
	opsDashboardSnapshotV2Cache.mu.Unlock()
	request("?time_range=1h")
	require.Equal(t, int32(7), repo.overviews.Load())
}

func TestOpsSnapshotConcurrentMissesLoadOnce(t *testing.T) {
	repo := &opsSnapshotPerformanceRepo{started: make(chan struct{}), release: make(chan struct{})}
	router := opsSnapshotPerformanceRouter(t, repo)
	const callers = 8
	var wg sync.WaitGroup
	statuses := make(chan int, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("GET", "/snapshot?start_time=2026-12-01T00:00:00Z&end_time=2026-12-01T01:00:00Z", nil))
			statuses <- w.Code
		}()
	}
	select {
	case <-repo.started:
	case <-time.After(3 * time.Second):
		t.Fatal("snapshot did not start")
	}
	time.Sleep(50 * time.Millisecond)
	close(repo.release)
	wg.Wait()
	close(statuses)
	for status := range statuses {
		require.Equal(t, 200, status)
	}
	require.Equal(t, int32(1), repo.overviews.Load())
	require.Equal(t, int32(1), repo.trends.Load())
	require.Equal(t, int32(1), repo.errors.Load())
}

func TestOpsSnapshotDoesNotCacheErrors(t *testing.T) {
	repo := &opsSnapshotPerformanceRepo{}
	repo.fail.Store(true)
	router := opsSnapshotPerformanceRouter(t, repo)
	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest("GET", "/snapshot?time_range=1h", nil))
	require.Equal(t, 500, first.Code)
	repo.fail.Store(false)
	second := httptest.NewRecorder()
	router.ServeHTTP(second, httptest.NewRequest("GET", "/snapshot?time_range=1h", nil))
	require.Equal(t, 200, second.Code)
	require.Equal(t, int32(2), repo.overviews.Load())
}
