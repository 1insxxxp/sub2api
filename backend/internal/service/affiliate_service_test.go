//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestAffiliateService_ResolveTierAwareRateCustomPriority(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{qualifiedCount: 10}
	settings := newAffiliateTierServiceSettingRepo()
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	rate := 50.0
	got, err := svc.ResolveTierAwareRate(context.Background(), &AffiliateSummary{UserID: 1, AffRebateRatePercent: &rate})
	require.NoError(t, err)
	require.Equal(t, 50.0, got)

	for _, dirty := range []float64{math.NaN(), math.Inf(1), -5, 250} {
		dirty := dirty
		got, err = svc.ResolveTierAwareRate(context.Background(), &AffiliateSummary{UserID: 1, AffRebateRatePercent: &dirty})
		require.NoError(t, err)
		require.Equal(t, 12.0, got, "dirty custom values must fall back to automatic silver rate")
	}

	got, err = svc.ResolveTierAwareRate(context.Background(), &AffiliateSummary{UserID: 1})
	require.NoError(t, err)
	require.Equal(t, 12.0, got, "clearing custom rate must restore automatic tier")
}

func TestAffiliateService_AdminListInviterSummariesUsesConfiguredQualificationAmount(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{
		inviterSummaries: []AffiliateInviterSummary{{InviterID: 42, InvitedCount: 3}},
	}
	settings := newAffiliateTierServiceSettingRepo()
	settings.values[SettingKeyAffiliateQualificationAmount] = "88"
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	startAt := time.Now().Add(-24 * time.Hour)
	endAt := time.Now()
	items, total, err := svc.AdminListInviterSummaries(context.Background(), AffiliateRecordFilter{
		Page: 1, PageSize: 20, StartAt: &startAt, EndAt: &endAt,
	})

	require.NoError(t, err)
	require.Equal(t, 88.0, repo.listSummaryThreshold)
	require.Nil(t, repo.listSummaryFilter.StartAt)
	require.Nil(t, repo.listSummaryFilter.EndAt)
	require.Equal(t, int64(1), total)
	require.Equal(t, int64(42), items[0].InviterID)
}

func TestAffiliateServiceResolveValidCode(t *testing.T) {
	newEnabledService := func(repo AffiliateRepository) *AffiliateService {
		settings := newAffiliateTierServiceSettingRepo()
		settings.values[SettingKeyAffiliateEnabled] = "true"
		return NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)
	}

	t.Run("normalizes a valid code without mutating affiliate state", func(t *testing.T) {
		repo := &affiliateTierServiceRepoStub{
			affiliateCodeSummary: &AffiliateSummary{UserID: 42, AffCode: "ABC123"},
		}

		code, err := newEnabledService(repo).ResolveValidCode(context.Background(), "  abc123  ")

		require.NoError(t, err)
		require.Equal(t, "ABC123", code)
		require.Equal(t, 1, repo.affiliateCodeLookupCalls)
		require.Equal(t, "ABC123", repo.lastAffiliateCodeLookup)
		require.Equal(t, 0, repo.ensureAffiliateCalls)
	})

	t.Run("rejects malformed code", func(t *testing.T) {
		repo := &affiliateTierServiceRepoStub{}

		_, err := newEnabledService(repo).ResolveValidCode(context.Background(), "not valid!")

		require.ErrorIs(t, err, ErrAffiliateCodeInvalid)
		require.Zero(t, repo.affiliateCodeLookupCalls)
	})

	t.Run("rejects unknown code", func(t *testing.T) {
		repo := &affiliateTierServiceRepoStub{affiliateCodeLookupErr: ErrAffiliateProfileNotFound}

		_, err := newEnabledService(repo).ResolveValidCode(context.Background(), "ABC123")

		require.ErrorIs(t, err, ErrAffiliateCodeInvalid)
	})

	t.Run("rejects when affiliate feature is disabled", func(t *testing.T) {
		settings := newAffiliateTierServiceSettingRepo()
		settings.values[SettingKeyAffiliateEnabled] = "false"
		repo := &affiliateTierServiceRepoStub{affiliateCodeSummary: &AffiliateSummary{UserID: 42}}
		svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

		_, err := svc.ResolveValidCode(context.Background(), "ABC123")

		require.ErrorIs(t, err, ErrAffiliateCodeInvalid)
		require.Zero(t, repo.affiliateCodeLookupCalls)
	})

	t.Run("returns unavailable without repository", func(t *testing.T) {
		_, err := newEnabledService(nil).ResolveValidCode(context.Background(), "ABC123")

		require.Error(t, err)
		require.Contains(t, err.Error(), "affiliate service unavailable")
	})
}

func TestAffiliateService_TierSnapshotBoundaries(t *testing.T) {
	tests := []struct {
		count     int
		level     AffiliateTier
		rate      float64
		next      int
		remaining int
	}{
		{0, AffiliateTierStandard, 8, 3, 3},
		{2, AffiliateTierStandard, 8, 3, 1},
		{3, AffiliateTierBronze, 10, 10, 7},
		{9, AffiliateTierBronze, 10, 10, 1},
		{10, AffiliateTierSilver, 12, 30, 20},
		{29, AffiliateTierSilver, 12, 30, 1},
		{30, AffiliateTierGold, 15, 0, 0},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.count), func(t *testing.T) {
			repo := &affiliateTierServiceRepoStub{qualifiedCount: tt.count}
			svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)
			snapshot, err := svc.ResolveAffiliateTierSnapshot(context.Background(), 42)
			require.NoError(t, err)
			require.Equal(t, tt.level, snapshot.Level)
			require.Equal(t, tt.rate, snapshot.AutomaticRatePercent)
			require.Equal(t, tt.count, snapshot.QualifiedInviteeCount)
			require.Equal(t, tt.next, snapshot.NextTierThreshold)
			require.Equal(t, tt.remaining, snapshot.RemainingToNextTier)
			require.Equal(t, 50.0, repo.countThreshold)
		})
	}
}

func TestAffiliateService_TierStrictConfigErrorPropagates(t *testing.T) {
	wantErr := errors.New("settings unavailable")
	settings := newAffiliateTierServiceSettingRepo()
	settings.getMultipleErr = wantErr
	svc := NewAffiliateService(&affiliateTierServiceRepoStub{}, NewSettingService(settings, nil), nil, nil)

	_, err := svc.ResolveAffiliateTierSnapshot(context.Background(), 42)
	require.ErrorIs(t, err, wantErr)
}

func TestAffiliateService_ClaimRewardCreatesSubscriptionRedeemCode(t *testing.T) {
	groupID := int64(9)
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 3,
		rewardRules: []AffiliateRewardRule{{
			ID:                        7,
			Name:                      "3 人首充奖励",
			Enabled:                   true,
			RequiredQualifiedInvitees: 3,
			RewardType:                AffiliateRewardTypeSubscription,
			GroupID:                   &groupID,
			ValidityDays:              30,
			RedeemExpiresInDays:       14,
		}},
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	result, err := svc.ClaimAffiliateReward(context.Background(), 42, 7)

	require.NoError(t, err)
	require.Equal(t, int64(7), result.RuleID)
	require.Equal(t, "REWARD-CODE-1", result.Code)
	require.Len(t, repo.createdRewardCodes, 1)
	require.Equal(t, RedeemTypeSubscription, repo.createdRewardCodes[0].Type)
	require.Equal(t, groupID, *repo.createdRewardCodes[0].GroupID)
	require.Equal(t, 30, repo.createdRewardCodes[0].ValidityDays)
	require.Equal(t, int64(7), repo.createdRewardClaims[0].RuleID)
	require.Equal(t, 3, repo.createdRewardClaims[0].QualifiedInviteeCountSnapshot)
}

