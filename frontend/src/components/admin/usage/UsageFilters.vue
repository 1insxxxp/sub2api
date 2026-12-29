<template>
  <PListToolbar v-model:filters-open="filtersExpanded" class="usage-list-filters" :filter-label="t('common.filter')" :active-filters="activeExtraFilters">
    <template #search>
      <div class="usage-search-field">
        <PCombobox v-model:query="userKeyword" :model-value="filters.user_id ?? null" :options="userOptions"
          :label="t('admin.usage.userFilter')" :placeholder="t('admin.usage.searchUserPlaceholder')"
          :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')" :loading="userLoading"
          :query-error="userError" :retry-label="t('common.retry')" filter-mode="remote"
          @search="debounceUserSearch" @retry="debounceUserSearch" @update:model-value="chooseUser">
          <template #option="{ option }"><span class="usage-option-label">{{ option.label }}</span><span class="usage-option-id">#{{ option.value }}</span></template>
        </PCombobox>
        <PIconButton v-if="filters.user_id" icon="x" :label="t('common.clear')" @click="clearUser" />
      </div>
    </template>
    <template #actions>
      <slot name="after-filter" />
      <template v-if="showActions">
        <PIconButton icon="refresh" :label="t('common.refresh')" @click="$emit('refresh')" />
        <PButton variant="ghost" @click="$emit('reset')">{{ t('common.reset') }}</PButton>
        <slot name="after-reset" />
        <template v-if="mode === 'usage' && showRecordActions">
          <PIconButton icon="trash" :label="t('admin.usage.cleanup.button')" @click="$emit('cleanup')" />
          <PButton :loading="exporting" @click="$emit('export')"><template #leading><PIcon name="download" /></template>{{ t('usage.exportExcel') }}</PButton>
        </template>
      </template>
    </template>
    <template v-if="hasExtraFilters" #filters>
      <PFormField v-if="mode === 'usage' || mode === 'errors' || mode === 'cleanup'" :label="t('usage.apiKeyFilter')">
        <div class="usage-search-field">
          <PCombobox v-model:query="apiKeyKeyword" :model-value="filters.api_key_id ?? null" :options="apiKeyOptions"
            :label="t('usage.apiKeyFilter')" :placeholder="t('admin.usage.searchApiKeyPlaceholder')"
            :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')" :loading="apiKeyLoading"
            :query-error="apiKeyError" :retry-label="t('common.retry')" filter-mode="remote"
            @search="debounceApiKeySearch" @retry="debounceApiKeySearch" @update:open="onApiKeyOpen" @update:model-value="chooseApiKey" />
          <PIconButton v-if="filters.api_key_id" icon="x" :label="t('common.clear')" @click="onClearApiKey" />
        </div>
      </PFormField>
      <PFormField v-if="mode === 'usage' || mode === 'errors' || mode === 'cleanup'" :label="t('admin.usage.account')">
        <div class="usage-search-field">
          <PCombobox v-model:query="accountKeyword" :model-value="filters.account_id ?? null" :options="accountOptions"
            :label="t('admin.usage.account')" :placeholder="t('admin.usage.searchAccountPlaceholder')"
            :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')" :loading="accountLoading"
            :query-error="accountError" :retry-label="t('common.retry')" filter-mode="remote"
            @search="debounceAccountSearch" @retry="debounceAccountSearch" @update:model-value="chooseAccount" />
          <PIconButton v-if="filters.account_id" icon="x" :label="t('common.clear')" @click="clearAccount" />
        </div>
      </PFormField>
      <PFormField v-for="field in selectFields" :key="field.key" :label="field.label">
        <PCombobox v-if="field.searchable" v-model:query="queries[field.key]" :model-value="selectedValue(field.key)"
          :options="field.options" :label="field.label" :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')"
          @update:model-value="setSelectedValue(field.key, $event)" />
        <PSelect v-else :model-value="selectedValue(field.key)" :options="field.options" :label="field.label"
          @update:model-value="setSelectedValue(field.key, $event)" />
      </PFormField>
    </template>
  </PListToolbar>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, toRef, watch, computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { PButton, PCombobox, PFormField, PIcon, PIconButton, PListToolbar, PSelect, type Option } from '@/components/passion'
import { COMMON_ERROR_STATUS_CODES } from '@/utils/errorBadges'
import type { SimpleApiKey, SimpleUser } from '@/api/admin/usage'

