<script setup lang="ts">
import type { SupportGesture } from './useSupportDock'

defineProps<{
  motion: 'free' | 'resting' | 'walking'
  side: string
  pressed: boolean
  held?: boolean
  dragging?: boolean
  reaction?: 'wave' | 'wink' | 'nod' | 'tilt'
  ambient?: SupportGesture
  launchDown?: boolean
  attentive?: boolean
  dismissed?: boolean
}>()
</script>

<template>
  <span
    class="mascot"
    :class="[
      `mascot-${motion}`, `mascot-${side}`, reaction && `mascot-${reaction}`,
      ambient && !pressed && !held && !dragging && !attentive && `mascot-ambient-${ambient}`,
      { 'mascot-pressed': pressed, 'mascot-held': held, 'mascot-dragging': dragging, 'mascot-attentive': attentive, 'mascot-launch-down': launchDown, 'mascot-dismissed': dismissed },
    ]"
    aria-hidden="true"
  >
    <span class="mascot-pat">
      <span class="egg">
        <span class="yolk">
          <span class="face"><i /><i /></span>
          <span class="sunglasses"><i /><i /></span>
          <span class="party-hat" />
          <span class="hand hand-left" /><span class="hand hand-right" />
        </span>
        <span class="feet"><i /><i /></span>
        <span class="music-notes"><i>&#9834;</i><i>&#9835;</i></span>
        <span class="play-ball" />
        <span class="rocket"><i /></span>
        <span class="confetti"><i /><i /><i /><i /></span>
        <span class="sleep-marks"><i>z</i><i>Z</i></span>
        <span class="fried-rice">
          <span class="rice-toss"><i /><i /><i /><i /></span>
          <span class="rice-pan" />
          <span class="rice-spatula" />
        </span>
      </span>
    </span>
  </span>
</template>

