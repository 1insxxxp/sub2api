<script setup lang="ts">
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
  closeOnBackdrop?: boolean
}>(), { tone: 'neutral', loading: false, dismissible: true, closeOnBackdrop: false })

const emit = defineEmits<{
  'update:open': [value: boolean]
  close: [reason: 'escape' | 'outside' | 'trigger']
  confirm: []
  cancel: []
}>()

function cancel() {
  if (props.loading) return
  emit('cancel')
  emit('update:open', false)
  emit('close', 'trigger')
}
</script>

<template>
  <PDialog
    class="p-confirm-dialog"
    :open="open"
    :title="title"
    :description="message"
    :close-label="closeLabel"
    width="narrow"
    :dismissible="dismissible"
    :close-on-backdrop="closeOnBackdrop"
    @keydown.esc.stop
    @update:open="emit('update:open', $event)"
    @close="emit('close', $event)"
  >
    <div v-if="$slots.details" class="p-confirm-copy"><slot name="details" /></div>
    <template #footer>
      <div class="p-confirm-actions">
        <PButton data-confirm-cancel :autofocus="tone === 'danger'" :disabled="loading" @click="cancel">{{ cancelLabel }}</PButton>
        <PButton data-confirm-action :variant="tone === 'danger' ? 'danger' : 'primary'" :loading="loading" @click="emit('confirm')">
          {{ confirmLabel }}
        </PButton>
      </div>
    </template>
  </PDialog>
</template>

<style scoped>
.p-confirm-dialog {
  --p-layout-dialog-narrow: 480px;
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  overflow: hidden;
  box-shadow: 0 0 0 1px var(--p-color-border-subtle), var(--p-color-shadow-dialog);
}
.p-confirm-dialog:where([data-theme="dark"], [data-theme="dark"] *) { background: var(--p-color-canvas); }
/* The outer dialog already owns the surface, edge and shadow, including inside legacy shells. */
.p-dialog.p-confirm-dialog[open][data-width] :deep(.p-dialog-inner) {
  overflow: auto;
  overscroll-behavior: contain;
  background: transparent;
  border: 0;
  border-radius: inherit;
  box-shadow: none;
}
.p-confirm-dialog :deep(.p-dialog-inner > header) { align-items: flex-start; padding: var(--p-space-20); }
.p-confirm-dialog :deep(.p-dialog-heading) { gap: var(--p-space-12); }
.p-confirm-dialog :deep(.p-dialog-heading h2) { font: 600 1.25rem/1.3 var(--p-font-sans); text-wrap: balance; }
.p-confirm-dialog :deep(.p-dialog-description) { font: 400 0.875rem/1.25rem var(--p-font-sans); white-space: pre-line; }
.p-confirm-dialog :deep(.p-dialog-inner > header > :last-child:not(.p-dialog-heading)) { margin: -6px -6px 0 0; }
.p-confirm-dialog :deep(.p-dialog-body) { flex: none; overflow: visible; padding: 0; }
.p-confirm-dialog :deep(.p-dialog-inner > footer) {
  position: sticky;
  bottom: 0;
  padding: var(--p-space-12);
  background: var(--p-color-canvas);
}
.p-confirm-dialog:where([data-theme="dark"], [data-theme="dark"] *) :deep(.p-dialog-inner > footer) { background: var(--p-color-surface); }
.p-confirm-copy { display: grid; gap: var(--p-space-12); padding: 0 var(--p-space-20) var(--p-space-20); font: var(--p-type-body); color: var(--p-color-text); }
.p-confirm-actions { display: flex; width: 100%; justify-content: space-between; flex-wrap: wrap; gap: var(--p-space-8); }
.p-confirm-actions .p-button { --p-height: var(--p-size-control-compact); max-width: 100%; font: 500 0.875rem/1.25rem var(--p-font-sans); }
.p-confirm-actions .p-button:last-child { margin-inline-start: auto; }
@media (max-width: 639px) {
  .p-confirm-dialog {
    --p-limit: calc(100dvh - env(safe-area-inset-top) - var(--p-space-12));
    --p-layout-dialog-narrow: 100%;
    max-width: 100%;
    margin: auto 0 0;
    border-radius: var(--p-radius-surface) var(--p-radius-surface) 0 0;
  }
  .p-confirm-dialog :deep(.p-dialog-inner > footer) { padding-bottom: calc(var(--p-space-12) + env(safe-area-inset-bottom)); }
}
</style>