func TestAffiliateService_ClaimRewardRejectsBeforeThreshold(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 2,
		rewardRules: []AffiliateRewardRule{{
			ID:                        7,
			Name:                      "3 人首充奖励",
			Enabled:                   true,
			RequiredQualifiedInvitees: 3,
			RewardType:                AffiliateRewardTypeBalance,
			BalanceValue:              10,
		}},
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	_, err := svc.ClaimAffiliateReward(context.Background(), 42, 7)

	require.ErrorIs(t, err, ErrAffiliateRewardNotQualified)
	require.Empty(t, repo.createdRewardCodes)
	require.Empty(t, repo.createdRewardClaims)
}

func TestAffiliateService_RewardDeadline(t *testing.T) {
	for _, tc := range []struct {
		name, deadline string
		expectError    bool
	}{
		{"expired", time.Now().Add(-time.Hour).Format(time.RFC3339), true},
		{"future", time.Now().Add(time.Hour).Format(time.RFC3339), false},
		{"unlimited", "", false},
		{"invalid", "invalid", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &affiliateTierServiceRepoStub{
				qualifiedCount: 3,
				rewardRules: []AffiliateRewardRule{{ID: 7, Name: "bonus", Enabled: true,
					RequiredQualifiedInvitees: 3, RewardType: AffiliateRewardTypeBalance, BalanceValue: 10}},
			}
			settings := newAffiliateTierServiceSettingRepo()
			settings.values[SettingKeyAffiliateRewardsExpiresAt] = tc.deadline
			svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)
			_, err := svc.ClaimAffiliateReward(context.Background(), 42, 7)
			if tc.expectError {
				require.Error(t, err)
				require.Empty(t, repo.createdRewardCodes)
			} else {
				require.NoError(t, err)
				require.Len(t, repo.createdRewardCodes, 1)
			}
			if tc.name == "expired" {
				require.ErrorIs(t, err, ErrAffiliateRewardExpired)
				deadline, err := svc.affiliateRewardsDeadline(context.Background())
				require.NoError(t, err)
				progress, err := svc.buildAffiliateRewardProgress(context.Background(), 42, 3, deadline)
				require.NoError(t, err)
				require.Empty(t, progress)
			}
			detail, err := svc.GetAffiliateDetail(context.Background(), 42)
			if tc.name == "invalid" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.WithinDuration(t, time.Now(), detail.ServerTime, time.Second)
			if tc.deadline == "" {
				require.Nil(t, detail.RewardsExpiresAt)
			} else {
				require.Equal(t, tc.deadline, detail.RewardsExpiresAt.Format(time.RFC3339))
			}
			if tc.name == "expired" {
				require.Empty(t, detail.Rewards)
			} else {
				require.Len(t, detail.Rewards, 1)
			}
		})
	}
}

func TestSettingService_AffiliateRewardsDeadlineDefaultsWhenUnset(t *testing.T) {
	settings := NewSettingService(newAffiliateTierServiceSettingRepo(), nil)
	deadline, err := settings.GetAffiliateRewardsExpiresAt(context.Background())
	require.NoError(t, err)
	require.NotNil(t, deadline)
	require.Equal(t, "2026-12-31T16:00:00Z", deadline.UTC().Format(time.RFC3339))
}

func TestAffiliateService_RewardDeadlineReadFailureBlocksClaim(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	settings.getValueErr = errors.New("settings unavailable")
	repo := &affiliateTierServiceRepoStub{}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)
	_, err := svc.ClaimAffiliateReward(context.Background(), 42, 7)
	require.ErrorIs(t, err, settings.getValueErr)
	require.Empty(t, repo.createdRewardCodes)
}

func TestAffiliateService_QualificationReconcileMarkerClearsOnlyAfterSuccess(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		settings := newAffiliateTierServiceSettingRepo()
		repo := &affiliateTierServiceRepoStub{qualifiedCount: 3, reconcileRequired: true, generation: 1}
		svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

		err := svc.ReconcilePendingAffiliateQualifications(context.Background())
		require.NoError(t, err)
		require.Equal(t, 1, repo.reconcileCalls)
		snapshot, snapshotErr := repo.ReadReconcilePendingSnapshot(context.Background())
		require.NoError(t, snapshotErr)
		require.False(t, snapshot.Required)
		require.Equal(t, int64(1), snapshot.Generation)
		require.True(t, repo.reconcileFinished)
	})

	t.Run("failure", func(t *testing.T) {
		settings := newAffiliateTierServiceSettingRepo()
		wantErr := errors.New("reconcile failed")
		repo := &affiliateTierServiceRepoStub{reconcileErr: wantErr, reconcileRequired: true, generation: 1}
		svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

		err := svc.ReconcilePendingAffiliateQualifications(context.Background())
		require.ErrorIs(t, err, wantErr)
		snapshot, snapshotErr := repo.ReadReconcilePendingSnapshot(context.Background())
		require.NoError(t, snapshotErr)
		require.True(t, snapshot.Required)
		require.Equal(t, int64(2), snapshot.Generation)
	})

	t.Run("marker clear failure", func(t *testing.T) {
		settings := newAffiliateTierServiceSettingRepo()
		wantErr := errors.New("generation clear failed")
		repo := &affiliateTierServiceRepoStub{reconcileRequired: true, generation: 1, clearReconcileErr: wantErr}
		svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

		err := svc.ReconcilePendingAffiliateQualifications(context.Background())
		require.ErrorIs(t, err, wantErr)
		require.Equal(t, 1, repo.reconcileCalls)
		require.True(t, repo.reconcileRequired)
		require.Equal(t, int64(2), repo.generation)
	})
}

func TestAffiliateService_QualificationReconcileDrainsDirtyBeforeGlobalMarker(t *testing.T) {
	event := AffiliateQualificationDirtyEvent{
		OrderID:     "42",
		UserID:      7,
		OrderStatus: OrderStatusCompleted,
		EventType:   "payment_completed",
		Detail:      `{"userID":7,"orderStatus":"COMPLETED","eventType":"payment_completed"}`,
	}
	repo := &affiliateTierServiceRepoStub{dirtyEvents: []AffiliateQualificationDirtyEvent{event}}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.NoError(t, err)
	require.Empty(t, repo.dirtyEvents)
	require.Equal(t, []AffiliateQualificationDirtyEvent{event}, repo.deletedDirtyEvents)
	require.False(t, repo.reconcileRequired)
	require.Zero(t, repo.generation)
}

