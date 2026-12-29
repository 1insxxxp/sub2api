<template>
  <div class="gateway-errors">
    <div v-if="loading" class="flex justify-center py-8">
      <PSpinner :label="t('common.loading')" />
    </div>
    <PInlineAlert v-else-if="loadError" urgent tone="danger" :title="t('admin.publicGatewayErrors.failedToLoad')" data-testid="gateway-load-error">
      <p>{{ loadError }}</p>
      <PButton size="compact" data-testid="gateway-retry" @click="loadSettings">
        {{ t('common.retry') }}
      </PButton>
    </PInlineAlert>

    <fieldset v-else-if="settings" :disabled="saving" class="min-w-0 space-y-4">
      <div class="gateway-toolbar">
        <div class="p-help min-w-0 space-y-1">
          <p>{{ t('admin.publicGatewayErrors.description') }}</p>
          <p>{{ t('admin.publicGatewayErrors.orderHint') }}</p>
        </div>
        <div class="flex flex-wrap items-center justify-end gap-2">
          <PBadge v-if="dirty" role="status" tone="warning">
            {{ t('admin.publicGatewayErrors.unsaved') }}
          </PBadge>
          <PButton variant="primary" :loading="saving" :disabled="!dirty" data-testid="gateway-save" @click="save">
            {{ saving ? t('common.saving') : t('admin.publicGatewayErrors.saveAll') }}
          </PButton>
        </div>
      </div>
      <PInlineAlert v-if="saveError" urgent tone="danger" data-testid="gateway-save-error">{{ saveError }}</PInlineAlert>

      <section :aria-label="t('admin.publicGatewayErrors.rules')">
        <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
          <h4>{{ t('admin.publicGatewayErrors.rules') }} <span class="p-help ml-1">{{ settings.rules.length }}/100</span></h4>
          <PButton size="compact" :disabled="settings.rules.length >= 100" data-testid="gateway-add" @click="createRule">
            <PIcon name="plus" size="small" />{{ t('admin.publicGatewayErrors.createRule') }}
          </PButton>
        </div>
        <PEmptyState v-if="settings.rules.length === 0" compact :title="t('admin.publicGatewayErrors.empty')" />
        <div v-else class="gateway-rule-list">
          <div class="gateway-rule gateway-rule-heading" aria-hidden="true">
            <span>{{ t('admin.publicGatewayErrors.enabled') }}</span>
            <span>{{ t('admin.publicGatewayErrors.priority') }}</span>
            <span>{{ t('admin.publicGatewayErrors.name') }}</span>
            <span>{{ t('admin.publicGatewayErrors.sourceStatuses') }}</span>
            <span>{{ t('admin.publicGatewayErrors.responseStatus') }}</span>
            <span>{{ t('admin.publicGatewayErrors.message') }}</span>
            <span class="text-right">{{ t('common.actions') }}</span>
          </div>
          <ul>
            <li v-for="rule in settings.rules" :key="rule.id" class="gateway-rule" :data-rule-id="rule.id">
              <div class="gateway-rule-enabled">
                <PSwitch v-model="rule.enabled" hide-label :label="t('admin.publicGatewayErrors.toggleRule', { name: rule.name })" />
              </div>
              <div class="gateway-rule-priority text-xs tabular-nums">
                <span class="gateway-mobile-label">{{ t('admin.publicGatewayErrors.priority') }}</span>{{ rule.priority }}
              </div>
              <div class="gateway-rule-name min-w-0">
                <p class="break-words text-sm font-medium">{{ rule.name }}</p>
                <p v-if="rule.pattern" class="p-help mt-0.5 truncate font-mono" :title="rule.pattern">{{ rule.pattern }}</p>
              </div>
              <div class="gateway-rule-source min-w-0 text-xs tabular-nums">
                <span class="gateway-mobile-label">{{ t('admin.publicGatewayErrors.sourceStatuses') }}</span>
                <span class="break-words">{{ rule.upstream_statuses.length ? rule.upstream_statuses.join(', ') : t('admin.publicGatewayErrors.allStatuses') }}</span>
              </div>
              <div class="gateway-rule-status text-xs tabular-nums">
                <span class="gateway-mobile-label">{{ t('admin.publicGatewayErrors.responseStatus') }}</span>{{ rule.status }}
              </div>
              <div class="gateway-rule-message min-w-0">
                <code class="p-help break-all">{{ rule.code }}</code>
                <p class="mt-0.5 whitespace-pre-wrap break-words text-sm">{{ rule.message }}</p>
              </div>
              <div class="gateway-rule-actions flex justify-end">
                <PIconButton icon="edit" size="compact" :label="t('admin.publicGatewayErrors.editRuleName', { name: rule.name })"
                  :data-testid="`edit-rule-${rule.id}`" @click="editRule(rule)" />
                <PIconButton icon="trash" size="compact" :label="t('admin.publicGatewayErrors.deleteRuleName', { name: rule.name })"
                  :data-testid="`delete-rule-${rule.id}`" @click="settings.rules = settings.rules.filter(item => item.id !== rule.id)" />
              </div>
            </li>
          </ul>
        </div>
      </section>

      <section class="gateway-section" :aria-label="t('admin.publicGatewayErrors.defaults')">
        <h4 class="mb-2 text-sm font-medium">{{ t('admin.publicGatewayErrors.defaults') }}</h4>
        <div class="grid gap-4 sm:grid-cols-2">
          <fieldset v-for="section in fallbackSections" :key="section.key" class="min-w-0 space-y-2" :data-testid="section.key">
            <legend class="p-help mb-2">{{ section.label }}</legend>
            <div class="grid grid-cols-[5.5rem_minmax(0,1fr)] gap-2">
              <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.responseStatus') }}</span>
                <input v-model.number="settings[section.key].status" name="status" type="number" min="400" max="599" step="1" class="input text-sm" required />
              </label>
              <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.code') }}</span>
                <PInput v-model="settings[section.key].code" name="code" required />
              </label>
            </div>
            <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.message') }}</span>
              <PTextarea v-model="settings[section.key].message" name="message" :rows="2" required />
            </label>
          </fieldset>
        </div>
      </section>

      <section class="gateway-section" :aria-label="t('admin.publicGatewayErrors.preview.title')">
        <h4 class="mb-2 text-sm font-medium">{{ t('admin.publicGatewayErrors.preview.title') }}</h4>
        <form class="space-y-2" data-testid="gateway-preview-form" @submit.prevent="runPreview">
          <div class="grid gap-2 sm:max-w-md sm:grid-cols-2">
            <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.preview.status') }}</span>
              <input v-model.number="previewForm.status" type="number" min="0" max="599" step="1" class="input text-sm" required aria-describedby="gateway-preview-status-hint" data-testid="gateway-preview-status" />
            </label>
            <div><span class="input-label">{{ t('admin.publicGatewayErrors.preview.format') }}</span>
              <PSelect :model-value="previewForm.format" :options="formats" :label="t('admin.publicGatewayErrors.preview.format')"
                :disabled="saving" data-testid="gateway-preview-format" @update:model-value="value => { if (value) previewForm.format = value }" />
            </div>
          </div>
          <p id="gateway-preview-status-hint" class="input-hint">{{ t('admin.publicGatewayErrors.preview.unknownStatusHint') }}</p>
          <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.preview.diagnostic') }}</span>
            <PTextarea v-model="previewForm.diagnostic" :rows="3" data-testid="gateway-preview-diagnostic" />
          </label>
          <div class="flex flex-wrap items-center gap-2">
            <PButton type="submit" :loading="previewing">{{ previewing ? t('common.loading') : t('admin.publicGatewayErrors.preview.run') }}</PButton>
            <p v-if="previewForm.format === 'sse' || previewForm.format === 'responses'" class="p-help">{{ t('admin.publicGatewayErrors.preview.streamHint') }}</p>
          </div>
        </form>
        <PInlineAlert v-if="previewError" urgent tone="danger" class="mt-2" data-testid="gateway-preview-error">{{ previewError }}</PInlineAlert>
        <div v-if="previewResult" class="mt-3 space-y-2" aria-live="polite" data-testid="gateway-preview-result">
          <dl class="flex flex-wrap gap-x-5 gap-y-1 text-xs">
            <div class="flex gap-2"><dt class="text-gray-500 dark:text-gray-400">{{ t('admin.publicGatewayErrors.preview.matchedRule') }}</dt><dd>{{ previewResult.rule_name || previewResult.rule_id || t('admin.publicGatewayErrors.preview.defaultMatch') }}</dd></div>
            <div class="flex gap-2"><dt class="text-gray-500 dark:text-gray-400">{{ t('admin.publicGatewayErrors.preview.mappedStatus') }}</dt><dd>{{ previewResult.status }}</dd></div>
          </dl>
          <pre class="gateway-payload text-xs">{{ JSON.stringify(previewResult.payload, null, 2) }}</pre>
        </div>
      </section>
    </fieldset>

    <BaseDialog :show="editingRule !== null" :title="creating ? t('admin.publicGatewayErrors.createRule') : t('admin.publicGatewayErrors.editRule')" width="wide" appearance="neutral" :z-index="60" @close="editingRule = null">
      <form v-if="editingRule" id="public-gateway-rule-form" class="space-y-3" data-testid="gateway-rule-form" @submit.prevent="applyRule">
        <div class="grid gap-3 sm:grid-cols-[minmax(0,1fr)_7rem]">
          <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.name') }}</span>
            <PInput v-model="editingRule.name" name="name" required />
          </label>
          <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.priority') }}</span>
            <input v-model.number="editingRule.priority" name="priority" type="number" step="1" class="input text-sm" required />
          </label>
        </div>
        <PSwitch v-model="editingRule.enabled" name="enabled" :label="t('admin.publicGatewayErrors.enabled')" />
        <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.sourceStatuses') }}</span>
          <PInput v-model="statusesInput" name="upstream_statuses" placeholder="400, 429, 503" aria-describedby="gateway-status-hint" />
        </label>
        <p id="gateway-status-hint" class="input-hint">{{ t('admin.publicGatewayErrors.statusesHint') }}</p>
        <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.pattern') }}</span>
          <PInput v-model="editingRule.pattern" name="pattern" aria-describedby="gateway-pattern-hint" />
        </label>
        <p id="gateway-pattern-hint" class="input-hint">{{ t('admin.publicGatewayErrors.patternHint') }}</p>
        <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3">
          <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.responseStatus') }}</span>
            <input v-model.number="editingRule.status" name="status" type="number" min="400" max="599" step="1" class="input text-sm" required />
          </label>
          <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.code') }}</span>
            <PInput v-model="editingRule.code" name="code" required />
          </label>
        </div>
        <label class="block"><span class="input-label">{{ t('admin.publicGatewayErrors.message') }}</span>
          <PTextarea v-model="editingRule.message" name="message" :rows="3" required />
        </label>
        <PInlineAlert v-if="ruleError" urgent tone="danger" data-testid="gateway-rule-error">{{ ruleError }}</PInlineAlert>
      </form>
      <template #footer>
        <div class="flex flex-wrap justify-end gap-2">
          <PButton data-testid="gateway-rule-cancel" @click="editingRule = null">{{ t('common.cancel') }}</PButton>
          <PButton type="submit" form="public-gateway-rule-form" variant="primary">{{ t('admin.publicGatewayErrors.applyToDraft') }}</PButton>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  publicGatewayErrorsAPI,
  type PublicGatewayErrorFormat,
  type PublicGatewayErrorOutput,
  type PublicGatewayErrorPreviewResult,
  type PublicGatewayErrorRule,
  type PublicGatewayErrorSettings
} from '@/api/admin/publicGatewayErrors'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PBadge, PButton, PEmptyState, PIcon, PIconButton, PInlineAlert, PInput, PSelect, PSpinner, PSwitch, PTextarea } from '@/components/passion'

