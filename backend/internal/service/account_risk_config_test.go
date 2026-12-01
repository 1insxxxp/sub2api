//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountRiskConfigDefaultsAndUpdates(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	got, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, AccountRiskConfig{CheckinMode: "observe", RegistrationMode: "observe", WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15, AssociationThreshold: 2, AssociationRequireBrowser: true}, got)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	got.CheckinMode = "enforce"
	got.AssociationThreshold = 3
	got.AssociationRequireBrowser = false
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, got))
	stored, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, got, stored)
	got.CooldownCount = 1
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, got))
}

func TestAccountRiskConfigAcceptsAssociationThresholdRange(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)

	for threshold := 1; threshold <= 3; threshold++ {
		cfg, err := ReadAccountRiskConfig(ctx, repo)
		require.NoError(t, err)
		cfg.AssociationThreshold = threshold
		cfg.AssociationRequireBrowser = threshold >= 2
		require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	}
}

func TestAccountRiskConfigRejectsInvalidAssociationThreshold(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)

	for _, threshold := range []int{0, 4, -1} {
		cfg, err := ReadAccountRiskConfig(ctx, repo)
		require.NoError(t, err)
		cfg.AssociationThreshold = threshold
		require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	}
}

func TestAccountRiskConfigRejectsBrowserRequirementWithOneEvidence(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)

	cfg, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	cfg.AssociationThreshold = 1
	cfg.AssociationRequireBrowser = true
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
}
