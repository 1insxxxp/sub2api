package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

type usageDashboardRepoStub struct {
	UsageLogRepository
	calls atomic.Int64
	load  func(context.Context, string, int64) (*usagestats.UserDashboardStats, error)
}

func (r *usageDashboardRepoStub) GetUserDashboardStats(ctx context.Context, id int64) (*usagestats.UserDashboardStats, error) {
	r.calls.Add(1)
	return r.load(ctx, "user", id)
}

func (r *usageDashboardRepoStub) GetAPIKeyDashboardStats(ctx context.Context, id int64) (*usagestats.UserDashboardStats, error) {
	r.calls.Add(1)
	return r.load(ctx, "key", id)
}

func TestUsageDashboardCacheScopesAndCopies(t *testing.T) {
	repo := &usageDashboardRepoStub{load: func(_ context.Context, scope string, id int64) (*usagestats.UserDashboardStats, error) {
		return &usagestats.UserDashboardStats{TotalRequests: id, ByPlatform: []usagestats.PlatformDashboardStats{{Platform: scope}}}, nil
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	ctx := context.Background()
	first, err := svc.GetUserDashboardStats(ctx, 7)
	require.NoError(t, err)
	first.TotalRequests = 999
	first.ByPlatform[0].Platform = "mutated"
	second, err := svc.GetUserDashboardStats(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(7), second.TotalRequests)
	require.Equal(t, "user", second.ByPlatform[0].Platform)
	require.Equal(t, int64(1), repo.calls.Load())
	key, err := svc.GetAPIKeyDashboardStats(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, "key", key.ByPlatform[0].Platform)
	_, err = svc.GetUserDashboardStats(ctx, 8)
	require.NoError(t, err)
	require.Equal(t, int64(3), repo.calls.Load())
}

func TestUsageDashboardCacheDoesNotStoreErrors(t *testing.T) {
	repo := &usageDashboardRepoStub{load: func(context.Context, string, int64) (*usagestats.UserDashboardStats, error) {
		return nil, fmt.Errorf("temporary database error")
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	for range 2 {
		_, err := svc.GetUserDashboardStats(context.Background(), 7)
		require.ErrorContains(t, err, "temporary database error")
	}
	require.Equal(t, int64(2), repo.calls.Load())
}

func TestUsageDashboardCacheConcurrentCallers(t *testing.T) {
	entered := make(chan struct{}, 40)
	release := make(chan struct{})
	repo := &usageDashboardRepoStub{load: func(context.Context, string, int64) (*usagestats.UserDashboardStats, error) {
		entered <- struct{}{}
		<-release
		return &usagestats.UserDashboardStats{TotalRequests: 42}, nil
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	var wg sync.WaitGroup
	results := make(chan *usagestats.UserDashboardStats, 40)
	errors := make(chan error, 40)
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stats, err := svc.GetUserDashboardStats(context.Background(), 7)
			results <- stats
			errors <- err
		}()
	}
	<-entered
	close(release)
	wg.Wait()
	for range 40 {
		require.NoError(t, <-errors)
		require.Equal(t, int64(42), (<-results).TotalRequests)
	}
	require.Equal(t, int64(1), repo.calls.Load())
}

func TestUsageDashboardCacheCallerCancellation(t *testing.T) {
	entered := make(chan context.Context, 1)
	release := make(chan struct{})
	repo := &usageDashboardRepoStub{load: func(ctx context.Context, _ string, _ int64) (*usagestats.UserDashboardStats, error) {
		entered <- ctx
		<-release
		return &usagestats.UserDashboardStats{TotalRequests: 42}, nil
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := svc.GetUserDashboardStats(ctx, 7)
		result <- err
	}()
	loadCtx := <-entered
	cancel()
	require.ErrorIs(t, <-result, context.Canceled)
	require.NoError(t, loadCtx.Err())
	deadline, ok := loadCtx.Deadline()
	require.True(t, ok)
	require.LessOrEqual(t, time.Until(deadline), usageDashboardLoadTimeout)
	close(release)
	stats, err := svc.GetUserDashboardStats(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, int64(42), stats.TotalRequests)
	require.Equal(t, int64(1), repo.calls.Load())
	_, err = svc.GetUserDashboardStats(ctx, 7)
	require.ErrorIs(t, err, context.Canceled)
}

func TestUsageDashboardCacheExpiryAndCapacity(t *testing.T) {
	cache := &usageDashboardCache{}
	now := time.Now()
	day := timezone.StartOfDay(timezone.Now()).Unix()
	key := usageDashboardCacheKey{id: 1, day: day}
	stats := &usagestats.UserDashboardStats{TotalRequests: 42}
	cache.set(key, stats, now)
	_, ok := cache.get(key, now.Add(usageDashboardCacheTTL-time.Nanosecond))
	require.True(t, ok)
	_, ok = cache.get(key, now.Add(usageDashboardCacheTTL))
	require.False(t, ok)
	cache.set(key, stats, now)
	_, ok = cache.get(usageDashboardCacheKey{id: 1, day: day + 86400}, now)
	require.False(t, ok)
	for i := range usageDashboardCacheMaxEntries + 20 {
		cache.set(usageDashboardCacheKey{id: int64(i), day: day}, stats, now.Add(time.Duration(i)))
	}
	require.Len(t, cache.entries, usageDashboardCacheMaxEntries)
	cache.set(key, stats, now.Add(2*usageDashboardCacheTTL))
	require.Len(t, cache.entries, 1)
}

func TestUsageDashboardCacheReloadsExpiredAndPriorDayEntries(t *testing.T) {
	repo := &usageDashboardRepoStub{load: func(context.Context, string, int64) (*usagestats.UserDashboardStats, error) {
		return &usagestats.UserDashboardStats{TotalRequests: 42}, nil
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	ctx := context.Background()
	now := time.Now()
	day := timezone.StartOfDay(timezone.Now()).Unix()
	key := usageDashboardCacheKey{id: 7, day: day}
	svc.dashboardCache.set(key, &usagestats.UserDashboardStats{TotalRequests: 99}, now.Add(-2*usageDashboardCacheTTL))
	stats, err := svc.GetUserDashboardStats(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(42), stats.TotalRequests)
	require.Equal(t, int64(1), repo.calls.Load())
	svc.dashboardCache.mu.Lock()
	clear(svc.dashboardCache.entries)
	svc.dashboardCache.mu.Unlock()
	svc.dashboardCache.set(usageDashboardCacheKey{id: 7, day: day - 86400}, &usagestats.UserDashboardStats{TotalRequests: 99}, now)
	stats, err = svc.GetUserDashboardStats(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(42), stats.TotalRequests)
	require.Equal(t, int64(2), repo.calls.Load())
}

func BenchmarkUsageDashboardCacheHit(b *testing.B) {
	repo := &usageDashboardRepoStub{load: func(context.Context, string, int64) (*usagestats.UserDashboardStats, error) {
		return &usagestats.UserDashboardStats{TotalRequests: 42, ByPlatform: []usagestats.PlatformDashboardStats{{Platform: "gemini"}}}, nil
	}}
	svc := NewUsageService(repo, nil, nil, nil)
	ctx := context.Background()
	_, err := svc.GetUserDashboardStats(ctx, 7)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := svc.GetUserDashboardStats(ctx, 7); err != nil {
			b.Fatal(err)
		}
	}
}
