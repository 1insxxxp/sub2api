CREATE INDEX CONCURRENTLY IF NOT EXISTS account_risk_usage_user_bucket_idx
ON account_risk_usage_ips (user_id,bucket DESC);
