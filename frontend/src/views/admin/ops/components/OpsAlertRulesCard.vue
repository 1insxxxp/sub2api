<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { PBadge, PButton, PCombobox, PDialog, PEmptyState, PFormField, PIconButton, PInlineAlert, PInput, PNumberInput, PRecordCard, PSelect, PSkeleton, PSwitch, PTable, type Option, type Tone } from '@/components/passion'
import { extractApiErrorMessage } from '@/utils/apiError'
import { adminAPI } from '@/api'
import { opsAPI } from '@/api/admin/ops'
import type { AlertRule, MetricType, Operator } from '../types'
import type { OpsSeverity } from '@/api/admin/ops'
import { formatDateTime } from '../utils/opsFormatters'

const { t } = useI18n()
const appStore = useAppStore()

// 与 DataTable 一致：< 768px 切换为卡片视图，避免宽表在移动端被截断。
const isDesktopViewport = useMediaQuery('(min-width: 768px)')

const loading = ref(false)
const rules = ref<AlertRule[]>([])
const loadError = ref('')
const groupError = ref('')
const groupLoading = ref(false)
const saveError = ref('')
const deleteError = ref('')
const deleting = ref(false)
const deleteCancel = ref<InstanceType<typeof PButton>>()
const heading = ref<HTMLElement>()
const groupSearch = ref('')
let requestId = 0
let groupRequestId = 0
let disposed = false
onBeforeUnmount(() => { disposed = true; requestId++; groupRequestId++ })

async function load() {
  const current = ++requestId
  loading.value = true
  loadError.value = ''
  try {
    const data = await opsAPI.listAlertRules()
    if (current === requestId) rules.value = data
  } catch (err: any) {
    console.error('[OpsAlertRulesCard] Failed to load rules', err)
    if (current === requestId) loadError.value = extractApiErrorMessage(err, t('admin.ops.alertRules.loadFailed'))
  } finally {
    if (current === requestId) loading.value = false
  }
}

onMounted(() => {
  load()
  loadGroups()
})

const sortedRules = computed(() => {
  return [...rules.value].sort((a, b) => (b.id || 0) - (a.id || 0))
})

const showEditor = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const draft = ref<AlertRule | null>(null)
const numberValidity = ref<Record<string, boolean>>({})
const editorVersion = ref(0)

type MetricGroup = 'system' | 'group' | 'account'

interface MetricDefinition {
  type: MetricType
  group: MetricGroup
  label: string
  description: string
  recommendedOperator: Operator
  recommendedThreshold: number
  unit?: string
}

const groupMetricTypes = new Set<MetricType>([
  'group_available_accounts',
  'group_available_ratio',
  'group_rate_limit_ratio'
])

function parsePositiveInt(value: unknown): number | null {
  if (value == null) return null
  if (typeof value === 'boolean') return null
  const n = typeof value === 'number' ? value : Number.parseInt(String(value), 10)
  return Number.isFinite(n) && n > 0 ? n : null
}

const groupOptionsBase = ref<Option<number>[]>([])

async function loadGroups() {
  const current = ++groupRequestId
  groupLoading.value = true
  groupError.value = ''
  try {
    const list = await adminAPI.groups.getAll()
    if (current !== groupRequestId) return
    groupOptionsBase.value = list.map((g) => ({ value: g.id, label: g.name }))
  } catch (err) {
    console.error('[OpsAlertRulesCard] Failed to load groups', err)
    if (current === groupRequestId) groupError.value = extractApiErrorMessage(err, t('admin.ops.alertRules.groupsLoadFailed'))
  } finally {
    if (current === groupRequestId) groupLoading.value = false
  }
}

const isGroupMetricSelected = computed(() => {
  const metricType = draft.value?.metric_type
  return metricType ? groupMetricTypes.has(metricType) : false
})

const draftGroupId = computed<number | null>({
  get() {
    return parsePositiveInt(draft.value?.filters?.group_id) ?? (isGroupMetricSelected.value ? null : 0)
  },
  set(value) {
    if (!draft.value) return
    if (value == null || value === 0) {
      if (!draft.value.filters) return
      delete draft.value.filters.group_id
      if (Object.keys(draft.value.filters).length === 0) {
        delete draft.value.filters
      }
      return
    }
    if (!draft.value.filters) draft.value.filters = {}
    draft.value.filters.group_id = value
  }
})

