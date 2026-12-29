package service

import (
	"context"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const ReleaseNoteDraftStatus = "draft"
const ReleaseNotePublishedStatus = "published"

var (
	ErrReleaseNoteInvalidInput   = infraerrors.BadRequest("RELEASE_NOTE_INVALID_INPUT", "release note is invalid")
	ErrReleaseNoteNotFound       = infraerrors.NotFound("RELEASE_NOTE_NOT_FOUND", "release note not found")
	ErrReleaseNoteStatusConflict = infraerrors.Conflict("RELEASE_NOTE_STATUS_CONFLICT", "release note status has changed")
)

type ReleaseNote struct {
	ID          int64      `json:"id"`
	Version     string     `json:"version"`
	BuildCommit string     `json:"build_commit,omitempty"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ReleaseNotesRepository interface {
	EnsureBuildDraft(ctx context.Context, version, commit, title, content string) error
	List(ctx context.Context, publishedOnly bool) ([]ReleaseNote, error)
	UpdateDraft(ctx context.Context, id, adminID int64, title, content string, revision time.Time) (*ReleaseNote, error)
	Publish(ctx context.Context, id, adminID int64, revision time.Time) (*ReleaseNote, error)
}

type ReleaseNotesService struct {
	repo ReleaseNotesRepository
	info BuildInfo
}

func NewReleaseNotesService(repo ReleaseNotesRepository, info BuildInfo) *ReleaseNotesService {
	return &ReleaseNotesService{repo: repo, info: info}
}

func (s *ReleaseNotesService) EnsureBuildDraft(ctx context.Context) error {
	version := strings.TrimSpace(s.info.Version)
	commit := strings.TrimSpace(s.info.Commit)
	if version == "" || commit == "" || commit == "unknown" || commit == "docker" {
		return nil
	}
	title := "PassionAPI " + version + " 更新日志"
	content := strings.TrimSpace(s.info.ReleaseNotes)
	return s.repo.EnsureBuildDraft(ctx, version, commit, title, content)
}

func (s *ReleaseNotesService) ListPublished(ctx context.Context) ([]ReleaseNote, error) {
	return s.repo.List(ctx, true)
}

func (s *ReleaseNotesService) ListForAdmin(ctx context.Context) ([]ReleaseNote, error) {
	if err := s.EnsureBuildDraft(ctx); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, false)
}

func (s *ReleaseNotesService) UpdateDraft(ctx context.Context, id, adminID int64, title, content string, revision time.Time) (*ReleaseNote, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if id <= 0 || adminID <= 0 || revision.IsZero() || len([]rune(title)) == 0 || len([]rune(title)) > 200 || len([]rune(content)) > 20000 {
		return nil, ErrReleaseNoteInvalidInput
	}
	return s.repo.UpdateDraft(ctx, id, adminID, title, content, revision)
}

func (s *ReleaseNotesService) Publish(ctx context.Context, id, adminID int64, revision time.Time) (*ReleaseNote, error) {
	if id <= 0 || adminID <= 0 || revision.IsZero() {
		return nil, ErrReleaseNoteInvalidInput
	}
	return s.repo.Publish(ctx, id, adminID, revision)
}

// MergeReleaseNoteContent appends a deployment section once while preserving
// the manually edited content already approved by an administrator.
func MergeReleaseNoteContent(existing, incoming string) string {
	existing = strings.TrimSpace(existing)
	incoming = strings.TrimSpace(incoming)
	if incoming == "" || strings.Contains(existing, incoming) {
		return existing
	}
	if existing == "" {
		return incoming
	}
	return existing + "\n\n" + incoming
}
