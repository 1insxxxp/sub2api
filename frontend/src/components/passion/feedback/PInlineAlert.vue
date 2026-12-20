<script setup lang="ts">
import type { Tone } from '../types'
withDefaults(defineProps<{ tone?: Tone; title?: string; urgent?: boolean }>(), { tone: 'info' })
</script>

<template>
  <div class="p-alert" :data-tone="tone" :role="urgent ? 'alert' : 'status'">
    <strong v-if="title">{{ title }}</strong><slot /><slot name="actions" />
  </div>
</template>
