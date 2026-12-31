<template>
  <div class="qq-monitor" data-test="qq-model-monitor-panel">
    <header>
      <h2 id="qq-monitor-title">{{ t('qqModelMonitor.title') }}</h2>
      <i18n-t keypath="qqModelMonitor.description" tag="p" scope="global" class="p-help">
        <template #command><code class="command">/设置模型监控</code></template>
      </i18n-t>
    </header>
    <div v-if="!configLoaded && !configError" role="status">
      <span class="p-visually-hidden">{{ t('qqModelMonitor.loading') }}</span>
      <PSkeleton :lines="3" shape="rect" height="var(--p-space-40)" />
    </div>
    <PInlineAlert v-if="configError" tone="danger" urgent>
      {{ t('qqModelMonitor.loadError') }}
      <template v-if="!conflict && !dirty" #actions>
        <PButton :loading="reads.has('config')" @click="loadConfig()">{{ t('qqModelMonitor.reload') }}</PButton>
      </template>
    </PInlineAlert>

    <fieldset v-if="configLoaded" :disabled="saving || (conflict && reads.has('config'))" aria-labelledby="qq-monitor-title">
      <section class="groups" data-test="configured-groups" aria-labelledby="qq-groups">
        <h3 id="qq-groups">{{ t('qqModelMonitor.groupsHeading') }}</h3>
        <PEmptyState v-if="!groups.length" data-test="empty-groups" :title="t('qqModelMonitor.empty')" illustration="empty" />
        <article v-for="group in groups" :key="group.group_id" :data-test="'group-card-' + group.group_id" :aria-label="groupTitle(group)">
          <header class="group-heading">
            <h4>{{ groupTitle(group) }}</h4>
            <div class="p-actions">
              <PSwitch v-model="group.enabled" :label="t('qqModelMonitor.enabledLabel')" :aria-label="t('qqModelMonitor.enabled', { group: groupTitle(group) })" />
              <PIconButton icon="trash" :label="t('qqModelMonitor.removeGroup') + ': ' + groupTitle(group)"
                :data-test="'remove-group-' + group.group_id" @click="removeGroup(group.group_id)" />
            </div>
          </header>
          <details>
            <summary>{{ t('qqModelMonitor.groupDetails') }}</summary>
            <p v-if="reportedName(group)" class="p-help">{{ t('qqModelMonitor.reportedName', { name: reportedName(group) }) }}</p>
            <p class="p-help">{{ isGroupNumber(group.group_id) ? t('qqModelMonitor.groupNumber') : t('qqModelMonitor.botGroupId') }} <code class="command">{{ group.group_id }}</code></p>
            <PFormField v-slot="field" :label="t('qqModelMonitor.groupRemark')">
              <PInput :id="field.controlId" :model-value="group.group_remark ?? ''" :data-test="'group-remark-' + group.group_id"
                maxlength="40" type="text" :placeholder="t('qqModelMonitor.remarkPlaceholder')" @update:model-value="group.group_remark = $event.trim()" />
            </PFormField>
          </details>
          <div class="editor">
            <div class="model-heading">
              <label :for="'models-' + group.group_id">{{ t('qqModelMonitor.modelsLabel') }}</label>
              <span class="p-help">{{ modelsToSave(group).length }} / {{ maxModels }}</span>
            </div>
            <div v-if="group.models.length" :data-test="'selected-models-' + group.group_id" class="model-sections">
              <section v-for="section in modelSections" :key="section.billing" class="model-section"
                :data-test="'model-section-' + group.group_id + '-' + section.billing">
                <header class="model-section-heading">
                  <h5>{{ t(section.label) }}</h5>
                  <span>{{ sectionModels(group, section.billing).length }}</span>
                </header>
                <ul v-if="sectionModels(group, section.billing).length" class="model-tags model-rows">
                  <li v-for="(model, index) in sectionModels(group, section.billing)" :key="model" class="model-row">
                    <code>{{ model }}</code>
                    <div class="model-controls">
                      <PSelect :data-test="'model-billing-' + group.group_id + '-' + model"
                        :model-value="modelBilling(group, model)" :options="billingOptions"
                        :label="t('qqModelMonitor.billingLabel') + ': ' + model"
                        @update:model-value="setModelBilling(group, model, $event ?? 'token')" />
                      <PSelect v-if="modelBilling(group, model) === 'token'"
                        :data-test="'model-mode-' + group.group_id + '-' + model"
                        :model-value="modelDisplayMode(group, model)" :options="displayModeOptions"
                        :label="t('qqModelMonitor.displayModeLabel') + ': ' + model"
                        @update:model-value="setModelDisplayMode(group, model, $event ?? 'probe')" />
                      <span v-else class="fixed-model-mode">{{ t('qqModelMonitor.displayModeSuccessRate') }}</span>
                    </div>
                    <div class="model-order-actions">
                      <PIconButton icon="arrowUp" size="compact" :disabled="index === 0"
                        :label="t('qqModelMonitor.moveModelUp', { model })"
                        :data-test="'move-model-up-' + group.group_id + '-' + model" @click="moveModel(group, model, -1)" />
                      <PIconButton icon="arrowDown" size="compact" :disabled="index === sectionModels(group, section.billing).length - 1"
                        :label="t('qqModelMonitor.moveModelDown', { model })"
                        :data-test="'move-model-down-' + group.group_id + '-' + model" @click="moveModel(group, model, 1)" />
                      <PIconButton icon="x" size="compact" :label="t('qqModelMonitor.removeModel', { model })" @click="removeModel(group, model)" />
                    </div>
                  </li>
                </ul>
                <p v-else class="p-help model-empty">{{ t('qqModelMonitor.emptySection') }}</p>
                <p v-if="section.billing === 'per_request' && sectionModels(group, section.billing).length" class="p-help">
                  {{ t('qqModelMonitor.perRequestModeHint') }}
                </p>
              </section>
              <p class="p-help">{{ t('qqModelMonitor.priceSortHint') }}</p>
            </div>
            <div class="model-entry">
              <PTextarea :id="'models-' + group.group_id" v-model="group.modelText" :rows="1"
                :aria-invalid="modelsToSave(group).length > maxModels" :aria-describedby="'model-hint-' + group.group_id"
                :placeholder="t('qqModelMonitor.modelsPlaceholder')" spellcheck="false"
                @paste="pasteModels(group, $event)" @keydown.enter="onModelEnter(group, $event)" />
              <PIconButton icon="plus" variant="secondary" :label="t('qqModelMonitor.addModels')"
                :disabled="!group.modelText.trim() || modelsToSave(group).length > maxModels" @click="commitModels(group)" />
            </div>
            <div :id="'model-hint-' + group.group_id" class="p-help">
              <p v-if="modelsToSave(group).length > maxModels" role="alert" class="p-danger">{{ t('qqModelMonitor.modelLimit', { max: maxModels }) }}</p>
              <p v-else>{{ t('qqModelMonitor.modelsHint') }}</p>
            </div>
          </div>
          <div v-if="statusByGroup[group.group_id]" class="bot-status" :data-test="'bot-status-' + group.group_id">
            <p class="p-help">{{ t('qqModelMonitor.botStatus', { status: statusText(statusByGroup[group.group_id]), time: formatDate(statusByGroup[group.group_id].last_run_at) }) }}</p>
            <ul v-if="statusByGroup[group.group_id].model_results?.length">
              <li v-for="result in statusByGroup[group.group_id].model_results" :key="result.model">
                <PStatusBadge :tone="result.status === 'success' ? 'success' : result.status === 'timeout' ? 'warning' : 'danger'"
                  :label="t('qqModelMonitor.modelStatus.' + result.status)" />
                <code>{{ result.model }}</code>
                <span class="p-help">{{ t('qqModelMonitor.duration', { seconds: (result.duration_ms / 1000).toFixed(1) }) }}</span>
              </li>
            </ul>
          </div>
        </article>
      </section>
      <footer>
        <PInlineAlert v-if="conflict" tone="warning" urgent>
          {{ t('qqModelMonitor.conflict') }}
          <template #actions>
            <PButton data-test="reload-conflict" :loading="reads.has('config')" @click="loadConfig(true)">
              {{ dirty ? t('qqModelMonitor.discardAndReload') : t('qqModelMonitor.reload') }}
            </PButton>
          </template>
        </PInlineAlert>
        <PInlineAlert v-if="hasMissingModels" tone="warning" urgent>{{ t('qqModelMonitor.missingModels') }}</PInlineAlert>
        <PInlineAlert v-if="saveError" tone="danger" urgent>{{ t('qqModelMonitor.saveError') }}</PInlineAlert>
        <div class="p-actions">
          <PButton variant="primary" data-test="save-monitor-config" :loading="saving" :disabled="conflict || !dirty || hasInvalidGroups" @click="save">
            {{ saving ? t('qqModelMonitor.saving') : t('qqModelMonitor.save') }}
          </PButton>
          <PStatusBadge v-if="saved && !dirty" role="status" tone="success" :label="t('qqModelMonitor.saved')" />
        </div>
      </footer>
    </fieldset>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowReactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PEmptyState, PFormField, PIconButton, PInlineAlert, PInput, PSelect, PSkeleton, PStatusBadge, PSwitch, PTextarea } from '@/components/passion'
