//go:build localprobe && !integration

package repository_test

import (
	"database/sql"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Real handlers and database reads. Authentication, Redis, upstream probes,
// external networking, Nginx and browser rendering are intentionally excluded.
func TestAdminPagesHTTPLocal(t *testing.T) {
	if os.Getenv("SUB2API_ADMIN_PERFORMANCE_LOCAL_PROBE") != "1" {
		t.Skip("requires local probe opt-in")
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	require.NoError(t, timezone.Init("Asia/Shanghai"))
	first := func(names ...string) string {
		for _, name := range names {
			if value := os.Getenv(name); value != "" {
				return value
			}
		}
		return ""
	}
	dsn := url.URL{Scheme: "postgres", Host: "127.0.0.1:55429",
		Path: "/" + first("DATABASE_DBNAME", "DATABASE_NAME", "POSTGRES_DB"),
		User: url.UserPassword(first("DATABASE_USER", "POSTGRES_USER"), first("DATABASE_PASSWORD", "POSTGRES_PASSWORD"))}
	dsn.RawQuery = url.Values{"sslmode": {"disable"}, "connect_timeout": {"3"},
		"application_name": {"sub2-admin-pages-http-probe"},
		"options":          {"-c default_transaction_read_only=on -c statement_timeout=45000 -c lock_timeout=100 -c max_parallel_workers_per_gather=0"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(4)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	groups := repository.NewGroupRepository(client, db)
	accounts := repository.NewAccountRepository(client, db, nil)
	usage := repository.NewUsageLogRepository(client, db)
	adminService := service.NewAdminService(nil, nil, repository.NewAdminGroupRepository(client, db), repository.NewAdminAccountRepository(client, db, nil), nil, nil, nil, nil,
		nil, nil, nil, nil, nil, client, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	dashboardService := service.NewDashboardService(usage, repository.NewDashboardAggregationRepository(db), nil, nil)
	dashboard := adminhandler.NewDashboardHandler(dashboardService, nil)
	groupHandler := adminhandler.NewGroupHandler(adminService, dashboardService, service.NewGroupCapacityService(accounts, groups, nil, nil, nil), nil)
	accountHandler := adminhandler.NewAccountHandler(adminService, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	ops := adminhandler.NewOpsHandler(service.NewOpsService(repository.NewOpsRepository(db), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/groups", groupHandler.List)
	router.GET("/groups/usage", groupHandler.GetUsageSummary)
	router.GET("/groups/capacity", groupHandler.GetCapacitySummary)
	router.GET("/accounts", accountHandler.List)
	router.GET("/snapshot", dashboard.GetSnapshotV2)
	router.GET("/users-trend", dashboard.GetUserUsageTrend)
	router.GET("/ranking", dashboard.GetUserSpendingRanking)
	router.GET("/ops", ops.GetDashboardSnapshotV2)
	var latest time.Time
	require.NoError(t, db.QueryRow(`SELECT MAX(created_at) FROM usage_logs`).Scan(&latest))
	end := latest.Add(time.Microsecond)
	query := url.Values{"start_time": {end.Add(-24 * time.Hour).Format(time.RFC3339Nano)}, "end_time": {end.Format(time.RFC3339Nano)}, "granularity": {"hour"}}.Encode()
	opsQuery := url.Values{"start_time": {end.Add(-time.Hour).Format(time.RFC3339Nano)}, "end_time": {end.Format(time.RFC3339Nano)}, "mode": {"raw"}}.Encode()
	for _, target := range []string{"/groups?page_size=50", "/groups/usage", "/groups/capacity", "/accounts?page_size=50&lite=true", "/snapshot?" + query, "/users-trend?" + query, "/ranking?" + query, "/ops?" + opsQuery} {
		for round := range 3 {
			w := httptest.NewRecorder()
			request := httptest.NewRequest("GET", target, nil)
			started := time.Now()
			router.ServeHTTP(w, request)
			t.Logf("admin_http endpoint=%s round=%d status=%d cache=%s elapsed_ms=%.3f", request.URL.Path, round, w.Code, w.Header().Get("X-Snapshot-Cache"), float64(time.Since(started).Microseconds())/1000)
			require.Equal(t, 200, w.Code)
		}
	}
}
