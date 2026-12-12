package service

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

type OnsiteTrialRiskPeer struct {
	UserID      int64      `json:"user_id"`
	Email       string     `json:"email"`
	Reasons     []string   `json:"reasons"`
	TrialStatus string     `json:"trial_status"`
	GrantedAt   *time.Time `json:"granted_at"`
}

type onsiteTrialRiskEvidence struct {
	userID               int64
	browserHash          string
	cookiePresent        bool
	requestIP            string
	identityGroup        int64
	signals              checkinAssociationSignals
	associationThreshold int
	requireBrowser       bool
}

// lockOnsiteTrialRisk must run before the caller locks the user's wallet. Keep
// the same transaction open through assessment and application/grant persistence.
// READ COMMITTED makes peers committed while waiting for these locks visible.
func lockOnsiteTrialRisk(ctx context.Context, tx TrialSQLExecutor, userID int64, browser CheckinBrowser, cfg AccountRiskConfig, now time.Time) (onsiteTrialRiskEvidence, error) {
	var evidence onsiteTrialRiskEvidence
	if tx == nil || userID <= 0 || cfg.AssociationThreshold < 1 || cfg.AssociationThreshold > 100 {
		return evidence, errors.New("invalid onsite trial risk lock request")
	}
	// Share the exact keys and order used by confirmed check-in identity groups,
	// including the shared guard against concurrent membership changes.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended('checkin-identity-config',0))`); err != nil {
		return evidence, err
	}
	// Trial claims are low volume. A transaction-wide guard also covers legacy
	// accounts whose registration evidence has aged out of check-in windows.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('onsite-trial-eligibility',0))`); err != nil {
		return evidence, err
	}
	if err := trialQueryRow(ctx, tx, `SELECT COALESCE((SELECT group_id FROM checkin_identity_members WHERE user_id=$1),0)`, []any{userID}, &evidence.identityGroup); err != nil {
		return onsiteTrialRiskEvidence{}, err
	}
	if evidence.identityGroup != 0 {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('checkin-identity-group:' || $1::text,0))`, evidence.identityGroup); err != nil {
			return onsiteTrialRiskEvidence{}, err
		}
	}
	// Browser keys are always locked, even when the association threshold needs
	// all three classes, because the current browser also has an independent rule.
	signals, err := lockCheckinAssociation(ctx, tx, userID, "onsite-trial-lifetime", browser, cfg, now)
	if err != nil {
		return onsiteTrialRiskEvidence{}, err
	}
	evidence.userID = userID
	evidence.browserHash = browser.Hash
	evidence.cookiePresent = browser.CookiePresent
	evidence.requestIP = checkinPublicIP(browser.IP)
	evidence.signals = signals
	evidence.associationThreshold = cfg.AssociationThreshold
	evidence.requireBrowser = cfg.AssociationRequireBrowser
	return evidence, nil
}

// Trial eligibility is lifetime-scoped. Restrict the shared association SQL to
// actual trial recipients and pending applicants, retaining the check-in policy's
// 90-day account evidence and 30-day indexed usage evidence windows. Application
// snapshots persist the request evidence that may precede any login/check-in event.
var onsiteTrialRiskPeersSQL = `WITH trial_records AS (
 SELECT user_id,status,granted_at,COALESCE(granted_at,created_at) activity_at FROM onsite_trial_applications WHERE status IN ('pending','granted')
 UNION ALL SELECT user_id,'granted',granted_at,granted_at FROM support_trial_grants
 UNION ALL SELECT used_by,'granted',COALESCE(used_at,created_at),COALESCE(used_at,created_at) FROM redeem_codes
 WHERE type='admin_balance' AND status='used' AND value=15 AND used_by IS NOT NULL
), trial_peers AS (
 SELECT user_id,CASE WHEN bool_or(status='granted') THEN 'granted' ELSE 'pending' END trial_status,
 MIN(granted_at) FILTER (WHERE status='granted') granted_at,MAX(activity_at) activity_at
 FROM trial_records WHERE user_id<>$1 GROUP BY user_id
), eligible AS (
 SELECT u.id FROM users u JOIN trial_peers p ON p.user_id=u.id WHERE u.deleted_at IS NULL
), ` + checkinAssociationSignalsSQL + `, trial_signals AS (
 SELECT user_id,kind,value FROM signals
 UNION ALL SELECT a.user_id,'browser',a.browser_hash FROM onsite_trial_applications a
 JOIN eligible e ON e.id=a.user_id WHERE a.browser_hash<>''
 UNION ALL SELECT a.user_id,'checkin_ip',a.user_ip FROM onsite_trial_applications a
 JOIN eligible e ON e.id=a.user_id WHERE a.user_ip<>''
), matches AS (
 SELECT user_id,CASE WHEN kind IN ('registration_ip','login_ip','payment_ip','usage_ip','checkin_ip','ip') THEN kind || ':' || host(account_risk_public_ip(value)) WHEN kind='browser' THEN 'browser:' || value ELSE kind END kind FROM trial_signals WHERE
 (kind='invitation' AND (value=CAST($1 AS TEXT) OR EXISTS(SELECT 1 FROM user_affiliates mine JOIN user_affiliates peer ON peer.inviter_id=mine.inviter_id WHERE mine.user_id=$1 AND peer.user_id=trial_signals.user_id AND mine.inviter_id IS NOT NULL AND mine.inviter_id<>mine.user_id AND peer.inviter_id<>peer.user_id)))
 OR (kind='browser' AND value=ANY($7::text[]))
 OR (kind IN ('registration_ip','login_ip','payment_ip','usage_ip','checkin_ip','ip') AND host(account_risk_public_ip(value))=ANY($8::text[]))
 UNION ALL SELECT user_id,'browser_reuse' FROM trial_signals WHERE kind='browser' AND value=$4 AND $4<>''
 UNION ALL SELECT c.user_id,'browser_reuse' FROM checkin_browser_claims c
 JOIN eligible e ON e.id=c.user_id
 WHERE c.browser_hash=$4 AND $4<>'' AND c.checkin_date=$5 AND c.user_id<>$1
 UNION ALL SELECT m.user_id,'confirmed_identity' FROM checkin_identity_members m
 JOIN eligible e ON e.id=m.user_id WHERE m.group_id=$6 AND $6<>0
 UNION ALL SELECT peer.id,'registration_ip_24h' FROM users mine
 JOIN users peer ON peer.deleted_at IS NULL AND account_risk_public_ip(peer.registration_ip)=account_risk_public_ip(mine.registration_ip)
 JOIN trial_peers p ON p.user_id=peer.id
 WHERE mine.id=$1 AND p.activity_at>$9::timestamptz-INTERVAL '24 hours' AND p.activity_at<=$9
 UNION ALL SELECT peer.id,'registration_burst' FROM users mine
 JOIN users peer ON peer.deleted_at IS NULL AND account_risk_public_ip(peer.registration_ip)=account_risk_public_ip(mine.registration_ip)
 WHERE mine.id=$1 AND mine.created_at>$9::timestamptz-INTERVAL '30 minutes'
 AND peer.created_at>$9::timestamptz-INTERVAL '30 minutes' AND peer.created_at<=$9
 AND (SELECT count(*) FROM users batch WHERE batch.deleted_at IS NULL
 AND account_risk_public_ip(batch.registration_ip)=account_risk_public_ip(mine.registration_ip)
 AND batch.created_at>$9::timestamptz-INTERVAL '30 minutes' AND batch.created_at<=$9)>=3
 UNION ALL SELECT peer.id,CASE WHEN
 (abs(EXTRACT(EPOCH FROM (mine.created_at-peer.created_at)))<=1800
 OR EXISTS(SELECT 1 FROM user_affiliates a WHERE (a.user_id=mine.id AND a.inviter_id=peer.id) OR (a.user_id=peer.id AND a.inviter_id=mine.id))
 OR EXISTS(SELECT 1 FROM user_affiliates a JOIN user_affiliates b ON a.inviter_id=b.inviter_id
 WHERE a.user_id=mine.id AND b.user_id=peer.id AND a.inviter_id<>a.user_id AND b.inviter_id<>b.user_id))
 THEN 'usage_ip_association' ELSE 'usage_ip_shared' END FROM users mine
 JOIN users peer ON peer.id<>mine.id
 WHERE mine.id=$1 AND EXISTS(SELECT 1 FROM account_risk_usage_ips a JOIN account_risk_usage_ips b
 ON account_risk_public_ip(a.ip_address)=account_risk_public_ip(b.ip_address)
 WHERE a.user_id=mine.id AND b.user_id=peer.id
 AND a.bucket>=date_trunc('hour',$9::timestamptz-INTERVAL '7 days') AND b.bucket>=date_trunc('hour',$9::timestamptz-INTERVAL '7 days')
 AND a.last_seen_at>$9::timestamptz-INTERVAL '7 days' AND b.last_seen_at>$9::timestamptz-INTERVAL '7 days')
)
SELECT u.id,COALESCE(u.email,''),COALESCE(p.trial_status,''),p.granted_at,
 array_agg(DISTINCT m.kind ORDER BY m.kind)
