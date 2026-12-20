<script setup lang="ts">
import { ref, watch } from 'vue'
import { useResizeObserver } from '@vueuse/core'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

const drawing = ref<HTMLCanvasElement>()
const theme = usePassionAppearance()

// Repaint only when size or ink changes. Motion uses a single composited layer.
function paint() {
  const canvas = drawing.value
  if (!canvas) return
  const { width, height } = canvas.getBoundingClientRect()
  if (!width || !height) return
  const scale = Math.min(window.devicePixelRatio || 1, 2, 3200 / width)
  canvas.width = Math.round(width * scale)
  canvas.height = Math.round(height * scale)
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.scale(scale, scale)
  ctx.strokeStyle = getComputedStyle(canvas).color
  ctx.lineWidth = 0.9
  const compact = width < 760
  const lines = compact ? 42 : 76
  for (let i = 0; i < lines; i++) {
    const t = i / lines
    ctx.beginPath()
    ctx.globalAlpha = (1 - t * 0.55) * (i % 6 === 0 ? 0.75 : 0.48)
    ctx.moveTo(0, height * (0.96 - 0.12 * t))
    ctx.bezierCurveTo(width * 0.24, height * (0.77 + t * 0.48),
      width * 0.36, height * (1.32 - t * 0.46), width * 0.57, height * (0.66 + t * 0.17))
    ctx.bezierCurveTo(width * (0.69 + t * 0.16), height * (0.27 + t * 0.58),
      width * (0.72 + t * 0.16), height * (-0.22 + t * 1.65), width, height * (0.64 - t * 0.39))
    ctx.stroke()
  }
}
useResizeObserver(drawing, paint)
watch(theme, paint, { flush: 'post' })
</script>

<template>
  <div class="landscape" aria-hidden="true"><canvas ref="drawing" /></div>
</template>

<style scoped>
.landscape {
  position: absolute;
  inset: 0 0 -12%;
  pointer-events: none;
  overflow: hidden;
  color: var(--p-color-brand);
}
canvas {
  width: 100%;
  height: 100%;
}
@media (max-width: 759px) {
  .landscape { inset: auto 0 -12% -40%; height: 43%; }
}
@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  canvas { transition: transform var(--p-motion-illustration) var(--p-motion-easing); }
  .landscape:has(+ :hover) canvas { transform: translateY(calc(-1 * var(--p-motion-max-translate))); }
}
</style>
