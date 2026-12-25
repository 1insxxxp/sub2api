<script setup lang="ts">
import { gatewayPath } from '@/components/home/gatewayMark'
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
      {
        'mascot-pressed': pressed,
        'mascot-held': held,
        'mascot-dragging': dragging,
        'mascot-attentive': attentive,
        'mascot-launch-down': launchDown,
        'mascot-dismissed': dismissed,
      },
    ]"
    aria-hidden="true"
  >
    <span class="mascot-pat">
      <span class="egg">
        <span class="shell-glint" />
        <span class="yolk" />
        <svg class="mascot-mark" viewBox="0 0 192 168" fill="currentColor" aria-hidden="true">
          <path :d="gatewayPath" />
        </svg>
        <span class="core" />
        <span class="face"><i /><i /></span>
        <span class="sunglasses" aria-hidden="true" />
        <span class="hand hand-left" aria-hidden="true" />
        <span class="hand hand-right" aria-hidden="true" />
        <span class="play-ball" aria-hidden="true" />
        <span class="rocket" aria-hidden="true"><i /></span>
        <span class="confetti" aria-hidden="true"><i /><i /><i /><i /></span>
        <span class="sleep-marks" aria-hidden="true"><i /><i /></span>
        <span class="music-notes" aria-hidden="true"><i /><i /></span>
        <span class="fried-rice" aria-hidden="true" />
      </span>
      <span class="feet" aria-hidden="true"><i /><i /></span>
    </span>
  </span>
</template>

