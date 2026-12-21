import { computed } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'
import { usePassionColors } from '@/composables/usePassionAppearance'

export function useOpsChartTheme() {
  const palette = usePassionColors()
  const motion = usePreferredReducedMotion()
  const colors = computed(() => ({
    primary: palette.value.chart1, primaryAlpha: palette.value.brandSoft,
    blue: palette.value.chart1, blueAlpha: palette.value.brandSoft,
    green: palette.value.chart5, greenAlpha: palette.value.successSoft,
    red: palette.value.danger, redAlpha: palette.value.dangerSoft,
    purple: palette.value.chart3, purpleAlpha: palette.value.warningSoft,
    orange: palette.value.warning, gray: palette.value.chart6,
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
