//go:build integration

package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestStrictCheckinRisk(t *testing.T) {
	var db *sql.DB
	var err error
	if dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN"); dsn != "" {
		db, err = sql.Open("postgres", dsn)
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })
	} else {
		db = startCheckinRewardCampaignServicePostgres(t)
	}
	db.SetMaxOpenConns(1)
	schema := fmt.Sprintf("test_strict_checkin_%d", time.Now().UnixNano())
	_, err = db.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = db.Exec("DROP SCHEMA " + schema + " CASCADE") })
	_, err = db.Exec("SET search_path TO " + schema)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE TABLE users (id BIGINT PRIMARY KEY,email TEXT,registration_ip TEXT,deleted_at TIMESTAMPTZ);
	CREATE TABLE user_affiliates (user_id BIGINT PRIMARY KEY,inviter_id BIGINT);
	CREATE TABLE user_checkins (user_id BIGINT,checkin_date TEXT);
	INSERT INTO users VALUES (1,'inviter@example.org','::ffff:8.8.8.8',NULL),(2,'invitee@example.org','8.8.8.8',NULL),
	(3,'first@example.org','',NULL),(4,'second@example.org','',NULL);
	INSERT INTO user_affiliates VALUES (2,1);`)
	require.NoError(t, err)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql"} {
		data, err := os.ReadFile("../../migrations/" + file)
		require.NoError(t, err)
		_, err = db.Exec(string(data))
		require.NoError(t, err)
	}
	ctx := context.Background()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	svc := NewCheckinService(client, nil, nil)
	now := time.Date(2026, 11, 30, 4, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	const day = "2026-11-30"
	claim := func(id int64, hash, ip string) bool {
		t.Helper()
		held, err := claimStrictCheckin(ctx, client, hash, day, id, ip, now)
		require.NoError(t, err)
		return held
	}
	t.Run("invitation with normalized registration IP holds invitee and records actual peer", func(t *testing.T) {
		require.False(t, claim(1, "original", "9.9.9.9"))
		require.True(t, claim(2, "different-browser", "9.9.9.9"))
		items, total, err := svc.ListCheckinBrowserReviews(ctx, 1, 20, "invitee@", "pending", day)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, "inviter@example.org", items[0].OwnerEmail)
		require.Equal(t, "invitation_registration_ip", items[0].TriggerReason)
		reviewErr := checkinReviewError(ctx, client, 2, day, false)
		require.Contains(t, reviewErr.Error(), "邀请人")
		_, err = db.Exec(`UPDATE checkin_browser_reviews SET status='rejected' WHERE user_id=2`)
		require.NoError(t, err)
		_, err = claimCheckinBrowser(ctx, client, "changed-again", day, 2, true)
		require.ErrorContains(t, err, "邀请人")
		require.NoError(t, svc.DecideCheckinBrowserReview(ctx, 2, "different-browser", day, "approved", 1, "verified family"))
		// A decision between the status check and message lookup retains a user-facing reason.
		require.Contains(t, checkinReviewError(ctx, client, 2, day, false).Error(), "邀请人")
		require.False(t, claim(2, "approved-browser", "9.9.9.9"))
		held, err := claimStrictCheckin(ctx, client, "next-day", "2026-12-01", 2, "9.9.9.9", now.Add(24*time.Hour))
		require.NoError(t, err)
		require.True(t, held)
	})
	t.Run("allowlist bypasses strict hold", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO checkin_browser_whitelist(user_id) VALUES (2)`)
		require.NoError(t, err)
		require.False(t, claim(2, "allowlisted-browser", "9.9.9.9"))
	})
	t.Run("repeated IP needs three Beijing dates and another reward today", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
		SELECT id,'login',CASE WHEN id=3 THEN '::ffff:9.9.9.9' ELSE '9.9.9.9' END,$1::timestamptz - n*interval '1 day'
		FROM (VALUES(3),(4)) u(id) CROSS JOIN generate_series(0,2) n`, now)
		require.NoError(t, err)
		require.False(t, claim(4, "first-on-network", "9.9.9.9"))
		_, err = db.Exec(`INSERT INTO user_checkins VALUES (3,$1)`, day)
		require.NoError(t, err)
		require.True(t, claim(4, "second-on-network", "9.9.9.9"))
		items, total, err := svc.ListCheckinBrowserReviews(ctx, 1, 20, "second@", "pending", day)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, "repeated_ip", items[0].TriggerReason)
		require.Equal(t, "first@example.org", items[0].OwnerEmail)
		require.Contains(t, checkinReviewError(ctx, client, 4, day, false).Error(), "近7天")
		// A large shared exit and a one-day overlap are insufficient evidence.
		_, err = db.Exec(`DELETE FROM checkin_browser_reviews WHERE user_id=4;
		INSERT INTO users(id,email) SELECT n,'shared-'||n FROM generate_series(10,18) n`)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) SELECT n,'login','9.9.9.9',$1 FROM generate_series(10,18) n`, now)
		require.NoError(t, err)
		require.False(t, claim(4, "large-exit", "9.9.9.9"))
		_, err = db.Exec(`DELETE FROM account_risk_events WHERE user_id>=10`)
		require.NoError(t, err)
		_, err = db.Exec(`DELETE FROM account_risk_events WHERE user_id=4 AND created_at<$1`, now.Add(-time.Hour))
		require.NoError(t, err)
		require.False(t, claim(4, "occasional-ip", "9.9.9.9"))
	})
	t.Run("private invalid and expired evidence cannot trigger", func(t *testing.T) {
		for _, ip := range []string{"10.0.0.1", "::ffff:192.168.1.1", "100.64.0.1", "::1", "bad-address", "8.8.8.8/24", ""} {
			_, err := db.Exec(`UPDATE users SET registration_ip=$1 WHERE id IN (1,2)`, ip)
			require.NoError(t, err)
			_, err = db.Exec(`DELETE FROM checkin_browser_whitelist; DELETE FROM checkin_browser_reviews`)
			require.NoError(t, err)
			require.False(t, claim(2, "private-browser", ip), ip)
		}
		_, err := db.Exec(`DELETE FROM account_risk_events`)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
		SELECT id,'checkin','8.8.4.4',$1::timestamptz-n*interval '1 day' FROM (VALUES(3),(4)) u(id) CROSS JOIN generate_series(8,10) n`, now)
		require.NoError(t, err)
		require.False(t, claim(4, "expired", "8.8.4.4"))
	})
}
