//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"
	"github.com/Wei-Shaw/sub2api/ent/usercustomgroup"
	"github.com/Wei-Shaw/sub2api/ent/usercustomgroupmodel"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserCustomGroupRepositoryDeleteAndUnbindAPIKeys(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	owner, err := client.User.Create().
		SetEmail("custom-group-delete-owner-" + suffix + "@test.local").
		SetPasswordHash("test").
		Save(ctx)
	require.NoError(t, err)
	other, err := client.User.Create().
		SetEmail("custom-group-delete-other-" + suffix + "@test.local").
		SetPasswordHash("test").
		Save(ctx)
	require.NoError(t, err)

	group, err := client.UserCustomGroup.Create().
		SetUserID(owner.ID).
		SetName("delete-" + suffix).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	createKey := func(name, status string, customGroupID *int64) int64 {
		builder := client.APIKey.Create().
			SetUserID(owner.ID).
			SetKey("sk-" + name + "-" + suffix).
			SetName(name).
			SetStatus(status)
		if customGroupID != nil {
			builder.SetCustomGroupID(*customGroupID)
		}
		row, createErr := builder.Save(ctx)
		require.NoError(t, createErr)
		return row.ID
	}
	liveActiveID := createKey("live-active", service.StatusActive, &group.ID)
	liveDisabledID := createKey("live-disabled", service.StatusDisabled, &group.ID)
	deletedID := createKey("deleted", service.StatusActive, &group.ID)
	unrelatedID := createKey("unrelated", service.StatusActive, nil)
	_, err = client.APIKey.UpdateOneID(deletedID).SetDeletedAt(time.Now()).Save(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM api_keys WHERE user_id = $1", owner.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM user_custom_groups WHERE user_id = $1", owner.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id IN ($1, $2)", owner.ID, other.ID)
	})

	repo := &userCustomGroupRepository{client: client, db: integrationDB}

	_, err = repo.DeleteAndUnbindAPIKeys(ctx, group.ID, other.ID)
	require.ErrorIs(t, err, service.ErrUserCustomGroupNotFound)
	stillBound, err := client.APIKey.Query().Where(apikey.IDEQ(liveActiveID), apikey.CustomGroupIDEQ(group.ID)).Exist(ctx)
	require.NoError(t, err)
	require.True(t, stillBound)

	unboundCount, err := repo.DeleteAndUnbindAPIKeys(ctx, group.ID, owner.ID)
	require.NoError(t, err)
	require.Equal(t, 2, unboundCount)

	deletedGroup, err := client.UserCustomGroup.Query().
		Where(usercustomgroup.IDEQ(group.ID)).
		Only(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.Equal(t, service.StatusDisabled, deletedGroup.Status)
	require.NotNil(t, deletedGroup.DeletedAt)

	for _, id := range []int64{liveActiveID, liveDisabledID} {
		key, queryErr := client.APIKey.Get(ctx, id)
		require.NoError(t, queryErr)
		require.Nil(t, key.CustomGroupID)
	}
	deletedKey, err := client.APIKey.Query().Where(apikey.IDEQ(deletedID)).Only(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.NotNil(t, deletedKey.CustomGroupID)
	require.Equal(t, group.ID, *deletedKey.CustomGroupID)
	unrelatedKey, err := client.APIKey.Get(ctx, unrelatedID)
	require.NoError(t, err)
	require.Nil(t, unrelatedKey.CustomGroupID)
}

func TestUserCustomGroupRepositoryCreateMoreThan500Models(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	owner, err := client.User.Create().
		SetEmail("custom-group-many-models-" + suffix + "@test.local").
		SetPasswordHash("test").
		Save(ctx)
	require.NoError(t, err)

	source, err := client.Group.Create().
		SetName("custom-group-many-models-source-" + suffix).
		SetPlatform(service.PlatformOpenAI).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	customGroup := &service.UserCustomGroup{UserID: owner.ID, Name: "many-models-" + suffix, Status: service.StatusActive}
	models := make([]service.UserCustomGroupModelInput, 501)
	for i := range models {
		model := fmt.Sprintf("model-%d", i)
		models[i] = service.UserCustomGroupModelInput{PublicModel: model, SourceGroupID: source.ID, SourceModel: model}
	}

	t.Cleanup(func() {
		if customGroup.ID > 0 {
			_, _ = integrationDB.ExecContext(ctx, "DELETE FROM user_custom_group_models WHERE custom_group_id = $1", customGroup.ID)
			_, _ = integrationDB.ExecContext(ctx, "DELETE FROM user_custom_groups WHERE id = $1", customGroup.ID)
		}
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id = $1", owner.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM groups WHERE id = $1", source.ID)
	})

	repo := &userCustomGroupRepository{client: client, db: integrationDB}
	require.NoError(t, repo.Create(ctx, customGroup, models))

	count, err := client.UserCustomGroupModel.Query().Where(usercustomgroupmodel.CustomGroupIDEQ(customGroup.ID)).Count(ctx)
	require.NoError(t, err)
	require.Len(t, models, 501)
	require.Equal(t, 501, count)

	for i := range models {
		model := fmt.Sprintf("updated-model-%d", i)
		models[i] = service.UserCustomGroupModelInput{PublicModel: model, SourceGroupID: source.ID, SourceModel: model}
	}
	require.NoError(t, repo.Update(ctx, customGroup, &models))

	count, err = client.UserCustomGroupModel.Query().Where(usercustomgroupmodel.CustomGroupIDEQ(customGroup.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 501, count)
	updated, err := client.UserCustomGroupModel.Query().
		Where(usercustomgroupmodel.CustomGroupIDEQ(customGroup.ID), usercustomgroupmodel.PublicModelEQ("updated-model-0")).
		Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "updated-model-0", updated.SourceModel)
}

