<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PSegmentedControl } from '@/components/passion'

defineProps<{ disabled?: boolean }>()
const mode = defineModel<'whitelist' | 'mapping'>({ required: true })
const { t } = useI18n()
const options = computed(() => [
  { value: 'whitelist' as const, label: t('admin.accounts.modelWhitelist') },
  { value: 'mapping' as const, label: t('admin.accounts.modelMapping') },
])
</script>

<template>
  <PSegmentedControl v-model="mode" class="account-model-mode" :label="t('admin.accounts.modelRestriction')"
    :options="options" :disabled="disabled" />
</template>

<style scoped>
.account-model-mode { display: flex; width: 100%; min-width: 0; margin-block-end: var(--p-space-16); }
.account-model-mode :deep(label) { min-width: 0; flex-basis: 0; }
.account-model-mode :deep(span) { min-width: 0; padding-block: var(--p-space-8); text-align: center; overflow-wrap: anywhere; }
.account-model-mode :deep(input:checked + span) { color: var(--p-color-text); font: var(--p-type-label); }
.account-model-mode :deep(input:focus-visible + span) { outline-color: var(--p-color-input-focus); }
</style>
