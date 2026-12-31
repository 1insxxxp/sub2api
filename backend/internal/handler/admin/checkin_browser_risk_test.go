//go:build unit

package admin

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestCheckinRiskActionsAcceptOptionalReason(t *testing.T) {
	for _, reason := range []string{"", `,"reason":""`, `,"reason":"   "`, `,"reason":"verified"`} {
		for _, action := range []string{"approved", "rejected", "whitelist_add", "whitelist_remove"} {
			t.Run(action+reason, func(t *testing.T) {
				db, err := sql.Open("sqlite", ":memory:")
				require.NoError(t, err)
				t.Cleanup(func() { _ = db.Close() })
				day := time.Now().In(time.FixedZone("Beijing", 8*60*60)).Format(time.DateOnly)
				hash := strings.Repeat("a", 64)
				_, err = db.Exec(`CREATE TABLE users(id BIGINT PRIMARY KEY,email TEXT,deleted_at TIMESTAMP);
 CREATE TABLE checkin_browser_whitelist(user_id BIGINT PRIMARY KEY,created_by BIGINT,reason TEXT);
 CREATE TABLE checkin_browser_reviews(user_id BIGINT,browser_hash TEXT,checkin_date TEXT,status TEXT,reviewed_at TIMESTAMP,reviewed_by BIGINT,reason TEXT);
 CREATE TABLE checkin_risk_rewards(user_id BIGINT,checkin_date TEXT,snapshot TEXT,settled_at TIMESTAMP);
 CREATE TABLE checkin_browser_audit(user_id BIGINT,browser_hash TEXT,checkin_date TEXT,action TEXT,actor_id BIGINT,reason TEXT);
 INSERT INTO users VALUES(2,'independent@example.com',NULL);`)
				require.NoError(t, err)
				_, err = db.Exec(`INSERT INTO checkin_browser_reviews(user_id,browser_hash,checkin_date,status) VALUES(2,$1,$2,'pending')`, hash, day)
				require.NoError(t, err)
				if action == "whitelist_remove" {
					_, err = db.Exec(`INSERT INTO checkin_browser_whitelist VALUES(2,77,'previous verification')`)
					require.NoError(t, err)
				}
				client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
				h := NewCheckinHandler(service.NewCheckinService(client, nil, nil))
				gin.SetMode(gin.TestMode)
				router := gin.New()
				router.Use(func(c *gin.Context) {
					c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 77})
					c.Next()
				})
				router.POST("/review", h.DecideBrowserReview)
				router.PUT("/whitelist", h.UpdateBrowserWhitelist)
				method, path := http.MethodPost, "/review"
				body := fmt.Sprintf(`{"user_id":2,"browser_hash":%q,"checkin_date":%q,"decision":%q%s}`, hash, day, action, reason)
				if strings.HasPrefix(action, "whitelist_") {
					method, path = http.MethodPut, "/whitelist"
					body = fmt.Sprintf(`{"email":"independent@example.com","enabled":%t%s}`, action == "whitelist_add", reason)
				}
				recorder := performCheckinRiskRequest(t, router, method, path, body)
				require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
				var savedReason string
				require.NoError(t, db.QueryRow(`SELECT reason FROM checkin_browser_audit WHERE action=$1`, action).Scan(&savedReason))
				if strings.Contains(reason, "verified") {
					require.Equal(t, "verified", savedReason)
				} else {
					require.Empty(t, savedReason)
				}
			})
		}
	}
}

func performCheckinRiskRequest(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}