<style scoped>
.mascot {
  position: relative;
  display: block;
  width: 46px;
  height: 42px;
  transform-origin: 50% 2px;
  transition: transform 340ms cubic-bezier(.22, 1.45, .48, 1);
}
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
.mascot-dismissed .mascot-pat { transform: translateY(3px) scaleY(.92); }
.mascot-dismissed .yolk { animation: none; }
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
.face { position: absolute; inset: 12px 8px auto; display: flex; justify-content: space-between; transition: transform 160ms ease-out; }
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
.fried-rice { position: absolute; inset: 0; opacity: 0; pointer-events: none; }
.mascot-ambient-fried-rice .fried-rice { animation: yolk-cook 2250ms ease-in-out; }
.mascot-ambient-fried-rice .yolk { animation: yolk-stir 2250ms ease-in-out; }
.rice-pan {
  position: absolute;
  bottom: 0;
  left: 10px;
  width: 24px;
  height: 10px;
  border: 1px solid #293942;
  border-radius: 5px 5px 12px 12px;
  background: linear-gradient(#788c94, #394c55 62%);
  transform-origin: right center;
}
.rice-pan::before {
  content: '';
  position: absolute;
  inset: 0 1px auto;
  height: 3px;
  border-radius: 50%;
  background: #fff0be;
  box-shadow: inset 4px 0 #f4bb54, inset -4px 0 #f4bb54;
}
.rice-pan::after {
  content: '';
  position: absolute;
  top: 2px;
  right: -8px;
  width: 8px;
  height: 3px;
  border-radius: 2px;
  background: #394c55;
  transform: rotate(-22deg);
  transform-origin: left center;
}
.rice-spatula {
  position: absolute;
  bottom: 7px;
  left: 7px;
  width: 14px;
  height: 2px;
  border-radius: 2px;
  background: #985232;
  transform: rotate(32deg);
  transform-origin: left center;
}
.rice-spatula::after {
  content: '';
  position: absolute;
  right: -1px;
  top: -1px;
  width: 5px;
  height: 4px;
  border-radius: 1px 2px 2px 1px;
  background: #b57145;
}
.rice-toss i {
  position: absolute;
  left: 20px;
  bottom: 6px;
  width: 4px;
  height: 3px;
  border: 1px solid #b77c3a;
  border-radius: 2px;
  background: #fff7d6;
  opacity: 0;
  --rice-x: -8px;
  --rice-y: -15px;
}
.rice-toss i:nth-child(2) { --rice-x: -3px; --rice-y: -21px; background: #ffc348; }
.rice-toss i:nth-child(3) { --rice-x: 5px; --rice-y: -18px; }
.rice-toss i:nth-child(4) { --rice-x: 10px; --rice-y: -12px; background: #90ba72; }
.mascot-ambient-fried-rice .rice-pan { animation: yolk-flip-pan 2250ms ease-in-out; }
.mascot-ambient-fried-rice .rice-spatula { animation: yolk-stir-spatula 2250ms ease-in-out; }
.mascot-ambient-fried-rice .rice-toss i { animation: yolk-toss-rice 2250ms ease-in-out; }
@keyframes yolk-cook {
  0%, 100% { opacity: 0; transform: translateY(3px); }
  12%, 89% { opacity: 1; transform: translateY(0); }
}
@keyframes yolk-stir {
  20%, 39% { transform: rotate(5deg); }
  29%, 48% { transform: rotate(-5deg); }
  58% { transform: translateY(-2px) rotate(3deg); }
  76% { transform: translateY(1px) scale(1.04, .96); }
  86% { transform: translateY(-1px); }
}
@keyframes yolk-flip-pan {
  46% { transform: translateY(1px) rotate(-8deg); }
  57% { transform: translateY(-3px) rotate(24deg); }
  73% { transform: translateY(1px) rotate(-4deg); }
  83% { transform: none; }
}
@keyframes yolk-stir-spatula {
  20%, 39%, 75% { transform: rotate(38deg); }
  29%, 48%, 59% { transform: rotate(-13deg); }
}
@keyframes yolk-toss-rice {
  0%, 48%, 74%, 100% { opacity: 0; transform: none; }
  54%, 68% { opacity: 1; }
  60% { opacity: 1; transform: translate(var(--rice-x), var(--rice-y)) rotate(75deg); }
}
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
.mascot-dragging {
  transform: translateY(-3px) rotate(var(--support-drag-tilt, 0deg)) scale(.96, 1.06);
  transition: transform 95ms ease-out;
}
.mascot-dragging .yolk, .mascot-dragging .face i { animation: none; }
.mascot-dragging .face i { transform: scaleY(1.25); }
.mascot-dragging .face::after { height: 4px; border: 1px solid #663b20; border-radius: 50%; }
.mascot-dragging .hand { transform: rotate(calc(var(--hand-lift) * 1.65)); }
.mascot-dragging .feet i { animation: yolk-dangle 640ms ease-in-out infinite; }
.mascot-dragging .feet i:last-child { --swing-direction: -1; }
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
/* Props are drawn on the original egg so every costume keeps its face and silhouette. */
.sunglasses, .rocket, .party-hat, .confetti, .sleep-marks {
  position: absolute;
  display: none;
  pointer-events: none;
}
.mascot-ambient-shades .sunglasses {
  display: flex;
  top: 8px;
  left: calc(50% - 12px);
  gap: 2px;
  transform-origin: 50% 50%;
  animation: yolk-shades 2350ms ease-in-out both;
}
.sunglasses::before {
  content: '';
  position: absolute;
  top: 3px;
  left: 9.5px;
  width: 5px;
  height: 3px;
  border-top: 1.5px solid #6a416f;
  border-radius: 50%;
}
.sunglasses i {
  position: relative;
  width: 11px;
  height: 10px;
  border: 1px solid #63406f;
  border-radius: 45% 48% 52% 50%;
  background: linear-gradient(145deg, #d89abb 5%, #9b609b 37%, #523a69 76%);
  box-shadow: inset 1px 1px 0 #ffe4f580, 0 1px 1px #663b2033;
}
.sunglasses i:first-child { transform: rotate(-3deg); }
.sunglasses i:last-child { transform: rotate(3deg); }
.sunglasses i::before {
  content: '✦';
  position: absolute;
  top: -1px;
  left: 2px;
  color: #fff3ff;
  font-size: 4px;
  line-height: 1;
  opacity: .9;
}
.sunglasses i::after {
  content: '';
  position: absolute;
  top: 1.5px;
  left: 1.5px;
  width: 3px;
  height: 2px;
  border-radius: 50%;
  background: #ffeaf8;
  transform: rotate(-28deg) scale(.9);
}
.mascot-ambient-shades .face::after {
  top: 7px;
  left: calc(50% - 3px);
  width: 6px;
  height: 3px;
  border: 0;
  border-radius: 35% 35% 50% 50% / 25% 25% 90% 90%;
  background: #8b4633;
  box-shadow: -8px 0 0 #f58a647d, 8px 0 0 #f58a647d;
}
.mascot-ambient-shades .yolk { animation: yolk-shades-cute 2350ms ease-in-out both, yolk-breathe 5.2s ease-in-out infinite; }
.mascot-ambient-shades .hand-right { animation: yolk-salute 1200ms 220ms ease-in-out; }
.mascot-ambient-launch {
  --launch-facing: 1;
  --launch-vertical: -1;
}
.mascot-ambient-launch.mascot-right { --launch-facing: -1; }
.mascot-ambient-launch.mascot-launch-down { --launch-vertical: 1; }
.mascot-ambient-launch .egg { animation: yolk-launch 2350ms ease-in-out; }
.mascot-ambient-launch .rocket {
  display: block;
  bottom: -3px;
  left: 5px;
  width: 36px;
  height: 12px;
  border: 1px solid #a94348;
  border-radius: 65% 32% 68% 44%;
  background: linear-gradient(155deg, #fff5ee 44%, #f57769 47%, #c84552 90%);
  box-shadow: 0 2px 3px #62374940;
  animation: yolk-prop 2350ms ease-in-out both, yolk-rocket-turn 2350ms ease-in-out both;
}
.rocket::before { content: ''; position: absolute; left: 6px; bottom: -3px; width: 12px; height: 5px; border-radius: 2px 0 80% 50%; background: #bb4356; }
.rocket::after { content: ''; position: absolute; right: 9px; top: 2px; width: 6px; height: 6px; border: 1px solid #557294; border-radius: 50%; background: #9ee2ff; }
.rocket i { position: absolute; right: 100%; top: 4px; width: 10px; height: 5px; border-radius: 70% 25% 25% 70%; background: linear-gradient(90deg, #ff805400, #ff984e, #fff5a0); transform-origin: right; animation: yolk-flame 190ms ease-in-out 12 alternate; }
.mascot-ambient-celebrate .party-hat {
  display: block;
  top: -7px;
  right: 0;
  width: 14px;
  height: 14px;
  clip-path: polygon(50% 0, 100% 90%, 73% 100%, 17% 87%, 0 75%);
  background: repeating-linear-gradient(145deg, #9d67e5 0 4px, #ffd483 4px 6px, #7e53c3 6px 9px);
  transform: rotate(20deg);
}
.mascot-ambient-celebrate .confetti { display: block; inset: 0; }
.confetti i {
  position: absolute;
  top: 9px;
  left: 22px;
  width: 3px;
  height: 5px;
  border-radius: 1px;
  background: var(--paper);
}
.mascot-ambient-celebrate .confetti i { animation: yolk-confetti 1700ms ease-out both; }
.confetti i:nth-child(1) { --paper: #cf5d88; --paper-x: -19px; --paper-y: -13px; }
.confetti i:nth-child(2) { --paper: #956be6; --paper-x: -9px; --paper-y: -19px; animation-delay: 85ms; }
.confetti i:nth-child(3) { --paper: #49a390; --paper-x: 8px; --paper-y: -17px; animation-delay: 130ms; }
.confetti i:nth-child(4) { --paper: #e99b46; --paper-x: 20px; --paper-y: -10px; animation-delay: 45ms; }
.mascot-ambient-doze .egg { animation: yolk-doze 2350ms ease-in-out; }
.mascot-ambient-doze .face i { animation: yolk-sleep-eyes 2350ms ease-in-out; }
.mascot-ambient-doze .sleep-marks { display: flex; top: -5px; right: 0; gap: 2px; color: #775b9f; }
.sleep-marks i { font: 700 10px/1 system-ui, sans-serif; }
.mascot-ambient-doze .sleep-marks i { animation: yolk-sleep-mark 1600ms ease-out both; }
.mascot-ambient-doze .sleep-marks i + i { animation-delay: 340ms; }
@keyframes yolk-prop {
  0%, 100% { opacity: 0; }
  14%, 85% { opacity: 1; }
}
@keyframes yolk-shades {
  0%, 100% { opacity: 0; transform: translateY(-4px); }
  15%, 85% { opacity: 1; transform: none; }
}
@keyframes yolk-shades-cute {
  0%, 100% { transform: rotate(0deg) scale(1); }
  15% { transform: rotate(-2deg) scale(1.02); }
  30%, 78% { transform: rotate(-4deg) scale(1.035); }
  88% { transform: rotate(1deg) scale(1.01); }
}
@keyframes yolk-launch {
  0%, 47%, 78%, 100% { transform: none; }
  15% { transform: translateY(2px) scale(1.02, .96); }
  92% { transform: translateY(2px) scale(1.03, .94); }
}
@keyframes yolk-rocket-turn {
  0%, 47% { transform: scaleX(var(--launch-facing)) rotate(calc(var(--launch-vertical) * 13deg)); }
  56%, 100% { transform: scaleX(calc(-1 * var(--launch-facing))) rotate(calc(-13deg * var(--launch-vertical))); }
}
@keyframes yolk-flame {
  from { transform: scaleX(.55); }
  to { transform: scaleX(1); }
}
@keyframes yolk-confetti {
  0%, 100% { opacity: 0; }
  18%, 55% { opacity: 1; }
  55% { transform: translate(var(--paper-x), var(--paper-y)) rotate(85deg); }
  100% { transform: translate(var(--paper-x), 7px) rotate(200deg); }
}
@keyframes yolk-doze {
  0%, 100% { transform: none; }
  30%, 78% { transform: translateY(3px) rotate(-5deg) scale(1.035, .9); }
}
@keyframes yolk-sleep-eyes {
  0%, 100% { transform: none; }
  28%, 82% { transform: scaleY(.2); }
}
@keyframes yolk-sleep-mark {
  0%, 100% { opacity: 0; }
  24%, 67% { opacity: 1; }
  100% { transform: translateY(-8px); }
}
@media (prefers-reduced-motion: reduce) {
  .mascot, .mascot::before, .mascot * { animation: none !important; transition: none !important; }
  .mascot-held .mascot-pat { transform: scale(1.02, .98); }
  .mascot-dragging { transform: scale(.99, 1.02); }
  .mascot-ambient-celebrate .confetti { display: none; }
}
</style>
