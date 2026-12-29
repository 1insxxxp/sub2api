<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SupportStatus } from '@/api/support'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton } from '@/components/passion'
import SupportPanel from './SupportPanel.vue'

const props = defineProps<{ show: boolean, status: SupportStatus }>()
const emit = defineEmits<{ close: [], status: [value: SupportStatus] }>()
const { t } = useI18n()
const content = ref<HTMLElement>()

function trapFocus(event: KeyboardEvent) {
  if (!props.show || event.key !== 'Tab') return
  const controls = Array.from(content.value?.querySelectorAll<HTMLElement>(
    'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), summary, [tabindex]:not([tabindex="-1"])',
  ) ?? [])
  const first = controls[0]
  const last = controls.at(-1)
  const active = document.activeElement as HTMLElement
  if (!controls.includes(active) || (event.shiftKey ? active === first : active === last)) {
    event.preventDefault()
    const target = event.shiftKey ? last : first
    target?.focus({ preventScroll: true })
  }
}

watch([() => props.show, () => props.status.application?.status], async ([show]) => {
  if (!show) return
  await nextTick()
  if (props.show && !content.value?.contains(document.activeElement)) content.value?.focus({ preventScroll: true })
}, { immediate: true, flush: 'post' })
onMounted(() => document.addEventListener('keydown', trapFocus, true))
onBeforeUnmount(() => document.removeEventListener('keydown', trapFocus, true))
</script>

<template>
  <BaseDialog
    :show="show"
    :title="t('onsiteSupport.trial')"
    width="narrow"
    appearance="neutral"
    :show-close-button="false"
    :z-index="110"
    @close="emit('close')"
  >
    <div ref="content" data-test="trial-welcome" class="trial-welcome" tabindex="-1">
      <SupportPanel :active="show" trial-only @status="emit('status', $event)" />
      <footer class="trial-welcome-footer">
        <p v-if="status.enabled && !status.application" class="trial-welcome-hint">{{ t('onsiteSupport.welcome.hint') }}</p>
        <PButton data-test="trial-later" class="trial-welcome-dismiss" @click="emit('close')">
          {{ t(status.application?.status === 'granted' ? 'onsiteSupport.welcome.start' : status.application || !status.enabled ? 'onsiteSupport.welcome.done' : 'onsiteSupport.welcome.later') }}
        </PButton>
      </footer>
    </div>
  </BaseDialog>
</template>

<style scoped>
.trial-welcome { color: var(--p-color-text); font: var(--p-type-body); outline: none; }
.trial-welcome :deep(.support-panel) { background: transparent; }
.trial-welcome :deep(.support-scroll) { overflow: visible; }
.trial-welcome :deep(.trial-section) { padding: 0; }
.trial-welcome :deep(.trial-heading .trial-refresh) { margin: 0 0 0 auto; }
.trial-welcome-footer { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--p-space-8); margin-top: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.trial-welcome-hint { flex: 1 1 10rem; margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.trial-welcome-dismiss { min-width: 6.5rem; min-height: var(--p-size-touch-target); }
@media (prefers-reduced-motion: reduce) {
  .trial-welcome-dismiss { transition: none; }
}
</style>
