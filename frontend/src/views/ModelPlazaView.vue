<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <section
      v-if="useExternalModelSquare"
      class="user-workspace model-plaza-frame-page model-plaza-frame-page--embedded"
    >
      <div v-if="!iframeLoaded" class="model-plaza-frame-loading">
        <PSpinner :label="t('modelPlaza.loading')" announce />
      </div>
      <iframe
        class="model-plaza-frame"
        :src="MODEL_PLAZA_EXTERNAL_URL"
        :title="t('modelPlaza.title')"
        referrerpolicy="strict-origin-when-cross-origin"
        allow="clipboard-read; clipboard-write"
        @load="handleIframeLoad"
        @error="handleIframeError"
      ></iframe>
      <div v-if="iframeFailed" class="model-plaza-frame-error" role="alert" aria-live="polite">
        <span>{{ t('modelPlaza.loadFailed') }}</span>
        <RouterLink :to="internalModelPlazaRoute">{{ t('modelPlaza.title') }}</RouterLink>
      </div>
    </section>
    <ModelPlazaContent
      v-else
      class="user-workspace"
      :response="data"
      :loading="loading"
      :error="loadFailed"
      embedded
      @retry="loadPlaza"
    />
  </AppLayout>

  <!-- 独立形态:自带导航条(logo/站名 + 登录/回后台) -->
  <div v-else v-bind="appearance" class="passion-ui plaza-public">
    <PlazaNavBar />
    <main
      v-if="useExternalModelSquare"
      class="model-plaza-frame-page model-plaza-frame-page--standalone"
    >
      <div v-if="!iframeLoaded" class="model-plaza-frame-loading">
        <PSpinner :label="t('modelPlaza.loading')" announce />
      </div>
      <iframe
        class="model-plaza-frame"
        :src="MODEL_PLAZA_EXTERNAL_URL"
        :title="t('modelPlaza.title')"
        referrerpolicy="strict-origin-when-cross-origin"
        allow="clipboard-read; clipboard-write"
        @load="handleIframeLoad"
        @error="handleIframeError"
      ></iframe>
      <div v-if="iframeFailed" class="model-plaza-frame-error" role="alert" aria-live="polite">
        <span>{{ t('modelPlaza.loadFailed') }}</span>
        <RouterLink :to="internalModelPlazaRoute">{{ t('modelPlaza.title') }}</RouterLink>
      </div>
    </main>
    <main v-else class="p-main">
      <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" @retry="loadPlaza" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PSpinner } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { MODEL_PLAZA_EXTERNAL_URL } from '@/constants/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()
const { t } = useI18n()

// Signed-in users always enter the catalog through the application workspace.
const isEmbedded = computed(() => authStore.isAuthenticated)
// 模型广场使用当前应用自己的独立路由页面，避免在侧边栏入口内嵌外部页面。
const useExternalModelSquare = computed(() => false)
const internalModelPlazaRoute = computed(() => ({
  path: route.path,
  query: { ...route.query, source: 'internal' },
}))

const iframeLoaded = ref(false)
const iframeFailed = ref(false)
const data = ref<ModelPlazaResponse | null>(null)
const loading = ref(true)
const loadFailed = ref(false)
const iframeTimedOut = ref(false)
let iframeTimeout: number | undefined
const MODEL_PLAZA_IFRAME_TIMEOUT_MS = 12_000

function handleIframeLoad() {
  iframeLoaded.value = true
  if (!iframeTimedOut.value) {
    iframeFailed.value = false
  }
}

function handleIframeError() {
  iframeLoaded.value = true
  iframeFailed.value = true
}

function startIframeTimeout() {
  if (!useExternalModelSquare.value || typeof window === 'undefined') return
  iframeTimeout = window.setTimeout(() => {
    if (iframeLoaded.value) return
    iframeTimedOut.value = true
    iframeLoaded.value = true
    iframeFailed.value = true
  }, MODEL_PLAZA_IFRAME_TIMEOUT_MS)
}

let request: AbortController | undefined
async function loadPlaza() {
  if (request) return
  request = new AbortController()
  loading.value = true
  loadFailed.value = false
  try {
    data.value = await getModelPlaza({ signal: request.signal })
  } catch {
    if (!request.signal.aborted) loadFailed.value = true
  } finally {
    request = undefined
    loading.value = false
  }
}

onMounted(() => {
  startIframeTimeout()
  void appStore.fetchPublicSettings()
  void loadPlaza()
})

onBeforeUnmount(() => {
  request?.abort()
  if (iframeTimeout !== undefined && typeof window !== 'undefined') {
    window.clearTimeout(iframeTimeout)
  }
})
</script>

<style scoped>
.plaza-public { min-height: 100dvh; min-width: 0; }
.plaza-public .p-main { padding-bottom: calc(var(--p-space-64) + env(safe-area-inset-bottom)); }

.model-plaza-frame-page {
  position: relative;
  min-height: 720px;
}

.model-plaza-frame-page--embedded {
  height: calc(100dvh - 5rem);
  padding: 0.75rem;
}

.model-plaza-frame-page--standalone {
  height: calc(100dvh - 4rem);
  padding: 0.75rem;
}

.model-plaza-frame {
  height: 100%;
  width: 100%;
  border: 0;
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}

.model-plaza-frame-loading {
  position: absolute;
  inset: 0.75rem;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--p-radius-surface);
  background: var(--p-color-canvas);
}

.model-plaza-frame-error {
  position: absolute;
  left: 50%;
  top: 50%;
  z-index: 2;
  display: flex;
  max-width: calc(100% - 2rem);
  transform: translate(-50%, -50%);
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  border-radius: var(--p-radius-surface);
  border: 1px solid var(--p-color-danger);
  background: var(--p-color-danger-soft);
  padding: 1rem 1.25rem;
  text-align: center;
  font-size: 0.875rem;
  color: var(--p-color-danger);
}

.model-plaza-frame-error a {
  font-weight: 700;
  color: var(--p-color-brand);
  text-decoration: underline;
  text-underline-offset: 3px;
}

</style>
