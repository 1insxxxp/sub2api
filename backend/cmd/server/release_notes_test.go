package main

import (
	"encoding/base64"
	"testing"
)

func TestBuildReleaseNotesDecodesCommitSummary(t *testing.T) {
	content := "- Improve billing flow\n- Fix mobile navigation"
	encoded := base64.StdEncoding.EncodeToString([]byte(content))

	if got := buildReleaseNotes(encoded, ""); got != content {
		t.Fatalf("buildReleaseNotes() = %q, want %q", got, content)
	}
}

func TestBuildReleaseNotesKeepsRawFallbackForLocalBuilds(t *testing.T) {
	if got := buildReleaseNotes("", "local changes"); got != "local changes" {
		t.Fatalf("buildReleaseNotes() = %q, want local fallback", got)
	}
}

func TestBuildReleaseNotesUsesFallbackForInvalidEncoding(t *testing.T) {
	if got := buildReleaseNotes("not-base64", "local changes"); got != "local changes" {
		t.Fatalf("buildReleaseNotes() = %q, want local fallback", got)
	}
}