func TestAffiliateService_QualificationReconcileRetainsFailedDirtyEvent(t *testing.T) {
	event := AffiliateQualificationDirtyEvent{
		OrderID:     "43",
		UserID:      8,
		OrderStatus: OrderStatusRefunded,
		EventType:   "refund_completed",
		Detail:      `{"userID":8,"orderStatus":"REFUNDED","eventType":"refund_completed"}`,
	}
	repo := &affiliateTierServiceRepoStub{
		dirtyEvents:         []AffiliateQualificationDirtyEvent{event},
		reconcileInviteeErr: errors.New("qualification unavailable"),
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.ErrorContains(t, err, "qualification unavailable")
	require.Equal(t, []AffiliateQualificationDirtyEvent{event}, repo.dirtyEvents)
	require.Empty(t, repo.deletedDirtyEvents)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_DirtyEventSuccessDoesNotClearGlobalMarker(t *testing.T) {
	event := AffiliateQualificationDirtyEvent{
		OrderID:     "44",
		UserID:      9,
		OrderStatus: OrderStatusPartiallyRefunded,
		EventType:   "refund_completed",
		Detail:      `{"userID":9,"orderStatus":"PARTIALLY_REFUNDED","eventType":"refund_completed"}`,
	}
	repo := &affiliateTierServiceRepoStub{
		dirtyEvents:       []AffiliateQualificationDirtyEvent{event},
		reconcileRequired: true,
		generation:        10,
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcileAffiliateQualificationDirtyEvent(context.Background(), event)

	require.NoError(t, err)
	require.Empty(t, repo.dirtyEvents)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(10), repo.generation)
}

func TestAffiliateService_PoisonDirtyEventIsDeadLetteredAndBatchContinues(t *testing.T) {
	bad := AffiliateQualificationDirtyEvent{
		OrderID:    "45",
		Detail:     "{not-json",
		ParseError: "invalid JSON: unexpected end of JSON input",
	}
	good := AffiliateQualificationDirtyEvent{
		OrderID:     "46",
		UserID:      10,
		OrderStatus: OrderStatusCompleted,
		EventType:   "payment_completed",
		Detail:      `{"userID":10,"orderStatus":"COMPLETED","eventType":"payment_completed"}`,
	}
	repo := &affiliateTierServiceRepoStub{
		dirtyEvents:       []AffiliateQualificationDirtyEvent{bad, good},
		reconcileRequired: false,
		generation:        0,
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.NoError(t, err)
	require.Len(t, repo.failedDirtyEvents, 1)
	require.Equal(t, bad.OrderID, repo.failedDirtyEvents[0].OrderID)
	require.Empty(t, repo.dirtyEvents)
	require.Equal(t, 1, repo.reconcileInviteeCalls, "the good event must be reconciled")
	require.Equal(t, 1, repo.reconcileCalls, "full reconciliation must still run")
	require.Equal(t, int64(1), repo.generation)
	require.False(t, repo.reconcileRequired, "full reconciliation must continue after dead-lettering poison data")
}

func TestAffiliateService_PoisonDirtyEventKeepsOriginalWhenMarkerFails(t *testing.T) {
	bad := AffiliateQualificationDirtyEvent{
		OrderID:    "47",
		Detail:     "{not-json",
		ParseError: "invalid JSON",
	}
	repo := &affiliateTierServiceRepoStub{
		dirtyEvents:      []AffiliateQualificationDirtyEvent{bad},
		markReconcileErr: errors.New("marker unavailable"),
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.ErrorContains(t, err, "marker unavailable")
	require.Equal(t, []AffiliateQualificationDirtyEvent{bad}, repo.dirtyEvents)
	require.Empty(t, repo.failedDirtyEvents)
	require.Zero(t, repo.reconcileCalls)
}

func TestAffiliateService_QualificationReconcileRejectsTransactionContext(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)
	txCtx := dbent.NewTxContext(context.Background(), &dbent.Tx{})

	err := svc.ReconcilePendingAffiliateQualifications(txCtx)

	require.Error(t, err)
	require.Contains(t, err.Error(), "transaction")
	require.Equal(t, 0, repo.reconcileCallCount())
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_AccrueKeepsFlatRateWithoutPendingReconcile(t *testing.T) {
	inviterID := int64(42)
	settings := &affiliateTierServiceSettingRepo{values: map[string]string{
		SettingKeyAffiliateEnabled:               "true",
		SettingKeyAffiliateRebateRate:            "15",
		SettingKeyAffiliateTierReconcileRequired: "true",
	}}
	repo := &affiliateTierServiceRepoStub{
		inviteeSummary: &AffiliateSummary{UserID: 7, InviterID: &inviterID},
		inviterSummary: &AffiliateSummary{UserID: inviterID},
	}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	rebate, err := svc.AccrueInviteRebateForOrder(context.Background(), 7, 100, nil)

	require.NoError(t, err)
	require.Equal(t, 15.0, rebate)
	require.Equal(t, 15.0, repo.accruedAmount)
	require.Equal(t, 0, repo.reconcileCallCount(), "legacy accrue must not consume pending tier reconcile")
	require.Equal(t, 0, repo.countCallCount(), "legacy accrue must not resolve an automatic tier")
	require.Equal(t, "true", settings.values[SettingKeyAffiliateTierReconcileRequired])
}

func TestAffiliateService_TierAwareAccrueUsesResolvedTierRate(t *testing.T) {
	inviterID := int64(42)
	settings := &affiliateTierServiceSettingRepo{values: map[string]string{
		SettingKeyAffiliateEnabled:             "true",
		SettingKeyAffiliateQualificationAmount: "50",
		SettingKeyAffiliateBronzeInvitees:      "3",
		SettingKeyAffiliateBronzeRate:          "10",
		SettingKeyAffiliateSilverInvitees:      "10",
		SettingKeyAffiliateSilverRate:          "12",
		SettingKeyAffiliateGoldInvitees:        "30",
		SettingKeyAffiliateGoldRate:            "15",
	}}
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 10,
		inviteeSummary: &AffiliateSummary{UserID: 7, InviterID: &inviterID},
		inviterSummary: &AffiliateSummary{UserID: inviterID},
	}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	rebate, err := svc.AccrueTierAwareInviteRebateForOrder(context.Background(), 7, 100, nil)

	require.NoError(t, err)
	require.Equal(t, 12.0, rebate)
	require.Equal(t, 12.0, repo.accruedAmount)
	require.Equal(t, 1, repo.countCallCount())
}

func TestAffiliateService_ReconcileInviteeFailureKeepsRecoveryMarker(t *testing.T) {
	wantErr := errors.New("invitee reconcile failed")
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{reconcileInviteeErr: wantErr}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	err := svc.ReconcileInviteeQualification(context.Background(), 7)

	require.ErrorIs(t, err, wantErr)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_StrictTierFailureSetsRecoveryMarker(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	settings.getMultipleErr = errors.New("tier settings unavailable")
	repo := &affiliateTierServiceRepoStub{}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	err := svc.ReconcileInviteeQualification(context.Background(), 7)

	require.Error(t, err)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_ReconcilePendingBusyReturnsStableError(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{advisoryLockHeld: true, reconcileRequired: true, generation: 1}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.ErrorIs(t, err, ErrAffiliateQualificationReconcileBusy)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_ReconcilePendingDoesNotClearConcurrentGeneration(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{reconcileRequired: true, generation: 10}
	repo.duringReconcile = func() {
		repo.mu.Lock()
		repo.generation++
		repo.reconcileRequired = true
		repo.mu.Unlock()
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.ErrorIs(t, err, ErrAffiliateQualificationReconcileStale)
	snapshot, snapshotErr := repo.ReadReconcilePendingSnapshot(context.Background())
	require.NoError(t, snapshotErr)
	require.True(t, snapshot.Required)
	require.Equal(t, int64(11), snapshot.Generation)
}

func TestAffiliateService_PendingMarkerReadFailureSetsRecoveryMarker(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{readSnapshotErr: errors.New("snapshot read failed")}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	err := svc.ReconcilePendingAffiliateQualifications(context.Background())

	require.Error(t, err)
	require.True(t, repo.reconcileRequired)
	require.Equal(t, int64(1), repo.generation)
}

func TestAffiliateService_LegacyRateRemainsFlatCustomCompatible(t *testing.T) {
	settings := &affiliateTierServiceSettingRepo{values: map[string]string{
		SettingKeyAffiliateRebateRate: "15",
	}}
	repo := &affiliateTierServiceRepoStub{qualifiedCount: 30}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	custom := 50.0
	require.Equal(t, 50.0, svc.resolveRebateRatePercent(context.Background(), &AffiliateSummary{AffRebateRatePercent: &custom}))
	dirty := math.NaN()
	require.Equal(t, 15.0, svc.resolveRebateRatePercent(context.Background(), &AffiliateSummary{AffRebateRatePercent: &dirty}))
	tooHigh := 250.0
	require.Equal(t, AffiliateRebateRateMax, svc.resolveRebateRatePercent(context.Background(), &AffiliateSummary{AffRebateRatePercent: &tooHigh}))
	require.Equal(t, 0, repo.countCallCount())
}

func TestAffiliateDetailJSONExposesTierProgressWithoutInternalRecoveryFields(t *testing.T) {
	customRate := 18.0
	qualifiedAt := time.Now()
	payload, err := json.Marshal(AffiliateDetail{
		AffQuota:                   12,
		AffFrozenQuota:             3,
		AffHistoryQuota:            45,
		AutomaticLevel:             AffiliateTierBronze,
		AutomaticRebateRatePercent: 10,
		EffectiveRebateRatePercent: 18,
		HasCustomRebateRate:        true,
		CustomRebateRatePercent:    &customRate,
		QualifiedInviteeCount:      3,
		QualificationAmount:        50,
		RebateFreezeHours:          12,
		RebateDurationDays:         30,
		RebatePerInviteeCap:        200,
		NextLevelInviteeThreshold:  affiliateIntPtr(10),
		RemainingQualifiedInvitees: 7,
		Tiers:                      []AffiliateTierDefinition{{Level: AffiliateTierStandard, MinQualifiedInvitees: 0, RatePercent: 8}},
		Invitees: []AffiliateInvitee{{
			UserID:                  1,
			Username:                "Private Customer synthetic-owner@example.test",
			TotalRebate:             30,
			QualifyingPaymentAmount: 500,
			Qualified:               true,
			QualifiedAt:             &qualifiedAt,
		}},
	})
	require.NoError(t, err)
	require.Contains(t, string(payload), `"automatic_level":"bronze"`)
	require.Contains(t, string(payload), `"custom_rebate_rate_percent":18`)
	require.Contains(t, string(payload), `"aff_quota":12`)
	require.Contains(t, string(payload), `"aff_frozen_quota":3`)
	require.Contains(t, string(payload), `"aff_history_quota":45`)
	require.NotContains(t, string(payload), `"qualifying_payment_amount"`)
	require.NotContains(t, string(payload), `"total_rebate"`)
	require.NotContains(t, string(payload), `"username"`)
	require.NotContains(t, string(payload), "Private Customer")
	require.NotContains(t, string(payload), "synthetic-owner@example.test")
	require.Contains(t, string(payload), `"rebate_freeze_hours":12`)
	require.Contains(t, string(payload), `"rebate_duration_days":30`)
	require.Contains(t, string(payload), `"rebate_per_invitee_cap":200`)
	require.Contains(t, string(payload), `"qualified":true`)
	require.Contains(t, string(payload), `"qualified_at"`)
	require.NotContains(t, string(payload), "generation")
	require.NotContains(t, string(payload), "marker")
	require.NotContains(t, string(payload), "outbox")

	qualificationPayload, err := json.Marshal(AffiliateQualification{
		InviteeUserID:           1,
		QualifyingPaymentAmount: 50,
		QualifiedAt:             &qualifiedAt,
	})
	require.NoError(t, err)
	require.Equal(t, `{}`, string(qualificationPayload))
}

func TestAffiliateAdminRecordsJSONRetainsFinancialAmounts(t *testing.T) {
	orderAmount, payAmount := 500.0, 48.0
	tests := []struct {
		name    string
		record  any
		amounts map[string]float64
	}{
		{
			name:    "invite record",
			record:  AffiliateInviteRecord{QualifyingPaymentAmount: 500, TotalRebate: 30},
			amounts: map[string]float64{"qualifying_payment_amount": 500, "total_rebate": 30},
		},
		{
			name:    "rebate record",
			record:  AffiliateRebateRecord{OrderAmount: &orderAmount, PayAmount: &payAmount, RebateAmount: 30},
			amounts: map[string]float64{"order_amount": 500, "pay_amount": 48, "rebate_amount": 30},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload, err := json.Marshal(tt.record)
			require.NoError(t, err)
			var decoded map[string]any
			require.NoError(t, json.Unmarshal(payload, &decoded))
			for key, amount := range tt.amounts {
				require.Equal(t, amount, decoded[key])
			}
		})
	}
}

func TestAffiliateService_GetDetailRequiresStrictTierConfig(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	settings.getMultipleErr = errors.New("tier settings unavailable")
	repo := &affiliateTierServiceRepoStub{}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	detail, err := svc.GetAffiliateDetail(context.Background(), 42)

	require.ErrorContains(t, err, "tier settings unavailable")
	require.Nil(t, detail)
	require.Equal(t, 0, repo.countCallCount())
}

func TestAffiliateService_GetDetailSeparatesAutomaticAndCustomRates(t *testing.T) {
	customRate := 18.0
	qualifiedAt := time.Now()
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 3,
		inviterSummary: &AffiliateSummary{UserID: 42, AffCode: "ALICE", AffRebateRatePercent: &customRate},
		invitees: []AffiliateInvitee{
			{UserID: 49, Email: "first@example.com", QualifyingPaymentAmount: 49},
			{UserID: 50, Email: "second@example.com", QualifyingPaymentAmount: 50, QualifiedAt: &qualifiedAt},
		},
	}
	settings := newAffiliateTierServiceSettingRepo()
	settings.values[SettingKeyAffiliateRebateFreezeHours] = "12"
	settings.values[SettingKeyAffiliateRebateDurationDays] = "30"
	settings.values[SettingKeyAffiliateRebatePerInviteeCap] = "200"
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	detail, err := svc.GetAffiliateDetail(context.Background(), 42)

	require.NoError(t, err)
	require.Equal(t, AffiliateTierBronze, detail.AutomaticLevel)
	require.Equal(t, 10.0, detail.AutomaticRebateRatePercent)
	require.Equal(t, 18.0, detail.EffectiveRebateRatePercent)
	require.True(t, detail.HasCustomRebateRate)
	require.Equal(t, &customRate, detail.CustomRebateRatePercent)
	require.Equal(t, 12, detail.RebateFreezeHours)
	require.Equal(t, 30, detail.RebateDurationDays)
	require.Equal(t, 200.0, detail.RebatePerInviteeCap)
	require.Equal(t, 3, detail.QualifiedInviteeCount)
	require.Equal(t, 50.0, detail.QualificationAmount)
	require.Equal(t, affiliateIntPtr(10), detail.NextLevelInviteeThreshold)
	require.Equal(t, 7, detail.RemainingQualifiedInvitees)
	require.Len(t, detail.Tiers, 4)
	require.False(t, detail.Invitees[0].Qualified)
	require.True(t, detail.Invitees[1].Qualified)
	require.Equal(t, "f***@e***.com", detail.Invitees[0].Email)
	require.Equal(t, 50.0, repo.listInviteesThreshold)
}

func TestAffiliateService_GetDetailZeroAndGoldNextThresholdsAreNullable(t *testing.T) {
	settings := NewSettingService(newAffiliateTierServiceSettingRepo(), nil)
	for _, tc := range []struct {
		name           string
		qualifiedCount int
		wantLevel      AffiliateTier
		wantNext       *int
	}{
		{name: "zero", qualifiedCount: 0, wantLevel: AffiliateTierStandard, wantNext: affiliateIntPtr(3)},
		{name: "gold", qualifiedCount: 30, wantLevel: AffiliateTierGold, wantNext: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &affiliateTierServiceRepoStub{qualifiedCount: tc.qualifiedCount, inviterSummary: &AffiliateSummary{UserID: 42}}
			detail, err := NewAffiliateService(repo, settings, nil, nil).GetAffiliateDetail(context.Background(), 42)
			require.NoError(t, err)
			require.Equal(t, tc.wantLevel, detail.AutomaticLevel)
			require.Equal(t, tc.wantNext, detail.NextLevelInviteeThreshold)
			require.Equal(t, detail.AutomaticRebateRatePercent, detail.EffectiveRebateRatePercent)
			require.False(t, detail.HasCustomRebateRate)
			require.Nil(t, detail.CustomRebateRatePercent)
			if tc.wantNext == nil {
				payload, marshalErr := json.Marshal(detail)
				require.NoError(t, marshalErr)
				require.Contains(t, string(payload), `"next_level_invitee_threshold":null`)
			}
		})
	}
}

func TestAffiliateService_GetDetailIgnoresPendingRecoveryFailure(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{
		inviterSummary:  &AffiliateSummary{UserID: 42},
		readSnapshotErr: errors.New("recovery unavailable"),
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	detail, err := svc.GetAffiliateDetail(context.Background(), 42)

	require.NoError(t, err)
	require.NotNil(t, detail)
	require.Equal(t, AffiliateTierStandard, detail.AutomaticLevel)
}

func TestAffiliateService_AdminOverviewAndInviteRecordsExposeTierProgress(t *testing.T) {
	customRate := 18.0
	qualifiedAt := time.Now()
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 3,
		overview:       &AffiliateUserOverview{UserID: 42, CustomRebateRatePercent: &customRate},
		inviteRecords:  []AffiliateInviteRecord{{InviterID: 42, InviteeID: 9, QualifyingPaymentAmount: 50, QualifiedAt: &qualifiedAt}},
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	overview, err := svc.AdminGetUserOverview(context.Background(), 42)
	require.NoError(t, err)
	require.Equal(t, AffiliateTierBronze, overview.AutomaticLevel)
	require.Equal(t, 10.0, overview.AutomaticRebateRatePercent)
	require.Equal(t, 18.0, overview.EffectiveRebateRatePercent)
	require.Equal(t, &customRate, overview.CustomRebateRatePercent)
	require.Equal(t, affiliateIntPtr(10), overview.NextLevelInviteeThreshold)

	records, _, err := svc.AdminListInviteRecords(context.Background(), AffiliateRecordFilter{})
	require.NoError(t, err)
	require.True(t, records[0].Qualified)
	require.Equal(t, 50.0, repo.listRecordsThreshold)
	require.Zero(t, repo.reconcileInviterCalls)
	require.Zero(t, repo.reconcileInvitersCalls)
}

func TestAffiliateService_AdminInviteRecordsIncludeInviterTierFields(t *testing.T) {
	customRate := 18.0
	repo := &affiliateTierServiceRepoStub{
		inviteRecords: []AffiliateInviteRecord{{
			InviterID:               42,
			InviteeID:               9,
			InvitedCount:            12,
			QualifiedInviteeCount:   10,
			CustomRebateRatePercent: &customRate,
		}},
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	records, _, err := svc.AdminListInviteRecords(context.Background(), AffiliateRecordFilter{})

	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, 12, records[0].InvitedCount)
	require.Equal(t, 10, records[0].QualifiedInviteeCount)
	require.Equal(t, AffiliateTierSilver, records[0].AutomaticLevel)
	require.Equal(t, 12.0, records[0].AutomaticRebateRatePercent)
	require.Equal(t, &customRate, records[0].CustomRebateRatePercent)
	require.Equal(t, 18.0, records[0].EffectiveRebateRatePercent)
}

func TestAffiliateService_UserDetailDoesNotReconcileOnRead(t *testing.T) {
	for _, tc := range []struct {
		name            string
		threshold       string
		amount          float64
		projectedAt     *time.Time
		wantQualified   bool
		wantQualifiedAt bool
	}{
		{name: "lower threshold qualifies 49", threshold: "40", amount: 49, projectedAt: affiliateTimePtr(time.Now()), wantQualified: true, wantQualifiedAt: true},
		{name: "raise threshold disqualifies 50", threshold: "60", amount: 50, wantQualified: false, wantQualifiedAt: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := newAffiliateTierServiceSettingRepo()
			settings.values[SettingKeyAffiliateQualificationAmount] = tc.threshold
			repo := &affiliateTierServiceRepoStub{
				inviterSummary: &AffiliateSummary{UserID: 42},
				invitees:       []AffiliateInvitee{{UserID: 9, QualifyingPaymentAmount: tc.amount, QualifiedAt: tc.projectedAt}},
			}

			detail, err := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil).GetAffiliateDetail(context.Background(), 42)

			require.NoError(t, err)
			require.Equal(t, tc.wantQualified, detail.Invitees[0].Qualified)
			require.Equal(t, tc.wantQualifiedAt, detail.Invitees[0].QualifiedAt != nil)
			require.Zero(t, repo.reconcileInviterCalls)
		})
	}
}

func TestAffiliateService_AdminRecordsDoNotReconcileOnRead(t *testing.T) {
	for _, tc := range []struct {
		name            string
		threshold       string
		amount          float64
		projectedAt     *time.Time
		wantQualified   bool
		wantQualifiedAt bool
	}{
		{name: "lower threshold qualifies 49", threshold: "40", amount: 49, projectedAt: affiliateTimePtr(time.Now()), wantQualified: true, wantQualifiedAt: true},
		{name: "raise threshold disqualifies 50", threshold: "60", amount: 50, wantQualified: false, wantQualifiedAt: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := newAffiliateTierServiceSettingRepo()
			settings.values[SettingKeyAffiliateQualificationAmount] = tc.threshold
			repo := &affiliateTierServiceRepoStub{
				inviteRecords: []AffiliateInviteRecord{{InviterID: 42, InviteeID: 9, QualifyingPaymentAmount: tc.amount, QualifiedAt: tc.projectedAt}},
			}

			records, _, err := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil).AdminListInviteRecords(context.Background(), AffiliateRecordFilter{})

			require.NoError(t, err)
			require.Equal(t, tc.wantQualified, records[0].Qualified)
			require.Equal(t, tc.wantQualifiedAt, records[0].QualifiedAt != nil)
			require.Zero(t, repo.reconcileInvitersCalls)
			require.Equal(t, 1, repo.listRecordsCalls)
		})
	}
}

func affiliateTimePtr(value time.Time) *time.Time { return &value }

func TestAffiliateService_AdminOverviewWithoutCustomRateUsesAutomaticTier(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{
		qualifiedCount: 3,
		overview:       &AffiliateUserOverview{UserID: 42},
	}
	svc := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)

	overview, err := svc.AdminGetUserOverview(context.Background(), 42)

	require.NoError(t, err)
	require.Equal(t, AffiliateTierBronze, overview.AutomaticLevel)
	require.Equal(t, 10.0, overview.AutomaticRebateRatePercent)
	require.Equal(t, 10.0, overview.EffectiveRebateRatePercent)
	require.Equal(t, 10.0, overview.RebateRatePercent)
	require.False(t, overview.HasCustomRebateRate)
	require.Nil(t, overview.CustomRebateRatePercent)
}