import {
  getQQModelMonitorConfig,
  getQQModelMonitorStatus,
  saveQQModelMonitorConfig,
  type QQModelMonitorConfig,
  type QQModelMonitorGroup,
  type QQModelMonitorGroupStatus,
} from '@/api/admin/qqModelMonitor'

interface EditableGroup extends QQModelMonitorGroup { modelText: string; classificationConfigured: boolean }
type Resource = 'config' | 'status'
const maxModels = 100

const reads = shallowReactive(new Map<Resource, AbortController>())
let saveRequest: AbortController | undefined
let pollTimer: number | undefined

const { t } = useI18n()
const groups = ref<EditableGroup[]>([])
const initial = ref('[]')
const version = ref('')
const statuses = ref<QQModelMonitorGroupStatus[]>([])
const configLoaded = ref(false)
const configError = ref(false)
const conflict = ref(false)
const saving = ref(false)
const saved = ref(false)
const saveError = ref(false)
const statusByGroup = computed(() => Object.fromEntries(statuses.value.map(item => [item.group_id, item])))
const draft = computed(() => JSON.stringify(groups.value))
const dirty = computed(() => draft.value !== initial.value)
const hasMissingModels = computed(() => groups.value.some(group => group.enabled && !modelsToSave(group).length))
const hasInvalidGroups = computed(() => hasMissingModels.value || groups.value.some(group => modelsToSave(group).length > maxModels))
const billingOptions = computed(() => [
  { value: 'token', label: t('qqModelMonitor.billingToken') },
  { value: 'per_request', label: t('qqModelMonitor.billingPerRequest') },
])
const displayModeOptions = computed(() => [
  { value: 'probe', label: t('qqModelMonitor.displayModeProbe') },
  { value: 'success_rate', label: t('qqModelMonitor.displayModeSuccessRate') },
])
const modelSections = [
  { billing: 'token' as const, label: 'qqModelMonitor.billingToken' },
  { billing: 'per_request' as const, label: 'qqModelMonitor.billingPerRequest' },
]
function reportedName(group: QQModelMonitorGroup) {
  const name = group.group_name?.trim()
  return name && name !== group.group_id ? name : ''
}
function isGroupNumber(id: string) {
  return /^\d{5,12}$/.test(id)
}
function compactGroupId(id: string) {
  return id.length > 12 ? id.slice(0, 4) + '…' + id.slice(-4) : id
}
function groupTitle(group: QQModelMonitorGroup) {
  return group.group_remark?.trim() || reportedName(group) || (isGroupNumber(group.group_id)
    ? group.group_id : t('qqModelMonitor.unnamedGroup', { id: compactGroupId(group.group_id) }))
}
function removeGroup(groupId: string) {
  groups.value = groups.value.filter(group => group.group_id !== groupId)
}
function modelsToSave(group: Pick<EditableGroup, 'models' | 'modelText'>) {
  return [...new Set([...group.models, ...parseModels(group.modelText)])]
}
function commitModels(group: EditableGroup) {
  const models = modelsToSave(group)
  if (models.length > maxModels) return
  group.models = models
  group.modelText = ''
}
function onModelEnter(group: EditableGroup, event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  commitModels(group)
}
function pasteModels(group: EditableGroup, event: ClipboardEvent) {
  const text = event.clipboardData?.getData('text/plain')
  if (!text || parseModels(text).length < 2) return
  event.preventDefault()
  const input = event.target as HTMLTextAreaElement
  group.modelText = group.modelText.slice(0, input.selectionStart) + text + group.modelText.slice(input.selectionEnd)
  commitModels(group)
}
function removeModel(group: EditableGroup, model: string) {
  group.models = group.models.filter(item => item !== model)
  group.modelText = parseModels(group.modelText).filter(item => item !== model).join(' ')
  group.usage_models = (group.usage_models || []).filter(item => item !== model)
  group.success_rate_models = (group.success_rate_models || []).filter(item => item !== model)
}
function isClassified(group: EditableGroup, field: 'usage_models' | 'success_rate_models', model: string) {
  const target = model.toLocaleLowerCase()
  return (group[field] || []).some(item => item.toLocaleLowerCase() === target)
}
function modelBilling(group: EditableGroup, model: string): 'token' | 'per_request' {
  return isClassified(group, 'usage_models', model) ? 'per_request' : 'token'
}
function modelDisplayMode(group: EditableGroup, model: string): 'probe' | 'success_rate' {
  return isClassified(group, 'success_rate_models', model) ? 'success_rate' : 'probe'
}
function sectionModels(group: EditableGroup, billing: 'token' | 'per_request') {
  return group.models.filter(model => modelBilling(group, model) === billing)
}
function setModelBilling(group: EditableGroup, model: string, billing: string) {
  group.classificationConfigured = true
  if (billing === 'per_request') {
    group.usage_models = [...new Set([...(group.usage_models || []).filter(item => item !== model), model])]
    group.success_rate_models = (group.success_rate_models || []).filter(item => item !== model)
  } else {
    group.usage_models = (group.usage_models || []).filter(item => item !== model)
  }
}
function setModelDisplayMode(group: EditableGroup, model: string, mode: string) {
  if (modelBilling(group, model) === 'per_request') return
  group.classificationConfigured = true
  const existing = (group.success_rate_models || []).filter(item => item !== model)
  group.success_rate_models = mode === 'success_rate' ? [...existing, model] : existing
}
function moveModel(group: EditableGroup, model: string, direction: -1 | 1) {
  const models = [...group.models]
  const section = sectionModels(group, modelBilling(group, model))
  const index = section.indexOf(model)
  const neighbor = section[index + direction]
  if (!neighbor) return
  const modelIndex = models.indexOf(model)
  const neighborIndex = models.indexOf(neighbor)
  ;[models[modelIndex], models[neighborIndex]] = [models[neighborIndex], models[modelIndex]]
  group.models = models
}
function parseModels(value: string) {
  return value.split(/[\s,，;；、]+/).filter(Boolean)
}
function statusText(status: QQModelMonitorGroupStatus) {
  if (!status.last_run_at) return t('qqModelMonitor.statusUnknown')
  const normalized = status.last_status === 'error' ? 'failed' : status.last_status
  return ['success', 'failed', 'partial'].includes(normalized) ? t(`qqModelMonitor.status.${normalized}`) : t('qqModelMonitor.statusUnknown')
}
function formatDate(value?: string) {
  if (!value) return t('qqModelMonitor.never')
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? t('qqModelMonitor.never') : date.toLocaleString()
}
async function read<T>(
  resource: Resource,
  request: (signal: AbortSignal) => Promise<T>,
  apply: (data: T) => void,
  onError?: () => void,
) {
  if (document.visibilityState !== 'visible' || reads.has(resource)) return
  const controller = new AbortController()
  reads.set(resource, controller)
  try {
    const data = await request(controller.signal)
    if (!controller.signal.aborted) apply(data)
  } catch {
    if (!controller.signal.aborted) onError?.()
  } finally {
    if (reads.get(resource) === controller) reads.delete(resource)
  }
}

