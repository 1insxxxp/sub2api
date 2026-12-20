<script setup lang="ts">
import type { Tone } from '../types'
withDefaults(defineProps<{ tone?: Tone }>(), { tone: 'neutral' })
</script>

<template>
  <span class="p-badge" :data-tone="tone"><slot /></span>
</template>
