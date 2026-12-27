<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace balance-transfer-page">
      <PPageHeader :title="t('adminWorkbench.balanceTransfer.title')" :description="t('adminWorkbench.balanceTransfer.subtitle')" />
      <BalanceTransferPanel scope="user" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import AppLayout from '@/components/layout/AppLayout.vue'
import BalanceTransferPanel from '@/components/redeem/BalanceTransferPanel.vue'
import { PPageHeader } from '@/components/passion'

const { t } = useI18n()
const appearance = usePassionAppearance()
</script>

<style scoped>
.balance-transfer-page { display: grid; gap: var(--p-space-16); min-width: 0; }
@media (max-width: 639px) {
  /* Keep the fixed support rail outside the transfer form on narrow screens. */
  .balance-transfer-page { padding-inline-end: 32px; }
}
@media (min-width: 640px) and (max-width: 1023px) {
  .balance-transfer-page { padding-inline-end: 52px; }
}
</style>
