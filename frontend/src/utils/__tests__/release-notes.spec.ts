import { describe, expect, it } from 'vitest'

import { mergeReleaseNotesByVersion } from '@/utils/release-notes'

const note = (overrides: Partial<{
  id: number
  version: string
  title: string
  content: string
  status: 'draft' | 'published'
  updated_at: string
}> = {}) => ({
  id: 1,
  version: '0.2.30',
  title: 'PassionAPI 0.2.30 更新日志',
  content: '首条更新',
  status: 'published' as const,
  updated_at: '2026-12-29T00:00:00Z',
  ...overrides,
})

describe('mergeReleaseNotesByVersion', () => {
  it('combines entries with the same version into one timeline item', () => {
    expect(mergeReleaseNotesByVersion([
      note({ id: 10, content: '2222' }),
      note({ id: 11, content: '测测试试' }),
    ])).toEqual([
      note({ id: 10, content: '2222\n\n测测试试' }),
    ])
  })

  it('keeps different versions as separate items in the input order', () => {
    expect(mergeReleaseNotesByVersion([
      note({ id: 10, version: '0.2.30', content: '0.2.30 更新' }),
      note({ id: 11, version: '0.2.29', content: '0.2.29 更新' }),
    ])).toEqual([
      note({ id: 10, version: '0.2.30', content: '0.2.30 更新' }),
      note({ id: 11, version: '0.2.29', content: '0.2.29 更新' }),
    ])
  })

  it('does not add extra blank lines for empty update points', () => {
    expect(mergeReleaseNotesByVersion([
      note({ id: 10, content: '有效内容' }),
      note({ id: 11, content: '   ' }),
    ])).toEqual([
      note({ id: 10, content: '有效内容' }),
    ])
  })
})
