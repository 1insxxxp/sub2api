<script setup lang="ts">
import { computed, ref } from 'vue'
import { renderMarkdown } from '@/utils/markdown'
import '@/styles/announcement-markdown.css'

const props = withDefaults(defineProps<{
  id?: string
  disabled?: boolean
  required?: boolean
  maxLength?: number
  rows?: number
  placeholder?: string
  ariaLabel?: string
  editLabel?: string
  previewLabel?: string
  formatHint?: string
}>(), {
  disabled: false,
  required: false,
  maxLength: undefined,
  rows: 12,
  placeholder: '',
  ariaLabel: 'Markdown content',
  editLabel: 'Edit',
  previewLabel: 'Preview',
  formatHint: 'Markdown formatting is supported.',
})

const value = defineModel<string>({ required: true })
const mode = ref<'edit' | 'preview'>('edit')
const textarea = ref<HTMLTextAreaElement>()
const rendered = computed(() => renderMarkdown(value.value))

function replaceSelection(before: string, after = before, fallback = '') {
  const input = textarea.value
  if (!input || props.disabled) return

  const start = input.selectionStart
  const end = input.selectionEnd
  const selected = value.value.slice(start, end) || fallback
  value.value = `${value.value.slice(0, start)}${before}${selected}${after}${value.value.slice(end)}`
  const selectionStart = start + before.length
  const selectionEnd = selectionStart + selected.length

  requestAnimationFrame(() => {
    input.focus()
    input.setSelectionRange(selectionStart, selectionEnd)
  })
}

function prefixLines(prefix: string) {
  const input = textarea.value
  if (!input || props.disabled) return

  const start = input.selectionStart
  const end = input.selectionEnd
  const selected = value.value.slice(start, end)
  const lines = selected ? selected.split('\n').map(line => `${prefix}${line}`).join('\n') : prefix
  value.value = `${value.value.slice(0, start)}${lines}${value.value.slice(end)}`
  const nextEnd = start + lines.length

  requestAnimationFrame(() => {
    input.focus()
    input.setSelectionRange(start, nextEnd)
  })
}

function insertLink() {
  replaceSelection('[', '](https://)', '链接文字')
}

function insertCode() {
  replaceSelection('`', '`', '代码')
}
</script>

<template>
  <div class="markdown-editor" data-test="markdown-editor">
    <div class="markdown-editor-toolbar" role="toolbar" :aria-label="ariaLabel">
      <div class="markdown-editor-tools">
        <button type="button" :disabled="disabled" title="Bold" aria-label="Bold" @click="replaceSelection('**', '**', '加粗文字')"><strong>B</strong></button>
        <button type="button" :disabled="disabled" title="Italic" aria-label="Italic" @click="replaceSelection('*', '*', '斜体文字')"><em>I</em></button>
        <button type="button" :disabled="disabled" title="Heading" aria-label="Heading" @click="prefixLines('## ')">H</button>
        <button type="button" :disabled="disabled" title="Bullet list" aria-label="Bullet list" @click="prefixLines('- ')">•</button>
        <button type="button" :disabled="disabled" title="Quote" aria-label="Quote" @click="prefixLines('> ')">❞</button>
        <button type="button" :disabled="disabled" title="Inline code" aria-label="Inline code" @click="insertCode">&lt;/&gt;</button>
        <button type="button" :disabled="disabled" title="Link" aria-label="Link" @click="insertLink">↗</button>
      </div>
      <div class="markdown-editor-mode" role="tablist">
        <button type="button" role="tab" :aria-selected="mode === 'edit'" @click="mode = 'edit'">{{ editLabel }}</button>
        <button type="button" role="tab" :aria-selected="mode === 'preview'" @click="mode = 'preview'">{{ previewLabel }}</button>
      </div>
    </div>

    <textarea
      v-if="mode === 'edit'"
      ref="textarea"
      v-model="value"
      :id="id"
      class="p-textarea markdown-editor-input"
      :rows="rows"
      :required="required"
      :maxlength="maxLength"
      :placeholder="placeholder"
      :aria-label="ariaLabel"
      :disabled="disabled"
    />
    <div v-else class="markdown-body markdown-editor-preview" aria-live="polite" v-html="rendered" />
    <p class="markdown-editor-hint">{{ formatHint }}</p>
  </div>
</template>

<style scoped>
.markdown-editor {
  display: grid;
  gap: var(--p-space-8);
  min-width: 0;
  border: 1px solid var(--p-color-border-control);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface);
  overflow: hidden;
}
.markdown-editor:focus-within {
  border-color: var(--p-color-input-focus);
  box-shadow: var(--p-control-focus-shadow);
}
.markdown-editor-toolbar {
  display: flex;
  min-height: 42px;
  align-items: center;
  justify-content: space-between;
  gap: var(--p-space-8);
  padding: var(--p-space-4) var(--p-space-8);
  border-bottom: 1px solid var(--p-color-border-subtle);
  background: var(--p-color-surface-muted);
}
.markdown-editor-tools,
.markdown-editor-mode {
  display: flex;
  align-items: center;
  gap: 2px;
}
.markdown-editor-tools button,
.markdown-editor-mode button {
  display: inline-grid;
  min-width: 32px;
  min-height: 32px;
  place-items: center;
  padding-inline: 7px;
  border-radius: var(--p-radius-small);
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
  transition: background-color var(--p-motion-fast) var(--p-motion-easing), color var(--p-motion-fast) var(--p-motion-easing);
}
.markdown-editor-tools button:hover:not(:disabled),
.markdown-editor-mode button:hover:not(:disabled) { background: var(--p-color-hover); color: var(--p-color-text); }
.markdown-editor-mode button[aria-selected='true'] { background: var(--p-color-surface-raised); color: var(--p-color-text); font-weight: 600; }
.markdown-editor-tools button:disabled { opacity: .45; cursor: not-allowed; }
.markdown-editor-input {
  min-height: 220px;
  border: 0;
  border-radius: 0;
  box-shadow: none;
  resize: vertical;
}
.markdown-editor-input:focus { border: 0; box-shadow: none; }
.markdown-editor-preview {
  min-height: 220px;
  padding: var(--p-space-12) var(--p-space-16);
  overflow: auto;
}
.markdown-editor-hint {
  padding: 0 var(--p-space-12) var(--p-space-8);
  color: var(--p-color-text-secondary);
  font: var(--p-type-caption);
}
@media (max-width: 639px) {
  .markdown-editor-toolbar { align-items: flex-start; flex-direction: column; }
  .markdown-editor-mode { align-self: stretch; }
  .markdown-editor-mode button { flex: 1; }
}
@media (prefers-reduced-motion: reduce) {
  .markdown-editor-tools button,
  .markdown-editor-mode button { transition: none; }
}
</style>
