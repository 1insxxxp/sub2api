<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PBadge, PIcon } from '@/components/passion'
import { requestTypeBadgeClass, requestTypeLabelKey, type UsageRequestKind } from '@/utils/errorBadges'

defineProps<{ kind: UsageRequestKind | null }>()
const { t } = useI18n()
</script>

<template>
  <PBadge v-if="kind === 'sync' || kind === 'stream'" data-testid="request-type-badge"
    class="usage-request-badge" :data-kind="kind" :tone="kind === 'stream' ? 'info' : 'neutral'">
    <PIcon :name="kind === 'stream' ? 'bolt' : 'arrowsUpDown'" size="small" />
    {{ t(requestTypeLabelKey(kind)) }}
  </PBadge>
  <span v-else-if="kind" data-testid="request-type-badge" :data-kind="kind"
    class="inline-flex items-center rounded px-2 py-0.5 text-xs font-medium" :class="requestTypeBadgeClass(kind)">
    {{ t(requestTypeLabelKey(kind)) }}
  </span>
  <span v-else class="text-sm text-gray-400 dark:text-gray-500">-</span>
</template>

<style scoped>
.usage-request-badge {
  display: inline-flex;
  align-items: center;
  gap: var(--p-space-4);
  font-weight: 600;
  white-space: nowrap;
  vertical-align: middle;
}
.usage-request-badge[data-kind='sync'] {
  --ink: var(--p-color-text);
  --tint: var(--p-color-active);
}
.usage-request-badge .p-icon { --p-icon: 14px; stroke-width: 2; }
</style>
