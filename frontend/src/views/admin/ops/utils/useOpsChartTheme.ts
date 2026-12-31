import { computed } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'
import { usePassionColors } from '@/composables/usePassionAppearance'

export function useOpsChartTheme() {
  const palette = usePassionColors()
  const motion = usePreferredReducedMotion()
  const colors = computed(() => ({
    traffic: palette.value.opsHealthy, trafficFill: palette.value.opsHealthy + '18',
    secondary: palette.value.text, secondaryFill: palette.value.text + '0d',
    error: palette.value.opsCritical, errorFill: palette.value.opsCritical + '18',
    warning: palette.value.chart3, warningFill: palette.value.chart3 + '18',
    clientError: palette.value.chart4, gray: palette.value.chart6,
    grid: palette.value.borderSubtle, text: palette.value.textSecondary
  }))
  const tooltip = computed(() => ({
    backgroundColor: palette.value.surfaceRaised,
    titleColor: palette.value.text,
    bodyColor: palette.value.textSecondary,
    borderColor: palette.value.borderControl,
    borderWidth: 1, padding: 10, cornerRadius: 4
  }))
  const animation = computed(() => motion.value === 'reduce' ? false as const : { duration: 160 })
  return { colors, tooltip, animation }
}
