<template>
  <div
    data-testid="catalog-scroll-host"
    class="channel-catalog min-h-0"
  >
    <section
      v-if="loading && channels.length === 0"
      data-testid="catalog-loading"
      class="space-y-4 xl:grid xl:grid-cols-[240px_minmax(0,1fr)] xl:gap-4 xl:space-y-0"
      :aria-label="t(`${catalogKey}.loading`)"
      aria-busy="true"
    >
      <p class="sr-only">{{ t(`${catalogKey}.loading`) }}</p>
      <aside
        data-testid="catalog-loading-rail"
        class="hidden xl:block"
      >
        <PSkeleton shape="rect" height="72px" :lines="5" animated />
      </aside>
      <div data-testid="catalog-loading-detail" class="space-y-4">
        <PSkeleton shape="rect" height="128px" animated />
        <PSkeleton shape="rect" height="256px" animated />
      </div>
    </section>

    <section
      v-else
      :data-testid="channels.length ? 'channel-catalog-layout' : 'catalog-empty-layout'"
      class="relative min-w-0 space-y-4"
      :class="{ 'xl:grid xl:grid-cols-[240px_minmax(0,1fr)] xl:items-start xl:gap-4 xl:space-y-0': channels.length || $slots.toolbar }"
      :aria-busy="refreshing"
    >
      <PInlineAlert v-if="rateFallback" data-testid="rate-fallback-warning" tone="warning" class="xl:col-span-2">
        {{ t(catalogKey + '.rateFallback') }}
      </PInlineAlert>

      <div
        v-if="refreshing"
        data-testid="refreshing-indicator"
        class="sr-only"
        role="status"
        aria-live="polite"
      >
        {{ t(`${catalogKey}.refreshing`) }}
      </div>

      <aside
        v-if="channels.length || $slots.toolbar"
        data-testid="channel-navigation-shell"
        class="channel-rail hidden min-w-0 xl:sticky xl:top-0 xl:col-start-1 xl:block"
      >
        <header class="rail-heading">
          <h2 class="text-sm font-semibold">{{ t(catalogKey + '.channelNavigation') }}</h2>
          <p class="mt-1 text-xs channel-muted">
            {{ t(`${catalogKey}.channelsCount`, { count: channels.length }) }}
          </p>
        </header>
        <div
          v-if="channels.length"
          data-testid="channel-navigation"
          ref="channelListboxRef"
          role="listbox"
          aria-orientation="vertical"
          :aria-label="t(`${catalogKey}.channelNavigation`)"
          class="flex min-w-0 flex-col gap-1 p-2"
        >
          <button
            v-for="channel in channels"
            :key="channel.key"
            :ref="(element) => setNavButtonRef(channel.key, element)"
            type="button"
            role="option"
            data-testid="channel-nav-item"
            class="channel-option w-full min-w-0 touch-manipulation text-left motion-reduce:transition-none"
            :aria-selected="channel.key === selectedChannelKey"
            :tabindex="channel.key === selectedChannelKey ? 0 : -1"
            :aria-controls="detailRegionId"
            @click="selectedChannelKey = channel.key"
            @keydown="handleNavKeydown($event, channel.key)"
          >
            <span class="block min-w-0 break-words text-sm font-semibold [overflow-wrap:anywhere]">
              {{ channel.name }}
            </span>
            <span
              data-testid="channel-nav-platforms"
              class="mt-1.5 flex min-w-0 flex-wrap gap-1.5"
            >
              <AvailableChannelPlatformBadge
                v-for="platform in channel.platforms"
                :key="platform"
                :platform="platform"
              />
            </span>
            <span
              data-testid="channel-nav-counts"
              class="mt-2 flex gap-2 text-xs tabular-nums channel-muted"
            >
              <span>{{ t(`${catalogKey}.groupsCount`, { count: channel.groupCount }) }}</span>
              <span>{{ t(`${catalogKey}.modelsCount`, { count: channel.modelCount }) }}</span>
            </span>
          </button>
        </div>
      </aside>

      <div
        data-testid="channel-content-column"
        class="flex min-w-0 flex-col gap-4 xl:col-start-2"
      >
        <AvailableChannelPicker v-if="channels.length" v-model="selectedChannelKey" :channels="channels" />

        <div
          v-if="$slots.toolbar"
          data-testid="channel-toolbar-region"
          class="min-w-0"
        >
          <slot
            name="toolbar"
            :selected-channel="selectedChannel"
            :heading-id="detailHeadingId"
          />
        </div>

        <PEmptyState v-if="!channels.length" data-testid="catalog-empty" :illustration="emptyKind === 'no-results' ? 'search' : 'empty'"
          :title="t(emptyKind === 'no-results' ? catalogKey + '.noMatchingResults' : catalogKey + '.noChannels')" />
        <section
          v-else-if="selectedChannel || modelEntries"
          :id="detailRegionId"
          data-testid="channel-detail"
          class="min-w-0 space-y-4"
          :aria-labelledby="detailHeadingId"
        >
          <header
            v-if="selectedChannel && !$slots.toolbar"
            data-testid="channel-detail-summary"
            class="min-w-0"
          >
            <div v-if="selectedChannel" class="flex min-w-0 flex-wrap items-start justify-between gap-4">
              <div class="min-w-0 flex-1">
                <h2
                  :id="detailHeadingId"
                  data-testid="channel-detail-name"
                  class="min-w-0 text-lg font-semibold leading-7 [overflow-wrap:anywhere]"
                >
                  {{ selectedChannel.name }}
                </h2>
                <p
                  v-if="selectedChannel.description"
                  data-testid="channel-description"
                  class="mt-1 min-w-0 break-words text-sm leading-6 channel-muted"
                >
                  {{ selectedChannel.description }}
                </p>
              </div>
              <div class="flex shrink-0 flex-wrap justify-end gap-2">
                <AvailableChannelPlatformBadge
                  v-for="platform in selectedChannel.platforms"
                  :key="platform"
                  :platform="platform"
                />
              </div>
            </div>
            <div v-if="selectedChannel" class="mt-4 flex flex-wrap gap-2">
              <span class="text-xs channel-muted">
                {{ t(`${catalogKey}.groupsCount`, { count: selectedChannel.groupCount }) }}
              </span>
              <span class="text-xs channel-muted">
                {{ t(`${catalogKey}.modelsCount`, { count: selectedChannel.modelCount }) }}
              </span>
            </div>
          </header>

          <AvailableChannelModelList
            v-if="modelEntries"
            :entries="visibleModelEntries"
          />
          <AvailableChannelGroupSection
            v-else
            v-for="(group, index) in selectedChannel?.groups ?? []"
            :key="group.key"
            :group="group"
            :default-expanded="index === 0"
          />
        </section>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, nextTick, ref, watch, type ComponentPublicInstance } from 'vue'
