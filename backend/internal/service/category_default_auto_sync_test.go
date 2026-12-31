package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/gemini"
	"github.com/stretchr/testify/require"
)

func TestCategoryDefaultGeminiResourceName(t *testing.T) {
	ctx := context.Background()
	user := &User{ID: 2, Status: StatusActive}
	const name = "ais/gemini-3.8-flash"
	source := categoryDefaultSource(1, "gemini", map[string]any{name: "gemini-3.8-flash"})
	svc, store := categoryDefaultPublishSource(t, source, "gemini")
	models, err := svc.ModelsForUser(ctx, 100, user, PlatformGemini)
	require.NoError(t, err)
	require.Equal(t, []string{name}, models)
	resource := gemini.FallbackModel(models[0]).Name
	route, err := svc.ResolveForUser(ctx, 100, user, resource)
	require.NoError(t, err)
	require.Equal(t, name, route.SourceModel)
	require.Equal(t, name, route.PublicModel)
	require.Equal(t, source.Group.ID, route.SourceGroup.ID)
	for _, invalid := range []string{"gemini-3.8-flash", "models/models/" + name, "other/" + name} {
		_, err = svc.ResolveForUser(ctx, 100, user, invalid)
		require.ErrorIs(t, err, ErrCategoryDefaultModelNotAllowed)
	}
	source.Group.IsExclusive = true
	_, err = svc.ResolveForUser(ctx, 100, user, resource)
	require.ErrorIs(t, err, ErrCategoryDefaultModelNotAllowed)
	source.Group.IsExclusive = false
	other := categoryDefaultSource(2, "literal", map[string]any{resource: "different"})
	store.sources = append(store.sources, other)
	store.config.SourceGroupIDs = append(store.config.SourceGroupIDs, other.Group.ID)
	route, err = svc.ResolveForUser(ctx, 100, user, resource)
	require.NoError(t, err)
	require.Equal(t, other.Group.ID, route.SourceGroup.ID, "an explicit model name must win")
	other.Group.IsExclusive = true
	_, err = svc.ResolveForUser(ctx, 100, user, resource)
	require.ErrorIs(t, err, ErrCategoryDefaultModelNotAllowed, "never skip a restricted literal match")
	other.Group.IsExclusive = false
	other.Accounts[0].Credentials["model_mapping"] = map[string]any{name: "another-target"}
	_, err = svc.ResolveForUser(ctx, 100, user, resource)
	require.ErrorIs(t, err, ErrCategoryDefaultModelConflict, "a resource name must not bypass a conflict")
}

func TestCategoryDefaultFilteredPassthroughUsesPublicKeysOnly(t *testing.T) {
	ctx := context.Background()
	user := &User{ID: 2, Status: StatusActive}
	const name = "custom/model-a"
	source := categoryDefaultSource(1, "filtered", map[string]any{name: "ignored-target"})
	source.Group.Platform = PlatformOpenAI
	account := &source.Accounts[0]
	account.Platform, account.Type = PlatformOpenAI, AccountTypeAPIKey
	account.Extra = map[string]any{"openai_passthrough": true, "openai_passthrough_model_filter": true}
	require.True(t, account.IsModelSupported(name))
	svc, _ := categoryDefaultPublishSource(t, source, "openai")
	models, err := svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Equal(t, []string{name}, models)
	route, err := svc.ResolveForUser(ctx, 100, user, name)
	require.NoError(t, err)
	require.Equal(t, name, route.SourceModel)
	source.Group.ModelAllowlist = GroupModelAllowlist{Enabled: true, Models: []string{name, "ignored-target", "gpt-5"}}
	for _, denied := range []string{"ignored-target", "gpt-5", "models/" + name} {
		_, err = svc.ResolveForUser(ctx, 100, user, denied)
		require.ErrorIs(t, err, ErrCategoryDefaultModelNotAllowed)
	}
	source.Group.ModelAllowlist = GroupModelAllowlist{}
	account.Extra["openai_passthrough_model_filter"] = false
	models, err = svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.NotContains(t, models, name, "unfiltered passthrough ignores stale mappings")
}

