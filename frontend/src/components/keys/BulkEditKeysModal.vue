<template>
  <BaseDialog
    :show="show"
    :title="t('keys.bulkEdit.title')"
    width="normal"
    appearance="neutral"
    :close-on-escape="!submitting"
    :show-close-button="!submitting"
    @close="close"
  >
    <form id="bulk-edit-keys-form" v-bind="appearance" class="passion-ui bulk-keys" @submit.prevent="submit">
      <div class="bulk-heading">
        <strong>{{ t('keys.bulkEdit.selectedCount', { count: pendingKeys.length }) }}</strong>
        <p class="p-help">{{ t('keys.bulkEdit.hint') }}</p>
      </div>
      <fieldset :disabled="submitting">
        <div class="bulk-row">
          <PCheckbox v-model="enabled.group_id" :label="t('keys.groupLabel')" data-test="enable-group" />
          <PCombobox
            v-if="enabled.group_id" v-model="groupId" v-model:query="groupQuery" :options="groupOptions"
            :label="t('keys.groupLabel')"
            :placeholder="t('keys.selectGroup')" :search-placeholder="t('keys.searchGroup')"
            :loading-label="t('common.loading')" :empty-label="t('common.noGroupsAvailable')"
            :disabled="submitting" data-test="group-input"
          />
        </div>
        <div class="bulk-row">
          <PCheckbox v-model="enabled.status" :label="t('keys.statusLabel')" data-test="enable-status" />
          <PSelect v-if="enabled.status" v-model="status" :label="t('keys.statusLabel')"
            :options="statusOptions" :disabled="submitting" data-test="status-input" />
        </div>
        <div v-for="field in limitFields" :key="field.key" class="bulk-row">
          <PCheckbox v-model="enabled[field.key]" :label="t(field.label)" :data-test="`enable-${field.key}`" />
          <PNumberInput v-if="enabled[field.key]" v-model="limits[field.key]" required :min="0"
            :aria-label="t(field.label)" :help="t('keys.bulkEdit.limitHint')" :disabled="submitting"
            :data-test="`${field.key}-input`" @validity-change="invalidLimits[field.key] = !$event.valid">
            <template #prefix>$</template>
          </PNumberInput>
        </div>
        <div class="bulk-row">
          <PCheckbox v-model="enabled.expires_at" :label="t('keys.expiration')" data-test="enable-expiration" />
          <div v-if="enabled.expires_at" class="bulk-details">
            <PCheckbox v-model="neverExpires" :label="t('keys.noExpiration')" data-test="never-expires" />
            <PInput v-if="!neverExpires" v-model="expirationDate" type="datetime-local" required
              :aria-label="t('keys.expirationDate')" data-test="expiration-input" />
          </div>
        </div>
        <div v-for="field in ipFields" :key="field.key" class="bulk-row">
          <PCheckbox v-model="enabled[field.key]" :label="t(field.label)" :data-test="`enable-${field.key}`" />
          <div v-if="enabled[field.key]" class="bulk-details">
            <PTextarea v-model="ipLists[field.key]" :rows="3" :aria-label="t(field.label)" spellcheck="false"
              :aria-describedby="`bulk-${field.key}-help`" :data-test="`${field.key}-input`" />
            <p :id="`bulk-${field.key}-help`" class="p-help">{{ t('keys.bulkEdit.ipHint') }}</p>
          </div>
        </div>
      </fieldset>
      <PInlineAlert v-if="validationError" tone="danger" urgent :title="validationError" />
      <PInlineAlert v-if="failures.length" tone="danger" urgent :title="t('keys.bulkEdit.failureHint')">
        <ul class="bulk-failures">
          <li v-for="failure in failures" :key="failure.id">
            #{{ failure.id }} {{ failure.name }}: {{ failure.message }}
          </li>
        </ul>
      </PInlineAlert>
    </form>
    <template #footer>
      <div v-bind="appearance" class="passion-ui bulk-actions">
        <PButton :disabled="submitting" @click="close">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="bulk-edit-keys-form" variant="primary" :loading="submitting"
          :disabled="!canSubmit" data-test="submit">
          {{ submitting ? t('keys.saving') : t('keys.bulkEdit.apply', { count: pendingKeys.length }) }}
        </PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { keysAPI } from '@/api'
import { useAppStore } from '@/stores/app'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PCheckbox, PCombobox, PInlineAlert, PInput, PNumberInput, PSelect, PTextarea } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import type { ApiKey, Group, UpdateApiKeyRequest } from '@/types'

type SelectedKey = Pick<ApiKey, 'id' | 'name'>
type LimitField = 'quota' | 'rate_limit_5h' | 'rate_limit_1d' | 'rate_limit_7d'
type IPField = 'ip_whitelist' | 'ip_blacklist'
type EditableField = LimitField | IPField | 'group_id' | 'status' | 'expires_at'

