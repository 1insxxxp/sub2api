-- Capture is installed explicitly by the opt-in builder. Applying this migration
-- alone does not add work to usage_logs writes.
CREATE TABLE IF NOT EXISTS usage_dashboard_rollup_state (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ready BOOLEAN NOT NULL DEFAULT FALSE,
    closed_before TIMESTAMPTZ NOT NULL DEFAULT 'epoch',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO usage_dashboard_rollup_state (id) VALUES (1) ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS usage_dashboard_hourly_rollups (
    bucket_start TIMESTAMPTZ NOT NULL,
    user_id BIGINT NOT NULL,
    api_key_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    group_id BIGINT NOT NULL,
    billable BOOLEAN NOT NULL,
    requests BIGINT NOT NULL,
    input_tokens BIGINT NOT NULL,
    output_tokens BIGINT NOT NULL,
    cache_creation_tokens BIGINT NOT NULL,
    cache_read_tokens BIGINT NOT NULL,
    total_cost NUMERIC NOT NULL,
    actual_cost NUMERIC NOT NULL,
    net_actual_cost NUMERIC NOT NULL,
    duration_sum BIGINT NOT NULL,
    duration_count BIGINT NOT NULL,
    PRIMARY KEY (bucket_start, user_id, api_key_id, account_id, group_id, billable)
);
CREATE INDEX IF NOT EXISTS idx_dashboard_rollups_user_time
    ON usage_dashboard_hourly_rollups (user_id, bucket_start);
CREATE INDEX IF NOT EXISTS idx_dashboard_rollups_key_time
    ON usage_dashboard_hourly_rollups (api_key_id, bucket_start);

-- Append-only capture avoids making concurrent billing writes contend on a
-- singleton watermark. Builders consume visible rows in a repeatable-read
-- transaction, including transactions that commit out of event-ID order.
CREATE TABLE IF NOT EXISTS usage_dashboard_rollup_changes (
    id BIGSERIAL PRIMARY KEY,
    bucket_start TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_dashboard_rollup_changes_time
    ON usage_dashboard_rollup_changes (bucket_start);

CREATE OR REPLACE FUNCTION capture_dashboard_usage_insert()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO usage_dashboard_rollup_changes (bucket_start)
    SELECT DISTINCT date_bin(INTERVAL '1 hour', created_at, TIMESTAMPTZ 'epoch')
    FROM dashboard_inserted_usage;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION capture_dashboard_usage_delete()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO usage_dashboard_rollup_changes (bucket_start)
    SELECT DISTINCT date_bin(INTERVAL '1 hour', created_at, TIMESTAMPTZ 'epoch')
    FROM dashboard_deleted_usage;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION capture_dashboard_usage_update()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO usage_dashboard_rollup_changes (bucket_start)
    WITH changed AS (
        SELECT o.created_at AS old_time, n.created_at AS new_time
        FROM dashboard_old_usage o FULL JOIN dashboard_new_usage n ON n.id = o.id
        WHERE ROW(o.id, o.user_id, o.api_key_id, o.account_id, o.group_id,
            o.input_tokens, o.output_tokens, o.cache_creation_tokens, o.cache_read_tokens,
            o.total_cost, o.actual_cost, o.compensated_cost, o.duration_ms, o.created_at)
          IS DISTINCT FROM ROW(n.id, n.user_id, n.api_key_id, n.account_id, n.group_id,
            n.input_tokens, n.output_tokens, n.cache_creation_tokens, n.cache_read_tokens,
            n.total_cost, n.actual_cost, n.compensated_cost, n.duration_ms, n.created_at)
    )
    SELECT date_bin(INTERVAL '1 hour', old_time, TIMESTAMPTZ 'epoch') FROM changed WHERE old_time IS NOT NULL
    UNION
    SELECT date_bin(INTERVAL '1 hour', new_time, TIMESTAMPTZ 'epoch') FROM changed WHERE new_time IS NOT NULL;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION capture_dashboard_usage_truncate()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    UPDATE usage_dashboard_rollup_state SET ready = FALSE, updated_at = NOW() WHERE id = 1;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION enable_dashboard_usage_rollups()
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM usage_dashboard_rollup_state WHERE id = 1 AND enabled) THEN
        RETURN;
    END IF;
    -- Drain pre-capture writers before installing capture. The caller supplies
    -- a short lock_timeout and retries on a later background cycle.
    LOCK TABLE usage_logs IN SHARE ROW EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM usage_dashboard_rollup_state WHERE id = 1 AND enabled) THEN
        RETURN;
    END IF;
    CREATE TRIGGER dashboard_usage_insert_capture AFTER INSERT ON usage_logs
        REFERENCING NEW TABLE AS dashboard_inserted_usage
        FOR EACH STATEMENT EXECUTE FUNCTION capture_dashboard_usage_insert();
    CREATE TRIGGER dashboard_usage_update_capture AFTER UPDATE ON usage_logs
        REFERENCING OLD TABLE AS dashboard_old_usage NEW TABLE AS dashboard_new_usage
        FOR EACH STATEMENT EXECUTE FUNCTION capture_dashboard_usage_update();
    CREATE TRIGGER dashboard_usage_delete_capture AFTER DELETE ON usage_logs
        REFERENCING OLD TABLE AS dashboard_deleted_usage
        FOR EACH STATEMENT EXECUTE FUNCTION capture_dashboard_usage_delete();
    CREATE TRIGGER dashboard_usage_truncate_capture AFTER TRUNCATE ON usage_logs
        FOR EACH STATEMENT EXECUTE FUNCTION capture_dashboard_usage_truncate();
    UPDATE usage_dashboard_rollup_state
    SET enabled = TRUE, ready = FALSE, updated_at = NOW() WHERE id = 1;
END;
$$;

CREATE OR REPLACE FUNCTION disable_dashboard_usage_rollups()
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    LOCK TABLE usage_logs IN SHARE ROW EXCLUSIVE MODE;
    DROP TRIGGER IF EXISTS dashboard_usage_insert_capture ON usage_logs;
    DROP TRIGGER IF EXISTS dashboard_usage_update_capture ON usage_logs;
    DROP TRIGGER IF EXISTS dashboard_usage_delete_capture ON usage_logs;
    DROP TRIGGER IF EXISTS dashboard_usage_truncate_capture ON usage_logs;
    UPDATE usage_dashboard_rollup_state
    SET enabled = FALSE, ready = FALSE, updated_at = NOW() WHERE id = 1;
    DELETE FROM usage_dashboard_rollup_changes;
END;
$$;