FROM matches m JOIN users u ON u.id=m.user_id AND u.deleted_at IS NULL
LEFT JOIN trial_peers p ON p.user_id=u.id
WHERE u.id<>$1 AND NOT EXISTS(SELECT 1 FROM trial_independent_pairs x
 WHERE x.user_id=LEAST($1,u.id) AND x.peer_id=GREATEST($1,u.id))
GROUP BY u.id,u.email,p.trial_status,p.granted_at ORDER BY u.id`

func assessOnsiteTrialRisk(ctx context.Context, tx TrialSQLExecutor, userID int64, browser CheckinBrowser, cfg AccountRiskConfig, now time.Time, evidence onsiteTrialRiskEvidence) ([]string, []OnsiteTrialRiskPeer, *RiskReviewEvidence, error) {
	if tx == nil || evidence.signals == nil || evidence.userID != userID || evidence.browserHash != browser.Hash ||
		evidence.cookiePresent != browser.CookiePresent ||
		evidence.requestIP != checkinPublicIP(browser.IP) || evidence.associationThreshold != cfg.AssociationThreshold ||
		evidence.requireBrowser != cfg.AssociationRequireBrowser {
		return nil, nil, nil, errors.New("onsite trial risk assessment requires matching locked request evidence")
	}
	reasons := make([]string, 0)
	peers := make([]OnsiteTrialRiskPeer, 0)
	snapshot := newRiskReviewEvidence(now)
	missingBrowser := make([]RiskEvidenceItem, 0, 2)
	if !evidence.cookiePresent {
		missingBrowser = append(missingBrowser, RiskEvidenceItem{Kind: "cookie_missing", Value: "true"})
	}
	if strings.TrimSpace(evidence.browserHash) == "" {
		missingBrowser = append(missingBrowser, RiskEvidenceItem{Kind: "browser_hash_missing", Value: "true"})
	}
	if len(missingBrowser) > 0 {
		reasons = append(reasons, "browser_missing")
		snapshot.Rules = append(snapshot.Rules, RiskEvidenceRule{Code: "browser_missing", Items: missingBrowser})
	}
	var whitelisted, unresolvedReview bool
	err := trialQueryRow(ctx, tx, `SELECT EXISTS(SELECT 1 FROM checkin_browser_whitelist WHERE user_id=$1),
 EXISTS(SELECT 1 FROM checkin_browser_reviews WHERE user_id=$1 AND status IN ('pending','rejected'))`, []any{userID}, &whitelisted, &unresolvedReview)
	if err != nil {
		return nil, nil, nil, err
	}
	if unresolvedReview {
		reasons = append(reasons, "checkin_review")
		rules, err := onsiteTrialCheckinReviewEvidence(ctx, tx, userID)
		if err != nil {
			return nil, nil, nil, err
		}
		snapshot.Rules = append(snapshot.Rules, rules...)
	}
	// A global check-in exemption cannot exempt newly discovered trial peers.
	values := make(map[string][]string, 2)
	values["browser"] = make([]string, 0, len(evidence.signals["browser"]))
	for value := range evidence.signals["browser"] {
		values["browser"] = append(values["browser"], value)
	}
	sort.Strings(values["browser"])
	ipValues := make(map[string]bool)
	for kind, ips := range evidence.signals {
		if isCheckinIPSignalKind(kind) {
			for value := range ips {
				ipValues[value] = true
			}
		}
	}
	values["ip"] = make([]string, 0, len(ipValues))
	for value := range ipValues {
		values["ip"] = append(values["ip"], value)
	}
	sort.Strings(values["ip"])
	day := now.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format(time.DateOnly)
	rows, err := tx.QueryContext(ctx, onsiteTrialRiskPeersSQL, userID, now.AddDate(0, 0, -90),
		now.AddDate(0, 0, -30).Truncate(time.Hour), evidence.browserHash, day, evidence.identityGroup,
		pq.Array(values["browser"]), pq.Array(values["ip"]), now)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	seenReasons := make(map[string]bool)
	peerSignals := make(map[int64]checkinAssociationSignals)
	for rows.Next() {
		var peer OnsiteTrialRiskPeer
		var kinds pq.StringArray
		if err := rows.Scan(&peer.UserID, &peer.Email, &peer.TrialStatus, &peer.GrantedAt, &kinds); err != nil {
			return nil, nil, nil, err
		}
		peer.Reasons = onsiteTrialRiskPeerReasons(kinds, cfg)
		if len(peer.Reasons) == 0 {
			sharedUsage := false
			for _, kind := range kinds {
				sharedUsage = sharedUsage || kind == "usage_ip_shared"
			}
			if !sharedUsage {
				continue
			}
		}
		for _, reason := range peer.Reasons {
			if !seenReasons[reason] {
				seenReasons[reason] = true
				reasons = append(reasons, reason)
			}
		}
		for _, kind := range kinds {
			if kind == "usage_ip_shared" {
				peer.Reasons = append(peer.Reasons, kind)
			}
		}
		peers = append(peers, peer)
		peerSignals[peer.UserID] = onsiteTrialRiskPeerSignals(kinds)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}
	// Release the result set before issuing the metadata query on this transaction.
	if err := rows.Close(); err != nil {
		return nil, nil, nil, err
	}
	if len(peers) == 0 {
		return reasons, peers, snapshot, nil
	}
	peerIDs := make([]int64, 0, len(peers))
	for _, peer := range peers {
		peerIDs = append(peerIDs, peer.UserID)
	}
	details, err := loadRiskEvidencePeerDetails(ctx, tx, userID, peerIDs)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, peer := range peers {
		signals := peerSignals[peer.UserID]
		for _, reason := range peer.Reasons {
			rule := RiskEvidenceRule{Code: reason, RelatedUserID: peer.UserID, RelatedEmail: peer.Email, RelatedStatus: peer.TrialStatus}
			if peer.GrantedAt != nil {
				rule.RelatedDate = peer.GrantedAt.Format(time.RFC3339)
			}
			switch reason {
			case "confirmed_identity":
				rule.IndicatorCount, rule.Threshold = 1, 1
				rule.Items = []RiskEvidenceItem{{Kind: "confirmed_identity", Value: strconv.FormatInt(evidence.identityGroup, 10)}}
			case "browser":
				rule.IndicatorCount, rule.Threshold = 1, 1
				rule.Items = []RiskEvidenceItem{{Kind: "browser", Value: evidence.browserHash}}
				if rule.RelatedStatus == "" {
					rule.RelatedStatus = "checkin_browser_claimed"
					rule.RelatedDate = day
				}
			default:
				rule.IndicatorCount, rule.Threshold = 1, 1
				if reason == "usage_ip_shared" {
					rule.IndicatorCount, rule.Threshold = 0, 0
				}
				rule.Items = riskAssociationItems(signals)
				if len(signals["invitation"]) > 0 || reason == "usage_ip_association" {
					rule.Items = append(rule.Items, details[peer.UserID].invitationItems(userID)...)
				}
				if extra, err := trialAbuseEvidenceItems(ctx, tx, userID, peer.UserID, reason, now); err != nil {
					return nil, nil, nil, err
				} else {
					rule.Items = append(rule.Items, extra...)
				}
			}
			snapshot.Rules = append(snapshot.Rules, rule)
		}
	}
	return reasons, peers, snapshot, nil
}

func onsiteTrialCheckinReviewEvidence(ctx context.Context, tx TrialSQLExecutor, userID int64) ([]RiskEvidenceRule, error) {
	rows, err := tx.QueryContext(ctx, `SELECT r.checkin_date,r.status,r.trigger_reason,COALESCE(r.related_user_id,0),r.risk_evidence
 FROM checkin_browser_reviews r WHERE r.user_id=$1 AND r.status IN ('pending','rejected')
 ORDER BY r.checkin_date,r.browser_hash`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rules := make([]RiskEvidenceRule, 0)
	for rows.Next() {
		var date, status, trigger string
		var relatedID int64
		var data []byte
		if err := rows.Scan(&date, &status, &trigger, &relatedID, &data); err != nil {
			return nil, err
		}
		original, err := decodeRiskReviewEvidence(data)
		if err != nil {
			return nil, err
		}
		var sourceRules []RiskEvidenceRule
		if original != nil {
			sourceRules = original.Rules
		}
		if len(sourceRules) == 0 {
			// Historical relationships have no snapshot and cannot be recovered from today's graph.
			sourceRules = []RiskEvidenceRule{{Code: trigger, RelatedUserID: relatedID, Items: []RiskEvidenceItem{{Kind: "legacy_details_missing", Value: "true"}}}}
		}
		for _, rule := range sourceRules {
			rule.ReviewTriggerReason = rule.Code
			rule.Code = "checkin_review"
			rule.ReviewDate, rule.ReviewStatus = date, status
			if rule.RelatedUserID == 0 {
				rule.RelatedUserID = relatedID
			}
			rules = append(rules, rule)
		}
	}
	return rules, rows.Err()
}

func onsiteTrialRiskPeerSignals(kinds []string) checkinAssociationSignals {
	signals := make(checkinAssociationSignals)
	for _, kind := range kinds {
		switch {
		case strings.HasPrefix(kind, "ip:"):
			signals.add("ip", strings.TrimPrefix(kind, "ip:"))
		case strings.HasPrefix(kind, "registration_ip:") || strings.HasPrefix(kind, "login_ip:") ||
			strings.HasPrefix(kind, "payment_ip:") || strings.HasPrefix(kind, "usage_ip:") ||
			strings.HasPrefix(kind, "checkin_ip:"):
			parts := strings.SplitN(kind, ":", 2)
			signals.add(parts[0], parts[1])
		case strings.HasPrefix(kind, "browser:"):
			signals.add("browser", strings.TrimPrefix(kind, "browser:"))
		case kind == "browser" || kind == "invitation":
			signals.add(kind, kind)
		}
	}
	return signals
}

func onsiteTrialRiskPeerReasons(kinds []string, cfg AccountRiskConfig) []string {
	matched := make(map[string]bool, len(kinds))
	for _, kind := range kinds {
		if strings.HasPrefix(kind, "ip:") || strings.HasPrefix(kind, "registration_ip:") ||
			strings.HasPrefix(kind, "login_ip:") || strings.HasPrefix(kind, "payment_ip:") ||
			strings.HasPrefix(kind, "usage_ip:") || strings.HasPrefix(kind, "checkin_ip:") {
			kind = strings.SplitN(kind, ":", 2)[0]
		} else if strings.HasPrefix(kind, "browser:") {
			kind = "browser"
		}
		switch kind {
		case "registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip", "ip":
			kind = "ip"
		}
		matched[kind] = true
	}
	reasons := make([]string, 0, 3)
	if matched["confirmed_identity"] {
		reasons = append(reasons, "confirmed_identity")
	}
	if matched["browser_reuse"] {
		reasons = append(reasons, "browser")
	}
	for _, code := range []string{"registration_ip_24h", "registration_burst", "usage_ip_association"} {
		if matched[code] {
			reasons = append(reasons, code)
		}
	}
	return reasons
}
