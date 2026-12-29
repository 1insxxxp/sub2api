\set ON_ERROR_STOP on

-- Optional, run with psql outside a transaction, never on application startup.
-- Check available disk, write load, WAL and replica lag before building.
SET application_name = 'sub2-dashboard-chart-indexes';
SET statement_timeout = '30min';
SET lock_timeout = '500ms';
SET maintenance_work_mem = '64MB';
SET max_parallel_maintenance_workers = 0;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_index
        WHERE indexrelid IN (to_regclass('public.idx_usage_outcomes_dashboard_user_log'),
                             to_regclass('public.idx_usage_logs_user_dashboard_charts'))
          AND NOT (indisvalid AND indisready)
    ) THEN
        RAISE EXCEPTION 'Invalid dashboard chart index. Inspect the failed build before retrying.';
    END IF;
END $$;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_outcomes_dashboard_user_log
    ON public.usage_response_outcomes (user_id, usage_log_id)
    INCLUDE (id, disconnect_source, stream_completed, http_status, upstream_status,
             upstream_error_kind, has_text, has_tool_call, has_reasoning, has_media)
    WHERE collector_version > 0;

-- One scan path for both the model breakdown and the activity heatmap.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_user_dashboard_charts
    ON public.usage_logs (user_id, created_at)
    INCLUDE (id, requested_model, model, request_type, stream, image_output_tokens, image_count,
             input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens,
             total_cost, actual_cost, compensated_cost, account_stats_cost, account_rate_multiplier);

SELECT indisvalid, indisready, pg_size_pretty(pg_relation_size(indexrelid)) AS size,
       pg_get_indexdef(indexrelid) AS definition
FROM pg_index
WHERE indexrelid IN ('public.idx_usage_outcomes_dashboard_user_log'::regclass,
                     'public.idx_usage_logs_user_dashboard_charts'::regclass);
