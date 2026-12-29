<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import InvoicePanel from '@/components/payment/InvoicePanel.vue'
import { PPageHeader } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const appearance = usePassionAppearance()
</script>

<template>
  <AppLayout>
    <section v-bind="appearance" class="passion-ui invoice-review-page">
      <PPageHeader :title="t('nav.invoiceReview')" :description="t('billing.adminDescription')" />
      <InvoicePanel mode="review" />
    </section>
  </AppLayout>
</template>

<style scoped>
.invoice-review-page {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-20);
  min-width: 0;
  color: var(--p-color-text);
  font: var(--p-type-body);
}
</style>
