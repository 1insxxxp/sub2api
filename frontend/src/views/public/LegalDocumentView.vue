<template>
  <div class="legal-page passion-ui" v-bind="appearance">
    <header class="legal-header">
      <div class="legal-navigation">
        <RouterLink to="/home" class="legal-brand">
          <PublicLogo />
          <span>{{ siteName }}</span>
        </RouterLink>
        <div class="legal-actions">
          <PublicPreferences />
          <RouterLink to="/login" class="p-button" data-variant="primary">{{ t('home.login') }}</RouterLink>
        </div>
      </div>
    </header>

    <main class="legal-reading" :aria-busy="loading">
      <div v-if="loading" class="legal-loading" role="status" :aria-label="t('common.loading')">
        <PSkeleton width="40%" height="28px" />
        <PSkeleton :lines="7" />
      </div>
      <PErrorState v-else-if="loadError" role="alert" :title="t('legal.loadFailed')"
        :message="t('legal.retryLater')" illustration="offline" retryable
        :retry-label="t('common.retry')" @retry="loadSettings(true)" />
      <PEmptyState v-else-if="!currentDocument" :title="t('legal.notFound')"
        :description="t('legal.notFoundDescription')" icon="document" />
      <article v-else>
        <header class="legal-title">
          <p><PIcon :name="documentIcon" size="small" />{{ documentTypeLabel }}</p>
          <h1>{{ currentDocument.title }}</h1>
          <p v-if="updatedAt" class="legal-updated">{{ t('legal.updatedAt', { date: updatedAt }) }}</p>
        </header>
        <div v-if="hasContent" class="legal-document-content" v-html="renderedHtml"></div>
        <PEmptyState v-else :title="t('legal.empty')" icon="document" compact />
      </article>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useI18n } from 'vue-i18n'
import { PEmptyState, PErrorState, PIcon, PSkeleton } from '@/components/passion'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAppStore } from '@/stores/app'
import type { LoginAgreementDocument } from '@/types'
import zhAdminCompliance from '../../../../docs/legal/admin-compliance.zh.md?raw'
import enAdminCompliance from '../../../../docs/legal/admin-compliance.en.md?raw'

type LegalDocumentIcon = 'document' | 'shield' | 'globe' | 'cog'

const route = useRoute()
const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const settings = computed(() => appStore.cachedPublicSettings)
const loading = ref(!settings.value)
const loadError = ref(false)

marked.setOptions({ breaks: true, gfm: true })

const documentId = computed(() => String(route.params.documentId || ''))
const isAdminComplianceDocument = computed(() => documentId.value === 'admin-compliance')
const documents = computed(() => settings.value?.login_agreement_documents ?? [])
const siteName = computed(() => settings.value?.site_name || 'PassionAPI')
const updatedAt = computed(() => isAdminComplianceDocument.value ? '' : settings.value?.login_agreement_updated_at || '')
const documentTypeLabel = computed(() => t(isAdminComplianceDocument.value ? 'legal.adminCompliance' : 'legal.loginAgreement'))

const currentDocument = computed<LoginAgreementDocument | null>(() => {
  if (isAdminComplianceDocument.value) {
    return {
      id: 'admin-compliance', title: t('adminCompliance.title'),
      content_md: locale.value === 'zh' ? zhAdminCompliance : enAdminCompliance,
    }
  }
  return documents.value.find(doc => doc.id === documentId.value) ?? null
})
const hasContent = computed(() => Boolean(currentDocument.value?.content_md?.trim()))
const renderedHtml = computed(() => {
  const content = currentDocument.value?.content_md?.trim() || ''
  return content ? DOMPurify.sanitize(marked.parse(content) as string) : ''
})
const documentIcon = computed<LegalDocumentIcon>(() => {
  const title = currentDocument.value?.title || ''
  if (title.includes('政策') || title.includes('隐私')) return 'shield'
  if (title.includes('国家') || title.includes('地区')) return 'globe'
  if (title.includes('特定')) return 'cog'
  return 'document'
})

