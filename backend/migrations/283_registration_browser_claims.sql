-- Keep compact registration identities independently of expiring risk evidence.
CREATE TABLE IF NOT EXISTS account_registration_browser_claims (
    ip_address VARCHAR(64) NOT NULL,
    browser_hash VARCHAR(64) NOT NULL,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (ip_address, browser_hash)
);

INSERT INTO account_registration_browser_claims (ip_address, browser_hash, user_id, created_at)
SELECT DISTINCT ON (ip_address, browser_hash) ip_address, browser_hash, user_id, created_at
FROM account_risk_events
WHERE event_type = 'register' AND ip_address <> '' AND browser_hash <> ''
ORDER BY ip_address, browser_hash, created_at, id
ON CONFLICT (ip_address, browser_hash) DO NOTHING;
