//go:build unit

package service

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestAccountRiskConfigDefaultsAndUpdates(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	got, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, AccountRiskConfig{CheckinMode: "observe", RegistrationMode: "observe", RegistrationIdentityLimitEnabled: true, WindowMinutes: 5, ChallengeCount: 3, CooldownCount: 6, CooldownMinutes: 15, AssociationThreshold: 6, AssociationRequireBrowser: false}, got)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	got.CheckinMode = "enforce"
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, got))
	stored, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, got, stored)
	got.RegistrationIdentityLimitEnabled = false
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, got))
	stored, err = ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.False(t, stored.RegistrationIdentityLimitEnabled)
	got.CooldownCount = 1
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, got))
}

func TestAccountRiskAssociationSettings(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	cfg, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	for threshold := 1; threshold <= 100; threshold++ {
		for _, browser := range []bool{false, true} {
			cfg.AssociationThreshold, cfg.AssociationRequireBrowser = threshold, browser
			require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
			stored, err := ReadAccountRiskConfig(ctx, repo)
			require.NoError(t, err)
			require.Equal(t, cfg, stored)
			require.Equal(t, strconv.Itoa(threshold), repo.values["account_risk_checkin_association_threshold_v2"])
			require.Equal(t, strconv.Itoa(min(threshold, 3)), repo.values[associationThresholdKey])
		}
	}
	for _, invalid := range []int{0, 101} {
		cfg.AssociationThreshold = invalid
		require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	}
	repo.values[associationRequireBrowserKey] = "invalid"
	_, err = ReadAccountRiskConfig(ctx, repo)
	require.Error(t, err)
}

func TestAccountRiskAssociationThresholdCompatibility(t *testing.T) {
	const canonicalKey = "account_risk_checkin_association_threshold_v2"
	for _, tc := range []struct {
		name    string
		values  map[string]string
		want    int
		wantErr bool
	}{
		{name: "defaults", want: 6},
		{name: "legacy fallback", values: map[string]string{associationThresholdKey: "2"}, want: 2},
		{name: "canonical only", values: map[string]string{canonicalKey: "6"}, want: 6},
		{name: "canonical wins", values: map[string]string{canonicalKey: "6", associationThresholdKey: "3"}, want: 6},
		{name: "legacy writer cannot change canonical", values: map[string]string{canonicalKey: "6", associationThresholdKey: "1"}, want: 6},
		{name: "obsolete malformed legacy ignored", values: map[string]string{canonicalKey: "6", associationThresholdKey: "invalid"}, want: 6},
		{name: "malformed canonical fails closed", values: map[string]string{canonicalKey: "invalid", associationThresholdKey: "2"}, wantErr: true},
		{name: "empty canonical fails closed", values: map[string]string{canonicalKey: "", associationThresholdKey: "2"}, wantErr: true},
		{name: "zero canonical fails closed", values: map[string]string{canonicalKey: "0", associationThresholdKey: "2"}, wantErr: true},
		{name: "out of range canonical fails closed", values: map[string]string{canonicalKey: "101", associationThresholdKey: "2"}, wantErr: true},
		{name: "invalid legacy fallback", values: map[string]string{associationThresholdKey: "invalid"}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := newCheckinSettingRepoStub()
			repo.values = tc.values
			cfg, err := ReadAccountRiskConfig(ctx, repo)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, cfg.AssociationThreshold)
			}

			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			rows := sqlmock.NewRows([]string{"key", "value"})
			for key, value := range tc.values {
				rows.AddRow(key, value)
			}
			mock.ExpectQuery(`SELECT key,value FROM settings WHERE key=ANY\(\$1::text\[\]\)`).
				WithArgs(pq.Array(accountRiskConfigKeys())).WillReturnRows(rows).RowsWillBeClosed()
			cfg, err = ReadAccountRiskConfigWithExecutor(ctx, db)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, cfg.AssociationThreshold)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAccountRiskStrictModeOnlyAppliesToCheckin(t *testing.T) {
	ctx := context.Background()
	repo := newCheckinSettingRepoStub()
	cfg, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	svc := NewCheckinService(nil, nil, nil)
	svc.SetSettingRepository(repo)
	cfg.CheckinMode = "strict"
	require.NoError(t, svc.UpdateAccountRiskConfig(ctx, cfg))
	stored, err := ReadAccountRiskConfig(ctx, repo)
	require.NoError(t, err)
	require.Equal(t, cfg, stored)
	cfg.RegistrationMode = "strict"
	require.Error(t, svc.UpdateAccountRiskConfig(ctx, cfg))
}

