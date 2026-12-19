//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAccountPricingChannelWritesJoinEntTransaction(t *testing.T) {
	for _, commit := range []bool{false, true} {
		t.Run(fmt.Sprintf("commit=%t", commit), func(t *testing.T) {
			ctx := context.Background()
			repo := NewChannelRepository(integrationDB)
			name := fmt.Sprintf("account-pricing-%d", time.Now().UnixNano())
			var groupID int64
			require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO groups (name, platform) VALUES ($1, 'gemini') RETURNING id`, name).Scan(&groupID))
			t.Cleanup(func() {
				_, err := integrationDB.ExecContext(ctx, `DELETE FROM channels WHERE name=$1`, name)
				require.NoError(t, err)
				_, err = integrationDB.ExecContext(ctx, `DELETE FROM groups WHERE id=$1`, groupID)
				require.NoError(t, err)
			})
			tx, err := integrationEntClient.Tx(ctx)
			require.NoError(t, err)
			defer tx.Rollback()
			txctx := dbent.NewTxContext(ctx, tx)
			channel := &service.Channel{Name: name, Status: service.StatusActive, BillingModelSource: service.BillingModelSourceRequested}
			require.NoError(t, repo.Create(txctx, channel))
			require.NoError(t, repo.SetGroupIDs(txctx, channel.ID, []int64{groupID}))
			zero := 0.0
			price := &service.ChannelModelPricing{ChannelID: channel.ID, Platform: service.PlatformGemini, Models: []string{"new-model"}, InputPrice: &zero, OutputPrice: &zero}
			require.NoError(t, repo.CreateModelPricing(txctx, price))
			price.OutputPrice = &zero
			require.NoError(t, repo.UpdateModelPricing(txctx, price))
			inside, err := repo.GetByID(txctx, channel.ID)
			require.NoError(t, err)
			require.Len(t, inside.ModelPricing, 1)
			require.Equal(t, []int64{groupID}, inside.GroupIDs)
			if commit {
				require.NoError(t, tx.Commit())
			} else {
				require.NoError(t, tx.Rollback())
			}
			var count int
			require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM channels WHERE id=$1`, channel.ID).Scan(&count))
			if commit {
				require.Equal(t, 1, count)
			} else {
				require.Zero(t, count)
			}
			require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM channel_model_pricing WHERE channel_id=$1`, channel.ID).Scan(&count))
			if commit {
				require.Equal(t, 1, count)
			} else {
				require.Zero(t, count)
			}
		})
	}
}
