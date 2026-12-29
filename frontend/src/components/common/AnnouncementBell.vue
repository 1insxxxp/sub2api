<template>
  <div class="announcement-trigger">
    <PIconButton
      data-test="announcement-drawer-trigger"
      icon="bell"
      :label="t('announcements.title')"
      :aria-expanded="isDrawerOpen"
      aria-controls="announcement-drawer"
      @click="openDrawer"
    />
    <span v-if="unreadCount > 0" class="announcement-unread-dot" aria-hidden="true" />

    <Teleport to="body">
      <Transition name="announcement-drawer">
        <div
          v-if="isDrawerOpen"
          class="announcement-drawer-backdrop"
          data-test="announcement-drawer-backdrop"
          @click.self="closeDrawer"
        >
          <aside
            id="announcement-drawer"
            ref="drawerRef"
            class="announcement-drawer-panel"
            role="dialog"
            aria-modal="true"
            tabindex="-1"
            aria-labelledby="announcement-drawer-title"
            @keydown.tab="trapDrawerFocus"
          >
            <header class="announcement-drawer-header">
              <button
                v-if="selectedAnnouncement"
                ref="backButton"
                type="button"
                class="announcement-drawer-back"
                :aria-label="t('common.back')"
                @click="closeDetail"
              >
                <Icon name="arrowLeft" size="sm" />
              </button>
              <div class="min-w-0 flex-1">
                <h2 id="announcement-drawer-title" class="announcement-drawer-title">
                  {{ selectedAnnouncement ? selectedAnnouncement.title : t('announcements.title') }}
                </h2>
                <p v-if="!selectedAnnouncement && unreadCount > 0" class="announcement-drawer-summary">
                  <span>{{ unreadCount }}</span> {{ t('announcements.unread') }}
                </p>
                <p v-else-if="selectedAnnouncement" class="announcement-drawer-summary">
                  {{ formatRelativeWithDateTime(selectedAnnouncement.created_at) }}
                  <span class="announcement-detail-status">
                    {{ selectedAnnouncement.read_at ? t('announcements.read') : t('announcements.unread') }}
                  </span>
                </p>
              </div>
              <div class="announcement-drawer-header-actions">
                <button
                  v-if="!selectedAnnouncement && unreadCount > 0"
                  type="button"
                  class="announcement-mark-all"
                  :disabled="loading"
                  @click="markAllAsRead"
                >
                  {{ t('announcements.markAllRead') }}
                </button>
                <button
                  type="button"
                  class="announcement-close"
                  :aria-label="t('common.close')"
                  @click="closeDrawer"
                >
                  <Icon name="x" size="sm" />
                </button>
              </div>
            </header>

            <div v-if="loading && !announcements.length" class="announcement-drawer-loading" role="status">
              <span class="announcement-loader" aria-hidden="true" />
              <span>{{ t('common.loading') }}</span>
            </div>

            <div v-else-if="selectedAnnouncement" class="announcement-drawer-detail">
              <div
                class="markdown-body announcement-markdown-body"
                v-html="renderMarkdown(selectedAnnouncement.content)"
              />
              <footer class="announcement-drawer-detail-footer">
                <span>{{ selectedAnnouncement.read_at ? t('announcements.readStatus') : t('announcements.markReadHint') }}</span>
                <button
                  v-if="!selectedAnnouncement.read_at"
                  type="button"
                  class="announcement-mark-read"
                  @click="markAsReadAndClose(selectedAnnouncement.id)"
                >
                  <Icon name="check" size="sm" />
                  {{ t('announcements.markRead') }}
                </button>
              </footer>
            </div>

            <div v-else-if="announcements.length" class="announcement-drawer-list" role="list">
              <button
                v-for="item in announcements"
                :key="item.id"
                :data-announcement-id="item.id"
                type="button"
                class="announcement-row"
                :class="{ 'announcement-row-unread': !item.read_at }"
                role="listitem"
                @click="openDetail(item)"
              >
                <span class="announcement-row-indicator" :class="{ 'is-unread': !item.read_at }" aria-hidden="true">
                  <Icon :name="item.read_at ? 'check' : 'bell'" size="sm" />
                </span>
                <span class="announcement-row-copy">
                  <span class="announcement-row-title">{{ item.title }}</span>
                  <span class="announcement-row-preview">{{ previewText(item.content) }}</span>
                  <time class="announcement-row-time">{{ formatRelativeTime(item.created_at) }}</time>
                </span>
                <Icon name="chevronRight" size="sm" class="announcement-row-chevron" />
              </button>
            </div>

            <div v-else class="announcement-drawer-empty">
              <span class="announcement-empty-icon"><Icon name="inbox" size="lg" /></span>
              <p>{{ t('announcements.empty') }}</p>
              <span>{{ t('announcements.emptyDescription') }}</span>
            </div>
          </aside>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeTime, formatRelativeWithDateTime } from '@/utils/format'
