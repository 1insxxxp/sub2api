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

export function useSupportDock(
  track: Ref<HTMLElement | undefined>,
  launcher: Ref<HTMLButtonElement | undefined>,
  paused: Ref<boolean>,
  roamingBlocked: Ref<boolean>,
) {
  const position = ref(readPosition())
  const drag = ref<Point | null>(null)
  const grabbing = ref(false)
  const visible = ref(document.visibilityState !== 'hidden')
  const motion = ref<'free' | 'returning' | 'resting' | 'walking'>('free')
  const walkOffset = ref({ x: 0, y: 0, direction: 1 })
  const preference = window.matchMedia('(prefers-reduced-motion: reduce)')
  const reducedMotion = ref(preference.matches)
  const canWalk = computed(() => !paused.value && !roamingBlocked.value && !grabbing.value && visible.value && !reducedMotion.value)
  let grab: { id: number; start: Point; offset: Point; bounds: DOMRect } | undefined
  let suppressClick = false
  let idleTimer: ReturnType<typeof setTimeout> | undefined
  let arrivalTimer: ReturnType<typeof setTimeout> | undefined
  let walkTimer: ReturnType<typeof setTimeout> | undefined
  const point = computed(() => drag.value ?? position.value)
  const dock = computed(() => ({ side: point.value.x < 0.5 ? 'left' : 'right', height: point.value.y }))
  const style = computed(() => ({
    '--support-dock-x': `${100 * point.value.x}%`,
    '--support-dock-y': `${100 * point.value.y}%`,
    '--support-dock-ratio-x': String(point.value.x),
    '--support-dock-ratio-y': String(point.value.y),
    '--support-walk-x': `${walkOffset.value.x}px`,
    '--support-walk-y': `${walkOffset.value.y}px`,
    '--support-walk-direction': String(walkOffset.value.direction),
  }))

  function savePosition() {
    try { localStorage.setItem(storageKey, JSON.stringify(position.value)) } catch { /* Keep in memory. */ }
  }
  function scheduleWalk() {
    clearTimeout(walkTimer)
    if (!canWalk.value || motion.value !== 'resting') return
    walkTimer = setTimeout(() => {
      const bounds = track.value?.getBoundingClientRect()
      if (!bounds?.width || !bounds.height) return
      const direction = position.value.x < 0.5 ? 1 : -1
      const verticalDistance = (Math.random() < 0.5 ? -1 : 1) * (24 + Math.random() * 40)
      walkOffset.value = {
        x: direction * Math.min(196, bounds.width * 0.45),
        y: (clamp(position.value.y + verticalDistance / bounds.height) - position.value.y) * bounds.height,
        direction,
      }
      motion.value = 'walking'
      arrivalTimer = setTimeout(() => {
        motion.value = 'resting'
        scheduleWalk()
      }, 9000)
    }, 20000)
  }
  function stopWalk() {
    if (motion.value !== 'walking') return
    const rect = launcher.value?.getBoundingClientRect()
    const bounds = track.value?.getBoundingClientRect()
    const transform = launcher.value && getComputedStyle(launcher.value).transform
    const tuck = transform && transform !== 'none' ? new DOMMatrixReadOnly(transform) : null
    // Keep the edge-reveal transition independent from the walking translation.
    if (rect && bounds?.width && bounds.height) {
      position.value = {
        x: clamp((rect.left - bounds.left - (tuck?.m41 ?? 0)) / bounds.width),
        y: clamp((rect.top - bounds.top - (tuck?.m42 ?? 0)) / bounds.height),
      }
    }
    clearTimeout(arrivalTimer)
    motion.value = 'free'
  }
  function scheduleIdle() {
    clearTimeout(idleTimer)
    if (paused.value || grabbing.value || !visible.value || motion.value !== 'free') return
    idleTimer = setTimeout(() => {
      motion.value = 'returning'
      position.value = { x: position.value.x < 0.5 ? 0 : 1, y: position.value.y }
      savePosition()
      arrivalTimer = setTimeout(() => {
        motion.value = 'resting'
        scheduleWalk()
      }, 900)
    }, 6000)
  }
  function wake() {
    stopWalk()
    clearTimeout(walkTimer)
    clearTimeout(arrivalTimer)
    motion.value = 'free'
    scheduleIdle()
  }
  function start(event: PointerEvent) {
    if (!track.value || !event.isPrimary || event.button !== 0 || grab) return
    const button = event.currentTarget as HTMLButtonElement
    const rect = button.getBoundingClientRect()
    const bounds = track.value.getBoundingClientRect()
    const wasWalking = motion.value === 'walking'
    stopWalk()
    const transform = getComputedStyle(button).transform
    const tuck = transform && transform !== 'none' ? new DOMMatrixReadOnly(transform) : null
    // A hover can stop walking before the edge-reveal transition has finished.
    let anchor = { x: rect.left - (tuck?.m41 ?? 0), y: rect.top - (tuck?.m42 ?? 0) }
    // Keep the grab anchored when a moving or tucked mascot returns inside the viewport.
    if (wasWalking || motion.value !== 'free') {
      if (!wasWalking) {
        position.value = {
          x: clamp((rect.left - bounds.left) / Math.max(1, bounds.width)),
          y: clamp((rect.top - bounds.top) / Math.max(1, bounds.height)),
        }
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
  function updateMotionPreference() {
    reducedMotion.value = preference.matches
  }
  function onViewportChange() {
    if (motion.value === 'walking') wake()
    else scheduleWalk()
  }
  watch([paused, grabbing, visible, roamingBlocked, reducedMotion], () => {
    if (!canWalk.value) stopWalk()
    scheduleIdle()
    scheduleWalk()
  })
  onMounted(() => {
    document.addEventListener('visibilitychange', updateVisibility)
    preference.addEventListener('change', updateMotionPreference)
    window.addEventListener('resize', onViewportChange)
    window.visualViewport?.addEventListener('resize', onViewportChange)
    scheduleIdle()
  })
  onBeforeUnmount(() => {
    clearTimeout(idleTimer)
    clearTimeout(arrivalTimer)
    clearTimeout(walkTimer)
    document.removeEventListener('visibilitychange', updateVisibility)
    preference.removeEventListener('change', updateMotionPreference)
    window.removeEventListener('resize', onViewportChange)
    window.visualViewport?.removeEventListener('resize', onViewportChange)
  })
  return { dock, drag, grabbing, visible, motion, style, start, move, finish, isActivation, wake }
}
