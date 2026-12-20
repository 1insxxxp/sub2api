package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/lib/pq"
)

func modelRollupSupported(f UsageLogFilters) bool {
	return f.RequestType == nil && f.Stream == nil && f.BillingType == nil && strings.TrimSpace(f.BillingMode) == "" && f.UpstreamModelMismatch == nil && f.NativeCompactionV2 == nil
}

func modelRollupQuery(start, end time.Time, f UsageLogFilters, source string, snapshot *dashboardRollupReadSnapshot) (string, []any) {
	first := start.UTC().Truncate(time.Hour)
	if first.Before(start) {
		first = first.Add(time.Hour)
	}
	last := end.UTC().Truncate(time.Hour)
	if snapshot.boundary.Before(last) {
		last = snapshot.boundary
	}
	if !first.Before(last) {
		return "", nil
	}
	args := []any{start, end, first, last, pq.Array(snapshot.dirty)}
	raw := `ul.user_id, ul.api_key_id, ul.account_id, ul.group_id,
		` + resolveModelDimensionExpressionWithAlias("requested", "ul") + ` AS requested_label,
		` + resolveModelDimensionExpressionWithAlias("upstream", "ul") + ` AS upstream_label,
		1::bigint AS requests, ul.input_tokens::bigint, ul.output_tokens::bigint,
		ul.cache_creation_tokens::bigint, ul.cache_read_tokens::bigint,
		ul.total_cost, ul.actual_cost, GREATEST(ul.actual_cost - ul.compensated_cost, 0) AS net_actual_cost,
		COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1) AS account_cost`
	query := `WITH source AS NOT MATERIALIZED (
		SELECT user_id, api_key_id, account_id, NULLIF(group_id, 0) AS group_id, requested_label, upstream_label,
		requests, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_cost, actual_cost, net_actual_cost, account_cost
		FROM usage_model_hourly_rollups WHERE bucket_start >= $3 AND bucket_start < $4 AND NOT (bucket_start = ANY($5::timestamptz[]))
		UNION ALL SELECT ` + raw + ` FROM usage_logs ul WHERE ul.created_at >= $1 AND ul.created_at < $3
		UNION ALL SELECT ` + raw + ` FROM usage_logs ul WHERE ul.created_at >= $4 AND ul.created_at < $2
		UNION ALL SELECT ` + raw + ` FROM unnest($5::timestamptz[]) AS d(bucket_start)
		JOIN usage_logs ul ON ul.created_at >= d.bucket_start AND ul.created_at < d.bucket_start + INTERVAL '1 hour'
		WHERE ul.created_at >= $3 AND ul.created_at < $4
	) SELECT `
	label := "requested_label"
	switch usagestats.NormalizeModelSource(source) {
	case usagestats.ModelSourceUpstream:
		label = "upstream_label"
	case usagestats.ModelSourceMapping:
		label = "(requested_label || ' -> ' || upstream_label)"
	}
	query += label + ` AS model, SUM(requests), COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0),
		COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(cache_read_tokens),0),
		COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens),0),
		COALESCE(SUM(total_cost),0), COALESCE(SUM(actual_cost),0), COALESCE(SUM(net_actual_cost),0), COALESCE(SUM(account_cost),0)
		FROM source WHERE TRUE`
	for _, scope := range []struct {
		column string
		value  int64
	}{{"user_id", f.UserID}, {"api_key_id", f.APIKeyID}, {"account_id", f.AccountID}, {"group_id", f.GroupID}} {
		if scope.value > 0 {
			args = append(args, scope.value)
			query += fmt.Sprintf(" AND %s = $%d", scope.column, len(args))
		}
	}
	if strings.TrimSpace(f.Model) != "" {
		args = append(args, f.Model)
		query += fmt.Sprintf(" AND %s = $%d", label, len(args))
	}
	return query + " GROUP BY " + label + " ORDER BY 7 DESC, model ASC", args
}

func (r *usageLogRepository) readModelRollup(ctx context.Context, start, end time.Time, f UsageLogFilters, source string) ([]ModelStat, bool, error) {
	var ready bool
	if err := scanSingleRow(ctx, r.sql, `SELECT enabled AND ready AND model_ready FROM usage_dashboard_rollup_state WHERE id = 1`, nil, &ready); err != nil {
		return nil, true, err
	}
	if !ready {
		return nil, false, nil
	}
	query, args := modelRollupQuery(start, end, f, source, r.dashboardReadSnapshot)
	if query == "" {
		return nil, false, nil
	}
	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = rows.Close() }()
	result, err := scanModelStatsRows(rows)
	if err == nil {
		err = rows.Close()
	}
	if err != nil {
		return nil, true, err
	}
	return result, true, nil
}
