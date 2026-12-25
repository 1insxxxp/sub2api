<template>
  <BaseDialog :show="show" :title="t('admin.scheduledTests.title')" width="wide" @close="emit('close')">
    <div class="scheduled-tests p-fields">
      <div class="scheduled-tests-toolbar">
        <PButton class="scheduled-tests-add" :disabled="creating || updating" :aria-expanded="showAddForm" :aria-controls="addFormId" data-testid="scheduled-add" @click="showAddForm = !showAddForm">
          <template #leading><PIcon name="plus" size="small" /></template>
          {{ t('admin.scheduledTests.addPlan') }}
        </PButton>
      </div>
      <section v-if="showAddForm" :id="addFormId" class="scheduled-tests-editor" :aria-label="t('admin.scheduledTests.addPlan')">
        <h3>{{ t('admin.scheduledTests.addPlan') }}</h3>
        <ScheduledTestPlanForm :model-value="newPlan" :model-options="modelOptions" :saving="creating" :submit-label="t('common.create')" @update:model-value="Object.assign(newPlan, $event)" @submit="handleCreate" @cancel="showAddForm = false" />
      </section>
      <PInlineAlert v-if="actionError" tone="danger" urgent>{{ actionError }}</PInlineAlert>
      <div v-if="loading" class="scheduled-tests-state" role="status"><PSpinner :label="t('common.loading')" :announce="false" />{{ t('common.loading') }}</div>
      <PInlineAlert v-else-if="plansError" tone="danger" urgent>
        {{ plansError }}
        <template #actions><PButton @click="loadPlans">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <p v-else-if="plans.length === 0" class="scheduled-tests-state">{{ t('admin.scheduledTests.noPlans') }}</p>
      <div v-else class="scheduled-tests-list">
        <article v-for="plan in plans" :key="plan.id" class="scheduled-test-plan" :data-plan-id="plan.id">
          <div class="scheduled-test-header">
            <h3>
              <button type="button" class="scheduled-test-heading" :aria-expanded="expandedPlanId === plan.id" :aria-controls="planPanelId(plan.id)" data-testid="scheduled-plan-expand" @click="toggleExpand(plan.id)">
                <PIcon :name="expandedPlanId === plan.id ? 'chevronDown' : 'chevronRight'" size="small" />
                <span><b dir="auto">{{ plan.model_id }}</b><code>{{ plan.cron_expression }}</code></span>
              </button>
            </h3>
            <div class="scheduled-test-commands">
              <PSwitch :model-value="plan.enabled" :label="t('admin.scheduledTests.enabled') + ' ' + plan.model_id" hide-label :loading="togglingPlanIds.has(plan.id)" @update:model-value="handleToggleEnabled(plan, $event)" />
              <PIconButton icon="edit" :label="t('admin.scheduledTests.editPlan') + ' ' + plan.model_id" :disabled="updating || creating" @click="startEdit(plan)" />
              <PIconButton icon="trash" :label="t('admin.scheduledTests.deletePlan') + ' ' + plan.model_id" :disabled="deleting" @click="confirmDeletePlan(plan)" />
            </div>
          </div>
          <dl v-if="plan.last_run_at || plan.next_run_at || plan.auto_recover" class="scheduled-test-meta">
            <div v-if="plan.last_run_at"><dt>{{ t('admin.scheduledTests.lastRun') }}</dt><dd>{{ formatDateTime(plan.last_run_at) }}</dd></div>
            <div v-if="plan.next_run_at"><dt>{{ t('admin.scheduledTests.nextRun') }}</dt><dd>{{ formatDateTime(plan.next_run_at) }}</dd></div>
            <div v-if="plan.auto_recover"><dt>{{ t('admin.scheduledTests.autoRecover') }}</dt><dd><PStatusBadge tone="success" :label="t('admin.scheduledTests.enabled')" /></dd></div>
          </dl>
          <section v-if="editingPlanId === plan.id" class="scheduled-tests-editor" :aria-label="t('admin.scheduledTests.editPlan')">
            <h4>{{ t('admin.scheduledTests.editPlan') }}</h4>
            <ScheduledTestPlanForm :model-value="editForm" :model-options="modelOptions" :saving="updating" :submit-label="t('common.save')" @update:model-value="Object.assign(editForm, $event)" @submit="handleEdit" @cancel="cancelEdit" />
          </section>
          <section v-if="expandedPlanId === plan.id" :id="planPanelId(plan.id)" class="scheduled-test-results" :aria-label="t('admin.scheduledTests.results')">
            <h4>{{ t('admin.scheduledTests.results') }}</h4>
            <div v-if="loadingResults" class="scheduled-tests-state" role="status"><PSpinner :label="t('common.loading')" :announce="false" />{{ t('common.loading') }}</div>
            <PInlineAlert v-else-if="resultsError" tone="danger" urgent>
              {{ resultsError }}
              <template #actions><PButton @click="loadResults(plan.id)">{{ t('common.retry') }}</PButton></template>
            </PInlineAlert>
            <p v-else-if="results.length === 0" class="scheduled-tests-state">{{ t('admin.scheduledTests.noResults') }}</p>
            <div v-else class="scheduled-test-result-list">
              <article v-for="result in results" :key="result.id" class="scheduled-test-result">
                <div class="scheduled-test-result-meta">
                  <PStatusBadge :tone="result.status === 'success' ? 'success' : result.status === 'running' ? 'info' : 'danger'" :label="t('admin.scheduledTests.' + (result.status === 'success' ? 'success' : result.status === 'running' ? 'running' : 'failed'))" />
                  <span v-if="result.latency_ms > 0">{{ result.latency_ms }}ms</span>
                  <time :datetime="result.started_at">{{ formatDateTime(result.started_at) }}</time>
                </div>
                <template v-if="result.error_message || result.response_text">
                  <PButton variant="ghost" :aria-expanded="expandedResultIds.has(result.id)" :aria-controls="resultPanelId(result.id)" @click="toggleResultDetail(result.id)">
                    <template #leading><PIcon :name="expandedResultIds.has(result.id) ? 'chevronDown' : 'chevronRight'" size="small" /></template>
                    {{ t('admin.scheduledTests.' + (result.error_message ? 'errorMessage' : 'responseText')) }}
                  </PButton>
                  <PCodeBlock v-if="expandedResultIds.has(result.id)" :id="resultPanelId(result.id)" :code="result.error_message || result.response_text || ''" :label="t('admin.scheduledTests.' + (result.error_message ? 'errorMessage' : 'responseText'))" wrap :max-height="192" :copyable="false" />
                </template>
              </article>
            </div>
          </section>
        </article>
      </div>
    </div>
    <template #footer><PButton variant="secondary" @click="emit('close')">{{ t('common.close') }}</PButton></template>
    <ConfirmDialog :show="showDeleteConfirm" :title="t('admin.scheduledTests.deletePlan')" :message="t('admin.scheduledTests.confirmDelete')" :confirm-text="t('common.delete')" :cancel-text="t('common.cancel')" danger @confirm="handleDelete" @cancel="showDeleteConfirm = false" />
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onBeforeUnmount, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import type { SelectOption } from '@/components/common/Select.vue'
import { PButton, PCodeBlock, PIcon, PIconButton, PInlineAlert, PSpinner, PStatusBadge, PSwitch } from '@/components/passion'
import ScheduledTestPlanForm from './ScheduledTestPlanForm.vue'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { formatDateTime } from '@/utils/format'
import type { ScheduledTestPlan, ScheduledTestResult } from '@/types'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const props = defineProps<{
  show: boolean
  accountId: number | null
  modelOptions: SelectOption[]
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

// State
const loading = ref(false)
const creating = ref(false)
const loadingResults = ref(false)
const plansError = ref('')
const resultsError = ref('')
const actionError = ref('')
const togglingPlanIds = reactive(new Set<number>())
const deleting = ref(false)
const panelId = useId()
const addFormId = `${panelId}-add`
const planPanelId = (id: number) => `${panelId}-plan-${id}`
const resultPanelId = (id: number) => `${panelId}-result-${id}`
const plans = ref<ScheduledTestPlan[]>([])
const results = ref<ScheduledTestResult[]>([])
const expandedPlanId = ref<number | null>(null)
let resultsRequestId = 0
let plansRequestId = 0
let contextId = 0
watch(expandedPlanId, () => {
  resultsRequestId++
  results.value = []
  resultsError.value = ''
  loadingResults.value = false
}, { flush: 'sync' })
onBeforeUnmount(() => { resultsRequestId++; plansRequestId++; contextId++ })
const expandedResultIds = reactive(new Set<number>())
const showAddForm = ref(false)
const showDeleteConfirm = ref(false)
const deletingPlan = ref<ScheduledTestPlan | null>(null)
const editingPlanId = ref<number | null>(null)
const updating = ref(false)
const editForm = reactive({
  model_id: '' as string,
  cron_expression: '' as string,
  max_results: '100' as string,
  enabled: true,
  auto_recover: false
})

const newPlan = reactive({
  model_id: '' as string,
  cron_expression: '' as string,
  max_results: '100' as string,
  enabled: true,
  auto_recover: false
})

const resetNewPlan = () => {
  newPlan.model_id = ''
  newPlan.cron_expression = ''
  newPlan.max_results = '100'
  newPlan.enabled = true
  newPlan.auto_recover = false
}

// Load plans when dialog opens
watch(
  () => [props.show, props.accountId] as const,
  ([visible, accountId]) => {
    contextId++
    plansRequestId++
    resultsRequestId++
    plans.value = []
    results.value = []
    plansError.value = resultsError.value = actionError.value = ''
    expandedPlanId.value = null
    expandedResultIds.clear()
    togglingPlanIds.clear()
    editingPlanId.value = null
    showAddForm.value = showDeleteConfirm.value = false
    loading.value = loadingResults.value = creating.value = updating.value = deleting.value = false
    resetNewPlan()
    if (visible && accountId != null) void loadPlans()
  },
  { immediate: true }
)

async function loadPlans() {
  if (!props.show || props.accountId == null) return
  const requestId = ++plansRequestId
  loading.value = true
  plansError.value = ''
  try {
    const data = await adminAPI.scheduledTests.listByAccount(props.accountId)
    if (requestId === plansRequestId) plans.value = data
  } catch (error) {
    if (requestId === plansRequestId) plansError.value = extractApiErrorMessage(error, t('admin.scheduledTests.loadFailed'))
  } finally {
    if (requestId === plansRequestId) loading.value = false
  }
}

const handleCreate = async () => {
  if (!props.show || props.accountId == null || creating.value || !newPlan.model_id || !newPlan.cron_expression) return
  const context = contextId
  creating.value = true
  actionError.value = ''
  try {
    const maxResults = Number(newPlan.max_results) || 100
    await adminAPI.scheduledTests.create({
      account_id: props.accountId,
      model_id: newPlan.model_id,
      cron_expression: newPlan.cron_expression,
      enabled: newPlan.enabled,
      max_results: maxResults,
      auto_recover: newPlan.auto_recover
    })
    if (context !== contextId) return
    appStore.showSuccess(t('admin.scheduledTests.createSuccess'))
    showAddForm.value = false
    resetNewPlan()
    await loadPlans()
  } catch (error) {
    if (context === contextId) actionError.value = extractApiErrorMessage(error, t('admin.scheduledTests.createFailed'))
  } finally {
    if (context === contextId) creating.value = false
  }
}

const handleToggleEnabled = async (plan: ScheduledTestPlan, enabled: boolean) => {
  if (togglingPlanIds.has(plan.id)) return
  const context = contextId
  togglingPlanIds.add(plan.id)
  actionError.value = ''
  try {
    const updated = await adminAPI.scheduledTests.update(plan.id, { enabled })
    if (context !== contextId) return
    const index = plans.value.findIndex((p) => p.id === plan.id)
    if (index !== -1) {
      plans.value[index] = updated
    }
    appStore.showSuccess(t('admin.scheduledTests.updateSuccess'))
  } catch (error) {
    if (context === contextId) actionError.value = extractApiErrorMessage(error, t('admin.scheduledTests.updateFailed'))
  } finally {
    if (context === contextId) togglingPlanIds.delete(plan.id)
  }
}

const startEdit = (plan: ScheduledTestPlan) => {
  actionError.value = ''
  editingPlanId.value = plan.id
  editForm.model_id = plan.model_id
  editForm.cron_expression = plan.cron_expression
  editForm.max_results = String(plan.max_results)
  editForm.enabled = plan.enabled
  editForm.auto_recover = plan.auto_recover
}

const cancelEdit = () => {
  editingPlanId.value = null
}

const handleEdit = async () => {
  if (!editingPlanId.value || updating.value || !editForm.model_id || !editForm.cron_expression) return
  const context = contextId
  const planId = editingPlanId.value
  updating.value = true
  actionError.value = ''
  try {
    const updated = await adminAPI.scheduledTests.update(planId, {
      model_id: editForm.model_id,
      cron_expression: editForm.cron_expression,
      max_results: Number(editForm.max_results) || 100,
      enabled: editForm.enabled,
      auto_recover: editForm.auto_recover
    })
    if (context !== contextId) return
    const index = plans.value.findIndex((p) => p.id === planId)
    if (index !== -1) {
      plans.value[index] = updated
    }
    appStore.showSuccess(t('admin.scheduledTests.updateSuccess'))
    editingPlanId.value = null
  } catch (error) {
    if (context === contextId) actionError.value = extractApiErrorMessage(error, t('admin.scheduledTests.updateFailed'))
  } finally {
    if (context === contextId) updating.value = false
  }
}

const confirmDeletePlan = (plan: ScheduledTestPlan) => {
  deletingPlan.value = plan
  showDeleteConfirm.value = true
}

const handleDelete = async () => {
  if (!deletingPlan.value || deleting.value) return
  const context = contextId
  const planId = deletingPlan.value.id
  deleting.value = true
  actionError.value = ''
  try {
    await adminAPI.scheduledTests.delete(planId)
    if (context !== contextId) return
    appStore.showSuccess(t('admin.scheduledTests.deleteSuccess'))
    plans.value = plans.value.filter((p) => p.id !== planId)
    if (expandedPlanId.value === planId) {
      expandedPlanId.value = null
      results.value = []
    }
  } catch (error) {
    if (context === contextId) actionError.value = extractApiErrorMessage(error, t('admin.scheduledTests.deleteFailed'))
  } finally {
    if (context === contextId) {
      deleting.value = false
      showDeleteConfirm.value = false
      deletingPlan.value = null
    }
  }
}

const toggleExpand = async (planId: number) => {
  if (expandedPlanId.value === planId) {
    expandedPlanId.value = null
    results.value = []
    expandedResultIds.clear()
    return
  }

  expandedPlanId.value = planId
  expandedResultIds.clear()
  await loadResults(planId)
}

async function loadResults(planId: number) {
  if (!props.show || expandedPlanId.value !== planId) return
  loadingResults.value = true
  resultsError.value = ''
  const requestId = ++resultsRequestId
  try {
    const data = await adminAPI.scheduledTests.listResults(planId, 20)
    if (requestId !== resultsRequestId) return
    results.value = data
  } catch (error) {
    if (requestId !== resultsRequestId) return
    resultsError.value = extractApiErrorMessage(error, t('admin.scheduledTests.resultsFailed'))
  } finally {
    if (requestId === resultsRequestId) loadingResults.value = false
  }
}

const toggleResultDetail = (resultId: number) => {
  if (expandedResultIds.has(resultId)) {
    expandedResultIds.delete(resultId)
  } else {
    expandedResultIds.add(resultId)
  }
}
</script>

<style scoped>
.scheduled-tests { min-inline-size: 0; color: var(--p-color-text); }
.scheduled-tests-toolbar { display: flex; justify-content: flex-end; }
.scheduled-tests-add[aria-expanded="true"] { color: var(--p-color-text); border-color: var(--p-color-border-control); background: var(--p-color-hover); }
.scheduled-tests-editor { min-inline-size: 0; padding-block: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); }
h3, h4 { margin: 0 0 var(--p-space-12); font: var(--p-type-label); }
.scheduled-tests-state { display: flex; justify-content: center; align-items: center; gap: var(--p-space-8); padding-block: var(--p-space-24); margin: 0; font: var(--p-type-label); color: var(--p-color-text-secondary); }
.scheduled-test-plan { min-inline-size: 0; padding-block: var(--p-space-16); border-block-start: 1px solid var(--p-color-border-subtle); }
.scheduled-test-header { display: flex; align-items: flex-start; gap: var(--p-space-12); }
.scheduled-test-header h3 { min-inline-size: 0; flex: 1; margin: 0; }
.scheduled-test-heading { display: flex; align-items: center; inline-size: 100%; min-block-size: var(--p-size-touch-target); gap: var(--p-space-8); padding: var(--p-space-4) 0; border: 0; background: transparent; text-align: start; cursor: pointer; font: var(--p-type-label); color: var(--p-color-text); }
.scheduled-test-heading > span { display: grid; gap: var(--p-space-4); min-inline-size: 0; }
.scheduled-test-heading b { font: var(--p-type-label); overflow-wrap: anywhere; }
.scheduled-test-heading code { font: var(--p-type-code); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.scheduled-test-heading:hover { color: var(--p-color-text-secondary); }
.scheduled-test-heading:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; border-radius: var(--p-radius-control); }
.scheduled-test-commands { display: flex; align-items: center; flex-shrink: 0; gap: var(--p-space-4); }
.scheduled-test-meta { display: flex; flex-wrap: wrap; gap: var(--p-space-12) var(--p-space-24); margin: var(--p-space-12) 0 0; }
.scheduled-test-meta > div { display: grid; gap: var(--p-space-4); }
.scheduled-test-meta dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.scheduled-test-meta dd { margin: 0; font: var(--p-type-caption); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.scheduled-test-plan > .scheduled-tests-editor, .scheduled-test-results { margin-block-start: var(--p-space-16); }
.scheduled-test-results { padding-block-start: var(--p-space-16); border-block-start: 1px solid var(--p-color-border-subtle); }
.scheduled-test-result { display: grid; gap: var(--p-space-8); padding-block: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); min-inline-size: 0; }
.scheduled-test-result-meta { display: flex; flex-wrap: wrap; gap: var(--p-space-8) var(--p-space-12); align-items: center; color: var(--p-color-text-secondary); font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.scheduled-test-result-meta time { margin-inline-start: auto; }
.scheduled-test-result > .p-button { justify-self: start; }
@media (max-width: 479px) {
  .scheduled-test-header { flex-wrap: wrap; gap: var(--p-space-4); }
  .scheduled-test-header h3 { flex-basis: 100%; }
  .scheduled-test-commands { inline-size: 100%; justify-content: flex-end; }
  .scheduled-test-commands > .p-switch { margin-inline-end: auto; }
  .scheduled-test-result-meta time { flex-basis: 100%; margin: 0; }
}
</style>
