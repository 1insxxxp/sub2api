package service

import (
	"context"
	"strings"
	"testing"
	"time"
)

type releaseNotesRepositoryStub struct {
	ensuredVersion string
	ensuredCommit  string
	ensuredTitle   string
	ensuredContent string
	ensureCalls    int
	listPublished  bool
	items          []ReleaseNote
}

func (r *releaseNotesRepositoryStub) EnsureBuildDraft(_ context.Context, version, commit, title, content string) error {
	r.ensureCalls++
	r.ensuredVersion = version
	r.ensuredCommit = commit
	r.ensuredTitle = title
	r.ensuredContent = content
	return nil
}

func (r *releaseNotesRepositoryStub) List(_ context.Context, publishedOnly bool) ([]ReleaseNote, error) {
	r.listPublished = publishedOnly
	return r.items, nil
}

func (r *releaseNotesRepositoryStub) UpdateDraft(context.Context, int64, int64, string, string, time.Time) (*ReleaseNote, error) {
	return nil, nil
}

func (r *releaseNotesRepositoryStub) Publish(context.Context, int64, int64, time.Time) (*ReleaseNote, error) {
	return nil, nil
}

func TestListForAdminEnsuresCurrentBuildDraftBeforeListing(t *testing.T) {
	repo := &releaseNotesRepositoryStub{items: []ReleaseNote{{ID: 7, Version: "0.2.30", Status: ReleaseNoteDraftStatus}}}
	svc := NewReleaseNotesService(repo, BuildInfo{
		Version:      "0.2.30",
		Commit:       "0123456789abcdef",
		ReleaseNotes: "- Add invoice applications",
	})

	items, err := svc.ListForAdmin(context.Background())
	if err != nil {
		t.Fatalf("ListForAdmin() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != 7 {
		t.Fatalf("ListForAdmin() items = %#v, want the repository item", items)
	}
	if repo.ensureCalls != 1 || repo.listPublished {
		t.Fatalf("expected one build-draft ensure before an all-status list, calls=%d publishedOnly=%t", repo.ensureCalls, repo.listPublished)
	}
	if repo.ensuredVersion != "0.2.30" || repo.ensuredCommit != "0123456789abcdef" ||
		repo.ensuredTitle != "PassionAPI 0.2.30 更新日志" || repo.ensuredContent != "- Add invoice applications" {
		t.Fatalf("unexpected ensured build draft: %#v", repo)
	}
}

func TestMergeReleaseNoteContentAppendsOnlyNewDeploymentContent(t *testing.T) {
	existing := "## 已发布内容\n\n- 首次部署"
	incoming := "- 第二次部署"

	got := MergeReleaseNoteContent(existing, incoming)
	if got != existing+"\n\n"+incoming {
		t.Fatalf("mergeReleaseNoteContent() = %q, want %q", got, existing+"\n\n"+incoming)
	}

	if repeated := MergeReleaseNoteContent(got, incoming); repeated != got {
		t.Fatalf("mergeReleaseNoteContent() repeated = %q, want unchanged content", repeated)
	}
}

func TestMergeReleaseNoteContentTrimsEmptySections(t *testing.T) {
	if got := MergeReleaseNoteContent("  ", "  "); got != "" {
		t.Fatalf("MergeReleaseNoteContent() = %q, want empty content", got)
	}
	if got := MergeReleaseNoteContent("已有内容", "\n\n"); strings.TrimSpace(got) != "已有内容" {
		t.Fatalf("MergeReleaseNoteContent() = %q, want existing content", got)
	}
}
