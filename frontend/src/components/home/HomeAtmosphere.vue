<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDocumentVisibility, useIntersectionObserver, usePreferredReducedMotion, useResizeObserver } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import cloudImage from '@/assets/passion-atmosphere.svg'
import { cloudDriftFrames, cloudDrifts } from './cloudMotion'
import { flightFrames, flock } from './skyFlight'

const props = defineProps<{ dark: boolean }>()

const DaySkyScene = defineAsyncComponent(() => import('./DaySkyScene.vue'))
const RelayScene = defineAsyncComponent(() => import('./RelayScene.vue'))
const { t } = useI18n()
const host = ref<HTMLElement>()
const paused = ref(false)
const daylight = ref<{ time: number; x: number; y: number }>()
const dayMounted = ref(!props.dark)
const daySceneReady = ref(false)
const nightMounted = ref(props.dark)
watch(() => props.dark, dark => {
  if (dark) nightMounted.value = true
  else dayMounted.value = true
})
// Keep the outgoing canvas intact until it is fully covered by the next scene.
function releaseDay() {
  if (!props.dark) return
  dayMounted.value = false
  daySceneReady.value = false
}
function releaseNight() { if (!props.dark) nightMounted.value = false }
function handleDaySceneReady() {
  clouds.splice(0).forEach(cloud => cloud.cancel())
  daySceneReady.value = true
}
function handleDaySceneUnavailable() {
  daySceneReady.value = false
  syncDayMotion()
}
const inView = ref(true)
const visibility = useDocumentVisibility()
const motion = usePreferredReducedMotion()
const reduced = computed(() => motion.value === 'reduce')
const running = computed(() => !paused.value && !reduced.value && inView.value && visibility.value === 'visible')
useIntersectionObserver(host, ([entry]) => { inView.value = entry?.isIntersecting ?? false })

const flightLayer = ref<HTMLDivElement>()
const tracks: Animation[] = []
const clouds: Animation[] = []
function stopDayMotion() {
  tracks.splice(0).forEach(track => track.cancel())
  clouds.splice(0).forEach(cloud => cloud.cancel())
}
function layoutFlight() {
  const layer = flightLayer.value
  if (!layer || reduced.value || !layer.animate || (props.dark && !tracks.length)) return
  const { width, height } = layer.getBoundingClientRect()
  if (!width || !height) return
  const titleTop = layer.closest('section')?.querySelector('h1')?.getBoundingClientRect().top
  const clearance = titleTop === undefined ? height / 3 : titleTop - layer.getBoundingClientRect().top
  layer.querySelectorAll('span').forEach((node, index) => {
    const frames = flightFrames(width, height, flock[index], clearance)
    const track = tracks[index]
    if (track) {
      // Resizing changes the path, never the clock or the user's pause preference.
      const effect = track.effect as KeyframeEffect
      effect.setKeyframes(frames)
      return
    }
    const motion = node.animate(frames, {
      duration: 62_000 + flock[index].phase * 4_000,
      iterations: Infinity,
      delay: -6_000 - flock[index].phase * 5_000,
    })
    if (!running.value || props.dark) motion.pause()
    tracks.push(motion)
  })
}
function syncDayMotion() {
  if (reduced.value) {
    daySceneReady.value = false
    return stopDayMotion()
  }
  const cloudLayers = host.value?.querySelectorAll<HTMLElement>('.distant, .near')
  if (!props.dark && !clouds.length && cloudLayers?.length === cloudDrifts.length
    && [...cloudLayers].every(cloud => typeof cloud.animate === 'function')) {
    cloudLayers.forEach((cloud, index) => {
      clouds.push(cloud.animate(cloudDriftFrames(cloudDrifts[index]), {
        duration: cloudDrifts[index].duration,
        delay: cloudDrifts[index].delay,
        iterations: Infinity,
        easing: 'linear',
      }))
    })
  }
  if (!tracks.length) layoutFlight()
  for (const track of [...tracks, ...clouds]) {
    if (running.value && !props.dark) track.play()
    else track.pause()
  }
}
useResizeObserver(flightLayer, layoutFlight)
onMounted(syncDayMotion)
watch([running, reduced, () => props.dark], syncDayMotion, { flush: 'post' })
onBeforeUnmount(stopDayMotion)
</script>

