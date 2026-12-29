-- Keep rolling leaderboards off the wide usage log heap. Only paid requests
-- with a group participate, including when the requested name falls back to model.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_model_ranking
    ON usage_logs (group_id, created_at)
    INCLUDE (requested_model, model, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens)
    WHERE group_id IS NOT NULL AND actual_cost > 0;
