package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type previewModelsGroupService struct {
	service.AdminService
	group *service.Group
}

func (s *previewModelsGroupService) GetGroup(context.Context, int64) (*service.Group, error) {
	return s.group, nil
}

func TestGroupClientModelsMatchesPublicCatalog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, platform := range []string{
		service.PlatformOpenAI, service.PlatformAnthropic, service.PlatformGemini,
		service.PlatformAntigravity, service.PlatformGrok, service.PlatformComposite,
	} {
		for _, allowlist := range []bool{false, true} {
			name := platform + "/all"
			if allowlist {
				name = platform + "/allowlist"
			}
			t.Run(name, func(t *testing.T) {
				accountPlatform := platform
				if platform == service.PlatformComposite {
					accountPlatform = service.PlatformGemini
				}
				group := &service.Group{
					ID: 9, Platform: platform, Status: service.StatusActive, Hydrated: true,
					ModelAliases: []domain.ModelAlias{{Alias: "alias/model", UpstreamModel: "public/model"}},
				}
				if allowlist {
					group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"public/*", "alias/*"}}
				}
				h := newGatewayModelsHandlerForTest(&gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{
					9: {{ID: 1, Platform: accountPlatform, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true,
						Credentials: map[string]any{"model_mapping": map[string]any{"public/model": "upstream-private-model", "other/model": "upstream-other"}}}},
					10: {{ID: 2, Platform: accountPlatform, Credentials: map[string]any{"model_mapping": map[string]any{"another-group-only": "upstream"}}}},
				}})
				groupHandler := admin.NewGroupHandler(&previewModelsGroupService{group: group}, nil, nil, nil)
				router := gin.New()
				router.GET("/api/v1/admin/groups/:id/client-models", groupHandler.ClientModels(h.Models))
				preview := httptest.NewRecorder()
				router.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/9/client-models", nil))
				public := requestModelForTest(h, group, "", "")
				require.Equal(t, http.StatusOK, preview.Code, preview.Body.String())
				require.Equal(t, public.Code, preview.Code)
				require.JSONEq(t, public.Body.String(), preview.Body.String())
				require.Contains(t, preview.Body.String(), "public/model")
				require.NotContains(t, preview.Body.String(), "upstream-private-model")
				require.NotContains(t, preview.Body.String(), "another-group-only")
				if allowlist {
					require.NotContains(t, preview.Body.String(), "other/model")
				}
			})
		}
	}
}
