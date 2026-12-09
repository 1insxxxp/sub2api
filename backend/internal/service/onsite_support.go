package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
)

const onsiteSupportConfigKey = "onsite_support_config"
const onsiteSupportConfigLock int64 = 0x4f4e53495445

var (
	ErrOnsiteSupportInvalidRequest = errors.New("invalid onsite support request")
	ErrOnsiteSupportBusy           = errors.New("onsite support is busy")
	ErrOnsiteSupportDisabled       = errors.New("onsite trial is disabled")
	ErrOnsiteSupportConflict       = errors.New("trial was already reviewed")
)

type OnsiteSupportConfig struct {
	Enabled         bool   `json:"enabled"`
	Amount          int    `json:"amount"`
	AIBaseURL       string `json:"ai_base_url"`
	AIModel         string `json:"ai_model"`
	AIAPIKey        string `json:"-"`
	AIKeyConfigured bool   `json:"ai_key_configured"`
}

// The storage DTO is separate so the secret can never be serialized by an API.
type onsiteSupportStoredConfig struct {
	OnsiteSupportConfig
	Key string `json:"key"`
}

func defaultOnsiteSupportConfig() OnsiteSupportConfig {
	return OnsiteSupportConfig{Enabled: true, Amount: 15}
}
func (c OnsiteSupportConfig) aiEnabled() bool {
	return c.AIBaseURL != "" && c.AIModel != "" && c.AIAPIKey != ""
}
func (c OnsiteSupportConfig) validate() error {
	if c.Amount < 1 || c.Amount > 1000 || len(c.AIModel) > 200 || len(c.AIAPIKey) > 8192 || strings.ContainsAny(c.AIAPIKey, "\r\n") {
		return ErrOnsiteSupportInvalidRequest
	}
	if c.AIBaseURL != "" {
		u, e := url.Parse(c.AIBaseURL)
		if e != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return ErrOnsiteSupportInvalidRequest
		}
		if _, e = urlvalidator.ValidateHTTPSURL(c.AIBaseURL, urlvalidator.ValidationOptions{}); e != nil {
			return ErrOnsiteSupportInvalidRequest
		}
	}
	return nil
}

