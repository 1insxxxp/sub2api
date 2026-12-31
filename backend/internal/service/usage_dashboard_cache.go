package service

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"golang.org/x/sync/singleflight"
)

const (
	usageDashboardCacheTTL        = 5 * time.Second
	usageDashboardCacheMaxEntries = 256
	usageDashboardLoadTimeout     = 30 * time.Second
)

type usageDashboardCacheKey struct {
	apiKey bool
	id     int64
	day    int64
	start  int64
	end    int64
}

type usageDashboardCacheEntry[T any] struct {
	stats     T
	expiresAt time.Time
}

// Each dashboard panel owns a separate bounded cache and in-flight group.
type dashboardResultCache[T any] struct {
	mu      sync.Mutex
	entries map[usageDashboardCacheKey]usageDashboardCacheEntry[T]
	flight  singleflight.Group
}

type usageDashboardCache struct {
	dashboardResultCache[*usagestats.UserDashboardStats]
}

func (c *usageDashboardCache) getOrLoad(ctx context.Context, apiKey bool, id int64, load func(context.Context) (*usagestats.UserDashboardStats, error)) (*usagestats.UserDashboardStats, error) {
	key := usageDashboardCacheKey{apiKey: apiKey, id: id, day: timezone.StartOfDay(timezone.Now()).Unix()}
	return c.load(ctx, key, load, cloneUsageDashboardStats, func(stats *usagestats.UserDashboardStats) bool {
		return stats != nil && timezone.StartOfDay(timezone.Now()).Unix() == key.day
	})
}

// Only unfiltered, long-range user charts share results. New filter fields
// automatically bypass the cache until they are explicitly accounted for.
func loadDashboardChart[T any](ctx context.Context, cache *dashboardResultCache[[]T], start, end time.Time, filters usagestats.UsageLogFilters, load func(context.Context) ([]T, error)) ([]T, error) {
	window := end.Sub(start)
	if filters.UserID <= 0 || window < 30*24*time.Hour || window > 366*24*time.Hour ||
		start.Nanosecond() != 0 || end.Nanosecond() != 0 ||
		(filters.StartTime != nil && !filters.StartTime.Equal(start)) || (filters.EndTime != nil && !filters.EndTime.Equal(end)) {
		return load(ctx)
	}
	filters.StartTime, filters.EndTime = nil, nil
	if filters != (usagestats.UsageLogFilters{UserID: filters.UserID, ModelFilterSource: usagestats.ModelSourceRequested}) {
		return load(ctx)
	}
	key := usageDashboardCacheKey{id: filters.UserID, start: start.Unix(), end: end.Unix()}
	return cache.load(ctx, key, load, slices.Clone[[]T], func(rows []T) bool { return rows != nil && len(rows) <= 512 })
}

func (c *dashboardResultCache[T]) load(ctx context.Context, key usageDashboardCacheKey, load func(context.Context) (T, error), clone func(T) T, cacheable func(T) bool) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if stats, ok := c.get(key, time.Now()); ok {
		return clone(stats), nil
	}
	result := c.flight.DoChan(fmt.Sprint(key), func() (any, error) {
		if stats, ok := c.get(key, time.Now()); ok {
			return stats, nil
		}
		// One browser leaving must not cancel the shared query for other callers.
		// The independent deadline bounds work after all callers have left.
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), usageDashboardLoadTimeout)
		defer cancel()
		stats, err := load(loadCtx)
		if err != nil {
			return nil, err
		}
		snapshot := clone(stats)
		if cacheable(snapshot) {
			c.set(key, snapshot, time.Now())
		}
		return snapshot, nil
	})
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case loaded := <-result:
		if loaded.Err != nil {
			return zero, loaded.Err
		}
		stats, ok := loaded.Val.(T)
		if !ok {
			return zero, fmt.Errorf("unexpected dashboard result type %T", loaded.Val)
		}
		return clone(stats), nil
	}
}

func (c *dashboardResultCache[T]) get(key usageDashboardCacheKey, now time.Time) (T, bool) {
	var zero T
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return zero, false
	}
	if !now.Before(entry.expiresAt) {
		delete(c.entries, key)
		return zero, false
	}
	return entry.stats, true
}

func (c *dashboardResultCache[T]) set(key usageDashboardCacheKey, stats T, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[usageDashboardCacheKey]usageDashboardCacheEntry[T])
	}
	if len(c.entries) >= usageDashboardCacheMaxEntries {
		for k, entry := range c.entries {
			if !now.Before(entry.expiresAt) {
				delete(c.entries, k)
			}
		}
	}
	if len(c.entries) >= usageDashboardCacheMaxEntries {
		var oldest usageDashboardCacheKey
		var expiresAt time.Time
		for k, entry := range c.entries {
			if expiresAt.IsZero() || entry.expiresAt.Before(expiresAt) {
				oldest, expiresAt = k, entry.expiresAt
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[key] = usageDashboardCacheEntry[T]{stats: stats, expiresAt: now.Add(usageDashboardCacheTTL)}
}

func cloneUsageDashboardStats(stats *usagestats.UserDashboardStats) *usagestats.UserDashboardStats {
	if stats == nil {
		return nil
	}
	copy := *stats
	if stats.ByPlatform != nil {
		copy.ByPlatform = append([]usagestats.PlatformDashboardStats{}, stats.ByPlatform...)
	}
	return &copy
}