const props = defineProps<{
  show: boolean
  selectedKeys: SelectedKey[]
  groups: Group[]
}>()
const emit = defineEmits<{
  close: []
  updated: [succeededIds: number[]]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const appearance = usePassionAppearance()
const submitting = ref(false)
const pendingKeys = ref<SelectedKey[]>([])
const failures = ref<Array<{ id: number; name: string; message: string }>>([])
const enabled = reactive<Record<EditableField, boolean>>({
  group_id: false,
  status: false,
  quota: false,
  rate_limit_5h: false,
  rate_limit_1d: false,
  rate_limit_7d: false,
  expires_at: false,
  ip_whitelist: false,
  ip_blacklist: false
})
const groupId = ref<number | null>(null)
const groupQuery = ref('')
const status = ref<'active' | 'inactive'>('active')
const invalidLimits = reactive<Partial<Record<LimitField, boolean>>>({})
const limits = reactive<Record<LimitField, number | null>>({
  quota: null, rate_limit_5h: null, rate_limit_1d: null, rate_limit_7d: null
})
const ipLists = reactive<Record<IPField, string>>({ ip_whitelist: '', ip_blacklist: '' })
const neverExpires = ref(false)
const expirationDate = ref('')
const limitFields: Array<{ key: LimitField; label: string }> = [
  { key: 'quota', label: 'keys.quotaAmount' },
  { key: 'rate_limit_5h', label: 'keys.rateLimit5h' },
  { key: 'rate_limit_1d', label: 'keys.rateLimit1d' },
  { key: 'rate_limit_7d', label: 'keys.rateLimit7d' }
]
const ipFields: Array<{ key: IPField; label: string }> = [
  { key: 'ip_whitelist', label: 'keys.ipWhitelist' },
  { key: 'ip_blacklist', label: 'keys.ipBlacklist' }
]
const groupOptions = computed(() => props.groups.map((group) => ({ value: group.id, label: group.name })))
const statusOptions = computed(() => [
  { value: 'active', label: t('keys.enable') },
  { value: 'inactive', label: t('keys.disable') }
] as const)

const validationError = computed(() => {
  if (enabled.group_id && !props.groups.some((group) => group.id === groupId.value)) {
    return t('keys.groupRequired')
  }
  for (const { key } of limitFields) {
    if (!enabled[key]) continue
    const value = limits[key]
    if (invalidLimits[key] || value === null || !Number.isFinite(value) || value < 0) {
      return t('keys.bulkEdit.invalidLimit')
    }
  }
  if (enabled.expires_at && !neverExpires.value && !Number.isFinite(Date.parse(expirationDate.value))) {
    return t('keys.bulkEdit.invalidExpiration')
  }
  return ''
})
const canSubmit = computed(() =>
  pendingKeys.value.length > 0 && Object.values(enabled).some(Boolean)
  && !validationError.value && !submitting.value
)

watch(() => props.show, (show) => {
  if (!show) return
  pendingKeys.value = props.selectedKeys.map(({ id, name }) => ({ id, name }))
  failures.value = []
  for (const field of Object.keys(enabled) as EditableField[]) enabled[field] = false
  for (const { key } of limitFields) {
    limits[key] = null
    invalidLimits[key] = false
  }
  for (const { key } of ipFields) ipLists[key] = ''
  groupId.value = null
  groupQuery.value = ''
  status.value = 'active'
  neverExpires.value = false
  expirationDate.value = ''
}, { immediate: true })

const close = () => {
  if (!submitting.value) emit('close')
}

const errorMessage = (error: unknown): string => {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : t('keys.failedToSave')
}

const submit = async () => {
  if (!canSubmit.value) return
  const updates: UpdateApiKeyRequest = {}
  if (enabled.group_id) updates.group_id = groupId.value
  if (enabled.status) updates.status = status.value
  for (const { key } of limitFields) {
    if (enabled[key]) updates[key] = Number(limits[key])
  }
  for (const { key } of ipFields) {
    if (enabled[key]) updates[key] = ipLists[key].split('\n').map((ip) => ip.trim()).filter(Boolean)
  }
  if (enabled.expires_at) {
    updates.expires_at = neverExpires.value ? '' : new Date(expirationDate.value).toISOString()
  }

  submitting.value = true
  try {
    const result = await keysAPI.bulkUpdate(pendingKeys.value.map((key) => key.id), updates)
    failures.value = result.failures.map(({ id, error }) => ({
      id,
      name: pendingKeys.value.find((key) => key.id === id)?.name ?? '',
      message: errorMessage(error)
    }))
    const failedIds = new Set(result.failures.map(({ id }) => id))
    pendingKeys.value = pendingKeys.value.filter((key) => failedIds.has(key.id))
    if (result.succeededIds.length) emit('updated', result.succeededIds)
    if (result.failures.length) {
      appStore.showError(t('keys.bulkEdit.partialFailure', {
        success: result.succeededIds.length, failed: result.failures.length
      }))
    } else {
      appStore.showSuccess(t('keys.bulkEdit.success', { count: result.succeededIds.length }))
      emit('close')
    }
  } catch (error) {
    appStore.showError(errorMessage(error))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.passion-ui.bulk-keys, .passion-ui.bulk-actions { background: transparent; }
.bulk-keys, .bulk-heading, .bulk-details { display: grid; min-width: 0; gap: var(--p-space-8); }
.bulk-heading { gap: var(--p-space-4); padding-bottom: var(--p-space-8); font: var(--p-type-label); }
.bulk-keys fieldset { min-width: 0; margin: 0; padding: 0; border: 0; }
.bulk-row {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  gap: var(--p-space-12);
  align-items: start;
  padding-block: var(--p-space-8);
  border-top: 1px solid var(--p-color-border-subtle);
}
.bulk-row > :only-child { grid-column: 1 / -1; }
.bulk-row :deep(.p-check) { min-height: var(--p-size-control); justify-content: flex-start; overflow-wrap: anywhere; }
.bulk-failures { max-height: 10rem; overflow: auto; overflow-wrap: anywhere; }
.bulk-actions { display: flex; flex-wrap: wrap; gap: var(--p-space-8); justify-content: flex-end; }
@media (max-width: 540px) {
  .bulk-row { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-4); padding-block: var(--p-space-4); }
  .bulk-row :deep(.p-check) { min-height: var(--p-size-touch-target); }
  .bulk-row > :nth-child(2) { margin-bottom: var(--p-space-8); }
}
</style>