import type { UserAnnouncement } from '@/types'
import { PIconButton } from '@/components/passion'
import Icon from '@/components/icons/Icon.vue'
import '@/styles/announcement-markdown.css'

const { t } = useI18n()
const appStore = useAppStore()
const announcementStore = useAnnouncementStore()
marked.setOptions({ breaks: true, gfm: true })

const { announcements, loading } = storeToRefs(announcementStore)
const unreadCount = computed(() => announcementStore.unreadCount)
const isDrawerOpen = ref(false)
const selectedAnnouncement = ref<UserAnnouncement | null>(null)
const drawerRef = ref<HTMLElement | null>(null)
const backButton = ref<HTMLButtonElement | null>(null)
let drawerTrigger: HTMLElement | null = null

function renderMarkdown(content: string): string {
  if (!content) return ''
  return DOMPurify.sanitize(marked.parse(content) as string)
}

function previewText(content: string): string {
  return content.replace(/[#>*_`~\-[\]()!]/g, ' ').replace(/\s+/g, ' ').trim().slice(0, 120)
}

function openDrawer(event: MouseEvent) {
  if (announcementStore.manualPanelOpen) return
  drawerTrigger = event.currentTarget instanceof HTMLElement ? event.currentTarget : null
  selectedAnnouncement.value = null
  isDrawerOpen.value = true
  announcementStore.manualPanelOpen = true
  void nextTick(() => focusDrawerStart())
}

function closeDrawer() {
  isDrawerOpen.value = false
  announcementStore.manualPanelOpen = false
  selectedAnnouncement.value = null
  const focusTarget = drawerTrigger
  drawerTrigger = null
  void nextTick(() => {
    if (focusTarget?.isConnected) focusTarget.focus()
  })
}

function closeDetail() {
  const id = selectedAnnouncement.value?.id
  selectedAnnouncement.value = null
  void nextTick(() => {
    const row = drawerRef.value?.querySelector<HTMLElement>(`[data-announcement-id="${id}"]`)
    if (row) row.focus()
    else focusDrawerStart()
  })
}

async function openDetail(announcement: UserAnnouncement) {
  selectedAnnouncement.value = announcement
  if (!announcement.read_at) await markAsRead(announcement.id)
}

watch(backButton, button => button?.focus(), { flush: 'post' })

async function markAsRead(id: number) {
  try {
    const marked = await announcementStore.markAsRead(id)
    if (!marked) appStore.showError(t('common.unknownError'))
    return marked
  } catch (error: any) {
    appStore.showError(error?.message || t('common.unknownError'))
    return false
  }
}

async function markAsReadAndClose(id: number) {
  if (!await markAsRead(id)) return
  appStore.showSuccess(t('announcements.markedAsRead'))
  closeDetail()
}

async function markAllAsRead() {
  try {
    await announcementStore.markAllAsRead()
    appStore.showSuccess(t('announcements.allMarkedAsRead'))
  } catch (error: any) {
    appStore.showError(error?.message || t('common.unknownError'))
  }
}

function handleEscape(event: KeyboardEvent) {
  if (!isDrawerOpen.value || event.key !== 'Escape' || event.defaultPrevented || event.isComposing) return
  event.preventDefault()
  if (selectedAnnouncement.value) closeDetail()
  else closeDrawer()
}

function focusDrawerStart() {
  const firstFocusable = drawerRef.value?.querySelector<HTMLElement>(
    'button:not(:disabled), a[href], [tabindex]:not([tabindex="-1"])',
  )
  ;(firstFocusable ?? drawerRef.value)?.focus()
}

function trapDrawerFocus(event: KeyboardEvent) {
  const panel = drawerRef.value
  if (!panel) return
  const focusable = Array.from(panel.querySelectorAll<HTMLElement>(
    'button:not(:disabled), a[href], [tabindex]:not([tabindex="-1"])',
  ))
  if (focusable.length === 0) {
    event.preventDefault()
    panel.focus()
    return
  }

  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}

watch(isDrawerOpen, (open, _, onCleanup) => {
  if (!open) return
  document.addEventListener('keydown', handleEscape)
  onCleanup(() => document.removeEventListener('keydown', handleEscape))
})
onBeforeUnmount(() => {
  if (!isDrawerOpen.value) return
  announcementStore.manualPanelOpen = false
  if (!announcementStore.currentPopup) document.body.style.overflow = ''
})

watch(
  [() => announcementStore.manualPanelOpen, () => announcementStore.currentPopup],
  ([drawer, popup]) => {
    document.body.style.overflow = drawer || popup ? 'hidden' : ''
  },
)
</script>

<style scoped>
.announcement-trigger { position: relative; display: flex; }
.announcement-unread-dot {
  position: absolute;
  bottom: calc(50% + var(--p-space-4));
  left: calc(50% + var(--p-space-4));
  pointer-events: none;
  width: 0.5rem;
  height: 0.5rem;
  border: 1px solid var(--p-color-surface, white);
  border-radius: 50%;
  background: var(--p-color-danger);
}
.announcement-drawer-backdrop {
  position: fixed;
  z-index: 100;
  inset: 0;
  display: flex;
  justify-content: flex-end;
  background: rgb(15 23 42 / 36%);
  backdrop-filter: blur(2px);
}
.announcement-drawer-panel {
  display: flex;
  width: min(30rem, 100vw);
  height: 100%;
  flex-direction: column;
  overflow: hidden;
  border-left: 1px solid var(--p-color-border-subtle, rgb(148 163 184 / 24%));
  background: var(--p-color-surface, #fff);
  color: var(--p-color-text, #0f172a);
  box-shadow: -16px 0 44px rgb(15 23 42 / 14%);
}
.announcement-drawer-header {
  display: flex;
  flex: none;
  align-items: center;
  gap: 0.75rem;
  padding: 1rem 1.25rem;
  border-bottom: 1px solid var(--p-color-border-subtle, #e5e7eb);
}
.announcement-drawer-title {
  overflow: hidden;
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.announcement-drawer-summary {
  margin: 0.25rem 0 0;
  color: var(--p-color-text-secondary, #64748b);
  font-size: 0.75rem;
}
.announcement-drawer-summary > span:first-child { color: var(--p-color-brand, #2563eb); font-weight: 600; }
.announcement-detail-status { margin-left: 0.5rem; }
.announcement-drawer-header-actions { display: flex; flex: 0 0 auto; align-items: center; gap: 0.5rem; }
.announcement-drawer-back,
.announcement-close {
  display: inline-grid;
  width: 2.25rem;
  height: 2.25rem;
  flex: 0 0 auto;
  place-items: center;
  border: 1px solid transparent;
  border-radius: 0.5rem;
  color: var(--p-color-text-secondary, #64748b);
}
.announcement-drawer-back:hover,
.announcement-close:hover { border-color: var(--p-color-border-subtle, #e5e7eb); background: var(--p-color-hover, #f3f4f6); color: var(--p-color-text, #0f172a); }
.announcement-mark-all,
.announcement-mark-read {
  display: inline-flex;
  min-height: 2.25rem;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  padding: 0.4rem 0.7rem;
  border: 1px solid var(--p-color-border-subtle, #dbe1e8);
  border-radius: 0.5rem;
  color: var(--p-color-text, #0f172a);
  font-size: 0.75rem;
  font-weight: 500;
}
.announcement-mark-all:hover,
.announcement-mark-read:hover { background: var(--p-color-hover, #f3f4f6); }
.announcement-mark-all:disabled { cursor: wait; opacity: 0.55; }
.announcement-drawer-list { min-height: 0; flex: 1; overflow-y: auto; padding: 0.5rem; }
.announcement-row {
  display: flex;
  width: 100%;
  min-height: 5.25rem;
  align-items: flex-start;
  gap: 0.75rem;
  padding: 0.8rem 0.75rem;
  border: 1px solid transparent;
  border-radius: 0.5rem;
  text-align: left;
  transition: background-color 140ms ease, border-color 140ms ease;
}
.announcement-row:hover { background: var(--p-color-hover, #f3f4f6); }
.announcement-row-unread { border-color: color-mix(in srgb, var(--p-color-brand, #2563eb) 14%, transparent); background: color-mix(in srgb, var(--p-color-brand, #2563eb) 4%, transparent); }
.announcement-row-indicator {
  display: grid;
  width: 2rem;
  height: 2rem;
  flex: 0 0 auto;
  place-items: center;
  border: 1px solid var(--p-color-border-subtle, #e5e7eb);
  border-radius: 0.5rem;
  color: var(--p-color-text-tertiary, #94a3b8);
}
.announcement-row-indicator.is-unread { border-color: color-mix(in srgb, var(--p-color-brand, #2563eb) 24%, transparent); color: var(--p-color-brand, #2563eb); }
.announcement-row-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; gap: 0.18rem; }
.announcement-row-title { overflow: hidden; color: var(--p-color-text, #0f172a); font-size: 0.8125rem; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.announcement-row-preview { display: -webkit-box; overflow: hidden; color: var(--p-color-text-secondary, #64748b); font-size: 0.75rem; line-height: 1.4; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.announcement-row-time { color: var(--p-color-text-tertiary, #94a3b8); font-size: 0.6875rem; }
.announcement-row-chevron { margin-top: 0.4rem; flex: 0 0 auto; color: var(--p-color-text-tertiary, #94a3b8); }
.announcement-drawer-loading,
.announcement-drawer-empty { display: flex; min-height: 12rem; flex: 1; flex-direction: column; align-items: center; justify-content: center; gap: 0.55rem; color: var(--p-color-text-secondary, #64748b); font-size: 0.8125rem; }
.announcement-empty-icon { display: grid; width: 3rem; height: 3rem; place-items: center; border: 1px solid var(--p-color-border-subtle, #e5e7eb); border-radius: 0.75rem; color: var(--p-color-text-tertiary, #94a3b8); }
.announcement-drawer-empty p { margin: 0; color: var(--p-color-text, #0f172a); font-weight: 600; }
.announcement-drawer-empty > span:last-child { color: var(--p-color-text-secondary, #64748b); }
.announcement-loader { width: 1.5rem; height: 1.5rem; border: 2px solid var(--p-color-border-subtle, #e5e7eb); border-top-color: var(--p-color-brand, #2563eb); border-radius: 50%; animation: announcement-spin 700ms linear infinite; }
.announcement-drawer-detail { min-height: 0; flex: 1; overflow-y: auto; }
.announcement-markdown-body { padding: 1.25rem; }
.announcement-drawer-detail-footer { position: sticky; bottom: 0; display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; padding: 0.75rem 1.25rem; border-top: 1px solid var(--p-color-border-subtle, #e5e7eb); background: var(--p-color-surface, #fff); color: var(--p-color-text-secondary, #64748b); font-size: 0.75rem; }
.dark .announcement-drawer-panel { background: var(--p-color-surface, #15181d); }
.dark .announcement-drawer-detail-footer { background: var(--p-color-surface, #15181d); }
.announcement-drawer-enter-active,
.announcement-drawer-leave-active { transition: opacity 180ms ease; }
.announcement-drawer-enter-active .announcement-drawer-panel,
.announcement-drawer-leave-active .announcement-drawer-panel { transition: transform 220ms cubic-bezier(0.2, 0.75, 0.2, 1); }
.announcement-drawer-enter-from,
.announcement-drawer-leave-to { opacity: 0; }
.announcement-drawer-enter-from .announcement-drawer-panel,
.announcement-drawer-leave-to .announcement-drawer-panel { transform: translateX(1.25rem); }
@keyframes announcement-spin { to { transform: rotate(360deg); } }
@media (max-width: 639px) {
  .announcement-drawer-panel { width: 100vw; border-left: 0; }
  .announcement-drawer-header { padding: 0.75rem; }
  .announcement-mark-all { max-width: 7rem; padding-inline: 0.5rem; font-size: 0.6875rem; }
  .announcement-markdown-body { padding: 1rem; }
}
@media (prefers-reduced-motion: reduce) {
  .announcement-row,
  .announcement-drawer-enter-active,
  .announcement-drawer-leave-active,
  .announcement-drawer-enter-active .announcement-drawer-panel,
  .announcement-drawer-leave-active .announcement-drawer-panel { transition: none; }
  .announcement-loader { animation: none; }
}
</style>