type ModelValue = Record<string, any>
interface Props {
  modelValue: ModelValue
  exporting: boolean
  startDate: string
  endDate: string
  showActions?: boolean
  showRecordActions?: boolean
  modelOptions?: string[]
  mode?: 'usage' | 'errors' | 'ranking' | 'recharge' | 'cleanup'
  flat?: boolean
}
const props = withDefaults(defineProps<Props>(), { showActions: true, showRecordActions: true, mode: 'usage', flat: false })
const emit = defineEmits(['update:modelValue', 'change', 'refresh', 'reset', 'export', 'cleanup'])
const { t } = useI18n()
const filters = toRef(props, 'modelValue')
// Keep the record list visible on phones. Desktop and tablet retain the
// expanded filter workspace for faster repeated operations.
const filtersExpanded = ref(typeof window === 'undefined' || window.innerWidth >= 768)
const hasExtraFilters = computed(() => ['usage', 'errors', 'cleanup'].includes(props.mode))
const activeExtraFilters = computed(() => {
  const fields = ['api_key_id', 'model', 'account_id', 'group_id', ...selectFields.value.map(field => field.key)]
  return new Set(fields.filter(field => filters.value[field] != null && filters.value[field] !== '')).size
})
const queries = reactive<Record<string, string>>({ model: '', group_id: '' })
const groups = ref<Option<number>[]>([])
const modelOptions = computed(() => [{ value: null, label: t('admin.usage.allModels') }, ...(props.modelOptions ?? []).map(value => ({ value, label: value }))])
type FilterOption = { value: string | number | boolean | null; label: string }
type FilterField = { key: string; label: string; source: FilterOption[]; options: Option[]; searchable?: boolean }
const selectFields = computed<FilterField[]>(() => {
  const shared: Omit<FilterField, 'options'>[] = [
    { key: 'model', label: t('usage.model'), source: modelOptions.value, searchable: true },
    { key: 'group_id', label: t('admin.usage.group'), source: [{ value: null, label: t('admin.usage.allGroups') }, ...groups.value], searchable: true },
  ]
  if (props.mode === 'usage' || props.mode === 'cleanup') {
    shared.push(
      { key: 'request_type', label: t('usage.type'), source: [{ value: null, label: t('admin.usage.allTypes') }, ...['ws_v2', 'live', 'stream', 'sync', 'cyber'].map(value => ({ value, label: t('usage.' + (value === 'ws_v2' ? 'ws' : value)) }))] },
      { key: 'billing_type', label: t('admin.usage.billingType'), source: [{ value: null, label: t('admin.usage.allBillingTypes') }, { value: 0, label: t('admin.usage.billingTypeBalance') }, { value: 1, label: t('admin.usage.billingTypeSubscription') }] },
    )
  }
  if (props.mode === 'usage') shared.push(
    { key: 'native_compaction_v2', label: t('usage.compactionFilter'), source: [{ value: null, label: t('usage.allCompactionTypes') }, { value: true, label: t('usage.compactionOnly') }] },
    { key: 'billing_mode', label: t('admin.usage.billingMode'), source: [{ value: null, label: t('admin.usage.allBillingModes') }, ...['token', 'per_request', 'image', 'video'].map(value => ({ value, label: t('admin.usage.billingMode' + ({ token: 'Token', per_request: 'PerRequest', image: 'Image', video: 'Video' }[value])) }))] },
    { key: 'upstream_model_mismatch', label: t('admin.usage.upstreamModelAudit'), source: [{ value: null, label: t('admin.usage.allUpstreamModelAudit') }, { value: true, label: t('admin.usage.upstreamModelMismatchOnly') }, { value: false, label: t('admin.usage.upstreamModelMatchedOnly') }] },
  )
  if (props.mode === 'errors') shared.push(
    { key: 'error_phase', label: t('admin.ops.errorLog.type'), source: [{ value: null, label: t('admin.usage.allTypes') }, ...Object.entries({ upstream: 'Upstream', account_auth: 'AccountAuth', request: 'Request', auth: 'Auth', routing: 'Routing', internal: 'Internal' }).map(([value, key]) => ({ value, label: t('admin.ops.errorLog.type' + key) }))] },
    { key: 'error_category', label: t('usage.errors.category'), source: [{ value: null, label: t('usage.errors.allCategories') }, ...['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber'].map(value => ({ value, label: t('usage.errors.categories.' + value) }))] },
    { key: 'status_code', label: t('admin.ops.errorLog.status'), source: [{ value: null, label: t('usage.errors.allStatuses') }, ...COMMON_ERROR_STATUS_CODES.map(value => ({ value, label: String(value) }))] },
  )
  return shared.map(field => ({ ...field, options: field.source.map(option => ({ label: option.label, value: encode(option.value) })) }))
})
// Encode selection values so null, booleans and numeric zero retain their API meaning.
const encode = (value: FilterOption['value']): string => JSON.stringify(value)
const selectedValue = (key: string) => encode(filters.value[key] ?? null)
function setSelectedValue(key: string, value: string | number | null) {
  const field = selectFields.value.find(item => item.key === key)
  const selected = field?.source.find(option => encode(option.value) === value)
  if (!selected) return
  filters.value[key] = selected.value
  emit('change')
}

