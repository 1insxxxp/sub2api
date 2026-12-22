<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ThemePalette } from '@/components/passion'
import { createGatewayLight } from './gatewayLight'
import { gatewayPath } from './gatewayMark'

const props = withDefaults(defineProps<{
  dark: boolean
  palette?: ThemePalette
  label?: string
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
  let ambientTime = 0
  let progress = 0
  let light = ambientLight()
  let pointer = { x: 0, y: 0 }
  let pointerActive = false
  let lastMove = -Infinity
  let frame = 0
  let previous = 0
  let enabled = false
  let visible = false

  function ambientLight() {
    const angle = ambientTime / 4200 - .62 + .22 * Math.sin(ambientTime / 1300)
    const radius = (props.dark ? 132 : 104) + progress * 66
    return { x: Math.sin(angle) * radius, y: -Math.cos(angle) * radius * .9 }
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
    if (enabled) {
      // Follow the pointer immediately. When it stays still, hand the light back to
      // the ambient orbit gradually so the mark remains alive without losing input.
      ambientTime += elapsed
      const ambient = ambientLight()
      const idleWeight = pointerActive
        ? .24 + Math.min(.56, Math.max(0, stillFor - 650) / 2400)
        : 1
      const pointerWeight = pointerActive ? 1 - idleWeight : 0
      const x = pointer.x * pointerWeight + ambient.x * idleWeight
      const y = pointer.y * pointerWeight + ambient.y * idleWeight
      const blend = 1 - Math.exp(-elapsed / 88)
      light.x += (x - light.x) * blend
      light.y += (y - light.y) * blend
    }
    const settled = !enabled && progress === Number(spectrum.value)
    draw!(props.dark, light.x, light.y, progress, props.palette)
    previous = settled ? 0 : time
    frame = settled ? 0 : requestAnimationFrame(tick)
  }
  function schedule() {
    if (!frame) frame = requestAnimationFrame(tick)
  }
  function follow(event: PointerEvent) {
    if (event.pointerType === 'touch') return
    const bounds = host.value!.getBoundingClientRect()
    const dx = event.clientX - (bounds.x + bounds.width / 2)
    const dy = event.clientY - (bounds.y + bounds.height / 2)
    // A soft limit keeps the brightest edge on the logo even at the viewport edges.
    const radius = Math.hypot(dx, dy, bounds.width * (props.dark ? .33 : .8))
    pointer = { x: 164 * dx / radius, y: 142 * dy / radius }
    pointerActive = true
    lastMove = performance.now()
  }
  const leave = () => { lastMove = -Infinity; pointerActive = false }
  function reset() {
    cancelAnimationFrame(frame)
    frame = previous = 0
    progress = Number(spectrum.value)
    if (!enabled) {
      leave()
      light = hover.matches && !motion.matches ? ambientLight()
        : props.dark ? { x: 54, y: -65 } : { x: 0, y: -92 }
    }
    draw!(props.dark, light.x, light.y, progress, props.palette)
    if (enabled) schedule()
  }
  watch([() => props.dark, () => props.palette], reset, { immediate: true })
  watch(spectrum, () => {
    if (visible && !motion.matches) schedule()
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
      if (frame && (!visible || motion.matches)) reset()
      return
    }
    enabled = next
    if (enabled) {
      window.addEventListener('pointermove', follow, { passive: true })
      document.documentElement.addEventListener('pointerleave', leave)
      window.addEventListener('blur', leave)
      schedule()
    } else {
      window.removeEventListener('pointermove', follow)
      document.documentElement.removeEventListener('pointerleave', leave)
      window.removeEventListener('blur', leave)
      reset()
    }
  }
  const changed = () => sync()
  hover.addEventListener?.('change', changed)
  motion.addEventListener?.('change', changed)
  document.addEventListener('visibilitychange', changed)
  window.addEventListener('resize', reset)
  sync()
  stopWatching = () => {
    hover.removeEventListener?.('change', changed)
    motion.removeEventListener?.('change', changed)
    document.removeEventListener('visibilitychange', changed)
    window.removeEventListener('resize', reset)
    observer?.disconnect()
    window.removeEventListener('pointermove', follow)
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
