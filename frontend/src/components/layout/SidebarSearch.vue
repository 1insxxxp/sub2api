<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute } from 'vue-router'
import { PIcon, PSearchInput } from '@/components/passion'
import { sanitizeSvg } from '@/utils/sanitize'
import { sidebarSearchResults, type SidebarSearchSection } from '@/utils/sidebar-search'

const props = defineProps<{ sections: SidebarSearchSection[] }>()
const emit = defineEmits<{ navigate: [path: string] }>()
const { t } = useI18n()
const route = useRoute()
const listId = useId()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLDialogElement>()
const field = ref<InstanceType<typeof PSearchInput>>()
const list = ref<HTMLElement>()
const opened = ref(false)
const query = ref('')
const active = ref(0)
const results = computed(() => sidebarSearchResults(props.sections, query.value))

async function open() {
  if (opened.value || !trigger.value || !panel.value) return
  const bounds = trigger.value.getBoundingClientRect()
  for (const key of ['left', 'top', 'width', 'height'] as const) {
    panel.value.style.setProperty(`--find-${key}`, `${bounds[key]}px`)
  }
  opened.value = true
  await nextTick()
  if (!opened.value) return
  panel.value?.showModal()
  field.value?.focus({ preventScroll: true })
}

function close() {
  if (panel.value?.open) panel.value.close()
  opened.value = false
  query.value = ''
  active.value = 0
}

watch(() => route.fullPath, close)
onBeforeUnmount(close)
watch(results, () => {
  active.value = 0
  if (list.value) list.value.scrollTop = 0
})

useEventListener(window, 'keydown', (event) => {
  if (opened.value || event.defaultPrevented || event.isComposing || event.repeat || event.key.toLowerCase() !== 'f') return
  if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return
  const target = event.target
  if (target instanceof HTMLElement && (
    target.isContentEditable || target.closest('input, textarea, select, [role="textbox"], [role="combobox"]')
  )) return
  if (document.querySelector('dialog[open], [aria-modal="true"]')) return
  event.preventDefault()
  open()
})

