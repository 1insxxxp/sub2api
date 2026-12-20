import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { extractI18nErrorMessage } from '@/utils/apiError'

export function useAffiliateList<T>(
  request: () => Promise<{ items: T[]; total: number }>,
  pagination: { page: number; total: number },
) {
  const { t } = useI18n()
  const items = shallowRef<T[]>([])
  const loading = ref(false)
  const errorMessage = ref('')
  let latest = 0
  let timer: ReturnType<typeof setTimeout> | undefined

  function cancelPendingSearch() {
    clearTimeout(timer)
    timer = undefined
  }

  async function load() {
    cancelPendingSearch()
    const id = ++latest
    loading.value = true
    errorMessage.value = ''
    try {
      const result = await request()
      if (id !== latest) return
      items.value = result.items || []
      pagination.total = result.total || 0
    } catch (error) {
      if (id === latest) {
        errorMessage.value = extractI18nErrorMessage(error, t, 'admin.affiliates.errors', t('common.unknownError'))
      }
    } finally {
      if (id === latest) loading.value = false
    }
  }

  function reloadFromFirstPage() {
    pagination.page = 1
    void load()
  }

  function search({ reason }: { reason: 'input' | 'enter' | 'clear' }) {
    cancelPendingSearch()
    if (reason !== 'input') return reloadFromFirstPage()
    ++latest
    pagination.page = 1
    timer = setTimeout(reloadFromFirstPage, 300)
  }

  onBeforeUnmount(() => {
    ++latest
    cancelPendingSearch()
  })
  return { items, loading, errorMessage, load, reloadFromFirstPage, search }
}
