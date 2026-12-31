import { nextTick, ref, watch, type Ref } from 'vue'
import { useEventListener } from '@vueuse/core'

export function useOptionPopup(options: { closeOnWidthChange?: boolean; menu?: boolean; autoWidth?: boolean } = {}, open: Ref<boolean> = ref(false)) {
  const trigger = ref<HTMLElement>()
  const panel = ref<HTMLElement>()

  function position() {
    if (!trigger.value || !panel.value || !open.value) return
    const rect = trigger.value.getBoundingClientRect()
    const viewport = window.visualViewport
    const available = (viewport?.width ?? window.innerWidth) - 16
    if (options.menu) {
      panel.value.style.minWidth = Math.min(160, available) + 'px'
      panel.value.style.maxWidth = Math.min(280, available) + 'px'
    } else if (options.autoWidth) {
      panel.value.style.minWidth = Math.min(Math.max(rect.width, 160), available) + 'px'
      panel.value.style.maxWidth = available + 'px'
      panel.value.style.width = 'max-content'
    }
    const minWidth = Math.min(Math.max(rect.width, 160), available)
    const width = options.menu
      ? panel.value.offsetWidth
      : options.autoWidth ? Math.min(Math.max(panel.value.offsetWidth, minWidth), available) : minWidth
    const start = options.menu ? rect.right - width : rect.left
    const top = viewport?.offsetTop ?? 0
    const left = viewport?.offsetLeft ?? 0
    const right = left + (viewport?.width ?? window.innerWidth)
    const below = top + (viewport?.height ?? window.innerHeight) - rect.bottom - 14
    const above = rect.top - top - 14
    if (options.menu && rect.width && (rect.right <= left || rect.left >= right || rect.bottom <= top || rect.top >= top + (viewport?.height ?? window.innerHeight))) return close()
    const flip = below < Math.min(panel.value.scrollHeight, 352) && above > below
    Object.assign(panel.value.style, {
      width: options.menu ? 'max-content' : width + 'px',
      maxHeight: `${Math.min(352, Math.max(0, flip ? above : below))}px`,
      left: `${Math.max(left + 8, Math.min(start, right - width - 8))}px`,
      top: `${flip ? rect.top - 6 : rect.bottom + 6}px`, transform: flip ? 'translateY(-100%)' : 'none',
    })
  }
  function close() { open.value = false }
  function show() { open.value = true }
  watch(open, (shown, _, cleanup) => {
    if (!shown) return
    void nextTick(() => {
      if (!open.value || !panel.value?.isConnected) return
      panel.value.showPopover?.()
      position()
    })
    const outside = (event: Event) => {
      const node = event.target as Node
      if (!trigger.value?.contains(node) && !panel.value?.contains(node)) close()
    }
    const openingWidth = window.innerWidth
    const stops = [
      useEventListener(document, ['pointerdown', 'focusin'], outside, true),
      useEventListener(window, 'resize', () => {
        // A software keyboard only changes the available height; keep the search open.
        if (options.closeOnWidthChange && window.innerWidth !== openingWidth) close()
        else position()
      }),
      useEventListener(document, 'scroll', event => { if (event.target !== panel.value) position() }, true),
    ]
    if (window.visualViewport) stops.push(useEventListener(window.visualViewport, ['resize', 'scroll'], position))
    cleanup(() => {
      stops.forEach(stop => stop())
      if (panel.value?.isConnected) panel.value.hidePopover?.()
    })
  }, { flush: 'post', immediate: true })
  return { trigger, panel, open, position, show, close }
}
