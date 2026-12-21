import { nextTick, ref, watch } from 'vue'
import { useEventListener } from '@vueuse/core'

export function useOptionPopup() {
  const trigger = ref<HTMLElement>()
  const panel = ref<HTMLElement>()
  const open = ref(false)

  function position() {
    if (!trigger.value || !panel.value || !open.value) return
    const rect = trigger.value.getBoundingClientRect()
    const viewport = window.visualViewport
    const width = Math.min(Math.max(rect.width, 160), (viewport?.width ?? window.innerWidth) - 16)
    const top = viewport?.offsetTop ?? 0
    const left = viewport?.offsetLeft ?? 0
    const right = left + (viewport?.width ?? window.innerWidth)
    const below = top + (viewport?.height ?? window.innerHeight) - rect.bottom - 14
    const above = rect.top - top - 14
    const flip = below < Math.min(panel.value.scrollHeight, 352) && above > below
    Object.assign(panel.value.style, {
      width: `${width}px`, maxHeight: `${Math.min(352, Math.max(0, flip ? above : below))}px`,
      left: `${Math.max(left + 8, Math.min(rect.left, right - width - 8))}px`,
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
    const stops = [
      useEventListener(document, ['pointerdown', 'focusin'], outside, true),
      useEventListener(window, 'resize', position),
      useEventListener(document, 'scroll', event => { if (event.target !== panel.value) position() }, true),
    ]
    if (window.visualViewport) stops.push(useEventListener(window.visualViewport, ['resize', 'scroll'], position))
    cleanup(() => {
      stops.forEach(stop => stop())
      if (panel.value?.isConnected) panel.value.hidePopover?.()
    })
  }, { flush: 'sync' })
  return { trigger, panel, open, position, show, close }
}
