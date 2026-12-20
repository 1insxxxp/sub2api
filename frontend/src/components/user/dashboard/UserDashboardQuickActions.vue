<template>
  <section class="dashboard-quick-actions">
    <h2>{{ t('dashboard.quickActions') }}</h2>
    <RouterLink v-for="action in actions" :key="action.to" :to="action.to" class="workspace-quick-action">
      <PIcon :name="action.icon" />
      <span>{{ t(`dashboard.${action.label}`) }}</span>
      <PIcon name="chevronRight" size="small" />
    </RouterLink>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon } from '@/components/passion'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const actions = computed(() => ([
  { to: '/keys', icon: 'key', label: 'createApiKey' },
  { to: '/usage', icon: 'chart', label: 'viewUsage' },
  { to: '/batch-image', icon: 'sparkles', label: 'batchImageAgent' },
  { to: '/redeem', icon: 'gift', label: 'redeemCode' },
] as const).filter(action => action.to !== '/batch-image' || canUseBatchImage.value))
onMounted(() => { void refreshBatchImageAccess() })
</script>

<style scoped>
h2 { margin-block-end: var(--p-space-12); }
.workspace-quick-action { display: grid; align-items: center; grid-template-columns: auto 1fr auto; gap: var(--p-space-12); min-height: var(--p-size-table-row-default); border-bottom: 1px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); }
.workspace-quick-action span { color: var(--p-color-text); }
.workspace-quick-action:hover { background: var(--p-color-hover); color: var(--p-color-brand); }
</style>
