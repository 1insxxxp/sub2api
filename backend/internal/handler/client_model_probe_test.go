//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestClientModelProbeRejectsModelsOutsidePublicCatalog(t *testing.T) {
	h, r, slots := probeExecutionFixture(t, service.PlatformGemini, 1)
	r.group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"public-model"}}
	for _, model := range []string{"private-model", "native-model", " public-model", "", "public-model\n"} {
		_, err := h.ExecuteClientModelProbe(context.Background(), r.group, model)
		require.ErrorIs(t, err, service.ErrModelProbeInvalid)
	}
	require.Empty(t, slots.ids, "catalog validation must precede account admission")
}

func TestModelProbeSourceTracksForwardResultAndLastAttempt(t *testing.T) {
	h, r, _ := probeExecutionFixture(t, service.PlatformGemini, 2)
	r.group.Name = "source group"
	result, err := h.executeModelProbe(r, func(_ *gin.Context, _ *modelProbeRoute, a *service.Account) (*modelProbeForwardResult, error) {
		if a.ID == 71 {
			return nil, &service.UpstreamFailoverError{StatusCode: 502}
		}
		result := completeProbeForward()
		result.UpstreamModel = "adapter-resolved-model"
		return result, nil
	})
	require.NoError(t, err)
	require.Equal(t, "success", result.Status)
	require.Equal(t, &service.ModelProbeSource{
		AccountID: 72, AccountName: "account-72", Platform: service.PlatformGemini,
		AccountType: service.AccountTypeAPIKey, GroupID: 7, GroupName: "source group", UpstreamModel: "adapter-resolved-model",
	}, result.Source)
	body, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(body), "account-72", "internal execution metadata must not leak through existing probe APIs")
}

func TestModelProbeSourceAbsentWhenNoRequestWasSent(t *testing.T) {
	h, r, _ := probeExecutionFixture(t, service.PlatformGemini, 0)
	result, err := h.executeModelProbe(r, func(*gin.Context, *modelProbeRoute, *service.Account) (*modelProbeForwardResult, error) {
		t.Fatal("no account should be forwarded")
		return nil, nil
	})
	require.NoError(t, err)
	require.Nil(t, result.Source)
}

func TestModelProbeSourceKeepsFinalFailedAccount(t *testing.T) {
	h, r, _ := probeExecutionFixture(t, service.PlatformGemini, 2)
	result, err := h.executeModelProbe(r, func(*gin.Context, *modelProbeRoute, *service.Account) (*modelProbeForwardResult, error) {
		return nil, &service.UpstreamFailoverError{StatusCode: 502}
	})
	require.NoError(t, err)
	require.Equal(t, "failed", result.Status)
	require.NotNil(t, result.Source)
	require.Equal(t, int64(72), result.Source.AccountID)
	require.Empty(t, result.Source.UpstreamModel, "a failed adapter without a result must not invent a model")
}
