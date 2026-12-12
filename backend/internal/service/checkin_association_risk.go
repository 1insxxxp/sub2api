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

var checkinIPSignalKinds = []string{"registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip"}

func isCheckinIPSignalKind(kind string) bool {
	switch kind {
	case "registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip", "ip":
		return true
	default:
		return false
	}
}

// Both Ent transaction clients and database/sql transactions expose these methods.
type checkinAssociationQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type checkinAssociationTx interface {
	checkinAssociationQuerier
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (s checkinAssociationSignals) add(kind, value string) {
	if isCheckinIPSignalKind(kind) {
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

func (s checkinAssociationSignals) indicatorCount() int {
	count := 0
	for kind, values := range s {
		if isCheckinIPSignalKind(kind) && len(values) > 0 {
			count++
		}
	}
	count += boolInt(len(s["browser"]) > 0)
	if len(s["invitation"]) > 0 {
		count++
	}
	return count
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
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
	signals.add("checkin_ip", browser.IP)
	return signals, rows.Err()
}

// Shared evidence locks precede user locks. Sorting makes overlapping multi-signal
// claims serialize without locking every check-in globally.
func checkinAssociationLockKinds(_ AccountRiskConfig) map[string]bool {
	return map[string]bool{"browser": true, "ip": true, "invitation": true}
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
		lockKind := kind
		if isCheckinIPSignalKind(kind) {
			lockKind = "ip"
		}
		if !lockKinds[lockKind] || kind == "invitation" {
			continue
		}
		for value := range values {
			keys = append(keys, "checkin-association:"+date+":"+lockKind+":"+value)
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
	ipValueExpr := "value"
	if client.Driver().Dialect() == "postgres" {
		ipValueExpr = "host(account_risk_public_ip(value))"
	}
	conditions := []string{`(kind='invitation' AND value=CAST($1 AS TEXT))`, `(kind='invitation' AND EXISTS(SELECT 1 FROM user_affiliates mine JOIN user_affiliates peer ON peer.inviter_id=mine.inviter_id WHERE mine.user_id=$1 AND peer.user_id=signals.user_id AND mine.inviter_id IS NOT NULL AND mine.inviter_id<>mine.user_id AND peer.inviter_id<>peer.user_id))`}
	for _, kind := range []string{"browser"} {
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
		conditions = append(conditions, `(kind='`+kind+`' AND value IN (`+strings.Join(placeholders, ",")+`))`)
	}
	ipValues := make(map[string]bool)
	for _, kind := range checkinIPSignalKinds {
		for value := range signals[kind] {
			ipValues[value] = true
		}
	}
	if len(ipValues) > 0 {
		values := make([]string, 0, len(ipValues))
		for value := range ipValues {
			values = append(values, value)
		}
		sort.Strings(values)
		placeholders := make([]string, 0, len(values))
		for _, value := range values {
			args = append(args, value)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		}
		ipKinds := "'registration_ip','login_ip','payment_ip','usage_ip','checkin_ip','ip'"
		conditions = append(conditions, `(kind IN (`+ipKinds+`) AND `+ipValueExpr+` IN (`+strings.Join(placeholders, ",")+`))`)
	}
	// Only today's awarded peers are queried, never the all-user association graph.
	query := `WITH eligible AS (SELECT DISTINCT u.id FROM users u JOIN user_checkins c ON c.user_id=u.id WHERE u.id<>$1 AND u.deleted_at IS NULL AND c.checkin_date=$4),` + checkinAssociationSignalsSQL + ` SELECT DISTINCT user_id,kind,CASE WHEN kind IN ('registration_ip','login_ip','payment_ip','usage_ip','checkin_ip','ip') THEN ` + ipValueExpr + ` ELSE value END FROM signals WHERE ` + strings.Join(conditions, " OR ") + ` ORDER BY user_id,kind`
	rows, err = client.QueryContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	peers := map[int64]checkinAssociationSignals{}
	ids := []int64{}
	for rows.Next() {
		var id int64
		var kind, value string
		if err := rows.Scan(&id, &kind, &value); err != nil {
			_ = rows.Close()
			return false, err
		}
		if _, ok := peers[id]; !ok {
			ids = append(ids, id)
			peers[id] = make(checkinAssociationSignals)
		}
		peers[id].add(kind, value)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return false, err
	}
	qualified := make([]int64, 0)
	for _, id := range ids {
		if peers[id].indicatorCount() >= cfg.AssociationThreshold {
			qualified = append(qualified, id)
		}
	}
	if len(qualified) == 0 {
		return false, nil
	}
	details, err := loadRiskEvidencePeerDetails(ctx, client, userID, qualified)
	if err != nil {
		return false, err
	}
	snapshot := newRiskReviewEvidence(now)
	for _, id := range qualified {
		evidence := peers[id]
		ordered := make([]string, 0, len(evidence))
		for _, kind := range []string{"browser", "ip", "invitation"} {
			if len(evidence[kind]) > 0 {
				ordered = append(ordered, kind)
			}
		}
		items := riskAssociationItems(evidence)
		if len(evidence["invitation"]) > 0 {
			items = append(items, details[id].invitationItems(userID)...)
		}
		snapshot.Rules = append(snapshot.Rules, RiskEvidenceRule{
			Code: "association_" + strings.Join(ordered, "_"), RelatedUserID: id, RelatedEmail: details[id].Email,
			RelatedStatus: "checkin_awarded", RelatedDate: date,
			IndicatorCount: evidence.indicatorCount(), Threshold: cfg.AssociationThreshold, Items: items,
		})
	}
	if cfg.CheckinMode == "strict" {
		rules, err := loadStrictCheckinEvidence(ctx, client, userID, date)
		if err != nil {
			return false, err
		}
		snapshot.Rules = append(snapshot.Rules, rules...)
	}
	status := "observed"
	if enforce {
		status = "pending"
	}
	return enforce, saveCheckinRiskReview(ctx, client, userID, browser.Hash, date, status, snapshot.Rules[0].Code, qualified[0], snapshot)
}
