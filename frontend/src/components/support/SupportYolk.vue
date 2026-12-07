<script setup lang="ts">
import type { SupportGesture } from './useSupportDock'

defineProps<{
  motion: 'free' | 'resting' | 'walking'
  side: string
  pressed: boolean
  held?: boolean
  reaction?: 'wave' | 'wink' | 'nod' | 'tilt'
  ambient?: SupportGesture
  attentive?: boolean
}>()
</script>

<template>
  <span
    class="mascot"
    :class="[
      `mascot-${motion}`, `mascot-${side}`, reaction && `mascot-${reaction}`,
      ambient && !pressed && !held && !attentive && `mascot-ambient-${ambient}`,
      { 'mascot-pressed': pressed, 'mascot-held': held, 'mascot-attentive': attentive },
    ]"
    aria-hidden="true"
  >
    <span class="mascot-pat">
      <span class="egg">
        <span class="yolk">
          <span class="face"><i /><i /></span>
          <span class="hand hand-left" /><span class="hand hand-right" />
        </span>
        <span class="feet"><i /><i /></span>
        <span class="music-notes"><i>&#9834;</i><i>&#9835;</i></span>
        <span class="play-ball" />
      </span>
    </span>
  </span>
</template>

<style scoped>
.mascot { position: relative; display: block; width: 46px; height: 42px; }
.mascot::before {
  content: '';
  position: absolute;
  bottom: 0;
  left: 7px;
  width: 32px;
  height: 4px;
  border-radius: 50%;
  background: #663b2029;
  opacity: 0;
  transition: transform 100ms ease-out, opacity 100ms ease-out;
}
.mascot-pat { display: block; height: 100%; transform-origin: 50% 85%; transition: transform 140ms ease-out; }
.egg {
  position: relative;
  display: block;
  width: 46px;
  height: 38px;
  border: 1px solid #d5bd9466;
  border-radius: 57% 43% 38% 49% / 63% 55% 42% 33%;
  background: linear-gradient(160deg, #fff 43%, #fff8e9 74%, #eadcc5);
  box-shadow: inset 0 -2px 0 #dccba85c, 0 2px 5px #3c23152e;
  transform-origin: 50% 85%;
  transition: transform 260ms ease-out;
}
.yolk {
  position: absolute;
  inset: 3px 6px 6px 7px;
  border-radius: 52% 49% 44% 46% / 62% 61% 40% 42%;
  background: radial-gradient(ellipse at 32% 18%, #fff1a7, #ffdb5b 27%, #ffbf35 60%, #f39925);
  box-shadow: inset 0 -2px 1px #d57b272e, 0 2px 2px #c3892f40;
  transform-origin: 50% 90%;
  animation: yolk-breathe 5.2s ease-in-out infinite;
}
.yolk::before {
  content: '';
  position: absolute;
  top: 4px;
  left: 7px;
  width: 7px;
  height: 3px;
  border-radius: 50%;
  background: #fff7c5;
  transform: rotate(-24deg);
}
.face { position: absolute; inset: 12px 8px auto; display: flex; justify-content: center; gap: 7px; transition: transform 160ms ease-out; }
.face i { width: 3px; height: 4px; border-radius: 50%; background: #663b20; animation: yolk-blink 5.2s linear infinite; }
.face::after {
  content: '';
  position: absolute;
  top: 3px;
  left: calc(50% - 2px);
  width: 4px;
  height: 3px;
  border-bottom: 1.5px solid #663b20;
  border-radius: 0 0 50% 50%;
}
.hand { position: absolute; top: 19px; width: 9px; height: 5px; border: 1px solid #d8953759; border-top: 0; border-radius: 50%; background: #ffd05a; transition: transform 260ms ease-out; }
.hand-left { --hand-rest: 25deg; --hand-lift: -32deg; left: -4px; transform: rotate(var(--hand-rest)); transform-origin: right center; }
.hand-right { --hand-rest: -25deg; --hand-lift: 32deg; right: -4px; transform: rotate(var(--hand-rest)); transform-origin: left center; }
.feet { position: absolute; bottom: -3px; left: 14px; display: flex; gap: 6px; }
.feet i { width: 6px; height: 5px; border-radius: 40% 40% 50% 50%; background: #f4b446; transform-origin: center top; }
.mascot-walking .egg { animation: yolk-stroll 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i { animation: yolk-step 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i:last-child { animation-direction: alternate-reverse; }
.mascot-walking .face { transform: translateX(calc(1.5px * var(--support-walk-direction, 1))); }
.mascot-walking .hand { animation: yolk-step 520ms ease-in-out infinite alternate; }
.mascot-walking .hand-right { animation-direction: alternate-reverse; }
.mascot-resting .egg { transform: translateY(2px); }
.mascot-resting .yolk { animation-duration: 6.5s; }
.mascot-resting .face { inset-inline: 5px; }
.mascot-resting .feet { opacity: 0; }
.mascot-attentive:not(.mascot-pressed):not(.mascot-held) .egg { transform: translateY(-.5px) rotate(-2deg); }
.mascot-attentive:not(.mascot-walking):not(.mascot-pressed):not(.mascot-held) .face { transform: translateX(1px); }
.mascot-ambient-peek.mascot-left { --peek-direction: 1; }
.mascot-ambient-peek .yolk { animation: yolk-peek 1500ms ease-in-out; }
.mascot-ambient-stretch .yolk { animation: yolk-stretch 1700ms ease-in-out; }
.mascot-ambient-stretch .hand { animation: yolk-reach 1700ms ease-in-out; }
.mascot-ambient-rub .hand-right { animation: yolk-rub 1500ms ease-in-out; }
.mascot-ambient-rub .face i:last-child { animation: yolk-squint 1500ms ease-in-out; }
.mascot-ambient-swing .yolk { animation: yolk-sway 1600ms ease-in-out; }
.mascot-ambient-swing .feet i { animation: yolk-dangle 1600ms ease-in-out; }
.mascot-ambient-swing .feet i:last-child { --swing-direction: -1; }
.mascot-ambient-swing.mascot-resting .feet { animation: yolk-show-feet 1600ms ease-in-out; }
.mascot-ambient-salute .hand-right { animation: yolk-salute 1200ms ease-in-out; }
.music-notes i, .play-ball { position: absolute; pointer-events: none; opacity: 0; }
.music-notes i { top: 5px; right: 4px; font: bold 10px/1 system-ui, sans-serif; color: #966046; }
.music-notes i + i { right: 9px; color: #2e7b74; }
.mascot-ambient-sing .music-notes i { animation: yolk-note 1350ms ease-out; }
.mascot-ambient-sing .music-notes i + i { animation-delay: 440ms; }
.mascot-ambient-sing .face { animation: yolk-hum 1850ms ease-in-out; }
.mascot-ambient-sing .face::after { background: #663b20; border-radius: 50%; }
.mascot-ambient-dance .egg { animation: yolk-dance 1800ms ease-in-out; }
.mascot-ambient-dance .hand, .mascot-ambient-dance .feet i { animation: yolk-two-step 1800ms ease-in-out; }
.mascot-ambient-dance .hand-left { --dance-a: 35deg; --dance-b: 3deg; }
.mascot-ambient-dance .hand-right { --dance-a: -35deg; --dance-b: -3deg; }
.mascot-ambient-dance .feet i:first-child { --dance-a: 14deg; --dance-b: -14deg; }
.mascot-ambient-dance .feet i:last-child { --dance-a: -14deg; --dance-b: 14deg; }
.mascot-ambient-dance.mascot-resting .feet { animation: yolk-show-feet 1800ms ease-in-out; }
.play-ball {
  right: 1px; top: 17px; width: 7px; height: 7px; border-radius: 50%;
  background: linear-gradient(130deg, #a5e3d3 25%, #478e85 26% 48%, #f9dfa2 50% 68%, #478e85 70%);
  box-shadow: inset 0 0 0 1px #365b555e;
}
.mascot-ambient-play .play-ball { animation: yolk-toss 1700ms linear; }
.mascot-ambient-play .hand-right { animation: yolk-palm 650ms ease-in-out; }
.mascot-ambient-play .hand-left { animation: yolk-palm 650ms 950ms ease-in-out; }
.mascot-pressed .mascot-pat { animation: yolk-pat 900ms cubic-bezier(.3, 0, .3, 1); }
.mascot-pressed::before { animation: yolk-shadow 900ms cubic-bezier(.3, 0, .3, 1); }
.mascot-pressed.mascot-wave .hand-right { animation: yolk-wave 900ms ease-in-out; }
.mascot-pressed.mascot-wink .face i:last-child { animation: yolk-wink 900ms ease-in-out; }
.mascot-pressed.mascot-nod .egg { animation: yolk-nod 900ms ease-in-out; }
.mascot-pressed.mascot-tilt .egg { animation: yolk-tilt 900ms ease-in-out; }
.mascot-pressed .feet i { animation: yolk-kick 900ms ease-out; }
.mascot-pressed .feet i:last-child { --kick-direction: -1; }
.mascot-pressed .yolk, .mascot-held .yolk { animation: none; }
.mascot-pressed .face::after { background: #b65d29; border-radius: 30% 30% 50% 50%; }
.mascot-held .mascot-pat { animation: none; transform: translateY(1px) scale(1.06, .94); transition-duration: 90ms; }
.mascot-held::before { animation: none; opacity: .45; transform: scaleX(1.06); }
.mascot-held .hand { transform: rotate(calc(var(--hand-rest) * .7)); }
.mascot-held .face i { animation: none; transform: scaleY(.55); }
@keyframes yolk-step {
  from { transform: rotate(-18deg); }
  to { transform: rotate(18deg); }
}
@keyframes yolk-stroll {
  from { transform: translateY(.5px) rotate(-2deg); }
  to { transform: translateY(-1px) rotate(2deg); }
}
/* Each ambient pose settles back to the underlying transform at both ends. */
@keyframes yolk-peek {
  34%, 65% { transform: translateX(calc(3px * var(--peek-direction, -1))) rotate(calc(7deg * var(--peek-direction, -1))); }
}
@keyframes yolk-stretch {
  15% { transform: scale(1.04, .94); }
  46%, 65% { transform: scale(.94, 1.09); }
}
@keyframes yolk-reach {
  46%, 65% { transform: translateY(-4px) rotate(calc(var(--hand-rest) * 3)); }
}
@keyframes yolk-rub {
  27%, 55% { transform: translate(-8px, -6px) rotate(-36deg); }
  40%, 68% { transform: translate(-6px, -8px) rotate(-54deg); }
}
@keyframes yolk-squint {
  24%, 72% { transform: scaleY(.25); }
}
@keyframes yolk-sway {
  26% { transform: rotate(-6deg); }
  62% { transform: rotate(5deg); }
}
@keyframes yolk-dangle {
  26% { transform: translateY(1px) rotate(calc(32deg * var(--swing-direction, 1))); }
  62% { transform: translateY(1px) rotate(calc(-26deg * var(--swing-direction, 1))); }
}
@keyframes yolk-show-feet {
  22%, 70% { opacity: 1; }
}
@keyframes yolk-salute {
  22%, 62% { transform: translate(-5px, -10px) rotate(-42deg); }
}
@keyframes yolk-note {
  0% { opacity: 0; transform: translate(-3px, 3px) rotate(-12deg) scale(.8); }
  20%, 65% { opacity: 1; }
  100% { opacity: 0; transform: translate(3px, -7px) rotate(12deg); }
}
@keyframes yolk-hum {
  20%, 62% { transform: translateY(-1px) rotate(-5deg); }
  40%, 80% { transform: translateY(.5px) rotate(3deg); }
}
@keyframes yolk-dance {
  18%, 61% { transform: translate(-2px, -1px) rotate(-7deg); }
  38%, 81% { transform: translate(2px, 0) rotate(7deg); }
}
@keyframes yolk-two-step {
  18%, 61% { transform: translateY(-2px) rotate(var(--dance-a, 12deg)); }
  38%, 81% { transform: translateY(2px) rotate(var(--dance-b, -12deg)); }
}
@keyframes yolk-toss {
  0%, 100% { opacity: 0; }
  15% { opacity: 1; transform: translate(0, 0); }
  32% { transform: translate(-6px, -13px) rotate(-65deg); }
  48% { transform: translate(-15px, -18px) rotate(-130deg); }
  62% { transform: translate(-24px, -14px) rotate(-195deg); }
  80%, 100% { transform: translate(-34px, 0) rotate(-260deg); }
  80%, 90% { opacity: 1; }
}
@keyframes yolk-palm {
  30%, 52% { transform: translateY(-2px) rotate(calc(var(--hand-rest) * -1)); }
}
@keyframes yolk-pat {
  0% { transform: translateY(1px) scale(1.06, .94); }
  20% { transform: translateY(-1.5px) scale(.98, 1.03); }
  40% { transform: translateY(.5px) scale(1.025, .98); }
  60% { transform: translateY(-.5px) scale(.99, 1.01); }
  80% { transform: scale(1.005, .995); }
  100% { transform: none; }
}
@keyframes yolk-shadow {
  0% { opacity: .45; transform: scaleX(1.06); }
  20% { opacity: .3; transform: scaleX(.94); }
  40% { opacity: .4; transform: scaleX(1.025); }
  60% { opacity: .3; transform: scaleX(.98); }
  80% { opacity: .15; transform: none; }
  100% { opacity: 0; transform: none; }
}
@keyframes yolk-wave {
  0%, 36%, 72%, 100% { transform: rotate(var(--hand-rest)); }
  18%, 54% { transform: rotate(var(--hand-lift)); }
}
@keyframes yolk-wink {
  0%, 12%, 40%, 100% { transform: none; }
  22%, 30% { transform: scaleY(.15); }
}
@keyframes yolk-nod {
  0%, 100% { transform: none; }
  24%, 58% { transform: translateY(1px) rotate(2deg) scaleY(.98); }
  40%, 74% { transform: translateY(-.5px) rotate(-1deg); }
}
@keyframes yolk-tilt {
  0%, 100% { transform: none; }
  28%, 46% { transform: rotate(-3deg); }
  68% { transform: rotate(1deg); }
}
@keyframes yolk-kick {
  0%, 40%, 80%, 100% { transform: none; }
  20% { transform: rotate(calc(10deg * var(--kick-direction, 1))); }
  60% { transform: rotate(calc(-6deg * var(--kick-direction, 1))); }
}
@keyframes yolk-breathe {
  0%, 65%, 100% { transform: none; }
  33% { transform: translateY(-.5px) scale(.99, 1.02); }
}
@keyframes yolk-blink {
  0%, 72%, 76%, 100% { transform: none; }
  74% { transform: scaleY(0.15); }
}
@media (prefers-reduced-motion: reduce) {
  .mascot::before, .mascot * { animation: none !important; transition: none !important; }
  .mascot-held .mascot-pat { transform: scale(1.02, .98); }
}
</style>
