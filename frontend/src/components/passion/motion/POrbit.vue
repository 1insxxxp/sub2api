<script lang="ts">
export interface OrbitItem { id: string; label: string; short: string }
</script>
<script setup lang="ts">
import { computed, ref } from 'vue'
const props = withDefaults(defineProps<{ items: readonly OrbitItem[]; selected?: string; running?: boolean; label: string }>(), { selected: '', running: true })
const emit = defineEmits<{ select: [id: string] }>()
const hovering = ref(false)
const focused = ref(false)
const touching = ref(false)
const moving = computed(() => props.running && !hovering.value && !focused.value && !touching.value)
function focusOut(event: FocusEvent) {
  if (!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node | null)) focused.value = false
}
</script>

<template>
  <div class="p-orbit" :data-moving="moving" role="group" :aria-label="label" @pointerenter="hovering = $event.pointerType === 'mouse'" @pointerleave="hovering = false" @pointerdown="touching = $event.pointerType === 'touch'" @pointerup="touching = false" @pointercancel="touching = false" @focusin="focused = true" @focusout="focusOut">
    <div class="p-orbit-path" aria-hidden="true"></div>
    <div class="p-orbit-core" aria-hidden="true"><span>P</span><small>API</small></div>
    <div v-for="(item, index) in items" :key="item.id" class="p-orbit-arm" :style="{ '--angle': `${index * 360 / Math.max(items.length, 1)}deg` }">
      <button type="button" class="p-orbit-node" :aria-label="item.label" :title="item.label" :aria-pressed="selected === item.id" @click="emit('select', item.id)">
        <span>{{ item.short }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.p-orbit { position: relative; width: min(100%, 400px); aspect-ratio: 1; margin-inline: auto; }
.p-orbit-path { position: absolute; inset: 15%; border: 1px dashed var(--p-color-border-control); border-radius: 50%; }
.p-orbit-path::before, .p-orbit-path::after { content: ''; position: absolute; inset: 9%; border: 1px solid var(--p-color-border-control); border-radius: 50%; opacity: .45; }
.p-orbit-path::after { inset: -6%; border-style: dotted; opacity: .55; }
.p-orbit-core { position: absolute; inset: 38%; display: flex; flex-direction: column; align-items: center; justify-content: center; color: var(--p-color-brand); background: var(--p-color-surface-raised); border: 2px solid var(--p-color-brand); border-radius: 50%; box-shadow: 0 0 0 8px var(--p-color-brand-soft); }
.p-orbit-core span { font-size: 30px; line-height: 1; font-weight: 700; }
.p-orbit-core small { margin-top: 2px; font-size: 10px; font-weight: 700; }
.p-orbit-arm { position: absolute; inset: 0; pointer-events: none; animation: orbit 36s linear infinite; }
.p-orbit-node { position: absolute; top: 15%; left: 50%; display: flex; align-items: center; justify-content: center; width: 48px; height: 48px; margin: -24px; padding: 0; border: 1px solid var(--p-color-border-control); border-radius: 8px; color: var(--p-color-text); background: var(--p-color-surface-raised); box-shadow: 0 4px 12px rgb(20 50 100 / 10%); cursor: pointer; pointer-events: auto; animation: counter 36s linear infinite; }
.p-orbit-node[aria-pressed="true"] { color: var(--p-color-text); border-color: var(--p-color-border-control); background: var(--p-color-active); box-shadow: none; }
.p-orbit-node:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 3px; }
.p-orbit-node span { font-weight: 700; }
.p-orbit[data-moving="false"] :is(.p-orbit-arm, .p-orbit-node) { animation-play-state: paused; }
@keyframes orbit { from { transform: rotate(var(--angle)); } to { transform: rotate(calc(var(--angle) + 360deg)); } }
@keyframes counter { from { transform: rotate(calc(-1 * var(--angle))); } to { transform: rotate(calc(-1 * var(--angle) - 360deg)); } }
@media (prefers-reduced-motion: reduce) { .p-orbit-arm { animation: none; transform: rotate(var(--angle)); } .p-orbit-node { animation: none; transform: rotate(calc(-1 * var(--angle))); } }
</style>
