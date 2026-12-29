<template>
  <div class="account-table-filters">
    <AccountFilterSelect :model-value="filters.platform" :label="t('admin.accounts.allPlatforms')" :options="pOpts" @update:model-value="updatePlatform">
      <template #option="{ option }">
        <span class="account-filter-platform-option">
          <span v-if="option.value === ''" class="account-filter-platform-icon account-filter-platform-icon-generic md:hidden" aria-hidden="true">
            <PIcon name="filter" size="small" />
          </span>
          <span v-else class="account-filter-platform-icon md:hidden" :class="platformBadgeLightClass(String(option.value))" aria-hidden="true">
            <PlatformIcon :platform="String(option.value) as GroupPlatform" size="md" />
          </span>
          <span>{{ option.label }}</span>
        </span>
      </template>
    </AccountFilterSelect>
    <AccountFilterSelect :model-value="filters.type" :label="t('admin.accounts.allTypes')" :options="tOpts" @update:model-value="updateType" />
    <AccountFilterSelect :model-value="filters.status" :label="t('admin.accounts.allStatus')" :options="sOpts" @update:model-value="updateStatus" />
    <AccountFilterSelect :model-value="filters.privacy_mode" :label="t('admin.accounts.allPrivacyModes')" :options="privacyOpts" @update:model-value="updatePrivacyMode" />
    <AccountFilterSelect :model-value="filters.group" :label="t('admin.accounts.allGroups')" :options="gOpts" @update:model-value="updateGroup" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import AccountFilterSelect from '@/components/admin/account/AccountFilterSelect.vue'
import { PIcon } from '@/components/passion'
import type { AdminGroup, GroupPlatform } from '@/types'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import { platformBadgeLightClass } from '@/utils/platformColors'
const props = defineProps<{ filters: Record<string, any>; groups?: AdminGroup[] }>()
const emit = defineEmits(['update:filters', 'change'])
const { t } = useI18n()
const updateFilter = (key: string, value: string | number | null) => {
  emit('update:filters', { ...props.filters, [key]: value })
  emit('change')
}
const updatePlatform = (value: string | number | null) => updateFilter('platform', value)
const updateType = (value: string | number | null) => updateFilter('type', value)
const updateStatus = (value: string | number | null) => updateFilter('status', value)
const updatePrivacyMode = (value: string | number | null) => updateFilter('privacy_mode', value)
const updateGroup = (value: string | number | null) => updateFilter('group', value)
const pOpts = computed(() => [{ value: '', label: t('admin.accounts.allPlatforms') }, ...CONCRETE_PLATFORM_OPTIONS])
const tOpts = computed(() => [{ value: '', label: t('admin.accounts.allTypes') }, { value: 'oauth', label: t('admin.accounts.oauthType') }, { value: 'setup-token', label: t('admin.accounts.setupToken') }, { value: 'apikey', label: t('admin.accounts.apiKey') }, { value: 'bedrock', label: 'AWS Bedrock' }])
const sOpts = computed(() => [{ value: '', label: t('admin.accounts.allStatus') }, { value: 'active', label: t('admin.accounts.status.active') }, { value: 'inactive', label: t('admin.accounts.status.inactive') }, { value: 'error', label: t('admin.accounts.status.error') }, { value: 'rate_limited', label: t('admin.accounts.status.rateLimited') }, { value: 'temp_unschedulable', label: t('admin.accounts.status.tempUnschedulable') }, { value: 'unschedulable', label: t('admin.accounts.status.unschedulable') }])
const privacyOpts = computed(() => [
  { value: '', label: t('admin.accounts.allPrivacyModes') },
  { value: '__unset__', label: t('admin.accounts.privacyUnset') },
  { value: 'training_off', label: 'Privacy' },
  { value: 'training_set_cf_blocked', label: 'CF' },
  { value: 'training_set_failed', label: 'Fail' }
])
const gOpts = computed(() => [
  { value: '', label: t('admin.accounts.allGroups') },
  { value: 'ungrouped', label: t('admin.accounts.ungroupedGroup') },
  ...(props.groups || []).map(g => ({ value: String(g.id), label: g.name }))
])
</script>

<style scoped>
.account-table-filters {
  display: grid;
  grid-column: 1 / -1;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.5rem;
  width: 100%;
  min-width: 0;
}

.account-table-filters > * { min-width: 0; }
.account-table-filters > :last-child { grid-column: 1 / -1; }
.account-filter-platform-option { display: inline-flex; align-items: center; gap: var(--p-space-8); min-width: 0; }
.account-filter-platform-option > span:last-child { min-width: 0; overflow-wrap: anywhere; }
.account-filter-platform-icon { display: inline-grid; width: 1.5rem; height: 1.5rem; flex: none; place-items: center; border-radius: var(--p-radius-control); }
.account-filter-platform-icon-generic { color: var(--p-color-text-secondary); background: var(--p-color-surface-muted); }

@media (min-width: 640px) {
  .account-table-filters { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .account-table-filters > :last-child { grid-column: auto; }
}

@media (min-width: 1024px) {
  .account-table-filters { grid-template-columns: repeat(5, minmax(0, 10rem)); }
}
</style>
