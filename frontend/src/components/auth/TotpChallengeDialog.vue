<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog, PFormField, PInput, PSpinner } from '@/components/passion'

const props = defineProps<{
  title: string
  hint: string
  account?: string
  verifying: boolean
  closeOnBackdrop?: boolean
}>()
const emit = defineEmits<{ verify: [code: string]; cancel: [] }>()
const { t } = useI18n()
const input = ref<InstanceType<typeof PInput>>()
const code = ref('')

function enter(value: string) {
  if (props.verifying) return
  const digits = value.replace(/\D/g, '').slice(0, 6)
  const complete = digits.length === 6 && digits !== code.value
  code.value = digits
  if (complete) emit('verify', digits)
}

function clear() {
  code.value = ''
  nextTick(() => input.value?.focus())
}
defineExpose({ clear })
</script>

<template>
  <PDialog open :title="title" width="narrow" :close-label="t('common.close')" :dismissible="!verifying"
    :close-on-backdrop="closeOnBackdrop" @close="emit('cancel')">
    <div class="challenge" :aria-busy="verifying">
      <p>{{ hint }}</p>
      <strong v-if="account">{{ account }}</strong>
      <PFormField v-slot="field" :label="t('auth.verificationCode')">
        <PInput :id="field.controlId" ref="input" :model-value="code" inputmode="numeric" autocomplete="one-time-code"
          type="text" maxlength="6" autofocus :disabled="verifying" @update:model-value="enter"
          @paste.prevent="enter($event.clipboardData?.getData('text') || '')" />
      </PFormField>
      <div v-if="verifying" role="status"><PSpinner :label="t('common.verifying')" /> {{ t('common.verifying') }}</div>
    </div>
    <template #footer>
      <PButton :disabled="verifying" @click="emit('cancel')">{{ t('common.cancel') }}</PButton>
    </template>
  </PDialog>
</template>

<style scoped>
.challenge { display: grid; gap: var(--p-space-12); overflow-wrap: anywhere; }
.challenge p, [role=status] { color: var(--p-color-text-secondary); }
.challenge :deep(.p-input) { min-height: var(--p-size-touch-target); }
.challenge :deep(input) { text-align: center; font: var(--p-type-section); font-variant-numeric: tabular-nums; }
[role=status] { display: flex; gap: var(--p-space-8); align-items: center; }
</style>
