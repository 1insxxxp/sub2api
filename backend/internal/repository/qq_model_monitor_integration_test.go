//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestQQModelMonitorConcurrentGroupRegistration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	newMonitor := func() *service.QQModelMonitorService {
		return service.NewQQModelMonitorService(service.NewSettingService(NewSettingRepository(integrationEntClient), nil))
	}
	svc := newMonitor()
	before, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		current, err := svc.GetConfig(context.Background())
		require.NoError(t, err)
		_, err = svc.SaveConfig(context.Background(), current.Version, before.Groups)
		require.NoError(t, err)
	})
	start := make(chan struct{})
	const count = 6
	errors := make(chan error, count)
	var wg sync.WaitGroup
	prefix := fmt.Sprintf("qq_%d_", time.Now().UnixNano())
	for i := range count {
		wg.Go(func() {
			<-start
			id := fmt.Sprintf("%s%d", prefix, i)
			_, err := newMonitor().RegisterGroup(ctx, service.QQModelMonitorRegistration{
				GroupID: id, Origin: "qq_official:GroupMessage:" + id,
			})
			errors <- err
		})
	}
	close(start)
	wg.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	_, err = svc.SaveConfig(ctx, before.Version, before.Groups)
	require.ErrorIs(t, err, service.ErrQQModelMonitorConflict)
	after, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.Len(t, after.Groups, len(before.Groups)+count)
}
