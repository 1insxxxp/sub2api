import apiClient from './client'

export interface ReleaseNote {
  id: number
  version: string
  build_commit?: string
  title: string
  content: string
  status: 'draft' | 'published'
  published_at?: string
  updated_at: string
}

export const releaseNotes = {
  list: (review: boolean) => apiClient.get<ReleaseNote[]>(review ? '/admin/release-notes' : '/release-notes'),
  save: ({ id, title, content, updated_at }: ReleaseNote) => apiClient.put<ReleaseNote>(`/admin/release-notes/${id}`, { title, content, updated_at }),
  publish: ({ id, updated_at }: ReleaseNote) => apiClient.post<ReleaseNote>(`/admin/release-notes/${id}/publish`, { updated_at })
}