function handleKey(event: KeyboardEvent) {
  if (event.isComposing) return
  if (event.key === 'Escape') {
    event.preventDefault()
    close()
    return
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  event.preventDefault()
  const count = results.value.length
  if (!count) return
  active.value = (active.value + (event.key === 'ArrowDown' ? 1 : -1) + count) % count
  list.value?.children[active.value]?.scrollIntoView({ block: 'nearest' })
}

function selectActive() {
  list.value?.querySelector<HTMLElement>('[aria-selected="true"]')?.click()
}
</script>

<template>
  <button ref="trigger" type="button" class="sidebar-find" aria-haspopup="dialog" aria-keyshortcuts="F"
    :aria-label="t('nav.findPage')" :aria-expanded="opened" @click="open">
    <PIcon name="search" />
    <span>{{ t('nav.findPage') }}</span>
    <kbd aria-hidden="true">F</kbd>
  </button>
  <dialog ref="panel" class="sidebar-find-panel" :aria-label="t('nav.findPage')"
    @cancel.prevent="close" @click.self="close">
    <div v-if="opened">
      <PSearchInput ref="field" v-model="query" :label="t('nav.findPage')" :placeholder="t('nav.findPage')"
        :clearable="false" :clear-label="t('common.clear')" autocomplete="off" role="combobox"
        aria-autocomplete="list" aria-expanded="true" :aria-controls="listId"
        :aria-activedescendant="results.length ? listId + '-' + active : undefined"
        @keydown="handleKey" @search="$event.reason === 'enter' && selectActive()">
        <template #suffix>
          <button type="button" :aria-label="t('common.close')" @click="close"><kbd>Esc</kbd></button>
        </template>
      </PSearchInput>
      <div :id="listId" ref="list" role="listbox" :aria-label="t('nav.findPage')" class="find-list">
        <component :is="item.externalUrl ? 'a' : RouterLink" v-for="({ item, group }, index) in results"
          :id="listId + '-' + index" :key="item.path" class="find-option" role="option" tabindex="-1"
          v-bind="item.externalUrl ? { href: item.externalUrl, target: '_blank', rel: 'noopener noreferrer' } : { to: item.path }"
          :aria-selected="index === active" @pointermove="active = index" @mousedown.prevent
          @click="emit('navigate', item.path); close()">
          <span v-if="item.iconSvg" class="find-icon" aria-hidden="true" v-html="sanitizeSvg(item.iconSvg)" />
          <component :is="item.icon" v-else class="find-icon" aria-hidden="true" />
          <span class="find-label"><span class="truncate">{{ item.label }}</span><span class="truncate">{{ group }}</span></span>
        </component>
      </div>
      <p v-if="!results.length" role="status">{{ t('nav.noMatchingPages') }}</p>
    </div>
  </dialog>
</template>

<style scoped>
.sidebar-find, .sidebar-find-panel {
  color: var(--p-color-text);
  background: var(--p-color-surface);
  border: 1px solid var(--p-color-border-subtle);
  font: var(--p-type-body);
}
.sidebar-find {
  display: flex;
  flex: none;
  align-items: center;
  gap: var(--p-space-12);
  height: 38px;
  margin: 2px var(--p-space-8) 0;
  padding: 0 var(--p-space-6) 0 var(--p-space-12);
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-disabled);
}
.sidebar-find:hover { border-color: var(--p-color-border-control); color: var(--p-color-text-secondary); }
kbd {
  display: grid;
  place-items: center;
  min-width: 22px;
  height: 22px;
  margin-inline-start: auto;
  padding-inline: var(--p-space-4);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-small);
  color: var(--p-color-text);
  font: 400 12px/16px var(--p-font-sans);
}
.sidebar-find-panel {
  --find-list-height: min(296px, calc(100dvh - var(--p-size-header) - 64px));
  --find-expand-duration: 220ms;
  position: fixed;
  inset: calc(var(--p-size-header) - 4px) auto auto 2px;
  width: min(388px, calc(100vw - 8px));
  margin: 0;
  padding: 0;
  overflow: hidden;
  border-radius: var(--p-radius-surface);
  box-shadow: var(--p-color-shadow-popover);
}
.sidebar-find-panel::backdrop { background: color-mix(in srgb, var(--p-color-surface) 62%, transparent); }
.sidebar-find-panel .p-query :deep(.p-input) {
  height: 50px;
  gap: var(--p-space-12);
  padding: 0 var(--p-space-12) 0 var(--p-space-20);
  background: transparent;
  border: 0;
  border-bottom: 1px solid var(--p-color-border-subtle);
  border-radius: 0;
  box-shadow: none;
  outline: none;
}
.sidebar-find-panel button { padding: var(--p-space-6) 0; }
.sidebar-find-panel button:hover kbd { background: var(--p-color-hover); }
.find-list {
  max-height: var(--find-list-height);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.find-list:not(:empty) { padding: var(--p-space-4); }
.find-option {
  display: flex;
  align-items: center;
  gap: var(--p-space-12);
  height: 48px;
  padding-inline: var(--p-space-16);
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-secondary);
}
.find-option[aria-selected="true"] { background: var(--workspace-nav-hover); }
:is(html[data-theme="dark"]) .find-option[aria-selected="true"] { background: var(--workspace-nav-selected); }
.find-icon, .find-icon :deep(svg) { flex: none; width: 16px; height: 16px; }
.find-label { display: grid; min-width: 0; font: 400 13px/16px var(--p-font-sans); }
.find-label > :first-child { font-weight: 500; color: var(--p-color-text); }
.sidebar-find-panel p { padding: var(--p-space-24); text-align: center; color: var(--p-color-text-secondary); }
@media (prefers-reduced-motion: no-preference) {
  .sidebar-find-panel[open] {
    animation: find-expand var(--find-expand-duration) var(--p-motion-easing);
  }
  .sidebar-find-panel[open]::backdrop {
    animation: find-fade var(--p-motion-overlay-enter) ease-out;
  }
  .sidebar-find-panel[open] .p-query :deep(.p-input) {
    animation: find-field var(--find-expand-duration) var(--p-motion-easing);
  }
  .sidebar-find-panel[open] .find-list {
    animation: find-results var(--p-motion-overlay-enter) var(--p-motion-easing) 16ms backwards;
  }
  @keyframes find-expand {
    from {
      left: var(--find-left);
      top: var(--find-top);
      width: var(--find-width);
      max-height: var(--find-height);
      border-radius: var(--p-radius-control);
      box-shadow: none;
    }
    to { max-height: calc(52px + var(--find-list-height)); }
  }
  @keyframes find-field {
    from {
      height: calc(var(--find-height) - 2px);
      padding-inline: var(--p-space-12) var(--p-space-6);
      border-bottom-color: transparent;
    }
  }
  @keyframes find-fade { from { opacity: 0; } }
  @keyframes find-results {
    from { opacity: 0; transform: translateY(calc(-1 * var(--p-motion-max-translate))); }
  }
}
</style>
