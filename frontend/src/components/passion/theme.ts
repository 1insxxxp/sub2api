import { ref, watch } from 'vue'
import tokens from './theme-colors.json'

export type ThemePalette = keyof typeof tokens.palettes
export type ThemeMode = keyof typeof tokens.themes
type Preference = { palette: ThemePalette; mode: ThemeMode }
type ThemeStorage = Pick<Storage, 'getItem' | 'setItem'>

export function themeColors(palette: ThemePalette, mode: ThemeMode) {
  return { ...tokens.themes[mode], ...tokens.palettes[palette][mode] }
}

export function usePassionTheme(options: { storage?: ThemeStorage; key?: string } = {}) {
  const key = options.key ?? 'passion-ui.appearance.v1'
  let storage = options.storage
  let saved: Partial<Preference> = {}
  try {
    storage ??= typeof window === 'undefined' ? undefined : window.localStorage
    const value: unknown = JSON.parse(storage?.getItem(key) ?? 'null')
    if (value && typeof value === 'object' && !Array.isArray(value)) saved = value
  } catch { /* Storage may be unavailable in private or embedded contexts. */ }
  const palette = ref<ThemePalette>(
    typeof saved.palette === 'string' && Object.prototype.hasOwnProperty.call(tokens.palettes, saved.palette)
      ? saved.palette : 'blue'
  )
  const mode = ref<ThemeMode>(saved.mode === 'light' ? 'light' : 'dark')
  watch([palette, mode], () => {
    try { storage?.setItem(key, JSON.stringify({ palette: palette.value, mode: mode.value })) }
    catch { /* Keep the current session usable when persistence is blocked. */ }
  })
  return { palette, mode }
}
