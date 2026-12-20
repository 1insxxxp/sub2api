<script setup lang="ts">
import PButton from '../controls/PButton.vue'
import PIcon from '../controls/PIcon.vue'
import PIllustration from './PIllustration.vue'

defineProps<{
  title: string; message: string; retryable?: boolean; retryLabel?: string; retrying?: boolean
  requestId?: string; illustration?: 'offline' | 'missing' | 'locked'
}>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div class="p-error-state" :aria-busy="retrying">
    <PIllustration v-if="illustration" :scene="illustration" />
    <PIcon v-else class="p-danger" name="exclamationCircle" />
    <strong class="p-danger">{{ title }}</strong>
    <p>{{ message }}</p>
    <code v-if="requestId" dir="auto">{{ requestId }}</code>
    <div v-if="(retryable && retryLabel) || $slots.actions" class="p-actions">
      <PButton v-if="retryable && retryLabel" :loading="retrying" @click="$emit('retry')">
        <template #leading><PIcon name="refresh" size="small" /></template>{{ retryLabel }}
      </PButton>
      <slot name="actions" />
    </div>
  </div>
</template>
