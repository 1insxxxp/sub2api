<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace custom-page-layout" :aria-busy="loading">
      <div v-if="loading" class="reader-loading" role="status" :aria-label="t('common.loading')">
        <PSkeleton width="45%" height="28px" />
        <PSkeleton :lines="6" />
      </div>
      <PErrorState v-else-if="error" role="alert" :illustration="error === 'missing' ? 'missing' : 'offline'"
        :title="t(error === 'missing' ? 'customPage.notFoundTitle' : 'customPage.loadFailed')"
        :message="t(error === 'missing' ? 'customPage.notFoundDesc' : 'customPage.retryLater')"
        retryable :retry-label="t('common.retry')" @retry="retry" />
      <PEmptyState v-else-if="!menuItem" icon="link" :title="t('customPage.notFoundTitle')"
        :description="t('customPage.notFoundDesc')" />
      <PEmptyState v-else-if="isMarkdownMode && !content" icon="document" :title="t('customPage.empty')" />
      <div v-else-if="isMarkdownMode" class="reader">
        <aside v-if="tocItems.length" class="toc-sidebar" :data-open="tocVisible" @keydown.esc="closeToc">
          <PButton class="toc-toggle-btn" variant="ghost" aria-controls="custom-page-toc" :aria-expanded="tocVisible"
            :aria-label="t('customPage.tableOfContents')" :title="t('customPage.tableOfContents')" @click="tocVisible = !tocVisible">
            <template #leading><PIcon name="menu" size="small" /></template>
            <span v-if="tocVisible || compact">{{ t('customPage.tableOfContents') }}</span>
            <template v-if="tocVisible || compact" #trailing>
              <PIcon :name="compact ? (tocVisible ? 'chevronUp' : 'chevronDown') : 'chevronLeft'" size="small" />
            </template>
          </PButton>
          <nav v-show="tocVisible" id="custom-page-toc" ref="tocNav" :aria-label="t('customPage.tableOfContents')">
            <a v-for="item in tocItems" :key="item.id" :href="'#' + item.id" class="toc-item"
              :class="`toc-level-${item.level}`" :aria-current="activeHeadingId === item.id ? 'location' : undefined"
              @click.prevent="scrollToHeading(item.id)">{{ item.text }}</a>
          </nav>
        </aside>
        <article ref="markdownContainer" class="markdown-page-content p-prose" tabindex="0"
          :aria-label="menuItem.label || t('customPage.title')" @scroll="onContentScroll" />
      </div>
      <PEmptyState v-else-if="!isValidUrl" icon="link" :title="t('customPage.notConfiguredTitle')"
        :description="t('customPage.notConfiguredDesc')" />
      <div v-else ref="embedShell" class="custom-embed-shell">
          <a
            v-if="showOpenButton"
            ref="openButton"
            :href="embeddedUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="p-button custom-open-fab" data-size="compact"
            :style="openButtonPosition ? { left: `${openButtonPosition.x}px`, top: `${openButtonPosition.y}px`, right: 'auto' } : undefined"
            @pointerdown="startButtonDrag"
            @pointermove="moveButtonDrag"
            @pointerup="endButtonDrag"
            @pointercancel="endButtonDrag"
            @lostpointercapture="endButtonDrag"
            @dragstart.prevent
            @click="handleOpenButtonClick"
          >
            <PIcon name="externalLink" size="small" />
            {{ t('customPage.openInNewTab') }}
          </a>
          <iframe
            :src="embeddedUrl"
            :title="menuItem.label || t('customPage.title')"
            class="custom-embed-frame"
            allowfullscreen
          ></iframe>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useMediaQuery, usePreferredReducedMotion, useResizeObserver } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PEmptyState, PErrorState, PIcon, PSkeleton } from '@/components/passion'
import { buildApiUrl } from '@/api/client'
import { MODEL_PLAZA_EXTERNAL_URL } from '@/constants/modelPlaza'
import { buildEmbeddedUrl, detectTheme } from '@/utils/embedded-url'
import { marked } from 'marked'
import DOMPurify from 'dompurify'

interface TocItem {
  id: string
  text: string
  level: number
}

