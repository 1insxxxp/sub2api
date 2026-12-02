package service

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func newRegistrationRiskTestDB(t *testing.T) (*sql.DB, *dbent.Client) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE account_risk_events(user_id BIGINT,event_type TEXT,browser_hash TEXT,ip_address TEXT,user_agent TEXT,created_at TIMESTAMP);
 CREATE TABLE account_registration_risk_counts(day TEXT, action TEXT, hits BIGINT, PRIMARY KEY(day,action));
 CREATE TABLE account_registration_cooldowns(ip_address TEXT PRIMARY KEY,expires_at TIMESTAMP);
 CREATE TABLE account_registration_browser_claims(ip_address TEXT,browser_hash TEXT,user_id BIGINT,created_at TIMESTAMP,PRIMARY KEY(ip_address,browser_hash));
 CREATE TABLE account_registration_captcha(ip_address TEXT,browser_hash TEXT,scope TEXT,expires_at TIMESTAMP, PRIMARY KEY(ip_address,browser_hash,scope));`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	return db, client
}

func TestRegistrationSameIPBrowserOnlyOnce(t *testing.T) {
	db, client := newRegistrationRiskTestDB(t)
	ctx := context.Background()
	cfg := AccountRiskConfig{RegistrationMode: "observe", RegistrationIdentityLimitEnabled: true, WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15}
	now := time.Now().UTC()
	signup := func(ip, browser string, oauth bool, id int64) error {
		tx, err := client.Tx(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback() }()
		src := &RegistrationRiskSource{IP: ip, BrowserHash: browser, OAuth: oauth}
		if err := src.CompleteRegistration(ctx, tx.Client(), cfg, id, fmt.Sprintf("u%d@example.org", id), now); err != nil {
			return err
		}
		return tx.Commit()
	}
	require.NoError(t, signup("192.0.2.1", "browser-a", false, 1))
	// Expiry of detailed events must not release the registration identity.
	_, err := db.Exec("DELETE FROM account_risk_events")
	require.NoError(t, err)
	require.ErrorIs(t, signup("192.0.2.1", "browser-a", false, 2), ErrRegistrationSourceAlreadyUsed)
	require.ErrorIs(t, signup("192.0.2.1", "browser-a", true, 3), ErrRegistrationSourceAlreadyUsed)
	require.NoError(t, signup("192.0.2.1", "browser-b", false, 4))
	require.NoError(t, signup("192.0.2.2", "browser-a", false, 5))
	var count int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM account_registration_browser_claims").Scan(&count))
	require.Equal(t, 3, count)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	src := &RegistrationRiskSource{IP: "192.0.2.3", BrowserHash: "rolled-back"}
	require.NoError(t, src.CompleteRegistration(ctx, tx.Client(), cfg, 6, "rollback@example.org", now))
	require.NoError(t, tx.Rollback())
	require.NoError(t, signup(src.IP, src.BrowserHash, false, 7))
	require.True(t, isRegistrationRiskError(ErrRegistrationSourceAlreadyUsed))
	cfg.RegistrationIdentityLimitEnabled = false
	require.NoError(t, signup("192.0.2.1", "browser-a", true, 8))
	require.NoError(t, signup("192.0.2.4", "browser-disabled", false, 9))
	cfg.RegistrationIdentityLimitEnabled = true
	require.ErrorIs(t, signup("192.0.2.1", "browser-a", false, 10), ErrRegistrationSourceAlreadyUsed)
	require.ErrorIs(t, signup("192.0.2.4", "browser-disabled", true, 11), ErrRegistrationSourceAlreadyUsed)
}

func TestSignupDuplicateIdentityRejectedBeforeCaptcha(t *testing.T) {
	db, client := newRegistrationRiskTestDB(t)
	_, err := db.Exec(`INSERT INTO account_registration_browser_claims(ip_address,browser_hash,user_id,created_at) VALUES ('192.0.2.1','browser',1,CURRENT_TIMESTAMP)`)
	require.NoError(t, err)
	settings := newAffiliateTierServiceSettingRepo()
	svc := &AuthService{entClient: client, settingService: NewSettingService(settings, nil)}
	ctx := WithRegistrationRiskSource(context.Background(), &RegistrationRiskSource{IP: "::ffff:192.0.2.1", BrowserHash: "browser"})
	for _, skip := range []bool{false, true} {
		require.ErrorIs(t, svc.VerifySignupCaptcha(ctx, CaptchaProof{}, "192.0.2.1", "another@example.org", skip), ErrRegistrationSourceAlreadyUsed)
	}
	settings.values[registrationIdentityLimitKey] = "false"
	require.NoError(t, svc.VerifySignupCaptcha(ctx, CaptchaProof{}, "192.0.2.1", "another@example.org", true))
}

func TestRegistrationRejectionDoesNotExposeSignals(t *testing.T) {
	require.NotContains(t, ErrRegistrationSourceAlreadyUsed.Error(), "IP")
	require.NotContains(t, ErrRegistrationSourceAlreadyUsed.Error(), "浏览器")
}

func TestRegistrationRiskChallengeCooldownAndExpiry(t *testing.T) {
	db, client := newRegistrationRiskTestDB(t)
	source := &RegistrationRiskSource{IP: "192.0.2.2", BrowserHash: "browser"}
	now := time.Now().UTC()
	cfg := AccountRiskConfig{RegistrationMode: "enforce", WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15}
	ctx := context.Background()
	signup := func(n int, at time.Time) error {
		source.BrowserHash = fmt.Sprintf("browser-%d", n)
		tx, err := client.Tx(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback() }()
		if err = source.CompleteRegistration(ctx, tx.Client(), cfg, int64(n), "user@example.com", at); err != nil {
			return err
		}
		return tx.Commit()
	}
	for n := 1; n <= 3; n++ {
		require.NoError(t, signup(n, now))
	}
	require.ErrorIs(t, signup(4, now), ErrRegistrationCaptchaRequired)
	for n := 4; n <= 6; n++ {
		source.BrowserHash = fmt.Sprintf("browser-%d", n)
		require.NoError(t, source.saveCaptchaReceipt(ctx, client, "user@example.com", now))
		require.NoError(t, signup(n, now))
	}
	require.ErrorIs(t, signup(7, now.Add(6*time.Minute)), ErrRegistrationCoolingDown)
	require.NoError(t, signup(7, now.Add(16*time.Minute)))
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM account_risk_events").Scan(&count))
	require.Equal(t, 7, count)
}
