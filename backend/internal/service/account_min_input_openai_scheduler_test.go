package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestMinimumInputOpenAISchedulersSkipAccountBeforeAcquire(t *testing.T) {
	for _, advanced := range []bool{false, true} {
		for _, batch := range []bool{false, true} {
			t.Run(fmtSchedulerMode(advanced, batch), func(t *testing.T) {
				resetOpenAIAdvancedSchedulerSettingCacheForTest()
				t.Cleanup(resetOpenAIAdvancedSchedulerSettingCacheForTest)
				var acquired []int64
				accounts := []Account{
					{ID: 101, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, Extra: map[string]any{"min_input_tokens": 100}},
					{ID: 202, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 1},
				}
				cfg := &config.Config{}
				cfg.Gateway.Scheduling.LoadBatchEnabled = batch
				svc := &OpenAIGatewayService{
					accountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts},
					cache:       &schedulerTestGatewayCache{}, cfg: cfg,
					concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{acquiredIDs: &acquired}),
				}
				if advanced {
					svc.rateLimitService = newOpenAIAdvancedSchedulerRateLimitService("true")
				}
				ctx := WithAccountInputRequest(context.Background(), []byte(`{"input":"hi"}`))
				groupID := int64(1)
				selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
				require.NoError(t, err)
				require.Equal(t, int64(202), selection.Account.ID)
				require.NotContains(t, acquired, int64(101))
				if selection.ReleaseFunc != nil {
					selection.ReleaseFunc()
				}
			})
		}
	}
}

func fmtSchedulerMode(advanced, batch bool) string {
	if advanced {
		if batch {
			return "advanced_batch"
		}
		return "advanced"
	}
	if batch {
		return "legacy_batch"
	}
	return "legacy"
}

func TestMaximumInputOpenAISchedulersSkipAccountBeforeAcquire(t *testing.T) {
	for _, advanced := range []bool{false, true} {
		for _, batch := range []bool{false, true} {
			t.Run(fmtSchedulerMode(advanced, batch), func(t *testing.T) {
				resetOpenAIAdvancedSchedulerSettingCacheForTest()
				t.Cleanup(resetOpenAIAdvancedSchedulerSettingCacheForTest)
				var acquired []int64
				accounts := []Account{
					{ID: 101, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, Extra: map[string]any{"max_input_tokens": 2}},
					{ID: 202, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 1},
				}
				cfg := &config.Config{}
				cfg.Gateway.Scheduling.LoadBatchEnabled = batch
				svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts}, cache: &schedulerTestGatewayCache{}, cfg: cfg, concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{acquiredIDs: &acquired})}
				if advanced {
					svc.rateLimitService = newOpenAIAdvancedSchedulerRateLimitService("true")
				}
				ctx := WithAccountInputRequest(context.Background(), []byte(`{"input":"a long input with many words"}`))
				groupID := int64(1)
				selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
				require.NoError(t, err)
				require.Equal(t, int64(202), selection.Account.ID)
				require.NotContains(t, acquired, int64(101))
				if selection.ReleaseFunc != nil {
					selection.ReleaseFunc()
				}
			})
		}
	}
}
