//go:build integration

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func newOnsiteSupportPostgres(t *testing.T) (*sql.DB, *OnsiteSupportService) {
	t.Helper()
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires local PostgreSQL for isolated-schema tests")
	}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := pq.ParseURL(dsn)
		require.NoError(t, err)
		dsn = parsed
	}
	require.Contains(t, dsn, "127.0.0.1", "run these tests only on local PostgreSQL")
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	schema := fmt.Sprintf("test_onsite_support_%d", time.Now().UnixNano())
	_, err = admin.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	db, err := sql.Open("postgres", dsn+" search_path="+schema)
	require.NoError(t, err)
	db.SetMaxOpenConns(10)
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		_ = admin.Close()
	})
	_, err = db.Exec(`CREATE TABLE users (
 id BIGINT PRIMARY KEY,email TEXT NOT NULL,status TEXT DEFAULT 'active',role TEXT DEFAULT 'user',
 balance NUMERIC(20,8) NOT NULL DEFAULT 0,gift_balance NUMERIC(20,8) NOT NULL DEFAULT 0,
 registration_ip TEXT DEFAULT '',last_login_ip TEXT DEFAULT '',last_login_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ DEFAULT NOW(),updated_at TIMESTAMPTZ DEFAULT NOW(),deleted_at TIMESTAMPTZ);
 CREATE TABLE settings(key TEXT PRIMARY KEY,value TEXT,updated_at TIMESTAMPTZ DEFAULT NOW());
 CREATE TABLE redeem_codes(id BIGSERIAL PRIMARY KEY,code TEXT UNIQUE,type TEXT,value NUMERIC,
 status TEXT,used_by BIGINT,used_at TIMESTAMPTZ,created_by BIGINT,source TEXT,
 threshold_exempt BOOLEAN DEFAULT FALSE,notes TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
 CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT);
 CREATE TABLE payment_orders(user_id BIGINT,client_ip TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
 INSERT INTO users(id,email) SELECT n,n::text||'@qq.com' FROM generate_series(1,20) n;
 INSERT INTO users(id,email,role) VALUES(100,'100@qq.com','admin'),(101,'101@qq.com','sub_admin');
 UPDATE users SET balance=42,gift_balance=10 WHERE id=20;
 INSERT INTO redeem_codes(code,type,value,status,used_by,used_at,created_by)
 VALUES('historical','admin_balance',15,'used',20,NOW(),100);`)
	require.NoError(t, err)
	for _, filename := range []string{
		"255_user_support.sql", "272_checkin_browser_risk.sql", "273_account_risk_events.sql",
		"276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql",
		"281_account_risk_public_ip_safe_parse.sql", "289_onsite_trial_support.sql",
		"291_checkin_review_evidence.sql", "292_onsite_trial_review_evidence.sql",
		"294_trial_independent_pairs.sql",
	} {
		data, readErr := os.ReadFile("../../migrations/" + filename)
		require.NoError(t, readErr)
		tx, txErr := db.Begin()
		require.NoError(t, txErr)
		_, execErr := tx.Exec(string(data))
		if execErr != nil {
			_ = tx.Rollback()
			t.Fatalf("apply %s: %v", filename, execErr)
		}
		require.NoError(t, tx.Commit())
	}
	return db, NewOnsiteSupportService(db, nil, nil)
}

func onsiteTestWallet(t *testing.T, db *sql.DB, userID int64, balance, gift float64) {
	t.Helper()
	var actualBalance, actualGift float64
	require.NoError(t, db.QueryRow(`SELECT balance,gift_balance FROM users WHERE id=$1`, userID).Scan(&actualBalance, &actualGift))
	require.Equal(t, balance, actualBalance)
	require.Equal(t, gift, actualGift)
}

