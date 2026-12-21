<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useDocumentVisibility, useIntersectionObserver, usePreferredReducedMotion } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import cloudImage from '@/assets/home-cumulus.webp'

const props = defineProps<{ dark: boolean }>()

const DaySkyScene = defineAsyncComponent(() => import('./DaySkyScene.vue'))
const RelayScene = defineAsyncComponent(() => import('./RelayScene.vue'))
const { t } = useI18n()
const host = ref<HTMLElement>()
const paused = ref(false)
const daylight = ref<{ time: number; x: number; y: number }>()
const dayMounted = ref(!props.dark)
const nightMounted = ref(props.dark)
watch(() => props.dark, dark => {
  if (dark) nightMounted.value = true
  else dayMounted.value = true
})
// Keep the outgoing canvas intact until it is fully covered by the next scene.
function releaseDay() { if (props.dark) dayMounted.value = false }
function releaseNight() { if (!props.dark) nightMounted.value = false }
const inView = ref(true)
const visibility = useDocumentVisibility()
const motion = usePreferredReducedMotion()
const reduced = computed(() => motion.value === 'reduce')
const running = computed(() => !paused.value && !reduced.value && inView.value && visibility.value === 'visible')
useIntersectionObserver(host, ([entry]) => { inView.value = entry?.isIntersecting ?? false })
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
        <div v-show="!dark" class="scene-layer day" :class="{ 'is-inactive': dark }" data-testid="home-day-sky">
          <img class="cloud distant" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <img class="cloud near" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <DaySkyScene v-if="dayMounted && !reduced" :paused="!running || dark" :resume="daylight" @suspend="daylight = $event" />
        </div>
      </Transition>
      <div class="bird-layer" :class="{ 'is-night': dark }">
        <div class="flock">
          <span v-for="bird in 5" :key="bird">
            <svg viewBox="0 0 48 24" fill="currentColor" focusable="false">
              <path d="M21 13 Q23 9 27 13 L25 17 L23 17 Z" />
              <g v-for="side in [1, -1]" :key="side" :transform="side === 1 ? undefined : 'translate(48 0) scale(-1 1)'">
                <g class="wing">
                  <path d="M23 12 Q29 6 36 9 L36 12 Q31 10 24 16 Z" />
                  <path class="tip" d="M35 8.8 Q41 8.8 48 13 Q41 11 35 11.9 Z" />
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
.scenery { overflow: hidden; }
.scene-layer { overflow: hidden; }
.bird-layer { position: absolute; inset: 0; z-index: 1; transition: opacity 720ms ease; }
.bird-layer.is-night { opacity: 0; }
.day { background: linear-gradient(155deg, #e9f6ff 0%, #b5ddff 53%, #6eace6 100%); }
.day::after { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg, rgb(243 250 255 / 90%), rgb(234 247 255 / 65%) 32%, transparent 70%); }
.night { background: #080d16; }
.night :deep(.relay-scene) { mask-image: linear-gradient(90deg, transparent, rgb(0 0 0 / 35%) 28%, black 56%); }
.cloud { position: absolute; max-width: none; height: auto; }
.distant { top: -5%; right: 17%; width: max(300px, 46%); opacity: .58; animation: distant-wind 92s ease-in-out -23s infinite alternate; }
.near { top: 19%; right: -9%; width: max(620px, 85%); animation: near-wind 64s ease-in-out -16s infinite alternate; }
.day:has(.day-sky-canvas.is-ready) .cloud { opacity: 0; transition: opacity 720ms ease; }
.is-paused .cloud, .day.is-inactive .cloud, .day:has(.day-sky-canvas.is-ready) .cloud { animation-play-state: paused; }
.flock { --flock-opacity: .82; position: absolute; z-index: 1; top: 24%; left: 70%; width: 112px; height: 54px; color: #2f516d; opacity: var(--flock-opacity); animation: flight 58s linear -12s infinite, updraft 29s ease-in-out -12s infinite; will-change: transform; }
.flock span {
  --bird-size: 25px;
  --wing-period: 3.8s;
  --wing-delay: -.42s;
  position: absolute;
  top: 0;
  left: 77px;
  width: var(--bird-size);
  aspect-ratio: 2;
  animation: glide calc(2.7 * var(--wing-period)) ease-in-out calc(4 * var(--wing-delay)) infinite;
}
.flock span:nth-child(2) { --bird-size: 19px; --wing-period: 3.2s; --wing-delay: -1.72s; top: 15px; left: 51px; }
.flock span:nth-child(3) { --bird-size: 15px; --wing-period: 4.1s; --wing-delay: -.13s; top: 25px; left: 29px; }
.flock span:nth-child(4) { --bird-size: 17px; --wing-period: 3.5s; --wing-delay: -2.3s; top: 33px; left: 70px; }
.flock span:nth-child(5) { --bird-size: 13px; --wing-period: 4.3s; --wing-delay: -.95s; top: 40px; left: 9px; }
.flock svg { display: block; width: 100%; overflow: visible; }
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
:is(.is-paused, .is-night) .flock, :is(.is-paused, .is-night) .flock :is(span, .wing, .tip) { animation-play-state: paused; }
.motion-toggle { position: absolute; right: var(--p-gutter); bottom: var(--p-space-16); z-index: 2; pointer-events: auto; background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); }
.atmosphere-enter-active { z-index: 1; transition: opacity 1400ms cubic-bezier(.22, .6, .3, 1); }
.atmosphere-enter-from { opacity: 0; }
.atmosphere-leave-active { z-index: 0; }
@keyframes distant-wind { from { transform: translate3d(1%, 0, 0); } to { transform: translate3d(-3%, .8%, 0); } }
@keyframes near-wind { from { transform: translate3d(1.5%, 0, 0); } to { transform: translate3d(-4%, -1%, 0); } }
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
  0%, 100% { transform: translate(0, 0) rotate(-3deg); }
  32% { transform: translate(-4px, -6px) rotate(5deg); }
  70% { transform: translate(3px, 4px) rotate(-6deg); }
}
@keyframes flight {
  0% { opacity: 0; translate: 36vw; }
  10%, 90% { opacity: var(--flock-opacity); }
  100% { opacity: 0; translate: -100vw; }
}
@keyframes updraft {
  0%, 100% { transform: translateY(12px) rotate(-3deg); }
  45% { transform: translateY(-20px) rotate(3deg); }
  68% { transform: translateY(-12px) rotate(.5deg); }
}
@media (max-width: 759px) {
  .day::after { background: linear-gradient(180deg, rgb(239 249 255 / 42%), rgb(230 244 255 / 72%) 46%, transparent 86%); }
  .distant { top: 1%; right: 14%; }
  .near { top: 31%; right: -58%; }
  .flock { --flock-opacity: .86; top: 17%; left: 56%; scale: .9; }
  .night :deep(.relay-scene) { mask-image: linear-gradient(180deg, transparent 12%, rgb(0 0 0 / 12%) 40%, black 85%); }
}
@media (prefers-reduced-motion: reduce) {
  .day:has(.day-sky-canvas.is-ready) .cloud { transition: none; }
  .cloud, .flock, .flock span, .wing, .tip { animation: none; }
  .wing { transform: rotate(-8deg); }
  .bird-layer, .atmosphere-enter-active, .atmosphere-leave-active { transition: none; }
}
</style>
