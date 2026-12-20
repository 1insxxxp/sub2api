<script setup lang="ts">
import type { IconName } from '../types'
import PIcon from '../controls/PIcon.vue'
import PIllustration from './PIllustration.vue'

defineProps<{ title: string; description?: string; icon?: IconName; compact?: boolean; illustration?: 'empty' | 'search' }>()
</script>

<template>
  <div class="p-empty" role="status" :data-compact="compact">
    <PIllustration v-if="illustration && !compact" :scene="illustration" />
    <PIcon v-else-if="icon" :name="icon" />
    <strong>{{ title }}</strong><span v-if="description">{{ description }}</span><slot name="action" />
  </div>
</template>
