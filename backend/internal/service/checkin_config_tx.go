package service

import (
	"context"
	"sync"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"

	"entgo.io/ent/dialect"
)

var (
	ErrCheckinCampaignTransactionUnavailable = infraerrors.InternalServer(
		"CHECKIN_CAMPAIGN_TRANSACTION_UNAVAILABLE",
		"check-in configuration transaction is unavailable",
	)
)

var nonPostgresCheckinCampaignConfigMu sync.RWMutex

func cloneOptionalInt64(value *int64) *int64 {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func (s *CheckinService) withCheckinCampaignConfigTx(
	ctx context.Context,
	fn func(client *dbent.Client, repo SettingRepository) error,
) error {
	if s == nil || s.entClient == nil || s.settingRepo == nil || fn == nil {
		return ErrCheckinCampaignTransactionUnavailable
	}
	if s.entClient.Driver().Dialect() == dialect.Postgres {
		txRepo, ok := s.settingRepo.(CheckinCampaignConfigTransactionRepository)
		if !ok {
			return ErrCheckinCampaignTransactionUnavailable
		}
		return txRepo.WithCheckinCampaignConfigTx(ctx, fn)
	}

	nonPostgresCheckinCampaignConfigMu.Lock()
	defer nonPostgresCheckinCampaignConfigMu.Unlock()
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx.Client(), s.settingRepo); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *CheckinService) withCheckinCampaignConfigReadTx(
	ctx context.Context,
	fn func(client *dbent.Client, repo SettingRepository) error,
) error {
	if s == nil || s.entClient == nil || fn == nil {
		return ErrCheckinCampaignTransactionUnavailable
	}
	if s.entClient.Driver().Dialect() == dialect.Postgres {
		if s.settingRepo == nil {
			return ErrCheckinCampaignTransactionUnavailable
		}
		txRepo, ok := s.settingRepo.(CheckinCampaignConfigReadTransactionRepository)
		if !ok {
			return ErrCheckinCampaignTransactionUnavailable
		}
		return txRepo.WithCheckinCampaignConfigReadTx(ctx, fn)
	}

	nonPostgresCheckinCampaignConfigMu.RLock()
	defer nonPostgresCheckinCampaignConfigMu.RUnlock()
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx.Client(), s.settingRepo); err != nil {
		return err
	}
	return tx.Commit()
}
