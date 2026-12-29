import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(process.cwd(), 'src/views/ReleaseNotesView.vue'), 'utf8')

describe('release notes review workspace layout', () => {
  it('uses the shared admin header and record components', () => {
    expect(source).toContain('<PPageHeader')
    expect(source).toContain('PRecordCard')
    expect(source).toContain('usePassionAppearance')
  })

  it('uses a shared node-and-rail timeline for published and review entries', () => {
    expect(source).toContain('data-test="release-timeline"')
    expect(source).toContain('release-timeline-node')
    expect(source).toContain('release-timeline-rail')
    expect(source).toContain('release-timeline-content')
  })

  it('uses the shared rich-text editor and safe Markdown rendering', () => {
    expect(source).toContain('<MarkdownEditor')
    expect(source).toContain('v-html="renderedContent(entry.content)"')
  })
})
