//go:build unit

package service

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type qqMonitorTestRepo struct {
	*mockSettingRepo
	configLock sync.Mutex
}

func (r *qqMonitorTestRepo) WithQQModelMonitorConfigTx(_ context.Context, fn func(SettingRepository) error) error {
	r.configLock.Lock()
	defer r.configLock.Unlock()
	return fn(r)
}

func TestQQModelMonitorGroupRegistration(t *testing.T) {
	ctx := context.Background()
	repo := &qqMonitorTestRepo{mockSettingRepo: newMockSettingRepo()}
	svc := NewQQModelMonitorService(&SettingService{settingRepo: repo})
	initial, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range []string{"openA", "openB"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			otherInstance := NewQQModelMonitorService(&SettingService{settingRepo: repo})
			_, err := otherInstance.RegisterGroup(ctx, QQModelMonitorRegistration{GroupID: id, Origin: "qq_official:GroupMessage:" + id})
			errs <- err
		}(id)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	cfg, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.Len(t, cfg.Groups, 2)
	require.False(t, cfg.Groups[0].Enabled)
	require.Empty(t, cfg.Groups[0].Models)
	_, err = svc.SaveConfig(ctx, initial.Version, initial.Groups)
	require.ErrorIs(t, err, ErrQQModelMonitorConflict)
	group := cfg.Groups[0]
	group.Enabled, group.GroupName, group.Models = true, "测试群", []string{"逆ais/model"}
	usageModels := []string{"逆ais/model"}
	successRateModels := []string{}
	group.UsageModels = &usageModels
	group.SuccessRateModels = &successRateModels
	cfg.Groups[0] = group
	saved, err := svc.SaveConfig(ctx, cfg.Version, cfg.Groups)
	require.NoError(t, err)
	registered, err := svc.RegisterGroup(ctx, QQModelMonitorRegistration{GroupID: group.GroupID, Origin: group.Origin})
	require.NoError(t, err)
	require.Equal(t, group, *registered)
	final, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, saved, final)
	_, err = svc.RegisterGroup(ctx, QQModelMonitorRegistration{GroupID: group.GroupID, Origin: "qq_official:GroupMessage:different"})
	require.ErrorIs(t, err, ErrQQModelMonitorInvalid)
	withModels := QQModelMonitorRegistration{GroupID: group.GroupID, Origin: group.Origin, Models: []string{"model2"}}
	selected, err := svc.RegisterGroup(ctx, withModels)
	require.NoError(t, err)
	require.True(t, selected.Enabled)
	require.Equal(t, []string{"逆ais/model", "model2"}, selected.Models)
	require.Equal(t, []string{"逆ais/model"}, *selected.UsageModels)
	require.Empty(t, *selected.SuccessRateModels)
	withModels.Models = []string{"MODEL2", "model3"}
	selected, err = svc.RegisterGroup(ctx, withModels)
	require.NoError(t, err)
	require.Equal(t, []string{"逆ais/model", "model2", "model3"}, selected.Models)
	withModels.Models = []string{}
	stopped, err := svc.RegisterGroup(ctx, withModels)
	require.NoError(t, err)
	require.False(t, stopped.Enabled)
	require.Empty(t, stopped.Models)
	require.Nil(t, stopped.UsageModels)
	require.Nil(t, stopped.SuccessRateModels)
}

func TestQQModelMonitorRemarkSurvivesBotNameRefresh(t *testing.T) {
	ctx := context.Background()
	svc := NewQQModelMonitorService(&SettingService{settingRepo: &qqMonitorTestRepo{mockSettingRepo: newMockSettingRepo()}})
	registration := QQModelMonitorRegistration{GroupID: "openA", Origin: "qq_official:GroupMessage:openA"}
	_, err := svc.RegisterGroup(ctx, registration)
	require.NoError(t, err)
	cfg, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	cfg.Groups[0].GroupRemark = " 群一 "
	saved, err := svc.SaveConfig(ctx, cfg.Version, cfg.Groups)
	require.NoError(t, err)
	require.NotEqual(t, cfg.Version, saved.Version)
	registration.GroupName = "讨论组"
	_, err = svc.RegisterGroup(ctx, registration)
	require.NoError(t, err)
	registration.GroupName = registration.GroupID
	group, err := svc.RegisterGroup(ctx, registration)
	require.NoError(t, err)
	require.Equal(t, "群一", group.GroupRemark)
	require.Equal(t, "讨论组", group.GroupName)
	require.Equal(t, registration.Origin, group.Origin)
}

