<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PSpinner } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

defineProps<{ standalone?: boolean; loading?: boolean }>()
const theme = usePassionAppearance()
const { t } = useI18n()
</script>

<template>
  <component :is="standalone ? 'main' : 'section'" class="checkout" :class="{ 'passion-ui standalone': standalone }"
    v-bind="standalone ? theme : {}" :aria-busy="loading">
    <div class="checkout-content">
      <div v-if="loading" class="checkout-wait" role="status">
        <PSpinner :size="24" :label="t('common.loading')" />{{ t('common.loading') }}
      </div>
      <slot v-else />
    </div>
  </component>
</template>

<style scoped>
.checkout { display: grid; grid-template-columns: minmax(0, 1fr); justify-items: center; padding-block: var(--p-space-32) calc(var(--p-space-64) + env(safe-area-inset-bottom)); }
.standalone { min-height: 100svh; align-content: center; padding-inline: var(--p-gutter); padding-top: calc(var(--p-space-32) + env(safe-area-inset-top)); }
.checkout-content { width: min(100%, 440px); display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); overflow-wrap: anywhere; font: var(--p-type-body); font-variant-numeric: tabular-nums; color: var(--p-color-text); }
.checkout-wait, :slotted(.checkout-wait) { display: flex; align-items: center; justify-content: center; gap: var(--p-space-8); color: var(--p-color-text-secondary); min-height: var(--p-space-48); }
:slotted(.checkout-status) { display: grid; justify-items: center; text-align: center; gap: var(--p-space-8); }
:slotted(.checkout-status h1) { font: var(--p-type-page); text-wrap: balance; }
:slotted(.checkout-status p) { color: var(--p-color-text-secondary); }
:slotted(.checkout-status strong) { font: var(--p-type-metric); font-variant-numeric: tabular-nums; }
:slotted(.checkout-actions) { display: flex; flex-wrap: wrap; gap: var(--p-space-12); }
:slotted(.checkout-actions > *) { flex: 1 1 148px; min-height: var(--p-size-touch-target); }
:slotted(.checkout-code) { display: block; max-width: 100%; aspect-ratio: 1; height: auto; margin-inline: auto; border-radius: var(--p-radius-surface); }
@media (max-width: 639px) {
  .checkout { padding-top: calc(var(--p-space-16) + env(safe-area-inset-top)); }
  .checkout-content { gap: var(--p-space-16); }
}
</style>
