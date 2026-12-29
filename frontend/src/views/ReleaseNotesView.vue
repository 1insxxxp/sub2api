<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { releaseNotes, type ReleaseNote } from '@/api/releaseNotes'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PDialog, PEmptyState, PErrorState, PFormField, PIconButton, PInput, PPageHeader, PRecordCard, PSegmentedControl, PSkeleton, PStatusBadge } from '@/components/passion'
import MarkdownEditor from '@/components/common/MarkdownEditor.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { mergeReleaseNotesByVersion } from '@/utils/release-notes'
import { renderMarkdown } from '@/utils/markdown'

const props = defineProps<{ review?: boolean }>()
const { t, locale } = useI18n()
const app = useAppStore()
const appearance = usePassionAppearance()
const entries = ref<ReleaseNote[]>([])
const tab = ref('draft')
const editing = ref<ReleaseNote>()
const loading = ref(false)
const failed = ref(false)
const saving = ref(false)
const error = ref('')
const renderedContent = (content: string) => renderMarkdown(content)
const visible = computed(() => {
  const filtered = entries.value.filter(item => item.status === (props.review ? tab.value : 'published'))
  return props.review && tab.value === 'draft' ? filtered : mergeReleaseNotesByVersion(filtered)
})
const date = (value: string) => new Date(value).toLocaleDateString(locale.value, { dateStyle: 'medium' })
let request = 0
async function load() {
  const id = ++request
  loading.value = true
  failed.value = false
  try {
    const { data } = await releaseNotes.list(!!props.review)
    if (id === request) entries.value = data
  } catch { if (id === request) failed.value = true }
  finally { if (id === request) loading.value = false }
}
watch(() => props.review, () => {
  entries.value = []
  editing.value = undefined
  tab.value = 'draft'
  void load()
}, { immediate: true })

async function save(publish: boolean) {
  if (!editing.value || saving.value || !props.review) return
  saving.value = true
  error.value = ''
  try {
    const { data } = await releaseNotes.save(editing.value)
    if (!props.review) return
    editing.value = data
    if (publish) await releaseNotes.publish(data)
    editing.value = undefined
    app.showSuccess(t(publish ? 'releases.sent' : 'releases.saved'))
    await load()
  } catch (e) {
    error.value = t((e as { status?: number }).status === 409 ? 'releases.conflict' : 'common.operationFailed')
  } finally { saving.value = false }
}
</script>

<template>
  <AppLayout>
    <section v-bind="appearance" class="passion-ui notes" :class="{ 'notes-review': review }" :aria-label="t(review ? 'nav.reviewNotes' : 'nav.releaseNotes')">
      <PPageHeader :title="t(review ? 'nav.reviewNotes' : 'nav.releaseNotes')" :description="review ? t('releases.adminDescription') : undefined">
        <template v-if="review" #actions>
          <PSegmentedControl v-model="tab" :label="t('nav.reviewNotes')" :options="['draft','published'].map(value => ({ value, label: t(`releases.${value}`) }))" />
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" />
        </template>
      </PPageHeader>
      <PSkeleton v-if="loading" :lines="4" height="44px" />
      <PErrorState v-else-if="failed" :title="t('common.error')" :message="t('common.loadFailed')" retryable :retry-label="t('common.retry')" @retry="load" />
      <PEmptyState v-else-if="!visible.length" :title="t('releases.empty')" illustration="empty" />
      <div v-else class="release-timeline" data-test="release-timeline">
        <div v-for="entry in visible" :key="entry.id" class="release-timeline-item">
          <div class="release-timeline-rail" aria-hidden="true">
            <span class="release-timeline-node"><span /></span>
          </div>
          <PRecordCard v-if="review" class="release-review-record release-timeline-content">
            <template #identity>
              <div class="release-review-identity">
                <strong>{{ entry.title }}</strong>
                <span><code>v{{ entry.version }}</code><template v-if="entry.build_commit"> · {{ entry.build_commit.slice(0, 9) }}</template></span>
              </div>
            </template>
            <template #status>
              <PStatusBadge :tone="entry.status === 'published' ? 'success' : 'warning'" :label="t(`releases.${entry.status}`)" />
            </template>
            <template #summary><div class="markdown-body release-review-content" v-html="renderedContent(entry.content)" /></template>
            <template #details><time :datetime="entry.published_at || entry.updated_at">{{ date(entry.published_at || entry.updated_at) }}</time></template>
            <template #actions>
              <PButton v-if="entry.status === 'draft'" size="compact" @click="editing = { ...entry }; error = ''">{{ t('common.edit') }}</PButton>
            </template>
          </PRecordCard>
          <article v-else class="release-timeline-content">
            <div class="meta">
              <time :datetime="entry.published_at || entry.updated_at">{{ date(entry.published_at || entry.updated_at) }}</time>
              <code>v{{ entry.version }}</code>
            </div>
            <div class="copy">
              <h2>{{ entry.title }}</h2>
              <div class="markdown-body" v-html="renderedContent(entry.content)" />
            </div>
          </article>
        </div>
      </div>
      <PDialog v-if="review" :open="!!editing" width="wide" :title="t('releases.edit')" :dismissible="!saving" :close-label="t('common.close')" @close="editing = undefined">
        <div v-if="editing" class="editor">
          <PFormField id="release-title" v-slot="{ controlId }" :label="t('releases.title')" required>
            <PInput :id="controlId" v-model="editing.title" :disabled="saving" maxlength="200" required />
          </PFormField>
          <PFormField id="release-content" v-slot="{ controlId }" :label="t('releases.content')">
            <MarkdownEditor
              :id="controlId"
              v-model="editing.content"
              :disabled="saving"
              :max-length="20000"
              required
              :rows="12"
              :aria-label="t('releases.content')"
              :edit-label="t('releases.editMode')"
              :preview-label="t('releases.preview')"
              :format-hint="t('releases.formatHint')"
            />
          </PFormField>
          <p v-if="error" role="alert">{{ error }}</p>
        </div>
        <template #footer>
          <PButton :disabled="saving || !editing?.title.trim()" @click="save(false)">{{ t('releases.save') }}</PButton>
          <PButton variant="primary" :disabled="saving || !editing?.title.trim() || !editing?.content.trim()" @click="save(true)">{{ t('releases.publish') }}</PButton>
        </template>
      </PDialog>
    </section>
  </AppLayout>
