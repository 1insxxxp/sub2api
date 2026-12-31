package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	qqModelMonitorConfigKey = "admin_qq_model_monitor_config_v1"
	qqModelMonitorStatusKey = "admin_qq_model_monitor_status_v1"
	qqModelMonitorMaxGroups = 100
	qqModelMonitorMaxModels = 100
)

var (
	ErrQQModelMonitorInvalid  = errors.New("invalid QQ model monitor request")
	ErrQQModelMonitorConflict = errors.New("QQ model monitor configuration has changed")
	qqMonitorGroupIDRE        = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
	qqMonitorModelRE          = regexp.MustCompile(`^[A-Za-z0-9\p{Han}][A-Za-z0-9\p{Han}._:/-]{0,159}$`)
)

type QQModelMonitorGroup struct {
	GroupID           string    `json:"group_id"`
	GroupName         string    `json:"group_name,omitempty"`
	GroupRemark       string    `json:"group_remark,omitempty"`
	Origin            string    `json:"origin,omitempty"`
	Enabled           bool      `json:"enabled"`
	Models            []string  `json:"models"`
	UsageModels       *[]string `json:"usage_models,omitempty"`
	SuccessRateModels *[]string `json:"success_rate_models,omitempty"`
}

type QQModelMonitorConfig struct {
	Version string                `json:"version"`
	Groups  []QQModelMonitorGroup `json:"groups"`
}

type QQModelMonitorRegistration struct {
	GroupID   string   `json:"group_id"`
	GroupName string   `json:"group_name,omitempty"`
	Origin    string   `json:"origin"`
	Models    []string `json:"models,omitempty"`
}

type QQModelMonitorConfigTransactionRepository interface {
	WithQQModelMonitorConfigTx(context.Context, func(SettingRepository) error) error
}

type QQModelMonitorResult struct {
	Model      string `json:"model"`
	Status     string `json:"status"`
	DurationMS int64  `json:"duration_ms"`
}

type QQModelMonitorGroupStatus struct {
	GroupID      string                 `json:"group_id"`
	LastRunAt    string                 `json:"last_run_at,omitempty"`
	LastStatus   string                 `json:"last_status"`
	ModelResults []QQModelMonitorResult `json:"model_results"`
}

type QQModelMonitorStatus struct {
	Version string                      `json:"version"`
	Groups  []QQModelMonitorGroupStatus `json:"groups"`
}

type QQModelMonitorService struct{ settings *SettingService }

func NewQQModelMonitorService(settings *SettingService) *QQModelMonitorService {
	return &QQModelMonitorService{settings: settings}
}

func (s *SettingService) GetStoredValue(ctx context.Context, key string) (string, error) {
	if s == nil || s.settingRepo == nil {
		return "", errors.New("settings unavailable")
	}
	return s.settingRepo.GetValue(ctx, key)
}

func (s *SettingService) SetStoredValues(ctx context.Context, values map[string]string) error {
	if s == nil || s.settingRepo == nil {
		return errors.New("settings unavailable")
	}
	return s.settingRepo.SetMultiple(ctx, values)
}

func normalizeQQModelMonitorConfig(input []QQModelMonitorGroup) ([]QQModelMonitorGroup, string, error) {
	if len(input) > qqModelMonitorMaxGroups {
		return nil, "", ErrQQModelMonitorInvalid
	}
	groups := make([]QQModelMonitorGroup, 0, len(input))
	seenGroups := make(map[string]struct{}, len(input))
	for _, item := range input {
		id := strings.TrimSpace(item.GroupID)
		if !qqMonitorGroupIDRE.MatchString(id) || len(item.GroupName) > 160 || len(item.GroupRemark) > 160 || len(item.Origin) > 240 || (item.Origin != "" && !strings.Contains(item.Origin, ":GroupMessage:")) || len(item.Models) > qqModelMonitorMaxModels {
			return nil, "", ErrQQModelMonitorInvalid
		}
		if _, ok := seenGroups[id]; ok {
			return nil, "", ErrQQModelMonitorInvalid
		}
		seenGroups[id] = struct{}{}
		models := make([]string, 0, len(item.Models))
		seenModels := make(map[string]struct{}, len(item.Models))
		for _, raw := range item.Models {
			model := strings.TrimSpace(raw)
			if !qqMonitorModelRE.MatchString(model) {
				return nil, "", ErrQQModelMonitorInvalid
			}
			if _, ok := seenModels[model]; ok {
				continue
			}
			seenModels[model] = struct{}{}
			models = append(models, model)
		}
		usageModels, err := normalizeQQMonitorClassifiedModels(models, item.UsageModels)
		if err != nil {
			return nil, "", err
		}
		successRateModels, err := normalizeQQMonitorClassifiedModels(models, item.SuccessRateModels)
		if err != nil {
			return nil, "", err
		}
		if usageModels != nil && successRateModels != nil {
			usageSet := make(map[string]struct{}, len(*usageModels))
			for _, model := range *usageModels {
				usageSet[strings.ToLower(model)] = struct{}{}
			}
			for _, model := range *successRateModels {
				if _, overlap := usageSet[strings.ToLower(model)]; overlap {
					return nil, "", ErrQQModelMonitorInvalid
				}
			}
		}
		groups = append(groups, QQModelMonitorGroup{
			GroupID: id, GroupName: strings.TrimSpace(item.GroupName), GroupRemark: strings.TrimSpace(item.GroupRemark),
			Origin: strings.TrimSpace(item.Origin), Enabled: item.Enabled, Models: models,
			UsageModels: usageModels, SuccessRateModels: successRateModels,
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].GroupID < groups[j].GroupID })
	canonical, err := json.Marshal(groups)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(canonical)
	return groups, hex.EncodeToString(sum[:]), nil
}