const emit = defineEmits<{
  'dirty-change': [dirty: boolean]
  'saving-change': [saving: boolean]
}>()
const { t } = useI18n()
const appStore = useAppStore()
const settings = ref<PublicGatewayErrorSettings | null>(null)
const savedSnapshot = ref('')
const loading = ref(false)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const dirty = computed(() => settings.value !== null && JSON.stringify(settings.value) !== savedSnapshot.value)
watch(dirty, value => emit('dirty-change', value), { immediate: true })
watch(saving, value => emit('saving-change', value), { immediate: true })

const fallbackSections = computed(() => [
  { key: 'bad_request_fallback' as const, label: t('admin.publicGatewayErrors.badRequestFallback') },
  { key: 'fallback' as const, label: t('admin.publicGatewayErrors.otherFallback') }
])

function cloneSettings(value: PublicGatewayErrorSettings): PublicGatewayErrorSettings {
  return JSON.parse(JSON.stringify(value))
}

async function loadSettings() {
  if (loading.value) return
  loading.value = true
  loadError.value = ''
  try {
    const loaded = await publicGatewayErrorsAPI.getSettings()
    settings.value = cloneSettings(loaded)
    savedSnapshot.value = JSON.stringify(settings.value)
  } catch (error) {
    loadError.value = extractApiErrorMessage(error, t('admin.publicGatewayErrors.failedToLoad'))
  } finally {
    loading.value = false
  }
}
onMounted(loadSettings)

