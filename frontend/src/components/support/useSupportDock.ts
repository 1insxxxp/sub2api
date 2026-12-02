import { computed, ref, type Ref } from 'vue'

type Dock = { side: 'left' | 'right'; height: number }
type Point = { x: number; y: number }
const storageKey = 'onsite-support:dock:v1'
const clamp = (n: number) => Math.min(1, Math.max(0, n))

function readDock(): Dock {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? 'null')
    if ((saved?.side === 'left' || saved?.side === 'right') && Number.isFinite(saved.height)) {
      return { side: saved.side, height: clamp(saved.height) }
    }
  } catch { /* Storage is optional in private browsing. */ }
  return { side: 'right', height: 0.8 }
}

export function useSupportDock(track: Ref<HTMLElement | undefined>) {
  const dock = ref(readDock())
  const drag = ref<Point | null>(null)
  let grab: { id: number; start: Point; offset: Point; bounds: DOMRect } | undefined
  let suppressClick = false
  const style = computed(() => ({
    '--support-dock-x': `${100 * (drag.value?.x ?? (dock.value.side === 'right' ? 1 : 0))}%`,
    '--support-dock-y': `${100 * (drag.value?.y ?? dock.value.height)}%`,
  }))

  function start(event: PointerEvent) {
    if (!track.value || !event.isPrimary || event.button !== 0 || grab) return
    const button = event.currentTarget as HTMLButtonElement
    const rect = button.getBoundingClientRect()
    grab = {
      id: event.pointerId, bounds: track.value.getBoundingClientRect(),
      start: { x: event.clientX, y: event.clientY },
      offset: { x: event.clientX - rect.left, y: event.clientY - rect.top },
    }
    suppressClick = false
    button.setPointerCapture?.(event.pointerId)
  }
  function move(event: PointerEvent) {
    if (!grab || grab.id !== event.pointerId) return
    if (!drag.value && Math.hypot(event.clientX - grab.start.x, event.clientY - grab.start.y) < 6) return
    const { bounds, offset } = grab
    drag.value = {
      x: clamp((event.clientX - bounds.left - offset.x) / Math.max(1, bounds.width)),
      y: clamp((event.clientY - bounds.top - offset.y) / Math.max(1, bounds.height)),
    }
    suppressClick = true
  }
  function finish(event: PointerEvent) {
    if (!grab || grab.id !== event.pointerId) return
    if (event.type === 'pointerup') {
      move(event)
      if (drag.value) {
        dock.value = { side: drag.value.x < 0.5 ? 'left' : 'right', height: drag.value.y }
        try { localStorage.setItem(storageKey, JSON.stringify(dock.value)) } catch { /* Keep in memory. */ }
      }
    }
    drag.value = null
    grab = undefined
  }
  function isActivation(event: MouseEvent) {
    const activate = !suppressClick || event.detail === 0
    suppressClick = false
    return activate
  }
  return { dock, drag, style, start, move, finish, isActivation }
}
