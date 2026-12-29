<template>
  <section
    data-testid="channel-group"
    class="channel-group-section relative min-w-0 overflow-hidden border border-l-4 [contain-intrinsic-size:auto_480px] [content-visibility:auto]"
    :class="accentClass"
    :aria-labelledby="groupHeadingId"
  >
    <h3 :id="groupHeadingId" data-testid="group-semantic-heading" class="sr-only">
      {{ group.name }}
    </h3>
    <GroupTagBadge :tag="group.tag" :color="group.tagColor" variant="soft" class="!absolute right-0 top-0 z-10" />
    <button
      type="button"
      data-testid="group-toggle"
      class="channel-group-toggle flex min-h-11 w-full min-w-0 items-start justify-between gap-3 px-4 py-4 text-left transition-colors motion-reduce:transition-none sm:px-5 xl:hidden"
      :class="group.tag ? 'pr-32 sm:pr-32' : 'pr-4 sm:pr-5'"
      :aria-expanded="expanded"
      :aria-controls="bodyId"
      @click="toggleExpanded"
    >
      <span class="min-w-0 flex-1">
        <GroupBadge
          :name="group.name"
          :platform="asPlatform(group.platform)"
          :subscription-type="asSubscriptionType(group.subscriptionType)"
          :rate-multiplier="group.defaultRate"
          :user-rate-multiplier="group.userRate"
          :always-show-rate="true"
          :wrap-name="true"
        />

        <span class="mt-2 flex flex-wrap items-center gap-1.5">
          <span
            class="channel-group-meta channel-group-meta--access rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ group.isExclusive ? t(`${catalogKey}.exclusiveGroup`) : t(`${catalogKey}.publicGroup`) }}
          </span>
          <span
            v-if="group.subscriptionType === 'subscription'"
            class="channel-group-meta rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ t(`${catalogKey}.subscriptionGroup`) }}
          </span>
          <span class="channel-group-meta channel-group-meta--count text-xs">
            {{ t(`${catalogKey}.modelsCount`, { count: group.modelCount }) }}
          </span>
          <span
            v-if="peakWindow"
            class="channel-group-meta channel-group-meta--peak rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ peakWindow }}
          </span>
        </span>
      </span>

      <svg
        class="mt-1 h-5 w-5 shrink-0 text-gray-400 transition-transform motion-reduce:transition-none xl:hidden"
        :class="expanded ? 'rotate-180' : ''"
        viewBox="0 0 20 20"
        fill="none"
        aria-hidden="true"
      >
        <path d="m5 7.5 5 5 5-5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>

    <header
      data-testid="group-desktop-header"
      class="hidden min-w-0 items-start justify-between gap-3 px-5 py-4 xl:flex"
      :class="group.tag ? 'pr-32' : 'pr-5'"
    >
      <span class="min-w-0 flex-1">
        <GroupBadge
          :name="group.name"
          :platform="asPlatform(group.platform)"
          :subscription-type="asSubscriptionType(group.subscriptionType)"
          :rate-multiplier="group.defaultRate"
          :user-rate-multiplier="group.userRate"
          :always-show-rate="true"
          :wrap-name="true"
        />

        <span class="mt-2 flex flex-wrap items-center gap-1.5">
          <span
            class="channel-group-meta channel-group-meta--access rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ group.isExclusive ? t(`${catalogKey}.exclusiveGroup`) : t(`${catalogKey}.publicGroup`) }}
          </span>
          <span
            v-if="group.subscriptionType === 'subscription'"
            class="channel-group-meta rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ t(`${catalogKey}.subscriptionGroup`) }}
          </span>
          <span class="channel-group-meta channel-group-meta--count text-xs">
            {{ t(`${catalogKey}.modelsCount`, { count: group.modelCount }) }}
          </span>
          <span
            v-if="peakWindow"
            class="channel-group-meta channel-group-meta--peak rounded-md border px-2 py-0.5 text-xs font-medium"
          >
            {{ peakWindow }}
          </span>
        </span>
      </span>
    </header>

    <div
      :id="bodyId"
      data-testid="group-body"
      class="channel-group-body grid-cols-1 gap-4 border-t p-4 sm:p-5 xl:grid"
      :class="expanded ? 'grid' : 'hidden'"
    >
      <div
        data-testid="desktop-price-columns"
        class="col-span-full hidden min-w-0 gap-4 border-b border-gray-200 px-3 pb-2 text-xs font-semibold text-gray-500 dark:border-dark-600 dark:text-gray-400 xl:grid xl:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(88px,0.5fr)_minmax(72px,0.4fr)]"
        aria-hidden="true"
      >
        <span>{{ t(`${catalogKey}.modelColumn`) }}</span>
        <span>{{ t(`${catalogKey}.officialPrice`) }}</span>
        <span class="text-primary-700 dark:text-primary-200">{{ t(`${catalogKey}.sitePrice`) }}</span>
        <span>{{ t(`${catalogKey}.effectiveRate`) }}</span>
        <span>{{ t(`${catalogKey}.detailsColumn`) }}</span>
      </div>
      <AvailableChannelModelPrice
        v-for="model in group.models"
        :key="model.key"
        :model="model"
      />
      <div
        v-if="group.models.length === 0"
        data-testid="group-empty"
        class="channel-group-empty col-span-full rounded-xl border border-dashed px-4 py-8 text-center text-sm"
      >
        {{ t(`${catalogKey}.noModelsInGroup`) }}
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { useAppStore } from '@/stores/app'
import { formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupTagBadge from '@/components/common/GroupTagBadge.vue'
import AvailableChannelModelPrice from './AvailableChannelModelPrice.vue'
import type { CatalogGroupEntry } from './availableChannelCatalog'

const catalogKey = 'availableChannels.catalog'
const props = withDefaults(defineProps<{
  group: CatalogGroupEntry
  defaultExpanded?: boolean
}>(), {
  defaultExpanded: false,
})

const { t } = useI18n()
const appStore = useAppStore()
const expanded = ref(props.defaultExpanded)
const autoExpanded = ref(props.defaultExpanded)
const userControlled = ref(false)
const instanceUid = getCurrentInstance()?.uid ?? 0

function toggleExpanded(): void {
  expanded.value = !expanded.value
  autoExpanded.value = false
  userControlled.value = true
}

function safeId(value: string): string {
  const normalized = value
    .toLocaleLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return normalized || 'group'
}

function asPlatform(value: string): GroupPlatform {
  return value as GroupPlatform
}

function asSubscriptionType(value: string): SubscriptionType {
  return value as SubscriptionType
}

const bodyId = computed(() => `available-channel-group-${safeId(props.group.key)}-${instanceUid}`)
const groupHeadingId = computed(() => `${bodyId.value}-heading`)

watch(
  () => props.defaultExpanded,
  (isDefault, wasDefault) => {
    if (userControlled.value) return
    if (isDefault && !wasDefault) {
      expanded.value = true
      autoExpanded.value = true
    } else if (!isDefault && wasDefault && autoExpanded.value) {
      expanded.value = false
      autoExpanded.value = false
    }
  },
)

const peakWindow = computed(() => {
  const peak = props.group.peak
  if (!peak) return ''
  return formatPeakRateWindow(
    {
      peak_rate_enabled: true,
      peak_start: peak.start,
      peak_end: peak.end,
      peak_rate_multiplier: peak.factor,
    },
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset),
  )
})

