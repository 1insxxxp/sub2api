//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPublicGatewayErrorRulesMigration(t *testing.T) {
	raw, err := FS.ReadFile("298_public_gateway_error_recent_rules.sql")
	require.NoError(t, err)
	var db *sql.DB
	if dsn := os.Getenv("PUBLIC_GATEWAY_RULES_TEST_DSN"); dsn != "" {
		db, err = sql.Open("postgres", dsn)
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })
	} else {
		db = startMigration175Postgres(t)
	}
	for _, tc := range []struct {
		name      string
		count     int
		duplicate bool
		anchors   bool
		priority  int
		invalid   string
		missing   bool
		wantAdded int
	}{
		{name: "append to existing 35", count: 35, priority: 350, wantAdded: 8},
		{name: "preserve disabled existing ID", count: 35, duplicate: true, priority: 350, wantAdded: 7},
		{name: "insert specific rules before broad legacy rules", count: 2, anchors: true, wantAdded: 8},
		{name: "empty rules", wantAdded: 8},
		{name: "full configuration", count: 100},
		{name: "insufficient rule capacity", count: 99},
		{name: "priority at maximum", count: 1, priority: 1000000},
		{name: "priority would overflow", count: 1, priority: 2147483647},
		{name: "invalid JSON", invalid: "{broken"},
		{name: "non-object JSON", invalid: "[]"},
		{name: "non-array rules", invalid: `{"rules":{}}`},
		{name: "missing configuration", missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			tx, err := db.BeginTx(ctx, nil)
			require.NoError(t, err)
			defer func() { _ = tx.Rollback() }()
			_, err = tx.ExecContext(ctx, `SET LOCAL search_path TO pg_temp;
CREATE TEMP TABLE settings (key TEXT PRIMARY KEY, value TEXT, updated_at TIMESTAMPTZ);
INSERT INTO settings VALUES ('unrelated_setting', 'keep', '2026-11-01 00:00:00+00');`)
			require.NoError(t, err)
			rules := make([]map[string]any, 0, tc.count)
			for i := range tc.count {
				rules = append(rules, map[string]any{
					"id": fmt.Sprintf("custom_%d", i), "name": "original", "enabled": false,
					"priority": tc.priority, "upstream_statuses": []int{429}, "pattern": "original",
					"status": 409, "code": "custom_error", "message": "自定义提示",
				})
			}
			if tc.anchors {
				rules = []map[string]any{
					{
						"id": "service_unavailable", "name": "旧账号错误规则", "enabled": true,
						"priority": 10, "upstream_statuses": []int{400}, "pattern": "service disabled",
						"status": 502, "code": "service_unavailable", "message": "旧账号提示",
					},
					{
						"id": "upstream_insufficient_balance", "name": "旧余额错误规则", "enabled": true,
						"priority": 20, "upstream_statuses": []int{403}, "pattern": "insufficient",
						"status": 502, "code": "upstream_insufficient_balance", "message": "旧余额提示",
					},
				}
			}
			if tc.duplicate {
				rules[0]["id"] = "upstream_resource_exhausted"
			}
			doc := map[string]any{
				"rules": rules, "fallback": map[string]any{"status": 503, "code": "custom", "message": "保留默认提示"},
				"bad_request_fallback": map[string]any{"status": 400, "code": "custom_input", "message": "保留参数提示"},
				"future_setting":       "keep",
			}
			data, err := json.Marshal(doc)
			require.NoError(t, err)
			before := string(data)
			if tc.invalid != "" {
				before = tc.invalid
			}
			if !tc.missing {
				_, err = tx.ExecContext(ctx, `INSERT INTO settings VALUES ('public_gateway_error_settings', $1, '2026-11-01 00:00:00+00')`, before)
				require.NoError(t, err)
			}
			_, err = tx.ExecContext(ctx, string(raw))
			require.NoError(t, err)
			if tc.missing {
				var count int
				require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM settings`).Scan(&count))
				require.Equal(t, 1, count)
				return
			}
			var after string
			var changed time.Time
			require.NoError(t, tx.QueryRowContext(ctx, `SELECT value, updated_at FROM settings WHERE key='public_gateway_error_settings'`).Scan(&after, &changed))
			if tc.wantAdded == 0 {
				require.Equal(t, before, after)
				require.Equal(t, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), changed.UTC())
			} else {
				var original, result map[string]json.RawMessage
				require.NoError(t, json.Unmarshal([]byte(before), &original))
				require.NoError(t, json.Unmarshal([]byte(after), &result))
				var oldRules, newRules []json.RawMessage
				require.NoError(t, json.Unmarshal(original["rules"], &oldRules))
				require.NoError(t, json.Unmarshal(result["rules"], &newRules))
				require.Len(t, newRules, tc.count+tc.wantAdded)
				oldIndex := 0
				oldByID := make(map[string]json.RawMessage, len(oldRules))
				newByID := make(map[string]struct {
					index    int
					priority int
				}, len(newRules))
				for _, rule := range oldRules {
					var item struct {
						ID string `json:"id"`
					}
					require.NoError(t, json.Unmarshal(rule, &item))
					oldByID[item.ID] = rule
				}
				for i, rule := range newRules {
					var item struct {
						ID       string `json:"id"`
						Priority int    `json:"priority"`
					}
					require.NoError(t, json.Unmarshal(rule, &item))
					newByID[item.ID] = struct {
						index    int
						priority int
					}{index: i, priority: item.Priority}
					if original, exists := oldByID[item.ID]; exists {
						require.JSONEq(t, string(original), string(rule), "existing rule %s was modified", item.ID)
						require.GreaterOrEqual(t, i, oldIndex, "existing rule order changed")
						oldIndex = i + 1
					}
				}
				require.Equal(t, tc.count, oldIndexCount(newRules, oldByID), "all existing rules must remain present")
				if tc.anchors {
					accountRule := newByID["upstream_account_unavailable"]
					accountAnchor := newByID["service_unavailable"]
					require.Less(t, accountRule.index, accountAnchor.index)
					require.Equal(t, accountAnchor.priority, accountRule.priority)
					balanceRule := newByID["upstream_balance_depleted"]
					balanceAnchor := newByID["upstream_insufficient_balance"]
					require.Less(t, balanceRule.index, balanceAnchor.index)
					require.Equal(t, balanceAnchor.priority, balanceRule.priority)
				} else if !tc.duplicate {
					for _, rule := range newRules[tc.count:] {
						var added struct {
							Priority int `json:"priority"`
						}
						require.NoError(t, json.Unmarshal(rule, &added))
						require.Greater(t, added.Priority, tc.priority)
					}
				}
				delete(original, "rules")
				delete(result, "rules")
				oldJSON, err := json.Marshal(original)
				require.NoError(t, err)
				newJSON, err := json.Marshal(result)
				require.NoError(t, err)
				require.JSONEq(t, string(oldJSON), string(newJSON))
			}
			_, err = tx.ExecContext(ctx, string(raw))
			require.NoError(t, err)
			var repeated string
			var repeatedTime time.Time
			require.NoError(t, tx.QueryRowContext(ctx, `SELECT value, updated_at FROM settings WHERE key='public_gateway_error_settings'`).Scan(&repeated, &repeatedTime))
			require.Equal(t, after, repeated, "migration must be idempotent")
			require.Equal(t, changed, repeatedTime)
			var unrelated string
			require.NoError(t, tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='unrelated_setting'`).Scan(&unrelated))
			require.Equal(t, "keep", unrelated)
		})
	}
}

func oldIndexCount(rules []json.RawMessage, oldByID map[string]json.RawMessage) int {
	count := 0
	for _, rule := range rules {
		var item struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rule, &item); err == nil {
			if _, exists := oldByID[item.ID]; exists {
				count++
			}
		}
	}
	return count
}
