package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

var _ service.ModelRankingUsageRepository = (*usageLogRepository)(nil)

// GetModelRankingUsage aggregates billable requests across users for the
// groups already authorized by the caller. Counts never leave the service layer.
func (r *usageLogRepository) GetModelRankingUsage(ctx context.Context, startTime, endTime time.Time, groupIDs []int64) ([]service.ModelRankingUsage, error) {
	if len(groupIDs) == 0 {
		return []service.ModelRankingUsage{}, nil
	}
	rows, err := r.sql.QueryContext(ctx, `
		SELECT
			COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')) AS model,
			ul.group_id,
			COALESCE(g.name, '') AS group_name,
			COUNT(*) AS requests
		FROM usage_logs ul
		LEFT JOIN groups g ON g.id = ul.group_id
		WHERE ul.created_at >= $1
		  AND ul.created_at < $2
		  AND ul.group_id = ANY($3)
		  AND ul.actual_cost > 0
		  AND COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')) IS NOT NULL
		GROUP BY COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), '')), ul.group_id, g.name
		ORDER BY requests DESC, ul.group_id ASC, model ASC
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