const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()

const loadingSettings = ref(false)
const loadingMarkdown = ref(false)
const loading = computed(() => loadingSettings.value || loadingMarkdown.value)
const settingsFailed = ref(false)
const markdownError = ref<'missing' | 'offline' | null>(null)
const error = computed(() => settingsFailed.value && !menuItem.value ? 'settings' : markdownError.value)
const pageTheme = ref<'light' | 'dark'>('light')
const content = shallowRef<DocumentFragment | null>(null)
const markdownContainer = ref<HTMLElement | null>(null)
const compact = useMediaQuery('(max-width: 1023px)')
const reducedMotion = usePreferredReducedMotion()
const tocNav = ref<HTMLElement | null>(null)
const tocItems = ref<TocItem[]>([])
const tocVisible = ref(!compact.value)
watch(compact, small => { tocVisible.value = !small })
const activeHeadingId = ref('')
let themeObserver: MutationObserver | null = null
let markdownRequestVersion = 0

const embedShell = ref<HTMLElement | null>(null)
const openButton = ref<HTMLAnchorElement | null>(null)
const openButtonPosition = ref<{ x: number; y: number } | null>(null)
let buttonDrag: { pointerId: number; startX: number; startY: number; x: number; y: number } | null = null
let suppressButtonClick = false

function setOpenButtonPosition(x: number, y: number) {
  const shell = embedShell.value
  const button = openButton.value
  if (!shell || !button) return
  openButtonPosition.value = {
    x: Math.max(0, Math.min(x, shell.clientWidth - button.offsetWidth)),
    y: Math.max(0, Math.min(y, shell.clientHeight - button.offsetHeight)),
  }
}

function startButtonDrag(event: PointerEvent) {
  if (event.button !== 0 || !event.isPrimary || !openButton.value) return
  const button = openButton.value
  suppressButtonClick = false
  buttonDrag = {
    pointerId: event.pointerId, startX: event.clientX, startY: event.clientY,
    x: button.offsetLeft, y: button.offsetTop,
  }
  // Capture keeps receiving moves when the pointer crosses the embedded iframe.
  button.setPointerCapture(event.pointerId)
}

function moveButtonDrag(event: PointerEvent) {
  if (!buttonDrag || event.pointerId !== buttonDrag.pointerId) return
  const dx = event.clientX - buttonDrag.startX
  const dy = event.clientY - buttonDrag.startY
  if (!suppressButtonClick && Math.hypot(dx, dy) < 4) return
  suppressButtonClick = true
  setOpenButtonPosition(buttonDrag.x + dx, buttonDrag.y + dy)
  event.preventDefault()
}

function endButtonDrag(event: PointerEvent) {
  if (!buttonDrag || event.pointerId !== buttonDrag.pointerId) return
  buttonDrag = null
  if (openButton.value?.hasPointerCapture(event.pointerId)) {
    openButton.value.releasePointerCapture(event.pointerId)
  }
}

function handleOpenButtonClick(event: MouseEvent) {
  if (suppressButtonClick && event.detail !== 0) event.preventDefault()
  suppressButtonClick = false
}

useResizeObserver([embedShell, openButton], () => {
  if (openButtonPosition.value) {
    setOpenButtonPosition(openButtonPosition.value.x, openButtonPosition.value.y)
  }
})

const menuItemId = computed(() => route.params.id as string)

const menuItem = computed(() => {
  const id = menuItemId.value
  const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
  const found = publicItems.find((item) => item.id === id) ?? null
  if (found) return found
  if (authStore.isAdmin) {
    return adminSettingsStore.customMenuItems.find((item) => item.id === id) ?? null
  }
  return null
})

const markdownSlug = computed(() => {
  const item = menuItem.value
  if (!item) return ''
  if (item.page_slug) return item.page_slug
  if (item.url?.startsWith('md:')) return item.url.slice(3)
  return ''
})

const isMarkdownMode = computed(() => !!markdownSlug.value)

const embeddedUrl = computed(() => {
  if (!menuItem.value || isMarkdownMode.value) return ''
  return buildEmbeddedUrl(
    menuItem.value.url,
    authStore.user?.id,
    authStore.token,
    pageTheme.value,
    locale.value,
  )
})

