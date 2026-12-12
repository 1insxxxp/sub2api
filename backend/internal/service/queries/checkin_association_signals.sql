signals AS (
    SELECT u.id user_id,'registration_ip' kind,CAST(u.registration_ip AS TEXT) value
    FROM users u JOIN eligible e ON e.id=u.id WHERE u.created_at >= $2
    UNION ALL SELECT u.id,'login_ip',CAST(u.last_login_ip AS TEXT)
    FROM users u JOIN eligible e ON e.id=u.id WHERE u.last_login_at >= $2
    UNION ALL SELECT p.user_id,'payment_ip',CAST(p.client_ip AS TEXT)
    FROM payment_orders p JOIN eligible e ON e.id=p.user_id WHERE p.created_at >= $2
    UNION ALL SELECT p.user_id,'usage_ip',CAST(p.ip_address AS TEXT)
    FROM account_risk_usage_ips p JOIN eligible e ON e.id=p.user_id WHERE p.bucket >= $3 AND p.last_seen_at >= $3
    UNION ALL SELECT r.user_id,CASE r.event_type WHEN 'register' THEN 'registration_ip' WHEN 'login' THEN 'login_ip' ELSE 'checkin_ip' END,CAST(r.ip_address AS TEXT)
    FROM account_risk_events r JOIN eligible e ON e.id=r.user_id WHERE r.created_at >= $2
    UNION ALL SELECT r.user_id,'browser',r.browser_hash
    FROM account_risk_events r JOIN eligible e ON e.id=r.user_id WHERE r.created_at >= $2 AND r.browser_hash<>''
    UNION ALL SELECT a.user_id,'invitation',CAST(a.inviter_id AS TEXT)
    FROM user_affiliates a JOIN eligible e ON e.id=a.user_id WHERE a.inviter_id IS NOT NULL AND a.user_id<>a.inviter_id
    UNION ALL SELECT a.inviter_id,'invitation',CAST(a.user_id AS TEXT)
    FROM user_affiliates a JOIN eligible e ON e.id=a.inviter_id WHERE a.user_id<>a.inviter_id
)
