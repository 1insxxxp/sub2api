<template>
  <div data-testid="available-channels-toolbar" class="channel-toolbar">
    <div v-if="channelName" data-testid="channel-context" class="channel-context" :class="{ 'max-xl:sr-only': !channelDescription }">
      <div class="channel-title max-xl:sr-only">
        <h2 :id="headingId" data-testid="channel-detail-name">{{ channelName }}</h2>
        <AvailableChannelPlatformBadge v-for="item in channelPlatforms" :key="item" :platform="item" />
        <span>{{ t('availableChannels.catalog.groupsCount', { count: groupCount }) }}</span>
        <span>{{ t('availableChannels.catalog.modelsCount', { count: modelCount }) }}</span>
      </div>
      <p v-if="channelDescription" data-testid="channel-description">{{ channelDescription }}</p>
    </div>
    <div data-testid="channel-filter-row" class="channel-filters">
      <div data-testid="channel-search-shell" class="channel-search">
        <PSearchInput :model-value="search" data-testid="channel-search" name="available-channel-search" autocomplete="off"
          :aria-label="t('availableChannels.searchPlaceholder')" :placeholder="t('availableChannels.searchPlaceholder')"
          :clear-label="t('common.clear')" @update:model-value="emit('update:search', $event)" />
      </div>
      <PSelect :model-value="platform" :options="platformOptions" data-testid="platform-filter"
        :label="t('availableChannels.catalog.platformFilter')" @update:model-value="emit('update:platform', $event ?? '')" />
      <PIconButton data-testid="channel-refresh" variant="secondary" icon="refresh" :label="t('common.refresh')"
        :loading="loading" @click="emit('refresh')" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIconButton, PSearchInput, PSelect } from '@/components/passion'
import AvailableChannelPlatformBadge from './AvailableChannelPlatformBadge.vue'

const props = withDefaults(defineProps<{
  search: string
  platform: string
  platforms: string[]
  loading?: boolean
  channelName?: string
  channelDescription?: string
  channelPlatforms?: string[]
  groupCount?: number
  modelCount?: number
  headingId?: string
}>(), {
  loading: false,
  channelName: '',
  channelDescription: '',
  channelPlatforms: () => [],
  groupCount: 0,
  modelCount: 0,
  headingId: undefined,
})

const emit = defineEmits<{
  'update:search': [value: string]
  'update:platform': [value: string]
  refresh: []
}>()

const { t } = useI18n()

const platformOptions = computed(() => [
  { value: '', label: t('availableChannels.catalog.allPlatforms') },
  ...props.platforms.map(value => ({ value, label: value })),
])

</script>

<style scoped>
.channel-toolbar { container: channel-tools / inline-size; min-width: 0; }
.channel-context { margin-bottom: var(--p-space-12); color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.channel-title { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.channel-title h2 { color: var(--p-color-text); font: var(--p-type-section); }
.channel-context p { margin-top: 4px; white-space: pre-line; font: var(--p-type-body); }
.channel-filters { display: grid; grid-template-columns: minmax(0, 1fr) minmax(10rem, 13rem) auto; align-items: center; gap: 8px; }
.channel-search { min-width: 0; }
@container channel-tools (max-width: 520px) {
  .channel-filters { grid-template-columns: minmax(0, 1fr) auto; }
  .channel-search { grid-column: 1 / -1; }
}
</style>