import { PEmptyState, PInlineAlert, PSkeleton } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import AvailableChannelGroupSection from './AvailableChannelGroupSection.vue'
import AvailableChannelPicker from './AvailableChannelPicker.vue'
import AvailableChannelModelList from './AvailableChannelModelList.vue'
import AvailableChannelPlatformBadge from './AvailableChannelPlatformBadge.vue'
import { projectModelEntriesForChannel, type CatalogModelListEntry } from './availableChannelCatalog'
import type { CatalogChannelEntry } from './availableChannelCatalog'

const catalogKey = 'availableChannels.catalog'
const props = withDefaults(defineProps<{
  channels: CatalogChannelEntry[]
  loading: boolean
  refreshing: boolean
  rateFallback: boolean
  emptyKind?: 'no-data' | 'no-results'
  modelEntries?: CatalogModelListEntry[]
}>(), {
  emptyKind: 'no-data',
})

const { t } = useI18n()
const selectedChannelKey = ref<string | null>(null)
const navButtonRefs = new Map<string, HTMLButtonElement>()
const channelListboxRef = ref<HTMLElement | null>(null)
const instanceUid = getCurrentInstance()?.uid ?? 0
const detailRegionId = `available-channel-detail-${instanceUid}`
const detailHeadingId = `${detailRegionId}-heading`

const selectedChannel = computed(() => (
  props.channels.find((channel) => channel.key === selectedChannelKey.value) ?? null
))
const visibleModelEntries = computed(() => {
  if (!props.modelEntries) return []
  return projectModelEntriesForChannel(props.modelEntries, selectedChannelKey.value)
})

watch(
  () => props.channels.map((channel) => channel.key),
  async (keys) => {
    const focusWasInListbox = channelListboxRef.value?.contains(document.activeElement) ?? false
    let selectionChanged = false
    if (selectedChannelKey.value == null || !keys.includes(selectedChannelKey.value)) {
      selectedChannelKey.value = keys[0] ?? null
      selectionChanged = true
    }
    if (selectionChanged && focusWasInListbox && selectedChannelKey.value != null) {
      await nextTick()
      navButtonRefs.get(selectedChannelKey.value)?.focus()
    }
  },
  { immediate: true },
)

function setNavButtonRef(
  key: string,
  element: Element | ComponentPublicInstance | null,
): void {
  if (element instanceof HTMLButtonElement) {
    navButtonRefs.set(key, element)
  } else {
    navButtonRefs.delete(key)
  }
}

async function selectAndFocus(index: number): Promise<void> {
  const channel = props.channels[index]
  if (!channel) return
  selectedChannelKey.value = channel.key
  await nextTick()
  navButtonRefs.get(channel.key)?.focus()
}

function handleNavKeydown(event: KeyboardEvent, currentKey: string): void {
  const currentIndex = props.channels.findIndex((channel) => channel.key === currentKey)
  if (currentIndex < 0) return

  let nextIndex: number | null = null
  switch (event.key) {
    case 'ArrowDown':
      nextIndex = Math.min(currentIndex + 1, props.channels.length - 1)
      break
    case 'ArrowUp':
      nextIndex = Math.max(currentIndex - 1, 0)
      break
    case 'Home':
      nextIndex = 0
      break
    case 'End':
      nextIndex = props.channels.length - 1
      break
    default:
      return
  }

  event.preventDefault()
  void selectAndFocus(nextIndex)
}
</script>

<style scoped>
.channel-catalog { min-width: 0; overflow-wrap: anywhere; }
.channel-rail { padding-inline-end: 12px; border-inline-end: 1px solid var(--p-color-border-subtle); }
.rail-heading { padding: 0 16px 8px; }
.channel-muted { color: var(--p-color-text-secondary); }
.channel-option { border-radius: var(--p-radius-control); padding: 10px; }
.channel-option:hover { background: var(--p-color-hover); }
.channel-option:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.channel-option[aria-selected="true"] { background: var(--p-color-brand-soft); color: var(--p-color-brand); }
</style>
