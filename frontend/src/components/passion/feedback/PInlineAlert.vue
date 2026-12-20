<script setup lang="ts">
import type { Tone } from '../types'
import PIconButton from '../controls/PIconButton.vue'
import PIcon from '../controls/PIcon.vue'
import { toneIcon } from './toneIcon'

withDefaults(defineProps<{
  tone?: Tone; title?: string; urgent?: boolean; dismissible?: boolean; dismissLabel?: string
}>(), { tone: 'info' })
defineEmits<{ dismiss: [] }>()
</script>

<template>
  <div class="p-alert" :data-tone="tone" :role="urgent ? 'alert' : 'status'">
    <PIcon :name="toneIcon[tone]" />
    <div class="p-message"><strong v-if="title">{{ title }}</strong><slot /><slot name="actions" /></div>
    <PIconButton v-if="dismissible && dismissLabel" icon="x" size="compact" :label="dismissLabel" @click="$emit('dismiss')" />
  </div>
</template>