function applyConfig(config: QQModelMonitorConfig) {
  groups.value = (config.groups || []).map(group => ({
    ...group,
    models: group.models || [],
    usage_models: group.usage_models || [],
    success_rate_models: group.success_rate_models || [],
    classificationConfigured: group.usage_models != null || group.success_rate_models != null,
    modelText: '',
  }))
  initial.value = draft.value
  version.value = config.version
  conflict.value = !version.value?.trim()
  configLoaded.value = true
  configError.value = false
  saveError.value = false
  saved.value = false
}

function loadConfig(discardEdits = false) {
  if (saving.value || (!discardEdits && (dirty.value || conflict.value))) return
  void read('config', getQQModelMonitorConfig, config => {
    configError.value = false
    if (configLoaded.value && !config.version?.trim()) {
      conflict.value = true
      return
    }
    // The user may have started editing while the background request was in flight.
    if (discardEdits || (!dirty.value && (!configLoaded.value || config.version !== version.value))) {
      applyConfig(config)
    }
  }, () => { configError.value = true })
}

function refresh() {
  loadConfig()
  void read('status', getQQModelMonitorStatus, status => { statuses.value = status.groups || [] })
}

async function save() {
  if (document.visibilityState !== 'visible' || saving.value || conflict.value || !dirty.value || hasInvalidGroups.value) return
  // A read started before this write must never replace the saved configuration.
  reads.get('config')?.abort()
  reads.delete('config')
  const controller = new AbortController()
  saveRequest = controller
  saving.value = true
  saved.value = false
  saveError.value = false
  try {
    const result = await saveQQModelMonitorConfig({
      version: version.value,
      groups: groups.value.map(group => {
        const { modelText, classificationConfigured, usage_models, success_rate_models, ...configGroup } = group
        const update = { ...configGroup, models: modelsToSave({ models: configGroup.models, modelText }) }
        if (!classificationConfigured) return update
        return {
          ...update,
          usage_models: update.models.filter(model => usage_models?.some(item => item.toLocaleLowerCase() === model.toLocaleLowerCase())),
          success_rate_models: update.models.filter(model => success_rate_models?.some(item => item.toLocaleLowerCase() === model.toLocaleLowerCase())),
        }
      }),
    }, controller.signal)
    if (controller.signal.aborted) return
    applyConfig(result)
    saved.value = true
  } catch (error) {
    if (controller.signal.aborted) return
    if ((error as { status?: number } | null)?.status === 409) conflict.value = true
    else saveError.value = true
  } finally {
    saving.value = false
    saveRequest = undefined
  }
}

