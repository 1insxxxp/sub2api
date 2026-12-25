<script setup lang="ts">
import type { AdminGroup } from '@/types'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupTagBadge from '@/components/common/GroupTagBadge.vue'

defineProps<{ group?: AdminGroup }>()
</script>

<template>
  <div v-if="group" class="key-option">
    <div class="p-controls">
      <GroupBadge :name="group.name" :platform="group.platform" :wrap-name="true"
        :subscription-type="group.subscription_type" :rate-multiplier="group.rate_multiplier"
        :peak-rate-enabled="group.peak_rate_enabled" :peak-start="group.peak_start"
        :peak-end="group.peak_end" :peak-rate-multiplier="group.peak_rate_multiplier" />
      <GroupTagBadge :tag="group.tag" :color="group.tag_color" variant="soft" />
    </div>
    <p v-if="group.description" class="p-record-meta">{{ group.description }}</p>
  </div>
</template>

<style scoped>
.key-option { flex: 1; min-width: 0; white-space: normal; }
.key-option p { margin-top: var(--p-space-4); white-space: pre-line; }
.key-option :deep([data-test=group-badge-name]) { white-space: normal; }
.key-option .p-controls :deep(.group-tag-soft) {
  border-radius: var(--p-radius-small);
  padding: 0 var(--p-space-6);
  background-image: none;
  box-shadow: none;
  animation: none;
}
.key-option :deep(.group-tag-soft)::after { display: none; }
</style>
