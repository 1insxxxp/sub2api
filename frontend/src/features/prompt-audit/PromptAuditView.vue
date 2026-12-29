<template>
  <AppLayout>
    <div class="audit-page">
      <PPageHeader
        :title="t('admin.promptAudit.title')"
        :description="t('admin.promptAudit.description')"
      />
      <PInlineAlert v-if="loadErrors.config && !draft" urgent tone="danger">
        {{ loadErrors.config }}
        <template #actions><PButton size="compact" @click="loadConfig">{{ t('admin.promptAudit.actions.retry') }}</PButton></template>
      </PInlineAlert>
      <PTabs v-else v-model="activeTab" :label="t('admin.promptAudit.title')" :items="pageTabs" :lazy="false">
        <template #panel="{ value }">
          <div v-if="value === 'events'" class="audit-section" data-test="tab-panel-events">
            <PInlineAlert v-if="draft?.enabled && !draft.store_pass_events" data-test="pass-events-disabled-notice" tone="warning">
              {{ t('admin.promptAudit.events.passEventsDisabled') }}
              <template #actions>
                <PButton variant="ghost" size="compact" @click="activeTab = 'config'">{{ t('admin.promptAudit.events.openConfiguration') }}</PButton>
              </template>
            </PInlineAlert>
            <EventWorkspace
              :events="events.items"
              :total="events.total"
              :page="events.page"
              :page-size="events.page_size"
              :filters="filters"
              :selected-ids="selectedEventIds"
              :loading="loading.events"
              :error="loadErrors.events"
              @filters-change="handleFiltersChanged"
              @search="applyEventFilters"
              @selection="selectedEventIds = $event"
              @page="changePage"
              @page-size="changePageSize"
              @view="openEvent"
              @delete="requestSingleDelete"
              @batch-delete="requestBatchDelete"
              @preview-delete="requestFilterDeletePreview"
            />
          </div>
          <div v-else class="audit-config" data-test="tab-panel-config">
            <section v-if="draft" class="audit-section">
              <div class="audit-heading">
                <small>{{ t('admin.promptAudit.configVersion', { version: draft.config_version }) }}
                  <time v-if="draft.updated_at" :datetime="draft.updated_at"> · {{ formatDate(draft.updated_at) }}</time>
                </small>
              </div>
              <div class="audit-switches">
                <PSwitch :label="t('admin.promptAudit.saveBar.enabled')" :aria-label="t('admin.promptAudit.saveBar.enabled')" :model-value="draft.enabled" data-test="enabled-toggle" @update:model-value="setEnabled" />
                <PSwitch :label="t('admin.promptAudit.saveBar.blocking')" :aria-label="t('admin.promptAudit.saveBar.blocking')" :model-value="draft.blocking_enabled" :disabled="!draft.enabled" data-test="blocking-toggle" @update:model-value="setBlocking" />
                <PSwitch :label="t('admin.promptAudit.saveBar.blockingLatestTurnOnly')" :aria-label="t('admin.promptAudit.saveBar.blockingLatestTurnOnly')" :model-value="draft.blocking_latest_turn_only" :disabled="!draft.enabled || !draft.blocking_enabled" data-test="blocking-latest-turn-only-toggle" @update:model-value="replaceDraft({ ...draft!, blocking_latest_turn_only: $event })" />
                <PSwitch :label="t('admin.promptAudit.saveBar.storePass')" :aria-label="t('admin.promptAudit.saveBar.storePass')" :model-value="draft.store_pass_events" data-test="store-pass-toggle" @update:model-value="replaceDraft({ ...draft!, store_pass_events: $event })" />
              </div>
            </section>
            <RuntimeOverview :runtime="runtime" :loading="loading.runtime" :error="loadErrors.runtime" @refresh="loadRuntime" />
            <template v-if="draft">
              <EndpointPool :endpoints="draft.endpoints" :probe-results="probeResults" :probing-ids="probingIds"
                @update:endpoints="updateEndpoints" @probe="runProbe" />
              <PInlineAlert v-if="loadErrors.groups" tone="warning" urgent>{{ loadErrors.groups }}</PInlineAlert>
              <PolicyPanel :draft="draft" :groups="groups" @update:draft="replaceDraft" />
            </template>
          </div>
        </template>
      </PTabs>
      <div v-if="draft && activeTab === 'config'" class="audit-save">
        <span role="status" :class="{ changed: dirty }">{{ dirty ? t('admin.promptAudit.saveBar.dirty') : t('admin.promptAudit.saveBar.synced') }}</span>
        <PButton :disabled="!dirty || loading.saving" @click="resetDraft">{{ t('common.reset') }}</PButton>
        <PButton variant="primary" :disabled="!dirty" :loading="loading.saving" data-test="save-config" @click="saveConfig">
          {{ loading.saving ? t('common.saving') : t('common.save') }}
        </PButton>
      </div>
    </div>
    <PDialog :open="showBlockingConfirmation" :title="t('admin.promptAudit.blockingConfirm.title')" :close-label="t('common.close')"
      @close="showBlockingConfirmation = false">
      {{ t('admin.promptAudit.blockingConfirm.message') }}
      <template #footer>
        <PButton @click="showBlockingConfirmation = false">{{ t('common.cancel') }}</PButton>
        <PButton variant="danger" data-test="confirm-action" @click="confirmBlocking">{{ t('admin.promptAudit.blockingConfirm.confirm') }}</PButton>
      </template>
    </PDialog>
    <PDialog :open="!!deleteRequest.mode" :title="t('admin.promptAudit.events.deleteConfirmTitle')" :close-label="t('common.close')" @close="clearDeleteRequest">
      {{ t('admin.promptAudit.events.deleteConfirmMessage', { count: deleteRequest.ids.length }) }}
      <template #footer>
        <PButton @click="clearDeleteRequest">{{ t('common.cancel') }}</PButton>
        <PButton variant="danger" data-test="confirm-action" @click="confirmIDDelete">{{ t('common.delete') }}</PButton>
      </template>
    </PDialog>
    <FilterDeleteDialog
      :show="showFilterDelete"
      :initial-filters="filters"
      :preview="deletePreview"
      :previewing="loading.previewing"
      :deleting="loading.deleting"
      @close="closeFilterDelete"
      @preview="runFilterDeletePreview"
      @confirm="confirmFilterDelete"
      @criteria-change="clearDeletePreview"
    />
    <EventDetailDialog :show="showEventDetail" :event="activeEvent" :loading="loading.detail" @close="closeEventDetail" />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PDialog, PInlineAlert, PPageHeader, PSwitch, PTabs } from '@/components/passion'
