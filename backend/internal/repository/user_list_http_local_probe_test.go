//go:build localprobe && !integration

package repository_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// This probe includes the real handler, service, repository and serialization.
// Authentication and Redis concurrency are excluded. Every DB connection is read-only.
func TestAdminUsersHTTPLocal(t *testing.T) {
	if os.Getenv("SUB2API_USER_LIST_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit opt-in for the local restored-data probe")
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	first := func(keys ...string) string {
		for _, key := range keys {
			if value := os.Getenv(key); value != "" {
				return value
			}
		}
		return ""
	}
	dsn := url.URL{Scheme: "postgres", Host: "127.0.0.1:55429",
		Path: "/" + first("DATABASE_DBNAME", "DATABASE_NAME", "POSTGRES_DB"),
		User: url.UserPassword(first("DATABASE_USER", "POSTGRES_USER"), first("DATABASE_PASSWORD", "POSTGRES_PASSWORD"))}
	dsn.RawQuery = url.Values{"sslmode": {"disable"}, "connect_timeout": {"3"},
		"application_name": {"sub2-admin-users-http-local-probe"},
		"options":          {"-c default_transaction_read_only=on -c statement_timeout=60000 -c lock_timeout=100 -c max_parallel_workers_per_gather=0"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	db.SetMaxOpenConns(4)
	defer db.Close()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	users := repository.NewUserRepository(client, db)
	rates := repository.NewUserGroupRateRepository(db)
	adminService := service.NewAdminService(nil, users, nil, nil, nil, nil, nil, rates,
		nil, nil, nil, nil, nil, client, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	quotas := repository.NewUserPlatformQuotaServiceAdapter(repository.NewUserPlatformQuotaRepository(client))
	userHandler := adminhandler.NewUserHandler(adminService, nil, quotas, nil, nil, nil, nil)
	usage := repository.NewUsageLogRepository(client, db)
	dashboardHandler := adminhandler.NewDashboardHandler(service.NewDashboardService(usage, nil, nil, nil), nil)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/users", userHandler.List)
	router.POST("/quotas", userHandler.GetBatchUserPlatformQuotas)
	router.POST("/usage", dashboardHandler.GetBatchUsersUsage)
	var ids []int64
	for round := 0; round < 5; round++ {
		request := httptest.NewRequest("GET", "/users?page=1&page_size=50&sort_by=last_used_at&sort_order=desc&include_subscriptions=true", nil)
		w := httptest.NewRecorder()
		started := time.Now()
		router.ServeHTTP(w, request)
		t.Logf("users_http round=%d status=%d elapsed_ms=%.3f", round, w.Code, float64(time.Since(started).Microseconds())/1000)
		require.Equal(t, 200, w.Code)
		var response struct {
			Data struct {
				Items []struct {
					ID int64 `json:"id"`
				} `json:"items"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Len(t, response.Data.Items, 50)
		if round == 0 {
			for _, user := range response.Data.Items {
				ids = append(ids, user.ID)
			}
		}
	}
	for _, query := range []string{
		"sort_by=created_at&sort_order=desc",
		"sort_by=balance&sort_order=desc",
		"sort_by=last_used_at&sort_order=desc&status=active",
		"sort_by=last_used_at&sort_order=asc",
		"sort_by=last_used_at&sort_order=desc&search=sub2-performance-no-such-user-7d0b",
		"sort_by=usage_total&sort_order=desc",
		"sort_by=usage_gemini_total&sort_order=desc",
	} {
		request := httptest.NewRequest("GET", "/users?page=1&page_size=50&include_subscriptions=true&"+query, nil)
		w := httptest.NewRecorder()
		started := time.Now()
		router.ServeHTTP(w, request)
		t.Logf("users_http_variant query=%s status=%d elapsed_ms=%.3f", query, w.Code, float64(time.Since(started).Microseconds())/1000)
		require.Equal(t, 200, w.Code)
	}
	for _, path := range []string{"/quotas", "/usage"} {
		for round := 0; round < 3; round++ {
			payload, err := json.Marshal(map[string]any{"user_ids": ids})
			require.NoError(t, err)
			request := httptest.NewRequest("POST", path, bytes.NewReader(payload))
			request.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			started := time.Now()
			router.ServeHTTP(w, request)
			t.Logf("batch_http endpoint=%s round=%d status=%d cache=%s elapsed_ms=%.3f", path, round, w.Code,
				w.Header().Get("X-Snapshot-Cache"), float64(time.Since(started).Microseconds())/1000)
			require.Equal(t, 200, w.Code)
		}
	}
	require.NoError(t, db.PingContext(context.Background()))
}
