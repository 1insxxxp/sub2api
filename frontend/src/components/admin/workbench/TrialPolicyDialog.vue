<template>
  <BaseDialog :show="true" :title="t('onsiteSupport.policy.title')" width="wide"
    appearance="neutral" :show-close-button="!busy" :close-on-escape="!busy" @close="close">
    <p v-if="!policy && busy" role="status">{{ t('onsiteSupport.loading') }}</p>
    <div v-if="policy" class="space-y-4">
      <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('onsiteSupport.policy.help') }}</p>
      <table class="w-full text-sm">
        <thead><tr>
          <th scope="col" class="text-left">{{ t('onsiteSupport.admin.risk') }}</th>
          <th v-for="action in actions" :key="action" scope="col" class="px-1 text-center font-medium">{{ t('onsiteSupport.policy.' + action) }}</th>
        </tr></thead>
        <tbody><tr v-for="code in policy.causes" :key="code" class="border-b border-gray-200/60 dark:border-gray-700">
          <th scope="row" class="py-2 pr-1 text-left font-normal">{{ t('onsiteSupport.risk.' + code) }}</th>
          <td v-for="action in actions" :key="action" class="text-center">
            <label class="inline-flex min-h-11 w-full cursor-pointer items-center justify-center">
              <input type="radio" :name="'trial-rule-' + code" :checked="(rules[code] || 'manual') === action"
                :aria-label="t('onsiteSupport.risk.' + code) + ' · ' + t('onsiteSupport.policy.' + action)"
                :disabled="busy || (mandatoryReview(code) && action !== 'manual')" @change="changeRule(code, action)" />
            </label>
          </td>
        </tr></tbody>
      </table>
      <p v-if="preview" role="status" class="text-sm font-medium">{{ t('onsiteSupport.policy.summary', { ...preview, amount: preview.amount.toFixed(2) }) }}</p>
    </div>
    <p v-if="error" class="mt-3 text-sm text-red-600 dark:text-red-300" role="alert">{{ t(error) }}</p>
    <p v-if="notice" class="mt-3 text-sm" role="status">{{ t(notice) }}</p>
    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-end gap-2">
        <button v-if="!policy" class="btn btn-secondary" :disabled="busy" @click="load">{{ t('onsiteSupport.retry') }}</button>
        <template v-else>
          <button v-if="!dirty" class="btn btn-secondary" :disabled="busy" @click="getPreview">{{ t('onsiteSupport.policy.preview') }}</button>
          <button v-if="preview && (preview.approve || preview.reject)" class="btn btn-primary" :disabled="busy || dirty" @click="apply">
            {{ t('onsiteSupport.policy.apply') }}
          </button>
          <button v-if="dirty" class="btn btn-primary" :disabled="busy" @click="save">{{ t('onsiteSupport.admin.save') }}</button>
        </template>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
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
function changeRule(code: string, action: TrialRuleAction) {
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
