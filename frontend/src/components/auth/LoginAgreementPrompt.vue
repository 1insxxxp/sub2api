<template>
  <div v-if="mode === 'checkbox' && documents.length" class="consent">
    <PCheckbox id="login-agreement-consent" :model-value="accepted" :label="t('legal.loginAgreementPrompt.checkboxPrefix')"
      @update:model-value="value => value ? emit('accept') : emit('reject')" />
    <span>
      <template v-for="(doc, index) in documents" :key="doc.id || doc.title">
        <RouterLink :to="documentRoute(doc)" target="_blank" rel="noopener noreferrer">{{ doc.title }}</RouterLink>
        <span v-if="index < documents.length - 1">{{ t('legal.loginAgreementPrompt.documentSeparator') }}</span>
      </template>
    </span>
  </div>
  <div v-else-if="!accepted && documents.length && !dialogVisible" class="notice" role="status">
    <div>{{ t('legal.loginAgreementPrompt.noticeTitle') }} {{ t('legal.loginAgreementPrompt.noticeDescription') }}</div>
    <PButton @click="emit('open')">{{ t('legal.loginAgreementPrompt.viewTerms') }}</PButton>
  </div>
  <PDialog :open="dialogVisible" :title="t('legal.loginAgreementPrompt.dialogTitle')" width="narrow"
    :dismissible="false" :close-label="t('common.close')">
    <p>{{ t('legal.loginAgreementPrompt.dialogDescription', { date: updatedAt || t('legal.loginAgreementPrompt.recently') }) }}</p>
    <nav :aria-label="t('legal.loginAgreementPrompt.relatedDocuments')">
      <RouterLink v-for="(doc, index) in documents" :key="doc.id || doc.title"
        :to="documentRoute(doc)" target="_blank" rel="noopener noreferrer">
        <PIcon :name="documentIcon(index, doc.title)" />{{ doc.title }}<PIcon name="externalLink" size="small" />
      </RouterLink>
    </nav>
    <template #footer>
      <PButton @click="emit('reject')">{{ t('legal.loginAgreementPrompt.reject') }}</PButton>
      <PButton variant="primary" @click="emit('accept')">{{ t('legal.loginAgreementPrompt.accept') }}</PButton>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PDialog, PIcon } from '@/components/passion'
import type { LoginAgreementDocument } from '@/types'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  accepted: boolean
  documents: LoginAgreementDocument[]
  mode: 'modal' | 'checkbox' | string
  updatedAt?: string
  visible: boolean
}>(), {
  updatedAt: ''
})

const emit = defineEmits<{
  accept: []
  reject: []
  open: []
}>()

const dialogVisible = computed(() => props.visible && documents.value.length > 0)
const documents = computed(() => props.documents.filter((doc) => doc.title.trim()))
const updatedAt = computed(() => props.updatedAt || '')
const accepted = computed(() => props.accepted)
const mode = computed(() => props.mode === 'checkbox' ? 'checkbox' : 'modal')

function documentRoute(doc: LoginAgreementDocument) {
  return {
    name: 'LegalDocument',
    params: {
      documentId: doc.id || doc.title,
    },
  }
}


function documentIcon(index: number, title: string): 'document' | 'shield' | 'globe' | 'cog' {
  const normalizedTitle = title.toLowerCase()
  if (
    normalizedTitle.includes('policy') ||
    normalizedTitle.includes('privacy') ||
    title.includes('政策') ||
    title.includes('隐私')
  ) {
    return 'shield'
  }
  if (
    normalizedTitle.includes('country') ||
    normalizedTitle.includes('region') ||
    title.includes('国家') ||
    title.includes('地区')
  ) {
    return 'globe'
  }
  if (index === 3) {
    return 'cog'
  }
  return 'document'
}
</script>

<style scoped>
.notice, .consent { display: flex; align-items: center; gap: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.notice button { flex: none; }
.consent { flex-wrap: wrap; gap: 0 var(--p-space-4); }
.consent a { color: var(--p-color-brand); display: inline-flex; min-height: var(--p-target); align-items: center; }
p { color: var(--p-color-text-secondary); }
nav { margin-top: var(--p-space-16); }
nav a { display: flex; align-items: center; gap: var(--p-space-12); min-height: 48px; border-top: 1px solid var(--p-color-border-subtle); }
nav a:hover { color: var(--p-color-brand); }
nav a :last-child { margin-inline-start: auto; }
</style>
