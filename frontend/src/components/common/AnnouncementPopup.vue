<template>
  <div class="passion-ui announcement-popup-host">
    <PDialog
      :open="Boolean(displayedAnnouncement)"
      :title="displayedAnnouncement?.title ?? ''"
      :close-label="t('common.close')"
      side="right"
      width="wide"
      class="announcement-popup-dialog"
      @update:open="handleOpenChange"
    >
      <template v-if="displayedAnnouncement">
        <div class="announcement-popup-meta">
          <span class="announcement-popup-meta-icon" aria-hidden="true">
            <PIcon name="bell" size="small" />
          </span>
          <PBadge v-if="!preview" tone="info">
            {{ t('announcements.unread') }}
          </PBadge>
          <span class="announcement-popup-time">
            <PIcon name="clock" size="small" />
            <time>{{ formatRelativeWithDateTime(displayedAnnouncement.created_at) }}</time>
          </span>
        </div>

        <div class="markdown-body announcement-popup-body" v-html="renderedContent"></div>
      </template>

      <template #footer>
        <PButton
          @click="handleDismiss"
          data-testid="announcement-popup-dismiss"
          variant="primary"
        >
          {{ preview ? t('common.close') : t('announcements.markRead') }}
        </PButton>
      </template>
    </PDialog>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PDialog, PIcon } from '@/components/passion'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeWithDateTime } from '@/utils/format'
import type { Announcement, UserAnnouncement } from '@/types'
import '@/styles/announcement-markdown.css'

type PreviewAnnouncement = Pick<Announcement | UserAnnouncement, 'title' | 'content' | 'created_at'>

const props = withDefaults(defineProps<{
  announcement?: PreviewAnnouncement | null
  preview?: boolean
}>(), {
  announcement: null,
  preview: false,
})

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const announcementStore = useAnnouncementStore()
const displayedAnnouncement = computed(() => (
  props.preview ? props.announcement : announcementStore.currentPopup
))

marked.setOptions({
  breaks: true,
  gfm: true,
})

const renderedContent = computed(() => {
  const content = displayedAnnouncement.value?.content
  if (!content) return ''
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
})

function handleDismiss() {
  if (props.preview) {
    emit('close')
    return
  }
  announcementStore.dismissPopup()
}

function handleOpenChange(open: boolean) {
  if (!open) handleDismiss()
}
</script>

<style scoped>
.announcement-popup-host {
  position: relative;
}

:global(.announcement-popup-dialog.p-dialog[data-side="right"]) {
  width: min(448px, 100vw);
  border-left: 1px solid var(--p-color-border-subtle);
  border-radius: 8px 0 0 8px;
}

.announcement-popup-meta {
  display: flex;
  min-height: 28px;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  color: var(--p-color-text-secondary);
}

.announcement-popup-meta-icon { display: inline-flex; color: var(--p-color-brand); }
.announcement-popup-time { display: inline-flex; align-items: center; gap: 6px; margin-left: auto; font: var(--p-type-caption); }
.announcement-popup-body { min-width: 0; overflow-wrap: anywhere; }

@media (max-width: 639px) {
  :global(.announcement-popup-dialog.p-dialog[data-side="right"]) {
    width: 100vw;
    max-width: 100vw;
    border-left: 0;
    border-radius: 0;
  }

  .announcement-popup-meta { flex-wrap: wrap; }
  .announcement-popup-time { margin-left: 0; }
  .announcement-popup-body { overflow-wrap: anywhere; }
}

@media (prefers-reduced-motion: reduce) {
  :global(.announcement-popup-dialog.p-dialog[open] .p-dialog-inner) { animation: none; }
}

@media (prefers-reduced-motion: no-preference) {
  :global(.announcement-popup-dialog.p-dialog[open] .p-dialog-inner) {
    animation: announcement-drawer-enter var(--p-motion-overlay-enter) var(--p-motion-easing);
  }
}

@keyframes announcement-drawer-enter {
  from { opacity: 0; transform: translateX(16px); }
}
</style>
