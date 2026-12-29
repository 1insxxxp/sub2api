CREATE TABLE IF NOT EXISTS release_note_versions (
    id BIGSERIAL PRIMARY KEY,
    version TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    created_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    published_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO release_note_versions (
    version, title, content, status, published_at, created_at, updated_at
)
SELECT
    version,
    MAX(title),
    COALESCE(string_agg(NULLIF(BTRIM(content), ''), E'\n\n' ORDER BY created_at, id), ''),
    CASE WHEN BOOL_OR(status = 'draft') THEN 'draft' ELSE 'published' END,
    MAX(published_at),
    MIN(created_at),
    MAX(updated_at)
FROM release_notes
GROUP BY version
ON CONFLICT (version) DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_release_note_versions_published
    ON release_note_versions(published_at DESC, id DESC)
    WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_release_note_versions_review
    ON release_note_versions(updated_at DESC, id DESC);
