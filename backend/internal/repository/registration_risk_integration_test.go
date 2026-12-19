//go:build integration

package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPostgresRegistrationClaimsMigration(t *testing.T) {
	tx, err := integrationDB.Begin()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	schema := fmt.Sprintf("registration_claim_test_%d", time.Now().UnixNano())
	_, err = tx.Exec("CREATE SCHEMA " + schema + "; SET LOCAL search_path TO " + schema)
	require.NoError(t, err)
	_, err = tx.Exec(`CREATE TABLE users(id BIGINT PRIMARY KEY);
 CREATE TABLE account_risk_events(id BIGINT PRIMARY KEY,user_id BIGINT,event_type TEXT,ip_address TEXT,browser_hash TEXT,created_at TIMESTAMPTZ);
 INSERT INTO users VALUES (1),(2);
 INSERT INTO account_risk_events VALUES
 (1,1,'register','192.0.2.1','browser',NOW()-INTERVAL '2 days'),
 (2,2,'register','192.0.2.1','browser',NOW()),
 (3,2,'login','192.0.2.2','browser',NOW()),
 (4,2,'register','','browser',NOW());`)
	require.NoError(t, err)
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "283_registration_browser_claims.sql"))
	require.NoError(t, err)
	for range 2 {
		_, err = tx.Exec(string(migration))
		require.NoError(t, err)
	}
	var count, userID int
	require.NoError(t, tx.QueryRow("SELECT COUNT(*),MIN(user_id) FROM account_registration_browser_claims").Scan(&count, &userID))
	require.Equal(t, 1, count)
	require.Equal(t, 1, userID)
	_, err = tx.Exec("DELETE FROM users WHERE id=1")
	require.NoError(t, err)
	var retained bool
	require.NoError(t, tx.QueryRow("SELECT user_id IS NULL FROM account_registration_browser_claims").Scan(&retained))
	require.True(t, retained)
}

func TestPostgresConcurrentRegistrationSameIPBrowser(t *testing.T) {
	client := testEntClient(t)
	suffix := time.Now().UnixNano()
	ip := fmt.Sprintf("2001:db8:1::%x:%x", uint16(suffix>>16), uint16(suffix))
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM account_registration_browser_claims WHERE ip_address=$1", ip)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM account_risk_events WHERE ip_address=$1", ip)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM users WHERE registration_ip=$1", ip)
		require.NoError(t, err)
	})
	verifySameIPBrowserRegistration(t, NewUserRepository(client, integrationDB), client, ip, fmt.Sprintf("pair-%d-", suffix))
}

func TestPostgresConcurrentRegistrationRisk(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	settings := NewSettingRepository(client)
	keys := []string{"account_risk_registration_mode", "account_risk_challenge_count"}
	prior, err := settings.GetMultiple(ctx, keys)
	require.NoError(t, err)
	t.Cleanup(func() {
		for _, key := range keys {
			if value, ok := prior[key]; ok {
				_, err := integrationDB.Exec(`UPDATE settings SET value=$2 WHERE key=$1`, key, value)
				require.NoError(t, err)
			} else {
				_, err := integrationDB.Exec(`DELETE FROM settings WHERE key=$1`, key)
				require.NoError(t, err)
			}
		}
	})
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{keys[0]: "enforce", keys[1]: "1"}))
	suffix := time.Now().UnixNano()
	ip := fmt.Sprintf("2001:db8::%x:%x", uint16(suffix>>16), uint16(suffix))
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM account_registration_browser_claims WHERE ip_address=$1", ip)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM users WHERE registration_ip=$1", ip)
		require.NoError(t, err)
	})
	verifyConcurrentRegistration(t, NewUserRepository(client, integrationDB), client, ip, fmt.Sprintf("risk-%d-", suffix))
}
