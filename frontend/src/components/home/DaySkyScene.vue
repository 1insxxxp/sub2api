<template>
  <canvas ref="canvas" class="day-sky-canvas" :class="{ 'is-ready': ready }" />
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  Data3DTexture, LinearFilter, Mesh, MirroredRepeatWrapping, OrthographicCamera,
  PlaneGeometry, RedFormat, Scene, ShaderMaterial, SRGBColorSpace, UnsignedByteType, Vector2, WebGLRenderer,
} from 'three'
import { cloudNoise, skyFragmentShader, skyResolution, skyVertexShader } from './daySky'

type DayFrame = { time: number; x: number; y: number }
const props = defineProps<{ paused?: boolean; resume?: DayFrame }>()
const emit = defineEmits<{ ready: []; unavailable: []; suspend: [frame: DayFrame] }>()
const canvas = ref<HTMLCanvasElement | null>(null)
const ready = ref(false)
let dispose: (() => void) | undefined
let syncPaused: (() => void) | undefined
watch(() => props.paused, () => syncPaused?.())

onMounted(() => {
  const element = canvas.value
  const host = element?.parentElement
  const hero = host?.closest('section') ?? host?.parentElement
  if (!element || !host || !hero || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

  let renderer: WebGLRenderer
  try {
    renderer = new WebGLRenderer({ canvas: element, alpha: false, antialias: false, powerPreference: 'low-power' })
  } catch {
    return
  }
  renderer.outputColorSpace = SRGBColorSpace
  const scene = new Scene()
  const camera = new OrthographicCamera(-1, 1, 1, -1, 0, 1)
  const geometry = new PlaneGeometry(2, 2)
  const noise = new Data3DTexture(cloudNoise(), 48, 48, 48)
  noise.format = RedFormat
  noise.type = UnsignedByteType
  noise.minFilter = noise.magFilter = LinearFilter
  noise.wrapS = noise.wrapT = noise.wrapR = MirroredRepeatWrapping
  noise.unpackAlignment = 1
  noise.needsUpdate = true
  const pointer = new Vector2(props.resume?.x, props.resume?.y)
  const target = new Vector2()
  const material = new ShaderMaterial({
    uniforms: { uNoise: { value: noise }, uTime: { value: props.resume?.time ?? 0 }, uAspect: { value: 1 }, uPointer: { value: pointer } },
    vertexShader: skyVertexShader,
    fragmentShader: skyFragmentShader,
    depthTest: false,
    depthWrite: false,
  })
  scene.add(new Mesh(geometry, material))

  let frame = 0
  const interval = 1 / 30
  let last: number | undefined
  let pendingTime = 0
  let sinceDraw = 0
  let failed = false
  let released = false
  const stop = () => {
    cancelAnimationFrame(frame)
    frame = 0
    last = undefined
    pendingTime = sinceDraw = 0
  }
  const draw = () => {
    try {
      renderer.render(scene, camera)
      if (!ready.value) emit('ready')
      ready.value = true
    } catch {
      failed = true
      ready.value = false
      emit('unavailable')
      stop()
    }
  }
  const tick = (now: number) => {
    if (props.paused || failed || released) { stop(); return }
    const delta = Math.min((now - (last ?? now)) / 1000, 0.1)
    last = now
    pendingTime += delta
    sinceDraw += delta

    // Keep the frame grid stable even when rAF timestamps are rounded just below a deadline.
    const steps = Math.floor((pendingTime + 0.0005) / interval)
    if (steps > 0) {
      pendingTime -= steps * interval
      material.uniforms.uTime.value += sinceDraw
      pointer.lerp(target, 1 - Math.exp(-sinceDraw * 2.8))
      sinceDraw = 0
      draw()
    }
    if (!failed) frame = requestAnimationFrame(tick)
  }
  syncPaused = () => {
    stop()
    if (!props.paused && !failed && !released) frame = requestAnimationFrame(tick)
  }
  const resize = () => {
    if (released || failed) return
    const { width, height } = host.getBoundingClientRect()
    if (!width || !height) return
    const size = skyResolution(width, height, window.devicePixelRatio || 1)
    renderer.setSize(size.width, size.height, false)
    material.uniforms.uAspect.value = width / height
    draw()
  }
  const move = (event: Event) => {
    if (props.paused || failed) return
    const point = event as PointerEvent
    if (point.pointerType === 'touch') return
    const bounds = hero.getBoundingClientRect()
    if (!bounds.width || !bounds.height) return
    target.set((point.clientX - bounds.left) / bounds.width * 2 - 1, -((point.clientY - bounds.top) / bounds.height * 2 - 1))
  }
  const reset = () => target.set(0, 0)
  const lost = (event: Event) => {
    event.preventDefault()
    failed = true
    ready.value = false
    emit('unavailable')
    stop()
  }
  const restored = () => {
    if (released) return
    // Three rebuilds the WebGL state before this listener runs. Reapply the current size and pause preference.
    failed = false
    resize()
    syncPaused?.()
  }
  const finePointer = window.matchMedia('(hover: hover) and (pointer: fine)').matches
  const observer = new ResizeObserver(resize)
  dispose = () => {
    // Preserve only the displayed frame, never the GPU resources or time spent at night.
    emit('suspend', { time: material.uniforms.uTime.value, x: pointer.x, y: pointer.y })
    released = true
    stop()
    syncPaused = undefined
    observer.disconnect()
    hero.removeEventListener('pointermove', move)
    hero.removeEventListener('pointerleave', reset)
    element.removeEventListener('webglcontextlost', lost)
    element.removeEventListener('webglcontextrestored', restored)
    geometry.dispose()
    material.dispose()
    noise.dispose()
    renderer.dispose()
    renderer.forceContextLoss()
  }
  element.addEventListener('webglcontextlost', lost)
  element.addEventListener('webglcontextrestored', restored)
  if (finePointer) {
    hero.addEventListener('pointermove', move, { passive: true })
    hero.addEventListener('pointerleave', reset)
  }
  observer.observe(host)
  resize()
  syncPaused()
})

onBeforeUnmount(() => dispose?.())
</script>

<style scoped>
.day-sky-canvas {
  position: absolute;
  inset: 0;
  z-index: 4;
  display: block;
  width: 100%;
  height: 100%;
  opacity: 0;
  transition: opacity 720ms ease;
}
.day-sky-canvas.is-ready { opacity: 1; }
@media (prefers-reduced-motion: reduce) {
  .day-sky-canvas { transition: none; }
}
</style>
