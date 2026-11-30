package service

import (
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const anthropicDefaultCacheTTLKey = "anthropic_default_cache_ttl"

func (a *Account) GetAnthropicDefaultCacheTTL() string {
	if a == nil || a.Platform != PlatformAnthropic {
		return ""
	}
	ttl, _ := a.Extra[anthropicDefaultCacheTTLKey].(string)
	if ttl == cacheTTLTarget5m || ttl == cacheTTLTarget1h {
		return ttl
	}
	return ""
}

func ValidateAnthropicDefaultCacheTTLExtra(extra map[string]any) error {
	value := extra[anthropicDefaultCacheTTLKey]
	if value == nil {
		return nil
	}
	if ttl, ok := value.(string); ok && (ttl == "" || ttl == cacheTTLTarget5m || ttl == cacheTTLTarget1h) {
		return nil
	}
	return infraerrors.BadRequest("INVALID_ANTHROPIC_DEFAULT_CACHE_TTL", "默认缓存时长必须为 5m 或 1h")
}

// Only protocol cache controls are visited. Tool arguments and JSON schemas are
// customer data and must never be treated as cache directives.
func anthropicCacheTTLPaths(body []byte) []string {
	_, messages, tools, system := collectCacheControlPaths(body)
	paths := append(tools, system...)
	paths = append(paths, messages...)
	if gjson.GetBytes(body, "cache_control").Exists() {
		paths = append(paths, "cache_control")
	}
	return paths
}

// A missing cache directive gets one breakpoint on the last cacheable message.
// Explicit client TTLs are retained. Defaulted breakpoints respect Anthropic's
// requirement that all 1h breakpoints precede any 5m breakpoint.
func applyAnthropicDefaultCacheTTL(body []byte, account *Account) []byte {
	ttl := account.GetAnthropicDefaultCacheTTL()
	if ttl == "" || !gjson.ValidBytes(body) {
		return body
	}
	paths := anthropicCacheTTLPaths(body)
	if len(paths) == 0 {
		messages := gjson.GetBytes(body, "messages").Array()
		if len(messages) == 0 {
			return body
		}
		last := len(messages) - 1
		body = injectCacheControlOnLastContentBlock(body, last, &messages[last])
		// This breakpoint was generated locally, so its TTL is a default.
		for _, path := range anthropicCacheTTLPaths(body) {
			if next, err := sjson.SetBytes(body, path+".ttl", ttl); err == nil {
				body = next
			}
		}
		return body
	}

	lastClient1h := -1
	for i, path := range paths {
		cc := gjson.GetBytes(body, path)
		if cc.Get("type").String() == "ephemeral" && cc.Get("ttl").String() == cacheTTLTarget1h {
			lastClient1h = i
		}
	}
	seen5m := false
	for i, path := range paths {
		cc := gjson.GetBytes(body, path)
		if cc.Get("type").String() != "ephemeral" {
			continue
		}
		if explicit := cc.Get("ttl"); explicit.Exists() {
			seen5m = seen5m || explicit.String() == cacheTTLTarget5m
			continue
		}
		effective := ttl
		if i < lastClient1h {
			effective = cacheTTLTarget1h
		} else if seen5m {
			effective = cacheTTLTarget5m
		}
		if next, err := sjson.SetBytes(body, path+".ttl", effective); err == nil {
			body = next
		}
		seen5m = seen5m || effective == cacheTTLTarget5m
	}
	return body
}