const groupOptions = computed<Option<number>[]>(() => {
  if (isGroupMetricSelected.value) return groupOptionsBase.value
  return [{ value: 0, label: t('admin.ops.alertRules.form.allGroups') }, ...groupOptionsBase.value]
})

const metricDefinitions = computed(() => {
  return [
    // System-level metrics
    {
      type: 'success_rate',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.successRate'),
      description: t('admin.ops.alertRules.metricDescriptions.successRate'),
      recommendedOperator: '<',
      recommendedThreshold: 99,
      unit: '%'
    },
    {
      type: 'error_rate',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.errorRate'),
      description: t('admin.ops.alertRules.metricDescriptions.errorRate'),
      recommendedOperator: '>',
      recommendedThreshold: 1,
      unit: '%'
    },
    {
      type: 'upstream_error_rate',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.upstreamErrorRate'),
      description: t('admin.ops.alertRules.metricDescriptions.upstreamErrorRate'),
      recommendedOperator: '>',
      recommendedThreshold: 1,
      unit: '%'
    },
    {
      type: 'cpu_usage_percent',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.cpu'),
      description: t('admin.ops.alertRules.metricDescriptions.cpu'),
      recommendedOperator: '>',
      recommendedThreshold: 80,
      unit: '%'
    },
    {
      type: 'memory_usage_percent',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.memory'),
      description: t('admin.ops.alertRules.metricDescriptions.memory'),
      recommendedOperator: '>',
      recommendedThreshold: 80,
      unit: '%'
    },
    {
      type: 'concurrency_queue_depth',
      group: 'system',
      label: t('admin.ops.alertRules.metrics.queueDepth'),
      description: t('admin.ops.alertRules.metricDescriptions.queueDepth'),
      recommendedOperator: '>',
      recommendedThreshold: 10
    },

    // Group-level metrics (requires group_id filter)
    {
      type: 'group_available_accounts',
      group: 'group',
      label: t('admin.ops.alertRules.metrics.groupAvailableAccounts'),
      description: t('admin.ops.alertRules.metricDescriptions.groupAvailableAccounts'),
      recommendedOperator: '<',
      recommendedThreshold: 1
    },
    {
      type: 'group_available_ratio',
      group: 'group',
      label: t('admin.ops.alertRules.metrics.groupAvailableRatio'),
      description: t('admin.ops.alertRules.metricDescriptions.groupAvailableRatio'),
      recommendedOperator: '<',
      recommendedThreshold: 50,
      unit: '%'
    },
    {
      type: 'group_rate_limit_ratio',
      group: 'group',
      label: t('admin.ops.alertRules.metrics.groupRateLimitRatio'),
      description: t('admin.ops.alertRules.metricDescriptions.groupRateLimitRatio'),
      recommendedOperator: '>',
      recommendedThreshold: 10,
      unit: '%'
    },

    // Account-level metrics
    {
      type: 'account_rate_limited_count',
      group: 'account',
      label: t('admin.ops.alertRules.metrics.accountRateLimitedCount'),
      description: t('admin.ops.alertRules.metricDescriptions.accountRateLimitedCount'),
      recommendedOperator: '>',
      recommendedThreshold: 0
    },
    {
      type: 'account_error_count',
      group: 'account',
      label: t('admin.ops.alertRules.metrics.accountErrorCount'),
      description: t('admin.ops.alertRules.metricDescriptions.accountErrorCount'),
      recommendedOperator: '>',
      recommendedThreshold: 0
    },
    {
      type: 'account_error_ratio',
      group: 'account',
      label: t('admin.ops.alertRules.metrics.accountErrorRatio'),
      description: t('admin.ops.alertRules.metricDescriptions.accountErrorRatio'),
      recommendedOperator: '>',
      recommendedThreshold: 5,
      unit: '%'
    },
    {
      type: 'account_temp_unscheduled_count',
      group: 'account',
      label: t('admin.ops.alertRules.metrics.accountTempUnscheduledCount'),
      description: t('admin.ops.alertRules.metricDescriptions.accountTempUnscheduledCount'),
      recommendedOperator: '>',
      recommendedThreshold: 0
    },
    {
      type: 'overload_account_count',
      group: 'account',
      label: t('admin.ops.alertRules.metrics.overloadAccountCount'),
      description: t('admin.ops.alertRules.metricDescriptions.overloadAccountCount'),
      recommendedOperator: '>',
      recommendedThreshold: 0
    }
  ] satisfies MetricDefinition[]
})

