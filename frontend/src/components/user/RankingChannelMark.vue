<script setup lang="ts">
import { computed } from 'vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { PIcon } from '@/components/passion'
import type { ModelRankingFamily } from '@/api/modelRanking'
import type { GroupPlatform } from '@/types'
import { getKeyGroupProvider, KEY_GROUP_PROVIDER_ICONS } from '@/utils/keyGroupProviders'
import { platformIconClass } from '@/utils/platformColors'

const props = defineProps<{
  group?: { platform: GroupPlatform; key_display_category?: string; tag?: string }
  family: ModelRankingFamily
}>()
const provider = computed(() => props.group ? getKeyGroupProvider(props.group) : props.family === 'claude' ? 'anthropic' : 'gemini')
const marks = computed(() => KEY_GROUP_PROVIDER_ICONS[provider.value])
</script>

<template>
  <span class="channel-mark" :data-provider="provider" aria-hidden="true">
    <PlatformIcon v-for="platform in marks" :key="platform" :platform="platform" :class="platformIconClass(platform)" :size="marks.length > 1 ? 'xs' : 'md'" />
    <PIcon v-if="!marks.length" :name="provider === 'image' ? 'sparkles' : 'grid'" size="small" />
  </span>
</template>

<style scoped>
.channel-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 32px;
  height: 32px;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  color: var(--p-color-text-secondary);
}
</style>
