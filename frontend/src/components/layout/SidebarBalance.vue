<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { PStat } from '@/components/passion'
import { useAuthStore } from '@/stores'

defineProps<{ amount?: number }>()
const { t } = useI18n()
const auth = useAuthStore()
const animation = auth.balanceDisplay === 'initial' ? true : 'updates'
const money = (amount: number) => `$${amount.toFixed(2)}`

onMounted(() => { auth.balanceDisplay = 'visible' })
onBeforeUnmount(() => { if (auth.user) auth.balanceDisplay = 'hidden' })
</script>

<template>
  <PStat class="sidebar-balance" data-test="sidebar-balance" :label="t('common.balance')"
    :value="amount" :format-value="money" :animated="animation" />
</template>

<style scoped>
.sidebar-balance {
  display: flex;
  flex: none;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--p-space-8);
  margin-inline: var(--p-space-12);
  padding: var(--p-space-4) var(--p-space-8) var(--p-space-12);
  border-bottom: 1px solid var(--p-color-border-subtle);
}
.sidebar-balance :deep(dt) { flex: none; }
.sidebar-balance :deep(dd:first-of-type) {
  min-width: 0;
  margin: 0;
  color: var(--p-color-text);
  font: var(--p-type-section);
  font-variant-numeric: tabular-nums;
  text-align: end;
  overflow-wrap: anywhere;
}
</style>
