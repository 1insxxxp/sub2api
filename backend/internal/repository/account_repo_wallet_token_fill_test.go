package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func walletTokenRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "base_url", "blank"}).
		AddRow(1, "HTTPS://Example.com/", true).
		AddRow(2, "https://example.com", false).
		AddRow(3, "https://example.com///", true).
		AddRow(4, "https://example.com/v1", true).
		AddRow(5, "https://other.example.com", true).
		AddRow(6, "", true)
}

func TestWalletTokenFillPreviewMatchesNormalizedURLsAcrossAccounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
	})
	repo := newAccountRepositoryWithSQL(nil, db, nil)
	mock.ExpectQuery("SELECT id,.*base_url").WillReturnRows(walletTokenRows())
	preview, err := repo.PreviewWalletTokenFill(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, "https://example.com", preview.BaseURL)
	require.EqualValues(t, 3, preview.MatchedCount)
	require.EqualValues(t, 2, preview.BlankCount)
	require.EqualValues(t, 1, preview.ExistingCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestWalletTokenFillPreviewDoesNotReturnURLQueryParameters(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
	})
	repo := newAccountRepositoryWithSQL(nil, db, nil)
	mock.ExpectQuery("SELECT id,.*base_url").WillReturnRows(sqlmock.NewRows([]string{"id", "base_url", "blank"}).
		AddRow(1, "https://example.com/v1?access_token=query-secret", true).
		AddRow(2, "https://example.com/v1?access_token=query-secret", true))
	preview, err := repo.PreviewWalletTokenFill(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/v1", preview.BaseURL)
	require.NotContains(t, preview.BaseURL, "query-secret")
	require.EqualValues(t, 2, preview.MatchedCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestWalletTokenFillOnlyWritesBlankTokensAndRechecksURL(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
	})
	repo := newAccountRepositoryWithSQL(nil, db, nil)
	mock.ExpectQuery("SELECT id,.*base_url").WillReturnRows(walletTokenRows())
	mock.ExpectExec("(?s)UPDATE accounts AS a.*jsonb_set.*updated_at.*jsonb_to_recordset.*a.credentials->>'base_url'.*wallet_access_token.*EXISTS").
		WithArgs(sqlmock.AnyArg(), "test-token", int64(1), "HTTPS://Example.com/").
		WillReturnResult(sqlmock.NewResult(0, 1))
	result, err := repo.FillWalletAccessTokenByBaseURL(context.Background(), 1, "test-token")
	require.NoError(t, err)
	require.EqualValues(t, 1, result.UpdatedCount)
	require.EqualValues(t, 2, result.SkippedCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestWalletTokenFillRejectsMissingSourceAndBlankToken(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
	})
	repo := newAccountRepositoryWithSQL(nil, db, nil)
	_, err = repo.FillWalletAccessTokenByBaseURL(context.Background(), 1, " \t\n")
	require.ErrorIs(t, err, service.ErrWalletTokenFillInvalid)
	mock.ExpectQuery("SELECT id,.*base_url").WillReturnRows(walletTokenRows())
	_, err = repo.PreviewWalletTokenFill(context.Background(), 99)
	require.ErrorIs(t, err, service.ErrWalletTokenFillNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
