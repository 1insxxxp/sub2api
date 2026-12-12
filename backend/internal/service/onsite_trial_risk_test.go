package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func newOnsiteTrialRiskMock(t *testing.T) (*sql.Tx, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	mock.ExpectBegin()
	tx, err := db.Begin()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())
		require.NoError(t, mock.ExpectationsWereMet())
		_ = db.Close()
	})
	return tx, mock
}

func onsiteTrialRiskTestEvidence(browser CheckinBrowser, cfg AccountRiskConfig) onsiteTrialRiskEvidence {
	signals := make(checkinAssociationSignals)
	signals.add("browser", browser.Hash)
	signals.add("checkin_ip", browser.IP)
	return onsiteTrialRiskEvidence{
		userID: 7, browserHash: browser.Hash, cookiePresent: browser.CookiePresent, requestIP: checkinPublicIP(browser.IP), signals: signals,
		associationThreshold: cfg.AssociationThreshold, requireBrowser: cfg.AssociationRequireBrowser,
	}
}

func TestOnsiteTrialRiskPeerReasons(t *testing.T) {
	for _, tc := range []struct {
		name           string
		kinds          []string
		threshold      int
		requireBrowser bool
		want           []string
	}{
		{"browser history alone", []string{"browser"}, 2, true, []string{}},
		{"distinct browser hashes count once", []string{"browser:one", "browser:two", "ip:8.8.8.8"}, 3, true, []string{}},
		{"exact historical browser hash", []string{"browser:one", "ip:8.8.8.8"}, 2, true, []string{}},
		{"current browser alone", []string{"browser_reuse"}, 3, true, []string{"browser"}},
		{"historical classes are evidence", []string{"ip:8.8.8.8", "browser", "invitation"}, 3, true, []string{}},
		{"many IPs from one source do not alter trial rules", []string{"registration_ip:8.8.8.8", "registration_ip:1.1.1.1", "registration_ip:9.9.9.9"}, 2, false, []string{}},
		{"checkin IP policy cannot enable trial review", []string{"ip:8.8.8.8", "ip:8.8.8.8"}, 1, false, []string{}},
		{"legacy browser flag ignored", []string{"ip:8.8.8.8", "invitation"}, 2, true, []string{}},
		{"browser optional", []string{"ip:8.8.8.8", "invitation"}, 2, false, []string{}},
		{"several matching rules", []string{"browser", "browser_reuse", "ip:8.8.8.8", "confirmed_identity"}, 2, true, []string{"confirmed_identity", "browser"}},
		{"confirmed identity ignores threshold", []string{"confirmed_identity"}, 3, true, []string{"confirmed_identity"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := AccountRiskConfig{CheckinMode: "observe", AssociationThreshold: tc.threshold, AssociationRequireBrowser: tc.requireBrowser}
			require.Equal(t, tc.want, onsiteTrialRiskPeerReasons(tc.kinds, cfg))
		})
	}
}

func TestOnsiteTrialRiskPeerSignalsKeepsIPSourceKinds(t *testing.T) {
	signals := onsiteTrialRiskPeerSignals([]string{
		"registration_ip:8.8.8.8", "registration_ip:1.1.1.1", "payment_ip:8.8.8.8",
	})
	require.Equal(t, 2, signals.indicatorCount())
	require.Equal(t, map[string]bool{"8.8.8.8": true, "1.1.1.1": true}, signals["registration_ip"])
	require.Equal(t, map[string]bool{"8.8.8.8": true}, signals["payment_ip"])
}

