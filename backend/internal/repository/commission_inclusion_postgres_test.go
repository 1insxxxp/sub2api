package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCommissionInclusionWalletDebitPostgres(t *testing.T) {
	dsn := os.Getenv("SUB2_PRINCIPAL_TEST_DSN")
	if dsn == "" {
		t.Skip("local PostgreSQL DSN not configured")
	}
	db, err := sql.Open("postgres", dsn)
	useGroupUsageRepositoryTestTimezone(t, "UTC")
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	tx, err := db.Begin()
	require.NoError(t, err)
	defer func() { require.NoError(t, tx.Rollback()) }()
	_, err = tx.Exec(`CREATE SCHEMA inclusion_test; SET LOCAL search_path TO inclusion_test;
		CREATE TABLE users(id bigint primary key, balance numeric);
		CREATE TABLE usage_logs(api_key_id bigint,user_id bigint,request_id text,created_at timestamptz,actual_cost numeric,billing_type smallint, group_id bigint DEFAULT 1);
		CREATE TABLE usage_billing_dedup(api_key_id bigint,request_id text);
		CREATE TABLE usage_billing_dedup_archive(LIKE usage_billing_dedup);
		INSERT INTO users VALUES(1,0),(2,0)`)
	require.NoError(t, err)
	for _, name := range []string{"279_online_principal_consumption.sql", "295_sub_admin_commission_inclusions.sql"} {
		migration, err := os.ReadFile("../../migrations/" + name)
		require.NoError(t, err)
		_, err = tx.Exec(string(migration))
		require.NoError(t, err)
	}
	_, err = tx.Exec(`UPDATE online_principal_cutover SET starts_at='2020-01-01';
		INSERT INTO sub_admin_commission_inclusions(user_id,started_at,ended_at) VALUES (1,'2021-01-02','2021-01-03');
		INSERT INTO usage_logs VALUES
		(1,1,'before','2021-01-01',5,0),(1,1,'mixed','2021-01-02',5,0),
		(1,1,'end','2021-01-03',5,0),(1,2,'ordinary','2021-01-02',5,0),
		(1,1,'gift','2021-01-02',5,0),(1,1,'subscription','2021-01-02',5,1),
		(1,1,'unbilled','2021-01-02',5,0),(1,1,'key-only','2021-01-02',5,0);
		INSERT INTO online_principal_allocations SELECT api_key_id,request_id,user_id,3 FROM usage_logs
		WHERE request_id IN ('before','mixed','end','ordinary');
		INSERT INTO usage_billing_dedup SELECT api_key_id,request_id,5 FROM usage_logs
		WHERE request_id IN ('before','end','ordinary','gift');
		INSERT INTO usage_billing_dedup VALUES (1,'key-only',0);
		INSERT INTO usage_billing_dedup_archive VALUES (1,'mixed',5)`)
	require.NoError(t, err)
	rows, err := tx.Query("SELECT request_id,commission_cost FROM commission_report_usage")
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	got := map[string]float64{}
	for rows.Next() {
		var id string
		var cost float64
		require.NoError(t, rows.Scan(&id, &cost))
		got[id] = cost
	}
	require.NoError(t, rows.Err())
	require.Equal(t, map[string]float64{"before": 3, "mixed": 5, "end": 3, "ordinary": 3, "gift": 5, "subscription": 0, "unbilled": 0, "key-only": 0}, got)
	_, err = tx.Exec(`ALTER TABLE users ADD COLUMN deleted_at timestamptz, ADD COLUMN role text;
		UPDATE users SET role='sub_admin' WHERE id=2;
		CREATE TABLE sub_admin_commission_grants(group_id bigint,sub_admin_user_id bigint,granted_date date,enabled boolean);
		INSERT INTO sub_admin_commission_grants VALUES(1,2,'2020-01-01',true);
		CREATE TABLE sub_admin_commission_exclusions(user_id bigint,started_at timestamptz,ended_at timestamptz);
		INSERT INTO sub_admin_commission_exclusions VALUES(1,'2021-01-02','2021-01-03');
		CREATE TABLE usage_group_rollup_state(id int, building_until date, timezone_name text, expired_before timestamptz);
		INSERT INTO usage_group_rollup_state VALUES(1,'2021-01-05','UTC','2019-01-01');
		CREATE TABLE usage_group_daily_rollups(bucket_date date,group_id bigint,actual_cost numeric,commission_excluded_cost numeric,computed_at timestamptz,PRIMARY KEY(bucket_date,group_id))`)
	require.NoError(t, err)
	ctx := context.Background()
	start, end := time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(2021, 1, 5, 0, 0, 0, 0, time.UTC)
	repo := &subAdminCommissionRepository{sql: tx}
	live := map[int64]map[string]float64{}
	require.NoError(t, repo.loadMonthlyCommissionLiveCosts(ctx, start, end, live))
	require.NoError(t, buildGroupUsageRollups(ctx, tx, &groupUsageRollupBuildPlan{
		startDate: "2020-12-31", targetDate: "2021-01-05", retainedDate: "2020-12-31", rowsFrom: start, rowsBefore: end, timezoneName: "UTC",
	}))
	history := map[int64]map[string]float64{}
	require.NoError(t, repo.loadMonthlyCommissionRollupCosts(ctx, start, end, history))
	for _, costs := range []map[int64]map[string]float64{live, history} {
		var total float64
		for _, amount := range costs[1] {
			total += amount
		}
		require.Equal(t, 9.0, total)
	}
}
