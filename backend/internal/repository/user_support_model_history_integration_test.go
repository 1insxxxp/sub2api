//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserSupportModelHistoryFiltersBeforeLatestTen(t *testing.T) {
	ctx := context.Background()
	u := supportUser(t, service.RoleUser, 0)
	other := supportUser(t, service.RoleUser, 0)
	client := testEntClient(t)
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: u.ID, Key: "sk-" + uuid.NewString(), Name: "test"})
	account := mustCreateAccount(t, client, &service.Account{Name: "model-history-account", Type: service.AccountTypeAPIKey})
	group := mustCreateGroup(t, client, &service.Group{Name: "listed-" + uuid.NewString()})
	hidden := mustCreateGroup(t, client, &service.Group{Name: "not-listed-" + uuid.NewString()})
	base := time.Now().UTC().Truncate(time.Second)
	const wanted = "自定义/alias"
	insertUsage := func(model string, groupID int64, when time.Time, count int) []int64 {
		t.Helper()
		ids := make([]int64, count)
		for i := range ids {
			err := integrationDB.QueryRow(`INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,requested_model,group_id,created_at)
				VALUES ($1,$2,$3,$4,'internal-only',$5,$6,$7) RETURNING id`, u.ID, key.ID, account.ID, uuid.NewString(), model, groupID, when).Scan(&ids[i])
			require.NoError(t, err)
		}
		return ids
	}
	insertErrors := func(userID int64, model string, groupID int64, when time.Time, count int, countTokens bool) []int64 {
		t.Helper()
		ids := make([]int64, count)
		for i := range ids {
			err := integrationDB.QueryRow(`INSERT INTO ops_error_logs(user_id,requested_model,model,group_id,created_at,error_phase,error_type,status_code,is_count_tokens)
				VALUES ($1,$2,'internal-only',$3,$4,'upstream','api_error',502,$5) RETURNING id`, userID, model, groupID, when, countTokens).Scan(&ids[i])
			require.NoError(t, err)
		}
		return ids
	}

	usage := insertUsage("\t"+wanted+"\u00a0", group.ID, base, 12)
	errs := insertErrors(u.ID, wanted, group.ID, base, 13, false)
	newer := base.Add(time.Minute)
	insertUsage(wanted, hidden.ID, newer, 11)
	insertErrors(u.ID, wanted, hidden.ID, newer, 11, false)
	insertUsage("other/alias", group.ID, newer, 11)
	insertErrors(u.ID, "errors-only", group.ID, base.Add(-time.Hour), 1, false)
	insertErrors(u.ID, "count-tokens-only", group.ID, newer, 1, true)
	insertErrors(other.ID, "another-user", group.ID, newer, 1, false)
	insertErrors(other.ID, wanted, group.ID, newer, 1, false)

	r := NewUserSupportRepository(integrationDB)
	models, err := r.ListModelContexts(ctx, u.ID, "")
	require.NoError(t, err)
	require.ElementsMatch(t, []service.UserSupportModelContext{
		{RequestedModel: wanted, GroupID: group.ID},
		{RequestedModel: wanted, GroupID: hidden.ID},
		{RequestedModel: "other/alias", GroupID: group.ID},
		{RequestedModel: "errors-only", GroupID: group.ID},
	}, models)
	selected, err := r.ListModelContexts(ctx, u.ID, wanted)
	require.NoError(t, err)
	require.ElementsMatch(t, []service.UserSupportModelContext{{RequestedModel: wanted, GroupID: group.ID}, {RequestedModel: wanted, GroupID: hidden.ID}}, selected)

	filter := service.UserSupportModelFilter{Model: wanted, GroupIDs: []int64{group.ID}}
	usageRows, err := r.ListUsage(ctx, u.ID, filter)
	require.NoError(t, err)
	errorRows, err := r.ListErrors(ctx, u.ID, filter)
	require.NoError(t, err)
	require.Len(t, usageRows, 10)
	require.Len(t, errorRows, 10)
	for i := range usageRows {
		require.Equal(t, usage[len(usage)-1-i], usageRows[i].ID)
		require.Equal(t, errs[len(errs)-1-i], errorRows[i].ID)
	}
	filter.GroupIDs = []int64{}
	usageRows, err = r.ListUsage(ctx, u.ID, filter)
	require.NoError(t, err)
	require.Empty(t, usageRows)
	errorRows, err = r.ListErrors(ctx, u.ID, filter)
	require.NoError(t, err)
	require.Empty(t, errorRows)
}
