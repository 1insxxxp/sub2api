<script setup lang="ts">
import { ref } from 'vue'
import PButton from '../controls/PButton.vue'
import PDialog from './PDialog.vue'

const props = withDefaults(defineProps<{
  open: boolean
  title: string
  message: string
  confirmLabel: string
  cancelLabel: string
  closeLabel: string
  tone?: 'neutral' | 'danger'
  loading?: boolean
  dismissible?: boolean
}>(), { tone: 'neutral', loading: false, dismissible: true })

const emit = defineEmits<{
  'update:open': [value: boolean]
  close: [reason: 'escape' | 'outside' | 'trigger']
  confirm: []
  cancel: []
}>()

const dialog = ref<InstanceType<typeof PDialog> | null>(null)
function focusCancel(): HTMLElement | null {
  return (dialog.value?.$el as HTMLElement | undefined)?.querySelector('[data-confirm-cancel]') ?? null
}
function cancel() {
  if (props.loading) return
  emit('cancel')
  emit('update:open', false)
  emit('close', 'trigger')
}
</script>

<template>
  <PDialog
    ref="dialog"
    :open="open"
    :title="title"
    :close-label="closeLabel"
    width="narrow"
    :dismissible="dismissible"
    :initial-focus="tone === 'danger' ? focusCancel : undefined"
    @update:open="emit('update:open', $event)"
    @close="emit('close', $event)"
  >
    <div class="p-confirm-copy">
      <p>{{ message }}</p>
      <div v-if="$slots.details" class="p-confirm-details"><slot name="details" /></div>
    </div>
    <template #footer>
      <div class="p-confirm-actions">
        <PButton data-confirm-cancel :disabled="loading" @click="cancel">{{ cancelLabel }}</PButton>
        <PButton :variant="tone === 'danger' ? 'danger' : 'primary'" :loading="loading" @click="emit('confirm')">
          {{ confirmLabel }}
        </PButton>
      </div>
    </template>
  </PDialog>
</template>

<style scoped>
.p-confirm-copy { display: grid; gap: var(--p-space-12); font: var(--p-type-body); color: var(--p-color-text); }
.p-confirm-copy p { margin: 0; }
.p-confirm-details { min-width: 0; }
.p-confirm-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: var(--p-space-8); }
@media (max-width: 420px) {
  .p-confirm-actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); width: 100%; }
}
</style>