func affiliateIntPtr(value int) *int { return &value }

func TestAffiliateService_QualificationReconcileMarkerConcurrentReadsSingleRun(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{reconcileStarted: make(chan struct{}), releaseReconcile: make(chan struct{}), reconcileRequired: true, generation: 1}
	svc := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	const readers = 8
	errs := make(chan error, readers)
	for i := 0; i < readers; i++ {
		go func() {
			err := svc.ReconcilePendingAffiliateQualifications(context.Background())
			errs <- err
		}()
	}
	<-repo.reconcileStarted
	close(repo.releaseReconcile)
	for i := 0; i < readers; i++ {
		err := <-errs
		require.True(t, err == nil || errors.Is(err, ErrAffiliateQualificationReconcileBusy))
	}
	require.Equal(t, 1, repo.reconcileCallCount())
}

func TestAffiliateService_QualificationReconcileDatabaseLockCoordinatesInstances(t *testing.T) {
	settings := newAffiliateTierServiceSettingRepo()
	repo := &affiliateTierServiceRepoStub{reconcileStarted: make(chan struct{}), releaseReconcile: make(chan struct{}), reconcileRequired: true, generation: 1}
	first := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)
	second := NewAffiliateService(repo, NewSettingService(settings, nil), nil, nil)

	firstErr := make(chan error, 1)
	go func() { firstErr <- first.ReconcilePendingAffiliateQualifications(context.Background()) }()
	<-repo.reconcileStarted

	secondErr := second.ReconcilePendingAffiliateQualifications(context.Background())
	callsWhileLocked := repo.reconcileCallCount()
	snapshotWhileLocked, snapshotErr := repo.ReadReconcilePendingSnapshot(context.Background())

	require.ErrorIs(t, secondErr, ErrAffiliateQualificationReconcileBusy)
	require.NoError(t, snapshotErr)
	require.True(t, snapshotWhileLocked.Required, "lock loser must not clear marker")
	require.Equal(t, 1, callsWhileLocked)
	close(repo.releaseReconcile)
	require.NoError(t, <-firstErr)
	finalSnapshot, snapshotErr := repo.ReadReconcilePendingSnapshot(context.Background())
	require.NoError(t, snapshotErr)
	require.False(t, finalSnapshot.Required)
}

