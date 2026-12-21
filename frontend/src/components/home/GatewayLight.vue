<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { createGatewayLight } from './gatewayLight'
import { gatewayPath } from './gatewayMark'

const props = defineProps<{ dark: boolean }>()
const host = ref<HTMLElement>()
const canvas = ref<HTMLCanvasElement>()
const ready = ref(false)
let stopWatching = () => {}

onMounted(() => {
  const draw = createGatewayLight(canvas.value!)
  if (!draw) return
  const resting = () => props.dark ? { x: 73, y: 65 } : { x: 0, y: -94 }
  let light = resting()
  let target = light
  let frame = 0
  let previous = 0
  let enabled = false

  function tick(time: number) {
    const blend = 1 - Math.exp(-(previous ? time - previous : 16) / 88)
    const dx = target.x - light.x
    const dy = target.y - light.y
    const settled = Math.abs(dx) + Math.abs(dy) < .25
    light = settled ? target : { x: light.x + dx * blend, y: light.y + dy * blend }
    draw!(props.dark, light.x, light.y)
    previous = settled ? 0 : time
    frame = settled ? 0 : requestAnimationFrame(tick)
  }
  function moveTo(point: typeof light) {
    target = point
    if (!frame) frame = requestAnimationFrame(tick)
  }
  function follow(event: PointerEvent) {
    if (event.pointerType === 'touch') return
    const bounds = host.value!.getBoundingClientRect()
    const dx = event.clientX - (bounds.x + bounds.width / 2)
    const dy = event.clientY - (bounds.y + bounds.height / 2)
    // A soft limit keeps the brightest edge on the logo even at the viewport edges.
    const radius = Math.hypot(dx, dy, bounds.width * .33)
    moveTo({ x: 116 * dx / radius, y: 104 * dy / radius })
  }
  const leave = () => { if (enabled) moveTo(resting()) }
  function reset() {
    cancelAnimationFrame(frame)
    frame = previous = 0
    target = light = resting()
    draw!(props.dark, light.x, light.y)
  }
  watch(() => props.dark, reset, { immediate: true })
  ready.value = true
  const hover = window.matchMedia('(any-hover: hover) and (any-pointer: fine)')
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)')
  const observer = typeof IntersectionObserver === 'undefined' ? undefined : new IntersectionObserver(([entry]) => sync(entry.isIntersecting))
  observer?.observe(host.value!)
  let onScreen = !observer
  function sync(isVisible = onScreen) {
    onScreen = isVisible
    const next = hover.matches && !motion.matches && document.visibilityState === 'visible' && onScreen
    if (next === enabled) return
    enabled = next
    if (enabled) {
      window.addEventListener('pointermove', follow, { passive: true })
      document.documentElement.addEventListener('pointerleave', leave)
      window.addEventListener('blur', leave)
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
  sync()
  stopWatching = () => {
    hover.removeEventListener?.('change', changed)
    motion.removeEventListener?.('change', changed)
    document.removeEventListener('visibilitychange', changed)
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
  <div ref="host" class="gateway-light" aria-hidden="true">
    <canvas ref="canvas" />
    <svg v-if="!ready" viewBox="0 0 192 168" fill="currentColor"><path :d="gatewayPath" /></svg>
  </div>
</template>

<style scoped>
.gateway-light { position: relative; aspect-ratio: 192 / 168; pointer-events: none; }
canvas { position: absolute; top: 50%; left: 50%; width: 400%; max-width: none; height: auto; transform: translate(-50%, -50%); }
svg { display: block; width: 100%; }
</style>