function validStatus(status: number): boolean {
  return Number.isInteger(status) && status >= 400 && status <= 599
}

function validateOutput(output: PublicGatewayErrorOutput): string {
  if (!/^[a-z][a-z0-9_]{0,63}$/.test(output.code)) return t('admin.publicGatewayErrors.validation.code')
  if (!validStatus(output.status) || !output.message.trim()) return t('admin.publicGatewayErrors.validation.output')
  return ''
}

function validateRule(rule: PublicGatewayErrorRule): string {
  if (!rule.name.trim()) return t('admin.publicGatewayErrors.validation.name')
  if (!Number.isSafeInteger(rule.priority)) return t('admin.publicGatewayErrors.validation.priority')
  if (!rule.upstream_statuses.every(validStatus)) return t('admin.publicGatewayErrors.validation.sourceStatuses')
  if (!rule.upstream_statuses.length && !rule.pattern.trim()) return t('admin.publicGatewayErrors.validation.conditions')
  return validateOutput(rule)
}

function validateSettings(value: PublicGatewayErrorSettings): string {
  if (value.rules.length > 100) return t('admin.publicGatewayErrors.validation.limit')
  for (const rule of value.rules) {
    const error = validateRule(rule)
    if (error) return `${rule.name} · ${error}`
  }
  return validateOutput(value.fallback) || validateOutput(value.bad_request_fallback)
}

