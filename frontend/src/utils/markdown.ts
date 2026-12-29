import DOMPurify from 'dompurify'
import { marked } from 'marked'

marked.setOptions({
  breaks: true,
  gfm: true,
})

/** Render user-managed Markdown with the same safe HTML policy as announcements. */
export function renderMarkdown(content: string | null | undefined): string {
  if (!content?.trim()) return ''
  return DOMPurify.sanitize(marked.parse(content, { async: false }) as string)
}