</template>

<style scoped>
.notes { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); max-width: 960px; margin-inline: auto; color: var(--p-color-text); }
.notes-review { max-width: 1120px; }
.notes :deep(.p-page-header) { margin-block-end: 0; }
.notes :deep(.p-page-header .p-actions) { gap: var(--p-space-8); }
.release-timeline { display: grid; gap: 0; }
.release-timeline-item { position: relative; display: grid; grid-template-columns: 28px minmax(0, 1fr); gap: var(--p-space-16); min-width: 0; }
.release-timeline-rail { position: relative; min-height: 100%; }
.release-timeline-rail::after { content: ''; position: absolute; left: 13px; top: 28px; bottom: -1px; width: 1px; background: var(--p-color-border-subtle); }
.release-timeline-item:last-child .release-timeline-rail::after { display: none; }
.release-timeline-node { position: relative; z-index: 1; display: grid; width: 28px; height: 28px; place-items: center; border: 1px solid var(--p-color-border-control); border-radius: 999px; background: var(--p-color-surface); box-shadow: 0 0 0 5px var(--p-color-canvas); }
.release-timeline-node span { width: 8px; height: 8px; border-radius: 999px; background: var(--p-color-brand); }
.release-timeline-content { min-width: 0; margin-bottom: var(--p-space-20); }
.release-timeline-item:last-child .release-timeline-content { margin-bottom: 0; }
.release-review-list { display: grid; gap: var(--p-space-12); }
.release-review-identity { display: grid; min-width: 0; gap: 3px; }
.release-review-identity > span,
.release-review-record time { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.release-review-content { color: var(--p-color-text); font: var(--p-type-body); line-height: 1.65; white-space: pre-wrap; overflow-wrap: anywhere; }
.release-review-record :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); }
.release-review-record :deep(.p-record-footer) { align-items: center; }
article { display: grid; grid-template-columns: 168px minmax(0, 1fr); gap: 24px; padding: var(--p-space-16) var(--p-space-20); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: color-mix(in srgb, var(--p-color-surface) 92%, transparent); overflow-wrap: anywhere; }
.meta { display: flex; flex-direction: column; gap: 6px; font-size: 13px; color: var(--p-color-text-secondary); }
code { font-size: 12px; }
h2 { font-size: 20px; font-weight: 600; line-height: 26px; }
.copy p { white-space: pre-wrap; font-size: 14px; line-height: 1.7; margin-top: 12px; }
.editor { display: grid; gap: 16px; }
[role=alert] { color: var(--p-color-danger); }
@media (max-width: 640px) {
  .notes { gap: var(--p-space-16); }
  .notes :deep(.p-page-header .p-actions) { width: 100%; justify-content: space-between; }
  .release-timeline-item { grid-template-columns: 22px minmax(0, 1fr); gap: var(--p-space-12); }
  .release-timeline-rail::after { left: 10px; top: 24px; }
  .release-timeline-node { width: 22px; height: 22px; box-shadow: 0 0 0 4px var(--p-color-canvas); }
  .release-timeline-node span { width: 7px; height: 7px; }
  article { grid-template-columns: minmax(0, 1fr); gap: 12px; padding: var(--p-space-12); }
  .meta { flex-direction: row; flex-wrap: wrap; justify-content: space-between; }
  h2 { font-size: 18px; }
}
</style>