func TestUserCustomGroupRepositoryUnlinksSoftDeletedSource(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	owner, err := client.User.Create().
		SetEmail("custom-group-stale-source-owner-" + suffix + "@test.local").
		SetPasswordHash("test").
		Save(ctx)
	require.NoError(t, err)

	source, err := client.Group.Create().
		SetName("custom-group-stale-source-" + suffix).
		SetPlatform(service.PlatformOpenAI).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	customGroup, err := client.UserCustomGroup.Create().
		SetUserID(owner.ID).
		SetName("custom-group-stale-source-" + suffix).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.UserCustomGroupModel.Create().
		SetCustomGroupID(customGroup.ID).
		SetPublicModel("gpt-public").
		SetSourceGroupID(source.ID).
		SetSourceModel("gpt-source").
		Save(ctx)
	require.NoError(t, err)

	_, err = client.Group.UpdateOneID(source.ID).
		SetDeletedAt(time.Now()).
		Save(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM user_custom_group_models WHERE custom_group_id = $1", customGroup.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM user_custom_groups WHERE id = $1", customGroup.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id = $1", owner.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM groups WHERE id = $1", source.ID)
	})

	repo := &userCustomGroupRepository{client: client, db: integrationDB}
	groups, err := repo.ListByUserID(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Empty(t, groups[0].Models)
}

func TestUserCustomGroupEditWhileSourcePaused(t *testing.T) {
	f := newGroupCascadeFixture(t)
	ctx := context.Background()
	client := testEntClient(t)
	svc := service.NewUserCustomGroupService(NewUserCustomGroupRepository(client, integrationDB), NewUserRepository(client, integrationDB), NewGroupRepository(client, integrationDB), nil, nil, nil)
	setStatus := func(status string) {
		t.Helper()
		_, err := client.Group.UpdateOneID(f.source).SetStatus(status).Save(ctx)
		require.NoError(t, err)
	}
	get := func() *service.UserCustomGroup {
		t.Helper()
		g, err := svc.Get(ctx, f.owner, f.mixed)
		require.NoError(t, err)
		return g
	}

	setStatus(service.StatusDisabled)
	paused := get()
	require.Len(t, paused.Models, 1)
	require.Equal(t, "kept", paused.Models[0].PublicModel)
	require.Len(t, paused.SuspendedModelIDs, 1)

	// An editor opened before the pause can still include the exact old route.
	selected := []service.UserCustomGroupModelInput{
		{PublicModel: "my-choice", SourceGroupID: f.kept, SourceModel: "kept"},
		{PublicModel: "removed", SourceGroupID: f.source, SourceModel: "removed"},
	}
	g, err := svc.Update(ctx, f.owner, f.mixed, service.UpdateUserCustomGroupRequest{Models: &selected})
	require.NoError(t, err)
	require.Len(t, g.Models, 1)
	require.Equal(t, "my-choice", g.Models[0].PublicModel)
	require.Equal(t, paused.SuspendedModelIDs, g.SuspendedModelIDs)

	setStatus(service.StatusActive)
	_, err = client.Group.UpdateOneID(f.source).SetName(fmt.Sprintf("renamed-%d", f.source)).Save(ctx)
	require.NoError(t, err)
	// An editor opened during the pause saves after the source is restored.
	selected = selected[:1]
	g, err = svc.Update(ctx, f.owner, f.mixed, service.UpdateUserCustomGroupRequest{Models: &selected, PreserveModelIDs: paused.SuspendedModelIDs})
	require.NoError(t, err)
	require.Len(t, g.Models, 2)
	require.Empty(t, g.SuspendedModelIDs)
	restored, err := svc.Get(ctx, f.owner, f.emptied)
	require.NoError(t, err)
	require.Len(t, restored.Models, 1)
	require.Equal(t, "removed", restored.Models[0].PublicModel)
	require.Equal(t, fmt.Sprintf("renamed-%d", f.source), restored.Models[0].SourceGroup.Name)

	_, err = client.Group.UpdateOneID(f.source).SetDeletedAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	g = get()
	require.Len(t, g.Models, 1)
	require.Equal(t, "my-choice", g.Models[0].PublicModel)
	require.Empty(t, g.SuspendedModelIDs)
	empty, err := svc.Get(ctx, f.owner, f.emptied)
	require.NoError(t, err)
	require.Empty(t, empty.Models)
	require.Empty(t, empty.SuspendedModelIDs)
}
