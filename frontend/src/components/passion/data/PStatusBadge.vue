<script setup lang="ts">
import type { IconName, Tone } from '../types'
import PIcon from '../controls/PIcon.vue'
withDefaults(defineProps<{ label: string; tone?: Tone; icon?: IconName }>(), { tone: 'neutral' })
</script>

<template>
  <span class="p-status" :data-tone="tone">
    <PIcon v-if="icon" :name="icon" size="small" /><span v-else aria-hidden="true" />{{ label }}
  </span>
</template>
