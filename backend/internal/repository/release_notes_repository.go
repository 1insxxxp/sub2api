package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type releaseNotesRepository struct{ db *sql.DB }

func NewReleaseNotesRepository(db *sql.DB) service.ReleaseNotesRepository {
	return &releaseNotesRepository{db: db}
}

func (r *releaseNotesRepository) EnsureBuildDraft(ctx context.Context, version, commit, title, content string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO release_notes(version, build_commit, title, content)
		VALUES($1,$2,$3,$4) ON CONFLICT(version, build_commit) DO NOTHING`, version, commit, title, content)
	return err
}

func (r *releaseNotesRepository) List(ctx context.Context, publishedOnly bool) ([]service.ReleaseNote, error) {
	query := `SELECT id, version, build_commit, title, content, status, published_at, created_at, updated_at FROM release_notes`
	if publishedOnly {
		query += ` WHERE status='published' ORDER BY published_at DESC, id DESC`
	} else {
		query += ` ORDER BY updated_at DESC, id DESC`
	}
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]service.ReleaseNote, 0)
	for rows.Next() {
		var item service.ReleaseNote
		var publishedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.Version, &item.BuildCommit, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if publishedAt.Valid {
			item.PublishedAt = &publishedAt.Time
		}
		if publishedOnly {
			item.BuildCommit = ""
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *releaseNotesRepository) UpdateDraft(ctx context.Context, id, adminID int64, title, content string, revision time.Time) (*service.ReleaseNote, error) {
	var item service.ReleaseNote
	var publishedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		UPDATE release_notes SET title=$1, content=$2, updated_by=$3, updated_at=NOW()
		WHERE id=$4 AND status='draft' AND updated_at=$5
		RETURNING id, version, build_commit, title, content, status, published_at, created_at, updated_at`, title, content, adminID, id, revision).
		Scan(&item.ID, &item.Version, &item.BuildCommit, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrReleaseNoteStatusConflict
	}
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return &item, err
}

func (r *releaseNotesRepository) Publish(ctx context.Context, id, adminID int64, revision time.Time) (*service.ReleaseNote, error) {
	var item service.ReleaseNote
	var publishedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		UPDATE release_notes SET status='published', published_at=NOW(), updated_by=$1, updated_at=NOW()
		WHERE id=$2 AND status='draft' AND length(btrim(content)) > 0 AND updated_at=$3
		RETURNING id, version, build_commit, title, content, status, published_at, created_at, updated_at`, adminID, id, revision).
		Scan(&item.ID, &item.Version, &item.BuildCommit, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrReleaseNoteStatusConflict
	}
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return &item, err
}
