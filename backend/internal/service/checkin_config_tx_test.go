//go:build unit

package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

type recordingCheckinSettingRepo struct {
	SettingRepository
	events *[]string
	fail   error
}

func (r *recordingCheckinSettingRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	*r.events = append(*r.events, "settings_read")
	return r.SettingRepository.GetMultiple(ctx, keys)
}

func (r *recordingCheckinSettingRepo) SetMultiple(ctx context.Context, values map[string]string) error {
	*r.events = append(*r.events, "settings_write")
	if r.fail != nil {
		return r.fail
	}
	return r.SettingRepository.SetMultiple(ctx, values)
}

type checkinCampaignTxRepoStub struct {
	SettingRepository
	client *dbent.Client
	events []string
	fail   error
	mu     sync.Mutex
}

func (r *checkinCampaignTxRepoStub) WithCheckinCampaignConfigTx(
	ctx context.Context,
	fn func(client *dbent.Client, repo SettingRepository) error,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, "tx_begin", "advisory_lock")
	txRepo := &recordingCheckinSettingRepo{SettingRepository: r.SettingRepository, events: &r.events, fail: r.fail}
	if err := fn(r.client, txRepo); err != nil {
		r.events = append(r.events, "tx_rollback")
		return err
	}
	r.events = append(r.events, "tx_commit")
	return nil
}

func newPostgresDialectCheckinClient(t *testing.T) *dbent.Client {
	t.Helper()
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestUpdateConfigUsesSharedTransactionWithoutQueryingRetiredCampaigns(t *testing.T) {
	txClient := newCheckinServiceTestClient(t)
	ctx := context.Background()
	baseRepo := newCheckinSettingRepoStub()
	txRepo := &checkinCampaignTxRepoStub{SettingRepository: baseRepo, client: txClient}
	txClient.CheckinRewardCampaign.Intercept(dbent.InterceptFunc(func(next dbent.Querier) dbent.Querier {
		return dbent.QuerierFunc(func(ctx context.Context, query dbent.Query) (dbent.Value, error) {
			txRepo.events = append(txRepo.events, "campaign_query")
			return next.Query(ctx, query)
		})
	}))
	svc := NewCheckinService(newPostgresDialectCheckinClient(t), nil, nil)
	svc.SetSettingRepository(txRepo)

	_, err := svc.UpdateConfig(ctx, CheckinConfig{
		Enabled: true,
	})
	require.NoError(t, err)
	require.Equal(t, []string{"tx_begin", "advisory_lock", "settings_write", "tx_commit"}, txRepo.events)
}

func TestUpdateConfigPostgresFailsClosedWithoutSharedTransactionRepository(t *testing.T) {
	svc := NewCheckinService(newPostgresDialectCheckinClient(t), nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())

	_, err := svc.UpdateConfig(context.Background(), CheckinConfig{
		Enabled: true,
	})
	require.Error(t, err)
	require.Equal(t, "CHECKIN_CAMPAIGN_TRANSACTION_UNAVAILABLE", infraerrors.Reason(err))
}

func TestUpdateConfigSharedTransactionPropagatesRepositoryFailure(t *testing.T) {
	txClient := newCheckinServiceTestClient(t)
	sentinel := errors.New("setting write failed")
	baseRepo := newCheckinSettingRepoStub()
	txRepo := &checkinCampaignTxRepoStub{SettingRepository: baseRepo, client: txClient, fail: sentinel}
	svc := NewCheckinService(newPostgresDialectCheckinClient(t), nil, nil)
	svc.SetSettingRepository(txRepo)

	_, err := svc.UpdateConfig(context.Background(), CheckinConfig{
		Enabled: true,
	})
	require.ErrorIs(t, err, sentinel)
	require.Equal(t, []string{"tx_begin", "advisory_lock", "settings_write", "tx_rollback"}, txRepo.events)
	require.Empty(t, baseRepo.values)
}

func TestCheckinCampaignConfigTransactionSQLiteFallbackSerializesCallbacks(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	secondEntered := make(chan struct{})
	firstResult := make(chan error, 1)
	secondResult := make(chan error, 1)

	go func() {
		firstResult <- svc.withCheckinCampaignConfigTx(context.Background(), func(_ *dbent.Client, _ SettingRepository) error {
			close(firstEntered)
			<-releaseFirst
			return nil
		})
	}()
	<-firstEntered
	go func() {
		secondResult <- svc.withCheckinCampaignConfigTx(context.Background(), func(_ *dbent.Client, _ SettingRepository) error {
			close(secondEntered)
			return nil
		})
	}()

	select {
	case <-secondEntered:
		t.Fatal("second SQLite callback entered before the service mutex was released")
	case <-time.After(50 * time.Millisecond):
	}
	close(releaseFirst)
	require.NoError(t, <-firstResult)
	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		t.Fatal("second SQLite callback did not enter after the service mutex was released")
	}
	require.NoError(t, <-secondResult)
}

