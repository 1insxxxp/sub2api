import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'

type Point = { x: number; y: number }
const storageKey = 'onsite-support:position:v2'
const clamp = (n: number) => Math.min(1, Math.max(0, n))
const gestures = ['peek', 'stretch', 'rub', 'swing', 'salute', 'sing', 'dance', 'play', 'shades', 'launch', 'celebrate', 'doze', 'fried-rice'] as const
export type SupportGesture = typeof gestures[number]
const between = (min: number, max: number) => min + Math.random() * (max - min)

function nextStop(from: Point, width: number, height: number): Point {
  if (Math.random() < .4) {
    const angle = between(0, Math.PI * 2)
    const stride = between(45, 110)
    // Reflect short steps at the boundary instead of walking in place against it.
    const reflect = (n: number) => 1 - Math.abs(((n % 2 + 2) % 2) - 1)
    return { x: reflect(from.x + Math.cos(angle) * stride / width), y: reflect(from.y + Math.sin(angle) * stride / height) }
  }
  const to = { x: between(.02, .98), y: between(.02, .98) }
  if (Math.hypot(to.x - from.x, to.y - from.y) < .3) {
    if (width >= height) to.x = from.x < .5 ? between(.80, .98) : between(.02, .20)
    else to.y = from.y < .5 ? between(.80, .98) : between(.02, .20)
  }
  return to
}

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
  const dragTilt = ref(0)
  const grabbing = ref(false)
  const visible = ref(document.visibilityState !== 'hidden')
  const motion = ref<'free' | 'resting' | 'walking'>('free')
  const walkOffset = ref({ x: 0, y: 0, direction: 1, duration: 0 })
  const ambient = ref<SupportGesture>()
  let lastGesture: SupportGesture | undefined
  const preference = window.matchMedia('(prefers-reduced-motion: reduce)')
  const reducedMotion = ref(preference.matches)
  const canWalk = computed(() => !paused.value && !roamingBlocked.value && !grabbing.value && visible.value && !reducedMotion.value)
  let grab: { id: number; start: Point; offset: Point; bounds: DOMRect; events: AbortController } | undefined
  let suppressClick = false
  let idleTimer: ReturnType<typeof setTimeout> | undefined
  let arrivalTimer: ReturnType<typeof setTimeout> | undefined
  let walkTimer: ReturnType<typeof setTimeout> | undefined
  let gestureTimer: ReturnType<typeof setTimeout> | undefined
  const point = computed(() => drag.value ?? position.value)
  const dock = computed(() => ({ side: point.value.x < 0.5 ? 'left' : 'right', height: point.value.y, atEdge: point.value.x === 0 || point.value.x === 1 }))
  const style = computed(() => ({
    '--support-dock-x': `${100 * point.value.x}%`,
    '--support-dock-y': `${100 * point.value.y}%`,
    '--support-dock-ratio-x': String(point.value.x),
    '--support-dock-ratio-y': String(point.value.y),
    '--support-drag-tilt': `${dragTilt.value}deg`,
    '--support-walk-x': `${walkOffset.value.x}px`,
    '--support-walk-y': `${walkOffset.value.y}px`,
    '--support-walk-direction': String(walkOffset.value.direction),
    '--support-walk-ms': `${walkOffset.value.duration}ms`,
  }))

  function savePosition() {
    try { localStorage.setItem(storageKey, JSON.stringify(position.value)) } catch { /* Keep in memory. */ }
  }
  function stopGesture() {
    clearTimeout(gestureTimer)
    ambient.value = undefined
  }
  function scheduleWalk() {
    clearTimeout(walkTimer)
    stopGesture()
    if (!canWalk.value || motion.value !== 'resting') return
    const firstGesture = lastGesture === undefined
    if (firstGesture || Math.random() < .95) {
      gestureTimer = setTimeout(() => {
        const choices = gestures.filter(item => item !== lastGesture)
        const next = firstGesture ? 'launch' : choices[Math.floor(Math.random() * choices.length)]
        ambient.value = lastGesture = next
        gestureTimer = setTimeout(stopGesture, 2400)
      }, firstGesture ? 800 : between(900, 2200))
    }
    walkTimer = setTimeout(() => {
      const bounds = track.value?.getBoundingClientRect()
      if (!bounds?.width || !bounds.height) return
      const to = nextStop(position.value, bounds.width, bounds.height)
      const x = (to.x - position.value.x) * bounds.width
      const y = (to.y - position.value.y) * bounds.height
      const duration = Math.round(Math.max(1200, Math.hypot(x, y) * 1000 / between(50, 80)))
      walkOffset.value = { x, y, duration, direction: Math.sign(x) || walkOffset.value.direction }
      motion.value = 'walking'
      arrivalTimer = setTimeout(() => {
        position.value = to
        motion.value = 'resting'
        scheduleWalk()
      }, duration)
    }, between(5000, 9000))
  }
  function stopTravel() {
    if (motion.value !== 'walking' && ambient.value !== 'launch') return
    const rect = launcher.value?.getBoundingClientRect()
    const bounds = track.value?.getBoundingClientRect()
    const transform = launcher.value && getComputedStyle(launcher.value).transform
    const tuck = transform && transform !== 'none' ? new DOMMatrixReadOnly(transform) : null
    // Freeze the visible launcher before removing the walk or rocket translation.
    if (rect && bounds?.width && bounds.height) {
      position.value = {
        x: clamp((rect.left - bounds.left - (tuck?.m41 ?? 0)) / bounds.width),
        y: clamp((rect.top - bounds.top - (tuck?.m42 ?? 0)) / bounds.height),
      }
    }
    clearTimeout(arrivalTimer)
    stopGesture()
    if (motion.value === 'walking') motion.value = 'free'
  }
  function scheduleIdle() {
    clearTimeout(idleTimer)
    if (paused.value || grabbing.value || roamingBlocked.value || !visible.value || motion.value !== 'free') return
    idleTimer = setTimeout(() => {
      motion.value = 'resting'
      scheduleWalk()
    }, 4000)
  }
  function wake() {
    stopTravel()
    stopGesture()
    clearTimeout(walkTimer)
    clearTimeout(arrivalTimer)
    motion.value = roamingBlocked.value ? 'resting' : 'free'
    scheduleIdle()
  }
  function dockToBottomRight() {
    clearTimeout(idleTimer)
    clearTimeout(walkTimer)
    clearTimeout(arrivalTimer)
    stopGesture()
    stopTravel()
    position.value = { x: 1, y: 1 }
    dragTilt.value = 0
    walkOffset.value = { x: 0, y: 0, direction: 1, duration: 0 }
    motion.value = 'resting'
  }
  function parkForReading() {
    stopTravel()
    const previous = position.value
    dockToBottomRight()
    const parked = position.value
    return () => {
      // A manual drag while reading takes precedence over the temporary position.
      if (position.value === parked) position.value = previous
      wake()
    }
  }
  function start(event: PointerEvent) {
    if (!track.value || !event.isPrimary || event.button !== 0 || grab) return
    const button = event.currentTarget as HTMLButtonElement
    if (event.pointerType === 'mouse') {
      // A moving launcher can expose a link under the press and start a native drag.
      event.preventDefault()
      button.focus({ preventScroll: true })
    }
    const rect = button.getBoundingClientRect()
    const bounds = track.value.getBoundingClientRect()
    const wasTravelling = motion.value === 'walking' || ambient.value === 'launch'
    stopTravel()
    const transform = getComputedStyle(button).transform
    const tuck = transform && transform !== 'none' ? new DOMMatrixReadOnly(transform) : null
    // A hover can stop walking before the edge-reveal transition has finished.
    let anchor = { x: rect.left - (tuck?.m41 ?? 0), y: rect.top - (tuck?.m42 ?? 0) }
    // Keep the grab anchored when a moving or tucked mascot returns inside the viewport.
    if (wasTravelling || motion.value !== 'free') {
      if (!wasTravelling) {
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
    const events = new AbortController()
    grab = {
      id: event.pointerId, bounds, events,
      start: { x: event.clientX, y: event.clientY },
      offset: { x: event.clientX - anchor.x, y: event.clientY - anchor.y },
    }
    suppressClick = false
    const options = { capture: true, signal: events.signal }
    window.addEventListener('pointermove', move, options)
    window.addEventListener('pointerup', finish, options)
    window.addEventListener('pointercancel', finish, options)
    window.addEventListener('blur', cancelGrab, { signal: events.signal })
    // Capture may be declined or lost mid-drag; the window still receives the release.
    try { button.setPointerCapture?.(event.pointerId) } catch { /* Continue tracking on the window. */ }
  }
  function move(event: PointerEvent) {
    if (!grab || grab.id !== event.pointerId) return
    if (!drag.value && Math.hypot(event.clientX - grab.start.x, event.clientY - grab.start.y) < 6) return
    const { bounds, offset } = grab
    const next = {
      x: clamp((event.clientX - bounds.left - offset.x) / Math.max(1, bounds.width)),
      y: clamp((event.clientY - bounds.top - offset.y) / Math.max(1, bounds.height)),
    }
    if (next.x !== point.value.x || next.y !== point.value.y) {
      // Let the bottom of the mascot trail the direction of movement.
      const travelX = (next.x - point.value.x) * bounds.width
      dragTilt.value = Math.max(-16, Math.min(16, travelX * 1.6))
    }
    drag.value = next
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
    cancelGrab()
  }
  function cancelGrab() {
    if (!grab) return
    grab.events.abort()
    const pointerId = grab.id
    grab = undefined
    if (launcher.value?.hasPointerCapture?.(pointerId)) launcher.value.releasePointerCapture(pointerId)
    drag.value = null
    dragTilt.value = 0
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
    if (!visible.value) cancelGrab()
  }
  function updateMotionPreference() {
    reducedMotion.value = preference.matches
  }
  function onViewportChange() {
    if (motion.value === 'walking') wake()
    else scheduleWalk()
  }
  watch([paused, grabbing, visible, roamingBlocked, reducedMotion], () => {
    if (!canWalk.value) stopTravel()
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
    grab?.events.abort()
    clearTimeout(idleTimer)
    clearTimeout(arrivalTimer)
    clearTimeout(walkTimer)
    document.removeEventListener('visibilitychange', updateVisibility)
    stopGesture()
    preference.removeEventListener('change', updateMotionPreference)
    window.removeEventListener('resize', onViewportChange)
    window.visualViewport?.removeEventListener('resize', onViewportChange)
  })
  return { dock, drag, grabbing, visible, motion, ambient, style, start, isActivation, wake, dockToBottomRight, parkForReading }
}