import { useAppStore } from '@/stores/app'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import RuntimeOverview from './components/RuntimeOverview.vue'
import EndpointPool from './components/EndpointPool.vue'
import PolicyPanel from './components/PolicyPanel.vue'
import EventWorkspace from './components/EventWorkspace.vue'
import EventDetailDialog from './components/EventDetailDialog.vue'
import FilterDeleteDialog from './components/FilterDeleteDialog.vue'
import promptAuditAPI from './api'
import type {
  PromptAuditDraft,
  PromptAuditEndpointDraft,
  PromptAuditEvent,
  PromptAuditGroup,
  PromptAuditRuntime,
  PromptDeletePreview,
  PromptEventFilters,
  PromptEventPage,
  PromptLoadErrors,
  PromptProbeResult,
} from './types'
import { buildUpdateRequest, cloneData, configToDraft, draftFingerprint, emptyEventFilters } from './viewModel'

const { t, locale } = useI18n()
const appStore = useAppStore()
type PromptAuditPageTab = 'config' | 'events'
const activeTab = ref<PromptAuditPageTab>('events')
const pageTabs = computed(() => [
  { value: 'events' as const, label: t('admin.promptAudit.tabs.events') },
  { value: 'config' as const, label: t('admin.promptAudit.tabs.config') },
])
const serverConfig = ref<PromptAuditDraft | null>(null)
const draft = ref<PromptAuditDraft | null>(null)
const runtime = ref<PromptAuditRuntime | null>(null)
const groups = ref<PromptAuditGroup[]>([])
const events = reactive<PromptEventPage>({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
const filters = ref<PromptEventFilters>(emptyEventFilters())
const appliedFilters = ref<PromptEventFilters>(emptyEventFilters())
const selectedEventIds = ref<number[]>([])
const activeEvent = ref<PromptAuditEvent | null>(null)
const showEventDetail = ref(false)
const probeResults = reactive<Record<string, PromptProbeResult>>({})
const probingIds = ref<string[]>([])
const showFilterDelete = ref(false)
const deletePreview = ref<PromptDeletePreview | null>(null)
const deletePreviewFilters = ref<PromptEventFilters | null>(null)
let previewRevision = 0
const showBlockingConfirmation = ref(false)
const deleteRequest = reactive<{ mode: '' | 'single' | 'batch'; ids: number[] }>({ mode: '', ids: [] })
const loading = reactive({ config: false, runtime: false, groups: false, events: false, saving: false, detail: false, deleting: false, previewing: false })
const loadErrors = reactive<PromptLoadErrors>({ config: '', runtime: '', groups: '', events: '' })
const dirty = computed(() => draftFingerprint(draft.value) !== draftFingerprint(serverConfig.value))

function errorMessage(error: unknown, fallbackKey: string): string {
  const code = extractApiErrorCode(error)
  if (code) {
    const key = `admin.promptAudit.errors.${code}`
    const translated = t(key)
    if (translated !== key) return translated
  }
  return extractApiErrorMessage(error, t(fallbackKey))
}

async function loadConfig() {
  loading.config = true
  loadErrors.config = ''
  try {
    const config = await promptAuditAPI.getConfig()
    serverConfig.value = configToDraft(config)
    draft.value = configToDraft(config)
  } catch (error) {
    loadErrors.config = errorMessage(error, 'admin.promptAudit.errors.loadConfig')
  } finally {
    loading.config = false
  }
}
async function loadRuntime() {
  loading.runtime = true
  loadErrors.runtime = ''
  try { runtime.value = await promptAuditAPI.getRuntime() }
  catch (error) { loadErrors.runtime = errorMessage(error, 'admin.promptAudit.errors.loadRuntime') }
  finally { loading.runtime = false }
}
async function loadGroups() {
  loading.groups = true
  loadErrors.groups = ''
  try { groups.value = await promptAuditAPI.listGroups() }
  catch (error) { loadErrors.groups = errorMessage(error, 'admin.promptAudit.errors.loadGroups') }
  finally { loading.groups = false }
}
async function loadEvents() {
  loading.events = true
  loadErrors.events = ''
  try {
    const result = await promptAuditAPI.listEvents(appliedFilters.value, events.page, events.page_size)
    Object.assign(events, result)
    selectedEventIds.value = []
  } catch (error) {
    loadErrors.events = errorMessage(error, 'admin.promptAudit.errors.loadEvents')
  } finally {
    loading.events = false
  }
}
async function loadInitial() {
  await Promise.allSettled([loadConfig(), loadRuntime(), loadGroups(), loadEvents()])
}

function replaceDraft(value: PromptAuditDraft) { draft.value = cloneData(value) }
function updateEndpoints(value: PromptAuditEndpointDraft[]) {
  if (!draft.value) return
  replaceDraft({ ...draft.value, endpoints: value })
}
function setEnabled(value: boolean) {
  if (!draft.value) return
  replaceDraft({ ...draft.value, enabled: value, blocking_enabled: value ? draft.value.blocking_enabled : false })
}
function setBlocking(value: boolean) {
  if (!draft.value || !draft.value.enabled) return
  if (value && !draft.value.blocking_enabled) { showBlockingConfirmation.value = true; return }
  replaceDraft({ ...draft.value, blocking_enabled: value })
}
function confirmBlocking() {
  showBlockingConfirmation.value = false
  if (draft.value) replaceDraft({ ...draft.value, blocking_enabled: true })
}
function resetDraft() {
  if (serverConfig.value) draft.value = cloneData(serverConfig.value)
}
async function saveConfig() {
  if (!draft.value || !dirty.value) return
  loading.saving = true
  try {
    const saved = await promptAuditAPI.updateConfig(buildUpdateRequest(draft.value))
    serverConfig.value = configToDraft(saved)
    draft.value = configToDraft(saved)
    appStore.showSuccess(t('admin.promptAudit.messages.saved'))
    await loadRuntime()
  } catch (error) {
    const code = extractApiErrorCode(error)
    appStore.showError(errorMessage(error, code === 'prompt_audit_config_conflict' ? 'admin.promptAudit.errors.prompt_audit_config_conflict' : 'admin.promptAudit.errors.saveConfig'))
  } finally {
    loading.saving = false
  }
}
async function runProbe(endpoint: PromptAuditEndpointDraft) {
  if (probingIds.value.includes(endpoint.id)) return
  probingIds.value = [...probingIds.value, endpoint.id]
  try {
    const result = await promptAuditAPI.probeEndpoint(endpoint)
    probeResults[endpoint.id] = result
    if (result.ok) appStore.showSuccess(t('admin.promptAudit.messages.probeSucceeded'))
    else appStore.showError(`${result.error_code || result.status}: ${result.message}`)
  } catch (error) {
    appStore.showError(errorMessage(error, 'admin.promptAudit.errors.probe'))
  } finally {
    probingIds.value = probingIds.value.filter((id) => id !== endpoint.id)
  }
}

function handleFiltersChanged(value: PromptEventFilters) {
  filters.value = cloneData(value)
  clearDeletePreview()
}
function applyEventFilters(value: PromptEventFilters) {
  filters.value = cloneData(value)
  appliedFilters.value = cloneData(value)
  events.page = 1
  clearDeletePreview()
  void loadEvents()
}
function changePage(value: number) { events.page = value; void loadEvents() }
function changePageSize(value: number) { events.page_size = value; events.page = 1; void loadEvents() }
async function openEvent(id: number) {
  showEventDetail.value = true
  loading.detail = true
  activeEvent.value = null
  try { activeEvent.value = await promptAuditAPI.getEvent(id) }
  catch (error) { appStore.showError(errorMessage(error, 'admin.promptAudit.errors.loadDetail')); showEventDetail.value = false }
  finally { loading.detail = false }
}
function closeEventDetail() { showEventDetail.value = false; activeEvent.value = null }
function requestSingleDelete(id: number) { deleteRequest.mode = 'single'; deleteRequest.ids = [id] }
function requestBatchDelete() { if (selectedEventIds.value.length) { deleteRequest.mode = 'batch'; deleteRequest.ids = [...selectedEventIds.value] } }
function clearDeleteRequest() { deleteRequest.mode = ''; deleteRequest.ids = [] }
async function confirmIDDelete() {
  const mode = deleteRequest.mode
  const ids = [...deleteRequest.ids]
  clearDeleteRequest()
  if (!mode || ids.length === 0) return
  loading.deleting = true
  try {
    const result = mode === 'single' ? await promptAuditAPI.deleteEvent(ids[0]) : await promptAuditAPI.batchDeleteEvents(ids)
    appStore.showSuccess(t('admin.promptAudit.messages.deleted', { count: result.deleted_events }))
    await Promise.allSettled([loadEvents(), loadRuntime()])
  } catch (error) { appStore.showError(errorMessage(error, 'admin.promptAudit.errors.delete')) }
  finally { loading.deleting = false }
}
function clearDeletePreview() {
  previewRevision++
  loading.previewing = false
  deletePreview.value = null
  deletePreviewFilters.value = null
}
function requestFilterDeletePreview() {
  clearDeletePreview()
  showFilterDelete.value = true
}
function closeFilterDelete() {
  showFilterDelete.value = false
  clearDeletePreview()
}
async function runFilterDeletePreview(value: PromptEventFilters) {
  const revision = ++previewRevision
  loading.previewing = true
  try {
    const result = await promptAuditAPI.previewDelete(value)
    if (revision !== previewRevision) return
    deletePreview.value = result
    deletePreviewFilters.value = cloneData(value)
  } catch (error) {
    if (revision !== previewRevision) return
    clearDeletePreview()
    appStore.showError(errorMessage(error, 'admin.promptAudit.errors.previewDelete'))
  } finally {
    if (revision === previewRevision) loading.previewing = false
  }
}
async function confirmFilterDelete(filters?: PromptEventFilters) {
  if (loading.deleting) return
  loading.deleting = true
  try {
    let preview = deletePreview.value
    let previewFilters = deletePreviewFilters.value ? cloneData(deletePreviewFilters.value) : null
    // One-click path: no fresh preview (never requested, or cleared by a
    // criteria change) — mint the confirmation token on the fly from the
    // criteria the dialog just emitted, then delete in the same action.
    if ((!preview || !previewFilters) && filters) {
      preview = await promptAuditAPI.previewDelete(filters)
      previewFilters = cloneData(filters)
    }
    if (!preview || !previewFilters) return
    const result = await promptAuditAPI.deleteEventsByFilter(previewFilters, preview)
    closeFilterDelete()
    appStore.showSuccess(t('admin.promptAudit.messages.deleted', { count: result.deleted_events }))
    await Promise.allSettled([loadEvents(), loadRuntime()])
  } catch (error) {
    clearDeletePreview()
    appStore.showError(errorMessage(error, 'admin.promptAudit.errors.deleteConfirmation'))
  } finally { loading.deleting = false }
}
function formatDate(value: string): string {
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'medium' }).format(new Date(value))
}

