package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestEnsureBuildDraftMergesNewDeploymentIntoVersion(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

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
	defer db.Close()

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
