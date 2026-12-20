\set ON_ERROR_STOP on

-- Optional maintenance operation. Never run as an application migration.
-- Measure read benefit, storage, WAL and write overhead before production use.
SET application_name = 'sub2-dashboard-read-index';
SET statement_timeout = '30min';
SET lock_timeout = '500ms';
SET maintenance_work_mem = '64MB';
SET max_parallel_maintenance_workers = 0;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_index
        WHERE indexrelid = to_regclass('public.idx_usage_logs_user_dashboard_read')
          AND NOT indisvalid
    ) THEN
        RAISE EXCEPTION 'Dashboard read index is invalid. Inspect the failed build before retrying.';
    END IF;
END $$;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_user_dashboard_read
    ON public.usage_logs (user_id, created_at)
    INCLUDE (input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens,
             total_cost, actual_cost, compensated_cost, duration_ms, group_id, account_id,
             id, request_type, stream);

SELECT i.indisvalid, i.indisready, pg_size_pretty(pg_relation_size(i.indexrelid)) AS size,
       pg_get_indexdef(i.indexrelid) AS definition
FROM pg_index i
WHERE i.indexrelid = 'public.idx_usage_logs_user_dashboard_read'::regclass;