type affiliateTierServiceRepoStub struct {
	AffiliateRepository
	mu                       sync.Mutex
	qualifiedCount           int
	countThreshold           float64
	reconcileCalls           int
	reconcileErr             error
	reconcileInviteeErr      error
	reconcileInviteeCalls    int
	reconcileStarted         chan struct{}
	releaseReconcile         chan struct{}
	reconcileFinished        bool
	countCalls               int
	inviteeSummary           *AffiliateSummary
	inviterSummary           *AffiliateSummary
	accruedAmount            float64
	accruedRechargeID        int64
	advisoryLockHeld         bool
	reconcileRequired        bool
	generation               int64
	duringReconcile          func()
	markReconcileErr         error
	readSnapshotErr          error
	clearReconcileErr        error
	dirtyEvents              []AffiliateQualificationDirtyEvent
	deletedDirtyEvents       []AffiliateQualificationDirtyEvent
	failedDirtyEvents        []AffiliateQualificationDirtyEvent
	invitees                 []AffiliateInvitee
	listInviteesThreshold    float64
	overview                 *AffiliateUserOverview
	inviteRecords            []AffiliateInviteRecord
	inviterSummaries         []AffiliateInviterSummary
	listRecordsThreshold     float64
	listSummaryThreshold     float64
	listSummaryFilter        AffiliateRecordFilter
	listRecordsCalls         int
	reconcileInviterCalls    int
	reconcileInviteesCalls   int
	reconcileInvitersCalls   int
	reconcileInviter         func(threshold float64)
	reconcileInvitees        func(userIDs []int64, threshold float64)
	rewardRules              []AffiliateRewardRule
	rewardClaims             []AffiliateRewardClaim
	createdRewardCodes       []RedeemCode
	createdRewardClaims      []AffiliateRewardClaim
	affiliateCodeSummary     *AffiliateSummary
	affiliateCodeLookupErr   error
	affiliateCodeLookupCalls int
	lastAffiliateCodeLookup  string
	ensureAffiliateCalls     int
}

