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
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var buildID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO release_notes(version, build_commit, title, content)
		VALUES($1,$2,$3,$4)
		ON CONFLICT(version, build_commit) DO NOTHING
		RETURNING id`, version, commit, title, content).Scan(&buildID)
	if errors.Is(err, sql.ErrNoRows) {
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	_ = buildID

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO release_note_versions(version, title, content, status)
		VALUES($1,$2,'','draft')
		ON CONFLICT(version) DO UPDATE SET
			title=EXCLUDED.title,
			status='draft',
			published_at=NULL,
			updated_at=NOW()`, version, title); err != nil {
		return err
	}
	var existingContent string
	if err = tx.QueryRowContext(ctx, `
		SELECT content FROM release_note_versions WHERE version=$1 FOR UPDATE`, version).Scan(&existingContent); err != nil {
		return err
	}
	mergedContent := service.MergeReleaseNoteContent(existingContent, content)
	if _, err = tx.ExecContext(ctx, `
		UPDATE release_note_versions
		SET content=$2,
			status='draft',
			published_at=NULL,
			updated_at=NOW()
		WHERE version=$1`, version, mergedContent); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *releaseNotesRepository) List(ctx context.Context, publishedOnly bool) ([]service.ReleaseNote, error) {
	query := `
		SELECT v.id, v.version, COALESCE(latest.build_commit, ''), v.title, v.content,
		       v.status, v.published_at, v.created_at, v.updated_at
		FROM release_note_versions v
		LEFT JOIN LATERAL (
			SELECT build_commit
			FROM release_notes
			WHERE version=v.version
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) latest ON TRUE`
	if publishedOnly {
		query += ` WHERE v.status='published'`
	}
	query += ` ORDER BY COALESCE(v.published_at, v.updated_at) DESC, v.id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]service.ReleaseNote, 0)
	for rows.Next() {
		item, err := scanReleaseNote(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *releaseNotesRepository) UpdateDraft(ctx context.Context, id, adminID int64, title, content string, revision time.Time) (*service.ReleaseNote, error) {
	var item service.ReleaseNote
	var publishedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		UPDATE release_note_versions
		SET title=$1, content=$2, status='draft', published_at=NULL, updated_by=$3, updated_at=NOW()
		WHERE id=$4 AND status IN ('draft', 'published') AND updated_at=$5
		RETURNING id, version, title, content, status, published_at, created_at, updated_at`, title, content, adminID, id, revision).
		Scan(&item.ID, &item.Version, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrReleaseNoteStatusConflict
	}
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return &item, err
}

func (r *releaseNotesRepository) Publish(ctx context.Context, id, adminID int64, revision time.Time) (*service.ReleaseNote, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var item service.ReleaseNote
	var publishedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		UPDATE release_note_versions
		SET status='published', published_at=NOW(), updated_by=$1, updated_at=NOW()
		WHERE id=$2 AND status='draft' AND length(btrim(content)) > 0 AND updated_at=$3
		RETURNING id, version, title, content, status, published_at, created_at, updated_at`, adminID, id, revision).
		Scan(&item.ID, &item.Version, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrReleaseNoteStatusConflict
	}
	if err != nil {
		return nil, err
	}
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE release_notes
		SET status='published', published_at=$1, updated_by=$2, updated_at=NOW()
		WHERE version=$3`, item.PublishedAt, adminID, item.Version); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &item, nil
}

type releaseNoteScanner interface {
	Scan(dest ...any) error
}

func scanReleaseNote(scanner releaseNoteScanner) (service.ReleaseNote, error) {
	var item service.ReleaseNote
	var publishedAt sql.NullTime
	err := scanner.Scan(&item.ID, &item.Version, &item.BuildCommit, &item.Title, &item.Content, &item.Status, &publishedAt, &item.CreatedAt, &item.UpdatedAt)
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return item, err
}
