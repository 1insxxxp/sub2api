package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestEnsureBuildDraftMergesNewDeploymentIntoVersion(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewReleaseNotesRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO release_notes").
		WithArgs("0.2.31", "commit-b", "PassionAPI 0.2.31 更新日志", "- 第二次部署").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectExec("INSERT INTO release_note_versions").
		WithArgs("0.2.31", "PassionAPI 0.2.31 更新日志").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT content FROM release_note_versions").
		WithArgs("0.2.31").
		WillReturnRows(sqlmock.NewRows([]string{"content"}).AddRow("- 首次部署"))
	mock.ExpectExec("UPDATE release_note_versions").
		WithArgs("0.2.31", "- 首次部署\n\n- 第二次部署").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.EnsureBuildDraft(context.Background(), "0.2.31", "commit-b", "PassionAPI 0.2.31 更新日志", "- 第二次部署")
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEnsureBuildDraftSkipsDuplicateDeployment(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewReleaseNotesRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO release_notes").
		WithArgs("0.2.31", "commit-b", "PassionAPI 0.2.31 更新日志", "- 第二次部署").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectCommit()

	err = repo.EnsureBuildDraft(context.Background(), "0.2.31", "commit-b", "PassionAPI 0.2.31 更新日志", "- 第二次部署")
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateDraftReturnsPublishedReleaseNoteToReview(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	revision := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	createdAt := revision.Add(-24 * time.Hour)
	updatedAt := revision.Add(time.Minute)
	mock.ExpectQuery("(?s)UPDATE release_note_versions.*status='draft', published_at=NULL.*WHERE id=\\$4 AND status IN \\('draft', 'published'\\) AND updated_at=\\$5").
		WithArgs("修订后的标题", "## 修订后的内容", int64(7), int64(42), revision).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "version", "title", "content", "status", "published_at", "created_at", "updated_at",
		}).AddRow(
			int64(42), "0.2.31", "修订后的标题", "## 修订后的内容", service.ReleaseNoteDraftStatus, nil, createdAt, updatedAt,
		))

	repo := NewReleaseNotesRepository(db)
	item, err := repo.UpdateDraft(context.Background(), 42, 7, "修订后的标题", "## 修订后的内容", revision)

	require.NoError(t, err)
	require.Equal(t, service.ReleaseNoteDraftStatus, item.Status)
	require.Nil(t, item.PublishedAt)
	require.Equal(t, "## 修订后的内容", item.Content)
	require.NoError(t, mock.ExpectationsWereMet())
}
