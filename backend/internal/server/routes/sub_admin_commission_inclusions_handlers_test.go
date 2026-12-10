package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSubAdminCommissionInclusionHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := repository.NewSubAdminCommissionRepository(nil, db)
	h := admin.NewSubAdminCommissionHandler(service.NewSubAdminCommissionService(repo, nil, nil))

	router := gin.New()
	role := service.RoleAdmin
	router.Use(func(c *gin.Context) {
		if role != "" {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 99})
			c.Set(string(middleware.ContextKeyUserRole), role)
		}
	})
	router.GET("/inclusions", h.ListInclusions)
	router.GET("/inclusions/status", h.ListIncludedUserIDs)
	router.POST("/inclusions", h.AddInclusion)
	router.DELETE("/inclusions/:user_id", h.RemoveInclusion)
	request := func(method, path, body string, status int) json.RawMessage {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/inclusions"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, status, rec.Code, "%s %s: %s", method, path, rec.Body)
		var envelope struct{ Data json.RawMessage }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
		return envelope.Data
	}

	for _, denied := range []string{"", "user", "sub_admin"} {
		role = denied
		status := http.StatusForbidden
		if role == "" {
			status = http.StatusUnauthorized
		}
		request("GET", "", "", status)
		request("GET", "/status?user_ids=7", "", status)
		request("POST", "", `{"user_id":7}`, status)
		request("DELETE", "/7", "", status)
	}
	role = service.RoleAdmin
	request("GET", "/status", "", http.StatusBadRequest)
	request("GET", "/status?user_ids=7,-1", "", http.StatusBadRequest)
	request("POST", "", `{"user_id":0}`, http.StatusBadRequest)
	request("DELETE", "/bad", "", http.StatusBadRequest)

	const detail = `{"id":1,"user_id":7,"user_email":"test@example.com","username":"Customer","notes":"","started_at":"2026-10-18T04:00:00Z"}`
	start := time.Date(2026, 10, 18, 4, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM sub_admin_commission_inclusions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM sub_admin_commission_inclusions.*ended_at IS NULL.*LIMIT`).WithArgs(10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "email", "username", "notes", "started_at"}).
			AddRow(1, 7, "test@example.com", "Customer", "", start))
	require.JSONEq(t, `{"items":[`+detail+`],"total":1,"page":1,"page_size":10,"pages":1}`, string(request("GET", "?page_size=10", "", http.StatusOK)))

	mock.ExpectQuery(`SELECT user_id FROM sub_admin_commission_inclusions WHERE ended_at IS NULL`).WithArgs(7, 8).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(7))
	require.JSONEq(t, `{"user_ids":[7]}`, string(request("GET", "/status?user_ids=7,8,7", "", http.StatusOK)))

	publisherLock := func() {
		mock.ExpectQuery(`FROM usage_group_rollup_state WHERE id = 1 FOR KEY SHARE`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	}
	for _, alreadyActive := range []bool{false, true} {
		mock.ExpectBegin()
		mock.ExpectQuery(`FROM users.*FOR NO KEY UPDATE`).WithArgs(7).
			WillReturnRows(sqlmock.NewRows([]string{"email", "username", "notes"}).AddRow("test@example.com", "Customer", ""))
		publisherLock()
		active := sqlmock.NewRows([]string{"id", "started_at"})
		if alreadyActive {
			active.AddRow(1, start)
		}
		mock.ExpectQuery(`SELECT id, started_at FROM sub_admin_commission_inclusions.*ended_at IS NULL`).WithArgs(7).WillReturnRows(active)
		if !alreadyActive {
			mock.ExpectQuery(`INSERT INTO sub_admin_commission_inclusions.*MAX\(ended_at\) FROM sub_admin_commission_inclusions`).WithArgs(7, 99).
				WillReturnRows(sqlmock.NewRows([]string{"id", "started_at"}).AddRow(1, start))
		}
		mock.ExpectCommit()
		require.JSONEq(t, detail, string(request("POST", "", `{"user_id":7}`, http.StatusOK)))
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`FROM users.*FOR NO KEY UPDATE`).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	publisherLock()
	mock.ExpectExec(`UPDATE sub_admin_commission_inclusions SET ended_at = GREATEST\(clock_timestamp\(\), started_at\).*ended_at IS NULL`).WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.JSONEq(t, `{"message":"success"}`, string(request("DELETE", "/7", "", http.StatusOK)))
	require.NoError(t, mock.ExpectationsWereMet())
}
