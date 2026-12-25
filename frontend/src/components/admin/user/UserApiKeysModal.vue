<template>
  <BaseDialog :show="show" :title="t('admin.users.userApiKeys')" width="wide" @close="emit('close')">
    <div v-if="user" class="p-fields">
      <UserDialogIdentity :user="user" />
      <PSpinner v-if="loading" :label="t('common.loading')" announce />
      <PInlineAlert v-else-if="failed" tone="danger" urgent>
        {{ t('admin.users.failedToLoadApiKeys') }}
        <template #actions><PButton size="compact" @click="load">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <p v-else-if="!apiKeys.length" class="p-help">{{ t('admin.users.noApiKeys') }}</p>
      <template v-else>
        <PInlineAlert v-if="groupsFailed" tone="danger" urgent>
          {{ t('admin.users.failedToLoadGroups') }}
          <template #actions><PButton size="compact" @click="loadGroups">{{ t('common.retry') }}</PButton></template>
        </PInlineAlert>
        <ul class="p-record-list">
          <li v-for="entry in apiKeys" :key="entry.id" class="p-record-row key-row" data-stack>
            <div>
              <div class="key-name">
                <PIcon name="key" /><span class="p-record-title">{{ entry.name }}</span>
                <PStatusBadge :tone="statusTones[entry.status]" :label="statusTones[entry.status] ? t(`keys.status.${entry.status}`) : t('common.unknown')" />
              </div>
              <code class="p-record-meta">{{ masked(entry.key) }}</code>
              <p class="p-record-meta">{{ t('admin.users.columns.created') }}: {{ formatDateTime(entry.created_at) }}</p>
            </div>
            <div class="key-group">
              <div class="p-controls p-record-meta">
                {{ t('admin.users.group') }}
                <PSpinner v-if="updatingKeyIds.has(entry.id) || loadingGroups" :label="t('common.loading')" :size="16" announce />
                <GroupBadge v-if="entry.group_id && entry.group" :name="entry.group.name" :platform="entry.group.platform"
                  :subscription-type="entry.group.subscription_type" :rate-multiplier="entry.group.rate_multiplier"
                  :peak-rate-enabled="entry.group.peak_rate_enabled" :peak-start="entry.group.peak_start" :peak-end="entry.group.peak_end"
                  :peak-rate-multiplier="entry.group.peak_rate_multiplier" :wrap-name="true" />
              </div>
              <PCombobox v-model:query="queries[entry.id]" :model-value="entry.group_id ?? 0" :options="groupOptions"
                :label="`${t('admin.users.group')} · ${entry.name}`" :search-placeholder="t('common.search')" data-test="group-selector-trigger"
                :empty-label="t('common.noData')" :loading-label="t('common.loading')" :disabled="loadingGroups || groupsFailed || updatingKeyIds.has(entry.id)"
                close-on-width-change @update:model-value="changeGroup(entry, $event)">
                <template #option="{ option }">
                  <UserKeyGroupOption v-if="option.value" :group="byId.get(option.value)" />
                  <span v-else>{{ option.label }}</span>
                </template>
              </PCombobox>
            </div>
          </li>
        </ul>
      </template>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import type { AdminUser, AdminGroup, ApiKey } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import UserKeyGroupOption from './UserKeyGroupOption.vue'
import { PButton, PCombobox, PIcon, PInlineAlert, PSpinner, PStatusBadge } from '@/components/passion'
import UserDialogIdentity from './UserDialogIdentity.vue'

const props = defineProps<{ show: boolean; user: AdminUser | null }>()
const emit = defineEmits(['close'])
const { t } = useI18n()
const appStore = useAppStore()
const statusTones = { active: 'success', inactive: 'neutral', expired: 'danger', quota_exhausted: 'warning' } as const
const apiKeys = ref<ApiKey[]>([])
const allGroups = ref<AdminGroup[]>([])
const queries = ref<Record<number, string>>({})
const loading = ref(false)
const failed = ref(false)
const loadingGroups = ref(false)
const groupsFailed = ref(false)
const updatingKeyIds = ref(new Set<number>())
const byId = computed(() => new Map(allGroups.value.map(group => [group.id, group])))
const groupOptions = computed(() => [
  { value: 0, label: t('admin.users.none') },
  ...allGroups.value.map(group => ({ value: group.id, label: group.name })),
])
let version = 0

function masked(key: string) {
  return key?.length > 32 ? `${key.slice(0, 12)}...${key.slice(-8)}` : `...${key?.length > 8 ? key.slice(-4) : ''}`
}

watch([() => props.show, () => props.user?.id], ([shown, id], _, cleanup) => {
  cleanup(() => { version++ })
  apiKeys.value = []
  allGroups.value = []
  queries.value = {}
  updatingKeyIds.value.clear()
  loading.value = loadingGroups.value = false
  if (shown && id) {
    void load()
    void loadGroups()
  }
}, { immediate: true })

async function load() {
  if (!props.user || !props.show || loading.value) return
  const request = version
  loading.value = true
  failed.value = false
  try {
    const { items } = await adminAPI.users.getUserApiKeys(props.user.id)
    if (request !== version) return
    apiKeys.value = items || []
    queries.value = Object.fromEntries(apiKeys.value.map(entry => [entry.id, '']))
  } catch {
    if (request === version) failed.value = true
  } finally {
    if (request === version) loading.value = false
  }
}

async function loadGroups() {
  if (!props.user || !props.show || loadingGroups.value) return
  const request = version
  loadingGroups.value = true
  groupsFailed.value = false
  try {
    const groups = await adminAPI.groups.getAll()
    if (request !== version) return
    if (Array.isArray(groups)) allGroups.value = groups
    else groupsFailed.value = true
  } catch {
    if (request === version) groupsFailed.value = true
  } finally {
    if (request === version) loadingGroups.value = false
  }
}

async function changeGroup(key: ApiKey, value: number | null) {
  if (value === null || (key.group_id ?? 0) === value || updatingKeyIds.value.has(key.id)) return
  if (loadingGroups.value || groupsFailed.value || (value !== 0 && !byId.value.has(value))) return
  const request = version
  updatingKeyIds.value.add(key.id)
  try {
    const result = await adminAPI.apiKeys.updateApiKeyGroup(key.id, value || null)
    if (request !== version) return
    const index = apiKeys.value.findIndex(entry => entry.id === key.id)
    if (index !== -1) apiKeys.value[index] = result.api_key
    appStore.showSuccess(result.auto_granted_group_access && result.granted_group_name
      ? t('admin.users.groupChangedWithGrant', { group: result.granted_group_name })
      : t('admin.users.groupChangedSuccess'))
  } catch (error) {
    if (request === version) appStore.showError(extractApiErrorMessage(error, t('admin.users.groupChangeFailed')))
  } finally {
    if (request === version) updatingKeyIds.value.delete(key.id)
  }
}
</script>

<style scoped>
.key-row code { font-family: var(--p-font-mono); }
.key-name { display: flex; align-items: flex-start; gap: var(--p-space-8); }
.key-name .p-record-title { min-width: 0; }
.key-name :is(.p-icon, .p-status) { flex-shrink: 0; }
.key-group { display: grid; gap: var(--p-space-6); }
@media (min-width: 640px) {
  .key-row { grid-template-columns: minmax(0, 1fr) minmax(0, 46%); }
}
</style>
