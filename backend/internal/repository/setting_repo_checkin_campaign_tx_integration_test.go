//go:build integration

package repository

import (
	"context"
	"sync"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type blockingCheckinCampaignTxRepository struct {
	service.SettingRepository
	inner        service.CheckinCampaignConfigTransactionRepository
	writeEntered chan struct{}
	releaseWrite chan struct{}
	once         sync.Once
}

func (r *blockingCheckinCampaignTxRepository) WithCheckinCampaignConfigTx(
	ctx context.Context,
	fn func(client *dbent.Client, repo service.SettingRepository) error,
) error {
	return r.inner.WithCheckinCampaignConfigTx(ctx, func(client *dbent.Client, repo service.SettingRepository) error {
		return fn(client, &blockingCheckinCampaignSettingRepository{
			SettingRepository: repo,
			parent:            r,
		})
	})
}

type blockingCheckinCampaignSettingRepository struct {
	service.SettingRepository
	parent *blockingCheckinCampaignTxRepository
}

func (r *blockingCheckinCampaignSettingRepository) SetMultiple(ctx context.Context, values map[string]string) error {
	if err := r.SettingRepository.SetMultiple(ctx, values); err != nil {
		return err
	}
	r.parent.once.Do(func() { close(r.parent.writeEntered) })
	select {
	case <-r.parent.releaseWrite:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestCheckinConfigSerializesConcurrentUpdates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	baseRepo := NewSettingRepository(integrationEntClient)
	txRepo, ok := baseRepo.(service.CheckinCampaignConfigTransactionRepository)
	require.True(t, ok)
	checkinService := service.NewCheckinService(integrationEntClient, nil, nil)

	settingKeys := []string{
		service.SettingKeyCheckinEnabled, service.SettingKeyCheckinWhitelist,
		service.SettingKeyCheckinMinTotalUsageUSD,
		service.SettingKeyCheckinMinTotalRechargeUSD,
		service.SettingKeyCheckinRewardConfig,
	}
	previous, err := baseRepo.GetMultiple(ctx, settingKeys)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		for _, key := range settingKeys {
			if value, exists := previous[key]; exists {
				_ = baseRepo.Set(cleanupCtx, key, value)
			} else {
				_ = baseRepo.Delete(cleanupCtx, key)
			}
		}
	})

	blockingRepo := &blockingCheckinCampaignTxRepository{
		SettingRepository: baseRepo,
		inner:             txRepo,
		writeEntered:      make(chan struct{}),
		releaseWrite:      make(chan struct{}),
	}
	checkinService.SetSettingRepository(blockingRepo)
	first := service.CheckinConfig{Enabled: true, MinTotalUsageUSD: 2}
	updateResult := make(chan error, 1)
	go func() {
		_, updateErr := checkinService.UpdateConfig(ctx, first)
		updateResult <- updateErr
	}()

	select {
	case <-blockingRepo.writeEntered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	secondResult := make(chan error, 1)
	go func() {
		_, err := checkinService.UpdateConfig(ctx, service.CheckinConfig{Enabled: true, MinTotalUsageUSD: 4})
		secondResult <- err
	}()
	select {
	case earlyErr := <-secondResult:
		t.Fatalf("concurrent configuration update escaped the advisory lock: %v", earlyErr)
	case <-time.After(250 * time.Millisecond):
	}

	close(blockingRepo.releaseWrite)
	require.NoError(t, <-updateResult)
	require.NoError(t, <-secondResult)
	storedConfig, err := checkinService.GetConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, 4.0, storedConfig.MinTotalUsageUSD)
}