func TestCategoryDefaultAutoFollowDeclarationsWithoutPublishing(t *testing.T) {
	ctx := context.Background()
	svc, store := categoryDefaultPublishSource(t, categoryDefaultSource(1, "source", map[string]any{"old": "gemini-2.5-flash"}), "gemini")
	user := &User{ID: 2, Status: StatusActive}
	revision := store.config.Revision
	storedModels := append([]CategoryDefaultPublishedModel(nil), store.config.Models...)
	store.config.InvalidatedModels = []string{"old", "renamed"}
	store.sources[0].Accounts[0].Credentials["model_mapping"] = map[string]any{"renamed": "gemini-2.5-pro", "added": "gemini-2.5-flash"}
	store.sources[0].Group.RateMultiplier = 2.5
	reset := time.Now().Add(time.Hour)
	store.sources[0].Accounts[0].RateLimitResetAt = &reset

	models, err := svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Equal(t, []string{"added", "renamed"}, models)
	_, err = svc.ResolveForUser(ctx, 100, user, "old")
	require.ErrorIs(t, err, ErrCategoryDefaultModelNotAllowed)
	route, err := svc.ResolveForUser(ctx, 100, user, "renamed")
	require.NoError(t, err)
	require.Equal(t, int64(1), route.SourceGroup.ID)
	require.Equal(t, "renamed", route.SourceModel)
	require.Equal(t, 2.5, route.SourceGroup.RateMultiplier)

	store.sources[0].Accounts[0].Credentials["model_mapping"] = map[string]any{"old": "gemini-2.5-flash"}
	models, err = svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Equal(t, []string{"old"}, models, "a restored declaration must not remain latched by historical invalidation")
	require.Equal(t, revision, store.config.Revision)
	require.Equal(t, storedModels, store.config.Models, "reads must never republish or mutate the persisted manifest")
}

func TestCategoryDefaultAutoFollowAdminListAndPreviewUseCurrentOldSources(t *testing.T) {
	ctx := context.Background()
	svc, store := categoryDefaultPublishSource(t, categoryDefaultSource(1, "source", map[string]any{"old": "gemini-2.5-flash"}), "gemini")
	store.sources[0].Accounts[0].Credentials["model_mapping"] = map[string]any{"current": "gemini-2.5-pro"}
	store.config.InvalidatedModels = []string{"old"}
	store.config.Enabled = false
	configs, err := svc.List(ctx)
	require.NoError(t, err)
	for _, config := range configs {
		if config.Category == "gemini" {
			require.False(t, config.Enabled)
			require.Equal(t, 1, config.ModelsCount)
			require.Len(t, config.Models, 1)
			require.Equal(t, "current", config.Models[0].PublicModel)
		}
	}
	preview, err := svc.Preview(ctx, "gemini", []int64{1})
	require.NoError(t, err)
	require.Empty(t, preview.Added)
	require.Empty(t, preview.Modified)
	require.Empty(t, preview.Removed)
	require.Len(t, preview.Unchanged, 1)
	require.Equal(t, "current", preview.Unchanged[0].PublicModel)
	require.Equal(t, "old", store.config.Models[0].PublicModel)
}

func TestCategoryDefaultAutoFollowConflictIsGlobalAndRecovers(t *testing.T) {
	ctx := context.Background()
	first := categoryDefaultSource(1, "first", map[string]any{"shared": "gemini-2.5-flash", "safe": "gemini-2.5-pro"})
	second := categoryDefaultSource(2, "private", map[string]any{"other": "gemini-2.5-pro"})
	second.Group.IsExclusive = true
	store := &categoryDefaultStoreFake{sources: []CategoryDefaultSourceSnapshot{first, second}}
	svc := NewCategoryDefaultGroupService(store, nil)
	preview, err := svc.Preview(ctx, "gemini", []int64{1, 2})
	require.NoError(t, err)
	_, err = svc.Apply(ctx, "gemini", CategoryDefaultGroupApplyRequest{SourceGroupIDs: []int64{1, 2}, PreviewHash: preview.PreviewHash})
	require.NoError(t, err)
	user := &User{ID: 3, Status: StatusActive, RestrictPublicGroups: true, AllowedGroups: []int64{1}}
	store.sources[1].Accounts[0].Credentials["model_mapping"] = map[string]any{"SHARED": "gemini-2.5-pro"}
	models, err := svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Equal(t, []string{"safe"}, models)
	_, err = svc.ResolveForUser(ctx, 100, user, "shared")
	require.ErrorIs(t, err, ErrCategoryDefaultModelConflict, "lack of permission to the second source must not select the first")
	store.sources[1].Accounts[0].Credentials["model_mapping"] = map[string]any{"other": "gemini-2.5-pro"}
	store.config.InvalidatedModels = []string{"shared"}
	models, err = svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Equal(t, []string{"safe", "shared"}, models)
	user.AllowedGroups = nil
	models, err = svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Empty(t, models)
}