const userKeyword = ref('')
const userResults = ref<SimpleUser[]>([])
const selectedUser = ref<SimpleUser | null>(null)
const userLoading = ref(false)
const userError = ref('')
let userTimer: ReturnType<typeof setTimeout> | undefined
let userSearchSequence = 0
const apiKeyKeyword = ref('')
const apiKeyResults = ref<SimpleApiKey[]>([])
const selectedApiKey = ref<SimpleApiKey | null>(null)
const apiKeyLoading = ref(false)
const apiKeyError = ref('')
let apiKeyTimer: ReturnType<typeof setTimeout> | undefined
let apiKeySequence = 0
interface SimpleAccount { id: number; name: string }
const accountKeyword = ref('')
const accountResults = ref<SimpleAccount[]>([])
const selectedAccount = ref<SimpleAccount | null>(null)
const accountLoading = ref(false)
const accountError = ref('')
let accountTimer: ReturnType<typeof setTimeout> | undefined
let accountSequence = 0
const userOptions = computed(() => {
  const rows = [...userResults.value]
  if (selectedUser.value && !rows.some(row => row.id === selectedUser.value?.id)) rows.unshift(selectedUser.value)
  return rows.map(row => ({ value: row.id, label: row.email + (row.deleted ? ' (' + t('admin.usage.userDeletedBadge') + ')' : '') }))
})
const apiKeyOptions = computed(() => {
  const rows = [...apiKeyResults.value]
  if (selectedApiKey.value && !rows.some(row => row.id === selectedApiKey.value?.id)) rows.unshift(selectedApiKey.value)
  return rows.map(row => ({ value: row.id, label: row.name || '#' + row.id }))
})
const accountOptions = computed(() => {
  const rows = [...accountResults.value]
  if (selectedAccount.value && !rows.some(row => row.id === selectedAccount.value?.id)) rows.unshift(selectedAccount.value)
  return rows.map(row => ({ value: row.id, label: row.name }))
})
function clearPendingUserSearch() {
  clearTimeout(userTimer)
  userSearchSequence++
  userLoading.value = false
  userError.value = ''
}
function debounceUserSearch() {
  clearPendingUserSearch()
  const query = userKeyword.value.trim()
  const sequence = userSearchSequence
  userResults.value = []
  if (!query) return
  userLoading.value = true
  userTimer = setTimeout(async () => {
    try {
      const rows = await adminAPI.usage.searchUsers(query)
      if (sequence === userSearchSequence) userResults.value = rows.sort((a, b) => Number(a.deleted) - Number(b.deleted))
    } catch {
      if (sequence === userSearchSequence) userError.value = t('common.loadFailed')
    } finally { if (sequence === userSearchSequence) userLoading.value = false }
  }, 300)
}
function debounceApiKeySearch() {
  clearTimeout(apiKeyTimer)
  const sequence = ++apiKeySequence
  const userId = filters.value.user_id
  const query = apiKeyKeyword.value
  apiKeyLoading.value = true
  apiKeyError.value = ''
  apiKeyTimer = setTimeout(async () => {
    try {
      const rows = await adminAPI.usage.searchApiKeys(userId, query)
      if (sequence === apiKeySequence) apiKeyResults.value = rows
    } catch {
      if (sequence === apiKeySequence) apiKeyError.value = t('common.loadFailed')
    } finally { if (sequence === apiKeySequence) apiKeyLoading.value = false }
  }, 300)
}
async function chooseUser(id: number | null) {
  const user = userResults.value.find(row => row.id === id)
  if (!user) return
  clearPendingUserSearch()
  selectedUser.value = user
  filters.value.user_id = user.id
  clearApiKey()
  debounceApiKeySearch()
  emit('change')
}
function clearUser() {
  clearPendingUserSearch()
  userKeyword.value = ''
  userResults.value = []
  selectedUser.value = null
  filters.value.user_id = undefined
  clearApiKey()
  emit('change')
}
function chooseApiKey(id: number | null) {
  const key = apiKeyResults.value.find(row => row.id === id)
  if (!key) return
  selectedApiKey.value = key
  filters.value.api_key_id = key.id
  emit('change')
}
function clearApiKey() {
  clearTimeout(apiKeyTimer)
  apiKeySequence++
  apiKeyKeyword.value = ''
  apiKeyResults.value = []
  selectedApiKey.value = null
  apiKeyError.value = ''
  apiKeyLoading.value = false
  filters.value.api_key_id = undefined
}
function onClearApiKey() { clearApiKey(); emit('change') }
function onApiKeyOpen(open: boolean) { if (open && !apiKeyResults.value.length && !apiKeyLoading.value) debounceApiKeySearch() }
function debounceAccountSearch() {
  clearTimeout(accountTimer)
  const sequence = ++accountSequence
  const query = accountKeyword.value.trim()
  accountResults.value = []
  accountError.value = ''
  accountLoading.value = !!query
  if (!query) return
  accountTimer = setTimeout(async () => {
    try {
      const response = await adminAPI.accounts.list(1, 20, { search: query })
      if (sequence === accountSequence) accountResults.value = response.items.map(row => ({ id: row.id, name: row.name }))
    } catch {
      if (sequence === accountSequence) accountError.value = t('common.loadFailed')
    } finally { if (sequence === accountSequence) accountLoading.value = false }
  }, 300)
}
function chooseAccount(id: number | null) {
  const account = accountResults.value.find(row => row.id === id)
  if (!account) return
  selectedAccount.value = account
  filters.value.account_id = account.id
  emit('change')
}
function clearAccount() {
  clearTimeout(accountTimer)
  accountSequence++
  accountKeyword.value = ''
  accountResults.value = []
  selectedAccount.value = null
  accountLoading.value = false
  accountError.value = ''
  filters.value.account_id = undefined
  emit('change')
}
watch(() => props.startDate, value => { filters.value.start_date = value }, { immediate: true })
watch(() => props.endDate, value => { filters.value.end_date = value }, { immediate: true })
watch(() => filters.value.user_id, id => {
  if (!id) { clearPendingUserSearch(); selectedUser.value = null; userKeyword.value = ''; userResults.value = [] }
})
watch(() => filters.value.api_key_id, id => {
  if (id) return
  clearTimeout(apiKeyTimer)
  apiKeySequence++
  selectedApiKey.value = null
  apiKeyKeyword.value = ''
  apiKeyResults.value = []
  apiKeyError.value = ''
  apiKeyLoading.value = false
}, { flush: 'sync' })
watch(() => filters.value.account_id, id => {
  if (id) return
  clearTimeout(accountTimer)
  accountSequence++
  selectedAccount.value = null
  accountKeyword.value = ''
  accountResults.value = []
  accountError.value = ''
  accountLoading.value = false
}, { flush: 'sync' })
onMounted(async () => {
  try { const response = await adminAPI.groups.list(1, 1000); groups.value = response.items.map(group => ({ value: group.id, label: group.name })) } catch { /* Main records remain available when filter options fail. */ }
})
onUnmounted(() => { clearPendingUserSearch(); clearTimeout(apiKeyTimer); clearTimeout(accountTimer); apiKeySequence++; accountSequence++ })
function setUserKeyword(email: string) {
  clearPendingUserSearch()
  selectedUser.value = filters.value.user_id ? { id: filters.value.user_id, email, deleted: false } : null
  userKeyword.value = ''
  userResults.value = []
}
const getUserSearchRevision = () => userSearchSequence
defineExpose({ getUserSearchRevision, setUserKeyword })
</script>

<style scoped>
.usage-list-filters { padding-block: var(--p-space-16); }
.usage-search-field { display: flex; align-items: center; min-width: 0; gap: var(--p-space-4); }
.usage-search-field > :first-child { min-width: 0; flex: 1; }
.usage-option-label { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.usage-option-id { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.usage-list-filters :deep(.p-filters) { grid-template-columns: repeat(4, minmax(0, 1fr)); }
@media (max-width: 1199px) { .usage-list-filters :deep(.p-filters) { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 767px) {
  .usage-list-filters :deep(.p-filters) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .usage-list-filters :deep(.p-controls) { display: grid; grid-template-columns: minmax(0, 1fr) auto; }
  .usage-list-filters :deep(.p-search) { min-width: 0; }
  .usage-list-filters :deep(.p-controls > .p-actions) { grid-column: 1 / -1; width: 100%; justify-content: flex-start; }
}
@media (max-width: 379px) { .usage-list-filters :deep(.p-filters) { grid-template-columns: minmax(0, 1fr); } }
</style>
