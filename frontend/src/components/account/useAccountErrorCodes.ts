import { ref, type WatchSource } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useActionConfirmation } from '@/composables/useActionConfirmation'

export function useAccountErrorCodes(scope: WatchSource<unknown>) {
  const { t } = useI18n()
  const appStore = useAppStore()
  const { ask, ActionConfirmation } = useActionConfirmation(scope)
  const selectedErrorCodes = ref<number[]>([])
  const customErrorCodeInput = ref<number | null>(null)

  function removeErrorCode(code: number) {
    const index = selectedErrorCodes.value.indexOf(code)
    if (index !== -1) selectedErrorCodes.value.splice(index, 1)
  }

  async function add(code: number, fromInput: boolean) {
    if (code === 429 || code === 529) {
      const approved = await ask({
        action: t('common.add'), subject: `${t('admin.accounts.customErrorCodes')} ${code}`,
        message: t(code === 429 ? 'admin.accounts.customErrorCodes429Warning' : 'admin.accounts.customErrorCodes529Warning')
      })
      if (!approved || selectedErrorCodes.value.includes(code)) return
    }
    selectedErrorCodes.value.push(code)
    if (fromInput && customErrorCodeInput.value === code) customErrorCodeInput.value = null
  }

  function toggleErrorCode(code: number) {
    if (selectedErrorCodes.value.includes(code)) removeErrorCode(code)
    else return add(code, false)
  }

  function addCustomErrorCode() {
    const code = customErrorCodeInput.value
    if (code === null || code < 100 || code > 599) {
      appStore.showError(t('admin.accounts.invalidErrorCode'))
    } else if (selectedErrorCodes.value.includes(code)) {
      appStore.showInfo(t('admin.accounts.errorCodeExists'))
    } else {
      return add(code, true)
    }
  }

  return { ActionConfirmation, selectedErrorCodes, customErrorCodeInput, toggleErrorCode, addCustomErrorCode, removeErrorCode }
}