async function save() {
  if (!settings.value || saving.value || !dirty.value) return
  saveError.value = validateSettings(settings.value)
  if (saveError.value) return
  saving.value = true
  try {
    const saved = await publicGatewayErrorsAPI.updateSettings(cloneSettings(settings.value))
    settings.value = cloneSettings(saved)
    savedSnapshot.value = JSON.stringify(settings.value)
    appStore.showSuccess(t('admin.publicGatewayErrors.saved'))
  } catch (error) {
    saveError.value = extractApiErrorMessage(error, t('admin.publicGatewayErrors.failedToSave'))
  } finally {
    saving.value = false
  }
}

const editingRule = ref<PublicGatewayErrorRule | null>(null)
const creating = ref(false)
const statusesInput = ref('')
const ruleError = ref('')

function createRule() {
  if (!settings.value || settings.value.rules.length >= 100) return
  creating.value = true
  statusesInput.value = ''
  ruleError.value = ''
  editingRule.value = {
    id: `rule_${crypto.randomUUID()}`,
    name: '',
    enabled: true,
    priority: 100,
    upstream_statuses: [],
    pattern: '',
    status: 502,
    code: 'upstream_error',
    message: ''
  }
}

function editRule(rule: PublicGatewayErrorRule) {
  creating.value = false
  statusesInput.value = rule.upstream_statuses.join(', ')
  ruleError.value = ''
  editingRule.value = { ...rule, upstream_statuses: [...rule.upstream_statuses] }
}

function applyRule() {
  if (!editingRule.value || !settings.value) return
  const tokens = statusesInput.value.trim() ? statusesInput.value.trim().split(/[,，\s]+/) : []
  if (tokens.some(value => !/^\d{3}$/.test(value) || !validStatus(Number(value)))) {
    ruleError.value = t('admin.publicGatewayErrors.validation.sourceStatuses')
    return
  }
  const rule = { ...editingRule.value, name: editingRule.value.name.trim(), upstream_statuses: [...new Set(tokens.map(Number))] }
  ruleError.value = validateRule(rule)
  if (ruleError.value) return
  if (creating.value) settings.value.rules.push(rule)
  else settings.value.rules = settings.value.rules.map(existing => existing.id === rule.id ? rule : existing)
  editingRule.value = null
}

