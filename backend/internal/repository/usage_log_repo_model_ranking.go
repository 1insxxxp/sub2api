package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

var _ service.ModelRankingUsageRepository = (*usageLogRepository)(nil)
var _ service.WeightedModelRankingUsageRepository = (*usageLogRepository)(nil)

// GetModelRankingUsage aggregates billable requests across users for the
// groups already authorized by the caller. Counts never leave the service layer.
func (r *usageLogRepository) GetModelRankingUsage(ctx context.Context, startTime, endTime time.Time, groupIDs []int64) ([]service.ModelRankingUsage, error) {
	if len(groupIDs) == 0 {
		return []service.ModelRankingUsage{}, nil
	}
	rows, err := r.sql.QueryContext(ctx, `
		WITH top_models AS MATERIALIZED (
			SELECT
				COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')) AS model,
				ul.group_id,
				COUNT(*) AS requests
			FROM usage_logs ul
			WHERE ul.created_at >= $1
			  AND ul.created_at < $2
			  AND ul.group_id = ANY($3)
			  AND ul.actual_cost > 0
			  AND COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')) IS NOT NULL
			GROUP BY 1, ul.group_id
			ORDER BY requests DESC, ul.group_id ASC, model ASC
			LIMIT 30
		)
		SELECT top_models.model, top_models.group_id, COALESCE(g.name, ''), top_models.requests
		FROM top_models
		LEFT JOIN groups g ON g.id = top_models.group_id
		ORDER BY top_models.requests DESC, top_models.group_id ASC, top_models.model ASC
	`, startTime, endTime, pq.Array(groupIDs))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make([]service.ModelRankingUsage, 0)
	for rows.Next() {
		var item service.ModelRankingUsage
		if err := rows.Scan(&item.Model, &item.GroupID, &item.GroupName, &item.Requests); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *usageLogRepository) GetWeightedModelRankingUsage(ctx context.Context, startTime, endTime time.Time, groupIDs []int64, family service.ModelRankingFamily, modelWeights map[string]float64) ([]service.ModelRankingUsage, error) {
	if len(groupIDs) == 0 {
		return []service.ModelRankingUsage{}, nil
	}
	if family != service.ModelRankingFamilyGemini && family != service.ModelRankingFamilyClaude {
		return nil, fmt.Errorf("invalid model ranking family")
	}
	weightsJSON, err := json.Marshal(modelWeights)
	if err != nil {
		return nil, fmt.Errorf("marshal model ranking model weights: %w", err)
	}
	// Aggregate each allowed group over its own index range. Materialize only
	// the small per-model totals so ILIKE runs once per label, not per log.
	rows, err := r.sql.QueryContext(ctx, `
		WITH billable AS MATERIALIZED (
			SELECT m.model, scope.group_id, m.requests, m.tokens
			FROM (SELECT DISTINCT unnest($3::bigint[]) AS group_id) scope
			CROSS JOIN LATERAL (
				SELECT COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')) AS model,
					COUNT(*)::bigint AS requests,
					SUM(COALESCE(ul.input_tokens, 0) + COALESCE(ul.output_tokens, 0)
						+ COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0))::bigint AS tokens
				FROM usage_logs ul
				WHERE ul.group_id = scope.group_id
				  AND ul.created_at >= $1 AND ul.created_at < $2
				  AND ul.actual_cost > 0
				GROUP BY 1
			) m
		), group_models AS (
			SELECT * FROM billable WHERE model ILIKE '%' || $4 || '%'
		), model_totals AS (
			SELECT
				model,
				SUM(requests)::bigint AS requests,
				SUM(tokens)::bigint AS tokens,
				COALESCE(NULLIF($5::jsonb ->> LOWER(model), '')::double precision, 1) AS weight
			FROM group_models
			GROUP BY model
		), representative_groups AS (
			SELECT
				gm.model,
				gm.group_id,
				ROW_NUMBER() OVER (
					PARTITION BY gm.model
					ORDER BY gm.requests + gm.tokens / 1000.0 * COALESCE(NULLIF($5::jsonb ->> LOWER(gm.model), '')::double precision, 1) DESC, gm.group_id ASC
				) AS group_rank
			FROM group_models gm
		), ranked_models AS (
			SELECT mt.model, mt.requests, mt.tokens
			FROM model_totals mt
			ORDER BY mt.requests + mt.tokens / 1000.0 * mt.weight DESC, LOWER(mt.model) ASC
			LIMIT 20
		)
		SELECT rm.model, rg.group_id, COALESCE(g.name, ''), rm.requests, rm.tokens
		FROM ranked_models rm
		JOIN representative_groups rg ON rg.model = rm.model AND rg.group_rank = 1
		LEFT JOIN groups g ON g.id = rg.group_id
		ORDER BY rm.requests + rm.tokens / 1000.0 * COALESCE(NULLIF($5::jsonb ->> LOWER(rm.model), '')::double precision, 1) DESC, LOWER(rm.model) ASC
	`, startTime, endTime, pq.Array(groupIDs), string(family), string(weightsJSON))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make([]service.ModelRankingUsage, 0, service.ModelRankingLimit)
	for rows.Next() {
		var item service.ModelRankingUsage
		if err := rows.Scan(&item.Model, &item.GroupID, &item.GroupName, &item.Requests, &item.Tokens); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
