<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PBadge, PButton, PRadioGroup, type RadioOption } from '@/components/passion'
import type { AddMethod } from '@/composables/useAccountOAuth'
import type { Account } from '@/types'

const props = defineProps<{
  show: boolean
  account: Pick<Account, 'name' | 'platform'> | null
  geminiType: 'google_one' | 'code_assist' | 'ai_studio'
  manual: boolean
  canExchange: boolean
  loading: boolean
}>()
const addMethod = defineModel<AddMethod>('addMethod', { required: true })
defineEmits<{ close: []; exchange: [] }>()
const { t } = useI18n()
const platformLabel = computed(() => {
  switch (props.account?.platform) {
    case 'openai': return t('admin.accounts.openaiAccount')
    case 'gemini': return t('admin.accounts.geminiAccount')
    case 'antigravity': return t('admin.accounts.antigravityAccount')
    case 'grok': return t('admin.accounts.grokAccount')
    default: return t('admin.accounts.claudeCodeAccount')
  }
})
const methods = computed<RadioOption<AddMethod>[]>(() => [
  { value: 'oauth', label: t('admin.accounts.types.oauth') },
  { value: 'setup-token', label: t('admin.accounts.setupTokenLongLived') },
])
const geminiDetails = computed(() => {
  const base = 'admin.accounts.gemini.oauthType.'
  switch (props.geminiType) {
    case 'google_one': return { title: 'Google One', description: t(base + 'googleOneDesc') }
    case 'code_assist': return { title: t(base + 'builtInTitle'), description: t(base + 'builtInDesc') }
    default: return { title: t(base + 'customTitle'), description: t(base + 'customDesc') }
  }
})
</script>

<template>
  <BaseDialog :show="show" :title="t('admin.accounts.reAuthorizeAccount')" width="normal" @close="$emit('close')">
    <div v-if="account" class="reauth-body">
      <div data-testid="reauth-identity" class="reauth-identity">
        <strong>{{ account.name }}</strong>
        <PBadge>{{ platformLabel }}</PBadge>
      </div>
      <PRadioGroup v-if="account.platform === 'anthropic'" v-model="addMethod" data-testid="reauth-method"
        :label="t('admin.accounts.oauth.authMethod')" :options="methods" orientation="horizontal" />
      <dl v-if="account.platform === 'gemini'" data-testid="reauth-gemini" class="reauth-gemini">
        <dt>{{ t('admin.accounts.oauth.gemini.oauthTypeLabel') }}</dt>
        <dd>{{ geminiDetails.title }}<p>{{ geminiDetails.description }}</p></dd>
      </dl>
      <slot />
    </div>
    <template #footer>
      <div v-if="account" class="reauth-actions">
        <PButton data-testid="reauth-cancel" @click="$emit('close')">{{ t('common.cancel') }}</PButton>
        <PButton v-if="manual" variant="primary" data-testid="reauth-submit" :loading="loading"
          :disabled="!canExchange" @click="$emit('exchange')">
          {{ loading ? t('admin.accounts.oauth.verifying') : t('admin.accounts.oauth.completeAuth') }}
        </PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<style scoped>
.reauth-body { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); font: var(--p-type-body); color: var(--p-color-text); overflow-wrap: anywhere; }
.reauth-identity, .reauth-actions { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: var(--p-space-8); }
.reauth-identity { padding-block-end: var(--p-space-12); border-block-end: 1px solid var(--p-color-border-subtle); }
.reauth-identity strong { min-width: 0; font-weight: 600; }
.reauth-gemini { display: grid; gap: var(--p-space-4); }
.reauth-gemini dt, .reauth-gemini p { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.reauth-gemini dd { font: var(--p-type-label); }
.reauth-actions { width: 100%; }
.reauth-actions button { max-width: 100%; white-space: normal; overflow-wrap: anywhere; }
</style>