func TestCategoryDefaultEmptySourceIsUnavailableOnlyForAuthorizedPublishedModel(t *testing.T) {
	ctx := context.Background()
	const model = "ais/gemini-3.8-flash"
	source := categoryDefaultSource(1, "source", map[string]any{model: "gemini-3.8-flash"})
	svc, store := categoryDefaultPublishSource(t, source, "gemini")
	user := &User{ID: 2, Status: StatusActive}
	resolve := func(name string) error {
		route, err := svc.ResolveForUser(ctx, 100, user, name)
		if err != nil {
			require.Nil(t, route)
		} else {
			require.Equal(t, source.Group.ID, route.SourceGroup.ID)
		}
		return err
	}
	require.NoError(t, resolve(model))
	store.sources[0].Accounts = nil
	require.ErrorIs(t, resolve("AIS/Gemini-3.8-flash"), ErrCategoryDefaultNoCapacity)
	require.ErrorIs(t, resolve("made-up"), ErrCategoryDefaultModelNotAllowed)
	user.RestrictPublicGroups = true
	require.ErrorIs(t, resolve(model), ErrCategoryDefaultModelNotAllowed)
	user.RestrictPublicGroups = false
	source.Group.ModelAllowlist = GroupModelAllowlist{Enabled: true, Models: []string{"another"}}
	require.ErrorIs(t, resolve(model), ErrCategoryDefaultModelNotAllowed)
	source.Group.ModelAllowlist = GroupModelAllowlist{}
	store.sources[0].Accounts = source.Accounts
	require.NoError(t, resolve(model))
	store.sources[0].Accounts[0].Schedulable = false
	require.ErrorIs(t, resolve(model), ErrCategoryDefaultNoCapacity)
	store.config.SourceGroupIDs = nil
	require.ErrorIs(t, resolve(model), ErrCategoryDefaultModelNotAllowed)
}

func TestCategoryDefaultAutoFollowEmptyAccountPoolDoesNotInventModels(t *testing.T) {
	ctx := context.Background()
	svc, store := categoryDefaultPublishSource(t, categoryDefaultSource(1, "source", map[string]any{"old": "gemini-2.5-flash"}), "gemini")
	store.sources[0].Accounts = nil
	user := &User{ID: 2, Status: StatusActive}
	models, err := svc.ModelsForUser(ctx, 100, user, "")
	require.NoError(t, err)
	require.Empty(t, models)
	_, err = svc.Preview(ctx, "gemini", []int64{1})
	require.ErrorIs(t, err, ErrCategoryDefaultUnboundedSource, "saving must not replace an empty source with the platform defaults")
}

func TestCategoryDefaultAutoFollowDeletionWithStaleAllowlistOrAlias(t *testing.T) {
	for _, kind := range []string{"allowlist", "alias"} {
		t.Run(kind, func(t *testing.T) {
			source := categoryDefaultSource(1, "source", map[string]any{"a": "upstream-a", "b": "upstream-b"})
			if kind == "allowlist" {
				source.Group.ModelAllowlist = GroupModelAllowlist{Enabled: true, Models: []string{"a", "b"}}
			} else {
				source.Group.ModelAliases = []domain.ModelAlias{{Alias: "alias-a", UpstreamModel: "a"}}
			}
			svc, store := categoryDefaultPublishSource(t, source, "gemini")
			store.sources[0].Accounts[0].Credentials["model_mapping"] = map[string]any{"b": "upstream-b"}
			models, err := svc.ModelsForUser(context.Background(), 100, &User{ID: 2, Status: StatusActive}, "")
			require.NoError(t, err)
			require.Equal(t, []string{"b"}, models)
		})
	}
}

func TestCategoryDefaultAutoFollowStatusReturnsCurrentCounts(t *testing.T) {
	svc, store := categoryDefaultPublishSource(t, categoryDefaultSource(1, "source", map[string]any{"a": "upstream-a"}), "gemini")
	store.sources[0].Accounts[0].Credentials["model_mapping"] = map[string]any{"a": "upstream-a", "b": "upstream-b"}
	for _, enabled := range []bool{false, true} {
		config, err := svc.SetStatus(context.Background(), "gemini", enabled)
		require.NoError(t, err)
		require.Equal(t, enabled, config.Enabled)
		require.Equal(t, 2, config.ModelsCount)
		require.Len(t, config.Models, 2)
	}
}