func (r *affiliateTierServiceRepoStub) CountQualifiedInvitees(_ context.Context, _ int64, threshold float64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.countCalls++
	r.countThreshold = threshold
	return r.qualifiedCount, nil
}

func (r *affiliateTierServiceRepoStub) ReconcileInviteeQualification(context.Context, int64, float64) (*AffiliateQualification, error) {
	r.mu.Lock()
	r.reconcileInviteeCalls++
	r.mu.Unlock()
	return nil, r.reconcileInviteeErr
}

func (r *affiliateTierServiceRepoStub) ReconcileAllAffiliateQualifications(context.Context, float64, int) error {
	r.mu.Lock()
	r.reconcileCalls++
	call := r.reconcileCalls
	r.mu.Unlock()
	if call == 1 && r.reconcileStarted != nil {
		close(r.reconcileStarted)
		<-r.releaseReconcile
	}
	r.mu.Lock()
	r.reconcileFinished = true
	duringReconcile := r.duringReconcile
	r.mu.Unlock()
	if duringReconcile != nil {
		duringReconcile()
	}
	return r.reconcileErr
}

func (r *affiliateTierServiceRepoStub) TryWithAffiliateQualificationReconcileLock(ctx context.Context, fn func(context.Context) error) (bool, error) {
	r.mu.Lock()
	if r.advisoryLockHeld {
		r.mu.Unlock()
		return false, nil
	}
	r.advisoryLockHeld = true
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.advisoryLockHeld = false
		r.mu.Unlock()
	}()
	return true, fn(ctx)
}

func (r *affiliateTierServiceRepoStub) MarkReconcileRequired(context.Context) (AffiliateReconcileToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.markReconcileErr != nil {
		return AffiliateReconcileToken{}, r.markReconcileErr
	}
	wasPending := r.reconcileRequired
	r.generation++
	if r.generation <= 0 {
		r.generation = 1
	}
	r.reconcileRequired = true
	return AffiliateReconcileToken{Generation: r.generation, WasPendingBefore: wasPending}, nil
}

func (r *affiliateTierServiceRepoStub) ReadReconcilePendingSnapshot(context.Context) (AffiliateReconcilePendingSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.readSnapshotErr != nil {
		err := r.readSnapshotErr
		r.readSnapshotErr = nil
		return AffiliateReconcilePendingSnapshot{}, err
	}
	return AffiliateReconcilePendingSnapshot{Required: r.reconcileRequired, Generation: r.generation}, nil
}

func (r *affiliateTierServiceRepoStub) ClearReconcileRequiredIfGeneration(_ context.Context, expected int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.clearReconcileErr != nil {
		return false, r.clearReconcileErr
	}
	if !r.reconcileRequired || r.generation != expected {
		return false, nil
	}
	r.reconcileRequired = false
	return true, nil
}

func (r *affiliateTierServiceRepoStub) ListAffiliateQualificationDirtyEvents(context.Context, int) ([]AffiliateQualificationDirtyEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]AffiliateQualificationDirtyEvent(nil), r.dirtyEvents...), nil
}

func (r *affiliateTierServiceRepoStub) DeleteAffiliateQualificationDirtyEvent(_ context.Context, event AffiliateQualificationDirtyEvent) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, pending := range r.dirtyEvents {
		if pending.OrderID == event.OrderID && pending.Detail == event.Detail {
			r.dirtyEvents = append(r.dirtyEvents[:i], r.dirtyEvents[i+1:]...)
			r.deletedDirtyEvents = append(r.deletedDirtyEvents, event)
			return true, nil
		}
	}
	return false, nil
}

func (r *affiliateTierServiceRepoStub) MarkAffiliateQualificationDirtyEventFailed(_ context.Context, event AffiliateQualificationDirtyEvent, _ error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, pending := range r.dirtyEvents {
		if pending.OrderID == event.OrderID && pending.Detail == event.Detail {
			r.dirtyEvents = append(r.dirtyEvents[:i], r.dirtyEvents[i+1:]...)
			r.failedDirtyEvents = append(r.failedDirtyEvents, event)
			return nil
		}
	}
	return nil
}

func (r *affiliateTierServiceRepoStub) EnsureUserAffiliate(_ context.Context, userID int64) (*AffiliateSummary, error) {
	r.ensureAffiliateCalls++
	if r.inviteeSummary != nil && r.inviteeSummary.UserID == userID {
		return r.inviteeSummary, nil
	}
	if r.inviterSummary != nil && r.inviterSummary.UserID == userID {
		return r.inviterSummary, nil
	}
	return &AffiliateSummary{UserID: userID}, nil
}

func (r *affiliateTierServiceRepoStub) GetAffiliateByCode(_ context.Context, code string) (*AffiliateSummary, error) {
	r.affiliateCodeLookupCalls++
	r.lastAffiliateCodeLookup = code
	if r.affiliateCodeLookupErr != nil {
		return nil, r.affiliateCodeLookupErr
	}
	return r.affiliateCodeSummary, nil
}

func (r *affiliateTierServiceRepoStub) AccrueQuota(_ context.Context, _, _ int64, amount float64, _ int, _ *int64) (bool, error) {
	r.accruedAmount = amount
	return true, nil
}

func (r *affiliateTierServiceRepoStub) AccrueQuotaForRecharge(ctx context.Context, inviterID, inviteeID int64, amount float64, freezeHours int, rechargeID int64) (bool, error) {
	r.accruedRechargeID = rechargeID
	return r.AccrueQuota(ctx, inviterID, inviteeID, amount, freezeHours, nil)
}

func (r *affiliateTierServiceRepoStub) ThawFrozenQuota(context.Context, int64) (float64, error) {
	return 0, nil
}