onMounted(loadInitial)
</script>

<style scoped>
.audit-page { container-type: inline-size; color: var(--p-color-text); font: var(--p-type-body); overflow-wrap: anywhere; }
.audit-config { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); }
.audit-config > section + section { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-20); }
.audit-page :deep(.audit-section) { display: grid; gap: var(--p-space-16); grid-template-columns: minmax(0, 1fr); }
.audit-page :deep(.audit-heading) { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: var(--p-space-8); }
.audit-page :deep(.audit-heading h2) { font: var(--p-type-section); }
.audit-page :deep([data-test="pass-events-disabled-notice"] .p-message) { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; }
.audit-page :deep(.audit-heading p), .audit-page small { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.audit-switches { display: flex; flex-wrap: wrap; gap: var(--p-space-8) var(--p-space-24); }
.audit-switches :deep(.p-switch) { text-align: start; justify-content: start; font: var(--p-type-label); }
.audit-save { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); position: sticky; bottom: 0; z-index: 2; margin-top: var(--p-space-20); padding: var(--p-space-12) 0 calc(var(--p-space-12) + env(safe-area-inset-bottom)); background: var(--p-color-canvas); border-top: 1px solid var(--p-color-border-subtle); }
.audit-save span { margin-inline-end: auto; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.audit-save .changed { color: var(--p-color-warning); }
@container (max-width: 480px) {
  .audit-switches { display: grid; gap: 0; }
  .audit-save { justify-content: end; }
}
</style>
