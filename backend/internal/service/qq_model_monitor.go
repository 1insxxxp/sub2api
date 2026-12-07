package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	qqModelMonitorConfigKey = "admin_qq_model_monitor_config_v1"
	qqModelMonitorStatusKey = "admin_qq_model_monitor_status_v1"
	qqModelMonitorMaxGroups = 100
	qqModelMonitorMaxModels = 100
)

var (
	ErrQQModelMonitorInvalid = errors.New("invalid QQ model monitor request")
	qqMonitorGroupIDRE       = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
	qqMonitorModelRE         = regexp.MustCompile(`^[A-Za-z0-9\p{Han}][A-Za-z0-9\p{Han}._:/-]{0,159}$`)
)

type QQModelMonitorGroup struct {
	GroupID   string   `json:"group_id"`
	GroupName string   `json:"group_name,omitempty"`
	Origin    string   `json:"origin,omitempty"`
	Enabled   bool     `json:"enabled"`
	Models    []string `json:"models"`
}

type QQModelMonitorConfig struct {
	Version string                `json:"version"`
	Groups  []QQModelMonitorGroup `json:"groups"`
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
		if !qqMonitorGroupIDRE.MatchString(id) || len(item.GroupName) > 160 || len(item.Origin) > 240 || (item.Origin != "" && !strings.Contains(item.Origin, ":GroupMessage:")) || len(item.Models) > qqModelMonitorMaxModels {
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
		groups = append(groups, QQModelMonitorGroup{GroupID: id, GroupName: strings.TrimSpace(item.GroupName), Origin: strings.TrimSpace(item.Origin), Enabled: item.Enabled, Models: models})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].GroupID < groups[j].GroupID })
	canonical, err := json.Marshal(groups)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(canonical)
	return groups, hex.EncodeToString(sum[:]), nil
}

func (s *QQModelMonitorService) GetConfig(ctx context.Context) (*QQModelMonitorConfig, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("QQ model monitor unavailable")
	}
	raw, err := s.settings.GetStoredValue(ctx, qqModelMonitorConfigKey)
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

func (s *QQModelMonitorService) SaveConfig(ctx context.Context, input []QQModelMonitorGroup) (*QQModelMonitorConfig, error) {
	groups, version, err := normalizeQQModelMonitorConfig(input)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(struct {
		Groups []QQModelMonitorGroup `json:"groups"`
	}{Groups: groups})
	if err != nil {
		return nil, err
	}
	if err := s.settings.SetStoredValues(ctx, map[string]string{qqModelMonitorConfigKey: string(payload)}); err != nil {
		return nil, err
	}
	return &QQModelMonitorConfig{Version: version, Groups: groups}, nil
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
