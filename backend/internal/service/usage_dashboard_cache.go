package service

import (
	"context"
	"fmt"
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
}

type usageDashboardCacheEntry struct {
	stats     *usagestats.UserDashboardStats
	expiresAt time.Time
}

// Only dashboard summaries use this bounded cache. Billing and balance reads
// continue to use their existing paths. The zero value is ready to use.
type usageDashboardCache struct {
	mu      sync.Mutex
	entries map[usageDashboardCacheKey]usageDashboardCacheEntry
	flight  singleflight.Group
}

func (c *usageDashboardCache) getOrLoad(ctx context.Context, apiKey bool, id int64, load func(context.Context) (*usagestats.UserDashboardStats, error)) (*usagestats.UserDashboardStats, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := usageDashboardCacheKey{apiKey: apiKey, id: id, day: timezone.StartOfDay(timezone.Now()).Unix()}
	if stats, ok := c.get(key, time.Now()); ok {
		return cloneUsageDashboardStats(stats), nil
	}
	result := c.flight.DoChan(fmt.Sprintf("%t/%d/%d", key.apiKey, key.id, key.day), func() (any, error) {
		if stats, ok := c.get(key, time.Now()); ok {
			return stats, nil
		}
		// One browser leaving must not cancel the shared query for other callers.
		// The independent deadline bounds work after all callers have left.
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), usageDashboardLoadTimeout)
		defer cancel()
		stats, err := load(loadCtx)
		if err != nil || stats == nil {
			return (*usagestats.UserDashboardStats)(nil), err
		}
		snapshot := cloneUsageDashboardStats(stats)
		// A query crossing midnight must not populate the new day's entry.
		if timezone.StartOfDay(timezone.Now()).Unix() == key.day {
			c.set(key, snapshot, time.Now())
		}
		return snapshot, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case loaded := <-result:
		if loaded.Err != nil {
			return nil, loaded.Err
		}
		stats, _ := loaded.Val.(*usagestats.UserDashboardStats)
		return cloneUsageDashboardStats(stats), nil
	}
}

func (c *usageDashboardCache) get(key usageDashboardCacheKey, now time.Time) (*usagestats.UserDashboardStats, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if !now.Before(entry.expiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	return entry.stats, true
}

func (c *usageDashboardCache) set(key usageDashboardCacheKey, stats *usagestats.UserDashboardStats, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[usageDashboardCacheKey]usageDashboardCacheEntry)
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
	c.entries[key] = usageDashboardCacheEntry{stats: stats, expiresAt: now.Add(usageDashboardCacheTTL)}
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
