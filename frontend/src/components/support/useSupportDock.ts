import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'

type Point = { x: number; y: number }
const storageKey = 'onsite-support:position:v2'
const clamp = (n: number) => Math.min(1, Math.max(0, n))

function readPosition(): Point {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? 'null')
    if (Number.isFinite(saved?.x) && Number.isFinite(saved?.y)) {
      return { x: clamp(saved.x), y: clamp(saved.y) }
    }
    const previous = JSON.parse(localStorage.getItem('onsite-support:dock:v1') ?? 'null')
    if ((previous?.side === 'left' || previous?.side === 'right') && Number.isFinite(previous.height)) {
      return { x: previous.side === 'left' ? 0 : 1, y: clamp(previous.height) }
    }
  } catch { /* Storage is optional in private browsing. */ }
  return { x: 0.85, y: 0.8 }
}

export function useSupportDock(track: Ref<HTMLElement | undefined>, paused: Ref<boolean>) {
  const position = ref(readPosition())
  const drag = ref<Point | null>(null)
  const grabbing = ref(false)
  const visible = ref(document.visibilityState !== 'hidden')
  const motion = ref<'free' | 'returning' | 'resting'>('free')
  let grab: { id: number; start: Point; offset: Point; bounds: DOMRect } | undefined
  let suppressClick = false
  let idleTimer: ReturnType<typeof setTimeout> | undefined
  let arrivalTimer: ReturnType<typeof setTimeout> | undefined
  const point = computed(() => drag.value ?? position.value)
  const dock = computed(() => ({ side: point.value.x < 0.5 ? 'left' : 'right', height: point.value.y }))
  const style = computed(() => ({
    '--support-dock-x': `${100 * point.value.x}%`,
    '--support-dock-y': `${100 * point.value.y}%`,
    '--support-dock-ratio-x': String(point.value.x),
    '--support-dock-ratio-y': String(point.value.y),
  }))

  function savePosition() {
    try { localStorage.setItem(storageKey, JSON.stringify(position.value)) } catch { /* Keep in memory. */ }
  }
  function scheduleIdle() {
    clearTimeout(idleTimer)
    if (paused.value || grabbing.value || !visible.value || motion.value !== 'free') return
    idleTimer = setTimeout(() => {
      motion.value = 'returning'
      position.value = { x: position.value.x < 0.5 ? 0 : 1, y: position.value.y }
      savePosition()
      arrivalTimer = setTimeout(() => { motion.value = 'resting' }, 900)
    }, 6000)
  }
  function wake() {
    clearTimeout(arrivalTimer)
    motion.value = 'free'
    scheduleIdle()
  }
  function start(event: PointerEvent) {
    if (!track.value || !event.isPrimary || event.button !== 0 || grab) return
    const button = event.currentTarget as HTMLButtonElement
    const rect = button.getBoundingClientRect()
    const bounds = track.value.getBoundingClientRect()
    let anchor = { x: rect.left, y: rect.top }
    // Keep the grab anchored when a moving or tucked mascot returns inside the viewport.
    if (motion.value !== 'free') {
      position.value = {
        x: clamp((rect.left - bounds.left) / Math.max(1, bounds.width)),
        y: clamp((rect.top - bounds.top) / Math.max(1, bounds.height)),
      }
      anchor = {
        x: bounds.left + position.value.x * bounds.width,
        y: bounds.top + position.value.y * bounds.height,
      }
    }
    grabbing.value = true
    wake()
    grab = {
      id: event.pointerId, bounds,
      start: { x: event.clientX, y: event.clientY },
      offset: { x: event.clientX - anchor.x, y: event.clientY - anchor.y },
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
        position.value = drag.value
        savePosition()
      }
    }
    drag.value = null
    grab = undefined
    grabbing.value = false
    scheduleIdle()
  }
  function isActivation(event: MouseEvent) {
    const activate = !suppressClick || event.detail === 0
    suppressClick = false
    return activate
  }
  function updateVisibility() {
    visible.value = document.visibilityState !== 'hidden'
  }
  watch([paused, grabbing, visible], scheduleIdle)
  onMounted(() => {
    document.addEventListener('visibilitychange', updateVisibility)
    scheduleIdle()
  })
  onBeforeUnmount(() => {
    clearTimeout(idleTimer)
    clearTimeout(arrivalTimer)
    document.removeEventListener('visibilitychange', updateVisibility)
  })
  return { dock, drag, grabbing, visible, motion, style, start, move, finish, isActivation, wake }
}