func TestCheckinCampaignConfigReadTransactionSQLiteFallbackAllowsConcurrentReaders(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	firstEntered := make(chan struct{})
	secondEntered := make(chan struct{})
	release := make(chan struct{})
	results := make(chan error, 2)

	go func() {
		results <- svc.withCheckinCampaignConfigReadTx(context.Background(), func(*dbent.Client, SettingRepository) error {
			close(firstEntered)
			<-release
			return nil
		})
	}()
	<-firstEntered
	go func() {
		results <- svc.withCheckinCampaignConfigReadTx(context.Background(), func(*dbent.Client, SettingRepository) error {
			close(secondEntered)
			<-release
			return nil
		})
	}()

	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		t.Fatal("second SQLite shared reader was serialized behind the first")
	}
	close(release)
	require.NoError(t, <-results)
	require.NoError(t, <-results)
}

func TestCheckinCampaignConfigReadTransactionSQLiteFallbackBlocksWriter(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(newCheckinSettingRepoStub())
	readerEntered := make(chan struct{})
	writerEntered := make(chan struct{})
	releaseReader := make(chan struct{})
	readerResult := make(chan error, 1)
	writerResult := make(chan error, 1)

	go func() {
		readerResult <- svc.withCheckinCampaignConfigReadTx(context.Background(), func(*dbent.Client, SettingRepository) error {
			close(readerEntered)
			<-releaseReader
			return nil
		})
	}()
	<-readerEntered
	go func() {
		writerResult <- svc.withCheckinCampaignConfigTx(context.Background(), func(*dbent.Client, SettingRepository) error {
			close(writerEntered)
			return nil
		})
	}()

	select {
	case <-writerEntered:
		t.Fatal("SQLite writer entered while a shared reader held the campaign/config snapshot")
	case <-time.After(50 * time.Millisecond):
	}
	close(releaseReader)
	require.NoError(t, <-readerResult)
	select {
	case <-writerEntered:
	case <-time.After(time.Second):
		t.Fatal("SQLite writer did not enter after shared reader released")
	}
	require.NoError(t, <-writerResult)
}

func TestGetCheckinConfigFromRepositoryUsesProvidedTransactionRepository(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	outerRepo := newCheckinSettingRepoStub()
	outerRepo.values[SettingKeyCheckinEnabled] = "false"
	txRepo := newCheckinSettingRepoStub()
	txRepo.values[SettingKeyCheckinEnabled] = "true"
	txRepo.values[SettingKeyCheckinMinTotalUsageUSD] = "12"
	svc := NewCheckinService(client, nil, nil)
	svc.SetSettingRepository(outerRepo)

	config, err := svc.getCheckinConfigFromRepository(context.Background(), txRepo)
	require.NoError(t, err)
	require.True(t, config.Enabled)
	require.Equal(t, 12.0, config.MinTotalUsageUSD)
}

func TestCheckinCampaignConfigTransactionSQLiteSerializesAcrossServicesAndRollsBack(t *testing.T) {
	client := newCheckinServiceTestClient(t)
	repo := newCheckinSettingRepoStub()
	first := NewCheckinService(client, nil, nil)
	first.SetSettingRepository(repo)
	second := NewCheckinService(client, nil, nil)
	second.SetSettingRepository(repo)
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	secondEntered := make(chan struct{})
	firstResult := make(chan error, 1)
	secondResult := make(chan error, 1)

	go func() {
		firstResult <- first.withCheckinCampaignConfigTx(context.Background(), func(_ *dbent.Client, _ SettingRepository) error {
			close(firstEntered)
			<-releaseFirst
			return nil
		})
	}()
	<-firstEntered
	go func() {
		secondResult <- second.withCheckinCampaignConfigTx(context.Background(), func(_ *dbent.Client, _ SettingRepository) error {
			close(secondEntered)
			return nil
		})
	}()

	select {
	case <-secondEntered:
		close(releaseFirst)
		t.Fatal("second CheckinService instance entered before the global SQLite transaction lock was released")
	case <-time.After(50 * time.Millisecond):
	}
	close(releaseFirst)
	require.NoError(t, <-firstResult)
	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		t.Fatal("second CheckinService instance did not enter after global lock release")
	}
	require.NoError(t, <-secondResult)

	u := createCheckinTestUser(t, context.Background(), client, "rollback@example.com", 10)
	sentinel := errors.New("force rollback")
	err := first.withCheckinCampaignConfigTx(context.Background(), func(txClient *dbent.Client, _ SettingRepository) error {
		_, updateErr := txClient.User.UpdateOneID(u.ID).SetBalance(20).Save(context.Background())
		require.NoError(t, updateErr)
		return sentinel
	})
	require.ErrorIs(t, err, sentinel)
	stored, err := client.User.Get(context.Background(), u.ID)
	require.NoError(t, err)
	require.Equal(t, 10.0, stored.Balance)
}