type OnsiteTrialApplication struct {
	ID              int64                 `json:"id"`
	UserID          int64                 `json:"user_id"`
	Email           string                `json:"email"`
	Status          string                `json:"status"`
	Amount          int                   `json:"amount"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	ReviewedAt      *time.Time            `json:"reviewed_at"`
	ReviewedBy      *int64                `json:"reviewed_by,omitempty"`
	ReviewReason    string                `json:"review_reason"`
	GrantedAt       *time.Time            `json:"granted_at"`
	Legacy          bool                  `json:"legacy"`
	RiskReasons     []string              `json:"risk_reasons,omitempty"`
	RelatedAccounts []OnsiteTrialRiskPeer `json:"related_accounts,omitempty"`
	RiskEvidence    *RiskReviewEvidence   `json:"risk_evidence,omitempty"`
}

func (a *OnsiteTrialApplication) public() *OnsiteTrialApplication {
	if a == nil {
		return nil
	}
	copy := *a
	copy.RiskReasons = nil
	copy.RelatedAccounts = nil
	copy.RiskEvidence = nil
	copy.ReviewedBy = nil
	return &copy
}

type OnsiteSupportStatus struct {
	GrantedNow  bool                    `json:"-"`
	Enabled     bool                    `json:"enabled"`
	Amount      int                     `json:"amount"`
	AIEnabled   bool                    `json:"ai_enabled"`
	Application *OnsiteTrialApplication `json:"application"`
}
type OnsiteTrialList struct {
	Items        []*OnsiteTrialApplication `json:"items"`
	Total        int                       `json:"total"`
	PendingCount int                       `json:"pending_count"`
	Page         int                       `json:"page"`
	PageSize     int                       `json:"page_size"`
}
type OnsiteTrialFilter struct {
	Status, Q, From, To string
	Page, PageSize      int
	Receipts            bool
}
type OnsiteSupportService struct {
	db           *sql.DB
	billingCache userSupportBalanceInvalidator
	authCache    APIKeyAuthCacheInvalidator
	chatSlots    chan struct{}
	chatMutex    sync.Mutex
	chatLast     map[int64]time.Time
}

func NewOnsiteSupportService(db *sql.DB, billing *BillingCacheService, keys *APIKeyService) *OnsiteSupportService {
	s := &OnsiteSupportService{db: db, chatSlots: make(chan struct{}, 2), chatLast: map[int64]time.Time{}}
	if billing != nil {
		s.billingCache = billing
	}
	if keys != nil {
		s.authCache = keys
	}
	return s
}
func readOnsiteConfig(ctx context.Context, q TrialSQLExecutor) (OnsiteSupportConfig, error) {
	cfg := defaultOnsiteSupportConfig()
	var value string
	err := trialQueryRow(ctx, q, `SELECT value FROM settings WHERE key=$1`, []any{onsiteSupportConfigKey}, &value)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	stored := onsiteSupportStoredConfig{OnsiteSupportConfig: cfg}
	if err = json.Unmarshal([]byte(value), &stored); err != nil {
		return cfg, err
	}
	cfg = stored.OnsiteSupportConfig
	cfg.AIAPIKey = stored.Key
	cfg.AIKeyConfigured = cfg.AIAPIKey != ""
	return cfg, cfg.validate()
}
func (s *OnsiteSupportService) Config(ctx context.Context) (OnsiteSupportConfig, error) {
	return readOnsiteConfig(ctx, s.db)
}
func (s *OnsiteSupportService) requireAccess(ctx context.Context, q TrialSQLExecutor, actor int64, main bool) error {
	var allowed bool
	err := trialQueryRow(ctx, q, `SELECT EXISTS(SELECT 1 FROM users u LEFT JOIN user_support_access a ON a.user_id=u.id
        WHERE u.id=$1 AND u.deleted_at IS NULL AND u.status='active'
        AND (u.role='admin' OR (NOT $2 AND u.role='sub_admin' AND COALESCE(a.enabled,FALSE))))`, []any{actor, main}, &allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrUserSupportForbidden
	}
	return nil
}
func (s *OnsiteSupportService) AdminConfig(ctx context.Context, actor int64) (OnsiteSupportConfig, error) {
	if err := s.requireAccess(ctx, s.db, actor, true); err != nil {
		return OnsiteSupportConfig{}, err
	}
	return s.Config(ctx)
}
func (s *OnsiteSupportService) UpdateConfig(ctx context.Context, actor int64, cfg OnsiteSupportConfig, clearKey bool) (OnsiteSupportConfig, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return cfg, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, onsiteSupportConfigLock); err != nil {
		return cfg, err
	}
	if err = s.requireAccess(ctx, tx, actor, true); err != nil {
		return cfg, err
	}
	previous, err := readOnsiteConfig(ctx, tx)
	if err != nil {
		return cfg, err
	}
	cfg.AIBaseURL = strings.TrimRight(strings.TrimSpace(cfg.AIBaseURL), "/")
	cfg.AIModel = strings.TrimSpace(cfg.AIModel)
	cfg.AIAPIKey = strings.TrimSpace(cfg.AIAPIKey)
	if clearKey {
		cfg.AIAPIKey = ""
	} else if cfg.AIAPIKey == "" {
		cfg.AIAPIKey = previous.AIAPIKey
	}
	if err = cfg.validate(); err != nil {
		return cfg, err
	}
	cfg.AIKeyConfigured = cfg.AIAPIKey != ""
	data, err := json.Marshal(onsiteSupportStoredConfig{OnsiteSupportConfig: cfg, Key: cfg.AIAPIKey})
	if err != nil {
		return cfg, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,NOW())
        ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, onsiteSupportConfigKey, string(data))
	if err != nil {
		return cfg, err
	}
	return cfg, tx.Commit()
}

const onsiteApplicationColumns = `id,user_id,email,status,amount,created_at,updated_at,reviewed_at,reviewed_by,review_reason,granted_at,legacy,risk_reasons,related_accounts,risk_evidence`

func scanOnsiteApplication(rows *sql.Rows) (*OnsiteTrialApplication, error) {
	app := &OnsiteTrialApplication{}
	var reasons, peers, evidence []byte
	err := rows.Scan(&app.ID, &app.UserID, &app.Email, &app.Status, &app.Amount, &app.CreatedAt, &app.UpdatedAt, &app.ReviewedAt, &app.ReviewedBy, &app.ReviewReason, &app.GrantedAt, &app.Legacy, &reasons, &peers, &evidence)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(reasons, &app.RiskReasons); err != nil {
		return nil, err
	}
	if err = json.Unmarshal(peers, &app.RelatedAccounts); err != nil {
		return nil, err
	}
	app.RiskEvidence, err = decodeRiskReviewEvidence(evidence)
	if err != nil {
		return nil, err
	}
	return app, nil
}
func readOnsiteApplication(ctx context.Context, q TrialSQLExecutor, condition string, args ...any) (*OnsiteTrialApplication, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+onsiteApplicationColumns+` FROM onsite_trial_applications WHERE `+condition, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	return scanOnsiteApplication(rows)
}
func (s *OnsiteSupportService) Status(ctx context.Context, userID int64) (*OnsiteSupportStatus, error) {
	cfg, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	var active bool
	if err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active')`, userID).Scan(&active); err != nil {
		return nil, err
	}
	if !active {
		return nil, ErrUserSupportForbidden
	}
	app, err := readOnsiteApplication(ctx, s.db, "user_id=$1", userID)
	if err != nil {
		return nil, err
	}
	return &OnsiteSupportStatus{Enabled: cfg.Enabled, Amount: cfg.Amount, AIEnabled: cfg.aiEnabled(), Application: app.public()}, nil
}
func onsiteTrialQQIdentity(email string) bool {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(email)), "@")
	if len(parts) != 2 || parts[1] != "qq.com" || parts[0] == "" {
		return false
	}
	for _, c := range parts[0] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