const selectedMetricDefinition = computed(() => {
  const metricType = draft.value?.metric_type
  if (!metricType) return null
  return metricDefinitions.value.find((m) => m.type === metricType) ?? null
})

const metricOptions = computed(() => {
  const buildGroup = (group: MetricGroup): Option<string>[] => {
    const items = metricDefinitions.value.filter((m) => m.group === group)
    if (items.length === 0) return []
    const headerValue = `__group__${group}`
    return [
      {
        value: headerValue,
        label: t(`admin.ops.alertRules.metricGroups.${group}`),
        disabled: true
      },
      ...items.map((m) => ({ value: m.type, label: m.label }))
    ]
  }

  return [...buildGroup('system'), ...buildGroup('group'), ...buildGroup('account')]
})

const operatorOptions = computed(() => {
  const ops: Operator[] = ['>', '>=', '<', '<=', '==', '!=']
  return ops.map((o) => ({ value: o, label: o }))
})

const severityOptions = computed(() => {
  const sev: OpsSeverity[] = ['P0', 'P1', 'P2', 'P3']
  return sev.map((s) => ({ value: s, label: s }))
})

const windowOptions = computed(() => {
  const windows = [1, 5, 60]
  return windows.map((m) => ({ value: m, label: `${m}m` }))
})

function newRuleDraft(): AlertRule {
  return {
    name: '',
    description: '',
    enabled: true,
    metric_type: 'error_rate',
    operator: '>',
    threshold: 1,
    window_minutes: 1,
    sustained_minutes: 2,
    severity: 'P1',
    cooldown_minutes: 10,
    notify_email: true
  }
}

function openCreate() {
  if (saving.value) return
  saveError.value = ''
  groupSearch.value = ''
  editingId.value = null
  draft.value = newRuleDraft()
  numberValidity.value = {}
  editorVersion.value++
  showEditor.value = true
}

function openEdit(rule: AlertRule) {
  if (saving.value) return
  saveError.value = ''
  groupSearch.value = ''
  editingId.value = rule.id ?? null
  draft.value = JSON.parse(JSON.stringify(rule))
  numberValidity.value = {}
  editorVersion.value++
  showEditor.value = true
}

const editorValidation = computed(() => {
  const errors: string[] = []
  const r = draft.value
  if (!r) return { valid: true, errors }
  if (!r.name || !r.name.trim()) errors.push(t('admin.ops.alertRules.validation.nameRequired'))
  if (!r.metric_type) errors.push(t('admin.ops.alertRules.validation.metricRequired'))
  if (groupMetricTypes.has(r.metric_type) && !parsePositiveInt(r.filters?.group_id)) {
    errors.push(t('admin.ops.alertRules.validation.groupIdRequired'))
  }
  if (!r.operator) errors.push(t('admin.ops.alertRules.validation.operatorRequired'))
  if (numberValidity.value.threshold === false || !(typeof r.threshold === 'number' && Number.isFinite(r.threshold)))
    errors.push(t('admin.ops.alertRules.validation.thresholdRequired'))
  if (!(typeof r.window_minutes === 'number' && Number.isFinite(r.window_minutes) && [1, 5, 60].includes(r.window_minutes))) {
    errors.push(t('admin.ops.alertRules.validation.windowRange'))
  }
  if (numberValidity.value.sustained === false || !(typeof r.sustained_minutes === 'number' && Number.isInteger(r.sustained_minutes) && r.sustained_minutes >= 1 && r.sustained_minutes <= 1440)) {
    errors.push(t('admin.ops.alertRules.validation.sustainedRange'))
  }
  if (numberValidity.value.cooldown === false || !(typeof r.cooldown_minutes === 'number' && Number.isInteger(r.cooldown_minutes) && r.cooldown_minutes >= 0 && r.cooldown_minutes <= 1440)) {
    errors.push(t('admin.ops.alertRules.validation.cooldownRange'))
  }
  return { valid: errors.length === 0, errors }
})

