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
const editingPublished = computed(() => editing.value?.status === 'published')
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
  const requiresReview = editing.value.status === 'published'
  try {
    const { data } = await releaseNotes.save(editing.value)
    if (!props.review) return
    editing.value = data
    if (publish && !requiresReview) await releaseNotes.publish(data)
    editing.value = undefined
    app.showSuccess(t(publish && !requiresReview ? 'releases.sent' : requiresReview ? 'releases.resubmitted' : 'releases.saved'))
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
              <PButton size="compact" @click="editing = { ...entry }; error = ''">{{ t('common.edit') }}</PButton>
            </template>
          </PRecordCard>
          <article v-else class="release-public-record release-timeline-content">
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
          <p v-if="editingPublished" class="review-notice">{{ t('releases.publishedEditNotice') }}</p>
          <p v-if="error" role="alert">{{ error }}</p>
        </div>
        <template #footer>
          <PButton :disabled="saving || !editing?.title.trim()" @click="save(false)">{{ t(editingPublished ? 'releases.resubmit' : 'releases.save') }}</PButton>
          <PButton v-if="!editingPublished" variant="primary" :disabled="saving || !editing?.title.trim() || !editing?.content.trim()" @click="save(true)">{{ t('releases.publish') }}</PButton>
        </template>
      </PDialog>
    </section>
  </AppLayout>
</template>

<style scoped>
.notes {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-24);
  width: min(100%, 1120px);
  margin-inline: auto;
  color: var(--p-color-text);
  background: transparent;
}

.notes-review { width: min(100%, 1180px); }
.notes :deep(.p-page-header) { margin-block-end: 0; }
.notes :deep(.p-page-header .p-actions) { gap: var(--p-space-8); }

.release-timeline {
  --release-rail-size: 24px;
  --release-timeline-gap: 16px;
  display: grid;
  gap: 0;
  min-width: 0;
}

.release-timeline-item {
  position: relative;
  display: grid;
  grid-template-columns: var(--release-rail-size) minmax(0, 1fr);
  gap: var(--release-timeline-gap);
  min-width: 0;
}

.release-timeline-rail {
  position: relative;
  min-height: 100%;
}

.release-timeline-rail::after {
  content: '';
  position: absolute;
  inset-block: 24px -1px;
  left: 11px;
  width: 1px;
  background: var(--p-color-border-subtle);
}

.release-timeline-item:last-child .release-timeline-rail::after { display: none; }

.release-timeline-node {
  position: relative;
  z-index: 1;
  display: grid;
  width: var(--release-rail-size);
  height: var(--release-rail-size);
  place-items: center;
  border: 1px solid var(--p-color-border-control);
  border-radius: var(--p-radius-round);
  background: var(--p-color-canvas);
}

.release-timeline-node span {
  width: 7px;
  height: 7px;
  border-radius: var(--p-radius-round);
  background: var(--p-color-brand);
}

.release-timeline-content {
  min-width: 0;
  margin-block-end: var(--p-space-16);
}

.release-timeline-item:last-child .release-timeline-content { margin-block-end: 0; }

.release-review-record,
.release-public-record {
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface-raised);
  box-shadow: none;
}

.release-review-record {
  padding: var(--p-space-20);
  gap: var(--p-space-16);
}

.release-review-identity {
  display: grid;
  min-width: 0;
  gap: var(--p-space-4);
}

.release-review-identity strong { font: var(--p-type-section); }
.release-review-identity > span,
.release-review-record time,
.meta { color: var(--p-color-text-secondary); font: var(--p-type-caption); }

.release-review-record :deep(.p-record-summary) {
  grid-template-columns: minmax(0, 1fr);
  gap: 0;
}

.release-review-record :deep(.p-record-footer) {
  align-items: center;
  padding-block-start: var(--p-space-12);
  border-block-start: 1px solid var(--p-color-border-subtle);
}

.release-public-record {
  display: grid;
  grid-template-columns: minmax(120px, 152px) minmax(0, 1fr);
  gap: var(--p-space-24);
  padding: var(--p-space-20) var(--p-space-24);
  overflow-wrap: anywhere;
}

.meta {
  display: flex;
  flex-direction: column;
  gap: var(--p-space-4);
  padding-block-start: 2px;
  white-space: nowrap;
}

code { font: var(--p-type-code); color: var(--p-color-text-secondary); }
.copy { min-width: 0; }
.copy h2 { font: var(--p-type-section); color: var(--p-color-text); }
.editor { display: grid; gap: var(--p-space-16); }
[role=alert] { color: var(--p-color-danger); }
.review-notice { color: var(--p-color-text-secondary); font: var(--p-type-caption); line-height: 1.5; }

/* Keep rich text inside the release surface aligned with the local system tokens. */
.notes :deep(.markdown-body) {
  color: var(--p-color-text);
  font: var(--p-type-body);
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.notes :deep(.markdown-body > :first-child) { margin-block-start: 0; }
.notes :deep(.markdown-body > :last-child) { margin-block-end: 0; }
.notes :deep(.markdown-body h1),
.notes :deep(.markdown-body h2),
.notes :deep(.markdown-body h3),
.notes :deep(.markdown-body h4) {
  color: var(--p-color-text);
  border-color: var(--p-color-border-subtle);
}

.notes :deep(.markdown-body h1) { margin-block: 0 var(--p-space-16); font: var(--p-type-page); }
.notes :deep(.markdown-body h2) { margin-block: var(--p-space-24) var(--p-space-12); font: var(--p-type-section); }
.notes :deep(.markdown-body h3) { margin-block: var(--p-space-20) var(--p-space-8); font: var(--p-type-section); }
.notes :deep(.markdown-body h4) { margin-block: var(--p-space-16) var(--p-space-8); font: var(--p-type-body-large); font-weight: 600; }
.notes :deep(.markdown-body p) { margin-block: 0 var(--p-space-12); }
.notes :deep(.markdown-body ul),
.notes :deep(.markdown-body ol) { margin-block: 0 var(--p-space-12); }
.notes :deep(.markdown-body li) { padding-inline-start: var(--p-space-4); }
.notes :deep(.markdown-body li::marker) { color: var(--p-color-brand); }
.notes :deep(.markdown-body a) { color: var(--p-color-brand); }
.notes :deep(.markdown-body blockquote) {
  margin-block: var(--p-space-16);
  border-inline-start-color: var(--p-color-brand);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}
.notes :deep(.markdown-body code) {
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-small);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text);
}
.notes :deep(.markdown-body pre) {
  border-color: var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted);
}
.notes :deep(.markdown-body hr) { margin-block: var(--p-space-20); border-color: var(--p-color-border-subtle); }

@media (max-width: 640px) {
  .notes { gap: var(--p-space-20); }
  .notes :deep(.p-page-header .p-actions) { width: 100%; justify-content: space-between; }
  .release-timeline { --release-rail-size: 20px; --release-timeline-gap: 12px; }
  .release-timeline-rail::after { inset-block-start: 20px; left: 9px; }
  .release-timeline-node span { width: 6px; height: 6px; }
  .release-review-record { padding: var(--p-space-16); gap: var(--p-space-12); }
  .release-public-record { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); padding: var(--p-space-16); }
  .meta { flex-direction: row; flex-wrap: wrap; justify-content: space-between; gap: var(--p-space-8); padding-block-start: 0; }
}
</style>
