import { h, onBeforeUnmount, onDeactivated, shallowRef, watch, type WatchSource } from 'vue'
import { useI18n } from 'vue-i18n'
import { PConfirmDialog } from '@/components/passion'
import { usePassionAppearance } from './usePassionAppearance'

interface Decision {
  action: string
  message: string
  subject?: string
  tone?: 'neutral' | 'danger'
}

// Each owner has one decision. Closing it must not authorize a different target.
export function useActionConfirmation(scope?: WatchSource<unknown>) {
  const { t } = useI18n()
  const appearance = usePassionAppearance()
  const pending = shallowRef<(Decision & { resolve: (result: boolean) => void }) | null>(null)

  function finish(result: boolean) {
    const decision = pending.value
    pending.value = null
    decision?.resolve(result)
  }
  const cancel = () => finish(false)
  if (scope) watch(scope, cancel, { flush: 'sync' })
  onBeforeUnmount(cancel)
  onDeactivated(cancel)

  function ask(options: Decision): Promise<boolean> {
    if (pending.value) return Promise.resolve(false)
    return new Promise(resolve => { pending.value = { ...options, resolve } })
  }

  function ActionConfirmation() {
    const decision = pending.value
    if (!decision) return null
    return h(PConfirmDialog, {
      class: 'passion-ui',
      ...appearance.value,
      open: true,
      title: decision.subject ? `${decision.action} · ${decision.subject}` : decision.action,
      message: decision.message,
      confirmLabel: decision.action,
      cancelLabel: t('common.cancel'),
      closeLabel: t('common.close'),
      tone: decision.tone ?? 'danger',
      onConfirm: () => finish(true),
      onClose: cancel
    })
  }

  return { ask, ActionConfirmation }
}