async function save() {
  if (!draft.value || saving.value) return
  if (!editorValidation.value.valid) {
    saveError.value = editorValidation.value.errors[0] || t('admin.ops.alertRules.validation.invalid')
    return
  }
  saving.value = true
  saveError.value = ''
  try {
    if (editingId.value) {
      await opsAPI.updateAlertRule(editingId.value, draft.value)
    } else {
      await opsAPI.createAlertRule(draft.value)
    }
    if (disposed) return
    showEditor.value = false
    draft.value = null
    editingId.value = null
    await load()
    if (!disposed) appStore.showSuccess(t('admin.ops.alertRules.saveSuccess'))
  } catch (err: any) {
    console.error('[OpsAlertRulesCard] Failed to save rule', err)
    if (!disposed) saveError.value = extractApiErrorMessage(err, t('admin.ops.alertRules.saveFailed'))
  } finally {
    saving.value = false
  }
}

const showDeleteConfirm = ref(false)
const pendingDelete = ref<AlertRule | null>(null)

function requestDelete(rule: AlertRule) {
  if (deleting.value) return
  deleteError.value = ''
  pendingDelete.value = rule
  showDeleteConfirm.value = true
}

async function confirmDelete() {
  if (!pendingDelete.value?.id || deleting.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await opsAPI.deleteAlertRule(pendingDelete.value.id)
    if (disposed) return
    showDeleteConfirm.value = false
    pendingDelete.value = null
    await load()
    if (!disposed) {
      appStore.showSuccess(t('admin.ops.alertRules.deleteSuccess'))
      await nextTick()
      heading.value?.focus({ preventScroll: true })
    }
  } catch (err: any) {
    console.error('[OpsAlertRulesCard] Failed to delete rule', err)
    if (!disposed) deleteError.value = extractApiErrorMessage(err, t('admin.ops.alertRules.deleteFailed'))
  } finally {
    deleting.value = false
  }
}

function cancelDelete() {
  if (deleting.value) return
  showDeleteConfirm.value = false
  pendingDelete.value = null
}
function closeEditor() {
  if (!saving.value) showEditor.value = false
}

function severityTone(value: string): Tone {
  if (value === 'P0') return 'danger'
  if (value === 'P1') return 'warning'
  if (value === 'P2') return 'info'
  return 'neutral'
}
</script>

