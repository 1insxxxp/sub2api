-- Cover the cumulative funded-usage query used by the check-in status endpoint.
-- Without this index, PostgreSQL may scan the entire usage log table for users
-- with a large request history before returning the check-in page.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_user_checkin_eligibility
    ON usage_logs (user_id)
    INCLUDE (actual_cost, threshold_exempt_cost);
