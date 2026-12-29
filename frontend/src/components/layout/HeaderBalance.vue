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
  <PStat
    class="app-header-balance-pill header-balance"
    data-test="header-balance"
    :aria-label="t('common.balance')"
    role="group"
    :label="t('common.balance')"
    :value="amount"
    :format-value="money"
    :animated="animation"
  />
</template>

<style scoped>
.header-balance {
  display: flex;
  flex: 0 1 auto;
  min-width: 0;
  align-items: center;
}

.header-balance :deep(dt) {
  flex: none;
}

.header-balance :deep(dd:first-of-type) {
  min-width: 0;
  margin: 0;
  color: var(--p-color-text);
  font: var(--p-type-section);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

@media (max-width: 639px) {
  .header-balance {
    gap: 0;
    padding-inline: 0.625rem;
  }

  .header-balance :deep(dt) {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  .header-balance :deep(dd:first-of-type) {
    font-size: 0.8125rem;
  }
}
</style>
