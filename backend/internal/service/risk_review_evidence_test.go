package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestRiskAssociationEvidenceListsDistinctIndicators(t *testing.T) {
	signals := make(checkinAssociationSignals)
	for _, value := range []string{"::ffff:8.8.8.8", "8.8.8.8", "9.9.9.9", "10.0.0.1"} {
		signals.add("registration_ip", value)
	}
	signals.add("payment_ip", "8.8.8.8")
	signals.add("usage_ip", "9.9.9.9")
	signals.add("browser", "shared-b")
	signals.add("browser", "shared-a")
	signals.add("invitation", "42")
	require.Equal(t, 5, signals.indicatorCount(), "IP addresses within each source are collapsed into a single indicator")
	require.Equal(t, []RiskEvidenceItem{
		{Kind: "registration_ip", Value: "8.8.8.8"},
		{Kind: "registration_ip", Value: "9.9.9.9"},
		{Kind: "payment_ip", Value: "8.8.8.8"},
		{Kind: "usage_ip", Value: "9.9.9.9"},
		{Kind: "browser", Value: "shared-a"},
		{Kind: "browser", Value: "shared-b"},
	}, riskAssociationItems(signals))
}

func TestRiskInvitationEvidenceExplainsDirection(t *testing.T) {
	for _, tc := range []struct {
		name string
		peer riskEvidencePeerDetails
		want []RiskEvidenceItem
	}{
		{"peer invited current", riskEvidencePeerDetails{UserID: 2, UserInviterID: 2}, []RiskEvidenceItem{{Kind: "invited_by"}}},
		{"current invited peer", riskEvidencePeerDetails{UserID: 2, InviterID: 7}, []RiskEvidenceItem{{Kind: "invited_user"}}},
		{"same inviter", riskEvidencePeerDetails{UserID: 2, UserInviterID: 42, InviterID: 42, InviterEmail: "42@qq.com"}, []RiskEvidenceItem{{Kind: "common_inviter", UserID: 42, Email: "42@qq.com"}}},
		{"unrelated", riskEvidencePeerDetails{UserID: 2, InviterID: 3, UserInviterID: 4}, []RiskEvidenceItem{}},
		{"self invitation excluded", riskEvidencePeerDetails{UserID: 2, InviterID: 2, UserInviterID: 2}, []RiskEvidenceItem{{Kind: "invited_by"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.peer.invitationItems(7))
		})
	}
}

func TestRiskReviewEvidencePreservesFirstDecision(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec(`CREATE TABLE checkin_browser_reviews(
 user_id BIGINT,browser_hash TEXT,checkin_date TEXT,status TEXT,trigger_reason TEXT,related_user_id BIGINT,
 risk_evidence TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(user_id,browser_hash,checkin_date))`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	ctx := context.Background()
	first := newRiskReviewEvidence(time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC))
	first.Rules = []RiskEvidenceRule{{Code: "association_ip", RelatedUserID: 9, RelatedEmail: "9@qq.com", IndicatorCount: 2, Threshold: 2, Items: []RiskEvidenceItem{{Kind: "registration_ip", Value: "8.8.8.8"}, {Kind: "payment_ip", Value: "9.9.9.9"}}}}
	require.NoError(t, saveCheckinRiskReview(ctx, client, 7, "browser", "2026-12-04", "pending", "association_ip", 9, first))
	later := newRiskReviewEvidence(first.CapturedAt.Add(time.Hour))
	later.Rules = []RiskEvidenceRule{{Code: "browser", RelatedUserID: 20}}
	require.NoError(t, saveCheckinRiskReview(ctx, client, 7, "browser", "2026-12-04", "pending", "browser", 20, later))
	var raw []byte
	require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM checkin_browser_reviews WHERE user_id=7`).Scan(&raw))
	var stored RiskReviewEvidence
	require.NoError(t, json.Unmarshal(raw, &stored))
	require.Equal(t, *first, stored)
	_, err = db.Exec(`UPDATE checkin_browser_reviews SET status='observed'`)
	require.NoError(t, err)
	require.NoError(t, saveCheckinRiskReview(ctx, client, 7, "browser", "2026-12-04", "pending", "browser", 20, later))
	require.NoError(t, db.QueryRow(`SELECT risk_evidence FROM checkin_browser_reviews WHERE user_id=7`).Scan(&raw))
	stored = RiskReviewEvidence{}
	require.NoError(t, json.Unmarshal(raw, &stored))
	require.Equal(t, *later, stored, "observation-to-enforcement captures the actual blocking decision")
}