func TestOnsiteTrialPolicyPostgres(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	claim := func(id int64) *OnsiteTrialApplication {
		status, err := s.Claim(ctx, id, CheckinBrowser{Hash: fmt.Sprintf("policy-browser-%d", id)})
		require.NoError(t, err)
		return status.Application
	}
	pending := claim(1)
	require.Equal(t, "pending", pending.Status)
	second := claim(2)
	rules := TrialReviewRules{"browser_missing": "approve", "numeric_qq_required": "reject"}
	_, err := s.SaveTrialPolicy(ctx, 101, rules)
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	_, err = s.SaveTrialPolicy(ctx, 100, TrialReviewRules{"typo": "approve"})
	require.ErrorIs(t, err, ErrOnsiteSupportInvalidRequest)
	_, err = s.SaveTrialPolicy(ctx, 100, rules)
	require.NoError(t, err)
	require.Equal(t, "granted", claim(3).Status)
	require.Equal(t, "granted", claim(3).Status)
	onsiteTestWallet(t, db, 3, 15, 15)
	_, err = db.Exec("UPDATE users SET email='other@example.com' WHERE id=4")
	require.NoError(t, err)
	require.Equal(t, "rejected", claim(4).Status)
	onsiteTestWallet(t, db, 4, 0, 0)
	preview, err := s.TrialBatch(ctx, 100, "", false)
	require.NoError(t, err)
	require.Equal(t, 2, preview.Approve)
	require.Equal(t, 30, preview.Amount)
	onsiteTestWallet(t, db, 1, 0, 0)
	rejected, err := s.Review(ctx, 100, second.ID, "reject", "  ")
	require.NoError(t, err)
	require.NotEmpty(t, rejected.ReviewReason)
	_, err = s.TrialBatch(ctx, 100, preview.Token, true)
	require.ErrorIs(t, err, ErrTrialPreviewChanged)
	onsiteTestWallet(t, db, 1, 0, 0)
	preview, err = s.TrialBatch(ctx, 100, "", false)
	require.NoError(t, err)
	_, err = s.TrialBatch(ctx, 101, preview.Token, true)
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	_, err = s.TrialBatch(ctx, 100, preview.Token, true)
	require.NoError(t, err)
	_, err = s.TrialBatch(ctx, 100, preview.Token, true)
	require.ErrorIs(t, err, ErrTrialPreviewChanged)
	onsiteTestWallet(t, db, 1, 15, 15)
	_, err = db.Exec("UPDATE onsite_trial_applications SET created_at='2020-01-01' WHERE user_id=1")
	require.NoError(t, err)
	list, err := s.List(ctx, 100, OnsiteTrialFilter{Receipts: true})
	require.NoError(t, err)
	require.Equal(t, pending.ID, list.Items[0].ID)
	require.NotNil(t, list.Items[0].GrantedAt)
	require.Len(t, list.Items, 3) // two new grants and a historical recipient
	list, err = s.List(ctx, 100, OnsiteTrialFilter{Receipts: true, To: "2020-12-31", Q: "1@qq.com"})
	require.NoError(t, err)
	require.Empty(t, list.Items)
}

