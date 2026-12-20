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
      <Transition name="atmosphere" :duration="reduced ? 0 : 680">
        <div v-if="dark" key="night" class="scene-layer night" data-testid="home-night-sky">
          <RelayScene :paused="!running" :dark="true" />
          <img class="transition-cloud" :src="cloudImage" alt="" width="1380" height="920" />
        </div>
        <div v-else key="day" class="scene-layer day" data-testid="home-day-sky">
          <img class="cloud distant" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <img class="cloud near" :src="cloudImage" alt="" width="1380" height="920" decoding="async" draggable="false" />
          <DaySkyScene v-if="!reduced" :paused="!running" />
          <div class="flock"><span /><span /><span /></div>
        </div>
      </Transition>
    </div>
    <PIconButton v-if="!reduced" class="motion-toggle" :icon="paused ? 'play' : 'pause'"
      :label="t(paused ? 'home.entry.resumeAnimation' : 'home.entry.pauseAnimation')"
      :aria-pressed="paused" @click="paused = !paused" />
  </div>
</template>

<style scoped>
.home-atmosphere, .scenery, .scene-layer { position: absolute; inset: 0; pointer-events: none; }
.scenery { overflow: hidden; }
.day { background: linear-gradient(155deg, #e9f6ff 0%, #b5ddff 53%, #6eace6 100%); }
.day::after { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg, rgb(243 250 255 / 92%), rgb(234 247 255 / 68%) 32%, transparent 72%); }
.night { background: #080d16; }
.night :deep(.relay-scene) { mask-image: linear-gradient(90deg, transparent, rgb(0 0 0 / 35%) 28%, black 56%); }
.cloud { position: absolute; max-width: none; height: auto; }
.distant { top: -5%; right: 17%; width: max(300px, 46%); opacity: .58; }
.near { top: 19%; right: -9%; width: max(620px, 85%); }
.day:has(.day-sky-canvas.is-ready) .cloud { visibility: hidden; }
.flock { --flock-opacity: .7; position: absolute; z-index: 1; top: 28%; left: 73%; width: 80px; height: 34px; color: #385c7a; opacity: var(--flock-opacity); animation: flight 24s linear -6s infinite; }
.flock span { --bird-size: 19px; --wing-period: 1.16s; --wing-delay: -.42s; position: absolute; top: 0; left: 50px; width: var(--bird-size); height: 8px; }
.flock span:nth-child(2) { --bird-size: 15px; --wing-period: 1.03s; --wing-delay: -.82s; top: 13px; left: 25px; }
.flock span:nth-child(3) { --bird-size: 12px; --wing-period: 1.31s; --wing-delay: -.13s; top: 22px; left: 4px; }
.flock span::before, .flock span::after { position: absolute; top: 0; width: 54%; height: 100%; border-top: 1.4px solid currentColor; border-radius: 70% 65% 0 0; content: ''; animation: wing var(--wing-period) ease-in-out var(--wing-delay) infinite; }
.flock span::before { --wing-up: 34deg; --wing-down: -29deg; left: 0; transform-origin: right 45%; }
.flock span::after { --wing-up: -34deg; --wing-down: 29deg; right: 0; transform-origin: left 45%; }
.is-paused .flock, .is-paused .flock span::before, .is-paused .flock span::after { animation-play-state: paused; }
.motion-toggle { position: absolute; right: var(--p-gutter); bottom: var(--p-space-16); z-index: 2; pointer-events: auto; background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); }
.transition-cloud { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: 0; }
.atmosphere-enter-active { z-index: 1; transition: opacity 680ms ease-in-out; }
.atmosphere-leave-active { transition: opacity 680ms step-end; }
.atmosphere-enter-from, .atmosphere-leave-to { opacity: 0; }
.night.atmosphere-enter-active .transition-cloud { animation: cloud-reveal 680ms ease-out both; }
@keyframes cloud-reveal { 0% { opacity: .7; } 100% { opacity: 0; transform: translateY(-3%) scale(1.04); } }
@keyframes wing { 0%, 65%, 100% { transform: rotate(var(--wing-up)); } 34% { transform: rotate(var(--wing-down)) scaleX(.86); } }
@keyframes flight { 0% { opacity: 0; transform: translate(11vw, 10px); } 18%, 82% { opacity: var(--flock-opacity); } 100% { opacity: 0; transform: translate(-7vw, -32px); } }
@media (max-width: 759px) {
  .day::after { background: linear-gradient(180deg, rgb(239 249 255 / 90%), rgb(230 244 255 / 74%) 48%, transparent 90%); }
  .distant { top: 1%; right: 14%; }
  .near { top: 31%; right: -58%; }
  .flock { --flock-opacity: .8; top: 16%; left: 60%; scale: .9; }
  .night :deep(.relay-scene) { mask-image: linear-gradient(180deg, transparent 12%, rgb(0 0 0 / 12%) 40%, black 85%); }
}
@media (prefers-reduced-motion: reduce) {
  .flock, .flock span::before, .flock span::after { animation: none; }
  .flock span::before { transform: rotate(19deg); }
  .flock span::after { transform: rotate(-19deg); }
  .atmosphere-enter-active, .atmosphere-leave-active { transition: none; }
  .night.atmosphere-enter-active .transition-cloud { animation: none; }
}
</style>
