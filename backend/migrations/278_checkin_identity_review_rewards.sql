CREATE TABLE checkin_identity_groups (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE checkin_identity_members (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    group_id BIGINT NOT NULL REFERENCES checkin_identity_groups(id) ON DELETE CASCADE,
    reason TEXT NOT NULL,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX checkin_identity_members_group_idx ON checkin_identity_members(group_id);
CREATE TABLE checkin_risk_rewards (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    checkin_date VARCHAR(10) NOT NULL,
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMPTZ,
    PRIMARY KEY(user_id, checkin_date)
);

WITH released AS (
    UPDATE checkin_browser_reviews SET status='observed'
    WHERE status='pending' AND trigger_reason IN ('invitation_registration_ip','repeated_ip')
    RETURNING user_id,browser_hash,checkin_date
)
INSERT INTO checkin_browser_audit(user_id,browser_hash,checkin_date,action,reason)
SELECT user_id,browser_hash,checkin_date,'ip_signal_only','IP association retained as evidence without automatic reward restriction' FROM released;
