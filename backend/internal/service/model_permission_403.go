package service

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// accountForbiddenEvidence requires an explicit credential or account failure.
// A generic permission denial can also describe a single model or endpoint.
func accountForbiddenEvidence(body []byte) bool {
	message := strings.ToLower(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if message == "" && !gjson.ValidBytes(body) {
		message = strings.ToLower(strings.TrimSpace(string(body)))
	}
	if code := strings.ToLower(strings.TrimSpace(extractUpstreamErrorCode(body))); code == "invalid_api_key" || code == "account_suspended" || code == "account_disabled" || code == "insufficient_user_quota" {
		return true
	}
	for _, marker := range []string{
		"invalid api key", "invalid_api_key", "api key revoked", "api key has been revoked",
		"account suspended", "account is suspended", "account has been suspended",
		"account disabled", "account is disabled", "account has been disabled",
		"account banned", "account is banned", "account has been banned",
		"insufficient user quota", "insufficient_user_quota",
		"project has been denied access",
		"validation_required", "verify your account", "validation_url", "terms of service violation",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func modelForbiddenEvidence(body []byte) bool {
	message := strings.ToLower(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if message == "" && !gjson.ValidBytes(body) {
		message = strings.ToLower(strings.TrimSpace(string(body)))
	}
	return strings.Contains(message, "model") &&
		(strings.Contains(message, "permission") || strings.Contains(message, "not authorized") || strings.Contains(message, "access denied"))
}

func (s *RateLimitService) cooldownAPIKeyPermissionModel(ctx context.Context, account *Account, modelKey string, body []byte) {
	if s == nil || s.accountRepo == nil || strings.TrimSpace(modelKey) == "" || !modelForbiddenEvidence(body) {
		return
	}
	if err := s.accountRepo.SetModelRateLimit(ctx, account.ID, modelKey, time.Now().Add(upstreamModelNotFoundCooldown), "upstream_403_model_permission"); err != nil {
		slog.Warn("model_permission_403_cooldown_failed", "account_id", account.ID, "model", modelKey, "error", err)
	}
}

func isUnscopedAPIKey403(account *Account, statusCode int, body []byte) bool {
	if account == nil || account.Type != AccountTypeAPIKey || statusCode != http.StatusForbidden || account.IsCustomErrorCodesEnabled() || accountForbiddenEvidence(body) {
		return false
	}
	message := strings.TrimSpace(extractUpstreamErrorMessage(body))
	return !isCNProviderConcurrencyLimit403(account, message) && !isCNProviderQuotaExhausted403(account, body, message)
}
