//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQQModelMonitorChineseModelRoundTrip(t *testing.T) {
	ctx := context.Background()
	svc := NewQQModelMonitorService(&SettingService{settingRepo: newMockSettingRepo()})
	const model = "逆ais/gemini-4-argon"
	cfg, err := svc.SaveConfig(ctx, []QQModelMonitorGroup{{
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