func TestOnsiteTrialRiskLockOrderAndEvidence(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	cfg := AccountRiskConfig{AssociationThreshold: 1, AssociationRequireBrowser: false}
	mock.ExpectExec(`pg_advisory_xact_lock_shared\(hashtextextended\('checkin-identity-config'`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`onsite-trial-eligibility`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(\(SELECT group_id FROM checkin_identity_members`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(42))
	mock.ExpectExec(`pg_advisory_xact_lock\(hashtextextended\('checkin-identity-group:'`).WithArgs(int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`(?s)WITH eligible AS .*SELECT DISTINCT kind,value FROM signals`).WithArgs(int64(7), now.AddDate(0, 0, -90), now.AddDate(0, 0, -30).Truncate(time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{"kind", "value"}).AddRow("browser", "older").AddRow("ip", "10.0.0.1").AddRow("ip", "9.9.9.9"))
	mock.ExpectQuery(`SELECT inviter_id FROM user_affiliates`).WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"inviter_id"}).AddRow(3))
	keys := []string{
		"checkin-association:onsite-trial-lifetime:browser:current",
		"checkin-association:onsite-trial-lifetime:browser:older",
		"checkin-association:onsite-trial-lifetime:invitation:3",
		"checkin-association:onsite-trial-lifetime:invitation:7",
		"checkin-association:onsite-trial-lifetime:ip:8.8.8.8",
		"checkin-association:onsite-trial-lifetime:ip:9.9.9.9",
	}
	mock.ExpectExec(`SELECT pg_advisory_xact_lock\(hashtextextended\(value,0\)\)`).WithArgs(pq.Array(keys)).WillReturnResult(sqlmock.NewResult(0, 1))
	evidence, err := lockOnsiteTrialRisk(context.Background(), tx, 7, CheckinBrowser{Hash: "current", IP: "::ffff:8.8.8.8"}, cfg, now)
	require.NoError(t, err)
	require.Equal(t, int64(42), evidence.identityGroup)
	require.Equal(t, "8.8.8.8", evidence.requestIP)
	require.Equal(t, map[string]bool{"9.9.9.9": true}, evidence.signals["ip"])
	require.Equal(t, map[string]bool{"8.8.8.8": true}, evidence.signals["checkin_ip"])
}

func TestOnsiteTrialRiskBrowserLockWithStrictThreshold(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	cfg := AccountRiskConfig{AssociationThreshold: 3, AssociationRequireBrowser: false}
	mock.ExpectExec(`pg_advisory_xact_lock_shared`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`onsite-trial-eligibility`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE`).WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(0))
	mock.ExpectQuery(`(?s)WITH eligible AS .*SELECT DISTINCT kind,value`).WillReturnRows(sqlmock.NewRows([]string{"kind", "value"}))
	mock.ExpectQuery(`SELECT inviter_id`).WillReturnRows(sqlmock.NewRows([]string{"inviter_id"}))
	mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WithArgs(pq.Array([]string{"checkin-association:onsite-trial-lifetime:browser:current", "checkin-association:onsite-trial-lifetime:invitation:7"})).WillReturnResult(sqlmock.NewResult(0, 1))
	evidence, err := lockOnsiteTrialRisk(context.Background(), tx, 7, CheckinBrowser{Hash: "current", IP: "10.0.0.1"}, cfg, time.Now())
	require.NoError(t, err)
	require.Empty(t, evidence.requestIP)
}

func TestOnsiteTrialRiskAssess(t *testing.T) {
	now := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	cfg := AccountRiskConfig{CheckinMode: "observe", AssociationThreshold: 2, AssociationRequireBrowser: true}
	for _, tc := range []struct {
		name      string
		browser   string
		cookie    bool
		whitelist bool
		review    bool
		kinds     []string
		want      []string
		wantPeers int
	}{
		{"clear", "current", true, false, false, nil, []string{}, 0},
		{"missing browser", "", true, false, false, nil, []string{"browser_missing"}, 0},
		{"fresh hash without cookie", "current", false, false, false, nil, []string{"browser_missing"}, 0},
		{"checkin review", "current", true, false, true, nil, []string{"checkin_review"}, 0},
		{"historical association alone passes", "current", true, false, false, []string{"browser", "ip:8.8.8.8"}, []string{}, 0},
		{"browser only", "current", true, false, false, []string{"browser_reuse"}, []string{"browser"}, 1},
		{"confirmed group", "current", true, false, false, []string{"confirmed_identity"}, []string{"confirmed_identity"}, 1},
		{"whitelist exempts group and association", "current", true, true, false, nil, []string{}, 0},
		{"whitelist retains missing cookie", "current", false, true, false, nil, []string{"browser_missing"}, 0},
		{"whitelist retains missing evidence and unresolved review", "", true, true, true, nil, []string{"browser_missing", "checkin_review"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, mock := newOnsiteTrialRiskMock(t)
			browser := CheckinBrowser{Hash: tc.browser, CookiePresent: tc.cookie, IP: "8.8.8.8"}
			evidence := onsiteTrialRiskTestEvidence(browser, cfg)
			mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist.*checkin_browser_reviews`).WithArgs(int64(7)).
				WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(tc.whitelist, tc.review))
			if tc.review {
				mock.ExpectQuery(`SELECT r.checkin_date,r.status,r.trigger_reason`).WithArgs(int64(7)).
					WillReturnRows(sqlmock.NewRows([]string{"date", "status", "trigger", "related_user_id", "risk_evidence"}).
						AddRow("2026-12-01", "pending", "browser", 9, `{}`)).RowsWillBeClosed()
			}
			{
				browserValues := []string{}
				if tc.browser != "" {
					browserValues = append(browserValues, tc.browser)
				}
				rows := sqlmock.NewRows([]string{"user_id", "email", "trial_status", "granted_at", "kinds"})
				if tc.kinds != nil {
					rows.AddRow(8, "peer@example.org", "pending", nil, pq.Array(tc.kinds))
				}
				mock.ExpectQuery(`(?s)WITH trial_records AS .*support_trial_grants.*redeem_codes.*signals AS .*a\.user_ip.*checkin_browser_claims`).
					WithArgs(int64(7), now.AddDate(0, 0, -90), now.AddDate(0, 0, -30).Truncate(time.Hour), tc.browser, "2026-12-02", int64(0), pq.Array(browserValues), pq.Array([]string{"8.8.8.8"}), now).
					WillReturnRows(rows)
				if tc.wantPeers > 0 {
					mock.ExpectQuery(`SELECT u.id,COALESCE\(u.email`).
						WillReturnRows(sqlmock.NewRows([]string{"id", "email", "inviter_id", "inviter_email", "user_inviter_id"}).
							AddRow(8, "peer@example.org", 0, "", 0))
				}
			}
			reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, now, evidence)
			require.NoError(t, err)
			require.Equal(t, tc.want, reasons)
			require.NotNil(t, peers)
			require.Len(t, peers, tc.wantPeers)
			require.Equal(t, 1, snapshot.Version)
			require.Equal(t, now, snapshot.CapturedAt)
			if len(peers) > 0 {
				require.Equal(t, "pending", peers[0].TrialStatus)
				require.Equal(t, tc.want, peers[0].Reasons)
			}
		})
	}
}

func TestOnsiteTrialRiskIncludesEveryQualifyingPeer(t *testing.T) {
	for _, nonmatchingFirst := range []bool{true, false} {
		t.Run(fmt.Sprintf("nonmatching_first_%v", nonmatchingFirst), func(t *testing.T) {
			tx, mock := newOnsiteTrialRiskMock(t)
			cfg := AccountRiskConfig{AssociationThreshold: 2, AssociationRequireBrowser: true}
			browser := CheckinBrowser{Hash: "current", CookiePresent: true}
			mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(false, false))
			rows := sqlmock.NewRows([]string{"user_id", "email", "trial_status", "granted_at", "kinds"})
			for i := 0; i < 20; i++ {
				kinds := []string{"ip"}
				if !nonmatchingFirst {
					kinds = []string{"browser_reuse"}
				}
				rows.AddRow(100+i, "peer@example.org", "granted", nil, pq.Array(kinds))
			}
			rows.AddRow(200, "last@example.org", "pending", nil, pq.Array([]string{"confirmed_identity"}))
			mock.ExpectQuery(`(?s)WITH trial_records AS`).WillReturnRows(rows).RowsWillBeClosed()
			details := sqlmock.NewRows([]string{"id", "email", "inviter_id", "inviter_email", "user_inviter_id"})
			if !nonmatchingFirst {
				for i := 0; i < 20; i++ {
					details.AddRow(100+i, "peer@example.org", 0, "", 0)
				}
			}
			details.AddRow(200, "last@example.org", 0, "", 0)
			mock.ExpectQuery(`SELECT u.id,COALESCE\(u.email`).WillReturnRows(details)
			reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), onsiteTrialRiskTestEvidence(browser, cfg))
			require.NoError(t, err)
			require.Contains(t, reasons, "confirmed_identity")
			if nonmatchingFirst {
				require.Len(t, peers, 1)
				require.Equal(t, int64(200), peers[0].UserID)
				require.Len(t, snapshot.Rules, 1)
			} else {
				require.Len(t, peers, 21)
				require.Len(t, snapshot.Rules, 21)
				require.Contains(t, reasons, "browser")
			}
			require.Equal(t, int64(200), snapshot.Rules[len(snapshot.Rules)-1].RelatedUserID)
		})
	}
}

func TestOnsiteTrialRiskSnapshotPerPeerIndicators(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	now := time.Date(2026, 12, 4, 2, 0, 0, 0, time.UTC)
	grantedAt := now.AddDate(0, -2, 0)
	cfg := AccountRiskConfig{AssociationThreshold: 3}
	browser := CheckinBrowser{Hash: "current", CookiePresent: true}
	evidence := onsiteTrialRiskTestEvidence(browser, cfg)
	evidence.identityGroup = 42
	mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).
		WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(false, false))
	mock.ExpectQuery(`(?s)WITH trial_records AS`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "granted_at", "kinds"}).
			AddRow(8, "peer@example.org", "granted", grantedAt, pq.Array([]string{
				"browser:older-b", "browser:older-a", "browser:older-a", "ip:9.9.9.9", "ip:8.8.8.8", "ip:::ffff:8.8.8.8",
				"invitation", "invitation", "browser_reuse", "confirmed_identity",
			})).
			AddRow(9, "nonmatching@example.org", "pending", nil, pq.Array([]string{"ip:1.1.1.1", "invitation"})).
			AddRow(10, "browser-peer@example.org", "pending", nil, pq.Array([]string{"browser_reuse"}))).RowsWillBeClosed()
	mock.ExpectQuery(`SELECT u.id,COALESCE\(u.email`).
		WithArgs(int64(7), int64(8), int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "inviter_id", "inviter_email", "user_inviter_id"}).
			AddRow(8, "peer@example.org", 3, "inviter@example.org", 3).
			AddRow(10, "browser-peer@example.org", 7, "claimant@example.org", 3))
	reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, now, evidence)
	require.NoError(t, err)
	require.Equal(t, []string{"confirmed_identity", "browser"}, reasons)
	require.Len(t, peers, 2)
	require.Len(t, snapshot.Rules, 3)
	require.Equal(t, now, snapshot.CapturedAt)
	for _, rule := range snapshot.Rules {
		if rule.RelatedUserID == 10 {
			require.Equal(t, "browser", rule.Code)
			require.Equal(t, "pending", rule.RelatedStatus)
			require.Equal(t, []RiskEvidenceItem{{Kind: "browser", Value: "current"}}, rule.Items)
			continue
		}
		require.Equal(t, int64(8), rule.RelatedUserID)
		require.Equal(t, "peer@example.org", rule.RelatedEmail)
		require.Equal(t, "granted", rule.RelatedStatus)
		require.Equal(t, grantedAt.Format(time.RFC3339), rule.RelatedDate)
		switch rule.Code {
		case "confirmed_identity":
			require.Equal(t, []RiskEvidenceItem{{Kind: "confirmed_identity", Value: "42"}}, rule.Items)
		case "browser":
			require.Equal(t, []RiskEvidenceItem{{Kind: "browser", Value: "current"}}, rule.Items)
		default:
			t.Fatalf("unexpected evidence rule %q", rule.Code)
		}
	}
}

func TestOnsiteTrialRiskSnapshotBrowserOwnerContext(t *testing.T) {
	now := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	grantedAt := now.AddDate(0, -1, 0)
	for _, tc := range []struct {
		name       string
		status     string
		grantedAt  *time.Time
		wantStatus string
		wantDate   string
	}{
		{name: "checkin owner without trial", wantStatus: "checkin_browser_claimed", wantDate: "2026-12-02"},
		{name: "pending trial takes precedence", status: "pending", wantStatus: "pending"},
		{name: "granted trial takes precedence", status: "granted", grantedAt: &grantedAt, wantStatus: "granted", wantDate: grantedAt.Format(time.RFC3339)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, mock := newOnsiteTrialRiskMock(t)
			cfg := AccountRiskConfig{AssociationThreshold: 3}
			browser := CheckinBrowser{Hash: "current", CookiePresent: true}
			mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).
				WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(false, false))
			mock.ExpectQuery(`(?s)WITH trial_records AS`).
				WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "granted_at", "kinds"}).
					AddRow(8, "owner@example.org", tc.status, tc.grantedAt, pq.Array([]string{"browser_reuse"}))).RowsWillBeClosed()
			mock.ExpectQuery(`SELECT u.id,COALESCE\(u.email`).
				WillReturnRows(sqlmock.NewRows([]string{"id", "email", "inviter_id", "inviter_email", "user_inviter_id"}).
					AddRow(8, "owner@example.org", 0, "", 0))
			reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, now, onsiteTrialRiskTestEvidence(browser, cfg))
			require.NoError(t, err)
			require.Equal(t, []string{"browser"}, reasons)
			require.Len(t, peers, 1)
			require.Equal(t, tc.status, peers[0].TrialStatus)
			require.Equal(t, []RiskEvidenceRule{{
				Code: "browser", RelatedUserID: 8, RelatedEmail: "owner@example.org", RelatedStatus: tc.wantStatus, RelatedDate: tc.wantDate,
				IndicatorCount: 1, Threshold: 1, Items: []RiskEvidenceItem{{Kind: "browser", Value: "current"}},
			}}, snapshot.Rules)
		})
	}
}

func TestOnsiteTrialRiskSnapshotMissingBrowserIndicators(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	cfg := AccountRiskConfig{AssociationThreshold: 2}
	browser := CheckinBrowser{}
	mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).
		WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(true, false))
	mock.ExpectQuery(`(?s)WITH trial_records AS`).WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "granted_at", "kinds"}))
	reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), onsiteTrialRiskTestEvidence(browser, cfg))
	require.NoError(t, err)
	require.Equal(t, []string{"browser_missing"}, reasons)
	require.Empty(t, peers)
	require.Len(t, snapshot.Rules, 1)
	require.Equal(t, "browser_missing", snapshot.Rules[0].Code)
	require.ElementsMatch(t, []RiskEvidenceItem{
		{Kind: "cookie_missing", Value: "true"},
		{Kind: "browser_hash_missing", Value: "true"},
	}, snapshot.Rules[0].Items)
}

func TestOnsiteTrialRiskSnapshotCheckinReviews(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	cfg := AccountRiskConfig{AssociationThreshold: 2}
	browser := CheckinBrowser{Hash: "current", CookiePresent: true}
	original := &RiskReviewEvidence{Version: 1, CapturedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), Rules: []RiskEvidenceRule{
		{Code: "association_browser_ip", RelatedUserID: 9, RelatedEmail: "original@example.org", RelatedStatus: "granted", RelatedDate: "2026-10-31", IndicatorCount: 2, Threshold: 2,
			Items: []RiskEvidenceItem{{Kind: "browser", Value: "original-browser"}, {Kind: "ip", Value: "8.8.8.8"}}},
		{Code: "association_ip_invitation", RelatedUserID: 10, RelatedEmail: "second@example.org", IndicatorCount: 2, Threshold: 2,
			Items: []RiskEvidenceItem{{Kind: "ip", Value: "9.9.9.9"}, {Kind: "invited_by", UserID: 10, Email: "second@example.org"}}},
	}}
	data, err := json.Marshal(original)
	require.NoError(t, err)
	mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).
		WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(true, true))
	mock.ExpectQuery(`SELECT r.checkin_date,r.status,r.trigger_reason`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"date", "status", "trigger", "related_user_id", "risk_evidence"}).
			AddRow("2026-11-01", "pending", "association_browser_ip", 9, string(data)).
			AddRow("2026-11-02", "rejected", "browser", 17, `{}`)).RowsWillBeClosed()
	mock.ExpectQuery(`(?s)WITH trial_records AS`).WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "granted_at", "kinds"}))
	reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), onsiteTrialRiskTestEvidence(browser, cfg))
	require.NoError(t, err)
	require.Equal(t, []string{"checkin_review"}, reasons)
	require.Empty(t, peers)
	require.Len(t, snapshot.Rules, 3)
	for i, rule := range snapshot.Rules[:2] {
		require.Equal(t, "checkin_review", rule.Code)
		require.Equal(t, "2026-11-01", rule.ReviewDate)
		require.Equal(t, "pending", rule.ReviewStatus)
		require.Equal(t, original.Rules[i].Code, rule.ReviewTriggerReason)
		require.Equal(t, original.Rules[i].RelatedUserID, rule.RelatedUserID)
		require.Equal(t, original.Rules[i].RelatedEmail, rule.RelatedEmail)
		require.Equal(t, original.Rules[i].RelatedStatus, rule.RelatedStatus)
		require.Equal(t, original.Rules[i].RelatedDate, rule.RelatedDate)
		require.Equal(t, original.Rules[i].Items, rule.Items)
		require.Equal(t, 2, rule.IndicatorCount)
		require.Equal(t, 2, rule.Threshold)
	}
	legacy := snapshot.Rules[2]
	require.Equal(t, "checkin_review", legacy.Code)
	require.Equal(t, "2026-11-02", legacy.ReviewDate)
	require.Equal(t, "rejected", legacy.ReviewStatus)
	require.Equal(t, "browser", legacy.ReviewTriggerReason)
	require.Equal(t, int64(17), legacy.RelatedUserID)
	require.Empty(t, legacy.RelatedEmail)
	require.Equal(t, []RiskEvidenceItem{{Kind: "legacy_details_missing", Value: "true"}}, legacy.Items)
}

func TestOnsiteTrialRiskSnapshotReadErrors(t *testing.T) {
	for _, stage := range []string{"review query", "review scan", "review decode", "review iteration", "peer details"} {
		t.Run(stage, func(t *testing.T) {
			tx, mock := newOnsiteTrialRiskMock(t)
			want := errors.New("snapshot unavailable")
			cfg := AccountRiskConfig{AssociationThreshold: 2}
			browser := CheckinBrowser{Hash: "current", CookiePresent: true}
			isReview := strings.HasPrefix(stage, "review")
			mock.ExpectQuery(`(?s)SELECT EXISTS.*checkin_browser_whitelist`).
				WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(false, isReview))
			if isReview {
				query := mock.ExpectQuery(`SELECT r.checkin_date,r.status,r.trigger_reason`)
				switch stage {
				case "review query":
					query.WillReturnError(want)
				case "review scan":
					query.WillReturnRows(sqlmock.NewRows([]string{"date", "status", "trigger", "related_user_id", "risk_evidence"}).
						AddRow("2026-11-01", "pending", "browser", "invalid-id", `{}`)).RowsWillBeClosed()
				case "review decode":
					query.WillReturnRows(sqlmock.NewRows([]string{"date", "status", "trigger", "related_user_id", "risk_evidence"}).
						AddRow("2026-11-01", "pending", "browser", 9, `broken`)).RowsWillBeClosed()
				case "review iteration":
					query.WillReturnRows(sqlmock.NewRows([]string{"date", "status", "trigger", "related_user_id", "risk_evidence"}).
						AddRow("2026-11-01", "pending", "browser", 9, `{}`).RowError(0, want)).RowsWillBeClosed()
				}
			} else {
				mock.ExpectQuery(`(?s)WITH trial_records AS`).
					WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "granted_at", "kinds"}).
						AddRow(8, "peer@example.org", "pending", nil, pq.Array([]string{"browser_reuse"}))).RowsWillBeClosed()
				mock.ExpectQuery(`SELECT u.id,COALESCE\(u.email`).WillReturnError(want)
			}
			reasons, peers, snapshot, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), onsiteTrialRiskTestEvidence(browser, cfg))
			require.Error(t, err)
			if stage != "review scan" && stage != "review decode" {
				require.ErrorIs(t, err, want)
			}
			require.Nil(t, reasons)
			require.Nil(t, peers)
			require.Nil(t, snapshot)
		})
	}
}

func TestOnsiteTrialRiskErrors(t *testing.T) {
	for _, stage := range []string{"configuration lock", "identity lookup", "group lock", "signals", "association lock", "exemptions", "peers", "peer iteration"} {
		t.Run(stage, func(t *testing.T) {
			tx, mock := newOnsiteTrialRiskMock(t)
			want := errors.New("database unavailable")
			cfg := AccountRiskConfig{AssociationThreshold: 2, AssociationRequireBrowser: true}
			browser := CheckinBrowser{Hash: "current"}
			now := time.Now()
			evidence := onsiteTrialRiskTestEvidence(browser, cfg)
			switch stage {
			case "configuration lock":
				mock.ExpectExec(`pg_advisory_xact_lock_shared`).WillReturnError(want)
			case "identity lookup", "group lock", "signals", "association lock":
				mock.ExpectExec(`pg_advisory_xact_lock_shared`).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`onsite-trial-eligibility`).WillReturnResult(sqlmock.NewResult(0, 1))
				if stage == "identity lookup" {
					mock.ExpectQuery(`SELECT COALESCE`).WillReturnError(want)
				} else {
					mock.ExpectQuery(`SELECT COALESCE`).WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(42))
					if stage == "group lock" {
						mock.ExpectExec(`checkin-identity-group`).WillReturnError(want)
					} else {
						mock.ExpectExec(`checkin-identity-group`).WillReturnResult(sqlmock.NewResult(0, 1))
						if stage == "signals" {
							mock.ExpectQuery(`(?s)WITH eligible AS`).WillReturnError(want)
						} else {
							mock.ExpectQuery(`(?s)WITH eligible AS`).WillReturnRows(sqlmock.NewRows([]string{"kind", "value"}))
							mock.ExpectQuery(`SELECT inviter_id`).WillReturnRows(sqlmock.NewRows([]string{"inviter_id"}))
							mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WillReturnError(want)
						}
					}
				}
			default:
				if stage == "exemptions" {
					mock.ExpectQuery(`(?s)SELECT EXISTS`).WillReturnError(want)
				} else {
					mock.ExpectQuery(`(?s)SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"whitelisted", "review"}).AddRow(false, false))
					if stage == "peers" {
						mock.ExpectQuery(`(?s)WITH trial_records AS`).WillReturnError(want)
					} else {
						mock.ExpectQuery(`(?s)WITH trial_records AS`).WillReturnRows(sqlmock.NewRows([]string{"user_id", "email", "trial_status", "granted_at", "kinds"}).AddRow(8, "peer", "granted", nil, "{browser_reuse}").RowError(0, want))
					}
				}
				_, _, _, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, now, evidence)
				require.ErrorIs(t, err, want)
				return
			}
			_, err := lockOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, now)
			require.ErrorIs(t, err, want)
		})
	}
}

func TestOnsiteTrialRiskRequiresLockedRequestEvidence(t *testing.T) {
	tx, _ := newOnsiteTrialRiskMock(t)
	cfg := AccountRiskConfig{AssociationThreshold: 2, AssociationRequireBrowser: true}
	browser := CheckinBrowser{Hash: "current"}
	_, _, _, err := assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), onsiteTrialRiskEvidence{})
	require.Error(t, err)
	evidence := onsiteTrialRiskTestEvidence(browser, cfg)
	browser.Hash = "changed-after-lock"
	_, _, _, err = assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), evidence)
	require.Error(t, err)
	browser.Hash = "current"
	browser.CookiePresent = true
	_, _, _, err = assessOnsiteTrialRisk(context.Background(), tx, 7, browser, cfg, time.Now(), evidence)
	require.Error(t, err)
}

