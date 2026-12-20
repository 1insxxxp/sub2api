<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue'
import { useDocumentVisibility, useIntersectionObserver, usePreferredReducedMotion } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import cloudImage from '@/assets/home-cumulus.webp'

defineProps<{ dark: boolean }>()

const DaySkyScene = defineAsyncComponent(() => import('./DaySkyScene.vue'))
const RelayScene = defineAsyncComponent(() => import('./RelayScene.vue'))
const { t } = useI18n()
const host = ref<HTMLElement>()
const paused = ref(false)
const daylight = ref<{ time: number; x: number; y: number }>()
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
      <Transition name="atmosphere" :duration="reduced ? 0 : 1100">
        <div v-if="dark" key="night" class="scene-layer night" data-testid="home-night-sky">
          <RelayScene :paused="!running" :dark="true" />
          <img class="transition-cloud" :src="cloudImage" alt="" width="1380" height="920" />
        </div>
        <div v-else key="day" class="scene-layer day" data-testid="home-day-sky">
          <img class="cloud distant" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <img class="cloud near" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <DaySkyScene v-if="!reduced" :paused="!running" :resume="daylight" @suspend="daylight = $event" />
        </div>
      </Transition>
      <div class="bird-layer" :class="{ 'is-night': dark }">
        <div class="flock"><span /><span /><span /><span /><span /></div>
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
.bird-layer { position: absolute; inset: 0; z-index: 1; transition: opacity 720ms ease; }
.bird-layer.is-night { opacity: 0; }
.day { background: linear-gradient(155deg, #e9f6ff 0%, #b5ddff 53%, #6eace6 100%); }
.day::after { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg, rgb(243 250 255 / 90%), rgb(234 247 255 / 65%) 32%, transparent 70%); }
.night { background: #080d16; }
.night :deep(.relay-scene) { mask-image: linear-gradient(90deg, transparent, rgb(0 0 0 / 35%) 28%, black 56%); }
.cloud { position: absolute; max-width: none; height: auto; }
.distant { top: -5%; right: 17%; width: max(300px, 46%); opacity: .58; }
.near { top: 19%; right: -9%; width: max(620px, 85%); }
.day:has(.day-sky-canvas.is-ready) .cloud { opacity: 0; transition: opacity 720ms ease; }
.flock { --flock-opacity: .82; position: absolute; z-index: 1; top: 24%; left: 70%; width: 112px; height: 54px; color: #2f516d; opacity: var(--flock-opacity); animation: flight 58s linear -12s infinite, updraft 29s ease-in-out -12s infinite; will-change: transform; }
.flock span { --bird-size: 23px; --wing-period: 2.7s; --wing-delay: -.42s; position: absolute; top: 0; left: 77px; width: var(--bird-size); height: 8px; animation: glide calc(3 * var(--wing-period)) ease-in-out calc(4 * var(--wing-delay)) infinite; }
.flock span:nth-child(2) { --bird-size: 17px; --wing-period: 2.5s; --wing-delay: -.82s; top: 15px; left: 51px; }
.flock span:nth-child(3) { --bird-size: 13px; --wing-period: 3.1s; --wing-delay: -.13s; top: 25px; left: 29px; }
.flock span:nth-child(4) { --bird-size: 15px; --wing-period: 2.9s; --wing-delay: -1.3s; top: 33px; left: 70px; }
.flock span:nth-child(5) { --bird-size: 11px; --wing-period: 3.3s; --wing-delay: -1.8s; top: 40px; left: 9px; }
.flock span::before, .flock span::after { position: absolute; top: 1px; width: 52%; height: 65%; border-top: 1.6px solid currentColor; border-radius: 80% 80% 0 0; content: ''; animation: wing var(--wing-period) ease-in-out var(--wing-delay) infinite; }
.flock span::before { --wing-up: 26deg; --wing-down: -32deg; left: 0; transform-origin: right 58%; }
.flock span::after { --wing-up: -26deg; --wing-down: 32deg; right: 0; transform-origin: left 58%; }
:is(.is-paused, .is-night) .flock, :is(.is-paused, .is-night) .flock span,
:is(.is-paused, .is-night) .flock span::before, :is(.is-paused, .is-night) .flock span::after { animation-play-state: paused; }
.motion-toggle { position: absolute; right: var(--p-gutter); bottom: var(--p-space-16); z-index: 2; pointer-events: auto; background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); }
.transition-cloud { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: 0; }
.atmosphere-enter-active { z-index: 1; transition: opacity 1100ms cubic-bezier(.22, .6, .3, 1); }
.atmosphere-leave-active { transition: opacity 1100ms ease-in-out; }
.atmosphere-enter-from, .atmosphere-leave-to { opacity: 0; }
.night.atmosphere-enter-active .transition-cloud { animation: cloud-reveal 1100ms ease-out both; }
@keyframes cloud-reveal { 0% { opacity: .6; } 35% { opacity: .25; } 100% { opacity: 0; transform: translateY(-2%) scale(1.025); } }
@keyframes wing {
  0%, 24%, 48%, 100% { transform: rotate(var(--wing-up)); }
  10%, 35% { transform: rotate(var(--wing-down)) scaleX(.85); }
  63% { transform: rotate(calc(var(--wing-up) * .28)) scaleY(.85); }
  88% { transform: rotate(calc(var(--wing-up) * .36)) scaleY(.9); }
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
  .flock { --flock-opacity: .8; top: 16%; left: 60%; scale: .85; }
  .night :deep(.relay-scene) { mask-image: linear-gradient(180deg, transparent 12%, rgb(0 0 0 / 12%) 40%, black 85%); }
}
@media (prefers-reduced-motion: reduce) {
  .day:has(.day-sky-canvas.is-ready) .cloud { transition: none; }
  .flock, .flock span, .flock span::before, .flock span::after { animation: none; }
  .flock span::before { transform: rotate(19deg); }
  .flock span::after { transform: rotate(-19deg); }
  .bird-layer, .atmosphere-enter-active, .atmosphere-leave-active { transition: none; }
  .night.atmosphere-enter-active .transition-cloud { animation: none; }
}
</style>
