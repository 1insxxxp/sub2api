<script setup lang="ts">
defineProps<{ motion: 'free' | 'returning' | 'resting'; side: string; pressed: boolean }>()
</script>

<template>
  <span class="mascot" :class="[`mascot-${motion}`, `mascot-${side}`, { 'mascot-pressed': pressed }]" aria-hidden="true">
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
.mascot { display: block; width: 46px; height: 42px; }
.mascot-pat { display: block; height: 100%; transform-origin: 50% 85%; }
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
.face { position: absolute; inset: 12px 8px auto; display: flex; justify-content: space-between; }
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
.hand-left { left: -4px; transform: rotate(25deg); }
.hand-right { right: -4px; transform: rotate(-25deg); }
.feet { position: absolute; bottom: -3px; left: 14px; display: flex; gap: 6px; }
.feet i { width: 6px; height: 5px; border-radius: 40% 40% 50% 50%; background: #f4b446; transform-origin: center top; }
.mascot-returning .egg { animation: yolk-run 180ms ease-in-out infinite alternate; }
.mascot-returning .feet i { animation: yolk-step 180ms ease-in-out infinite alternate; }
.mascot-returning .feet i:last-child { animation-direction: alternate-reverse; }
.mascot-resting.mascot-right .egg { transform: translate(5px, 4px) rotate(16deg) scale(1.04, .85); }
.mascot-resting.mascot-left .egg { transform: translate(-5px, 4px) rotate(-16deg) scale(1.04, .85); }
.mascot-resting .yolk { animation-duration: 6.5s; }
.mascot-resting .face i { height: 2px; margin-top: 2px; border-radius: 0 0 50% 50%; animation: none; }
.mascot-resting.mascot-right .hand-right { transform: translate(3px, -5px) rotate(-60deg); }
.mascot-resting.mascot-left .hand-left { transform: translate(-3px, -5px) rotate(60deg); }
.mascot-resting .feet { opacity: 0; }
.mascot-pressed .mascot-pat { animation: yolk-pat 560ms ease-out; }
.mascot-pressed .face::after { height: 4px; background: #b65d29; border-radius: 30% 30% 50% 50%; }
@keyframes yolk-run {
  from { transform: translateY(1px) rotate(-7deg); }
  to { transform: translateY(-4px) rotate(7deg); }
}
@keyframes yolk-step {
  from { transform: rotate(-32deg); }
  to { transform: rotate(32deg); }
}
@keyframes yolk-pat {
  0%, 100% { transform: none; }
  22% { transform: translateY(4px) scale(1.18, .76); }
  52% { transform: translateY(-7px) rotate(-8deg) scale(.92, 1.1); }
  76% { transform: translateY(1px) rotate(5deg) scale(1.04, .95); }
}
@keyframes yolk-breathe {
  0%, 65%, 100% { transform: none; }
  33% { transform: translateY(-1px) scale(0.98, 1.04); }
}
@keyframes yolk-blink {
  0%, 72%, 76%, 100% { transform: none; }
  74% { transform: scaleY(0.15); }
}
@media (prefers-reduced-motion: reduce) {
  .mascot .egg, .mascot .yolk, .mascot .face i, .mascot .feet i, .mascot .mascot-pat { animation: none; }
  .egg, .hand { transition: none; }
}
</style>