const showOpenButton = computed(() => {
  const item = menuItem.value
  if (!item || item.hide_open_button) return false

  // The model plaza is intentionally an in-app iframe. Keep the generic
  // custom-page escape hatch for other embeds while suppressing its button.
  try {
    const url = new URL(item.url)
    const modelPlazaUrl = new URL(MODEL_PLAZA_EXTERNAL_URL)
    return url.origin !== modelPlazaUrl.origin
      || url.pathname.replace(/\/+$/, '') !== modelPlazaUrl.pathname
  } catch {
    return true
  }
})

const isValidUrl = computed(() => {
  if (isMarkdownMode.value) return false
  const url = embeddedUrl.value
  return url.startsWith('http://') || url.startsWith('https://')
})

function generateHeadingId(text: string, index: number): string {
  const base = text
    .toLowerCase()
    .replace(/[^\w一-鿿]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return base ? `${base}-${index}` : `heading-${index}`
}

function isRelativeMarkdownAsset(src: string): boolean {
  const trimmed = src.trim()
  if (!trimmed || /^[a-z][a-z0-9+.-]*:/i.test(trimmed) || trimmed.startsWith('//') || trimmed.startsWith('/')) {
    return false
  }
  const [pathPart] = trimmed.split(/([?#].*)/, 2)
  return pathPart
    .split('/')
    .filter((part) => part && part !== '.')
    .every((part) => part !== '..' && !part.includes('\\'))
}

function buildPageImageUrl(slug: string, src: string): string {
  const trimmed = src.trim()
  const [pathPart, suffix = ''] = trimmed.split(/([?#].*)/, 2)
  const encodedPath = pathPart
    .split('/')
    .filter((part) => part && part !== '.')
    .map((part) => encodeURIComponent(part))
    .join('/')
  return buildApiUrl(`/pages/${encodeURIComponent(slug)}/images/${encodedPath}${suffix}`)
}

async function fetchAndRenderMarkdown(slug: string) {
  const version = ++markdownRequestVersion
  loadingMarkdown.value = true
  markdownError.value = null
  content.value = null
  tocItems.value = []
  activeHeadingId.value = ''
  try {
    const resp = await fetch(buildApiUrl(`/pages/${encodeURIComponent(slug)}`), {
      headers: authStore.token ? { Authorization: `Bearer ${authStore.token}` } : {},
    })
    if (version !== markdownRequestVersion) return
    if (!resp.ok) {
      markdownError.value = resp.status === 404 ? 'missing' : 'offline'
      return
    }
    let raw = await resp.text()
    if (version !== markdownRequestVersion) return

    raw = raw.replace(
      /!\[([^\]]*)\]\(([^)]+)\)/g,
      (match, alt, src) => isRelativeMarkdownAsset(src) ? `![${alt}](${buildPageImageUrl(slug, src)})` : match
    )

    const html = marked.parse(raw) as string
    const sanitized = DOMPurify.sanitize(html, {
      RETURN_DOM_FRAGMENT: true,
      ADD_TAGS: ['iframe'],
      ADD_ATTR: ['allowfullscreen', 'frameborder', 'src'],
    })

    if (!sanitized || (!sanitized.textContent?.trim() && !sanitized.querySelector('img,iframe,video,audio,svg,hr,table'))) return
    // Keep headings, rich text and the directory on the same sanitized DOM tree.
    tocItems.value = Array.from(sanitized.querySelectorAll<HTMLElement>('h1,h2,h3,h4'), (heading, index) => {
      const text = heading.textContent?.trim() || heading.querySelector('img')?.alt || ''
      heading.id = generateHeadingId(text, index)
      heading.tabIndex = -1
      return { id: heading.id, text, level: Number(heading.tagName[1]) }
    }).filter(item => item.text)
    activeHeadingId.value = tocItems.value[0]?.id ?? ''
    content.value = sanitized
  } catch {
    if (version === markdownRequestVersion) markdownError.value = 'offline'
  } finally {
    if (version === markdownRequestVersion) loadingMarkdown.value = false
  }
}

function closeToc() {
  tocVisible.value = false
  const trigger = tocNav.value?.previousElementSibling
  if (trigger instanceof HTMLElement) trigger.focus()
}

async function scrollToHeading(id: string) {
  if (compact.value) tocVisible.value = false
  await nextTick()
  const container = markdownContainer.value
  if (!container) return
  const el = container.querySelector<HTMLElement>(`#${CSS.escape(id)}`)
  if (el) {
    el.focus({ preventScroll: true })
    el.scrollIntoView({ behavior: reducedMotion.value === 'reduce' ? 'instant' : 'smooth', block: 'start' })
    activeHeadingId.value = id
  }
}

let scrollRafId = 0
function onContentScroll() {
  if (scrollRafId) return
  scrollRafId = requestAnimationFrame(() => {
    scrollRafId = 0
    const container = markdownContainer.value
    if (!container || tocItems.value.length === 0) return

    const containerRect = container.getBoundingClientRect()
    let current = tocItems.value[0].id
    if (container.scrollTop > 0 && container.scrollHeight - container.scrollTop <= container.clientHeight + 1) {
      activeHeadingId.value = tocItems.value[tocItems.value.length - 1].id
      return
    }

    for (const item of tocItems.value) {
      const el = container.querySelector(`#${CSS.escape(item.id)}`) as HTMLElement | null
      if (el) {
        const elRect = el.getBoundingClientRect()
        if (elRect.top - containerRect.top <= 100) {
          current = item.id
        } else break
      }
    }
    activeHeadingId.value = current
  })
}

watch([markdownContainer, content], ([container, fragment], _, onCleanup) => {
  if (!container || !fragment) return
  container.replaceChildren(fragment)
  const timers = new Map<HTMLButtonElement, number>()
  container.querySelectorAll('pre').forEach((pre) => {
    const block = document.createElement('div')
    block.className = 'reader-code'
    pre.replaceWith(block)
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'copy-btn p-button'
    btn.dataset.size = 'compact'
    btn.setAttribute('aria-live', 'polite')
    btn.textContent = t('customPage.copyCode')
    btn.addEventListener('click', async () => {
      const code = pre.querySelector('code')?.textContent ?? pre.textContent ?? ''
      try {
        await navigator.clipboard.writeText(code)
        btn.textContent = t('customPage.copiedCode')
      } catch {
        btn.textContent = t('customPage.copyCodeFailed')
      }
      if (container !== markdownContainer.value) return
      window.clearTimeout(timers.get(btn))
      timers.set(btn, window.setTimeout(() => { btn.textContent = t('customPage.copyCode') }, 2000))
    })
    block.append(btn, pre)
  })
  onCleanup(() => timers.forEach(timer => window.clearTimeout(timer)))
}, { flush: 'post' })

watch(() => locale.value, () => {
  markdownContainer.value?.querySelectorAll('.reader-code > .copy-btn').forEach(btn => {
    btn.textContent = t('customPage.copyCode')
  })
})

watch(markdownSlug, (slug) => {
  if (compact.value) tocVisible.value = false
  if (slug) {
    void fetchAndRenderMarkdown(slug)
  } else {
    markdownRequestVersion++
    loadingMarkdown.value = false
    markdownError.value = null
    content.value = null
    tocItems.value = []
  }
}, { immediate: true })

async function loadSettings(force = false) {
  loadingSettings.value = true
  try {
    settingsFailed.value = !await appStore.fetchPublicSettings(force)
  } catch {
    settingsFailed.value = true
  } finally {
    loadingSettings.value = false
  }
}

function retry() {
  if (loading.value) return
  if (error.value === 'settings') void loadSettings(true)
  else if (markdownSlug.value) void fetchAndRenderMarkdown(markdownSlug.value)
}

onMounted(() => {
  pageTheme.value = detectTheme()

  if (typeof document !== 'undefined') {
    themeObserver = new MutationObserver(() => {
      pageTheme.value = detectTheme()
    })
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class'],
    })
  }

  if (!appStore.publicSettingsLoaded) void loadSettings()
})

onUnmounted(() => {
  markdownRequestVersion++
  if (scrollRafId) cancelAnimationFrame(scrollRafId)
  if (themeObserver) {
    themeObserver.disconnect()
    themeObserver = null
  }
})
</script>

<style scoped>
.custom-page-layout {
  display: grid;
  grid-template-rows: minmax(0, 1fr);
  height: calc(100vh - var(--p-size-header) - var(--app-content-padding-total-y));
  height: calc(100dvh - var(--p-size-header) - var(--app-content-padding-total-y));
  min-height: 240px;
  color: var(--p-color-text);
}
.reader-loading { max-width: var(--p-layout-reading-max); display: grid; gap: var(--p-space-24); margin-inline: auto; }
.reader { display: flex; height: 100%; min-width: 0; min-height: 0; gap: var(--p-space-24); }
.toc-sidebar { flex: none; display: flex; flex-direction: column; min-height: 0; gap: var(--p-space-8); }
.toc-sidebar[data-open="true"] { width: min(224px, 26%); border-inline-end: 1px solid var(--p-color-border-subtle); padding-inline-end: var(--p-space-16); }
.toc-toggle-btn { align-self: flex-start; }
.toc-sidebar .toc-toggle-btn[aria-expanded="true"] { color: var(--p-color-text); border-color: transparent; }
.toc-sidebar[data-open="true"] .toc-toggle-btn { width: 100%; }
.toc-toggle-btn :deep(.p-button-content) { width: 100%; }
.toc-toggle-btn :deep(.p-icon:last-child:not(:only-child)) { margin-inline-start: auto; }
.toc-sidebar nav { min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: var(--p-space-4); }
.toc-item {
  display: flex;
  align-items: center;
  min-height: max(var(--p-target), var(--p-size-control-default));
  padding: var(--p-space-6) var(--p-space-8);
  font: var(--p-type-body);
  color: var(--p-color-text-secondary);
  overflow-wrap: anywhere;
  border-radius: var(--p-radius-small);
}
.toc-item:hover { background: var(--p-color-hover); color: var(--p-color-text); }
.toc-item[aria-current] { background: var(--p-color-active); color: var(--p-color-text); font-weight: 600; }
.toc-level-2 { padding-inline-start: var(--p-space-20); }
.toc-level-3 { padding-inline-start: var(--p-space-32); }
.toc-level-4 { padding-inline-start: var(--p-space-40); }
.markdown-page-content {
  flex: 1;
  min-width: 0;
  min-height: 0;
  max-width: var(--p-layout-reading-max);
  margin-inline: auto;
  padding: var(--p-space-8) var(--p-space-12) var(--p-space-40);
  overflow: auto;
  overscroll-behavior: contain;
  scroll-padding-block-start: var(--p-space-8);
}
.markdown-page-content :deep(.reader-code) {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  margin-block: var(--p-space-24);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface-muted);
}
.markdown-page-content :deep(.reader-code > pre) { margin: 0; padding-block-start: var(--p-space-4); border: 0; }
.markdown-page-content :deep(.copy-btn) { justify-self: end; min-width: 5em; margin: var(--p-space-8); }
.custom-embed-shell { position: relative; height: 100%; overflow: hidden; background: var(--p-color-surface); }
.custom-embed-shell > .custom-open-fab {
  position: absolute;
  top: var(--p-space-12);
  right: var(--p-space-12);
  z-index: 1;
  max-width: calc(100% - var(--p-space-12));
  box-shadow: var(--p-color-shadow-popover);
  touch-action: none;
  user-select: none;
}
.custom-open-fab:hover { background: var(--p-color-hover); }
.custom-embed-frame { display: block; width: 100%; height: 100%; border: 0; }
@media (max-width: 1023px) {
  .reader { flex-direction: column; gap: var(--p-space-12); }
  .reader .toc-sidebar { width: 100%; max-height: 42%; gap: var(--p-space-4); padding-inline: 0; border: 0; border-block-end: 1px solid var(--p-color-border-subtle); }
  .toc-sidebar .toc-toggle-btn { width: 100%; }
  .markdown-page-content { width: 100%; padding-inline: var(--p-space-4); }
}
</style>