async function loadSettings(force = false) {
  if (loading.value && force) return
  loading.value = force || !settings.value
  loadError.value = false
  try {
    loadError.value = !await appStore.fetchPublicSettings(force)
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}
onMounted(() => { void loadSettings() })
</script>

<style scoped>
.legal-page { min-height: 100svh; background: var(--p-color-canvas); }
.legal-header { border-block-end: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); }
.legal-navigation { max-width: var(--p-layout-content-max); margin-inline: auto; padding: var(--p-space-16) var(--p-space-24); display: flex; justify-content: space-between; align-items: center; gap: var(--p-space-16); }
.legal-brand { display: flex; align-items: center; gap: var(--p-space-8); min-width: 0; color: var(--p-color-text); font: var(--p-type-section); }
.legal-brand img { flex: none; width: 28px; height: 28px; object-fit: contain; }
.legal-brand span { overflow-wrap: anywhere; }
.legal-actions { display: flex; align-items: center; gap: var(--p-space-8); flex-shrink: 0; }
.legal-navigation .p-button { min-height: var(--p-size-touch-target); }
.legal-reading { max-width: var(--p-layout-reading-max); margin-inline: auto; padding: var(--p-space-40) var(--p-space-24) var(--p-space-64); }
.legal-loading { display: grid; gap: var(--p-space-24); }
.legal-title { padding-block-end: var(--p-space-24); margin-block-end: var(--p-space-32); border-block-end: 1px solid var(--p-color-border-subtle); }
.legal-title > p { display: flex; align-items: center; gap: var(--p-space-8); color: var(--p-color-brand); font: var(--p-type-label); }
.legal-title h1 { margin-block-start: var(--p-space-12); overflow-wrap: anywhere; }
.legal-title .legal-updated { margin-block-start: var(--p-space-12); color: var(--p-color-text-secondary); }
.legal-document-content { line-height: 1.85; overflow-wrap: anywhere; }
.legal-document-content :deep(h1) { font: var(--p-type-page); }
.legal-document-content :deep(h2) { font: var(--p-type-section); }
.legal-document-content :deep(h3), .legal-document-content :deep(h4), .legal-document-content :deep(h5), .legal-document-content :deep(h6) { font-weight: 600; }
.legal-document-content :deep(:is(h1, h2, h3, h4, h5, h6)) { margin-block: var(--p-space-32) var(--p-space-12); }
.legal-document-content :deep(p) { margin-block-end: var(--p-space-16); }
.legal-document-content :deep(a) { color: var(--p-color-brand); text-decoration: underline; text-underline-offset: 3px; }
.legal-document-content :deep(:is(ul, ol)) { margin-block-end: var(--p-space-16); padding-inline-start: var(--p-space-24); }
.legal-document-content :deep(ul) { list-style: disc; }
.legal-document-content :deep(ol) { list-style: decimal; }
.legal-document-content :deep(li) { margin-block-end: var(--p-space-6); }
.legal-document-content :deep(blockquote) { margin-block: var(--p-space-24); border-inline-start: 2px solid var(--p-color-border-control); padding-inline-start: var(--p-space-16); color: var(--p-color-text-secondary); }
.legal-document-content :deep(code) { background: var(--p-color-surface-muted); border-radius: var(--p-radius-small); padding: 2px var(--p-space-4); font: var(--p-type-code); }
.legal-document-content :deep(pre) { max-width: 100%; overflow: auto; margin-block: var(--p-space-24); padding: var(--p-space-16); background: var(--p-color-surface-muted); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); }
.legal-document-content :deep(pre code) { padding: 0; background: transparent; }
.legal-document-content :deep(table) { display: block; max-width: 100%; overflow-x: auto; margin-block: var(--p-space-24); border-collapse: collapse; }
.legal-document-content :deep(:is(th, td)) { padding: var(--p-space-8) var(--p-space-12); border: 1px solid var(--p-color-border-subtle); text-align: start; }
.legal-document-content :deep(th) { background: var(--p-color-surface-muted); font-weight: 600; }
.legal-document-content :deep(img) { max-width: 100%; height: auto; margin-block: var(--p-space-24); border-radius: var(--p-radius-small); }
.legal-document-content :deep(hr) { margin-block: var(--p-space-32); border-color: var(--p-color-border-subtle); }
@media (max-width: 639px) {
  .legal-navigation { flex-wrap: wrap; padding: var(--p-space-12) var(--p-space-16); }
  .legal-reading { padding: var(--p-space-24) var(--p-space-16) var(--p-space-40); }
}
</style>
