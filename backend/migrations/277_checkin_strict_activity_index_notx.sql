CREATE INDEX CONCURRENTLY IF NOT EXISTS account_risk_activity_ip_time_idx
    ON account_risk_events (account_risk_public_ip(ip_address), created_at, user_id)
    WHERE event_type IN ('login','checkin');
