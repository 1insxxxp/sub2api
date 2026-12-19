<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SupportStatus } from '@/api/support'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SupportPanel from './SupportPanel.vue'
import SupportYolk from './SupportYolk.vue'

const props = defineProps<{ show: boolean, status: SupportStatus }>()
const emit = defineEmits<{ close: [reason?: 'disable-roaming'], status: [value: SupportStatus] }>()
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
    :title="t('onsiteSupport.welcome.title')"
    width="narrow"
    appearance="neutral"
    :show-close-button="false"
    :z-index="110"
    @close="emit('close')"
  >
    <div ref="content" data-test="trial-welcome" class="trial-welcome user-workspace" tabindex="-1">
      <div class="trial-welcome-intro">
        <span class="trial-welcome-mascot" aria-hidden="true">
          <SupportYolk motion="free" side="right" :pressed="false" />
        </span>
        <div>
          <p class="trial-welcome-greeting">{{ t('onsiteSupport.welcome.greeting') }}</p>
          <p class="trial-welcome-hint">{{ t('onsiteSupport.welcome.hint') }}</p>
        </div>
      </div>
      <SupportPanel :active="show" trial-only @status="emit('status', $event)" />
      <footer class="trial-welcome-footer">
        <button data-test="trial-disable-roaming" type="button" class="trial-welcome-dismiss" @click="emit('close', 'disable-roaming')">
          {{ t('onsiteSupport.welcome.disableRoaming') }}
        </button>
        <button data-test="trial-later" type="button" class="trial-welcome-dismiss" @click="emit('close')">
          {{ t(status.application?.status === 'granted' ? 'onsiteSupport.welcome.start' : status.application || !status.enabled ? 'onsiteSupport.welcome.done' : 'onsiteSupport.welcome.later') }}
        </button>
      </footer>
    </div>
  </BaseDialog>
</template>

<style scoped>
.trial-welcome { color: var(--workspace-ink); outline: none; }
.trial-welcome-intro { display: flex; align-items: center; gap: 1rem; padding: 0.25rem 0.25rem 1.25rem; }
.trial-welcome-mascot { display: grid; flex: 0 0 4rem; width: 4rem; height: 4rem; place-items: center; }
.trial-welcome-mascot :deep(.mascot) { transform: scale(1.35); }
.trial-welcome-greeting { margin: 0 0 0.375rem; font-size: 0.9375rem; font-weight: 600; line-height: 1.5; }
.trial-welcome-hint { margin: 0; color: var(--workspace-muted); font-size: 0.8125rem; line-height: 1.7; overflow-wrap: anywhere; }
.trial-welcome :deep(.support-panel) { background: transparent; }
.trial-welcome :deep(.trial-section) { padding: 1rem 0; border-top: 1px solid var(--workspace-rule); }
.trial-welcome-footer { display: flex; justify-content: space-between; gap: 0.5rem; border-top: 1px solid var(--workspace-rule); padding-top: 0.75rem; }
.trial-welcome-dismiss { min-width: 6.5rem; min-height: 2.75rem; padding: 0.5rem 1rem; border: 1px solid var(--workspace-rule); border-radius: 6px; background: var(--workspace-control); color: var(--workspace-ink); font-size: 0.8125rem; transition: background 120ms; }
.trial-welcome-dismiss:hover { background: var(--workspace-hover); }
.trial-welcome-dismiss:focus-visible { outline: 2px solid #b98017; outline-offset: 2px; }
@media (max-width: 399px) {
  .trial-welcome-intro { gap: 0.625rem; }
  .trial-welcome-mascot { flex-basis: 3rem; width: 3rem; }
}
@media (prefers-reduced-motion: reduce) {
  .trial-welcome-dismiss { transition: none; }
}
</style>