func (s *OnsiteSupportService) invalidate(ctx context.Context, userID int64) {
	cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if s.authCache != nil {
		s.authCache.InvalidateAuthCacheByUserID(cacheCtx, userID)
	}
	if s.billingCache != nil {
		_ = s.billingCache.InvalidateUserBalance(cacheCtx, userID)
	}
}
func (s *OnsiteSupportService) Claim(ctx context.Context, userID int64, browser CheckinBrowser) (*OnsiteSupportStatus, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := claimSupportTrial(ctx, tx, userID, userID, browser)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if result.Application.Status == "granted" {
		s.invalidate(ctx, userID)
	}
	return result, nil
}

func claimSupportTrial(ctx context.Context, tx TrialSQLExecutor, userID, actorID int64, browser CheckinBrowser) (*OnsiteSupportStatus, error) {
	var err error
	grantedNow := false
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared($1)`, onsiteSupportConfigLock); err != nil {
		return nil, err
	}
	cfg, err := readOnsiteConfig(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Trial rules have fixed rolling windows and independent per-rule actions.
	riskCfg := defaultAccountRiskConfig()
	now := time.Now()
	evidence, err := lockOnsiteTrialRisk(ctx, tx, userID, browser, riskCfg, now)
	if err != nil {
		return nil, err
	}
	var email string
	err = trialQueryRow(ctx, tx, `SELECT email FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`, []any{userID}, &email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserSupportForbidden
	}
	if err != nil {
		return nil, err
	}
	now = time.Now()
	app, err := readOnsiteApplication(ctx, tx, "user_id=$1", userID)
	if err != nil {
		return nil, err
	}
	if app == nil {
		var already bool
		if err = trialQueryRow(ctx, tx, `SELECT EXISTS(SELECT 1 FROM support_trial_grants WHERE user_id=$1)
            OR EXISTS(SELECT 1 FROM redeem_codes WHERE used_by=$1 AND type='admin_balance' AND status='used' AND value=15)`, []any{userID}, &already); err != nil {
			return nil, err
		}
		if already {
			if _, _, err = GrantSupportTrial(ctx, tx, userID, actorID, cfg.Amount); err != nil {
				return nil, err
			}
		} else {
			if !cfg.Enabled {
				return nil, ErrOnsiteSupportDisabled
			}
			reasons, peers, snapshot, riskErr := assessOnsiteTrialRisk(ctx, tx, userID, browser, riskCfg, now, evidence)
			if riskErr != nil {
				return nil, riskErr
			}
			if !onsiteTrialQQIdentity(email) {
				reasons = append(reasons, "numeric_qq_required")
				snapshot.Rules = append(snapshot.Rules, RiskEvidenceRule{Code: "numeric_qq_required", Items: []RiskEvidenceItem{{Kind: "email", Value: email}}})
			}
			reasonsJSON, _ := json.Marshal(reasons)
			peersJSON, _ := json.Marshal(peers)
			evidenceJSON, err := json.Marshal(snapshot)
			if err != nil {
				return nil, err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO onsite_trial_applications(user_id,email,status,amount,risk_reasons,related_accounts,browser_hash,user_ip,risk_evidence)
                VALUES($1,$2,'pending',$3,$4,$5,$6,$7,$8)`, userID, email, cfg.Amount, string(reasonsJSON), string(peersJSON), browser.Hash, checkinPublicIP(browser.IP), string(evidenceJSON))
			if err != nil {
				return nil, err
			}
			if len(reasons) == 0 {
				if _, _, err = grantSupportTrial(ctx, tx, userID, actorID, cfg.Amount, true); err != nil {
					return nil, err
				}
				grantedNow = true
			} else {
				rules, err := readTrialRules(ctx, tx)
				if err != nil {
					return nil, err
				}
				if action := rules.decision(reasons); action != "manual" {
					if err := decideTrial(ctx, tx, userID, 0, cfg.Amount, action, "", true); err != nil {
						return nil, err
					}
					grantedNow = action == "approve"
				}
			}
		}
		app, err = readOnsiteApplication(ctx, tx, "user_id=$1", userID)
		if err != nil {
			return nil, err
		}
	}
	return &OnsiteSupportStatus{GrantedNow: grantedNow, Enabled: cfg.Enabled, Amount: cfg.Amount, AIEnabled: cfg.aiEnabled(), Application: app.public()}, nil
}
func (s *OnsiteSupportService) Detail(ctx context.Context, actor, id int64) (*OnsiteTrialApplication, error) {
	if err := s.requireAccess(ctx, s.db, actor, false); err != nil {
		return nil, err
	}
	app, err := readOnsiteApplication(ctx, s.db, "id=$1", id)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, ErrUserSupportUserNotFound
	}
	return app, nil
}
func (s *OnsiteSupportService) Review(ctx context.Context, actor, id int64, decision, reason string) (*OnsiteTrialApplication, error) {
	reason = strings.TrimSpace(reason)
	if (decision != "approve" && decision != "reject") || utf8.RuneCountInString(reason) > 500 {
		return nil, ErrOnsiteSupportInvalidRequest
	}
	if err := s.requireAccess(ctx, s.db, actor, false); err != nil {
		return nil, err
	}
	initial, err := readOnsiteApplication(ctx, s.db, "id=$1", id)
	if err != nil {
		return nil, err
	}
	if initial == nil {
		return nil, ErrUserSupportUserNotFound
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var uid int64
	if err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`, initial.UserID).Scan(&uid); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserSupportUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if err = s.requireAccess(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	app, err := readOnsiteApplication(ctx, tx, "id=$1 FOR UPDATE", id)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, ErrUserSupportUserNotFound
	}
	target := "rejected"
	if decision == "approve" {
		target = "granted"
	}
	if app.Status != "pending" {
		if app.Status != target {
			return nil, ErrOnsiteSupportConflict
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		if target == "granted" {
			s.invalidate(ctx, uid)
		}
		return app, nil
	}
	if err = decideTrial(ctx, tx, uid, actor, app.Amount, decision, reason, false); err != nil {
		return nil, err
	}
	app, err = readOnsiteApplication(ctx, tx, "id=$1", id)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if target == "granted" {
		s.invalidate(ctx, uid)
	}
	return app, nil
}
func (s *OnsiteSupportService) List(ctx context.Context, actor int64, f OnsiteTrialFilter) (*OnsiteTrialList, error) {
	if err := s.requireAccess(ctx, s.db, actor, false); err != nil {
		return nil, err
	}
	if f.Status == "" {
		f.Status = "all"
	}
	if f.Status != "all" && f.Status != "pending" && f.Status != "granted" && f.Status != "rejected" {
		return nil, ErrOnsiteSupportInvalidRequest
	}
	if len(f.Q) > 254 {
		return nil, ErrOnsiteSupportInvalidRequest
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	if f.Page > 100000 {
		return nil, ErrOnsiteSupportInvalidRequest
	}
	var from, to *time.Time
	for _, bound := range []struct {
		raw  string
		dest **time.Time
	}{{f.From, &from}, {f.To, &to}} {
		if bound.raw != "" {
			parsed, e := time.ParseInLocation("2006-01-02", bound.raw, time.FixedZone("CST", 8*3600))
			if e != nil {
				return nil, ErrOnsiteSupportInvalidRequest
			}
			*bound.dest = &parsed
		}
	}
	if to != nil {
		end := to.AddDate(0, 0, 1)
		to = &end
	}
	if from != nil && to != nil && !from.Before(*to) {
		return nil, ErrOnsiteSupportInvalidRequest
	}
	q := strings.ToLower(strings.TrimSpace(f.Q))
	q = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(q)
	source, date := "onsite_trial_applications", "created_at"
	if f.Receipts {
		f.Status = "granted"
		source = `(SELECT a.id,g.user_id,a.email,'granted'::text AS status,g.amount::integer AS amount,
			a.created_at,a.updated_at,a.reviewed_at,a.reviewed_by,a.review_reason,g.granted_at,g.legacy,'[]'::jsonb AS risk_reasons
			FROM support_trial_grants g JOIN onsite_trial_applications a ON a.user_id=g.user_id) receipts`
		date = "granted_at"
	}
	args := []any{f.Status, q, from, to}
	where := ` WHERE ($1='all' OR status=$1) AND ($2='' OR LOWER(email) LIKE '%'||$2||'%' ESCAPE '\' OR user_id::text=$2)
        AND ($3::timestamptz IS NULL OR ` + date + `>=$3) AND ($4::timestamptz IS NULL OR ` + date + `<$4)`
	result := &OnsiteTrialList{Items: []*OnsiteTrialApplication{}, Page: f.Page, PageSize: f.PageSize}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+source+where, args...).Scan(&result.Total); err != nil {
		return nil, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM onsite_trial_applications WHERE status='pending'`).Scan(&result.PendingCount); err != nil {
		return nil, err
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := s.db.QueryContext(ctx, `SELECT id,user_id,email,status,amount,created_at,updated_at,reviewed_at,reviewed_by,review_reason,granted_at,legacy,risk_reasons FROM `+source+where+` ORDER BY `+date+` DESC,id DESC LIMIT $5 OFFSET $6`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		app := &OnsiteTrialApplication{}
		var reasons []byte
		if e := rows.Scan(&app.ID, &app.UserID, &app.Email, &app.Status, &app.Amount, &app.CreatedAt, &app.UpdatedAt, &app.ReviewedAt, &app.ReviewedBy, &app.ReviewReason, &app.GrantedAt, &app.Legacy, &reasons); e != nil {
			return nil, e
		}
		if e := json.Unmarshal(reasons, &app.RiskReasons); e != nil {
			return nil, e
		}
		result.Items = append(result.Items, app)
	}
	return result, rows.Err()
}

// Kept here for request parsing shared by the narrowly scoped support handlers.
func ParseOnsiteTrialID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrOnsiteSupportInvalidRequest
	}
	return id, nil
}