// These cases execute the real CTEs and advisory locks in an isolated schema.
// They are opt-in so focused unit checks do not need a local database.
func TestOnsiteTrialRiskPostgres(t *testing.T) {
	dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })
	schema := fmt.Sprintf("test_onsite_trial_risk_%d", time.Now().UnixNano())
	_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE") })
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		dsn, err = pq.ParseURL(dsn)
		require.NoError(t, err)
	}
	db, err := sql.Open("postgres", dsn+" search_path="+schema)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	exec := func(query string, args ...any) {
		t.Helper()
		_, e := db.ExecContext(ctx, query, args...)
		require.NoError(t, e)
	}
	exec(`CREATE TABLE users(id BIGINT PRIMARY KEY,email TEXT,registration_ip TEXT DEFAULT '',created_at TIMESTAMPTZ DEFAULT NOW(),last_login_ip TEXT DEFAULT '',last_login_at TIMESTAMPTZ,deleted_at TIMESTAMPTZ);
CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT);
CREATE TABLE payment_orders(user_id BIGINT,client_ip TEXT,created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE support_trial_grants(user_id BIGINT PRIMARY KEY,granted_at TIMESTAMPTZ);
CREATE TABLE redeem_codes(id BIGSERIAL PRIMARY KEY,used_by BIGINT,type TEXT,status TEXT,value NUMERIC,used_at TIMESTAMPTZ,created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE onsite_trial_applications(user_id BIGINT PRIMARY KEY,status TEXT,browser_hash TEXT DEFAULT '',user_ip TEXT DEFAULT '',granted_at TIMESTAMPTZ,created_at TIMESTAMPTZ DEFAULT NOW(),updated_at TIMESTAMPTZ DEFAULT NOW(),related_accounts JSONB DEFAULT '[]');
INSERT INTO users(id,email) SELECT n,'user'||n||'@example.org' FROM generate_series(1,30) n`)
	for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql", "281_account_risk_public_ip_safe_parse.sql", "291_checkin_review_evidence.sql", "292_onsite_trial_review_evidence.sql", "294_trial_independent_pairs.sql"} {
		data, e := os.ReadFile("../../migrations/" + file)
		require.NoError(t, e)
		exec(string(data))
	}
	now := time.Now()
	cfg := AccountRiskConfig{CheckinMode: "observe", AssociationThreshold: 2, AssociationRequireBrowser: true}
	reset := func() {
		t.Helper()
		exec(`TRUNCATE trial_independent_pairs,onsite_trial_applications,support_trial_grants,redeem_codes,user_affiliates,payment_orders,account_risk_events,account_risk_usage_ips,checkin_browser_claims,checkin_browser_reviews,checkin_browser_whitelist,checkin_identity_members,checkin_identity_groups`)
		exec(`UPDATE users SET registration_ip='',last_login_ip='',last_login_at=NULL,deleted_at=NULL,created_at=$1`, now.Add(-time.Minute))
		cfg.AssociationThreshold, cfg.AssociationRequireBrowser = 2, true
	}
	assess := func(browser CheckinBrowser) ([]string, []OnsiteTrialRiskPeer) {
		t.Helper()
		tx, e := db.BeginTx(ctx, nil)
		require.NoError(t, e)
		defer func() { _ = tx.Rollback() }()
		evidence, e := lockOnsiteTrialRisk(ctx, tx, 7, browser, cfg, now)
		require.NoError(t, e)
		reasons, peers, _, e := assessOnsiteTrialRisk(ctx, tx, 7, browser, cfg, now, evidence)
		require.NoError(t, e)
		return reasons, peers
	}
	for _, source := range []string{"application", "pending", "marker", "legacy"} {
		t.Run(source+" lifetime peer", func(t *testing.T) {
			reset()
			switch source {
			case "application", "pending":
				status := "granted"
				if source == "pending" {
					status = "pending"
				}
				exec(`INSERT INTO onsite_trial_applications(user_id,status,browser_hash,user_ip,granted_at) VALUES(1,$1,'shared','8.8.8.8',$2)`, status, now.AddDate(-1, 0, 0))
			case "marker":
				exec(`INSERT INTO support_trial_grants VALUES(1,$1)`, now.AddDate(-1, 0, 0))
			case "legacy":
				exec(`INSERT INTO redeem_codes(used_by,type,status,value,used_at) VALUES(1,'admin_balance','used',15,$1)`, now.AddDate(-1, 0, 0))
			}
			exec(`INSERT INTO user_affiliates VALUES(7,1)`)
			exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id=1`)
			exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash,created_at) VALUES(1,'login','shared',$1)`, now)
			cfg.AssociationRequireBrowser = false
			reasons, peers := assess(CheckinBrowser{Hash: "shared", CookiePresent: true, IP: "8.8.8.8"})
			require.Equal(t, []string{"browser"}, reasons)
			require.Len(t, peers, 1)
			wantStatus := "granted"
			if source == "pending" {
				wantStatus = "pending"
			}
			require.Equal(t, wantStatus, peers[0].TrialStatus)
			if source == "pending" {
				require.Nil(t, peers[0].GrantedAt)
			} else {
				require.NotNil(t, peers[0].GrantedAt)
				require.WithinDuration(t, now.AddDate(-1, 0, 0), *peers[0].GrantedAt, time.Microsecond)
			}
		})
	}
	t.Run("all indexed IP sources and mapped IPv4", func(t *testing.T) {
		for _, source := range []string{"registration", "login", "payment", "usage", "event", "application"} {
			reset()
			exec(`INSERT INTO onsite_trial_applications(user_id,status) VALUES(1,'granted')`)
			exec(`INSERT INTO account_risk_events(user_id,event_type,browser_hash,created_at) VALUES(7,'login','historical',$1),(1,'login','historical',$1)`, now)
			switch source {
			case "registration":
				exec(`UPDATE users SET registration_ip='::ffff:8.8.8.8' WHERE id=1`)
			case "login":
				exec(`UPDATE users SET last_login_ip='8.8.8.8',last_login_at=$1 WHERE id=1`, now)
			case "payment":
				exec(`INSERT INTO payment_orders VALUES(1,'8.8.8.8',$1)`, now)
			case "usage":
				exec(`INSERT INTO account_risk_usage_ips VALUES($1,1,'8.8.8.8',$1,$1)`, now)
			case "event":
				exec(`INSERT INTO account_risk_events(user_id,event_type,ip_address,created_at) VALUES(1,'checkin','8.8.8.8',$1)`, now)
			case "application":
				exec(`UPDATE onsite_trial_applications SET user_ip='8.8.8.8' WHERE user_id=1`)
			}
			reasons, _ := assess(CheckinBrowser{Hash: "different", CookiePresent: true, IP: "8.8.8.8"})
			require.Empty(t, reasons, source)
		}
	})
	t.Run("rejected nontrial and private IP do not count", func(t *testing.T) {
		reset()
		exec(`INSERT INTO onsite_trial_applications(user_id,status,browser_hash,user_ip,granted_at) VALUES(1,'rejected','shared','8.8.8.8',NULL)`)
		reasons, peers := assess(CheckinBrowser{Hash: "shared", CookiePresent: true, IP: "8.8.8.8"})
		require.Empty(t, reasons)
		require.Empty(t, peers)
		exec(`INSERT INTO support_trial_grants VALUES(1,$1)`, now)
		exec(`UPDATE onsite_trial_applications SET browser_hash='other',user_ip='10.0.0.1' WHERE user_id=1`)
		cfg.AssociationThreshold, cfg.AssociationRequireBrowser = 1, false
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true, IP: "10.0.0.1"})
		require.Empty(t, reasons)
	})
	t.Run("checkin browser owner without trial is not a trial claimant", func(t *testing.T) {
		reset()
		day := now.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format(time.DateOnly)
		exec(`INSERT INTO checkin_browser_claims(browser_hash,checkin_date,user_id) VALUES('shared',$1,1)`, day)
		reasons, peers := assess(CheckinBrowser{Hash: "shared", CookiePresent: true})
		require.Empty(t, reasons)
		require.Empty(t, peers)
		exec(`UPDATE checkin_browser_claims SET checkin_date='2000-01-01'`)
		reasons, _ = assess(CheckinBrowser{Hash: "shared", CookiePresent: true})
		require.Empty(t, reasons)
	})
	t.Run("confirmed group and whitelist", func(t *testing.T) {
		reset()
		exec(`INSERT INTO checkin_identity_groups(id) VALUES(42); INSERT INTO checkin_identity_members(user_id,group_id,reason) VALUES(1,42,'confirmed'),(7,42,'confirmed'); INSERT INTO onsite_trial_applications(user_id,status) VALUES(1,'pending')`)
		reasons, _ := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"confirmed_identity"}, reasons)
		exec(`INSERT INTO checkin_browser_whitelist(user_id) VALUES(7)`)
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"confirmed_identity"}, reasons)
		exec(`INSERT INTO trial_independent_pairs(user_id,peer_id) VALUES(1,7)`)
		reasons, peers := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Empty(t, reasons)
		require.Empty(t, peers)
	})
	t.Run("same registration IP uses a rolling 24 hour claim window", func(t *testing.T) {
		for _, tc := range []struct {
			status string
			age    time.Duration
			want   bool
		}{
			{"granted", 23 * time.Hour, true}, {"pending", time.Hour, true},
			{"granted", 24 * time.Hour, false}, {"pending", 25 * time.Hour, false},
			{"rejected", time.Minute, false},
		} {
			reset()
			exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=$1 WHERE id IN (1,7)`, now.Add(-48*time.Hour))
			exec(`INSERT INTO onsite_trial_applications(user_id,status,created_at,granted_at)
 VALUES(1,$1,$2,CASE WHEN $1='granted' THEN $2::timestamptz ELSE NULL END)`, tc.status, now.Add(-tc.age))
			reasons, _ := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
			if tc.want {
				require.Contains(t, reasons, "registration_ip_24h", tc)
			} else {
				require.Empty(t, reasons, tc)
			}
		}
	})
	t.Run("third recent registration triggers even before peers claim", func(t *testing.T) {
		reset()
		exec(`UPDATE users SET registration_ip='8.8.8.8' WHERE id IN (1,7)`)
		reasons, _ := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Empty(t, reasons)
		exec(`UPDATE users SET registration_ip='::ffff:8.8.8.8' WHERE id=2`)
		reasons, peers := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"registration_burst"}, reasons)
		require.Len(t, peers, 2)
		exec(`UPDATE users SET created_at=$1 WHERE id=2`, now.Add(-30*time.Minute))
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Empty(t, reasons)
	})
	t.Run("shared usage requires an additional link and retains evidence", func(t *testing.T) {
		reset()
		exec(`UPDATE users SET created_at=$1 WHERE id=1`, now.Add(-48*time.Hour))
		exec(`INSERT INTO account_risk_usage_ips(bucket,user_id,ip_address,first_seen_at,last_seen_at)
 VALUES($1,1,'8.8.8.8',$1,$1),($1,7,'::ffff:8.8.8.8',$1,$1)`, now)
		reasons, peers := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Empty(t, reasons)
		require.Len(t, peers, 1)
		require.Empty(t, peers[0].TrialStatus)
		require.Equal(t, []string{"usage_ip_shared"}, peers[0].Reasons)
		exec(`INSERT INTO user_affiliates(user_id,inviter_id) VALUES(7,1)`)
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"usage_ip_association"}, reasons)
		exec(`DELETE FROM user_affiliates`)
		exec(`UPDATE users SET created_at=$1 WHERE id=1`, now.Add(-20*time.Minute))
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"usage_ip_association"}, reasons)
		exec(`UPDATE account_risk_usage_ips SET bucket=$1,last_seen_at=$1`, now.Add(-7*24*time.Hour))
		reasons, _ = assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Empty(t, reasons)
	})
	t.Run("independent pair does not exempt new peers", func(t *testing.T) {
		reset()
		exec(`UPDATE users SET registration_ip='8.8.8.8',created_at=$1 WHERE id IN (1,2,7)`, now.Add(-48*time.Hour))
		exec(`INSERT INTO onsite_trial_applications(user_id,status,created_at) VALUES(1,'pending',$1),(2,'pending',$1)`, now)
		exec(`INSERT INTO trial_independent_pairs(user_id,peer_id) VALUES(1,7)`)
		reasons, peers := assess(CheckinBrowser{Hash: "unique", CookiePresent: true})
		require.Equal(t, []string{"registration_ip_24h"}, reasons)
		require.Len(t, peers, 1)
		require.Equal(t, int64(2), peers[0].UserID)
	})
	t.Run("concurrent related applicants serialize before wallet", func(t *testing.T) {
		reset()
		first, e := db.BeginTx(ctx, nil)
		require.NoError(t, e)
		defer func() { _ = first.Rollback() }()
		browser := CheckinBrowser{Hash: "shared-current", CookiePresent: true, IP: "8.8.8.8"}
		_, e = lockOnsiteTrialRisk(ctx, first, 1, browser, cfg, now)
		require.NoError(t, e)
		_, e = first.ExecContext(ctx, `SELECT id FROM users WHERE id=1 FOR UPDATE`)
		require.NoError(t, e)
		_, e = first.ExecContext(ctx, `INSERT INTO onsite_trial_applications(user_id,status,browser_hash,user_ip) VALUES(1,'pending',$1,$2)`, browser.Hash, browser.IP)
		require.NoError(t, e)
		second, e := db.BeginTx(ctx, nil)
		require.NoError(t, e)
		defer func() {
			_ = first.Rollback()
			_ = second.Rollback()
		}()
		var pid int
		require.NoError(t, second.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid))
		type lockResult struct {
			evidence onsiteTrialRiskEvidence
			err      error
		}
		locked := make(chan lockResult, 1)
		go func() {
			evidence, err := lockOnsiteTrialRisk(ctx, second, 7, browser, cfg, now)
			locked <- lockResult{evidence: evidence, err: err}
		}()
		require.Eventually(t, func() bool {
			var blocked bool
			e := admin.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE pid=$1 AND locktype='advisory' AND NOT granted)`, pid).Scan(&blocked)
			return e == nil && blocked
		}, 5*time.Second, 10*time.Millisecond)
		require.NoError(t, first.Commit())
		result := <-locked
		require.NoError(t, result.err)
		_, e = second.ExecContext(ctx, `SELECT id FROM users WHERE id=7 FOR UPDATE`)
		require.NoError(t, e)
		reasons, peers, _, e := assessOnsiteTrialRisk(ctx, second, 7, browser, cfg, now, result.evidence)
		require.NoError(t, e)
		require.Contains(t, reasons, "browser")
		require.Len(t, peers, 1)
		require.Equal(t, "pending", peers[0].TrialStatus)
	})
}
