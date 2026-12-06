<template>
  <div ref="container" class="commission-scene" data-test="commission-3d-scene">
    <canvas ref="canvas" aria-hidden="true" @pointermove="inspect" @pointerleave="emit('inspect', null)" @click="select" @webglcontextlost.prevent="fail" />
    <div class="commission-scene-labels" aria-hidden="true">
      <span v-for="(label, index) in labels" :key="index" :class="`axis-${label.kind}`" :style="{ left: `${label.x}%`, top: `${label.y}%` }">
        {{ label.kind === 'amount' ? currency(Number(label.value)) : label.value }}
      </span>
    </div>
    <div
      v-if="focusLabel"
      aria-hidden="true"
      class="column-anchor"
      :class="{ 'open-left': focusLabel.x > 50, 'open-below': focusLabel.y < 35 }"
      :style="{ left: `${focusLabel.x}%`, top: `${focusLabel.y}%` }"
    >
      <div class="column-readout" data-test="commission-column-readout">
        <time :datetime="focusLabel.date">{{ focusLabel.date }}</time>
        <strong>{{ formatTrendAmount(focusLabel.value) }}</strong>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { TrendAxisLabel, TrendFocusLabel, TrendSceneOptions, createCommissionTrendScene } from './commissionTrendScene'
import { formatTrendAmount } from './commissionTrendAmount'

const props = defineProps<TrendSceneOptions>()
const emit = defineEmits<{
  (event: 'inspect', date: string | null): void
  (event: 'select', date: string): void
  (event: 'unavailable'): void
}>()
const canvas = ref<HTMLCanvasElement | null>(null)
const container = ref<HTMLElement | null>(null)
const labels = ref<TrendAxisLabel[]>([])
const focusLabel = ref<TrendFocusLabel | null>(null)
let scene: ReturnType<typeof createCommissionTrendScene> | null = null
let resizeObserver: ResizeObserver | null = null
let visibilityObserver: IntersectionObserver | null = null
let disposed = false
let failed = false
let intersecting = true

function currency(value: number) {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', notation: 'compact', maximumFractionDigits: 2 }).format(value)
}
function fail() {
  if (disposed || failed) return
  failed = true
  emit('unavailable')
}
function syncVisibility() { scene?.setActive(intersecting && !document.hidden) }
function syncSize() {
  const rect = container.value?.getBoundingClientRect()
  if (rect) scene?.resize(rect.width, rect.height)
}
function inspect(event: PointerEvent) {
  if (event.pointerType === 'touch') return
  emit('inspect', scene?.pick(event.clientX, event.clientY) ?? null)
}
function select(event: MouseEvent) {
  const date = scene?.pick(event.clientX, event.clientY)
  if (date) emit('select', date)
}

watch(() => [props.points, props.dark, props.metric, props.reducedMotion], () => scene?.update({ ...props }))
watch(() => props.selectedDate, date => scene?.setFocus(date))

onMounted(async () => {
  try {
    const { createCommissionTrendScene } = await import('./commissionTrendScene')
    if (disposed || !canvas.value) return
    scene = createCommissionTrendScene(canvas.value,
      value => { labels.value = value },
      value => { focusLabel.value = value }
    )
    scene.update({ ...props })
    syncSize()
    resizeObserver = new ResizeObserver(syncSize)
    resizeObserver.observe(container.value!)
    visibilityObserver = new IntersectionObserver(entries => {
      intersecting = entries[0]?.isIntersecting ?? false
      syncVisibility()
    })
    visibilityObserver.observe(container.value!)
    document.addEventListener('visibilitychange', syncVisibility)
    syncVisibility()
  } catch { fail() }
})

onBeforeUnmount(() => {
  disposed = true
  resizeObserver?.disconnect()
  visibilityObserver?.disconnect()
  document.removeEventListener('visibilitychange', syncVisibility)
  scene?.dispose()
  scene = null
})
</script>

<style scoped>
.commission-scene { position: relative; width: 100%; height: 100%; }
canvas { display: block; width: 100%; height: 100%; touch-action: pan-y; }
.commission-scene-labels { position: absolute; inset: 0; pointer-events: none; overflow: hidden; }
.commission-scene-labels span { position: absolute; font-size: 10px; line-height: 1.3; font-variant-numeric: tabular-nums; color: var(--workspace-muted, #6b7280); white-space: nowrap; }
.axis-date { transform: translate(-50%, 0); }
.axis-amount { transform: translate(-100%, -50%); padding-right: 5px; }
.column-anchor {
  position: absolute;
  pointer-events: none;
}
.column-anchor::before {
  content: '';
  position: absolute;
  width: 8px;
  height: 8px;
  transform: translate(-50%, -50%);
  border: 2px solid var(--workspace-solid, white);
  border-radius: 50%;
  background: var(--trend-accent);
  box-shadow: 0 0 0 1px var(--trend-accent);
}
.column-readout {
  position: absolute;
  left: 7px;
  bottom: 4px;
  display: grid;
  gap: 2px;
  width: max-content;
  max-width: min(240px, 45cqw);
  padding: 5px 9px;
  border: 1px solid var(--workspace-rule);
  border-radius: 4px;
  background: var(--workspace-solid, white);
  box-shadow: 0 2px 5px rgb(0 0 0 / 12%);
  color: var(--workspace-ink);
  font-family: var(--mono, monospace);
  font-variant-numeric: tabular-nums;
  line-height: 1.25;
}
.commission-scene { container-type: inline-size; }
.open-left .column-readout { right: 7px; left: auto; }
.open-below .column-readout { top: 4px; bottom: auto; }
.column-readout time { color: var(--workspace-muted); font-size: 11px; }
.column-readout strong { font-size: 14px; font-weight: 650; overflow-wrap: anywhere; }
</style>
