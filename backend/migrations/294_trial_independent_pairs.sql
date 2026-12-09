-- Trial exemptions apply only to the account pairs already reviewed.
CREATE INDEX idx_users_trial_registration_ip_time
ON users (account_risk_public_ip(registration_ip),created_at)
WHERE deleted_at IS NULL;

CREATE TABLE trial_independent_pairs (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    peer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(user_id,peer_id),
    CHECK(user_id < peer_id)
);

INSERT INTO trial_independent_pairs(user_id,peer_id)
SELECT DISTINCT LEAST(a.user_id,(p->>'user_id')::bigint),GREATEST(a.user_id,(p->>'user_id')::bigint)
FROM onsite_trial_applications a
JOIN checkin_browser_whitelist w ON w.user_id=a.user_id
CROSS JOIN LATERAL jsonb_array_elements(a.related_accounts) p
JOIN users u ON u.id=(p->>'user_id')::bigint
WHERE a.user_id<>u.id AND a.updated_at<=w.created_at
ON CONFLICT DO NOTHING;