func TestOnsiteSupportPostgresClaimAndReview(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	status, err := s.Claim(ctx, 1, CheckinBrowser{Hash: "first", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "granted", status.Application.Status)
	onsiteTestWallet(t, db, 1, 15, 15)
	status, err = s.Claim(ctx, 1, CheckinBrowser{Hash: "changed", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "granted", status.Application.Status)
	onsiteTestWallet(t, db, 1, 15, 15)

	status, err = s.Claim(ctx, 2, CheckinBrowser{Hash: "new-cookie", CookiePresent: false})
	require.NoError(t, err)
	require.Equal(t, "pending", status.Application.Status)
	require.Empty(t, status.Application.RiskReasons, "public responses hide risk evidence")
	app, err := s.Detail(ctx, 100, status.Application.ID)
	require.NoError(t, err)
	require.Contains(t, app.RiskReasons, "browser_missing")
	onsiteTestWallet(t, db, 2, 0, 0)

	cfg, err := s.AdminConfig(ctx, 100)
	require.NoError(t, err)
	cfg.Amount = 25
	_, err = s.UpdateConfig(ctx, 100, cfg, false)
	require.NoError(t, err)
	app, err = s.Review(ctx, 100, app.ID, "approve", "人工核实通过")
	require.NoError(t, err)
	require.Equal(t, 15, app.Amount, "approval honors the claimed amount snapshot")
	onsiteTestWallet(t, db, 2, 15, 15)
	_, err = s.Review(ctx, 100, app.ID, "approve", "重试")
	require.NoError(t, err)
	_, err = s.Review(ctx, 100, app.ID, "reject", "重复处理")
	require.ErrorIs(t, err, ErrOnsiteSupportConflict)
	onsiteTestWallet(t, db, 2, 15, 15)

	status, err = s.Claim(ctx, 3, CheckinBrowser{Hash: "third", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, 25, status.Application.Amount)
	onsiteTestWallet(t, db, 3, 25, 25)
	_, err = db.Exec(`UPDATE users SET email='alias@qq.com' WHERE id=4`)
	require.NoError(t, err)
	status, err = s.Claim(ctx, 4, CheckinBrowser{Hash: "fourth", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "pending", status.Application.Status)
	_, err = s.Review(ctx, 100, status.Application.ID, "reject", "请联系人工核实账号")
	require.NoError(t, err)
	status, err = s.Status(ctx, 4)
	require.NoError(t, err)
	require.Equal(t, "rejected", status.Application.Status)
	require.Equal(t, "请联系人工核实账号", status.Application.ReviewReason)
	onsiteTestWallet(t, db, 4, 0, 0)
}

func TestOnsiteSupportPostgresNumericQQEvidenceSnapshot(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	_, err := db.Exec(`UPDATE users SET email='alias@qq.com' WHERE id=4`)
	require.NoError(t, err)
	status, err := s.Claim(ctx, 4, CheckinBrowser{Hash: "numeric-qq-snapshot", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "pending", status.Application.Status)
	require.Nil(t, status.Application.RiskEvidence)
	app, err := s.Detail(ctx, 100, status.Application.ID)
	require.NoError(t, err)
	require.NotNil(t, app.RiskEvidence)
	require.Equal(t, 1, app.RiskEvidence.Version)
	require.False(t, app.RiskEvidence.CapturedAt.IsZero())
	require.Equal(t, []RiskEvidenceRule{{Code: "numeric_qq_required", Items: []RiskEvidenceItem{{Kind: "email", Value: "alias@qq.com"}}}}, app.RiskEvidence.Rules)
	original := app.RiskEvidence
	_, err = db.Exec(`UPDATE users SET email='444444@qq.com' WHERE id=4`)
	require.NoError(t, err)
	status, err = s.Claim(ctx, 4, CheckinBrowser{})
	require.NoError(t, err)
	require.Nil(t, status.Application.RiskEvidence)
	app, err = s.Detail(ctx, 100, app.ID)
	require.NoError(t, err)
	require.Equal(t, original, app.RiskEvidence)
	app, err = s.Review(ctx, 100, app.ID, "reject", "identity review")
	require.NoError(t, err)
	require.Equal(t, original, app.RiskEvidence)
	status, err = s.Status(ctx, 4)
	require.NoError(t, err)
	require.Nil(t, status.Application.RiskEvidence)
	onsiteTestWallet(t, db, 4, 0, 0)
}

func TestOnsiteSupportPostgresPeerEvidenceSnapshot(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	browser := CheckinBrowser{Hash: "private-shared-browser", CookiePresent: true, IP: "8.8.8.8"}
	owner, err := s.Claim(ctx, 1, browser)
	require.NoError(t, err)
	require.Equal(t, "granted", owner.Application.Status)
	status, err := s.Claim(ctx, 2, browser)
	require.NoError(t, err)
	require.Equal(t, "pending", status.Application.Status)
	encoded, err := json.Marshal(status)
	require.NoError(t, err)
	for _, private := range []string{"risk_evidence", "risk_reasons", "related_accounts", browser.Hash, browser.IP, "1@qq.com"} {
		require.NotContains(t, string(encoded), private)
	}
	app, err := s.Detail(ctx, 100, status.Application.ID)
	require.NoError(t, err)
	require.NotNil(t, app.RiskEvidence)
	require.NotEmpty(t, app.RiskEvidence.Rules)
	for _, rule := range app.RiskEvidence.Rules {
		require.Equal(t, int64(1), rule.RelatedUserID)
		require.Equal(t, "1@qq.com", rule.RelatedEmail)
		require.Equal(t, "granted", rule.RelatedStatus)
		require.NotEmpty(t, rule.RelatedDate)
		if rule.Code == "browser" {
			require.Equal(t, []RiskEvidenceItem{{Kind: "browser", Value: browser.Hash}}, rule.Items)
		}
	}
	original := app.RiskEvidence
	var originalJSON []byte
	require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM onsite_trial_applications WHERE id=$1`, app.ID).Scan(&originalJSON))
	_, err = db.Exec(`UPDATE users SET email='changed-peer@example.org' WHERE id=1;
 UPDATE onsite_trial_applications SET browser_hash='changed-peer',user_ip='9.9.9.9' WHERE user_id=1`)
	require.NoError(t, err)
	status, err = s.Claim(ctx, 2, CheckinBrowser{Hash: "changed-claimant"})
	require.NoError(t, err)
	require.Nil(t, status.Application.RiskEvidence)
	app, err = s.Detail(ctx, 100, app.ID)
	require.NoError(t, err)
	require.Equal(t, original, app.RiskEvidence)
	app, err = s.Review(ctx, 100, app.ID, "approve", "verified")
	require.NoError(t, err)
	require.Equal(t, original, app.RiskEvidence)
	var savedJSON []byte
	require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM onsite_trial_applications WHERE id=$1`, app.ID).Scan(&savedJSON))
	require.Equal(t, originalJSON, savedJSON)
	status, err = s.Status(ctx, 2)
	require.NoError(t, err)
	require.Nil(t, status.Application.RiskEvidence)
	onsiteTestWallet(t, db, 2, 15, 15)
}

type onsiteTestUserRepository struct {
	UserRepository
	db *sql.DB
}

func (r onsiteTestUserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	u := &User{ID: id}
	err := r.db.QueryRowContext(ctx, `SELECT email,balance,gift_balance FROM users WHERE id=$1`, id).Scan(&u.Email, &u.Balance, &u.GiftBalance)
	return u, err
}

func TestOnsiteSupportPostgresConcurrentEntrypoints(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	admin := &adminServiceImpl{entClient: client, userRepo: onsiteTestUserRepository{db: db}}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = WithAdminBalanceOperator(ctx, 100)
	_, err := db.Exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash) VALUES(1,'login','same-user')`)
	require.NoError(t, err)
	var wg sync.WaitGroup
	errors := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			if index%2 == 0 {
				_, err := s.Claim(ctx, 1, CheckinBrowser{Hash: "same-user", CookiePresent: true})
				errors <- err
				return
			}
			_, err := admin.UpdateUserBalance(ctx, 1, 15, "add", "测试额度-15刀")
			errors <- err
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	onsiteTestWallet(t, db, 1, 15, 15)
	var count int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM redeem_codes WHERE used_by=1`).Scan(&count))
	require.Equal(t, 1, count)
	var operatorID int64
	require.NoError(t, db.QueryRow(`SELECT created_by FROM redeem_codes WHERE used_by=1`).Scan(&operatorID))
	// A bot winner is attributed to its operator, an onsite winner to the claimant.
	require.Contains(t, []int64{1, 100}, operatorID)
	_, err = db.Exec(`DELETE FROM redeem_codes WHERE used_by=1`)
	require.NoError(t, err)
	_, err = admin.UpdateUserBalance(ctx, 1, 15, "add", "测试额度-15刀")
	require.NoError(t, err)
	onsiteTestWallet(t, db, 1, 15, 15)
}