const accentClass = computed(() => {
  switch (props.group.platform) {
    case 'anthropic':
      return 'border-l-orange-400'
    case 'gemini':
      return 'border-l-sky-400'
    case 'antigravity':
      return 'border-l-violet-400'
    case 'grok':
      return 'border-l-zinc-500'
    case 'composite':
      return 'border-l-cyan-400'
    default:
      return 'border-l-emerald-400'
  }
})
</script>

<style scoped>
.channel-group-section {
  border-top-color: var(--p-color-border-subtle);
  border-inline-end-color: var(--p-color-border-subtle);
  border-block-end-color: var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  box-shadow: none;
}

.channel-group-section :deep(.group-badge-wrap) {
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--p-color-text);
}

.channel-group-toggle:hover { background: var(--p-color-hover); }
.channel-group-toggle:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: -2px; }
.channel-group-body { border-color: var(--p-color-border-subtle); background: var(--p-color-surface-muted); }

.channel-group-meta {
  border-color: var(--p-color-border-subtle);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}

.channel-group-meta--count { border-color: transparent; background: transparent; }
.channel-group-meta--peak { color: var(--p-color-warning); }
.channel-group-empty { border-color: var(--p-color-border-subtle); background: var(--p-color-surface); color: var(--p-color-text-secondary); }

.channel-group-section :deep(.group-tag-badge) {
  animation: none;
  border-radius: var(--p-radius-small);
  box-shadow: none;
}
</style>
