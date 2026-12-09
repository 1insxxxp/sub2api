package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
)

const trialRulesKey = "onsite_trial_review_rules"

var trialReviewCauses = []string{
	"browser_missing", "numeric_qq_required", "checkin_review", "confirmed_identity", "browser",
	"registration_ip_24h", "registration_burst", "usage_ip_association",
	"association_browser", "association_ip", "association_invitation", "association_browser_ip",
	"association_browser_invitation", "association_ip_invitation", "association_browser_ip_invitation",
}

type TrialReviewRules map[string]string

func mandatoryTrialReview(code string) bool {
	return code == "browser" || code == "registration_ip_24h" || code == "registration_burst" || code == "usage_ip_association"
}

func (rules TrialReviewRules) validate() error {
	if rules == nil {
		return ErrOnsiteSupportInvalidRequest
	}
	for code, action := range rules {
		if mandatoryTrialReview(code) && action != "manual" {
			return ErrOnsiteSupportInvalidRequest
		}
		if !slices.Contains(trialReviewCauses, code) || (action != "manual" && action != "approve" && action != "reject") {
			return ErrOnsiteSupportInvalidRequest
		}
	}
	return nil
}

func (rules TrialReviewRules) decision(reasons []string) string {
	for _, reason := range reasons {
		if mandatoryTrialReview(reason) {
			return "manual"
		}
	}
	allApproved := len(reasons) > 0
	for _, reason := range reasons {
		switch rules[reason] {
		case "reject":
			return "reject"
		case "approve":
		default:
			allApproved = false
		}
	}
	if allApproved {
		return "approve"
	}
	return "manual"
}

type OnsiteTrialPolicy struct {
	Causes []string         `json:"causes"`
	Rules  TrialReviewRules `json:"rules"`
}

func readTrialRules(ctx context.Context, q TrialSQLExecutor) (TrialReviewRules, error) {
	rules := TrialReviewRules{}
	var data []byte
	err := trialQueryRow(ctx, q, "SELECT value FROM settings WHERE key=$1", []any{trialRulesKey}, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return rules, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &rules); err != nil {
		return nil, err
	}
	// Existing policies remain readable when an abuse rule becomes mandatory.
	for code := range rules {
		if mandatoryTrialReview(code) {
			rules[code] = "manual"
		}
	}
	return rules, rules.validate()
}

func (s *OnsiteSupportService) TrialPolicy(ctx context.Context, actor int64) (*OnsiteTrialPolicy, error) {
	if err := s.requireAccess(ctx, s.db, actor, true); err != nil {
		return nil, err
	}
	rules, err := readTrialRules(ctx, s.db)
	return &OnsiteTrialPolicy{trialReviewCauses, rules}, err
}

func (s *OnsiteSupportService) SaveTrialPolicy(ctx context.Context, actor int64, rules TrialReviewRules) (*OnsiteTrialPolicy, error) {
	if err := rules.validate(); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = s.requireAccess(ctx, tx, actor, true); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", onsiteSupportConfigLock); err != nil {
		return nil, err
	}
	data, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,NOW())
	ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, trialRulesKey, string(data)); err != nil {
		return nil, err
	}
	return &OnsiteTrialPolicy{trialReviewCauses, rules}, tx.Commit()
}

type TrialBatchSummary struct {
	Approve int    `json:"approve"`
	Reject  int    `json:"reject"`
	Manual  int    `json:"manual"`
	Amount  int    `json:"amount"`
	Token   string `json:"token"`
}

type trialBatchItem struct {
	ID, UserID int64
	Amount     int
	Action     string
	Reasons    []string
}

func (s *OnsiteSupportService) TrialBatch(ctx context.Context, actor int64, token string, apply bool) (*TrialBatchSummary, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = s.requireAccess(ctx, tx, actor, true); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock_shared($1)", onsiteSupportConfigLock); err != nil {
		return nil, err
	}
	rules, err := readTrialRules(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Keep the wallet lock order stable when two administrators apply the same preview.
	rows, err := tx.QueryContext(ctx, `SELECT a.id,a.user_id,a.amount,a.risk_reasons,
	COALESCE(u.status='active' AND u.deleted_at IS NULL,FALSE) FROM onsite_trial_applications a
	LEFT JOIN users u ON u.id=a.user_id WHERE a.status='pending' ORDER BY a.user_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	summary := &TrialBatchSummary{}
	items := []trialBatchItem{}
	for rows.Next() {
		var item trialBatchItem
		var data []byte
		var active bool
		if err = rows.Scan(&item.ID, &item.UserID, &item.Amount, &data, &active); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, &item.Reasons); err != nil {
			return nil, err
		}
		item.Action = rules.decision(item.Reasons)
		if !active {
			item.Action = "manual"
		}
		switch item.Action {
		case "approve":
			summary.Approve++
			summary.Amount += item.Amount
		case "reject":
			summary.Reject++
		default:
			summary.Manual++
			continue
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal([]any{actor, rules, items, summary.Manual})
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(payload)
	summary.Token = hex.EncodeToString(digest[:])
	if !apply {
		return summary, nil
	}
	if token != summary.Token || len(items) == 0 {
		return nil, ErrTrialPreviewChanged
	}
	for _, item := range items {
		var userID int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`, item.UserID).Scan(&userID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTrialPreviewChanged
		}
		if err != nil {
			return nil, err
		}
		app, err := readOnsiteApplication(ctx, tx, "id=$1 FOR UPDATE", item.ID)
		if err != nil {
			return nil, err
		}
		if app == nil || app.Status != "pending" || app.Amount != item.Amount || app.UserID != item.UserID || !slices.Equal(app.RiskReasons, item.Reasons) {
			return nil, ErrTrialPreviewChanged
		}
		if err = decideTrial(ctx, tx, app.UserID, actor, app.Amount, item.Action, "", true); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.Action == "approve" {
			s.invalidate(ctx, item.UserID)
		}
	}
	return summary, nil
}

var ErrTrialPreviewChanged = errors.New("trial review preview changed")

// The caller holds the wallet and application locks. actor is zero for a decision at claim time.
func decideTrial(ctx context.Context, tx TrialSQLExecutor, userID, actor int64, amount int, decision, reason string, automatic bool) error {
	status := "rejected"
	if decision == "approve" {
		status = "granted"
		operator := actor
		if operator == 0 {
			operator = userID
		}
		if _, _, err := grantSupportTrial(ctx, tx, userID, operator, amount, true); err != nil {
			return err
		}
		if reason == "" {
			reason = "试吃申请已通过，额度已发放。"
		}
	} else if reason == "" {
		reason = "试吃申请未通过审核。"
	}
	if automatic {
		reason = "系统自动审核：" + reason
	}
	_, err := tx.ExecContext(ctx, `UPDATE onsite_trial_applications SET status=$2,reviewed_by=NULLIF($3::bigint,0),reviewed_at=NOW(),review_reason=$4,updated_at=NOW() WHERE user_id=$1`, userID, status, actor, reason)
	return err
}
