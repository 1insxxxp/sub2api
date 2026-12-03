package service

import (
	"context"
	"fmt"
	"strconv"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
)

const (
	checkinModeKey                = "checkin_browser_risk_mode"
	registrationModeKey           = "account_risk_registration_mode"
	registrationIdentityLimitKey  = "account_risk_registration_identity_limit_enabled"
	windowMinutesKey              = "account_risk_window_minutes"
	challengeCountKey             = "account_risk_challenge_count"
	cooldownCountKey              = "account_risk_cooldown_count"
	cooldownMinutesKey            = "account_risk_cooldown_minutes"
	associationThresholdKey       = "account_risk_checkin_association_threshold"
	associationThresholdV2Key     = "account_risk_checkin_association_threshold_v2"
	associationRequireBrowserKey  = "account_risk_checkin_association_require_browser"
	legacyAssociationThresholdMax = 3
)

type AccountRiskConfig struct {
	CheckinMode                      string `json:"checkin_mode"`
	RegistrationMode                 string `json:"registration_mode"`
	RegistrationIdentityLimitEnabled bool   `json:"registration_identity_limit_enabled"`
	WindowMinutes                    int    `json:"window_minutes"`
	ChallengeCount                   int    `json:"challenge_count"`
	CooldownCount                    int    `json:"cooldown_count"`
	CooldownMinutes                  int    `json:"cooldown_minutes"`
	AssociationThreshold             int    `json:"association_threshold"`
	AssociationRequireBrowser        bool   `json:"association_require_browser"`
}

func (cfg AccountRiskConfig) validate() error {
	validMode := func(mode string) bool { return mode == "observe" || mode == "enforce" }
	if (!validMode(cfg.CheckinMode) && cfg.CheckinMode != "strict") || !validMode(cfg.RegistrationMode) ||
		cfg.WindowMinutes < 1 || cfg.WindowMinutes > 1440 ||
		cfg.ChallengeCount < 1 || cfg.CooldownCount <= cfg.ChallengeCount || cfg.CooldownCount > 10000 ||
		cfg.CooldownMinutes < 1 || cfg.CooldownMinutes > 10080 ||
		cfg.AssociationThreshold < 1 || cfg.AssociationThreshold > 100 {
		return infraerrors.BadRequest("ACCOUNT_RISK_CONFIG_INVALID", "invalid account risk settings")
	}
	return nil
}

func defaultAccountRiskConfig() AccountRiskConfig {
	return AccountRiskConfig{CheckinMode: "observe", RegistrationMode: "observe", RegistrationIdentityLimitEnabled: true, WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15, AssociationThreshold: 6, AssociationRequireBrowser: false}
}

func accountRiskConfigKeys() []string {
	return []string{checkinModeKey, registrationModeKey, registrationIdentityLimitKey, windowMinutesKey, challengeCountKey, cooldownCountKey, cooldownMinutesKey, associationThresholdKey, associationThresholdV2Key, associationRequireBrowserKey}
}

func ReadAccountRiskConfig(ctx context.Context, repo SettingRepository) (AccountRiskConfig, error) {
	if repo == nil {
		return defaultAccountRiskConfig(), nil
	}
	values, err := repo.GetMultiple(ctx, accountRiskConfigKeys())
	if err != nil {
		return defaultAccountRiskConfig(), err
	}
	return parseAccountRiskConfig(values)
}

// ReadAccountRiskConfigWithExecutor reads settings through the caller's transaction.
func ReadAccountRiskConfigWithExecutor(ctx context.Context, q TrialSQLExecutor) (AccountRiskConfig, error) {
	rows, err := q.QueryContext(ctx, `SELECT key,value FROM settings WHERE key=ANY($1::text[])`, pq.Array(accountRiskConfigKeys()))
	if err != nil {
		return defaultAccountRiskConfig(), err
	}
	defer func() { _ = rows.Close() }()
	values := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return defaultAccountRiskConfig(), err
		}
		values[key] = value
	}
	if err := rows.Err(); err != nil {
		return defaultAccountRiskConfig(), err
	}
	return parseAccountRiskConfig(values)
}

func parseAccountRiskConfig(values map[string]string) (AccountRiskConfig, error) {
	cfg := defaultAccountRiskConfig()
	var err error
	if v, ok := values[checkinModeKey]; ok {
		cfg.CheckinMode = v
	}
	if v, ok := values[registrationModeKey]; ok {
		cfg.RegistrationMode = v
	}
	if v, ok := values[registrationIdentityLimitKey]; ok {
		cfg.RegistrationIdentityLimitEnabled, err = strconv.ParseBool(v)
		if err != nil {
			return cfg, fmt.Errorf("read %s: %w", registrationIdentityLimitKey, err)
		}
	}
	if v, ok := values[associationRequireBrowserKey]; ok {
		cfg.AssociationRequireBrowser, err = strconv.ParseBool(v)
		if err != nil {
			return cfg, fmt.Errorf("read %s: %w", associationRequireBrowserKey, err)
		}
	}
	// The versioned indicator threshold takes precedence over the legacy category mirror.
	thresholdKey := associationThresholdKey
	if _, ok := values[associationThresholdV2Key]; ok {
		thresholdKey = associationThresholdV2Key
	}
	for key, field := range map[string]*int{windowMinutesKey: &cfg.WindowMinutes, challengeCountKey: &cfg.ChallengeCount, cooldownCountKey: &cfg.CooldownCount, cooldownMinutesKey: &cfg.CooldownMinutes, thresholdKey: &cfg.AssociationThreshold} {
		if v, ok := values[key]; ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				return cfg, fmt.Errorf("read %s: %w", key, err)
			}
			*field = n
		}
	}
	return cfg, cfg.validate()
}

func (s *CheckinService) AccountRiskConfig(ctx context.Context) (AccountRiskConfig, error) {
	return ReadAccountRiskConfig(ctx, s.settingRepo)
}

func (s *CheckinService) UpdateAccountRiskConfig(ctx context.Context, cfg AccountRiskConfig) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	return s.settingRepo.SetMultiple(ctx, map[string]string{
		checkinModeKey:               cfg.CheckinMode,
		registrationModeKey:          cfg.RegistrationMode,
		registrationIdentityLimitKey: strconv.FormatBool(cfg.RegistrationIdentityLimitEnabled),
		windowMinutesKey:             strconv.Itoa(cfg.WindowMinutes),
		challengeCountKey:            strconv.Itoa(cfg.ChallengeCount),
		cooldownCountKey:             strconv.Itoa(cfg.CooldownCount),
		cooldownMinutesKey:           strconv.Itoa(cfg.CooldownMinutes),
		// Serving and rolled-back instances still validate the legacy key against 1..3.
		associationThresholdKey:      strconv.Itoa(min(cfg.AssociationThreshold, legacyAssociationThresholdMax)),
		associationThresholdV2Key:    strconv.Itoa(cfg.AssociationThreshold),
		associationRequireBrowserKey: strconv.FormatBool(cfg.AssociationRequireBrowser),
	})
}
