<template>
  <div class="xl:hidden">
    <button
      ref="triggerRef"
      type="button"
      data-testid="channel-picker-trigger"
      class="picker-trigger transition-colors motion-reduce:transition-none flex min-h-11 w-full min-w-0 items-center justify-between gap-3 text-left xl:hidden"
      :aria-expanded="open"
      :aria-controls="dialogId"
      aria-haspopup="dialog"
      @click="openPicker"
    >
      <span class="min-w-0">
        <span class="block text-xs font-medium picker-text">{{ t(`${catalogKey}.selectChannel`) }}</span>
        <span class="mt-0.5 block text-sm font-semibold picker-text">{{ selectedChannel?.name }}</span>
        <span v-if="selectedChannel" class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
          <span class="flex flex-wrap gap-1.5">
            <AvailableChannelPlatformBadge
              v-for="platform in selectedChannel.platforms"
              :key="platform"
              :platform="platform"
            />
          </span>
          <span class="flex flex-wrap gap-x-2 gap-y-1 text-xs picker-text">
            <span>{{ t(`${catalogKey}.groupsCount`, { count: selectedChannel.groupCount }) }}</span>
            <span>{{ t(`${catalogKey}.modelsCount`, { count: selectedChannel.modelCount }) }}</span>
          </span>
        </span>
      </span>
      <PIcon name="chevronDown" />
    </button>

    <Teleport to="body">
      <Transition name="overlay">
        <div
          v-if="open"
          data-testid="channel-picker-dialog"
          :id="dialogId"
          class="picker-overlay fixed inset-0 flex items-end justify-center"
          @keydown.tab="cycleFocus"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          @click.self="closePicker"
        >
          <section data-testid="channel-picker-panel" class="overlay-motion-panel flex max-h-[calc(100dvh-3rem)] w-full flex-col overscroll-contain picker-panel pb-[max(1rem,env(safe-area-inset-bottom))]">
          <header data-testid="channel-picker-header" class="picker-header sticky top-0 p-4">
            <div class="flex items-center justify-between gap-3">
              <h2 :id="titleId" class="text-base font-semibold picker-text">{{ t(`${catalogKey}.channelPickerTitle`) }}</h2>
              <PIconButton icon="x" data-testid="channel-picker-close" :label="t('common.close')" @click="closePicker" />
            </div>
            <PSearchInput
              ref="searchRef"
              v-model="query"
              data-testid="channel-picker-search"
              :clear-label="t('common.clear')"
              name="available-channel-picker-search"
              autocomplete="off"
              :aria-label="t(`${catalogKey}.channelPickerSearch`)"
              :placeholder="t(`${catalogKey}.channelPickerSearch`)"
            />
          </header>
          <div data-testid="channel-picker-options" class="min-h-0 flex-1 overscroll-contain overflow-y-auto p-3" role="listbox" :aria-label="t(`${catalogKey}.channelPickerTitle`)">
            <p v-if="filteredChannels.length === 0" class="px-3 py-10 text-center text-sm picker-text">{{ t(`${catalogKey}.channelPickerNoResults`) }}</p>
            <button
              v-for="channel in filteredChannels"
              :key="channel.key"
              type="button"
              role="option"
              data-testid="channel-picker-option"
              class="picker-option transition-colors motion-reduce:transition-none mb-2 min-h-11 w-full text-left"
              :aria-selected="channel.key === modelValue"
              @click="select(channel.key)"
            >
              <span class="block font-semibold picker-text">{{ channel.name }}</span>
              <span class="mt-1 flex flex-wrap gap-1.5">
                <AvailableChannelPlatformBadge
                  v-for="platform in channel.platforms"
                  :key="platform"
                  :platform="platform"
                />
              </span>
              <span class="mt-1 flex gap-3 text-xs picker-text"><span>{{ t(`${catalogKey}.groupsCount`, { count: channel.groupCount }) }}</span><span>{{ t(`${catalogKey}.modelsCount`, { count: channel.modelCount }) }}</span></span>
            </button>
          </div>
          </section>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { PIcon, PIconButton, PSearchInput } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import type { CatalogChannelEntry } from './availableChannelCatalog'
