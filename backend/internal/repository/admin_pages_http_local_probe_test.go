//go:build localprobe && !integration

package repository_test

import (
	"bytes"
	"database/sql"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Real handlers and database reads. Authentication, Redis, upstream probes,
// external networking, Nginx and browser rendering are intentionally excluded.
func dashboardHTTPProbeDB(t *testing.T) *sql.DB {
	t.Helper()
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
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	db.SetMaxOpenConns(4)
	return db
}

func TestUserDashboardHTTPLocal(t *testing.T) {
	db := dashboardHTTPProbeDB(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	usage := service.NewUsageService(repository.NewUsageLogRepository(client, db), nil, nil, nil)
	h := handler.NewUsageHandler(usage, nil, nil, nil, nil)
	var latest time.Time
	require.NoError(t, db.QueryRow(`SELECT MAX(created_at) FROM usage_logs`).Scan(&latest))
	end := timezone.StartOfDay(latest).AddDate(0, 0, 1)
	start := end.AddDate(0, 0, -365)
	query := url.Values{"start_date": {start.Format(time.DateOnly)}, "end_date": {end.AddDate(0, 0, -1).Format(time.DateOnly)}, "timezone": {"Asia/Shanghai"}}.Encode()
	gin.SetMode(gin.TestMode)
	// Select both samples once, outside the measured requests. Ordering by the
	// existing user/time index keeps sample selection off the wide log heap.
	rows, err := db.Query(`WITH counts AS MATERIALIZED (
		SELECT user_id, COUNT(*) AS n FROM (
			SELECT user_id FROM usage_logs WHERE created_at >= $1 AND created_at < $2
			ORDER BY user_id, created_at
		) logs GROUP BY user_id
	)
	SELECT sample.user_id, sample.n FROM (VALUES (3000), (250000)) sizes(target)
	CROSS JOIN LATERAL (
		SELECT user_id, n FROM counts ORDER BY ABS(n - sizes.target), user_id LIMIT 1
	) sample`, start, end)
	require.NoError(t, err)
	defer rows.Close()
	var samples int
	for rows.Next() {
		var userID, count int64
		require.NoError(t, rows.Scan(&userID, &count))
		samples++
		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID})
		})
		router.GET("/stats", h.DashboardStats)
		router.GET("/trend", h.DashboardTrend)
		router.GET("/models", h.DashboardModels)
		router.GET("/activity", h.DashboardActivity)
		for _, path := range []string{"/stats", "/trend", "/models", "/activity"} {
			var first []byte
			for round := range 2 {
				w := httptest.NewRecorder()
				request := httptest.NewRequest("GET", path+"?"+query, nil)
				started := time.Now()
				router.ServeHTTP(w, request)
				t.Logf("dashboard rows=%d endpoint=%s round=%d status=%d elapsed_ms=%.3f", count, path, round, w.Code, float64(time.Since(started).Microseconds())/1000)
				require.Equal(t, 200, w.Code)
				if round == 0 {
					first = w.Body.Bytes()
				} else {
					require.True(t, bytes.Equal(first, w.Body.Bytes()), "dashboard response changed: %s", path)
				}
			}
		}
	}
	require.NoError(t, rows.Err())
	require.Equal(t, 2, samples)
}

func TestAdminPagesHTTPLocal(t *testing.T) {
	db := dashboardHTTPProbeDB(t)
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
