<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PIconButton, PInlineAlert, PNumberInput, PSettingsSection, PSwitch } from '@/components/passion'
import { commonErrorCodes } from '@/composables/useModelWhitelist'
import './accountAdvancedFields.css'

const props = defineProps<{ selectedCodes: number[] }>()
const enabled = defineModel<boolean>('enabled', { required: true })
const customCode = defineModel<number | null>('customCode', { required: true })
defineEmits<{ toggle: [code: number]; add: []; remove: [code: number] }>()
const { t } = useI18n()
const orderedCodes = computed(() => [...props.selectedCodes].sort((a, b) => a - b))
</script>

<template>
  <PSettingsSection class="account-settings-section" :title="t('admin.accounts.customErrorCodes')" :description="t('admin.accounts.customErrorCodesHint')" data-testid="custom-error-codes-section">
    <template #aside><PSwitch v-model="enabled" :label="t('admin.accounts.customErrorCodes')" hide-label data-testid="custom-error-codes-toggle" /></template>
    <template v-if="enabled">
      <PInlineAlert tone="warning">{{ t('admin.accounts.customErrorCodesWarning') }}</PInlineAlert>
      <div class="account-error-presets">
        <PButton v-for="code in commonErrorCodes" :key="code.value" variant="secondary" size="compact" :aria-pressed="selectedCodes.includes(code.value)"
          :data-testid="`error-code-preset-${code.value}`" @click="$emit('toggle', code.value)">{{ code.value }} {{ code.label }}</PButton>
      </div>
      <div class="account-error-add">
        <PNumberInput v-model="customCode" :label="t('admin.accounts.enterErrorCode')" :min="100" :max="599" :precision="0"
          :placeholder="t('admin.accounts.enterErrorCode')" data-testid="custom-error-code-input" @keydown.enter.prevent="$emit('add')" />
        <PIconButton icon="plus" :label="t('common.add')" @click="$emit('add')" />
      </div>
      <div class="account-error-selection">
        <span v-for="code in orderedCodes" :key="code" class="account-error-code" data-testid="selected-error-code">
          {{ code }}<PIconButton icon="x" :label="`${t('common.remove')} ${code}`" :data-testid="`remove-error-code-${code}`" @click="$emit('remove', code)" />
        </span>
        <p v-if="!orderedCodes.length" class="p-help">{{ t('admin.accounts.noneSelectedUsesDefault') }}</p>
      </div>
    </template>
  </PSettingsSection>
</template>

<style scoped>
.account-error-presets, .account-error-selection { display: flex; flex-wrap: wrap; gap: var(--p-space-8); min-width: 0; }
.account-error-presets .p-button { max-width: 100%; white-space: normal; overflow-wrap: anywhere; }
.account-error-presets .p-button[aria-pressed='true'] { border-color: var(--p-color-text); background: var(--p-color-active); color: var(--p-color-text); }
.account-error-add { display: flex; align-items: flex-end; gap: var(--p-space-8); min-width: 0; }
.account-error-add > .p-number { flex: 1; min-width: 0; }
.account-error-code { display: inline-flex; align-items: center; gap: var(--p-space-4); padding-inline-start: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
</style>
