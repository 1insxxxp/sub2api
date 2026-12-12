//go:build integration

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationEvidence(t *testing.T) {
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL test database")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	schema := fmt.Sprintf("test_association_%d", time.Now().UnixNano())
	_, err = db.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = db.Exec("DROP SCHEMA " + schema + " CASCADE") })
	_, err = db.Exec("SET search_path TO " + schema)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE TABLE users(id BIGINT PRIMARY KEY,email TEXT,registration_ip TEXT DEFAULT '',created_at TIMESTAMPTZ DEFAULT NOW(),last_login_ip TEXT DEFAULT '',last_login_at TIMESTAMPTZ,deleted_at TIMESTAMPTZ);
 CREATE TABLE user_checkins(user_id BIGINT,checkin_date TEXT);
 CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT);
 CREATE TABLE payment_orders(user_id BIGINT,client_ip TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
 INSERT INTO users(id,email) SELECT n,'user'||n FROM generate_series(1,4) n;`)
	require.NoError(t, err)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql", "281_account_risk_public_ip_safe_parse.sql", "291_checkin_review_evidence.sql"} {
		data, e := os.ReadFile("../../migrations/" + file)
		require.NoError(t, e)
		_, e = db.Exec(string(data))
		require.NoError(t, e)
	}
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	for _, test := range []struct{ value, expected string }{
		{"", ""}, {"not-an-ip", ""}, {"10.0.0.1", ""}, {"100.64.0.1", ""},
		{"8.8.8.8/32", ""}, {"8.8.8.8", "8.8.8.8"}, {"::ffff:8.8.8.8", "8.8.8.8"},
		{"2606:4700:4700::1111", "2606:4700:4700::1111"},
	} {
		var result string
		require.NoError(t, db.QueryRow(`SELECT COALESCE(host(account_risk_public_ip($1)),'')`, test.value).Scan(&result))
		require.Equal(t, test.expected, result, test.value)
	}
	now := time.Now()
	const day = "2026-12-01"
	cfg, _ := ReadAccountRiskConfig(context.Background(), nil)
	cfg.CheckinMode = "enforce"
	reset := func() {
		t.Helper()
		_, e := db.Exec(`TRUNCATE user_checkins,user_affiliates,payment_orders,account_risk_events,account_risk_usage_ips,checkin_browser_claims,checkin_browser_reviews,checkin_browser_whitelist,checkin_identity_members,checkin_identity_groups; UPDATE users SET email='user'||id,registration_ip='',last_login_ip='',last_login_at=NULL,deleted_at=NULL,created_at=NOW()`)
		require.NoError(t, e)
		cfg.CheckinMode = "enforce"
		cfg.AssociationThreshold = 2
		cfg.AssociationRequireBrowser = false
	}
	exec := func(q string, args ...any) { t.Helper(); _, e := db.Exec(q, args...); require.NoError(t, e) }
	claim := func(hash, ip string) bool {
		t.Helper()
		held, e := claimCheckinAssociation(context.Background(), client, CheckinBrowser{Hash: hash, IP: ip}, day, 2, cfg, now)
		require.NoError(t, e)
		return held
	}
	award := func() { exec(`INSERT INTO user_checkins VALUES(1,$1)`, day) }
	browser := func() {
		exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash,created_at) VALUES(1,'checkin','shared',$1)`, now)
	}
	t.Run("snapshot lists all matched accounts and the exact indicators", func(t *testing.T) {
		reset()
		award()
		browser()
		exec(`INSERT INTO user_checkins VALUES(3,$1)`, day)
		exec(`INSERT INTO user_affiliates VALUES(1,4),(2,4),(3,2)`)
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id IN (1,3)`)
		require.True(t, claim("shared", "8.8.8.8"))
		var raw []byte
		require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM checkin_browser_reviews WHERE user_id=2`).Scan(&raw))
		var snapshot RiskReviewEvidence
		require.NoError(t, json.Unmarshal(raw, &snapshot))
		require.Equal(t, now.UTC(), snapshot.CapturedAt.UTC())
		require.Len(t, snapshot.Rules, 2)
		require.EqualValues(t, 1, snapshot.Rules[0].RelatedUserID)
		require.Equal(t, "user1", snapshot.Rules[0].RelatedEmail)
		require.Equal(t, 3, snapshot.Rules[0].IndicatorCount)
		require.Equal(t, 2, snapshot.Rules[0].Threshold)
		require.Equal(t, []RiskEvidenceItem{{Kind: "registration_ip", Value: "8.8.8.8"}, {Kind: "browser", Value: "shared"}, {Kind: "common_inviter", UserID: 4, Email: "user4"}}, snapshot.Rules[0].Items)
		require.EqualValues(t, 3, snapshot.Rules[1].RelatedUserID)
		require.Equal(t, []RiskEvidenceItem{{Kind: "registration_ip", Value: "8.8.8.8"}, {Kind: "invited_user"}}, snapshot.Rules[1].Items)
		cfg.AssociationThreshold = 1
		exec(`UPDATE users SET email='changed',registration_ip='' WHERE id=1; DELETE FROM user_affiliates`)
		require.True(t, claim("shared", "9.9.9.9"))
		var after []byte
		require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM checkin_browser_reviews WHERE user_id=2`).Scan(&after))
		require.JSONEq(t, string(raw), string(after))
	})
	t.Run("strict snapshot includes association and every confirmed identity match", func(t *testing.T) {
		reset()
		cfg.CheckinMode = "strict"
		award()
		browser()
		exec(`INSERT INTO user_checkins VALUES(3,$1)`, day)
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
		exec(`INSERT INTO checkin_identity_groups(id) VALUES(1);
 INSERT INTO checkin_identity_members(user_id,group_id,reason) VALUES(1,1,'verified'),(2,1,'verified'),(3,1,'verified')`)
		require.True(t, claim("shared", "8.8.8.8"))
		var raw []byte
		var trigger string
		var relatedID int64
		require.NoError(t, db.QueryRow(`SELECT risk_evidence,trigger_reason,related_user_id FROM checkin_browser_reviews WHERE user_id=2`).Scan(&raw, &trigger, &relatedID))
		var snapshot RiskReviewEvidence
		require.NoError(t, json.Unmarshal(raw, &snapshot))
		require.Equal(t, "association_browser_ip", trigger)
		require.EqualValues(t, 1, relatedID)
		require.Len(t, snapshot.Rules, 3)
		require.Equal(t, "association_browser_ip", snapshot.Rules[0].Code)
		for i, peerID := range []int64{1, 3} {
			rule := snapshot.Rules[i+1]
			require.Equal(t, "confirmed_identity", rule.Code)
			require.Equal(t, peerID, rule.RelatedUserID)
			require.Equal(t, fmt.Sprintf("user%d", peerID), rule.RelatedEmail)
			require.Equal(t, "checkin_awarded", rule.RelatedStatus)
			require.Equal(t, day, rule.RelatedDate)
			require.Equal(t, []RiskEvidenceItem{{Kind: "confirmed_identity", Value: "1"}}, rule.Items)
		}
		exec(`DELETE FROM checkin_identity_members; UPDATE users SET email='changed' WHERE id=3`)
		require.True(t, claim("shared", "8.8.8.8"))
		var after []byte
		require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM checkin_browser_reviews WHERE user_id=2`).Scan(&after))
		require.JSONEq(t, string(raw), string(after))
	})
	t.Run("decision uses locked request evidence", func(t *testing.T) {
		reset()
		award()
		browser()
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
		request := CheckinBrowser{Hash: "unique", IP: "8.8.8.8"}
		snapshot, err := loadCheckinAssociationSignals(context.Background(), client, 2, request, now)
		require.NoError(t, err)
		exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash,created_at) VALUES(2,'login','shared',$1)`, now)
		held, err := claimCheckinAssociation(context.Background(), client, request, day, 2, cfg, now, snapshot)
		require.NoError(t, err)
		require.False(t, held, "new unprotected evidence must wait until the next request")
		require.True(t, claim("unique", "8.8.8.8"))
	})
	for _, source := range []string{"registration", "login", "payment", "usage", "checkin"} {
		t.Run(source+" IP plus browser", func(t *testing.T) {
			reset()
			award()
			browser()
			switch source {
			case "registration":
				exec(`UPDATE users SET registration_ip='::ffff:8.8.8.8' WHERE id=1`)
			case "login":
				exec(`UPDATE users SET last_login_ip='8.8.8.8',last_login_at=$1 WHERE id=1`, now)
			case "payment":
				exec(`INSERT INTO payment_orders VALUES(1,'8.8.8.8',$1)`, now)
			case "usage":
				exec(`INSERT INTO account_risk_usage_ips VALUES($1,1,'8.8.8.8',$1,$1)`, now)
			case "checkin":
				exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'checkin','8.8.8.8',$1)`, now)
			}
			require.True(t, claim("shared", "8.8.8.8"))
			var trigger string
			require.NoError(t, db.QueryRow(`SELECT trigger_reason FROM checkin_browser_reviews WHERE user_id=2`).Scan(&trigger))
			require.Equal(t, "association_browser_ip", trigger)
			require.True(t, claim("different", "9.9.9.9"), "pending review survives browser change")
			exec(`UPDATE checkin_browser_reviews SET status='rejected' WHERE user_id=2`)
			_, e := claimCheckinAssociation(context.Background(), client, CheckinBrowser{Hash: "new"}, day, 2, cfg, now)
			require.ErrorContains(t, e, "审核未通过")
			exec(`UPDATE checkin_browser_reviews SET status='approved' WHERE user_id=2`)
			require.False(t, claim("shared", "8.8.8.8"))
		})
	}
	t.Run("no actual reward and previous day do not hold", func(t *testing.T) {
		reset()
		browser()
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
		require.False(t, claim("shared", "8.8.8.8"))
		exec(`INSERT INTO user_checkins VALUES(1,'2026-11-30')`)
		require.False(t, claim("shared", "8.8.8.8"))
	})
	t.Run("IP source classes stay per peer", func(t *testing.T) {
		reset()
		cfg.AssociationThreshold = 3
		award()
		browser()
		exec(`INSERT INTO user_checkins VALUES(3,$1)`, day)
		exec(`UPDATE users SET registration_ip='8.8.8.8',last_login_ip='8.8.8.8',last_login_at=$1 WHERE id=3`, now)
		require.False(t, claim("shared", "8.8.8.8"), "two IP source categories from one peer do not pool with a different peer's browser evidence")
		cfg.AssociationRequireBrowser = false
		require.False(t, claim("unique", "8.8.8.8"))
	})
	t.Run("invitation pairs without browser requirement", func(t *testing.T) {
		reset()
		award()
		exec(`INSERT INTO user_affiliates VALUES(2,1)`)
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
		require.True(t, claim("unique", "8.8.8.8"))
	})
	t.Run("all three classes and whitelist", func(t *testing.T) {
		reset()
		award()
		browser()
		exec(`INSERT INTO user_affiliates VALUES(1,2)`)
		cfg.AssociationThreshold = 3
		require.False(t, claim("shared", "8.8.8.8"))
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
		require.True(t, claim("shared", "8.8.8.8"))
		exec(`INSERT INTO checkin_browser_whitelist(user_id) VALUES(2)`)
		require.False(t, claim("shared", "8.8.8.8"))
	})
	t.Run("private and expired IP ignored", func(t *testing.T) {
		reset()
		award()
		browser()
		exec(`UPDATE users SET registration_ip='10.0.0.1' WHERE id=1`)
		require.False(t, claim("shared", "10.0.0.1"))
		exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=$1 WHERE id=1`, now.AddDate(0, 0, -91))
		require.False(t, claim("shared", "8.8.8.8"))
	})
	t.Run("many IPs from one source do not accumulate", func(t *testing.T) {
		reset()
		cfg.AssociationThreshold = 2
		award()
		for _, ip := range []string{"8.8.8.8", "8.8.4.4", "1.1.1.1", "1.0.0.1", "9.9.9.9"} {
			exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'checkin',$1,$2),(2,'checkin',$1,$2)`, ip, now)
		}
		require.False(t, claim("unique", ""))
		exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'login','8.8.8.8',$1),(2,'login','8.8.8.8',$1)`, now)
		require.True(t, claim("unique", ""), "a second distinct IP source counts as a separate indicator")
	})
	t.Run("same source IP count stays one with browser requirement", func(t *testing.T) {
		reset()
		cfg.AssociationThreshold = 2
		cfg.AssociationRequireBrowser = true
		award()
		for _, ip := range []string{"8.8.8.8", "8.8.4.4", "1.1.1.1", "1.0.0.1", "9.9.9.9"} {
			exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'checkin',$1,$2),(2,'checkin',$1,$2)`, ip, now)
		}
		require.False(t, claim("unique", ""))
		exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'login','208.67.222.222',$1),(2,'login','208.67.222.222',$1)`, now)
		require.True(t, claim("unique", ""), "two source categories are two indicators regardless of address count")
	})
	t.Run("observe only logs matched rules", func(t *testing.T) {
		reset()
		award()
		browser()
		exec(`INSERT INTO user_affiliates VALUES(2,1)`)
		cfg.CheckinMode = "observe"
		require.False(t, claim("shared", ""))
		var status string
		require.NoError(t, db.QueryRow(`SELECT status FROM checkin_browser_reviews WHERE user_id=2`).Scan(&status))
		require.Equal(t, "observed", status)
		cfg.CheckinMode = "enforce"
		require.True(t, claim("shared", ""))
	})
}