<style scoped>
.mascot {
  --mascot-ink: var(--workspace-ink, #171a1f);
  --mascot-muted: var(--workspace-muted, #737b87);
  --mascot-surface: var(--workspace-solid, #fff);
  --mascot-rule: var(--workspace-rule, rgb(148 163 184 / 24%));
  --mascot-highlight: var(--workspace-highlight, rgb(255 255 255 / 82%));
  --mascot-accent: rgb(var(--brand-rgb, 45 111 255));
  --mascot-accent-soft: rgb(var(--brand-rgb, 45 111 255) / 14%);
  --mascot-core: #e9a52a;
  position: relative;
  display: block;
  width: 52px;
  height: 48px;
  transform-origin: 50% 2px;
  transition: transform 320ms cubic-bezier(.2, .8, .2, 1);
}

.mascot::before {
  content: '';
  position: absolute;
  right: 8px;
  bottom: 0;
  left: 8px;
  height: 5px;
  border-radius: 999px;
  background: var(--mascot-ink);
  opacity: 0;
  filter: blur(3px);
  transform: scaleX(.72);
  transition: transform 160ms ease-out, opacity 160ms ease-out;
}

.mascot-pat {
  position: relative;
  display: block;
  width: 100%;
  height: 100%;
  transform-origin: 50% 84%;
  transition: transform 160ms ease-out;
}

.egg {
  position: absolute;
  top: 3px;
  left: 4px;
  display: block;
  width: 44px;
  height: 40px;
  overflow: visible;
  border: 1px solid var(--mascot-rule);
  border-radius: 14px 18px 16px 18px;
  background:
    linear-gradient(138deg, var(--mascot-highlight), transparent 45%),
    linear-gradient(160deg, var(--mascot-surface), color-mix(in srgb, var(--mascot-surface) 86%, var(--mascot-ink)));
  box-shadow:
    inset 0 1px 0 rgb(255 255 255 / 68%),
    0 5px 16px rgb(15 23 42 / 10%);
  transform-origin: 50% 84%;
  transition: transform 260ms cubic-bezier(.2, .8, .2, 1), border-color 160ms ease, box-shadow 160ms ease;
}

.egg::after {
  content: '';
  position: absolute;
  inset: 5px;
  border: 1px solid rgb(255 255 255 / 35%);
  border-radius: 10px 14px 12px 14px;
  pointer-events: none;
}

.shell-glint {
  position: absolute;
  top: 5px;
  left: 8px;
  width: 17px;
  height: 5px;
  border-radius: 999px;
  background: rgb(255 255 255 / 75%);
  opacity: .72;
  transform: rotate(-22deg);
}

.yolk {
  position: absolute;
  top: 14px;
  left: 19px;
  width: 7px;
  height: 7px;
  border: 1px solid rgb(255 255 255 / 60%);
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #fff5b0, #f1b53a 56%, #c77a1d);
  box-shadow: 0 0 0 3px rgb(233 165 42 / 12%), 0 2px 7px rgb(184 117 24 / 28%);
  transform-origin: center;
  animation: mascot-core-breathe 5.2s ease-in-out infinite;
}

.mascot-mark {
  position: absolute;
  top: 9px;
  left: 11px;
  width: 29px;
  height: 25px;
  color: var(--mascot-ink);
  opacity: .92;
  transform-origin: center;
  transition: color 160ms ease, opacity 160ms ease, transform 260ms cubic-bezier(.2, .8, .2, 1);
}

.core {
  position: absolute;
  top: 16px;
  left: 21px;
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: #fff8d9;
  box-shadow: 0 0 0 2px rgb(255 255 255 / 20%);
  opacity: .9;
  transition: transform 180ms ease, opacity 180ms ease;
}

.face {
  position: absolute;
  inset: 12px 8px auto;
  display: flex;
  justify-content: space-between;
  width: 28px;
  margin-inline: auto;
  pointer-events: none;
  transition: transform 160ms ease-out, opacity 160ms ease-out;
}

.face i {
  width: 2px;
  height: 4px;
  border-radius: 999px;
  background: var(--mascot-surface);
  opacity: .72;
  animation: mascot-blink 5.2s linear infinite;
}

.sunglasses {
  position: absolute;
  top: 18px;
  left: 10px;
  width: 25px;
  height: 1px;
  border-radius: 999px;
  background: var(--mascot-accent);
  opacity: 0;
  transform: scaleX(.5);
  transition: opacity 160ms ease, transform 220ms ease;
}

.hand {
  position: absolute;
  top: 19px;
  width: 8px;
  height: 1px;
  border-radius: 999px;
  background: var(--mascot-accent);
  opacity: .48;
  transform-origin: center;
  transition: transform 240ms ease, opacity 160ms ease;
}

.hand-left { left: -5px; transform: rotate(-24deg); }
.hand-right { right: -5px; transform: rotate(24deg); }

.feet {
  position: absolute;
  right: 15px;
  bottom: 2px;
  left: 15px;
  display: flex;
  justify-content: space-between;
  opacity: .52;
  transition: opacity 160ms ease, transform 160ms ease;
}

.feet i {
  width: 7px;
  height: 2px;
  border-radius: 999px;
  background: var(--mascot-ink);
  transform-origin: center;
}

.play-ball,
.rocket,
.confetti,
.sleep-marks,
.music-notes,
.fried-rice {
  position: absolute;
  display: none;
  pointer-events: none;
}

.play-ball {
  top: 10px;
  right: -7px;
  width: 4px;
  height: 4px;
  border: 1px solid var(--mascot-accent);
  border-radius: 50%;
  background: var(--mascot-surface);
}

.rocket {
  right: -12px;
  bottom: 11px;
  width: 16px;
  height: 1px;
  border-radius: 999px;
  background: linear-gradient(90deg, transparent, var(--mascot-accent));
  opacity: 0;
}

.rocket i {
  position: absolute;
  right: 0;
  top: -1px;
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: var(--mascot-accent);
}

.confetti { inset: -7px; }
.confetti i {
  position: absolute;
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: var(--mascot-accent);
  opacity: .7;
}
.confetti i:nth-child(1) { top: 5px; left: 8px; }
.confetti i:nth-child(2) { top: 1px; right: 12px; }
.confetti i:nth-child(3) { right: 3px; bottom: 10px; }
.confetti i:nth-child(4) { bottom: 3px; left: 10px; }

.sleep-marks { top: -7px; right: 2px; gap: 3px; }
.sleep-marks i {
  display: block;
  width: 2px;
  height: 7px;
  border-radius: 999px;
  background: var(--mascot-muted);
  transform: rotate(34deg);
}

.music-notes { top: 1px; right: -9px; gap: 3px; }
.music-notes i {
  display: block;
  width: 2px;
  height: 8px;
  border-radius: 999px;
  background: var(--mascot-accent);
  transform: rotate(28deg);
}

.fried-rice {
  inset: -5px;
  border: 1px solid var(--mascot-accent);
  border-inline-color: transparent;
  border-radius: 50%;
  opacity: .32;
  transform: rotate(-18deg);
}

.mascot-walking .egg { animation: mascot-stroll 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i { animation: mascot-step 260ms ease-in-out infinite alternate; }
.mascot-walking .feet i:last-child { animation-direction: alternate-reverse; }
.mascot-walking .face { transform: translateX(calc(1.5px * var(--support-walk-direction, 1))); }
.mascot-walking .hand { animation: mascot-step 520ms ease-in-out infinite alternate; }
.mascot-walking .hand-right { animation-direction: alternate-reverse; }
.mascot-resting .egg { transform: translateY(2px); }
.mascot-resting .yolk { animation-duration: 6.5s; }
.mascot-resting .feet { opacity: 0; }
.mascot-attentive:not(.mascot-pressed):not(.mascot-held) .egg { transform: translateY(-1px) rotate(-1deg); }
.mascot-attentive:not(.mascot-walking):not(.mascot-pressed):not(.mascot-held) .face { transform: translateX(1px); }
.mascot-attentive .mascot-mark { opacity: 1; transform: scale(1.04); }
.mascot-attentive .yolk { box-shadow: 0 0 0 4px var(--mascot-accent-soft), 0 2px 7px rgb(184 117 24 / 28%); }

.mascot-dismissed .mascot-pat { transform: translateY(3px) scaleY(.92); }
.mascot-dismissed .yolk { animation: none; }

.mascot-pressed .mascot-pat { animation: mascot-press 900ms cubic-bezier(.3, 0, .3, 1); }
.mascot-pressed::before { animation: mascot-shadow 900ms cubic-bezier(.3, 0, .3, 1); }
.mascot-pressed.mascot-wave .hand-right { animation: mascot-wave 900ms ease-in-out; }
.mascot-pressed.mascot-wink .face i:last-child { animation: mascot-wink 900ms ease-in-out; }
.mascot-pressed.mascot-nod .egg { animation: mascot-nod 900ms ease-in-out; }
.mascot-pressed.mascot-tilt .egg { animation: mascot-tilt 900ms ease-in-out; }
.mascot-pressed .feet i { animation: mascot-kick 900ms ease-out; }
.mascot-pressed .feet i:last-child { --kick-direction: -1; }
.mascot-pressed .yolk,
.mascot-held .yolk { animation: none; }
.mascot-held .mascot-pat { animation: none; transform: translateY(1px) scale(1.04, .96); transition-duration: 90ms; }
.mascot-held::before { opacity: .34; transform: scaleX(1.05); }
.mascot-held .hand { opacity: .78; transform: rotate(0deg) scaleX(1.1); }
.mascot-held .face i { animation: none; transform: scaleY(.55); }
.mascot-dragging { transform: rotate(var(--support-drag-tilt, 0deg)); }
.mascot-dragging .yolk,
.mascot-dragging .face i { animation: none; }
.mascot-dragging .face i { transform: scaleY(1.25); }
.mascot-dragging .face { transform: translateX(calc(1.5px * var(--support-walk-direction, 1))); }
.mascot-dragging .hand { opacity: .9; transform: rotate(0deg) scaleX(1.6); }
.mascot-dragging .feet i { animation: mascot-dangle 640ms ease-in-out infinite; }
.mascot-dragging .feet i:last-child { --swing-direction: -1; }

.mascot-ambient-peek .yolk { animation: mascot-peek 1500ms ease-in-out; }
.mascot-ambient-stretch .hand { animation: mascot-reach 1700ms ease-in-out; }
.mascot-ambient-rub .hand-right { animation: mascot-rub 1500ms ease-in-out; }
.mascot-ambient-rub .face i:last-child { animation: mascot-squint 1500ms ease-in-out; }
.mascot-ambient-swing .yolk { animation: mascot-sway 1600ms ease-in-out; }
.mascot-ambient-swing .feet i { animation: mascot-dangle 1600ms ease-in-out; }
.mascot-ambient-swing .feet i:last-child { --swing-direction: -1; }
.mascot-ambient-swing.mascot-resting .feet { animation: mascot-show-feet 1600ms ease-in-out; }
.mascot-ambient-salute .hand-right { animation: mascot-salute 1200ms ease-in-out; }
.mascot-ambient-sing .music-notes { display: flex; }
.mascot-ambient-sing .music-notes i { animation: mascot-note 1350ms ease-out; }
.mascot-ambient-sing .music-notes i + i { animation-delay: 440ms; }
.mascot-ambient-sing .face { animation: mascot-hum 1850ms ease-in-out; }
.mascot-ambient-dance .egg { animation: mascot-dance 1800ms ease-in-out; }
.mascot-ambient-dance .hand,
.mascot-ambient-dance .feet i { animation: mascot-two-step 1800ms ease-in-out; }
.mascot-ambient-dance .hand-left { --dance-a: 35deg; --dance-b: 3deg; }
.mascot-ambient-dance .hand-right { --dance-a: -35deg; --dance-b: -3deg; }
.mascot-ambient-dance .feet i:first-child { --dance-a: 14deg; --dance-b: -14deg; }
.mascot-ambient-dance .feet i:last-child { --dance-a: -14deg; --dance-b: 14deg; }
.mascot-ambient-play .play-ball { display: block; animation: mascot-play-ball 1700ms ease-in-out; }
.mascot-ambient-shades .sunglasses { opacity: .8; transform: scaleX(1); animation: mascot-shades 2350ms ease-in-out both; }
.mascot-ambient-shades .yolk { animation: mascot-shades-core 2350ms ease-in-out both, mascot-core-breathe 5.2s ease-in-out infinite; }
.mascot-ambient-shades .hand-right { animation: mascot-salute 1200ms 220ms ease-in-out; }
.mascot-ambient-launch { --launch-facing: 1; --launch-vertical: -1; }
.mascot-ambient-launch.mascot-right { --launch-facing: -1; }
.mascot-ambient-launch.mascot-launch-down { --launch-vertical: 1; }
.mascot-ambient-launch .egg { animation: mascot-launch 2350ms ease-in-out; }
.mascot-ambient-launch .rocket { display: block; animation: mascot-rocket 2350ms ease-in-out both; }
.mascot-ambient-celebrate .confetti { display: block; }
.mascot-ambient-celebrate .confetti i { animation: mascot-confetti 1700ms ease-out both; }
.mascot-ambient-doze .egg { animation: mascot-doze 2350ms ease-in-out; }
.mascot-ambient-doze .face i { animation: mascot-sleep-eyes 2350ms ease-in-out; }
.mascot-ambient-doze .sleep-marks { display: flex; }
.mascot-ambient-doze .sleep-marks i { animation: mascot-sleep-mark 1600ms ease-out both; }
.mascot-ambient-doze .sleep-marks i + i { animation-delay: 340ms; }
.mascot-ambient-fried-rice .fried-rice { display: block; animation: mascot-orbit 2250ms ease-in-out; }

@keyframes mascot-core-breathe { 0%, 100% { transform: scale(.92); } 50% { transform: scale(1.12); } }
@keyframes mascot-stroll { from { transform: translateY(0) rotate(-2deg); } to { transform: translateY(2px) rotate(2deg); } }
@keyframes mascot-step { from { transform: translateY(0) scaleX(.72); } to { transform: translateY(1px) scaleX(1); } }
@keyframes mascot-blink { 0%, 90%, 100% { transform: scaleY(1); } 94% { transform: scaleY(.18); } }
@keyframes mascot-peek { 0%, 100% { transform: scale(.9); } 35%, 70% { transform: scale(1.2); } }
@keyframes mascot-reach { 0%, 100% { transform: rotate(0deg) scaleX(1); } 42%, 70% { transform: rotate(var(--hand-lift, -18deg)) scaleX(1.35); } }
@keyframes mascot-rub { 0%, 100% { transform: rotate(24deg); } 45%, 72% { transform: rotate(-24deg); } }
@keyframes mascot-squint { 0%, 100% { transform: scaleY(1); } 45%, 72% { transform: scaleY(.18); } }
@keyframes mascot-sway { 0%, 100% { transform: translateX(0); } 30%, 70% { transform: translateX(3px); } }
@keyframes mascot-dangle { 0%, 100% { transform: rotate(0); } 50% { transform: rotate(calc(12deg * var(--swing-direction, 1))); } }
@keyframes mascot-show-feet { 0%, 100% { opacity: 0; } 40%, 70% { opacity: .52; } }
@keyframes mascot-salute { 0%, 100% { transform: rotate(24deg); } 42%, 72% { transform: rotate(-28deg) translateY(-2px); } }
@keyframes mascot-note { 0%, 100% { opacity: 0; transform: translateY(5px) rotate(28deg); } 25%, 65% { opacity: 1; transform: translateY(-5px) rotate(28deg); } }
@keyframes mascot-hum { 0%, 100% { transform: translateY(0); } 40%, 75% { transform: translateY(-1px); } }
@keyframes mascot-dance { 0%, 100% { transform: rotate(0); } 25% { transform: rotate(-4deg); } 75% { transform: rotate(4deg); } }
@keyframes mascot-two-step { 0%, 100% { transform: rotate(var(--dance-a, 0deg)); } 50% { transform: rotate(var(--dance-b, 0deg)); } }
@keyframes mascot-play-ball { 0%, 100% { opacity: 0; transform: translate(0, 5px); } 30%, 70% { opacity: 1; transform: translate(4px, -7px); } }
@keyframes mascot-shades { 0%, 100% { opacity: 0; transform: scaleX(.5); } 15%, 85% { opacity: .8; transform: scaleX(1); } }
@keyframes mascot-shades-core { 0%, 100% { transform: translateX(0) scale(1); } 30%, 78% { transform: translateX(-1px) scale(1.08); } }
@keyframes mascot-launch { 0%, 47%, 78%, 100% { transform: none; } 15% { transform: translateY(2px) scale(1.02, .96); } 92% { transform: translateY(2px) scale(1.03, .94); } }
@keyframes mascot-rocket { 0%, 100% { opacity: 0; transform: translateX(0) scaleX(.4); } 20%, 82% { opacity: .75; transform: translateX(calc(var(--launch-facing) * 13px)) scaleX(1); } }
@keyframes mascot-confetti { 0%, 100% { opacity: 0; transform: scale(.5); } 18%, 60% { opacity: .8; transform: translate(var(--paper-x, 0), var(--paper-y, 0)) scale(1); } }
@keyframes mascot-doze { 0%, 100% { transform: none; } 30%, 78% { transform: translateY(3px) rotate(-3deg) scale(1.02, .94); } }
@keyframes mascot-sleep-eyes { 0%, 100% { transform: none; } 28%, 82% { transform: scaleY(.2); } }
@keyframes mascot-sleep-mark { 0%, 100% { opacity: 0; transform: translateY(4px); } 24%, 67% { opacity: .75; transform: translateY(-4px); } }
@keyframes mascot-orbit { 0%, 100% { opacity: 0; transform: rotate(-18deg) scale(.8); } 30%, 75% { opacity: .4; transform: rotate(25deg) scale(1.04); } }
@keyframes mascot-press { 0%, 100% { transform: none; } 28%, 68% { transform: translateY(2px) scale(1.02, .96); } }
@keyframes mascot-shadow { 0%, 100% { opacity: 0; transform: scaleX(.72); } 30%, 65% { opacity: .28; transform: scaleX(1.04); } }
@keyframes mascot-wave { 0%, 100% { transform: rotate(24deg); } 50% { transform: rotate(-30deg); } }
@keyframes mascot-wink { 0%, 100% { transform: scaleY(1); } 48% { transform: scaleY(.15); } }
@keyframes mascot-nod { 0%, 100% { transform: none; } 40%, 70% { transform: translateY(2px); } }
@keyframes mascot-tilt { 0%, 100% { transform: none; } 42%, 70% { transform: rotate(-5deg); } }
@keyframes mascot-kick { 0%, 100% { transform: rotate(0); } 48% { transform: rotate(calc(12deg * var(--kick-direction, 1))); } }

:global(.dark) .mascot {
  --mascot-surface: #15171b;
  --mascot-rule: rgb(255 255 255 / 15%);
  --mascot-highlight: rgb(255 255 255 / 6%);
}

@media (prefers-reduced-motion: reduce) {
  .mascot,
  .mascot::before,
  .mascot * { animation: none !important; transition: none !important; }
  .mascot-held .mascot-pat { transform: scale(1.02, .98); }
  .mascot-dragging { transform: scale(.99, 1.02); }
  .mascot-ambient-celebrate .confetti { display: none; }
}
</style>
