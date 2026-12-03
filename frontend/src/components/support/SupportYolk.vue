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
          <span class="cheek cheek-left" /><span class="cheek cheek-right" />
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
  transform-origin: 50% 85%;
  transition: transform 260ms ease-out;
}
.egg::before {
  content: '';
  position: absolute;
  inset: auto 0 0;
  height: 17px;
  border: 1px solid #dfcaa56b;
  border-radius: 48% 52% 43% 47% / 59% 55% 45% 41%;
  background: linear-gradient(165deg, #fff 36%, #fff9ed 76%, #eee1cb);
  box-shadow: inset 0 -1px 0 #dccba847, 0 2px 4px #3c23151f;
}
.yolk {
  position: absolute;
  inset: 1px 5px 3px;
  border: 1px solid #e5ac463b;
  border-radius: 49% 51% 45% 45% / 55% 55% 45% 45%;
  background: radial-gradient(ellipse at 36% 23%, #fff0b1, #ffdf80 38%, #ffcb59 73%, #f3b448);
  box-shadow: inset 0 1px 2px #fff7d48f, inset 0 -2px 2px #e2a13b38, 0 2px 2px #c3892f26;
  transform-origin: 50% 90%;
  animation: yolk-breathe 5.2s ease-in-out infinite;
}
.yolk::before {
  content: '';
  position: absolute;
  top: 5px;
  left: 7px;
  width: 9px;
  height: 4px;
  border-radius: 50%;
  background: #fff8d3bd;
  transform: rotate(-28deg);
}
.cheek {
  position: absolute;
  top: 20px;
  width: 6px;
  height: 3.5px;
  border-radius: 50%;
  background: radial-gradient(ellipse, #ef957f94, #f7ab8e30 74%, transparent);
}
.cheek-left { left: 3px; transform: rotate(10deg); }
.cheek-right { right: 3px; transform: rotate(-10deg); }
.face { position: absolute; inset: 13px 8px auto; display: flex; justify-content: space-between; transition: transform 160ms ease-out; }
.face i { position: relative; width: 4px; height: 5px; border-radius: 48%; background: #603c28; animation: yolk-blink 5.2s linear infinite; }
.face i::after {
  content: '';
  position: absolute;
  top: .8px;
  left: .8px;
  width: 1.4px;
  height: 1.4px;
  border-radius: 50%;
  background: #fff7df;
}
.face::after {
  content: '';
  position: absolute;
  top: 5px;
  left: calc(50% - 2.5px);
  width: 5px;
  height: 3px;
  border-bottom: 1.5px solid #875231;
  border-radius: 0 0 50% 50%;
}
.hand { position: absolute; top: 22px; width: 7px; height: 5px; border: 1px solid #dfa7444d; border-top: 0; border-radius: 50%; background: #ffdb7a; transition: transform 260ms ease-out; }
.hand-left { --hand-rest: 25deg; --hand-lift: -32deg; left: -3px; transform: rotate(var(--hand-rest)); transform-origin: right center; }
.hand-right { --hand-rest: -25deg; --hand-lift: 32deg; right: -3px; transform: rotate(var(--hand-rest)); transform-origin: left center; }
.feet { position: absolute; bottom: -2px; left: 15px; display: flex; gap: 7px; }
.feet i { width: 5px; height: 4px; border-radius: 45% 45% 50% 50%; background: #efbd5f; transform-origin: center top; }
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
.mascot-resting .face { transform: translateY(.5px); }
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
.mascot-pressed .cheek { animation: yolk-cheek 900ms ease-in-out; }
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
@keyframes yolk-cheek {
  0%, 100% { scale: 1; }
  28%, 56% { scale: 1.15; }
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
