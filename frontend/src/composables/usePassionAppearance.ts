import { computed, ref } from 'vue'
import { createGlobalState, useMutationObserver } from '@vueuse/core'
import { themeColors, usePassionTheme } from '@/components/passion'

export const usePassionPreferences = createGlobalState(() => usePassionTheme())

export function usePassionColors() {
  const appearance = usePassionAppearance()
  return computed(() => themeColors(appearance.value['data-palette'], appearance.value['data-theme']))
}

// The existing app shell switches the html class directly. Keep one mode for the page and its portals.
export function usePassionAppearance() {
  const { palette } = usePassionPreferences()
  const root = document.documentElement
  const dark = ref(root.classList.contains('dark'))
  useMutationObserver(root, () => { dark.value = root.classList.contains('dark') }, { attributeFilter: ['class'] })
  return computed(() => ({ 'data-theme': dark.value ? 'dark' as const : 'light' as const, 'data-palette': palette.value }))
}
