//go:build unit && integration

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationConcurrentAward(t *testing.T) {
	for _, scenario := range []string{"browser_ip", "browser_invitation", "ip_invitation", "shared_ip_only", "six_shared_ips"} {
		t.Run(scenario, func(t *testing.T) {
			dsn := os.Getenv("SUB2API_TEST_POSTGRES_DSN")
			if dsn == "" {
				t.Skip("requires isolated PostgreSQL test database")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			admin, err := sql.Open("postgres", dsn)
			require.NoError(t, err)
			defer admin.Close()
			schema := fmt.Sprintf("test_association_award_%d", time.Now().UnixNano())
			_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema)
			require.NoError(t, err)
			defer admin.Exec("DROP SCHEMA " + schema + " CASCADE")
			db, err := sql.Open("postgres", dsn+" search_path="+schema)
			require.NoError(t, err)
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			defer client.Close()
			require.NoError(t, client.Schema.Create(ctx))
			_, err = db.ExecContext(ctx, "CREATE TABLE user_affiliates(user_id BIGINT PRIMARY KEY,inviter_id BIGINT)")
			require.NoError(t, err)
			for _, file := range []string{"272_checkin_browser_risk.sql", "273_account_risk_events.sql", "276_checkin_strict_risk.sql", "278_checkin_identity_review_rewards.sql", "280_checkin_association_threshold.sql", "281_account_risk_public_ip_safe_parse.sql", "282_checkin_association_usage_index_notx.sql", "291_checkin_review_evidence.sql"} {
				data, e := os.ReadFile("../../migrations/" + file)
				require.NoError(t, e)
				_, e = db.ExecContext(ctx, string(data))
				require.NoError(t, e)
			}
			repo := &strictAwardTestRepository{checkinSettingRepoStub: newCheckinSettingRepoStub(), client: client}
			config := CheckinConfig{Enabled: true, Tiers: []CheckinRewardTier{{Amount: 1, Probability: 100}}}
			setCheckinConfig(t, repo.checkinSettingRepoStub, config)
			data, err := json.Marshal(config)
			require.NoError(t, err)
			repo.values[SettingKeyCheckinRewardConfig] = string(data)
			repo.values[SettingKeyCheckinEnabled] = "true"
			repo.values[SettingKeyCheckinMinTotalUsageUSD] = "0"
			repo.values[SettingKeyCheckinMinTotalRechargeUSD] = "0"
			repo.values[checkinModeKey] = "enforce"
			repo.values[associationThresholdKey] = "2"
			if scenario == "ip_invitation" {
				repo.values[associationRequireBrowserKey] = "false"
			}
			svc := NewCheckinService(client, nil, nil)
			svc.SetSettingRepository(repo)
			svc.rewardRoll = func() float64 { return 0 }
			first := createCheckinTestUser(t, ctx, client, "first@example.org", 0)
			second := createCheckinTestUser(t, ctx, client, "second@example.org", 0)
			if scenario == "browser_invitation" || scenario == "ip_invitation" {
				_, err = db.ExecContext(ctx, `INSERT INTO user_affiliates VALUES($1,$2)`, second.ID, first.ID)
				require.NoError(t, err)
			}
			ids := []int64{first.ID, second.ID}
			browsers := make([]CheckinBrowser, 2)
			for i, id := range ids {
				hash := fmt.Sprintf("browser-%d", id)
				if scenario == "browser_ip" || scenario == "browser_invitation" {
					hash = "shared-browser"
				}
				ip := "8.8.8.8"
				if scenario == "browser_invitation" && i == 1 {
					ip = "9.9.9.9"
				}
				browsers[i] = CheckinBrowser{Hash: hash, IP: ip, CookiePresent: true}
			}
			if scenario == "six_shared_ips" {
				repo.values[associationThresholdKey] = "6"
				for _, ip := range []string{"8.8.4.4", "1.1.1.1", "1.0.0.1", "9.9.9.9", "208.67.222.222"} {
					_, err = db.ExecContext(ctx, `INSERT INTO account_risk_events(user_id,event_type,ip_address) VALUES($1,'login',$3),($2,'login',$3)`, first.ID, second.ID, ip)
					require.NoError(t, err)
				}
			}
			start := make(chan struct{})
			errs := make([]error, 2)
			var wg sync.WaitGroup
			for i, id := range ids {
				wg.Add(1)
				go func(i int, id int64) {
					defer wg.Done()
					<-start
					_, errs[i] = svc.CheckinWithBrowser(ctx, id, browsers[i])
				}(i, id)
			}
			close(start)
			wg.Wait()
			held := -1
			for i, e := range errs {
				if e != nil {
					require.ErrorContains(t, e, "本次签到需要审核")
					require.Equal(t, -1, held)
					held = i
				}
			}
			count, err := client.UserCheckin.Query().Count(ctx)
			require.NoError(t, err)
			if scenario == "shared_ip_only" {
				require.Equal(t, 2, count)
				require.Equal(t, -1, held)
				return
			}
			require.Equal(t, 1, count)
			require.NotEqual(t, -1, held)
			day, _ := svc.currentBeijingDay()
			var reward float64
			require.NoError(t, db.QueryRowContext(ctx, `SELECT (snapshot->'Calculation'->>'TotalReward')::float8 FROM checkin_risk_rewards WHERE user_id=$1 AND checkin_date=$2`, ids[held], day).Scan(&reward))
			require.Positive(t, reward)
			require.NoError(t, svc.DecideCheckinBrowserReview(ctx, ids[held], browsers[held].Hash, day, "approved", first.ID, "verified independent user"))
			user, err := client.User.Get(ctx, ids[held])
			require.NoError(t, err)
			require.Equal(t, reward, user.Balance)
			require.Error(t, svc.DecideCheckinBrowserReview(ctx, ids[held], browsers[held].Hash, day, "approved", first.ID, "duplicate"))
			user, err = client.User.Get(ctx, ids[held])
			require.NoError(t, err)
			require.Equal(t, reward, user.Balance)
		})
	}
}
