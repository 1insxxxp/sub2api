//go:build unit && integration

package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

type strictAwardTestRepository struct {
	*checkinSettingRepoStub
	client *dbent.Client
}

func (r *strictAwardTestRepository) WithCheckinCampaignConfigReadTx(ctx context.Context, fn func(*dbent.Client, SettingRepository) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx.Client(), r); err != nil {
		return err
	}
	return tx.Commit()
}

func TestStrictCheckinConcurrentAward(t *testing.T) {
	t.Run("same IP", func(t *testing.T) { testStrictCheckinConcurrentAward(t, false) })
	t.Run("different IPs", func(t *testing.T) { testStrictCheckinConcurrentAward(t, true) })
}

func testStrictCheckinConcurrentAward(t *testing.T, differentIPs bool) {
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires an isolated PostgreSQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })
	schema := fmt.Sprintf("test_strict_award_%d", time.Now().UnixNano())
	_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE") })
	db, err := sql.Open("postgres", dsn+" search_path="+schema)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })
	require.NoError(t, client.Schema.Create(ctx))
	_, err = db.ExecContext(ctx, "CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT)")
	require.NoError(t, err)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql"} {
		data, err := os.ReadFile("../../migrations/" + file)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, string(data))
		require.NoError(t, err)
	}
	repo := &strictAwardTestRepository{checkinSettingRepoStub: newCheckinSettingRepoStub(), client: client}
	repo.values[SettingKeyCheckinEnabled] = "true"
	repo.values[SettingKeyCheckinMinTotalUsageUSD] = "0"
	repo.values[SettingKeyCheckinMinTotalRechargeUSD] = "0"
	repo.values[checkinModeKey] = "strict"
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(repo)
	now := time.Now()
	svc.now = func() time.Time { return now }
	svc.rewardRoll = func() float64 { return 0 }
	first := createCheckinTestUser(t, ctx, client, "strict-first@example.org", 0)
	second := createCheckinTestUser(t, ctx, client, "strict-second@example.org", 0)
	_, err = db.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
	SELECT id,'login','9.9.9.9',$1::timestamptz-n*interval '1 day' FROM (VALUES($2::bigint),($3::bigint)) u(id) CROSS JOIN generate_series(0,2) n`, now.Add(-time.Minute), first.ID, second.ID)
	require.NoError(t, err)
	if differentIPs {
		_, err = db.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
		SELECT user_id,event_type,'8.8.4.4',created_at FROM account_risk_events`)
		require.NoError(t, err)
	}
	start := make(chan struct{})
	errs := make([]error, 2)
	ids := []int64{first.ID, second.ID}
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i int, id int64) {
			defer wg.Done()
			<-start
			ip := "9.9.9.9"
			if differentIPs && i == 1 {
				ip = "8.8.4.4"
			}
			_, errs[i] = svc.CheckinWithBrowser(ctx, id, CheckinBrowser{Hash: fmt.Sprintf("strict-browser-%d", id), CookiePresent: true, IP: ip})
		}(i, id)
	}
	close(start)
	wg.Wait()
	held := 0
	for i, err := range errs {
		if err != nil {
			require.ErrorContains(t, err, "近7天")
			held++
			account, loadErr := client.User.Get(ctx, ids[i])
			require.NoError(t, loadErr)
			require.Zero(t, account.Balance)
			_, retryErr := svc.CheckinWithBrowser(ctx, ids[i], CheckinBrowser{Hash: "changed-browser", CookiePresent: true, IP: "8.8.4.4"})
			require.ErrorContains(t, retryErr, "近7天")
		}
	}
	require.Equal(t, 1, held)
	count, err := client.UserCheckin.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	count, err = client.RedeemCode.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)

	t.Run("held invitee cannot reserve inviter browser", func(t *testing.T) {
		inviter := createCheckinTestUser(t, ctx, client, "inviter@example.org", 0)
		invitee := createCheckinTestUser(t, ctx, client, "invitee@example.org", 0)
		_, err := db.ExecContext(ctx, `UPDATE users SET registration_ip='8.8.8.8' WHERE id IN ($1,$2)`, inviter.ID, invitee.ID)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO user_affiliates VALUES ($1,$2)`, invitee.ID, inviter.ID)
		require.NoError(t, err)
		browser := CheckinBrowser{Hash: "invitation-browser", CookiePresent: true, IP: "8.8.8.8"}
		_, err = svc.CheckinWithBrowser(ctx, invitee.ID, browser)
		require.ErrorContains(t, err, "邀请人")
		account, err := client.User.Get(ctx, invitee.ID)
		require.NoError(t, err)
		require.Zero(t, account.Balance)
		_, err = svc.CheckinWithBrowser(ctx, inviter.ID, browser)
		require.NoError(t, err)
	})
}
