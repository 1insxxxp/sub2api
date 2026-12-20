import { computed, ref } from 'vue'
import type { ToastMessage } from '../types'

// Only visible messages mount PToast and start their own timers.
export function useToastQueue() {
  const items = ref<ToastMessage[]>([])
  const visible = computed(() => items.value.slice(0, 3))
  function add(message: ToastMessage) {
    const index = items.value.findIndex(item => item.id === message.id)
    if (index === -1) items.value.push({ ...message })
    else items.value[index] = { ...message }
  }
  function update(id: string, patch: Partial<Omit<ToastMessage, 'id'>>) {
    const current = items.value.find(item => item.id === id)
    if (current) add({ ...current, ...patch, id })
  }
  function dismiss(id: string) {
    items.value = items.value.filter(item => item.id !== id)
  }
  return { visible, add, update, dismiss }
}