func TestOnsiteSupportPostgresBotHonorsReview(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	admin := &adminServiceImpl{entClient: client, userRepo: onsiteTestUserRepository{db: db}}
	ctx := context.Background()
	_, err := admin.UpdateUserBalance(ctx, 1, 15, "add", "测试额度-15刀")
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	onsiteTestWallet(t, db, 1, 0, 0)
	operatorCtx := WithAdminBalanceOperator(ctx, 100)
	_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash) VALUES(1,'login','bot-owner')`)
	require.NoError(t, err)
	_, err = admin.UpdateUserBalance(operatorCtx, 1, 15, "add", "测试额度-15刀")
	require.NoError(t, err)
	var actor int64
	require.NoError(t, db.QueryRow(`SELECT created_by FROM redeem_codes WHERE used_by=1`).Scan(&actor))
	require.Equal(t, int64(100), actor)

	cfg, err := s.Config(ctx)
	require.NoError(t, err)
	cfg.Amount = 25
	_, err = s.UpdateConfig(ctx, 100, cfg, false)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash) VALUES(3,'login','configured-amount')`)
	require.NoError(t, err)
	_, err = admin.UpdateUserBalance(operatorCtx, 3, 25, "add", "测试额度-25刀")
	require.NoError(t, err)
	onsiteTestWallet(t, db, 3, 25, 25)
	status, err := s.Claim(ctx, 2, CheckinBrowser{})
	require.NoError(t, err)
	require.Equal(t, "pending", status.Application.Status)
	_, err = admin.UpdateUserBalance(operatorCtx, 2, 15, "add", "测试额度-15刀")
	require.Equal(t, "TRIAL_REVIEW_REQUIRED", infraerrors.Reason(err))
	onsiteTestWallet(t, db, 2, 0, 0)
	status, err = s.Status(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, 25, status.Application.Amount)
	require.Equal(t, "pending", status.Application.Status)
	_, err = s.Review(ctx, 100, status.Application.ID, "reject", "账号待核实")
	require.NoError(t, err)
	_, err = admin.UpdateUserBalance(operatorCtx, 2, 15, "add", "测试额度-15刀")
	require.Equal(t, "TRIAL_REJECTED", infraerrors.Reason(err))
	onsiteTestWallet(t, db, 2, 0, 0)
	status, err = s.Status(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, "rejected", status.Application.Status)
	require.Equal(t, 25, status.Application.Amount)
}