<template>
  <div ref="host" class="home-atmosphere" :class="{ 'is-paused': !running }" :data-running="running">
    <div class="scenery" aria-hidden="true">
      <Transition name="atmosphere" :duration="reduced ? 0 : 1400" @after-leave="releaseNight">
        <div v-show="dark" class="scene-layer night" data-testid="home-night-sky">
          <RelayScene v-if="nightMounted" :paused="!running || !dark" :dark="true" />
        </div>
      </Transition>
      <Transition name="atmosphere" :duration="reduced ? 0 : 1400" @after-leave="releaseDay">
        <div v-show="!dark" class="scene-layer day" :class="{ 'is-rendered': daySceneReady }" data-testid="home-day-sky">
          <DaySkyScene v-if="dayMounted && !reduced" :paused="!running || dark" :resume="daylight"
            @ready="handleDaySceneReady" @unavailable="handleDaySceneUnavailable" @suspend="daylight = $event" />
          <img class="cloud distant" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <img class="cloud near" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <div class="solar-wash" />
        </div>
      </Transition>
      <div class="bird-layer" :class="{ 'is-night': dark }">
        <div ref="flightLayer" class="flock">
          <span v-for="bird in flock" :key="bird.x" :style="{
            '--bird-size': `${bird.size}px`, '--wing-period': `${bird.period}s`, '--wing-delay': `-${bird.phase}s`,
            '--rest-x': `${bird.x}px`, '--rest-y': `${bird.y}px`,
          }">
            <svg viewBox="0 0 48 24" fill="currentColor" focusable="false">
              <path d="M19 14 Q22 10 25 12 L29 17 L25 16 Q22 17 21 14 Z" />
              <g v-for="side in [1, -1]" :key="side" :transform="side === 1 ? undefined : 'translate(48 0) scale(-1 1)'">
                <g class="wing">
                  <path d="M23 13 Q30 6 36 9 L36 11.5 Q31 10 24 15.5 Z" />
                  <path class="tip" d="M35 8.7 Q40 9 48 14 Q41 11.5 35 11.4 Z" />
                </g>
              </g>
            </svg>
          </span>
        </div>
      </div>
    </div>
    <PIconButton v-if="!reduced" class="motion-toggle" :icon="paused ? 'play' : 'pause'"
      :label="t(paused ? 'home.entry.resumeAnimation' : 'home.entry.pauseAnimation')"
      :aria-pressed="paused" @click="paused = !paused" />
  </div>
</template>

