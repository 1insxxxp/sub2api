//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

const brandingTestPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jZQAAAABJRU5ErkJggg=="

func TestSettingService_PublicBrandingUsesVersionedURLs(t *testing.T) {
	logo := "data:image/png;base64," + brandingTestPNG
	repo := &settingPublicRepoStub{values: map[string]string{
		SettingKeySiteLogo: logo, SettingKeySiteLogoLight: logo,
		SettingKeySiteLogoDark: "https://example.com/dark.svg",
	}}
	svc := NewSettingService(repo, &config.Config{})
	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Regexp(t, `^/api/v1/settings/public\?asset=logo&variant=default&v=[a-f0-9]{64}$`, settings.SiteLogo)
	require.Regexp(t, `^/api/v1/settings/public\?asset=logo&variant=light&v=[a-f0-9]{64}$`, settings.SiteLogoLight)
	require.Equal(t, "https://example.com/dark.svg", settings.SiteLogoDark)
	require.Equal(t, logo, repo.values[SettingKeySiteLogo], "stored admin settings remain unchanged")

	injected, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	payload := injected.(*PublicSettingsInjectionPayload)
	require.Equal(t, settings.SiteLogo, payload.SiteLogo)
	require.Equal(t, settings.SiteLogoLight, payload.SiteLogoLight)
	require.False(t, payload.Partial, "cached logo URLs need no second settings request")

	repo.values[SettingKeySiteLogo] = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`))
	updated, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.NotEqual(t, settings.SiteLogo, updated.SiteLogo)
}

func TestSettingService_PublicBrandingPreservesUnsupportedValues(t *testing.T) {
	for _, value := range []string{"", "/logo.svg", "https://example.com/logo.png", "data:image/png;base64,%%%", "data:text/html;base64,PHNjcmlwdD4=", "data:image/png;base64,"} {
		t.Run(value, func(t *testing.T) {
			svc := NewSettingService(&settingPublicRepoStub{values: map[string]string{SettingKeySiteLogo: value}}, &config.Config{})
			settings, err := svc.GetPublicSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, value, settings.SiteLogo)
		})
	}
}

func TestSettingService_PublicBrandingDefersInvalidLargeDataURL(t *testing.T) {
	value := "data:image/png;base64," + strings.Repeat("%", 20*1024)
	svc := NewSettingService(&settingPublicRepoStub{values: map[string]string{SettingKeySiteLogo: value}}, &config.Config{})
	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, value, settings.SiteLogo)
	injected, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	payload := injected.(*PublicSettingsInjectionPayload)
	require.Empty(t, payload.SiteLogo)
	require.True(t, payload.Partial)
}

func TestSettingService_PublicBrandingAvoidsRepeatedImagePayloads(t *testing.T) {
	logo := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("logo", 16*1024)))
	svc := NewSettingService(&settingPublicRepoStub{values: map[string]string{
		SettingKeySiteLogo: logo, SettingKeySiteLogoLight: logo, SettingKeySiteLogoDark: logo,
	}}, &config.Config{})
	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	body, err := json.Marshal(settings)
	require.NoError(t, err)
	require.False(t, strings.Contains(string(body), "data:image/"), "settings must not embed logo payloads")
	require.Less(t, len(body), len(logo)/4)
}