function stopReading() {
  window.clearInterval(pollTimer)
  pollTimer = undefined
  for (const controller of reads.values()) controller.abort()
  reads.clear()
}

function syncVisibility() {
  if (document.visibilityState !== 'visible') {
    stopReading()
  } else if (pollTimer === undefined) {
    refresh()
    pollTimer = window.setInterval(refresh, 15_000)
  }
}

onMounted(() => {
  document.addEventListener('visibilitychange', syncVisibility)
  syncVisibility()
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', syncVisibility)
  stopReading()
  saveRequest?.abort()
})
</script>

<style scoped>
.qq-monitor { container: qq-monitor / inline-size; }
.qq-monitor, fieldset, .groups, footer { display: grid; grid-template-columns: minmax(0, 1fr); min-width: 0; gap: var(--p-space-16); }
.groups > :is(h3, .p-empty) { grid-column: 1 / -1; }
h3, h4 { font: var(--p-type-body); font-weight: 600; }
.command { user-select: all; color: var(--p-color-text); }
article {
  min-width: 0;
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.group-heading, .model-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--p-space-8); }
.group-heading h4 { min-width: 0; flex: 1 1 8rem; }
summary { cursor: pointer; width: fit-content; align-content: center; min-height: var(--p-target); font: var(--p-type-label); color: var(--p-color-text-secondary); }
details .p-field { margin-top: var(--p-space-8); }
.editor, .bot-status { display: grid; gap: var(--p-space-8); margin-top: var(--p-space-12); font: var(--p-type-label); }
.model-entry { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: start; gap: var(--p-space-8); }
.model-tags { display: flex; flex-wrap: wrap; gap: var(--p-space-6); max-height: 12rem; overflow: auto; }
.model-tags li { display: inline-flex; align-items: center; max-width: 100%; padding-inline-start: var(--p-space-8); background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); }
.model-sections { display: grid; gap: var(--p-space-12); }
.model-section { display: grid; gap: var(--p-space-6); min-width: 0; }
.model-section-heading { display: flex; align-items: center; gap: var(--p-space-8); color: var(--p-color-text-secondary); }
.model-section-heading h5 { font: var(--p-type-label); font-weight: 600; }
.model-section-heading span { font: var(--p-type-caption); }
.model-tags.model-rows { display: grid; gap: var(--p-space-6); max-height: 18rem; padding: 0; }
.model-tags.model-rows li { display: grid; grid-template-columns: minmax(8rem, 1fr) minmax(0, auto) auto; gap: var(--p-space-8); padding: var(--p-space-6) var(--p-space-8); }
.model-tags code, .bot-status code { font-size: inherit; min-width: 0; overflow-wrap: anywhere; }
.model-controls, .model-order-actions { display: flex; align-items: center; gap: var(--p-space-4); }
.model-controls :deep(.p-select) { min-width: 7rem; }
.model-controls :deep(.p-select-trigger) { min-height: var(--p-size-control-compact); font: var(--p-type-caption); }
.fixed-model-mode { color: var(--p-color-text-secondary); font: var(--p-type-caption); white-space: nowrap; }
.model-empty { padding-inline: var(--p-space-8); }
.bot-status { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.bot-status li { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: baseline; gap: var(--p-space-8); padding-block: var(--p-space-4); }
@container qq-monitor (min-width: 960px) {
  .groups { grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; }
}
@container qq-monitor (max-width: 360px) {
  article { padding: var(--p-space-12); }
  .model-tags.model-rows li { grid-template-columns: minmax(0, 1fr) auto; }
  .model-controls { grid-column: 1 / -1; flex-wrap: wrap; }
  .model-controls :deep(.p-select) { flex: 1 1 8rem; }
  .model-order-actions { grid-column: 2; grid-row: 1; }
  .bot-status li { grid-template-columns: auto 1fr; }
  .bot-status code { grid-row: 1; grid-column: 1 / -1; }
  .bot-status .p-help { text-align: end; }
}
</style>