<style scoped>
.home-atmosphere, .scenery, .scene-layer { position: absolute; inset: 0; pointer-events: none; }
.home-atmosphere { z-index: 0; isolation: isolate; }
.scenery { overflow: hidden; }
.scene-layer { overflow: hidden; }
.bird-layer { position: absolute; inset: 0; z-index: 5; transition: opacity 720ms ease; }
.bird-layer.is-night { opacity: 0; }
.day { container-type: size; background: linear-gradient(180deg, #65b5f1, #def2ff 85%); }
.day.is-rendered .cloud { opacity: 0; transition: opacity 900ms ease; }
.day::after { content: ''; position: absolute; inset: 0; background: linear-gradient(95deg, rgb(245 251 255 / 94%), rgb(232 246 255 / 74%) 29%, transparent 68%); pointer-events: none; }
.night { background: #080d16; }
.night :deep(.relay-scene) { mask-image: linear-gradient(90deg, transparent, rgb(0 0 0 / 35%) 28%, black 56%); }
.cloud { position: absolute; z-index: 1; max-width: none; height: auto; user-select: none; pointer-events: none; will-change: transform, opacity; }
.distant { top: 30%; right: 24%; width: 46%; opacity: .43; scale: -1 .72; filter: blur(.15px); }
.near { top: 23%; right: -13%; width: max(87%, 128cqh); z-index: 3; }
.solar-wash {
  position: absolute;
  inset: -20%;
  z-index: 0;
  pointer-events: none;
  background: radial-gradient(circle at 78% 22%, rgb(255 255 255 / 52%) 0, rgb(255 255 255 / 18%) 18%, transparent 39%),
    radial-gradient(ellipse at 55% 63%, rgb(255 255 255 / 12%), transparent 54%);
  opacity: .8;
  animation: solar-breathe 18s ease-in-out infinite;
  will-change: opacity, transform;
}
.flock { position: absolute; inset: 0; color: #274865; opacity: .8; }
.flock span {
  position: absolute;
  inset: 0 auto auto 0;
  width: var(--bird-size);
  aspect-ratio: 2;
  transform: translate(calc(68vw + var(--rest-x)), calc(19svh + var(--rest-y)));
}
.flock svg { display: block; width: 100%; overflow: visible; animation: glide var(--wing-period) ease-in-out var(--wing-delay) infinite; }
.wing, .tip {
  transform-box: view-box;
  transform-origin: 50% 58%;
  animation: wing var(--wing-period) ease-in-out var(--wing-delay) infinite;
}
.tip {
  transform-origin: 74% 43%;
  animation-name: flex;
  animation-delay: calc(var(--wing-delay) + 85ms);
}
:is(.is-paused, .is-night) .flock :is(svg, .wing, .tip) { animation-play-state: paused; }
:is(.is-paused) .solar-wash { animation-play-state: paused; }
.motion-toggle { position: absolute; right: var(--p-gutter); bottom: var(--p-space-16); z-index: 6; pointer-events: auto; background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); }
.atmosphere-enter-active { z-index: 1; transition: opacity 1400ms cubic-bezier(.22, .6, .3, 1); }
.atmosphere-enter-from { opacity: 0; }
.atmosphere-leave-active { z-index: 0; }
/* Two strokes followed by a long glide. The outer feathers flex just after each stroke. */
@keyframes wing {
  0%, 20%, 41%, 100% { transform: rotate(-21deg); }
  8% { transform: rotate(25deg); }
  29% { transform: rotate(18deg); }
  58% { transform: rotate(-3deg); }
  82% { transform: rotate(-7deg); }
}
@keyframes flex {
  0%, 20%, 41%, 100% { transform: rotate(-9deg); }
  9%, 30% { transform: rotate(17deg); }
  61% { transform: rotate(-3deg); }
  84% { transform: rotate(2deg); }
}
@keyframes glide {
  0%, 100% { transform: translateY(1px); }
  12% { transform: translateY(-1px); }
  23% { transform: translateY(0); }
  36% { transform: translateY(-2px); }
  68% { transform: translateY(-1px); }
}
@keyframes solar-breathe {
  0%, 100% { opacity: .7; transform: scale(1) translate3d(0, 0, 0); }
  50% { opacity: .86; transform: scale(1.025) translate3d(-.4%, .25%, 0); }
}
@media (min-width: 760px) and (max-aspect-ratio: 1/1) {
  .near { top: 36%; right: -32%; width: 138%; }
  .distant { top: 33%; right: 3%; width: 58%; }
}
@media (max-width: 759px) {
  .day::after { background: linear-gradient(180deg, rgb(239 249 255 / 24%), rgb(230 244 255 / 79%) 46%, rgb(230 244 255 / 52%) 58%, transparent 80%); }
  .distant { top: 17%; right: 39%; width: 82%; }
  .near { top: 52%; right: -36%; width: max(156%, 83cqh); }
  .flock span { transform: translate(calc(50vw + var(--rest-x)), calc(15svh + var(--rest-y))) scale(.75); }
  .night :deep(.relay-scene) { mask-image: linear-gradient(180deg, transparent 12%, rgb(0 0 0 / 12%) 40%, black 85%); }
}
@media (prefers-reduced-motion: reduce) {
  .cloud, .flock svg, .wing, .tip, .solar-wash { animation: none; }
  .wing { transform: rotate(-8deg); }
  .cloud, .bird-layer, .atmosphere-enter-active, .atmosphere-leave-active { transition: none; }
}
</style>
