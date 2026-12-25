<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PFormField, PIcon, PInlineAlert, PRadioGroup, PSelect, type RadioOption } from '@/components/passion'

type OAuthType = 'google_one' | 'code_assist' | 'ai_studio'
const props = defineProps<{ oauthType: OAuthType; aiStudioEnabled: boolean; projectLink: string }>()
const emit = defineEmits<{ select: [value: OAuthType] }>()
const advanced = defineModel<boolean>('advanced', { required: true })
const googleTier = defineModel<'google_one_free' | 'google_ai_pro' | 'google_ai_ultra'>('googleTier', { required: true })
const gcpTier = defineModel<'gcp_standard' | 'gcp_enterprise'>('gcpTier', { required: true })
const aiStudioTier = defineModel<'aistudio_free' | 'aistudio_paid'>('aiStudioTier', { required: true })
const { t } = useI18n()
const id = `gemini-oauth-${useId()}`
const options = computed<RadioOption<OAuthType>[]>(() => [
  { value: 'google_one', label: 'Google One', description: t('admin.accounts.gemini.oauthType.googleOneDesc') },
  { value: 'code_assist', label: 'GCP Code Assist', description: [t('admin.accounts.gemini.oauthType.codeAssistDesc'), t('admin.accounts.gemini.oauthType.codeAssistRequirement')].join(' ') },
  ...(advanced.value || props.oauthType === 'ai_studio' ? [{ value: 'ai_studio' as const,
    label: t('admin.accounts.gemini.oauthType.customTitle'),
    description: [t('admin.accounts.gemini.oauthType.customDesc'), t('admin.accounts.gemini.oauthType.customRequirement')].join(' '),
    disabled: !props.aiStudioEnabled }] : []),
])
const badges: Record<OAuthType, string[]> = {
  google_one: ['individuals', 'noGcp'], code_assist: ['enterprise', 'highConcurrency'], ai_studio: ['orgManaged', 'adminRequired'],
}
const googleTiers = computed(() => [
  { value: 'google_one_free' as const, label: t('admin.accounts.gemini.tier.googleOne.free') },
  { value: 'google_ai_pro' as const, label: t('admin.accounts.gemini.tier.googleOne.pro') },
  { value: 'google_ai_ultra' as const, label: t('admin.accounts.gemini.tier.googleOne.ultra') },
])
const gcpTiers = computed(() => [
  { value: 'gcp_standard' as const, label: t('admin.accounts.gemini.tier.gcp.standard') },
  { value: 'gcp_enterprise' as const, label: t('admin.accounts.gemini.tier.gcp.enterprise') },
])
const aiStudioTiers = computed(() => [
  { value: 'aistudio_free' as const, label: t('admin.accounts.gemini.tier.aiStudio.free') },
  { value: 'aistudio_paid' as const, label: t('admin.accounts.gemini.tier.aiStudio.paid') },
])
</script>

<template>
  <div class="account-gemini-oauth">
    <PRadioGroup :id="id" :model-value="oauthType" :options="options"
      :label="t('admin.accounts.oauth.gemini.oauthTypeLabel')" data-testid="gemini-oauth-type" @update:model-value="emit('select', $event)">
      <template #option="{ option }">
        <span class="account-gemini-oauth-name">{{ option.label }}</span>
        <span class="account-gemini-oauth-description">{{ option.description }}</span>
        <span class="account-gemini-oauth-badges">
          <PBadge v-for="badge in badges[option.value]" :key="badge">{{ t(`admin.accounts.gemini.oauthType.badges.${badge}`) }}</PBadge>
        </span>
      </template>
    </PRadioGroup>
    <p class="account-gemini-oauth-link">
      <a :href="projectLink" target="_blank" rel="noreferrer" data-testid="gemini-gcp-project-link">{{ t('admin.accounts.gemini.oauthType.gcpProjectLink') }}<PIcon name="externalLink" size="small" /></a>
    </p>
    <PButton v-if="oauthType !== 'ai_studio'" type="button" variant="ghost" size="compact" data-testid="gemini-oauth-advanced"
      :aria-expanded="advanced" :aria-controls="id" @click="advanced = !advanced">
      <template #leading><PIcon :name="advanced ? 'chevronDown' : 'chevronRight'" size="small" /></template>
      {{ t(advanced ? 'admin.accounts.gemini.oauthType.hideAdvanced' : 'admin.accounts.gemini.oauthType.showAdvanced') }}
    </PButton>
    <PInlineAlert v-if="advanced && !aiStudioEnabled" tone="neutral" data-testid="gemini-oauth-unavailable"
      :title="t('admin.accounts.oauth.gemini.aiStudioNotConfiguredShort')">
      <p>{{ t('admin.accounts.oauth.gemini.aiStudioNotConfiguredTip') }}</p>
    </PInlineAlert>
    <PFormField v-slot="field" :label="t('admin.accounts.gemini.tier.label')" :help="t('admin.accounts.gemini.tier.hint')" data-testid="gemini-oauth-tier">
      <PSelect v-if="oauthType === 'google_one'" :id="field.controlId" v-model="googleTier" :aria-describedby="field.describedBy" :options="googleTiers" :label="t('admin.accounts.gemini.tier.label')" />
      <PSelect v-else-if="oauthType === 'code_assist'" :id="field.controlId" v-model="gcpTier" :aria-describedby="field.describedBy" :options="gcpTiers" :label="t('admin.accounts.gemini.tier.label')" />
      <PSelect v-else :id="field.controlId" v-model="aiStudioTier" :aria-describedby="field.describedBy" :options="aiStudioTiers" :label="t('admin.accounts.gemini.tier.label')" />
    </PFormField>
  </div>
</template>

<style scoped>
.account-gemini-oauth { display: grid; gap: var(--p-space-12); min-width: 0; margin-block-start: var(--p-space-16); color: var(--p-color-text); font: var(--p-type-body); }
.account-gemini-oauth-name { font-weight: 500; }
.account-gemini-oauth-description { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.account-gemini-oauth-badges { display: flex; flex-wrap: wrap; gap: var(--p-space-4); margin-block-start: var(--p-space-4); }
.account-gemini-oauth-link { padding-inline: var(--p-space-8); font: var(--p-type-caption); }
.account-gemini-oauth-link a { display: inline-flex; align-items: center; gap: var(--p-space-4); max-width: 100%; min-height: var(--p-size-touch-target); color: var(--p-color-text-secondary); text-decoration: underline; text-underline-offset: 3px; overflow-wrap: anywhere; }
.account-gemini-oauth-link a:hover { color: var(--p-color-text); }
.account-gemini-oauth-link a:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 3px; }
.account-gemini-oauth > .p-button { justify-self: start; min-height: var(--p-size-touch-target); }
</style>