func TestReadAccountRiskConfigWithExecutorUsesTransaction(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values map[string]string
	}{
		{name: "defaults"},
		{name: "all overrides", values: map[string]string{
			checkinModeKey: "strict", registrationModeKey: "enforce", registrationIdentityLimitKey: "false",
			windowMinutesKey: "30", challengeCountKey: "4", cooldownCountKey: "9", cooldownMinutesKey: "60",
			associationThresholdKey: "3", associationRequireBrowserKey: "false",
		}},
		{name: "invalid identity flag", values: map[string]string{registrationIdentityLimitKey: "invalid"}},
		{name: "invalid browser flag", values: map[string]string{associationRequireBrowserKey: "invalid"}},
		{name: "invalid number", values: map[string]string{windowMinutesKey: "invalid"}},
		{name: "invalid mode", values: map[string]string{checkinModeKey: "invalid"}},
		{name: "invalid threshold", values: map[string]string{associationThresholdKey: "101"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			db.SetMaxOpenConns(1)
			mock.ExpectBegin()
			tx, err := db.BeginTx(ctx, nil)
			require.NoError(t, err)
			t.Cleanup(func() { _ = tx.Rollback() })
			rows := sqlmock.NewRows([]string{"key", "value"})
			for key, value := range tc.values {
				rows.AddRow(key, value)
			}
			mock.ExpectQuery(`SELECT key,value FROM settings WHERE key=ANY\(\$1::text\[\]\)`).
				WithArgs(pq.Array(accountRiskConfigKeys())).WillReturnRows(rows).RowsWillBeClosed()
			mock.ExpectRollback()
			got, gotErr := ReadAccountRiskConfigWithExecutor(ctx, tx)
			repo := newCheckinSettingRepoStub()
			repo.values = tc.values
			want, wantErr := ReadAccountRiskConfig(ctx, repo)
			require.Equal(t, want, got)
			if wantErr == nil {
				require.NoError(t, gotErr)
			} else {
				require.EqualError(t, gotErr, wantErr.Error())
			}
			require.NoError(t, tx.Rollback())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestReadAccountRiskConfigWithExecutorReadErrors(t *testing.T) {
	readErr := errors.New("settings read failed")
	for _, tc := range []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
	}{
		{name: "query", queryErr: readErr},
		{name: "iteration", rows: sqlmock.NewRows([]string{"key", "value"}).AddRow(checkinModeKey, "strict").RowError(0, readErr)},
		{name: "scan", rows: sqlmock.NewRows([]string{"key", "value"}).AddRow(checkinModeKey, nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			query := mock.ExpectQuery(`SELECT key,value FROM settings WHERE key=ANY\(\$1::text\[\]\)`).
				WithArgs(pq.Array(accountRiskConfigKeys()))
			if tc.queryErr != nil {
				query.WillReturnError(tc.queryErr)
			} else {
				query.WillReturnRows(tc.rows).RowsWillBeClosed()
			}
			cfg, err := ReadAccountRiskConfigWithExecutor(context.Background(), db)
			require.Error(t, err)
			if tc.name != "scan" {
				require.ErrorIs(t, err, readErr)
			}
			require.Equal(t, defaultAccountRiskConfig(), cfg)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