func TestOnsiteSupportPostgresClaimSingleConnection(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `INSERT INTO settings(key,value) VALUES
        ('account_risk_checkin_association_threshold','3'),
        ('account_risk_checkin_association_require_browser','false')`)
	require.NoError(t, err)
	status, err := s.Claim(ctx, 1, CheckinBrowser{Hash: "single-connection", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "granted", status.Application.Status)
	onsiteTestWallet(t, db, 1, 15, 15)
}

func TestOnsiteSupportPostgresRegistrationIPAcrossEntries(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := db.Exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=NOW()-INTERVAL '2 days' WHERE id IN (1,2)`)
	require.NoError(t, err)
	var wg sync.WaitGroup
	results := make(chan *OnsiteSupportStatus, 2)
	errs := make(chan error, 2)
	for _, id := range []int64{1, 2} {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			result, err := s.Claim(ctx, id, CheckinBrowser{Hash: fmt.Sprintf("unique-%d", id), CookiePresent: true})
			results <- result
			errs <- err
		}(id)
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	counts := map[string]int{}
	for result := range results {
		counts[result.Application.Status]++
	}
	require.Equal(t, map[string]int{"granted": 1, "pending": 1}, counts)
	_, err = db.Exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=NOW()-INTERVAL '2 days' WHERE id=3;
 INSERT INTO account_risk_events(user_id,event_type,browser_hash) VALUES(3,'login','bot-unique')`)
	require.NoError(t, err)
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	result, err := ClaimSupportTrialForOperator(ctx, tx, 3, 100)
	require.NoError(t, err)
	require.Equal(t, "pending", result.Application.Status)
	require.NoError(t, tx.Commit())
	require.Equal(t, "TRIAL_REVIEW_REQUIRED", infraerrors.Reason(TrialClaimStatusError(result.Application.Status)))
	onsiteTestWallet(t, db, 3, 0, 0)
	app, err := s.Detail(ctx, 100, result.Application.ID)
	require.NoError(t, err)
	require.Contains(t, app.RiskReasons, "registration_ip_24h")
	require.NotEmpty(t, app.RiskEvidence.Rules)
}

