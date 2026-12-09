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
	_, err = db.Exec(`CREATE TABLE users (id BIGINT PRIMARY KEY,email TEXT,registration_ip TEXT,created_at TIMESTAMPTZ DEFAULT NOW(),deleted_at TIMESTAMPTZ);
	CREATE TABLE user_affiliates (user_id BIGINT PRIMARY KEY,inviter_id BIGINT);
	CREATE TABLE user_checkins (user_id BIGINT,checkin_date TEXT);
	CREATE TABLE onsite_trial_applications(user_id BIGINT,related_accounts JSONB DEFAULT '[]',updated_at TIMESTAMPTZ DEFAULT NOW());
	INSERT INTO users VALUES (1,'inviter@example.org','::ffff:8.8.8.8',NULL),(2,'invitee@example.org','8.8.8.8',NULL),
	(3,'first@example.org','',NULL),(4,'second@example.org','',NULL);
	INSERT INTO user_affiliates VALUES (2,1);`)
	require.NoError(t, err)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql", "281_account_risk_public_ip_safe_parse.sql", "291_checkin_review_evidence.sql", "294_trial_independent_pairs.sql"} {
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
	t.Run("shared network and invitation IP do not block", func(t *testing.T) {
		require.False(t, claim(1, "first", "9.9.9.9"))
		require.False(t, claim(2, "second", "9.9.9.9"))
		_, err := db.Exec(`INSERT INTO user_checkins VALUES (1,$1);`, day)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at)
          SELECT id,'login','9.9.9.9',$1::timestamptz-n*interval '1 day' FROM (VALUES(1),(2)) u(id) CROSS JOIN generate_series(0,2) n`, now)
		require.NoError(t, err)
		require.False(t, claim(2, "second-shared", "9.9.9.9"))
		_, err = db.Exec(`INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status,trigger_reason) VALUES(2,'legacy',$1,'rejected','invitation_registration_ip')`, day)
		require.NoError(t, err)
		held, err := claimCheckinBrowser(ctx, client, "new-independent", day, 2, true)
		require.NoError(t, err)
		require.False(t, held)
	})
	t.Run("confirmed group and revocable exemption", func(t *testing.T) {
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "inviter@example.org", "invitee@example.org", true, 1, "confirmed operator"))
		require.True(t, claim(2, "confirmed", "8.8.4.4"))
		items, total, err := svc.ListCheckinBrowserReviews(ctx, 1, 20, "invitee@", "pending", day)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, "confirmed_identity", items[0].TriggerReason)
		require.Equal(t, "inviter@example.org", items[0].OwnerEmail)
		require.False(t, items[0].HasRewardSnapshot)
		require.NotNil(t, items[0].RiskEvidence)
		require.EqualValues(t, 1, items[0].RiskEvidence.Rules[0].RelatedUserID)
		require.Equal(t, "checkin_awarded", items[0].RiskEvidence.Rules[0].RelatedStatus)
		require.Equal(t, day, items[0].RiskEvidence.Rules[0].RelatedDate)
		require.Equal(t, "confirmed_identity", items[0].RiskEvidence.Rules[0].Items[0].Kind)
		require.ErrorContains(t, checkinReviewError(ctx, client, 2, day, false), "本次签到需要审核")
		require.NoError(t, svc.SetBrowserWhitelist(ctx, "invitee@example.org", true, 1, "independent family member"))
		require.False(t, claim(2, "exempt", "9.9.9.9"))
		require.NoError(t, svc.SetBrowserWhitelist(ctx, "invitee@example.org", false, 1, "revoke exemption"))
		require.False(t, claim(2, "approved-today", "9.9.9.9"))
		_, err = db.Exec(`INSERT INTO user_checkins VALUES(1,'2026-12-01')`)
		require.NoError(t, err)
		held, err := claimStrictCheckin(ctx, client, "revoked", "2026-12-01", 2, "9.9.9.9", now.Add(24*time.Hour))
		require.NoError(t, err)
		require.True(t, held)
	})
	t.Run("group merging removal and audit", func(t *testing.T) {
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "first@example.org", "second@example.org", true, 1, "second group"))
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "inviter@example.org", "first@example.org", true, 1, "merge verified groups"))
		items, total, err := svc.ListCheckinIdentityGroups(ctx, 1, 20, "")
		require.NoError(t, err)
		require.EqualValues(t, 4, total)
		for _, item := range items {
			require.Equal(t, items[0].GroupID, item.GroupID)
		}
		require.True(t, claim(4, "fourth", "1.1.1.1"))
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "inviter@example.org", "", false, 1, "remove mistaken membership"))
		require.False(t, claim(2, "released", "9.9.9.9"))
		held, err := claimCheckinBrowser(ctx, client, "released-other", day, 2, true)
		require.NoError(t, err)
		require.False(t, held)
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM checkin_browser_audit WHERE actor_id=1 AND reason<>''`).Scan(&count))
		require.GreaterOrEqual(t, count, 9)
		_, err = db.Exec(`DELETE FROM checkin_identity_members`)
		require.NoError(t, err)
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
	t.Run("confirmed identity lists every awarded account", func(t *testing.T) {
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "inviter@example.org", "first@example.org", true, 1, "verified group"))
		require.NoError(t, svc.SetCheckinIdentityGroup(ctx, "inviter@example.org", "second@example.org", true, 1, "verified group"))
		_, err := db.Exec(`INSERT INTO user_checkins VALUES(1,'2026-12-02'),(3,'2026-12-02')`)
		require.NoError(t, err)
		held, err := claimStrictCheckin(ctx, client, "all-peers", "2026-12-02", 4, "8.8.4.4", now.Add(48*time.Hour))
		require.NoError(t, err)
		require.True(t, held)
		items, total, err := svc.ListCheckinBrowserReviews(ctx, 1, 20, "second@", "pending", "2026-12-02")
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.NotNil(t, items[0].RiskEvidence)
		require.Len(t, items[0].RiskEvidence.Rules, 2)
		require.EqualValues(t, 1, items[0].RiskEvidence.Rules[0].RelatedUserID)
		require.EqualValues(t, 3, items[0].RiskEvidence.Rules[1].RelatedUserID)
		require.Equal(t, "first@example.org", items[0].RiskEvidence.Rules[1].RelatedEmail)
	})
}