func TestQQModelMonitorChineseModelRoundTrip(t *testing.T) {
	ctx := context.Background()
	svc := NewQQModelMonitorService(&SettingService{settingRepo: &qqMonitorTestRepo{mockSettingRepo: newMockSettingRepo()}})
	initial, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	const model = "逆ais/gemini-4-argon"
	cfg, err := svc.SaveConfig(ctx, initial.Version, []QQModelMonitorGroup{{
		GroupID: "123", Origin: "official:GroupMessage:123", Enabled: true, Models: []string{model},
	}})
	require.NoError(t, err)
	stored, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, cfg, stored)
	require.Equal(t, []string{model}, stored.Groups[0].Models)

	status := QQModelMonitorStatus{Version: cfg.Version, Groups: []QQModelMonitorGroupStatus{{
		GroupID: "123", LastStatus: "success",
		ModelResults: []QQModelMonitorResult{{Model: model, Status: "success", DurationMS: 42}},
	}}}
	require.NoError(t, svc.SaveStatus(ctx, status))
	reported, err := svc.GetStatus(ctx)
	require.NoError(t, err)
	require.Equal(t, status, *reported)
}

func TestNormalizeQQModelMonitorConfigDeduplicatesAndVersions(t *testing.T) {
	groups, version, err := normalizeQQModelMonitorConfig([]QQModelMonitorGroup{
		{GroupID: "9698", GroupName: "群一", Origin: "adapter:GroupMessage:9698", Enabled: true, Models: []string{"ais/gemini-4-argon", " ais/gemini-4-argon ", "dev/gemini-4-argon"}},
	})
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Equal(t, []string{"ais/gemini-4-argon", "dev/gemini-4-argon"}, groups[0].Models)
	require.NotEmpty(t, version)
	_, sameVersion, err := normalizeQQModelMonitorConfig(groups)
	require.NoError(t, err)
	require.Equal(t, version, sameVersion)
}

func TestNormalizeQQModelMonitorConfigPreservesMonitorSectionsAndMode(t *testing.T) {
	usageModels := []string{" paid/model ", "paid/model"}
	successRateModels := []string{" rate/model "}
	groups, _, err := normalizeQQModelMonitorConfig([]QQModelMonitorGroup{{
		GroupID: "9698", Models: []string{"token/model", "paid/model", "rate/model"},
		UsageModels: &usageModels, SuccessRateModels: &successRateModels,
	}})
	require.NoError(t, err)
	require.Equal(t, []string{"token/model", "paid/model", "rate/model"}, groups[0].Models)
	require.Equal(t, []string{"paid/model"}, *groups[0].UsageModels)
	require.Equal(t, []string{"rate/model"}, *groups[0].SuccessRateModels)
}

func TestNormalizeQQModelMonitorConfigRejectsInvalidMonitorClassifications(t *testing.T) {
	usageModels := []string{"model/name"}
	successRateModels := []string{"MODEL/name"}
	_, _, err := normalizeQQModelMonitorConfig([]QQModelMonitorGroup{{
		GroupID: "9698", Models: []string{"model/name"},
		UsageModels: &usageModels, SuccessRateModels: &successRateModels,
	}})
	require.ErrorIs(t, err, ErrQQModelMonitorInvalid)

	outside := []string{"other/model"}
	_, _, err = normalizeQQModelMonitorConfig([]QQModelMonitorGroup{{
		GroupID: "9698", Models: []string{"model/name"}, UsageModels: &outside,
	}})
	require.ErrorIs(t, err, ErrQQModelMonitorInvalid)
}

func TestNormalizeQQModelMonitorConfigRejectsInvalidAndOversized(t *testing.T) {
	cases := [][]QQModelMonitorGroup{
		{{GroupID: " ", Models: []string{"model"}}},
		{{GroupID: "1", Models: []string{"bad model"}}},
		{{GroupID: "1", Models: make([]string, qqModelMonitorMaxModels+1)}},
		make([]QQModelMonitorGroup, qqModelMonitorMaxGroups+1),
	}
	for _, groups := range cases {
		_, _, err := normalizeQQModelMonitorConfig(groups)
		require.Error(t, err)
	}
}
