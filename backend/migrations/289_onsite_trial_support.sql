SET LOCAL lock_timeout = '3s';
SET LOCAL statement_timeout = '90s';

ALTER TABLE support_trial_grants DROP CONSTRAINT IF EXISTS support_trial_grants_amount_check;
ALTER TABLE support_trial_grants ADD CONSTRAINT support_trial_grants_amount_check
    CHECK (amount >= 1 AND amount <= 1000 AND amount = TRUNC(amount));

-- Preserve the bot's historical eligibility rule as permanent business evidence.
INSERT INTO support_trial_grants(user_id,amount,operator_id,redeem_code_id,legacy,granted_at)
SELECT DISTINCT ON (used_by) used_by,15,COALESCE(NULLIF(created_by,0),used_by),id,TRUE,COALESCE(used_at,created_at)
FROM redeem_codes WHERE type='admin_balance' AND status='used' AND value=15 AND used_by>0
ORDER BY used_by,id ON CONFLICT(user_id) DO NOTHING;

CREATE TABLE onsite_trial_applications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE CHECK (user_id>0),
    email VARCHAR(320) NOT NULL,
    status VARCHAR(16) NOT NULL CHECK (status IN ('pending','granted','rejected')),
    amount INTEGER NOT NULL CHECK (amount BETWEEN 1 AND 1000),
    risk_reasons JSONB NOT NULL DEFAULT '[]',
    related_accounts JSONB NOT NULL DEFAULT '[]',
    browser_hash VARCHAR(64) NOT NULL DEFAULT '',
    user_ip VARCHAR(64) NOT NULL DEFAULT '',
    reviewed_by BIGINT,
    reviewed_at TIMESTAMPTZ,
    review_reason VARCHAR(1000) NOT NULL DEFAULT '',
    granted_at TIMESTAMPTZ,
    legacy BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX onsite_trial_status_created_idx ON onsite_trial_applications(status,created_at DESC,id DESC);
CREATE INDEX onsite_trial_browser_idx ON onsite_trial_applications(browser_hash) WHERE browser_hash<>'';

INSERT INTO onsite_trial_applications(user_id,email,status,amount,granted_at,legacy,created_at)
SELECT g.user_id,COALESCE(u.email,''),'granted',g.amount::integer,g.granted_at,g.legacy,g.granted_at
FROM support_trial_grants g LEFT JOIN users u ON u.id=g.user_id;
