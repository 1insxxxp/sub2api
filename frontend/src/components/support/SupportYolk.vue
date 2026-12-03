<script setup lang="ts">
defineProps<{
  motion: 'free' | 'returning' | 'resting' | 'walking'
  side: string
  pressed: boolean
  held?: boolean
  reaction?: 'wave' | 'wink' | 'nod' | 'tilt'
  attentive?: boolean
}>()
</script>

<template>
  <span
    class="mascot"
    :class="[`mascot-${motion}`, `mascot-${side}`, reaction && `mascot-${reaction}`, {
      'mascot-pressed': pressed,
      'mascot-held': held,
      'mascot-attentive': attentive,
    }]"
    aria-hidden="true"
  >
    <span class="mascot-pat">
      <span class="egg">
        <span class="yolk">
          <span class="face"><i /><i /></span>
          <span class="hand hand-left" /><span class="hand hand-right" />
        </span>
        <span class="feet"><i /><i /></span>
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
.mascot-returning .egg { animation: yolk-run 180ms ease-in-out infinite alternate; }
.mascot-returning .feet i { animation: yolk-step 180ms ease-in-out infinite alternate; }
.mascot-returning .feet i:last-child { animation-direction: alternate-reverse; }
.mascot-walking .egg { animation: yolk-stroll 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i { animation: yolk-step 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i:last-child { animation-direction: alternate-reverse; }
.mascot-walking .face { animation: yolk-look 9s ease-in-out; }
.mascot-walking .hand { animation: yolk-step 520ms ease-in-out infinite alternate; }
.mascot-walking .hand-right { animation-direction: alternate-reverse; }
.mascot-resting .egg { transform: translateY(2px); }
.mascot-resting .yolk { animation-duration: 6.5s; }
.mascot-resting .face { inset-inline: 5px; }
.mascot-resting .feet { opacity: 0; }
.mascot-attentive:not(.mascot-pressed):not(.mascot-held) .egg { transform: translateY(-.5px) rotate(-2deg); }
.mascot-attentive:not(.mascot-pressed):not(.mascot-held) .face { transform: translateX(1px); }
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
@keyframes yolk-run {
  from { transform: translateY(.5px) rotate(-3deg); }
  to { transform: translateY(-1.5px) rotate(3deg); }
}
@keyframes yolk-step {
  from { transform: rotate(-18deg); }
  to { transform: rotate(18deg); }
}
@keyframes yolk-stroll {
  from { transform: translateY(.5px) rotate(-2deg); }
  to { transform: translateY(-1px) rotate(2deg); }
}
@keyframes yolk-look {
  0%, 100% { transform: none; }
  12%, 45% { transform: translateX(calc(1.5px * var(--support-walk-direction))); }
  55%, 88% { transform: translateX(calc(-1.5px * var(--support-walk-direction))); }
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