<template>
  <section class="ops-alert-rules" :aria-busy="loading" aria-labelledby="ops-alert-rules-heading">
    <header class="ops-rules-heading">
      <h3 id="ops-alert-rules-heading" ref="heading" class="p-visually-hidden" tabindex="-1">{{ t('admin.ops.alertRules.title') }}</h3>
      <div class="ops-rules-actions"><PButton icon="plus" :disabled="loading" @click="openCreate">{{ t('admin.ops.alertRules.create') }}</PButton><PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" /></div>
    </header>
    <PInlineAlert v-if="loadError" tone="danger" :title="loadError"><template #actions><PButton variant="ghost" :loading="loading" @click="load">{{ t('common.retry') }}</PButton></template></PInlineAlert>
    <PSkeleton v-if="loading && !rules.length" height="220px" />
    <PEmptyState v-else-if="!rules.length && !loadError" :title="t('admin.ops.alertRules.empty')" />
    <div v-else-if="rules.length" class="ops-rules-scroll">
      <div v-if="!isDesktopViewport" class="ops-rules-records">
        <PRecordCard v-for="row in sortedRules" :key="row.id">
          <template #identity><h4>{{ row.name }}</h4></template>
          <template #status><PBadge :tone="severityTone(row.severity)">{{ row.severity }}</PBadge></template>
          <template #summary><p v-if="row.description" class="ops-rules-description">{{ row.description }}</p><p class="ops-rules-metric">{{ row.metric_type }} {{ row.operator }} {{ row.threshold }}</p><PBadge :tone="row.enabled ? 'success' : 'neutral'">{{ row.enabled ? t('common.enabled') : t('common.disabled') }}</PBadge><p v-if="row.updated_at" class="ops-rules-description">{{ formatDateTime(row.updated_at) }}</p></template>
          <template #actions><PIconButton icon="edit" :label="t('common.edit') + ' ' + row.name" @click="openEdit(row)" /><PIconButton icon="trash" :label="t('common.delete') + ' ' + row.name" @click="requestDelete(row)" /></template>
        </PRecordCard>
      </div>
      <PTable v-else :caption="t('admin.ops.alertRules.title')">
        <thead><tr><th scope="col">{{ t('admin.ops.alertRules.table.name') }}</th><th scope="col">{{ t('admin.ops.alertRules.table.metric') }}</th><th scope="col">{{ t('admin.ops.alertRules.table.severity') }}</th><th scope="col">{{ t('admin.ops.alertRules.table.enabled') }}</th><th scope="col">{{ t('admin.ops.alertRules.table.actions') }}</th></tr></thead>
        <tbody><tr v-for="row in sortedRules" :key="row.id">
          <th scope="row"><span>{{ row.name }}</span><p v-if="row.description" class="ops-rules-description">{{ row.description }}</p><p v-if="row.updated_at" class="ops-rules-description">{{ formatDateTime(row.updated_at) }}</p></th>
          <td class="ops-rules-metric">{{ row.metric_type }} {{ row.operator }} {{ row.threshold }}</td><td><PBadge :tone="severityTone(row.severity)">{{ row.severity }}</PBadge></td><td><PBadge :tone="row.enabled ? 'success' : 'neutral'">{{ row.enabled ? t('common.enabled') : t('common.disabled') }}</PBadge></td>
          <td><div class="ops-rules-actions"><PIconButton icon="edit" :label="t('common.edit') + ' ' + row.name" @click="openEdit(row)" /><PIconButton icon="trash" :label="t('common.delete') + ' ' + row.name" @click="requestDelete(row)" /></div></td>
        </tr></tbody>
      </PTable>
    </div>
    <PDialog :open="showEditor" :title="editingId ? t('admin.ops.alertRules.editTitle') : t('admin.ops.alertRules.createTitle')" :close-label="t('common.close')" width="wide" :dismissible="!saving" @update:open="!$event && closeEditor()">
      <form v-if="draft" id="ops-alert-rule-form" :key="editorVersion" class="ops-rule-form" novalidate @submit.prevent="save">
        <PInlineAlert v-if="saveError" tone="danger" :title="saveError" />
        <PInlineAlert v-if="!editorValidation.valid" tone="warning" :title="t('admin.ops.alertRules.validation.title')"><ul><li v-for="error in editorValidation.errors" :key="error">{{ error }}</li></ul></PInlineAlert>
        <div class="ops-rule-fields">
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.name')" required class="ops-rule-wide"><PInput :id="field.controlId" v-model="draft.name" :disabled="saving" required /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.description')" class="ops-rule-wide"><PInput :id="field.controlId" :model-value="draft.description || ''" :disabled="saving" @update:model-value="draft.description = $event" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.metric')" :help="selectedMetricDefinition?.description"><PSelect :id="field.controlId" v-model="draft.metric_type" :label="t('admin.ops.alertRules.form.metric')" :options="metricOptions" :disabled="saving" :aria-describedby="field.describedBy" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.operator')"><PSelect :id="field.controlId" v-model="draft.operator" :label="t('admin.ops.alertRules.form.operator')" :options="operatorOptions" :disabled="saving" /></PFormField>
          <p v-if="selectedMetricDefinition" class="ops-rule-wide ops-rules-description">{{ t('admin.ops.alertRules.hints.recommended', { operator: selectedMetricDefinition.recommendedOperator, threshold: selectedMetricDefinition.recommendedThreshold, unit: selectedMetricDefinition.unit || '' }) }}</p>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.groupId')" :required="isGroupMetricSelected" :help="isGroupMetricSelected ? t('admin.ops.alertRules.hints.groupRequired') : t('admin.ops.alertRules.hints.groupOptional')" class="ops-rule-wide">
            <PCombobox :id="field.controlId" v-model="draftGroupId" v-model:query="groupSearch" :label="t('admin.ops.alertRules.form.groupId')" :options="groupOptions" :loading="groupLoading" :query-error="groupError" :retry-label="t('common.retry')" :loading-label="t('common.loading')" :empty-label="t('common.noData')" :placeholder="t('admin.ops.alertRules.form.groupPlaceholder')" :disabled="saving" :aria-describedby="field.describedBy" :aria-invalid="isGroupMetricSelected && !draftGroupId" @retry="loadGroups" />
          </PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.threshold')"><PNumberInput :id="field.controlId" :model-value="Number.isFinite(draft.threshold) ? draft.threshold : null" :disabled="saving" required @update:model-value="draft.threshold = $event ?? Number.NaN" @validity-change="numberValidity.threshold = $event.valid" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.severity')"><PSelect :id="field.controlId" v-model="draft.severity" :label="t('admin.ops.alertRules.form.severity')" :options="severityOptions" :disabled="saving" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.window')"><PSelect :id="field.controlId" v-model="draft.window_minutes" :label="t('admin.ops.alertRules.form.window')" :options="windowOptions" :disabled="saving" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.sustained')"><PNumberInput :id="field.controlId" :model-value="Number.isFinite(draft.sustained_minutes) ? draft.sustained_minutes : null" :min="1" :max="1440" :precision="0" :disabled="saving" required @update:model-value="draft.sustained_minutes = $event ?? Number.NaN" @validity-change="numberValidity.sustained = $event.valid" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.alertRules.form.cooldown')"><PNumberInput :id="field.controlId" :model-value="Number.isFinite(draft.cooldown_minutes) ? draft.cooldown_minutes : null" :min="0" :max="1440" :precision="0" :disabled="saving" required @update:model-value="draft.cooldown_minutes = $event ?? Number.NaN" @validity-change="numberValidity.cooldown = $event.valid" /></PFormField>
        </div>
        <div class="ops-rule-toggles"><PSwitch v-model="draft.enabled" :label="t('admin.ops.alertRules.form.enabled')" :disabled="saving" /><PSwitch v-model="draft.notify_email" :label="t('admin.ops.alertRules.form.notifyEmail')" :disabled="saving" /></div>
      </form>
      <template #footer><PButton variant="secondary" :disabled="saving" @click="closeEditor">{{ t('common.cancel') }}</PButton><PButton form="ops-alert-rule-form" type="submit" :loading="saving">{{ t('common.save') }}</PButton></template>
    </PDialog>
    <PDialog :open="showDeleteConfirm" :title="t('admin.ops.alertRules.deleteConfirmTitle')" :close-label="t('common.close')" width="narrow" :dismissible="!deleting" :initial-focus="() => deleteCancel?.$el" @update:open="!$event && cancelDelete()">
      <div class="ops-rule-delete"><PInlineAlert v-if="deleteError" tone="danger" :title="deleteError" /><strong>{{ pendingDelete?.name }}</strong><p>{{ t('admin.ops.alertRules.deleteConfirmMessage') }}</p></div>
      <template #footer><PButton ref="deleteCancel" variant="secondary" :disabled="deleting" @click="cancelDelete">{{ t('common.cancel') }}</PButton><PButton variant="danger" :loading="deleting" @click="confirmDelete">{{ t('common.delete') }}</PButton></template>
    </PDialog>
  </section>
