-- Storage only. Capture remains opt-in through enable_dashboard_usage_rollups().
ALTER TABLE usage_dashboard_rollup_state ADD COLUMN IF NOT EXISTS model_ready BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE IF NOT EXISTS usage_model_hourly_rollups (
    bucket_start TIMESTAMPTZ NOT NULL,
    user_id BIGINT NOT NULL,
    api_key_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    group_id BIGINT NOT NULL,
    requested_label TEXT NOT NULL,
    upstream_label TEXT NOT NULL,
    requests BIGINT NOT NULL,
    input_tokens BIGINT NOT NULL,
    output_tokens BIGINT NOT NULL,
    cache_creation_tokens BIGINT NOT NULL,
    cache_read_tokens BIGINT NOT NULL,
    total_cost NUMERIC NOT NULL,
    actual_cost NUMERIC NOT NULL,
    net_actual_cost NUMERIC NOT NULL,
    account_cost NUMERIC NOT NULL,
    PRIMARY KEY (bucket_start, user_id, api_key_id, account_id, group_id, requested_label, upstream_label)
);
CREATE INDEX IF NOT EXISTS idx_model_rollups_user_time ON usage_model_hourly_rollups(user_id, bucket_start);
CREATE INDEX IF NOT EXISTS idx_model_rollups_key_time ON usage_model_hourly_rollups(api_key_id, bucket_start);
CREATE INDEX IF NOT EXISTS idx_model_rollups_account_time ON usage_model_hourly_rollups(account_id, bucket_start);
CREATE INDEX IF NOT EXISTS idx_model_rollups_group_time ON usage_model_hourly_rollups(group_id, bucket_start);

CREATE OR REPLACE FUNCTION capture_dashboard_usage_update()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO usage_dashboard_rollup_changes (bucket_start)
    WITH changed AS (
        SELECT o.created_at AS old_time, n.created_at AS new_time
        FROM dashboard_old_usage o FULL JOIN dashboard_new_usage n ON n.id = o.id
        WHERE ROW(o.id, o.user_id, o.api_key_id, o.account_id, o.group_id,
            o.input_tokens, o.output_tokens, o.cache_creation_tokens, o.cache_read_tokens,
            o.total_cost, o.actual_cost, o.compensated_cost, o.duration_ms, o.created_at,
            o.model, o.requested_model, o.upstream_model, o.account_stats_cost, o.account_rate_multiplier)
          IS DISTINCT FROM ROW(n.id, n.user_id, n.api_key_id, n.account_id, n.group_id,
            n.input_tokens, n.output_tokens, n.cache_creation_tokens, n.cache_read_tokens,
            n.total_cost, n.actual_cost, n.compensated_cost, n.duration_ms, n.created_at,
            n.model, n.requested_model, n.upstream_model, n.account_stats_cost, n.account_rate_multiplier)
    )
    SELECT date_bin(INTERVAL '1 hour', old_time, TIMESTAMPTZ 'epoch') FROM changed WHERE old_time IS NOT NULL
    UNION
    SELECT date_bin(INTERVAL '1 hour', new_time, TIMESTAMPTZ 'epoch') FROM changed WHERE new_time IS NOT NULL;
    RETURN NULL;
END;
$$;
