package service

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/lib/pq"
)

//go:embed queries/checkin_association_signals.sql
var checkinAssociationSignalsSQL string

type checkinAssociationSignals map[string]map[string]bool

// Both Ent transaction clients and database/sql transactions expose these methods.
type checkinAssociationQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type checkinAssociationTx interface {
	checkinAssociationQuerier
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (s checkinAssociationSignals) add(kind, value string) {
	if kind == "ip" {
		value = checkinPublicIP(value)
	}
	if value == "" {
		return
	}
	if s[kind] == nil {
		s[kind] = make(map[string]bool)
	}
	s[kind][value] = true
}

func meetsCheckinAssociationThreshold(reasons []string, threshold int, requireBrowser bool) bool {
	classes := map[string]bool{}
	for _, r := range reasons {
		switch r {
		case "registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip", "ip":
			classes["ip"] = true
		case "browser", "invitation":
			classes[r] = true
		}
	}
	return len(classes) >= threshold && (!requireBrowser || classes["browser"])
}

func loadCheckinAssociationSignals(ctx context.Context, client checkinAssociationQuerier, userID int64, browser CheckinBrowser, now time.Time) (checkinAssociationSignals, error) {
	rows, err := client.QueryContext(ctx, `WITH eligible AS (SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL),`+checkinAssociationSignalsSQL+` SELECT DISTINCT kind,value FROM signals WHERE value<>''`, userID, now.AddDate(0, 0, -90), now.AddDate(0, 0, -30).Truncate(time.Hour))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	signals := make(checkinAssociationSignals)
	for rows.Next() {
		var kind, value string
		if err := rows.Scan(&kind, &value); err != nil {
			return nil, err
		}
		signals.add(kind, value)
	}
	signals.add("browser", browser.Hash)
	signals.add("ip", browser.IP)
	return signals, rows.Err()
}

// Shared evidence locks precede user locks. Sorting makes overlapping multi-signal
// claims serialize without locking every check-in globally.
func checkinAssociationLockKinds(cfg AccountRiskConfig) map[string]bool {
	// Every matching pair shares one of these keys. IP locks are only needed
	// when the administrator explicitly allows one IP class alone to hold.
	kinds := map[string]bool{"browser": true}
	if !cfg.AssociationRequireBrowser && cfg.AssociationThreshold < 3 {
		kinds["invitation"] = true
		if cfg.AssociationThreshold == 1 {
			kinds["ip"] = true
		}
	}
	return kinds
}

func lockCheckinAssociation(ctx context.Context, client checkinAssociationTx, userID int64, date string, browser CheckinBrowser, cfg AccountRiskConfig, now time.Time) (checkinAssociationSignals, error) {
	signals, err := loadCheckinAssociationSignals(ctx, client, userID, browser, now)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0)
	lockKinds := checkinAssociationLockKinds(cfg)
	if lockKinds["invitation"] {
		// A parent and child share the parent's key; avoid one lock per invitee.
		keys = append(keys, fmt.Sprintf("checkin-association:%s:invitation:%d", date, userID))
		rows, err := client.QueryContext(ctx, `SELECT inviter_id FROM user_affiliates WHERE user_id=$1 AND inviter_id IS NOT NULL AND inviter_id<>user_id`, userID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var inviter int64
			if err := rows.Scan(&inviter); err != nil {
				_ = rows.Close()
				return nil, err
			}
			keys = append(keys, fmt.Sprintf("checkin-association:%s:invitation:%d", date, inviter))
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
	}
	for kind, values := range signals {
		if !lockKinds[kind] || kind == "invitation" {
			continue
		}
		for value := range values {
			keys = append(keys, "checkin-association:"+date+":"+kind+":"+value)
		}
	}
	sort.Strings(keys)
	if len(keys) > 0 {
		if _, err := client.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(value,0)) FROM (SELECT unnest($1::text[]) AS value ORDER BY value) ordered`, pq.Array(keys)); err != nil {
			return nil, err
		}
	}
	return signals, nil
}

func claimCheckinAssociation(ctx context.Context, client *dbent.Client, browser CheckinBrowser, date string, userID int64, cfg AccountRiskConfig, now time.Time, lockedSignals ...checkinAssociationSignals) (bool, error) {
	enforce := cfg.CheckinMode == "enforce" || cfg.CheckinMode == "strict"
	rows, err := client.QueryContext(ctx, `SELECT EXISTS(SELECT 1 FROM checkin_browser_whitelist WHERE user_id=$1),
 EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='approved'),
 EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='pending' AND (trigger_reason IN ('browser','confirmed_identity') OR trigger_reason LIKE 'association_%')),
 EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND checkin_date=$2 AND status='rejected' AND (trigger_reason IN ('browser','confirmed_identity') OR trigger_reason LIKE 'association_%'))`, userID, date)
	if err != nil {
		return false, err
	}
	var white, approved, pending, rejected bool
	if err := scanRiskRow(rows, &white, &approved, &pending, &rejected); err != nil {
		return false, err
	}
	if white || approved {
		return false, nil
	}
	if enforce && rejected {
		return false, checkinReviewError(ctx, client, userID, date, true)
	}
	if enforce && pending {
		return true, nil
	}
	var signals checkinAssociationSignals
	if len(lockedSignals) > 0 && lockedSignals[0] != nil {
		// Evaluate precisely the request-time evidence protected by our locks.
		signals = lockedSignals[0]
	} else {
		signals, err = loadCheckinAssociationSignals(ctx, client, userID, browser, now)
		if err != nil {
			return false, err
		}
	}
	args := []any{userID, now.AddDate(0, 0, -90), now.AddDate(0, 0, -30).Truncate(time.Hour), date}
	conditions := []string{`(kind='invitation' AND value=CAST($1 AS TEXT))`}
	for _, kind := range []string{"browser", "ip"} {
		values := make([]string, 0, len(signals[kind]))
		for value := range signals[kind] {
			values = append(values, value)
		}
		sort.Strings(values)
		if len(values) == 0 {
			continue
		}
		placeholders := make([]string, 0, len(values))
		for _, value := range values {
			args = append(args, value)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		}
		valueExpr := "value"
		if kind == "ip" && client.Driver().Dialect() == "postgres" {
			valueExpr = "host(account_risk_public_ip(value))"
		}
		conditions = append(conditions, `(kind='`+kind+`' AND `+valueExpr+` IN (`+strings.Join(placeholders, ",")+`))`)
	}
	// Only today's awarded peers are queried, never the all-user association graph.
	query := `WITH eligible AS (SELECT DISTINCT u.id FROM users u JOIN user_checkins c ON c.user_id=u.id WHERE u.id<>$1 AND u.deleted_at IS NULL AND c.checkin_date=$4),` + checkinAssociationSignalsSQL + ` SELECT DISTINCT user_id,kind FROM signals WHERE ` + strings.Join(conditions, " OR ") + ` ORDER BY user_id,kind`
	rows, err = client.QueryContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	peers := map[int64][]string{}
	ids := []int64{}
	for rows.Next() {
		var id int64
		var kind string
		if err := rows.Scan(&id, &kind); err != nil {
			_ = rows.Close()
			return false, err
		}
		if _, ok := peers[id]; !ok {
			ids = append(ids, id)
		}
		peers[id] = append(peers[id], kind)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		reasons := peers[id]
		if !meetsCheckinAssociationThreshold(reasons, cfg.AssociationThreshold, cfg.AssociationRequireBrowser) {
			continue
		}
		status := "observed"
		if enforce {
			status = "pending"
		}
		ordered := make([]string, 0, len(reasons))
		for _, kind := range []string{"browser", "ip", "invitation"} {
			for _, reason := range reasons {
				if reason == kind {
					ordered = append(ordered, kind)
				}
			}
		}
		return enforce, saveCheckinRiskReview(ctx, client, userID, browser.Hash, date, status, "association_"+strings.Join(ordered, "_"), id)
	}
	return false, nil
}