</template>

<style scoped>
.ops-alert-rules { display: grid; gap: 16px; min-width: 0; color: var(--p-color-text); }
.ops-rules-heading { display: flex; align-items: center; justify-content: flex-end; flex-wrap: wrap; gap: 12px; }
.ops-rules-heading h3 { margin: 0; font-size: 14px; font-weight: 600; }
.ops-rules-actions { display: flex; align-items: center; justify-content: flex-end; gap: 8px; }
.ops-rules-scroll { max-height: 520px; overflow: auto; }
.ops-rules-scroll :deep(.p-table-scroll) { overflow: visible; }
.ops-rules-scroll :deep(tbody th) { min-width: 170px; max-width: 290px; background: inherit; color: var(--p-color-text); text-align: start; font-weight: 500; overflow-wrap: anywhere; }
.ops-rules-description { margin: 6px 0 0; font-size: 12px; line-height: 1.6; font-weight: 400; color: var(--p-color-text-secondary); white-space: pre-wrap; overflow-wrap: anywhere; }
.ops-rules-metric { font-family: var(--p-font-mono); font-size: 12px; overflow-wrap: anywhere; }
.ops-rules-records { display: grid; gap: 12px; }
.ops-rules-records h4 { margin: 0; font-size: 13px; font-weight: 600; overflow-wrap: anywhere; }
.ops-rule-form { display: grid; gap: 16px; }
.ops-rule-form ul { margin: 6px 0 0; padding-inline-start: 20px; }
.ops-rule-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: 16px; }
.ops-rule-wide { grid-column: 1 / -1; }
.ops-rule-toggles { display: flex; flex-wrap: wrap; gap: 16px 24px; border-top: 1px solid var(--p-color-border-subtle); padding-top: 16px; }
.ops-rule-delete { display: grid; gap: 12px; overflow-wrap: anywhere; }
.ops-rule-delete p { margin: 0; font-size: 14px; line-height: 1.6; }
@media (max-width: 540px) { .ops-rule-fields { grid-template-columns: minmax(0, 1fr); } }
</style>
