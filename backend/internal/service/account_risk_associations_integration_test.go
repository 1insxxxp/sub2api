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

// Each test uses a private schema even when multiple packages share a local PostgreSQL instance.
func TestAccountRiskAssociationEvidence(t *testing.T) {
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
	ctx := context.Background()
	schema := fmt.Sprintf("test_account_risk_%d", time.Now().UnixNano())
	_, err = db.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = db.Exec("DROP SCHEMA " + schema + " CASCADE") })
	_, err = db.Exec("SET search_path TO " + schema)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE TABLE users (id BIGINT PRIMARY KEY,email TEXT,registration_ip TEXT, registration_user_agent TEXT, last_login_ip TEXT,last_login_user_agent TEXT,created_at TIMESTAMPTZ DEFAULT NOW(),last_login_at TIMESTAMPTZ, deleted_at TIMESTAMPTZ);
        CREATE TABLE payment_orders (user_id BIGINT,client_ip TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
        CREATE TABLE usage_logs (user_id BIGINT,ip_address TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
        CREATE TABLE user_affiliates (user_id BIGINT, inviter_id BIGINT, created_at TIMESTAMPTZ DEFAULT NOW());
        CREATE TABLE user_checkins (user_id BIGINT,reward_amount NUMERIC,created_at TIMESTAMPTZ DEFAULT NOW());
        INSERT INTO users(id,email,registration_ip) VALUES (1,'first@example.org','192.0.2.1'),(2,'second@example.org','192.0.2.1'),(3,'shared-network@example.org','192.0.2.1'),(4,'no-match@example.org','');
        INSERT INTO payment_orders VALUES (1,'192.0.2.2',now());
        INSERT INTO usage_logs VALUES (2,'192.0.2.2',now()),(3,'192.0.2.2',now() - interval '31 days');
        INSERT INTO user_affiliates VALUES (2,1,now());
        INSERT INTO user_checkins VALUES (1,5,now()),(2,3.5,now()),(1,10,now()-interval '91 days');`)
	require.NoError(t, err)
	for _, filename := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "274_registration_ip_risk.sql", "276_checkin_strict_risk.sql"} {
		data, err := os.ReadFile("../../migrations/" + filename)
		require.NoError(t, err)
		_, err = db.Exec(string(data))
		require.NoError(t, err)
	}
	_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash,ip_address,user_agent)
      VALUES (1,'login',repeat('a',64),'192.0.2.3','test-browser'), (2,'checkin',repeat('a',64),'192.0.2.3','another agent'), (4,'register',repeat('b',64),'','');
      INSERT INTO account_risk_events(user_id,event_type,browser_hash,ip_address,user_agent,created_at) VALUES (4,'login',repeat('a',64),'','',NOW()-INTERVAL '91 days');
      INSERT INTO checkin_browser_claims (user_id,browser_hash,checkin_date) VALUES (1,repeat('a',64),'2026-11-26');
      INSERT INTO checkin_browser_reviews (user_id,browser_hash,checkin_date,status) VALUES (2,repeat('a',64),'2026-11-26','pending');`)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address) SELECT u,'login',ip FROM (VALUES(1),(2)) users(u) CROSS JOIN (VALUES('8.8.8.8'),('1.1.1.1')) ips(ip)`)
	require.NoError(t, err)
	svc := NewCheckinService(dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db))), nil, nil)
	_, err = db.Exec(`INSERT INTO account_registration_cooldowns VALUES ('192.0.2.2', NOW()-INTERVAL '1 hour');
        INSERT INTO account_registration_captcha VALUES ('192.0.2.2','test','x',NOW()-INTERVAL '1 hour');
        INSERT INTO account_registration_risk_counts VALUES (CURRENT_DATE-91,'challenge',5);
        INSERT INTO checkin_browser_claims(user_id,browser_hash,checkin_date,created_at) VALUES (1,'expired','expired',NOW()-INTERVAL '91 days');
        INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,created_at) VALUES (2,'expired','expired',NOW()-INTERVAL '91 days');
        INSERT INTO checkin_browser_audit(user_id,browser_hash,checkin_date,action,created_at) VALUES (2,'expired','expired','approved',NOW()-INTERVAL '91 days');
        INSERT INTO checkin_browser_whitelist(user_id,created_at) VALUES (3,NOW()-INTERVAL '91 days');`)
	require.NoError(t, err)
	require.NoError(t, svc.maintainAccountRiskEvidence(ctx))
	rows, total, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "SECOND@", Status: "pending", Reason: "browser", Scope: "all"})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, rows, 1)
	pair := rows[0]
	require.Equal(t, "first@example.org", pair.UserEmail)
	require.Equal(t, "second@example.org", pair.RelatedEmail)
	require.Equal(t, pair.UserEmail, pair.InviterEmail)
	require.True(t, pair.HighRisk)
	require.Equal(t, 7, pair.IndicatorCount)
	require.Len(t, pair.SharedIPs, 5)
	require.ElementsMatch(t, []string{"browser", "invitation", "registration_ip", "login_ip", "checkin_ip", "payment_ip", "usage_ip"}, pair.Reasons)
	require.EqualValues(t, 1, pair.CheckinCount)
	require.Equal(t, 5.0, pair.RewardAmount)
	require.Equal(t, 3.5, pair.RelatedRewardAmount)
	require.Equal(t, "test-browser", pair.UserAgent)
	require.Equal(t, "another agent", pair.RelatedUserAgent)
	for _, reason := range pair.Reasons {
		filtered, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: "all", Search: "FIRST@", Reason: reason})
		require.NoError(t, err)
		expected := int64(1)
		if reason == "registration_ip" {
			expected = 2
		}
		require.Equal(t, expected, count, reason)
		require.Contains(t, filtered, pair, reason)
	}
	rows, total, err = svc.ListRiskAssociations(ctx, 1, 1, RiskAssociationFilters{Scope: "all", Search: "shared-network"})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	require.Len(t, rows, 1)
	require.False(t, rows[0].HighRisk)
	require.Equal(t, []string{"registration_ip"}, rows[0].Reasons)
	_, total, err = svc.ListRiskAssociations(ctx, 3, 1, RiskAssociationFilters{Scope: "all", Search: "shared-network"})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	var expired int
	t.Run("high risk is filtered before pagination", func(t *testing.T) {
		rows, count, err := svc.ListRiskAssociations(ctx, 1, 1, RiskAssociationFilters{Scope: "all", HighRisk: "true"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
		require.Equal(t, []RiskAssociation{pair}, rows)
		rows, count, err = svc.ListRiskAssociations(ctx, 2, 1, RiskAssociationFilters{Scope: "all", HighRisk: "true"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
		require.Empty(t, rows)
		rows, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: "all", HighRisk: "false"})
		require.NoError(t, err)
		require.EqualValues(t, 2, count)
		for _, row := range rows {
			require.False(t, row.HighRisk)
		}
		_, _, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{HighRisk: "invalid"})
		require.Error(t, err)
	})
	require.NoError(t, db.QueryRow("SELECT count(*) FROM account_risk_events WHERE created_at<now()-interval '90 days'").Scan(&expired))
	require.Zero(t, expired)
	for _, table := range []string{"account_registration_cooldowns", "account_registration_captcha", "account_registration_risk_counts", "checkin_browser_audit"} {
		require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table).Scan(&expired))
		require.Zerof(t, expired, "expired rows in %s", table)
	}
	for _, table := range []string{"checkin_browser_claims", "checkin_browser_reviews"} {
		require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table+" WHERE browser_hash='expired'").Scan(&expired))
		require.Zerof(t, expired, "expired rows in %s", table)
	}
	require.NoError(t, db.QueryRow("SELECT count(*) FROM checkin_browser_whitelist WHERE user_id=3").Scan(&expired))
	require.Equal(t, 1, expired)
	_, _, err = svc.ListRiskAssociations(ctx, 1, 20, RiskAssociationFilters{StartDate: "2025-10-99"})
	require.Error(t, err)
	_, total, err = svc.ListRiskAssociations(ctx, 1, 20, RiskAssociationFilters{StartDate: "2000-01-01", EndDate: "2000-01-02"})
	require.NoError(t, err)
	require.Zero(t, total)

	t.Run("six recent shared IPs appear in relevant high risk", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip) VALUES(4000,'recent-a@example.org',''),(4001,'recent-b@example.org','');
   INSERT INTO account_risk_events(user_id,event_type,ip_address) SELECT u,'login',ip FROM (VALUES(4000),(4001)) users(u)
   CROSS JOIN (VALUES('8.8.8.8'),('8.8.4.4'),('1.1.1.1'),('1.0.0.1'),('9.9.9.9'),('208.67.222.222')) ips(ip)`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM account_risk_events WHERE user_id IN (4000,4001); DELETE FROM users WHERE id IN (4000,4001)`)
		})
		rows, total, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{FocusEmail: "recent-a@example.org", Search: "recent-b@", HighRisk: "true"})
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Len(t, rows, 1)
		require.Equal(t, 6, rows[0].IndicatorCount)
		require.True(t, rows[0].HighRisk)
	})

	t.Run("large inviter groups remain focused", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip) SELECT n,'invite-' || n || '@example.org','' FROM generate_series(2000,3499) n;
   INSERT INTO user_affiliates(user_id,inviter_id) SELECT n,4 FROM generate_series(2000,3499) n`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM user_affiliates WHERE user_id BETWEEN 2000 AND 3499; DELETE FROM users WHERE id BETWEEN 2000 AND 3499`)
		})
		rows, total, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{})
		require.NoError(t, err)
		require.EqualValues(t, 1501, total)
		require.Len(t, rows, 10)
		rows, total, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{FocusEmail: "invite-2000@example.org", Reason: "common_inviter"})
		require.NoError(t, err)
		require.EqualValues(t, 1499, total)
		for _, row := range rows {
			require.Equal(t, 1, row.IndicatorCount)
			require.Equal(t, []string{"common_inviter"}, row.Reasons)
		}
	})

	t.Run("shared proxy remains pageable", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip,last_login_ip,last_login_at,created_at)
            SELECT n, 'proxy-' || n || '@example.org', '198.51.100.10', '198.51.100.10', now(), now()-interval '1 day' FROM generate_series(100,1599) n`)
		require.NoError(t, err)
		t.Run("default suppresses public proxy fanout", func(t *testing.T) {
			rows, total, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{})
			require.NoError(t, err)
			require.EqualValues(t, 1, total)
			require.Len(t, rows, 1)
			require.Equal(t, "first@example.org", rows[0].UserEmail)
			require.Equal(t, "second@example.org", rows[0].RelatedEmail)
		})
		queryCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		rows, total, err := svc.ListRiskAssociations(queryCtx, 1, 10, RiskAssociationFilters{Scope: "all", Reason: "registration_ip"})
		require.NoError(t, err)
		require.EqualValues(t, 1124253, total)
		require.Len(t, rows, 10)
		for _, row := range rows {
			require.Equal(t, []string{"login_ip", "registration_ip"}, row.Reasons)
			require.Len(t, row.Evidence, 2)
			require.Equal(t, "login_ip", row.Evidence[0].Reason)
			require.Equal(t, row.LastSeenAt, row.Evidence[0].FirstSeenAt)
			require.Equal(t, row.LastSeenAt, row.Evidence[0].LastSeenAt)
			require.Equal(t, row.FirstSeenAt, row.Evidence[1].FirstSeenAt)
			require.True(t, row.FirstSeenAt.Before(row.LastSeenAt))
		}
		_, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Reason: "browser"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
	})

	t.Run("invalid and internal addresses cannot link users", func(t *testing.T) {
		for _, address := range []string{"172.30.250.1", "10.0.0.1", "192.168.1.1", "127.0.0.1", "169.254.1.1", "100.64.0.1", "0.0.0.0", "224.0.0.1", "::", "::1", "fd00::1", "fe80::1", "ff02::1", "::ffff:172.30.250.1", "unknown", "192.0.2.0/24"} {
			t.Run(address, func(t *testing.T) {
				_, err := db.Exec(`INSERT INTO users(id,email,registration_ip) VALUES (2000,'internal-a@example.org',$1),(2001,'internal-b@example.org',$1)`, address)
				require.NoError(t, err)
				t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id IN (2000,2001)`) })
				for _, scope := range []string{"relevant", "all"} {
					_, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: scope, Search: "internal-"})
					require.NoError(t, err)
					require.Zero(t, count)
				}
			})
		}
	})

	t.Run("repeated small networks and exact focus", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip,last_login_ip,last_login_at,created_at)
            SELECT n, 'small-' || n || '@example.org', '203.0.113.10', '203.0.113.10', now(), now()-interval '25 hours' FROM generate_series(2100,2109) n;
            INSERT INTO users(id,email,registration_ip,last_login_ip,last_login_at,created_at)
            VALUES (2110,'short@example.org','203.0.113.10','203.0.113.10',now(),now()-interval '23 hours');`)
		require.NoError(t, err)
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id BETWEEN 2100 AND 2110`) })
		_, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "small-"})
		require.NoError(t, err)
		require.Zero(t, count, "all eleven users count toward the shared IP threshold")
		_, err = db.Exec(`DELETE FROM users WHERE id=2109`)
		require.NoError(t, err)
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{FocusEmail: "SMALL-2100@example.org"})
		require.NoError(t, err)
		require.EqualValues(t, 8, count, "nine users have repeated evidence spanning at least 24h")
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{FocusEmail: "small-2100@example.org", Search: "small-2101@"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count, "focus and substring search apply to either side independently")
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{FocusEmail: "small-210"})
		require.NoError(t, err)
		require.Zero(t, count, "focus must match a complete email")
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: "all", FocusEmail: "short@example.org"})
		require.NoError(t, err)
		require.EqualValues(t, 9, count)
	})
	t.Run("focus and search can match opposite sides", func(t *testing.T) {
		for _, scope := range []string{"relevant", "all"} {
			rows, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: scope, FocusEmail: "second@example.org", Search: "FIRST@"})
			require.NoError(t, err)
			require.EqualValues(t, 1, count)
			require.Len(t, rows, 1)
		}
	})
	t.Run("browser and invitations survive internal IP exclusion", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip) VALUES
            (2200,'retained-a@example.org','172.30.250.1'),(2201,'retained-b@example.org','172.30.250.1'),(2202,'retained-c@example.org','172.30.250.1');
            INSERT INTO user_affiliates VALUES (2202,2200,now());
            INSERT INTO account_risk_events(user_id,event_type,browser_hash,ip_address) VALUES
            (2200,'login',repeat('c',64),'172.30.250.1'),(2201,'login',repeat('c',64),'172.30.250.1');`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM account_risk_events WHERE user_id BETWEEN 2200 AND 2202;
                DELETE FROM user_affiliates WHERE user_id=2202;
                DELETE FROM users WHERE id BETWEEN 2200 AND 2202`)
		})
		for _, scope := range []string{"relevant", "all"} {
			rows, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: scope, Search: "retained-"})
			require.NoError(t, err)
			require.EqualValues(t, 2, count)
			for _, row := range rows {
				require.False(t, row.HighRisk)
				require.Len(t, row.Reasons, 1)
				require.Contains(t, []string{"browser", "invitation"}, row.Reasons[0])
			}
		}
	})
	t.Run("IPv4 mapped public addresses share canonical evidence", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip,last_login_ip,last_login_at,created_at) VALUES
            (2300,'mapped-a@example.org','203.0.113.20','203.0.113.20',now(),now()-interval '24 hours'),
            (2301,'mapped-b@example.org','::ffff:203.0.113.20','::ffff:203.0.113.20',now(),now()-interval '24 hours');`)
		require.NoError(t, err)
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id IN (2300,2301)`) })
		_, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "mapped-"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
	})
	t.Run("displayed evidence agrees with reason and date filters", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO users(id,email,registration_ip,last_login_ip,last_login_at) VALUES
            (2400,'consistent-a@example.org','','203.0.113.40',now()),
            (2401,'consistent-b@example.org','','203.0.113.40',now());
            INSERT INTO account_risk_events(user_id,event_type,browser_hash,created_at) VALUES
            (2400,'login',repeat('d',64),now()-interval '2 days'),
            (2401,'login',repeat('d',64),now()-interval '2 days');`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM account_risk_events WHERE user_id IN (2400,2401);
                DELETE FROM users WHERE id IN (2400,2401)`)
		})
		rows, count, err := svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "consistent-"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
		require.Len(t, rows, 1)
		require.Equal(t, []string{"browser"}, rows[0].Reasons)
		require.WithinDuration(t, time.Now().Add(-48*time.Hour), rows[0].LastSeenAt, time.Minute)
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "consistent-", Reason: "login_ip"})
		require.NoError(t, err)
		require.Zero(t, count)
		_, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "consistent-", StartDate: time.Now().In(svc.beijingLocation).Format(time.DateOnly)})
		require.NoError(t, err)
		require.Zero(t, count)
		rows, count, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Search: "consistent-", Scope: "all", Reason: "login_ip"})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
		require.ElementsMatch(t, []string{"browser", "login_ip"}, rows[0].Reasons)
		require.WithinDuration(t, time.Now(), rows[0].LastSeenAt, time.Minute)
	})
	_, _, err = svc.ListRiskAssociations(ctx, 1, 10, RiskAssociationFilters{Scope: "invalid"})
	require.Error(t, err)
}