const formats = [
  { value: 'http', label: 'HTTP JSON' }, { value: 'sse', label: 'SSE' },
  { value: 'responses', label: 'Responses SSE' }, { value: 'gemini', label: 'Gemini JSON' }
] as const
const previewForm = reactive({ status: 502, diagnostic: '', format: 'http' as PublicGatewayErrorFormat })
const previewing = ref(false)
const previewError = ref('')
const previewResult = ref<PublicGatewayErrorPreviewResult | null>(null)
let previewRevision = 0
watch([settings, previewForm], () => {
  previewRevision++
  previewResult.value = null
  previewError.value = ''
}, { deep: true, flush: 'sync' })
onBeforeUnmount(() => { previewRevision++ })

async function runPreview() {
  if (!settings.value || previewing.value) return
  previewError.value = validateSettings(settings.value)
  if (previewForm.status !== 0 && !validStatus(previewForm.status)) previewError.value = t('admin.publicGatewayErrors.validation.previewStatus')
  if (previewError.value) return
  const revision = ++previewRevision
  previewing.value = true
  previewResult.value = null
  try {
    const result = await publicGatewayErrorsAPI.preview({ settings: cloneSettings(settings.value), ...previewForm })
    if (revision === previewRevision) previewResult.value = result
  } catch (error) {
    if (revision === previewRevision) previewError.value = extractApiErrorMessage(error, t('admin.publicGatewayErrors.preview.failed'))
  } finally {
    previewing.value = false
  }
}
</script>

<style scoped>
.gateway-errors { color: var(--p-color-text); overflow-wrap: anywhere; }
.gateway-errors h4 { font: var(--p-type-section); }
.gateway-errors :is(label, .grid > *), #public-gateway-rule-form label { min-width: 0; }
.gateway-toolbar { display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--p-space-12); }
.gateway-toolbar > :first-child { flex: 1 1 24rem; }
.gateway-toolbar > :last-child { margin-inline-start: auto; }
.gateway-section { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-16); }
.gateway-rule-list {
  max-height: min(26rem, 55dvh);
  overflow: auto;
  overscroll-behavior: contain;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.gateway-rule {
  display: grid;
  grid-template-columns: 44px 52px minmax(0, 1fr) minmax(0, .7fr) 72px minmax(0, 1.5fr) 88px;
  gap: var(--p-space-8);
  align-items: center;
  padding: var(--p-space-8) var(--p-space-12);
}
.gateway-rule + .gateway-rule { border-top: 1px solid var(--p-color-border-subtle); }
.gateway-rule-heading {
  position: sticky;
  top: 0;
  z-index: 1;
  min-height: var(--p-size-table-header);
  color: var(--p-color-text-secondary);
  background: var(--p-color-surface-muted);
  font: var(--p-type-caption);
}
.gateway-rule-enabled { display: flex; justify-content: center; }
.gateway-mobile-label { display: none; }
.gateway-payload {
  max-height: 17.5rem;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  padding: var(--p-space-12);
  background: var(--p-color-surface-muted);
}
@media (max-width: 1023px) {
  .gateway-rule-heading { display: none; }
  .gateway-rule-list { max-height: none; overflow: visible; }
  .gateway-rule {
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas: 'name enabled' 'priority priority' 'source source' 'status status' 'message message' 'actions actions';
    gap: var(--p-space-4) var(--p-space-8);
  }
  .gateway-rule-enabled { grid-area: enabled; }
  .gateway-rule-name { grid-area: name; }
  .gateway-rule-name p { white-space: normal; }
  .gateway-rule-priority { grid-area: priority; }
  .gateway-rule-source { grid-area: source; }
  .gateway-rule-status { grid-area: status; }
  .gateway-rule-message { grid-area: message; padding-block: var(--p-space-4); }
  .gateway-rule-actions { grid-area: actions; }
  .gateway-mobile-label { margin-right: var(--p-space-8); color: var(--p-color-text-secondary); }
  .gateway-rule .gateway-mobile-label { display: inline; }
}
</style>