func (r *affiliateTierServiceRepoStub) ListInviteesWithQualification(_ context.Context, _ int64, _ int, threshold float64) ([]AffiliateInvitee, error) {
	r.listInviteesThreshold = threshold
	return append([]AffiliateInvitee(nil), r.invitees...), nil
}

func (r *affiliateTierServiceRepoStub) GetAffiliateUserOverviewWithQualification(_ context.Context, _ int64, _ float64) (*AffiliateUserOverview, error) {
	if r.overview == nil {
		return nil, ErrUserNotFound
	}
	cloned := *r.overview
	cloned.QualifiedInviteeCount = r.qualifiedCount
	return &cloned, nil
}

func (r *affiliateTierServiceRepoStub) ListAffiliateInviteRecordsWithQualification(_ context.Context, _ AffiliateRecordFilter, threshold float64) ([]AffiliateInviteRecord, int64, error) {
	r.listRecordsThreshold = threshold
	r.listRecordsCalls++
	items := append([]AffiliateInviteRecord(nil), r.inviteRecords...)
	return items, int64(len(items)), nil
}

func (r *affiliateTierServiceRepoStub) ListAffiliateInviterSummaries(_ context.Context, filter AffiliateRecordFilter, threshold float64) ([]AffiliateInviterSummary, int64, error) {
	r.listSummaryThreshold = threshold
	r.listSummaryFilter = filter
	items := append([]AffiliateInviterSummary(nil), r.inviterSummaries...)
	return items, int64(len(items)), nil
}

func (r *affiliateTierServiceRepoStub) ReconcileInviterInvitees(_ context.Context, _ int64, threshold float64) error {
	r.reconcileInviterCalls++
	if r.reconcileInviter != nil {
		r.reconcileInviter(threshold)
	}
	return nil
}

func (r *affiliateTierServiceRepoStub) ReconcileInvitees(_ context.Context, userIDs []int64, threshold float64) error {
	r.reconcileInviteesCalls++
	if r.reconcileInvitees != nil {
		r.reconcileInvitees(userIDs, threshold)
	}
	return nil
}

func (r *affiliateTierServiceRepoStub) ListAffiliateRewardRules(_ context.Context, includeDisabled bool) ([]AffiliateRewardRule, error) {
	rules := make([]AffiliateRewardRule, 0, len(r.rewardRules))
	for _, rule := range r.rewardRules {
		if !includeDisabled && !rule.Enabled {
			continue
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *affiliateTierServiceRepoStub) GetAffiliateRewardRule(_ context.Context, ruleID int64) (*AffiliateRewardRule, error) {
	for _, rule := range r.rewardRules {
		if rule.ID == ruleID {
			cloned := rule
			return &cloned, nil
		}
	}
	return nil, ErrAffiliateRewardNotFound
}

func (r *affiliateTierServiceRepoStub) SaveAffiliateRewardRule(_ context.Context, rule AffiliateRewardRule) (*AffiliateRewardRule, error) {
	r.rewardRules = append(r.rewardRules, rule)
	return &rule, nil
}

func (r *affiliateTierServiceRepoStub) DeleteAffiliateRewardRule(_ context.Context, ruleID int64) error {
	for i, rule := range r.rewardRules {
		if rule.ID == ruleID {
			r.rewardRules = append(r.rewardRules[:i], r.rewardRules[i+1:]...)
			return nil
		}
	}
	return ErrAffiliateRewardNotFound
}

func (r *affiliateTierServiceRepoStub) ListAffiliateRewardClaims(_ context.Context, userID int64) ([]AffiliateRewardClaim, error) {
	claims := make([]AffiliateRewardClaim, 0, len(r.rewardClaims))
	for _, claim := range r.rewardClaims {
		if claim.UserID == userID {
			claims = append(claims, claim)
		}
	}
	return claims, nil
}

func (r *affiliateTierServiceRepoStub) CreateAffiliateRewardClaimWithCode(_ context.Context, userID int64, rule AffiliateRewardRule, code RedeemCode, qualifiedInviteeCount int) (*AffiliateRewardClaim, error) {
	for _, claim := range r.createdRewardClaims {
		if claim.UserID == userID && claim.RuleID == rule.ID {
			return nil, ErrAffiliateRewardAlreadyClaimed
		}
	}
	code.ID = int64(len(r.createdRewardCodes) + 1)
	code.Code = "REWARD-CODE-" + strconv.Itoa(len(r.createdRewardCodes)+1)
	r.createdRewardCodes = append(r.createdRewardCodes, code)
	claim := AffiliateRewardClaim{
		ID:                            int64(len(r.createdRewardClaims) + 1),
		UserID:                        userID,
		RuleID:                        rule.ID,
		RedeemCodeID:                  code.ID,
		Code:                          code.Code,
		QualifiedInviteeCountSnapshot: qualifiedInviteeCount,
		ClaimedAt:                     time.Now(),
	}
	r.createdRewardClaims = append(r.createdRewardClaims, claim)
	return &claim, nil
}

func (r *affiliateTierServiceRepoStub) reconcileCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reconcileCalls
}

func (r *affiliateTierServiceRepoStub) countCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.countCalls
}

type affiliateTierServiceSettingRepo struct {
	SettingRepository
	mu             sync.Mutex
	values         map[string]string
	getMultipleErr error
	getValueErr    error
	setErr         error
	beforeSet      func(key, value string)
}

func newAffiliateTierServiceSettingRepo() *affiliateTierServiceSettingRepo {
	return &affiliateTierServiceSettingRepo{values: map[string]string{
		SettingKeyAffiliateRebateRate:          "8",
		SettingKeyAffiliateQualificationAmount: "50",
		SettingKeyAffiliateBronzeInvitees:      "3",
		SettingKeyAffiliateBronzeRate:          "10",
		SettingKeyAffiliateSilverInvitees:      "10",
		SettingKeyAffiliateSilverRate:          "12",
		SettingKeyAffiliateGoldInvitees:        "30",
		SettingKeyAffiliateGoldRate:            "15",
	}}
}

