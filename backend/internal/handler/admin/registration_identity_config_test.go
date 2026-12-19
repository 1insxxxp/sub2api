//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type registrationConfigRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r *registrationConfigRepo) GetMultiple(_ context.Context, _ []string) (map[string]string, error) {
	return r.values, nil
}

func (r *registrationConfigRepo) SetMultiple(_ context.Context, values map[string]string) error {
	for key, value := range values {
		r.values[key] = value
	}
	return nil
}

func TestRegistrationIdentityConfigPreservesOmittedField(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stored string
		input  *bool
		want   bool
	}{
		{"legacy default", "", nil, true},
		{"legacy disabled", "false", nil, false},
		{"disable", "true", registrationLimitBoolPtr(false), false},
		{"enable", "false", registrationLimitBoolPtr(true), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &registrationConfigRepo{values: map[string]string{}}
			if tc.stored != "" {
				repo.values["account_risk_registration_identity_limit_enabled"] = tc.stored
			}
			svc := service.NewCheckinService(nil, nil, nil)
			svc.SetSettingRepository(repo)
			h := &CheckinHandler{checkinService: svc}
			body := map[string]any{"checkin_mode": "observe", "registration_mode": "observe", "window_minutes": 5, "challenge_count": 3, "cooldown_count": 6, "cooldown_minutes": 15, "association_threshold": 2, "association_require_browser": true}
			if tc.input != nil {
				body["registration_identity_limit_enabled"] = *tc.input
			}
			payload, err := json.Marshal(body)
			require.NoError(t, err)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest("PUT", "/config", strings.NewReader(string(payload)))
			c.Request.Header.Set("Content-Type", "application/json")
			h.UpdateAccountRiskConfig(c)
			require.Equal(t, 200, recorder.Code, recorder.Body.String())
			cfg, err := svc.AccountRiskConfig(context.Background())
			require.NoError(t, err)
			require.Equal(t, tc.want, cfg.RegistrationIdentityLimitEnabled)
		})
	}
}

func registrationLimitBoolPtr(value bool) *bool { return &value }
