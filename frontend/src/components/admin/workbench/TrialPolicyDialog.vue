<template>
  <PDialog open :title="t('onsiteSupport.policy.title')" :close-label="t('onsiteSupport.close')" width="wide"
    :dismissible="!busy" @close="close">
    <p v-if="!policy && busy" role="status">{{ t('onsiteSupport.loading') }}</p>
    <div v-if="policy" class="policy-rules">
      <p>{{ t('onsiteSupport.policy.help') }}</p>
      <div v-for="code in policy.causes" :key="code" class="policy-row">
        <span>{{ t('onsiteSupport.risk.' + code) }}</span>
        <PSegmentedControl :label="t('onsiteSupport.risk.' + code)" :model-value="rules[code] || 'manual'"
          :options="ruleOptions(code)" :disabled="busy" @update:model-value="changeRule(code, $event)" />
      </div>
    </div>
    <PInlineAlert v-if="error" tone="danger" urgent>{{ t(error) }}</PInlineAlert>
    <template #footer>
      <PInlineAlert v-if="preview" tone="warning" class="policy-message">
        {{ t('onsiteSupport.policy.summary', { ...preview, amount: preview.amount.toFixed(2) }) }}
      </PInlineAlert>
      <PInlineAlert v-else-if="notice" tone="success" class="policy-message">{{ t(notice) }}</PInlineAlert>
      <PButton v-if="!policy" :disabled="busy" @click="load">{{ t('onsiteSupport.retry') }}</PButton>
      <PButton v-else-if="dirty" variant="primary" :loading="busy" @click="save">{{ t('onsiteSupport.admin.save') }}</PButton>
      <template v-else>
        <PButton data-test="trial-preview" :disabled="busy" @click="getPreview">{{ t('onsiteSupport.policy.preview') }}</PButton>
        <PButton v-if="preview && (preview.approve || preview.reject)" data-test="trial-apply" variant="primary" :disabled="busy" @click="apply">
          {{ t('onsiteSupport.policy.apply') }}
        </PButton>
      </template>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog, PInlineAlert, PSegmentedControl } from '@/components/passion'
import { applyTrialPolicy, getTrialPolicy, previewTrialPolicy, saveTrialPolicy } from '@/api/admin/trials'
import type { TrialBatchSummary, TrialPolicy, TrialRuleAction, TrialRules } from '@/api/admin/trials'

const emit = defineEmits<{ close: []; applied: [] }>()
const { t } = useI18n()
const policy = ref<TrialPolicy>()
const rules = ref<TrialRules>({})
const actions = ['manual', 'approve', 'reject'] as const
const dirty = computed(() => policy.value?.causes.some(code => (rules.value[code] || 'manual') !== (policy.value?.rules[code] || 'manual')))
const preview = ref<TrialBatchSummary>()
const notice = ref('')
const error = ref('')
const busy = ref(false)
const controller = new AbortController()
onBeforeUnmount(() => controller.abort())
function close() { if (!busy.value) emit('close') }
function mandatoryReview(code: string) {
  return ['browser', 'registration_ip_24h', 'registration_burst', 'usage_ip_association'].includes(code)
}
function ruleOptions(code: string) {
  return actions.map(value => ({ value, label: t('onsiteSupport.policy.' + value), disabled: mandatoryReview(code) && value !== 'manual' }))
}
function changeRule(code: string, action: TrialRuleAction) {
  if (busy.value || (mandatoryReview(code) && action !== 'manual')) return
  rules.value[code] = action
  preview.value = undefined
  notice.value = ''
  error.value = ''
}
async function run(work: () => Promise<void>, failure: string) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  notice.value = ''
  try { await work() } catch {
    if (!controller.signal.aborted) error.value = failure
  } finally { busy.value = false }
}
function load() {
  return run(async () => {
    policy.value = await getTrialPolicy(controller.signal)
    rules.value = { ...policy.value.rules }
  }, 'onsiteSupport.errors.config')
}
function save() {
  return run(async () => {
    policy.value = await saveTrialPolicy(rules.value, controller.signal)
    rules.value = { ...policy.value.rules }
    notice.value = 'onsiteSupport.policy.saved'
  }, 'onsiteSupport.errors.save')
}
function getPreview() {
  preview.value = undefined
  return run(async () => { preview.value = await previewTrialPolicy(controller.signal) }, 'onsiteSupport.errors.list')
}
function apply() {
  const token = preview.value?.token
  if (!token || dirty.value || busy.value) return
  preview.value = undefined
  return run(async () => {
    await applyTrialPolicy(token, controller.signal)
    notice.value = 'onsiteSupport.policy.applied'
    emit('applied')
  }, 'onsiteSupport.policy.repreview')
}
void load()
</script>

<style scoped>
.policy-rules { container-type: inline-size; overflow-wrap: anywhere; }
.policy-rules p { color: var(--p-color-text-secondary); font: var(--p-type-body); padding-bottom: var(--p-space-12); }
.policy-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); padding-block: var(--p-space-12); font: var(--p-type-label); }
.policy-row :deep(.p-segment span) { text-align: center; }
.policy-message { flex: 1 0 100%; }
@container (max-width: 590px) {
  .policy-row { grid-template-columns: minmax(0, 1fr); }
  .policy-row :deep(.p-segment label) { min-width: 0; flex: 1 1 0; }
  .policy-row :deep(.p-segment span) { padding-inline: var(--p-space-4); }
}
</style>
