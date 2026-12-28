<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { releaseNotes, type ReleaseNote } from '@/api/releaseNotes'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PDialog, PEmptyState, PErrorState, PFormField, PIconButton, PInput, PSegmentedControl, PSkeleton, PTextarea } from '@/components/passion'

const props = defineProps<{ review?: boolean }>()
const { t, locale } = useI18n()
const app = useAppStore()
const entries = ref<ReleaseNote[]>([])
const tab = ref('draft')
const editing = ref<ReleaseNote>()
const loading = ref(false)
const failed = ref(false)
const saving = ref(false)
const error = ref('')
const visible = computed(() => entries.value.filter(item => item.status === (props.review ? tab.value : 'published')))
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
    <section class="passion-ui notes" :aria-label="t(review ? 'nav.reviewNotes' : 'nav.releaseNotes')">
      <header v-if="review">
        <PSegmentedControl v-model="tab" :label="t('nav.reviewNotes')" :options="['draft','published'].map(value => ({ value, label: t(`releases.${value}`) }))" />
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" />
      </header>
      <PSkeleton v-if="loading" :lines="4" height="44px" />
      <PErrorState v-else-if="failed" :title="t('common.error')" :message="t('common.loadFailed')" retryable :retry-label="t('common.retry')" @retry="load" />
      <PEmptyState v-else-if="!visible.length" :title="t('releases.empty')" illustration="empty" />
      <template v-else>
        <article v-for="entry in visible" :key="entry.id">
          <div class="meta">
            <time :datetime="entry.published_at || entry.updated_at">{{ new Date(entry.published_at || entry.updated_at).toLocaleDateString(locale, { dateStyle: 'medium' }) }}</time>
            <code>v{{ entry.version }}<template v-if="review"> · {{ entry.build_commit?.slice(0, 9) }}</template></code>
          </div>
          <div class="copy">
            <header>
              <h2>{{ entry.title }}</h2>
              <PButton v-if="review && entry.status === 'draft'" size="compact" @click="editing = { ...entry }; error = ''">{{ t('common.edit') }}</PButton>
            </header>
            <p>{{ entry.content }}</p>
          </div>
        </article>
      </template>
      <PDialog v-if="review" :open="!!editing" width="wide" :title="t('releases.edit')" :dismissible="!saving" :close-label="t('common.close')" @close="editing = undefined">
        <div v-if="editing" class="editor">
          <PFormField id="release-title" v-slot="{ controlId }" :label="t('releases.title')" required>
            <PInput :id="controlId" v-model="editing.title" :disabled="saving" maxlength="200" required />
          </PFormField>
          <PFormField id="release-content" v-slot="{ controlId }" :label="t('releases.content')">
            <PTextarea :id="controlId" v-model="editing.content" :disabled="saving" :rows="12" maxlength="20000" />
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
.notes { max-width: 960px; margin-inline: auto; color: var(--p-color-text); }
header { display: flex; align-items: center; gap: 12px; justify-content: space-between; }
article { display: grid; grid-template-columns: 168px minmax(0, 1fr); gap: 24px; padding-block: 28px; overflow-wrap: anywhere; }
article + article { border-top: 1px solid var(--p-color-border-subtle); }
.meta { display: flex; flex-direction: column; gap: 6px; font-size: 13px; color: var(--p-color-text-secondary); }
code { font-size: 12px; }
h2 { font-size: 20px; font-weight: 600; line-height: 26px; }
.copy p { white-space: pre-wrap; font-size: 14px; line-height: 1.7; margin-top: 12px; }
.editor { display: grid; gap: 16px; }
[role=alert] { color: var(--p-color-danger); }
@media (max-width: 640px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 12px; padding-block: 20px; }
  .meta { flex-direction: row; flex-wrap: wrap; justify-content: space-between; }
  h2 { font-size: 18px; }
}
</style>