func TestOnsiteTrialPostgresIndependentPairs(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	_, err := db.Exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=NOW()-INTERVAL '2 days' WHERE id IN (1,2,3)`)
	require.NoError(t, err)
	first, err := s.Claim(ctx, 1, CheckinBrowser{Hash: "first", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "granted", first.Application.Status)
	second, err := s.Claim(ctx, 2, CheckinBrowser{Hash: "second", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "pending", second.Application.Status)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	checkin := NewCheckinService(client, nil, nil)
	require.NoError(t, checkin.SetBrowserWhitelist(ctx, "2@qq.com", true, 100, ""))
	var count int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM trial_independent_pairs WHERE user_id=1 AND peer_id=2`).Scan(&count))
	require.Equal(t, 1, count)
	third, err := s.Claim(ctx, 3, CheckinBrowser{Hash: "third", CookiePresent: true})
	require.NoError(t, err)
	require.Equal(t, "pending", third.Application.Status)
	app, err := s.Detail(ctx, 100, third.Application.ID)
	require.NoError(t, err)
	require.Len(t, app.RelatedAccounts, 2)
	require.NoError(t, checkin.SetBrowserWhitelist(ctx, "2@qq.com", false, 100, ""))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM trial_independent_pairs`).Scan(&count))
	require.Zero(t, count)
}

func TestOnsiteSupportPostgresConcurrentAssociatedAccounts(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	statuses := make(chan *OnsiteSupportStatus, 2)
	errors := make(chan error, 2)
	var wg sync.WaitGroup
	for _, userID := range []int64{1, 2} {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			status, err := s.Claim(ctx, id, CheckinBrowser{Hash: "shared-browser", CookiePresent: true})
			statuses <- status
			errors <- err
		}(userID)
	}
	wg.Wait()
	close(statuses)
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	counts := map[string]int{}
	for status := range statuses {
		counts[status.Application.Status]++
	}
	require.Equal(t, map[string]int{"granted": 1, "pending": 1}, counts)
	var total float64
	require.NoError(t, db.QueryRow(`SELECT SUM(balance) FROM users WHERE id IN(1,2)`).Scan(&total))
	require.Equal(t, float64(15), total)
}

func TestOnsiteSupportPostgresRollbackAndLegacy(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	_, err := db.Exec(`CREATE FUNCTION reject_trial_ledger() RETURNS TRIGGER LANGUAGE plpgsql AS $$
 BEGIN IF NEW.used_by=1 THEN RAISE EXCEPTION 'injected ledger failure'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER reject_trial_ledger BEFORE INSERT ON redeem_codes FOR EACH ROW EXECUTE FUNCTION reject_trial_ledger()`)
	require.NoError(t, err)
	_, err = s.Claim(ctx, 1, CheckinBrowser{Hash: "rollback", CookiePresent: true})
	require.Error(t, err)
	onsiteTestWallet(t, db, 1, 0, 0)
	var count int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM support_trial_grants WHERE user_id=1`).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM onsite_trial_applications WHERE user_id=1`).Scan(&count))
	require.Zero(t, count)
	_, err = db.Exec(`DROP TRIGGER reject_trial_ledger ON redeem_codes`)
	require.NoError(t, err)
	_, err = s.Claim(ctx, 1, CheckinBrowser{Hash: "rollback", CookiePresent: true})
	require.NoError(t, err)
	onsiteTestWallet(t, db, 1, 15, 15)

	status, err := s.Status(ctx, 20)
	require.NoError(t, err)
	require.True(t, status.Application.Legacy)
	app, err := s.Detail(ctx, 100, status.Application.ID)
	require.NoError(t, err)
	require.Nil(t, app.RiskEvidence)
	_, err = db.Exec(`DELETE FROM redeem_codes WHERE used_by=20`)
	require.NoError(t, err)
	status, err = s.Claim(ctx, 20, CheckinBrowser{})
	require.NoError(t, err)
	require.True(t, status.Application.Legacy)
	onsiteTestWallet(t, db, 20, 42, 10)
}

func TestOnsiteSupportPostgresPermissionsConfigAndDates(t *testing.T) {
	db, s := newOnsiteSupportPostgres(t)
	ctx := context.Background()
	_, err := s.List(ctx, 1, OnsiteTrialFilter{})
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	_, err = s.List(ctx, 101, OnsiteTrialFilter{})
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	_, err = db.Exec(`INSERT INTO user_support_access(user_id,enabled,updated_by) VALUES(101,TRUE,100)`)
	require.NoError(t, err)
	_, err = s.List(ctx, 101, OnsiteTrialFilter{})
	require.NoError(t, err)
	_, err = s.AdminConfig(ctx, 101)
	require.ErrorIs(t, err, ErrUserSupportForbidden)
	cfg := OnsiteSupportConfig{Enabled: true, Amount: 17, AIBaseURL: "https://example.com/v1", AIModel: "test", AIAPIKey: "secret-test-value"}
	_, err = s.UpdateConfig(ctx, 100, cfg, false)
	require.NoError(t, err)
	cfg.AIAPIKey = ""
	cfg.Amount = 18
	cfg, err = s.UpdateConfig(ctx, 100, cfg, false)
	require.NoError(t, err)
	require.Equal(t, "secret-test-value", cfg.AIAPIKey)
	encoded, err := json.Marshal(cfg)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "secret-test-value")
	cfg, err = s.UpdateConfig(ctx, 100, cfg, true)
	require.NoError(t, err)
	require.False(t, cfg.AIKeyConfigured)
	_, err = db.Exec(`UPDATE onsite_trial_applications SET created_at='2026-12-01T16:00:00Z' WHERE user_id=20`)
	require.NoError(t, err)
	list, err := s.List(ctx, 100, OnsiteTrialFilter{From: "2026-12-02", To: "2026-12-02"})
	require.NoError(t, err)
	require.Equal(t, 1, list.Total)
	list, err = s.List(ctx, 100, OnsiteTrialFilter{From: "2026-12-01", To: "2026-12-01"})
	require.NoError(t, err)
	require.Zero(t, list.Total)
	cfg.Enabled = false
	_, err = s.UpdateConfig(ctx, 100, cfg, false)
	require.NoError(t, err)
	_, err = s.Claim(ctx, 1, CheckinBrowser{Hash: "disabled", CookiePresent: true})
	require.ErrorIs(t, err, ErrOnsiteSupportDisabled)
	onsiteTestWallet(t, db, 1, 0, 0)
}
