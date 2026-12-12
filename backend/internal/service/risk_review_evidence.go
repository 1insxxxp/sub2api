package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// These snapshots are administrator-only and describe the evidence at decision
// time. Later account activity or policy edits must not rewrite a past decision.
type RiskReviewEvidence struct {
	Version    int                `json:"version"`
	CapturedAt time.Time          `json:"captured_at"`
	Rules      []RiskEvidenceRule `json:"rules"`
}

type RiskEvidenceRule struct {
	Code                string             `json:"code"`
	RelatedUserID       int64              `json:"related_user_id,omitempty"`
	RelatedEmail        string             `json:"related_email,omitempty"`
	RelatedStatus       string             `json:"related_status,omitempty"`
	RelatedDate         string             `json:"related_date,omitempty"`
	IndicatorCount      int                `json:"indicator_count,omitempty"`
	Threshold           int                `json:"threshold,omitempty"`
	ReviewDate          string             `json:"review_date,omitempty"`
	ReviewStatus        string             `json:"review_status,omitempty"`
	ReviewTriggerReason string             `json:"review_trigger_reason,omitempty"`
	Items               []RiskEvidenceItem `json:"items"`
}

type RiskEvidenceItem struct {
	Kind   string `json:"kind"`
	Value  string `json:"value,omitempty"`
	UserID int64  `json:"user_id,omitempty"`
	Email  string `json:"email,omitempty"`
}

func newRiskReviewEvidence(now time.Time) *RiskReviewEvidence {
	return &RiskReviewEvidence{Version: 1, CapturedAt: now, Rules: make([]RiskEvidenceRule, 0)}
}

func decodeRiskReviewEvidence(raw []byte) (*RiskReviewEvidence, error) {
	var evidence RiskReviewEvidence
	if len(raw) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		return nil, err
	}
	if evidence.Version == 0 {
		return nil, nil
	}
	return &evidence, nil
}

func riskAssociationItems(signals checkinAssociationSignals) []RiskEvidenceItem {
	items := make([]RiskEvidenceItem, 0)
	for _, kind := range []string{"registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip", "ip", "browser"} {
		values := make([]string, 0, len(signals[kind]))
		for value := range signals[kind] {
			values = append(values, value)
		}
		sort.Strings(values)
		for _, value := range values {
			items = append(items, RiskEvidenceItem{Kind: kind, Value: value})
		}
	}
	return items
}

type riskEvidencePeerDetails struct {
	UserID        int64
	Email         string
	InviterID     int64
	InviterEmail  string
	UserInviterID int64
}

func (p riskEvidencePeerDetails) invitationItems(userID int64) []RiskEvidenceItem {
	items := make([]RiskEvidenceItem, 0, 3)
	if p.UserInviterID == p.UserID && p.UserID != userID {
		items = append(items, RiskEvidenceItem{Kind: "invited_by"})
	}
	if p.InviterID == userID && p.UserID != userID {
		items = append(items, RiskEvidenceItem{Kind: "invited_user"})
	}
	if p.InviterID > 0 && p.InviterID == p.UserInviterID && p.InviterID != p.UserID && p.InviterID != userID {
		items = append(items, RiskEvidenceItem{Kind: "common_inviter", UserID: p.InviterID, Email: p.InviterEmail})
	}
	return items
}

// Fetch metadata only for matched peers, using one query for the entire review.
func loadRiskEvidencePeerDetails(ctx context.Context, q checkinAssociationQuerier, userID int64, peerIDs []int64) (map[int64]riskEvidencePeerDetails, error) {
	peers := make(map[int64]riskEvidencePeerDetails, len(peerIDs))
	if len(peerIDs) == 0 {
		return peers, nil
	}
	args := []any{userID}
	placeholders := make([]string, 0, len(peerIDs))
	for _, id := range peerIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	rows, err := q.QueryContext(ctx, `SELECT u.id,COALESCE(u.email,''),COALESCE(theirs.inviter_id,0),COALESCE(inviter.email,''),COALESCE(mine.inviter_id,0)
 FROM users u LEFT JOIN user_affiliates theirs ON theirs.user_id=u.id
 LEFT JOIN users inviter ON inviter.id=theirs.inviter_id
 LEFT JOIN user_affiliates mine ON mine.user_id=$1
 WHERE u.id IN (`+strings.Join(placeholders, ",")+`) ORDER BY u.id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var peer riskEvidencePeerDetails
		if err := rows.Scan(&peer.UserID, &peer.Email, &peer.InviterID, &peer.InviterEmail, &peer.UserInviterID); err != nil {
			return nil, err
		}
		peers[peer.UserID] = peer
	}
	return peers, rows.Err()
}
