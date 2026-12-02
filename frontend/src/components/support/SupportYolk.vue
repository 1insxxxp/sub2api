<template>
  <span class="egg" aria-hidden="true">
    <span class="yolk"><span class="face"><i /><i /></span></span>
  </span>
</template>

<style scoped>
.egg {
  position: relative;
  display: block;
  width: 46px;
  height: 38px;
  border: 1px solid #d5bd9466;
  border-radius: 57% 43% 38% 49% / 63% 55% 42% 33%;
  background: linear-gradient(160deg, #fff 43%, #fff8e9 74%, #eadcc5);
  box-shadow: inset 0 -2px 0 #dccba85c, 0 2px 5px #3c23152e;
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
@keyframes yolk-breathe {
  0%, 65%, 100% { transform: none; }
  33% { transform: translateY(-1px) scale(0.98, 1.04); }
}
@keyframes yolk-blink {
  0%, 72%, 76%, 100% { transform: none; }
  74% { transform: scaleY(0.15); }
}
@media (prefers-reduced-motion: reduce) {
  .yolk, .face i { animation: none; }
}
</style>
