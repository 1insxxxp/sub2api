\set ON_ERROR_STOP on

-- Run separately from application startup, using a maintenance connection.
-- No business rows or existing indexes are changed.
SET application_name = 'sub2-admin-users-index';
SET statement_timeout = '30min';
SET lock_timeout = '500ms';
SET maintenance_work_mem = '64MB';
SET max_parallel_maintenance_workers = 0;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_index
        WHERE indexrelid = to_regclass('public.idx_usage_logs_user_created_platform_cost')
          AND NOT indisvalid
    ) THEN
        RAISE EXCEPTION 'The admin users usage index is invalid. Inspect the failed build before retrying.';
    END IF;
END $$;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_user_created_platform_cost
    ON public.usage_logs (user_id, created_at)
    INCLUDE (actual_cost, group_id, account_id)
    WHERE actual_cost > 0;

SELECT i.indisvalid, i.indisready, pg_size_pretty(pg_relation_size(i.indexrelid)) AS size,
       pg_get_indexdef(i.indexrelid) AS definition
FROM pg_index i
WHERE i.indexrelid = 'public.idx_usage_logs_user_created_platform_cost'::regclass;
