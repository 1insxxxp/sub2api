<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'

const props = defineProps<{ target: number; format: (value: number) => string; appear: boolean }>()
const motion = usePreferredReducedMotion()
const text = computed(() => props.format(props.target))
const strips = shallowRef<string[]>([])
let previous = props.appear ? 0 : props.target
let descending = false

// Match from the least significant digit so a carry never shifts the decimal point.
watch([text, motion], ([value, preference]) => {
  const from = previous
  previous = props.target
  if (preference === 'reduce' || from === previous) {
    strips.value = []
    return
  }
  descending = previous < from
  const oldDigits = props.format(from).match(/\d/g) ?? []
  const reels = Array.from(value).reverse().map(char => {
    if (!/\d/.test(char)) return ''
    const old = Number(oldDigits.pop() ?? 0)
    const next = Number(char)
    if (old === next) return ''
    const first = descending ? next : old
    const last = descending ? old : next
    const steps = (last - first + 10) % 10
    return Array.from({ length: steps + 1 }, (_, i) => (first + i) % 10).join('\n')
  })
  strips.value = reels.some(Boolean) ? reels.reverse() : []
}, { immediate: true })
</script>

<template>
  <span v-if="strips.length" :key="text" class="p-stat-roll" :class="{ 'is-descending': descending }"
    @animationend="strips = []">
    <template v-for="(char, index) in Array.from(text)" :key="index">
      <span v-if="strips[index]" class="p-stat-digit">
        <span class="p-stat-target">{{ char }}</span>
        <span class="p-stat-strip" aria-hidden="true" :data-reel="strips[index]" />
      </span>
      <template v-else>{{ char }}</template>
    </template>
  </span>
  <template v-else>{{ text }}</template>
</template>

<style scoped>
.p-stat-roll { font-variant-numeric: tabular-nums; }
.p-stat-digit { position: relative; display: inline-block; overflow: hidden; vertical-align: bottom; }
.p-stat-target { opacity: 0; }
.p-stat-strip {
  position: absolute;
  inset: 0 0 auto;
  white-space: pre;
  animation: digit-up 460ms cubic-bezier(.2, .65, .25, 1) both;
}
.p-stat-strip::before { content: attr(data-reel); }
.is-descending .p-stat-strip { animation-name: digit-down; }
@keyframes digit-up { from { transform: translateY(0); } to { transform: translateY(calc(1lh - 100%)); } }
@keyframes digit-down { from { transform: translateY(calc(1lh - 100%)); } to { transform: translateY(0); } }
@media (prefers-reduced-motion: reduce) {
  .p-stat-target { opacity: 1; }
  .p-stat-strip { display: none; animation: none; }
}
</style>
