<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ThemePalette } from '@/components/passion'
import { createGatewayLight } from './gatewayLight'
import { gatewayPath } from './gatewayMark'

const props = withDefaults(defineProps<{
  dark: boolean
  palette?: ThemePalette
  label?: string
  motionOptIn?: boolean
}>(), {
  palette: 'blue',
  label: 'Toggle multicolor lighting on the Passion API mark',
})
const host = ref<HTMLElement>()
const canvas = ref<HTMLCanvasElement>()
const ready = ref(false)
const spectrum = ref(false)
let stopWatching = () => {}

onMounted(() => {
  const draw = createGatewayLight(canvas.value!)
  if (!draw) return
  const hover = window.matchMedia('(any-hover: hover) and (any-pointer: fine)')
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)')
  const canTransition = () => !motion.matches || props.motionOptIn
  let ambientTime = 0
  let progress = 0
  let cursor: { x: number; y: number } | null = null
  let pointer: { x: number; y: number } | null = null
  let boundsDirty = false
  let lastMove = -Infinity
  let frame = 0
  let previous = 0
  let enabled = false
  let visible = false

  function paint() {
    // Map the latest event once per frame, in the same 192 x 168 units as the P.
    if (cursor && boundsDirty) {
      const rect = host.value!.getBoundingClientRect()
      pointer = rect.width && rect.height ? {
        x: (cursor.x - rect.left) * 192 / rect.width - 96,
        y: (cursor.y - rect.top) * 168 / rect.height - 84,
      } : null
      boundsDirty = false
    }
    draw!(props.dark, enabled ? ambientTime : 0, pointer, progress, props.palette)
  }

  function tick(time: number) {
    const elapsed = previous ? time - previous : 16
    const stillFor = time - lastMove
    // Limit idle canvas work to ~30 fps. Keep pointer and color transitions responsive.
    if (enabled && previous && elapsed < 32 && stillFor > 400 && progress === Number(spectrum.value)) {
      frame = requestAnimationFrame(tick)
      return
    }
    // A reversible timeline keeps color independent of pointer smoothing and frame rate.
    progress = spectrum.value ? Math.min(1, progress + elapsed / 760) : Math.max(0, progress - elapsed / 560)
    if (enabled) ambientTime += elapsed
    const settled = !enabled && progress === Number(spectrum.value)
    paint()
    previous = settled ? 0 : time
    frame = settled ? 0 : requestAnimationFrame(tick)
  }
  function schedule() {
    if (!frame) frame = requestAnimationFrame(tick)
  }
  function follow(event: PointerEvent) {
    if (event.pointerType === 'touch') return
    cursor = { x: event.clientX, y: event.clientY }
    boundsDirty = true
    lastMove = performance.now()
  }
  const scrolled = () => { boundsDirty = true }
  function resize() {
    // Mobile browser chrome can resize the viewport mid-fade. Keep the timeline intact.
    boundsDirty = true
    if (!frame) paint()
  }
  const leave = () => { cursor = pointer = null; lastMove = -Infinity }
  function reset() {
    cancelAnimationFrame(frame)
    frame = previous = 0
    progress = Number(spectrum.value)
    if (!enabled) leave()
    boundsDirty = true
    paint()
    if (enabled) schedule()
  }
  watch([() => props.dark, () => props.palette], reset, { immediate: true })
  watch(spectrum, () => {
    if (visible && canTransition()) schedule()
    else reset()
  })
  ready.value = true
  const observer = typeof IntersectionObserver === 'undefined' ? undefined : new IntersectionObserver(([entry]) => sync(entry.isIntersecting))
  let onScreen = !observer
  observer?.observe(host.value!)
  function sync(isVisible = onScreen) {
    onScreen = isVisible
    visible = document.visibilityState === 'visible' && onScreen
    const next = hover.matches && !motion.matches && visible
    if (next === enabled) {
      if (frame && (!visible || !canTransition())) reset()
      return
    }
    enabled = next
    if (enabled) {
      window.addEventListener('pointermove', follow, { passive: true })
      window.addEventListener('scroll', scrolled, { passive: true })
      document.documentElement.addEventListener('pointerleave', leave)
      window.addEventListener('blur', leave)
      schedule()
    } else {
      window.removeEventListener('pointermove', follow)
      window.removeEventListener('scroll', scrolled)
      document.documentElement.removeEventListener('pointerleave', leave)
      window.removeEventListener('blur', leave)
      reset()
    }
  }
  const changed = () => sync()
  watch(() => props.motionOptIn, changed)
  hover.addEventListener?.('change', changed)
  motion.addEventListener?.('change', changed)
  document.addEventListener('visibilitychange', changed)
  window.addEventListener('resize', resize)
  sync()
  stopWatching = () => {
    hover.removeEventListener?.('change', changed)
    motion.removeEventListener?.('change', changed)
    document.removeEventListener('visibilitychange', changed)
    window.removeEventListener('resize', resize)
    observer?.disconnect()
    window.removeEventListener('pointermove', follow)
    window.removeEventListener('scroll', scrolled)
    document.documentElement.removeEventListener('pointerleave', leave)
    window.removeEventListener('blur', leave)
    cancelAnimationFrame(frame)
  }
})

onBeforeUnmount(() => stopWatching())
</script>

<template>
  <button
    ref="host"
    type="button"
    class="gateway-light"
    :data-palette="palette"
    :disabled="!ready"
    :aria-pressed="spectrum"
    :aria-label="label"
    @click="spectrum = !spectrum"
  >
    <canvas ref="canvas" aria-hidden="true" />
    <svg v-if="!ready" aria-hidden="true" viewBox="0 0 192 168" fill="currentColor"><path :d="gatewayPath" /></svg>
  </button>
</template>

<style scoped>
.gateway-light {
  position: relative;
  display: block;
  aspect-ratio: 192 / 168;
  width: 100%;
  padding: 0;
  border: 0;
  border-radius: var(--p-radius-surface);
  background: unset;
  color: inherit;
  cursor: pointer;
  isolation: isolate;
}
.gateway-light:disabled { cursor: default; }
.gateway-light:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 8px; }
canvas { position: absolute; z-index: 1; top: 50%; left: 50%; width: 562.5%; max-width: none; height: auto; transform: translate(-50%, -50%); pointer-events: none; }
svg { position: relative; z-index: 1; display: block; width: 100%; pointer-events: none; }
</style>