func (r *affiliateTierServiceSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getMultipleErr != nil {
		return nil, r.getMultipleErr
	}
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (r *affiliateTierServiceSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getValueErr != nil {
		return "", r.getValueErr
	}
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (r *affiliateTierServiceSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.setErr != nil {
		return r.setErr
	}
	if r.beforeSet != nil {
		r.beforeSet(key, value)
	}
	r.values[key] = value
	return nil
}

// TestIsEnabled_NilSettingServiceReturnsDefault verifies that IsEnabled
// safely handles a nil settingService dependency by returning the default
// (off). This protects callers from nil-pointer crashes in misconfigured
// environments.
func TestIsEnabled_NilSettingServiceReturnsDefault(t *testing.T) {
	t.Parallel()
	svc := &AffiliateService{}
	require.False(t, svc.IsEnabled(context.Background()))
	require.Equal(t, AffiliateEnabledDefault, svc.IsEnabled(context.Background()))
}

// TestValidateExclusiveRate_BoundaryAndInvalid covers the validator used by
// admin-facing rate setters: nil is always valid (clear), in-range values
// are accepted, NaN/Inf and out-of-range values produce a typed BadRequest.
func TestValidateExclusiveRate_BoundaryAndInvalid(t *testing.T) {
	t.Parallel()
	require.NoError(t, validateExclusiveRate(nil))

	for _, v := range []float64{0, 0.01, 50, 99.99, 100} {
		v := v
		require.NoError(t, validateExclusiveRate(&v), "value %v should be valid", v)
	}

	for _, v := range []float64{-0.01, 100.01, -100, 200} {
		v := v
		require.Error(t, validateExclusiveRate(&v), "value %v should be rejected", v)
	}

	nan := math.NaN()
	require.Error(t, validateExclusiveRate(&nan))
	posInf := math.Inf(1)
	require.Error(t, validateExclusiveRate(&posInf))
	negInf := math.Inf(-1)
	require.Error(t, validateExclusiveRate(&negInf))
}

func TestMaskEmail(t *testing.T) {
	t.Parallel()
	require.Equal(t, "a***@g***.com", maskEmail("alice@gmail.com"))
	require.Equal(t, "x***@d***", maskEmail("x@domain"))
	require.Equal(t, "", maskEmail(""))
}

func TestIsValidAffiliateCodeFormat(t *testing.T) {
	t.Parallel()

	// 邀请码格式校验同时服务于：
	// 1) 系统自动生成的 12 位随机码（A-Z 去 I/O，2-9 去 0/1）
	// 2) 管理员设置的自定义专属码（如 "VIP2026"、"NEW_USER-1"）
	// 因此校验放宽到 [A-Z0-9_-]{4,32}（要求调用方先 ToUpper）。
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"valid canonical 12-char", "ABCDEFGHJKLM", true},
		{"valid all digits 2-9", "234567892345", true},
		{"valid mixed", "A2B3C4D5E6F7", true},
		{"valid admin custom short", "VIP1", true},
		{"valid admin custom with hyphen", "NEW-USER", true},
		{"valid admin custom with underscore", "VIP_2026", true},
		{"valid 32-char max", "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345", true},
		// Previously-excluded chars (I/O/0/1) are now allowed since admins may use them.
		{"letter I now allowed", "IBCDEFGHJKLM", true},
		{"letter O now allowed", "OBCDEFGHJKLM", true},
		{"digit 0 now allowed", "0BCDEFGHJKLM", true},
		{"digit 1 now allowed", "1BCDEFGHJKLM", true},
		{"too short (3 chars)", "ABC", false},
		{"too long (33 chars)", "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456", false},
		{"lowercase rejected (caller must ToUpper first)", "abcdefghjklm", false},
		{"empty", "", false},
		{"utf8 non-ascii", "ÄÄÄÄÄÄ", false}, // bytes out of charset
		{"ascii punctuation .", "ABCDEFGHJK.M", false},
		{"whitespace", "ABCDEFGHJK M", false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, isValidAffiliateCodeFormat(tc.in))
		})
	}
}

type affiliateWithdrawCall struct {
	userID      int64
	amount      float64
	operationID string
}

type affiliateWithdrawRepoStub struct {
	AffiliateRepository
	calls  []affiliateWithdrawCall
	result *AffiliateWithdrawResult
	err    error
}

func (s *affiliateWithdrawRepoStub) WithdrawQuota(_ context.Context, userID int64, amount float64, operationID string) (*AffiliateWithdrawResult, error) {
	s.calls = append(s.calls, affiliateWithdrawCall{userID: userID, amount: amount, operationID: operationID})
	return s.result, s.err
}

const testAffiliateWithdrawKey = "affiliate-withdraw-7-3f2b8c1e"

// TestAdminWithdrawQuota_RejectsInvalidAmount 覆盖线下提现金额校验：非正数、
// NaN/Inf、舍入到 8 位小数后为 0 或溢出的金额都在服务层拒绝，不进入仓储。
func TestAdminWithdrawQuota_RejectsInvalidAmount(t *testing.T) {
	t.Parallel()
	for _, amount := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1), 1e-9, math.MaxFloat64} {
		repo := &affiliateWithdrawRepoStub{}
		svc := &AffiliateService{repo: repo}
		_, err := svc.AdminWithdrawQuota(context.Background(), 1, amount, testAffiliateWithdrawKey)
		require.ErrorIs(t, err, ErrAffiliateWithdrawAmountInvalid, "amount %v", amount)
		require.Empty(t, repo.calls, "amount %v must not reach repository", amount)
	}
}

// TestAdminWithdrawQuota_RejectsInvalidUser 验证缺少目标用户时直接拒绝。
func TestAdminWithdrawQuota_RejectsInvalidUser(t *testing.T) {
	t.Parallel()
	repo := &affiliateWithdrawRepoStub{}
	svc := &AffiliateService{repo: repo}
	_, err := svc.AdminWithdrawQuota(context.Background(), 0, 1, testAffiliateWithdrawKey)
	require.Error(t, err)
	require.Empty(t, repo.calls)
}

// TestAdminWithdrawQuota_RequiresValidIdempotencyKey 验证幂等键必填且须为
// 可见 ASCII、不超过 128 字符；不合格的键不进入仓储。
func TestAdminWithdrawQuota_RequiresValidIdempotencyKey(t *testing.T) {
	t.Parallel()
	cases := []struct {
		key  string
		want error
	}{
		{key: "", want: ErrIdempotencyKeyRequired},
		{key: "   ", want: ErrIdempotencyKeyRequired},
		{key: "has space", want: ErrIdempotencyKeyInvalid},
		{key: "登记", want: ErrIdempotencyKeyInvalid},
		{key: strings.Repeat("k", 129), want: ErrIdempotencyKeyInvalid},
	}
	for _, tc := range cases {
		repo := &affiliateWithdrawRepoStub{}
		svc := &AffiliateService{repo: repo}
		_, err := svc.AdminWithdrawQuota(context.Background(), 1, 1, tc.key)
		require.ErrorIs(t, err, tc.want, "key %q", tc.key)
		require.Empty(t, repo.calls, "key %q must not reach repository", tc.key)
	}
}

// TestAdminWithdrawQuota_DerivesStableOperationID 验证仓储收到的 operation_id
// 由幂等键确定性派生：同一个键（含首尾空白）得到同一个值，不同的键得到不同的值，
// 且不是原始键本身。
func TestAdminWithdrawQuota_DerivesStableOperationID(t *testing.T) {
	t.Parallel()
	repo := &affiliateWithdrawRepoStub{result: &AffiliateWithdrawResult{LedgerID: 1}}
	svc := &AffiliateService{repo: repo}

	for _, key := range []string{testAffiliateWithdrawKey, "  " + testAffiliateWithdrawKey + " ", testAffiliateWithdrawKey + "-2"} {
		_, err := svc.AdminWithdrawQuota(context.Background(), 42, 10, key)
		require.NoError(t, err)
	}

	require.Len(t, repo.calls, 3)
	first := repo.calls[0].operationID
	require.Regexp(t, `^[0-9a-f]{64}$`, first)
	require.NotEqual(t, testAffiliateWithdrawKey, first)
	require.Equal(t, first, repo.calls[1].operationID)
	require.NotEqual(t, first, repo.calls[2].operationID)
}

// TestAdminWithdrawQuota_RoundsAmountToLedgerPrecision 验证金额按 8 位小数舍入后
// 交给仓储，仓储结果原样返回。
func TestAdminWithdrawQuota_RoundsAmountToLedgerPrecision(t *testing.T) {
	t.Parallel()
	want := &AffiliateWithdrawResult{LedgerID: 9, UserID: 42, Amount: 12.34567891}
	repo := &affiliateWithdrawRepoStub{result: want}
	svc := &AffiliateService{repo: repo}

	got, err := svc.AdminWithdrawQuota(context.Background(), 42, 12.3456789149, testAffiliateWithdrawKey)
	require.NoError(t, err)
	require.Same(t, want, got)
	require.Len(t, repo.calls, 1)
	require.Equal(t, int64(42), repo.calls[0].userID)
	require.Equal(t, 12.34567891, repo.calls[0].amount)
}

// TestAdminWithdrawQuota_PropagatesRepositoryErrors 验证额度不足与同键不同参数
// 由仓储判定，服务层原样返回，前端据错误码提示。
func TestAdminWithdrawQuota_PropagatesRepositoryErrors(t *testing.T) {
	t.Parallel()
	for _, want := range []error{ErrAffiliateQuotaInsufficient, ErrIdempotencyKeyConflict} {
		repo := &affiliateWithdrawRepoStub{err: want}
		svc := &AffiliateService{repo: repo}
		_, err := svc.AdminWithdrawQuota(context.Background(), 1, 1, testAffiliateWithdrawKey)
		require.ErrorIs(t, err, want)
	}
}
