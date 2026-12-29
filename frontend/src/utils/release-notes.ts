import type { ReleaseNote } from '@/api/releaseNotes'

/**
 * Combine published release-note entries that belong to the same version.
 * The first entry keeps its display metadata because the API returns entries
 * in the desired timeline order. Each update point remains separated by a
 * blank line in the combined content.
 */
export function mergeReleaseNotesByVersion(entries: readonly ReleaseNote[]): ReleaseNote[] {
  const groups = new Map<string, { entry: ReleaseNote; contents: string[] }>()

  for (const entry of entries) {
    const key = entry.version
    const content = entry.content.trim()
    const group = groups.get(key)

    if (!group) {
      groups.set(key, {
        entry: { ...entry, content },
        contents: content ? [content] : [],
      })
      continue
    }

    if (content) group.contents.push(content)
  }

  return [...groups.values()].map(({ entry, contents }) => ({
    ...entry,
    content: contents.join('\n\n'),
  }))
}
