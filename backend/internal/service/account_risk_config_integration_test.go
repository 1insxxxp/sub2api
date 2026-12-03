//go:build integration

package service_test

import (
	"context"
	"database/sql"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestAccountRiskConfigRollingCompatibilityPostgres(t *testing.T) {
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires local PostgreSQL for isolated temporary-table tests")
	}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := pq.ParseURL(dsn)
		require.NoError(t, err)
		dsn = parsed
	}
	require.Contains(t, dsn, "127.0.0.1", "run these tests only on local PostgreSQL")
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	// Keep the temporary settings table on one connection for both SQL and Ent.
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err = db.ExecContext(ctx, `SET search_path TO pg_temp;
CREATE TEMP TABLE settings (
 id BIGSERIAL PRIMARY KEY, key TEXT UNIQUE NOT NULL, value TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := repository.NewSettingRepository(client)
	svc := service.NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	raw, err := migrations.FS.ReadFile("290_checkin_association_indicator_count.sql")
	require.NoError(t, err)
	const legacyKey = "account_risk_checkin_association_threshold"
	const canonicalKey = "account_risk_checkin_association_threshold_v2"
	for _, tc := range []struct {
		name      string
		legacy    string
		canonical string
		wantOld   int
		wantNew   int
	}{
		{name: "missing legacy", wantOld: 3, wantNew: 6},
		{name: "legacy one", legacy: "1", wantOld: 1, wantNew: 6},
		{name: "legacy two", legacy: "2", wantOld: 2, wantNew: 6},
		{name: "legacy three", legacy: "3", wantOld: 3, wantNew: 6},
		{name: "unsafe six repaired", legacy: "6", wantOld: 3, wantNew: 6},
		{name: "malformed legacy repaired", legacy: "invalid", wantOld: 3, wantNew: 6},
		{name: "existing canonical preserved", legacy: "2", canonical: "8", wantOld: 2, wantNew: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, "TRUNCATE settings")
			require.NoError(t, err)
			require.NoError(t, repo.Set(ctx, "unrelated_setting", "preserved"))
			if tc.legacy != "" {
				require.NoError(t, repo.Set(ctx, legacyKey, tc.legacy))
			}
			if tc.canonical != "" {
				require.NoError(t, repo.Set(ctx, canonicalKey, tc.canonical))
			}
			for range 2 {
				tx, err := db.BeginTx(ctx, nil)
				require.NoError(t, err)
				t.Cleanup(func() { _ = tx.Rollback() })
				_, err = tx.ExecContext(ctx, string(raw))
				require.NoError(t, err)
				require.NoError(t, tx.Commit())
			}
			cfg, err := svc.AccountRiskConfig(ctx)
			require.NoError(t, err)
			require.Equal(t, tc.wantNew, cfg.AssociationThreshold)
			require.False(t, cfg.AssociationRequireBrowser)
			oldValue, err := repo.GetValue(ctx, legacyKey)
			require.NoError(t, err)
			require.Equal(t, strconv.Itoa(tc.wantOld), oldValue)
			otherValue, err := repo.GetValue(ctx, "unrelated_setting")
			require.NoError(t, err)
			require.Equal(t, "preserved", otherValue)

			cfg.AssociationThreshold = 9
			require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
			oldValue, err = repo.GetValue(ctx, legacyKey)
			require.NoError(t, err)
			require.Equal(t, "3", oldValue, "production accepts only thresholds 1 through 3")
			// A rolled-back instance can still save its legacy category threshold.
			require.NoError(t, repo.Set(ctx, legacyKey, "1"))
			stored, err := svc.AccountRiskConfig(ctx)
			require.NoError(t, err)
			require.Equal(t, cfg, stored)

			tx, err := db.BeginTx(ctx, nil)
			require.NoError(t, err)
			t.Cleanup(func() { _ = tx.Rollback() })
			_, err = tx.ExecContext(ctx, "UPDATE settings SET value='7' WHERE key=$1", canonicalKey)
			require.NoError(t, err)
			transactional, err := service.ReadAccountRiskConfigWithExecutor(ctx, tx)
			require.NoError(t, err)
			require.Equal(t, 7, transactional.AssociationThreshold)
			require.NoError(t, tx.Rollback())
			stored, err = svc.AccountRiskConfig(ctx)
			require.NoError(t, err)
			require.Equal(t, cfg, stored)
		})
	}

	// A failed bulk upsert must leave the canonical value and mirror together.
	_, err = db.ExecContext(ctx, `ALTER TABLE settings ADD CONSTRAINT reject_legacy_two
CHECK (key <> 'account_risk_checkin_association_threshold' OR value <> '2')`)
	require.NoError(t, err)
	cfg, err := svc.AccountRiskConfig(ctx)
	require.NoError(t, err)
	cfg.AssociationThreshold = 2
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	stored, err := svc.AccountRiskConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, 9, stored.AssociationThreshold)
	oldValue, err := repo.GetValue(ctx, legacyKey)
	require.NoError(t, err)
	require.Equal(t, "1", oldValue)
}
