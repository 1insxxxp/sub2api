package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseNoteVersionsMigrationContract(t *testing.T) {
	raw, err := FS.ReadFile("303_release_note_versions.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(raw)), " ")

	for _, fragment := range []string{
		"CREATE TABLE IF NOT EXISTS release_note_versions",
		"version TEXT NOT NULL UNIQUE",
		"content TEXT NOT NULL DEFAULT ''",
		"status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published'))",
		"INSERT INTO release_note_versions",
		"string_agg",
	} {
		require.Contains(t, sql, fragment)
	}
}
