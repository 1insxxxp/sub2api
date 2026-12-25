<template>
  <div class="account-table-actions">
    <slot name="before"></slot>
    <slot name="beforeCreate"></slot>
    <PButton @click="$emit('create')" variant="primary" class="account-create-action" :aria-label="t('admin.accounts.createAccount')" :title="t('admin.accounts.createAccount')">
      <template #leading><PIcon name="plus" /></template>
      <span class="sm:hidden">{{ t('common.create') }}</span>
      <span class="hidden sm:inline">{{ t('admin.accounts.createAccount') }}</span>
    </PButton>
    <slot name="afterCreate"></slot>
    <PIconButton @click="$emit('refresh')" :disabled="loading" :loading="loading" variant="secondary" class="account-refresh-action" icon="refresh" :label="t('common.refresh')" />
    <slot name="after"></slot>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PButton, PIcon, PIconButton } from '@/components/passion'

defineProps<{ loading?: boolean }>()
defineEmits(['refresh', 'create'])

const { t } = useI18n()
</script>

<style scoped>
.account-table-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--p-space-8);
  min-width: 0;
}

.account-refresh-action,
.account-create-action {
  min-height: var(--p-size-control-default);
  border-radius: var(--p-radius-control);
}

.account-refresh-action {
  width: var(--p-size-control-default);
  padding: 0;
}

.account-create-action {
  flex: 0 0 auto;
  gap: 0.375rem;
  white-space: nowrap;
}

@media (prefers-reduced-motion: reduce) {
  .account-table-actions :deep(.animate-spin) { animation: none; }
}
</style>