import AvailableChannelPlatformBadge from './AvailableChannelPlatformBadge.vue'

const catalogKey = 'availableChannels.catalog'
const props = defineProps<{ channels: CatalogChannelEntry[]; modelValue: string | null }>()
const emit = defineEmits<{ 'update:modelValue': [key: string] }>()
const { t } = useI18n()
const open = ref(false)
const query = ref('')
const triggerRef = ref<HTMLButtonElement | null>(null)
const searchRef = ref<InstanceType<typeof PSearchInput> | null>(null)
const previousOverflow = ref('')
const openedSelectionKey = ref<string | null>(null)
const titleId = `available-channel-picker-${getCurrentInstance()?.uid ?? 0}`
const dialogId = `${titleId}-dialog`
const selectedChannel = computed(() => props.channels.find(channel => channel.key === props.modelValue) ?? null)
const filteredChannels = computed(() => {
  const term = query.value.trim().toLocaleLowerCase()
  if (!term) return props.channels
  return props.channels.filter(channel => `${channel.name} ${channel.platforms.join(' ')}`.toLocaleLowerCase().includes(term))
})

function cycleFocus(event: KeyboardEvent) {
  const panel = event.currentTarget as HTMLElement
  const controls = Array.from(panel.querySelectorAll<HTMLElement>('input, button:not(:disabled)'))
    .filter(node => getComputedStyle(node).visibility !== 'hidden')
  const first = controls[0]
  const last = controls[controls.length - 1]
  if (event.target === (event.shiftKey ? first : last)) {
    event.preventDefault()
    const target = event.shiftKey ? last : first
    target?.focus()
  }
}
function onKeydown(event: KeyboardEvent) { if (event.key === 'Escape') closePicker() }
async function openPicker() {
  query.value = ''
  openedSelectionKey.value = props.modelValue
  previousOverflow.value = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  open.value = true
  window.addEventListener('keydown', onKeydown)
  await nextTick()
  searchRef.value?.focus()
}
async function closePicker() {
  if (!open.value) return
  open.value = false
  query.value = ''
  document.body.style.overflow = previousOverflow.value
  window.removeEventListener('keydown', onKeydown)
  await nextTick()
  triggerRef.value?.focus()
}
function select(key: string) { emit('update:modelValue', key); void closePicker() }

watch(() => props.channels.map(channel => channel.key), keys => {
  if (open.value && (keys.length === 0 || (openedSelectionKey.value != null && !keys.includes(openedSelectionKey.value)))) void closePicker()
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  if (open.value) document.body.style.overflow = previousOverflow.value
})
</script>

<style scoped>
.picker-trigger, .picker-option { border-radius: var(--p-radius-control); border: 1px solid var(--p-color-border-subtle); color: var(--p-color-text); background: var(--p-color-surface); padding: 10px 12px; overflow-wrap: anywhere; }
.picker-trigger:hover, .picker-option:hover { border-color: var(--p-color-border-control); background: var(--p-color-hover); }
.picker-trigger:focus-visible, .picker-option:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.picker-option[aria-selected="true"] { color: var(--p-color-text); background: var(--p-color-active); border-color: var(--p-color-border-control); }
.picker-overlay { z-index: var(--p-layer-modal-base); background: var(--p-color-overlay); }
.picker-panel { max-width: var(--p-layout-dialog-normal); border-radius: var(--p-radius-surface) var(--p-radius-surface) 0 0; background: var(--p-color-surface); color: var(--p-color-text); box-shadow: var(--p-color-shadow-dialog); }
.picker-header { display: grid; gap: 8px; border-bottom: 1px solid var(--p-color-border-subtle); }
.text-xs.picker-text, p.picker-text { color: var(--p-color-text-secondary); }
@media (prefers-reduced-motion: reduce) {
  .picker-overlay, .picker-panel { transition: none; animation: none; }
}
</style>