func normalizeQQMonitorClassifiedModels(models []string, configured *[]string) (*[]string, error) {
	if configured == nil {
		return nil, nil
	}
	canonical := make(map[string]string, len(models))
	for _, model := range models {
		canonical[strings.ToLower(model)] = model
	}
	selected := make([]string, 0, len(*configured))
	seen := make(map[string]struct{}, len(*configured))
	for _, raw := range *configured {
		model := strings.TrimSpace(raw)
		key := strings.ToLower(model)
		canonicalModel, exists := canonical[key]
		if !exists {
			return nil, ErrQQModelMonitorInvalid
		}
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		selected = append(selected, canonicalModel)
	}
	return &selected, nil
}

func (s *QQModelMonitorService) GetConfig(ctx context.Context) (*QQModelMonitorConfig, error) {
	if s == nil || s.settings == nil || s.settings.settingRepo == nil {
		return nil, errors.New("QQ model monitor unavailable")
	}
	return readQQMonitorConfig(ctx, s.settings.settingRepo)
}

func readQQMonitorConfig(ctx context.Context, repo SettingRepository) (*QQModelMonitorConfig, error) {
	raw, err := repo.GetValue(ctx, qqModelMonitorConfigKey)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, err
	}
	if strings.TrimSpace(raw) == "" {
		groups := []QQModelMonitorGroup{}
		_, version, _ := normalizeQQModelMonitorConfig(groups)
		return &QQModelMonitorConfig{Version: version, Groups: groups}, nil
	}
	var payload struct {
		Groups []QQModelMonitorGroup `json:"groups"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, ErrQQModelMonitorInvalid
	}
	groups, version, err := normalizeQQModelMonitorConfig(payload.Groups)
	if err != nil {
		return nil, err
	}
	return &QQModelMonitorConfig{Version: version, Groups: groups}, nil
}

func (s *QQModelMonitorService) changeConfig(ctx context.Context, change func(*QQModelMonitorConfig) ([]QQModelMonitorGroup, error)) (*QQModelMonitorConfig, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("QQ model monitor unavailable")
	}
	tx, ok := s.settings.settingRepo.(QQModelMonitorConfigTransactionRepository)
	if !ok {
		return nil, errors.New("QQ model monitor config transaction unavailable")
	}
	var saved *QQModelMonitorConfig
	err := tx.WithQQModelMonitorConfigTx(ctx, func(repo SettingRepository) error {
		current, err := readQQMonitorConfig(ctx, repo)
		if err != nil {
			return err
		}
		input, err := change(current)
		if err != nil {
			return err
		}
		groups, version, err := normalizeQQModelMonitorConfig(input)
		if err != nil {
			return err
		}
		saved = &QQModelMonitorConfig{Version: version, Groups: groups}
		if version == current.Version {
			return nil
		}
		payload, err := json.Marshal(saved)
		if err != nil {
			return err
		}
		return repo.Set(ctx, qqModelMonitorConfigKey, string(payload))
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *QQModelMonitorService) SaveConfig(ctx context.Context, expected string, input []QQModelMonitorGroup) (*QQModelMonitorConfig, error) {
	return s.changeConfig(ctx, func(current *QQModelMonitorConfig) ([]QQModelMonitorGroup, error) {
		if expected != current.Version {
			return nil, ErrQQModelMonitorConflict
		}
		for _, group := range input {
			if group.Enabled && len(group.Models) == 0 {
				return nil, ErrQQModelMonitorInvalid
			}
		}
		return input, nil
	})
}

func (s *QQModelMonitorService) RegisterGroup(ctx context.Context, req QQModelMonitorRegistration) (*QQModelMonitorGroup, error) {
	adapter, id, found := strings.Cut(req.Origin, ":GroupMessage:")
	if !found || adapter == "" || strings.TrimSpace(adapter) != adapter || strings.Contains(adapter, ":") ||
		strings.IndexFunc(adapter, unicode.IsControl) >= 0 || id != req.GroupID || !qqMonitorGroupIDRE.MatchString(id) ||
		len(req.Models) > qqModelMonitorMaxModels {
		return nil, ErrQQModelMonitorInvalid
	}
	group := QQModelMonitorGroup{GroupID: id, Origin: req.Origin}
	cfg, err := s.changeConfig(ctx, func(current *QQModelMonitorConfig) ([]QQModelMonitorGroup, error) {
		groups := current.Groups
		index := slices.IndexFunc(groups, func(g QQModelMonitorGroup) bool { return g.GroupID == id })
		if index >= 0 {
			group = groups[index]
			group.Origin = req.Origin
		}
		if name := strings.TrimSpace(req.GroupName); name != "" && name != id {
			group.GroupName = name
		}
		if req.Models != nil {
			group.Enabled = len(req.Models) > 0
			if group.Enabled {
				group.Models = appendQQMonitorModels(group.Models, req.Models)
			} else {
				group.Models = []string{}
				group.UsageModels = nil
				group.SuccessRateModels = nil
			}
		}
		if index < 0 {
			return append(groups, group), nil
		}
		groups[index] = group
		return groups, nil
	})
	if err != nil {
		return nil, err
	}
	for i := range cfg.Groups {
		if cfg.Groups[i].GroupID == id {
			return &cfg.Groups[i], nil
		}
	}
	return nil, ErrQQModelMonitorInvalid
}

// The bot's legacy command adds models case-insensitively and keeps their display names.
func appendQQMonitorModels(existing, requested []string) []string {
	models := slices.Clone(existing)
	seen := make(map[string]bool, len(existing))
	for _, model := range existing {
		seen[strings.ToLower(model)] = true
	}
	for _, model := range requested {
		key := strings.ToLower(strings.TrimSpace(model))
		if !seen[key] {
			models = append(models, model)
			seen[key] = true
		}
	}
	return models
}

func (s *QQModelMonitorService) SaveStatus(ctx context.Context, status QQModelMonitorStatus) error {
	if s == nil || s.settings == nil || len(status.Groups) > qqModelMonitorMaxGroups || len(status.Version) > 80 {
		return ErrQQModelMonitorInvalid
	}
	seen := make(map[string]struct{}, len(status.Groups))
	for _, group := range status.Groups {
		if !qqMonitorGroupIDRE.MatchString(group.GroupID) || len(group.ModelResults) > qqModelMonitorMaxModels || len(group.LastRunAt) > 40 || (group.LastStatus != "success" && group.LastStatus != "error" && group.LastStatus != "timeout" && group.LastStatus != "") {
			return ErrQQModelMonitorInvalid
		}
		if _, ok := seen[group.GroupID]; ok {
			return ErrQQModelMonitorInvalid
		}
		seen[group.GroupID] = struct{}{}
		for _, result := range group.ModelResults {
			if !qqMonitorModelRE.MatchString(result.Model) || (result.Status != "success" && result.Status != "error" && result.Status != "timeout") || result.DurationMS < 0 || result.DurationMS > int64((30*time.Minute)/time.Millisecond) {
				return ErrQQModelMonitorInvalid
			}
		}
	}
	payload, err := json.Marshal(status)
	if err != nil {
		return err
	}
	return s.settings.SetStoredValues(ctx, map[string]string{qqModelMonitorStatusKey: string(payload)})
}

func (s *QQModelMonitorService) GetStatus(ctx context.Context) (*QQModelMonitorStatus, error) {
	raw, err := s.settings.GetStoredValue(ctx, qqModelMonitorStatusKey)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, err
	}
	if strings.TrimSpace(raw) == "" {
		return &QQModelMonitorStatus{Groups: []QQModelMonitorGroupStatus{}}, nil
	}
	var status QQModelMonitorStatus
	if err := json.Unmarshal([]byte(raw), &status); err != nil || len(status.Groups) > qqModelMonitorMaxGroups {
		return nil, ErrQQModelMonitorInvalid
	}
	return &status, nil
}
