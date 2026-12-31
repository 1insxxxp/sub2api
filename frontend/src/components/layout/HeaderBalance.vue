<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { PStat } from '@/components/passion'
import Icon from '@/components/icons/Icon.vue'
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
  <div
    class="header-balance"
    data-test="header-balance"
    role="group"
    :aria-label="t('common.balance')"
    :title="t('common.balance')"
  >
    <Icon name="creditCard" size="sm" aria-hidden="true" />
    <PStat
      :label="t('common.balance')"
      :value="amount"
      :format-value="money"
      :animated="animation"
    />
  </div>
</template>

<style scoped>
.header-balance {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: var(--p-space-6);
  padding-inline: var(--p-space-4);
  color: var(--p-color-text-secondary);
}

.header-balance :deep(dt) {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}

.header-balance :deep(dd:first-of-type) {
  margin: 0;
  color: var(--p-color-text);
  font: 600 0.875rem/20px var(--p-font-sans);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

@media (max-width: 767px) {
  .header-balance { gap: var(--p-space-4); }
  .header-balance :deep(dd:first-of-type) { font-size: 0.8125rem; }
}

@media (max-width: 359px) {
  .header-balance > svg { display: none; }
}
</style>
