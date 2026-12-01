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
	require.Equal(t, AccountRiskConfig{CheckinMode: "observe", RegistrationMode: "observe", RegistrationIdentityLimitEnabled: true, WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15, AssociationThreshold: 2, AssociationRequireBrowser: true}, got)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	got.CheckinMode = "enforce"
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, got))
	stored, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, got, stored)
	got.RegistrationIdentityLimitEnabled = false
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, got))
	stored, err = ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.False(t, stored.RegistrationIdentityLimitEnabled)
	got.CooldownCount = 1
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, got))
}

func TestAccountRiskAssociationSettings(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	cfg, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	for threshold := 1; threshold <= 3; threshold++ {
		for _, browser := range []bool{false, true} {
			cfg.AssociationThreshold, cfg.AssociationRequireBrowser = threshold, browser
			require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
			stored, err := ReadAccountRiskConfig(ctx, repo)
			require.NoError(t, err)
			require.Equal(t, cfg, stored)
		}
	}
	for _, invalid := range []int{0, 4} {
		cfg.AssociationThreshold = invalid
		require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	}
	repo.values[associationRequireBrowserKey] = "invalid"
	_, err = ReadAccountRiskConfig(ctx, repo)
	require.Error(t, err)
}

func TestAccountRiskStrictModeOnlyAppliesToCheckin(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	cfg, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	cfg.CheckinMode = "strict"
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	stored, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, cfg, stored)
	cfg.RegistrationMode = "strict"
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
}
