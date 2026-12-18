package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"mime"
	"strings"
)

// PublicLogo describes a configured logo without changing its stored admin value.
type PublicLogo struct {
	URL         string
	ContentType string
	Digest      string
	Data        []byte
}

func publicLogoSettingKey(variant string) string {
	switch variant {
	case "default":
		return SettingKeySiteLogo
	case "light":
		return SettingKeySiteLogoLight
	case "dark":
		return SettingKeySiteLogoDark
	default:
		return ""
	}
}

func parsePublicLogo(value, variant string) *PublicLogo {
	logo := &PublicLogo{URL: value}
	inline := strings.TrimSpace(value)
	header, encoded, ok := strings.Cut(inline, ",")
	if !ok || !strings.HasPrefix(strings.ToLower(header), "data:") || !strings.HasSuffix(strings.ToLower(header), ";base64") {
		return logo
	}
	contentType, _, err := mime.ParseMediaType(header[len("data:") : len(header)-len(";base64")])
	if err != nil {
		return logo
	}
	switch contentType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/svg+xml", "image/x-icon", "image/vnd.microsoft.icon", "image/bmp":
	default:
		return logo
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 {
		return logo
	}
	logo.Data = data
	logo.ContentType = contentType
	logo.Digest = fmt.Sprintf("%x", sha256.Sum256([]byte(inline)))
	// Reuse the public path already allowed by standalone status-site proxies.
	logo.URL = "/api/v1/settings/public?asset=logo&variant=" + variant + "&v=" + logo.Digest
	return logo
}

func publicLogoURL(value, variant string) string {
	return parsePublicLogo(value, variant).URL
}

func (s *SettingService) GetPublicLogo(ctx context.Context, variant string) (*PublicLogo, error) {
	key := publicLogoSettingKey(variant)
	if key == "" {
		return nil, ErrSettingNotFound
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{key})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(values[key]) == "" {
		return nil, ErrSettingNotFound
	}
	return parsePublicLogo(values[key], variant), nil
}
