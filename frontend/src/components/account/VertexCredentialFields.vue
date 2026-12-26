<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput, PRadioGroup, PSelect } from '@/components/passion'
import { VERTEX_LOCATION_OPTIONS } from '@/constants/account'

defineProps<{ apiKeyMode: boolean; allowAuthChange?: boolean; creating?: boolean }>()
const authMode = defineModel<'service_account' | 'apikey'>('authMode', { default: 'service_account' })
const apiKey = defineModel<string>('apiKey', { default: '' })
const projectId = defineModel<string>('projectId', { default: '' })
const location = defineModel<string>('location', { default: 'global' })
const { t } = useI18n()
const modes = computed(() => [
  { value: 'service_account' as const, label: t('admin.accounts.vertexAuthModeServiceAccount') },
  { value: 'apikey' as const, label: t('admin.accounts.vertexAuthModeApiKey') },
])
const locations = VERTEX_LOCATION_OPTIONS.flatMap(group => group.options.map(option => ({ ...option, group: group.label })))
</script>

<template>
  <div class="vertex-credentials" data-testid="vertex-credentials">
    <PRadioGroup v-if="allowAuthChange" v-model="authMode" :label="t('admin.accounts.vertexAuthMode')"
      :options="modes" orientation="horizontal" data-testid="vertex-auth-mode" />
    <PFormField v-if="apiKeyMode" v-slot="field" label="API Key" :required="creating"
      :help="t('admin.accounts.vertexApiKeyHint')">
      <PInput :id="field.controlId" v-model="apiKey" type="password" :required="creating"
        class="vertex-code" :aria-describedby="field.describedBy" autocomplete="new-password"
        data-1p-ignore data-lpignore="true" data-bwignore="true"
        :placeholder="creating ? undefined : t('admin.accounts.leaveEmptyToKeep')"
        :data-testid="creating ? 'vertex-api-key-input' : 'edit-vertex-api-key-input'" />
    </PFormField>
    <slot v-else name="upload" />
    <div class="vertex-project-location">
      <PFormField v-slot="field" label="Project ID" data-testid="vertex-project-id"
        :help="apiKeyMode ? t('admin.accounts.vertexApiKeyProjectIdHint') : creating ? undefined : t('admin.accounts.vertexSaJsonEditHint')">
        <PInput :id="field.controlId" v-model="projectId" type="text" class="vertex-code" :readonly="!apiKeyMode"
          :aria-describedby="field.describedBy"
          :placeholder="t(apiKeyMode ? 'admin.accounts.vertexApiKeyProjectIdPlaceholder' : 'admin.accounts.vertexProjectIdPlaceholder')"
          :data-testid="apiKeyMode ? creating ? 'vertex-api-key-project-id-input' : 'edit-vertex-api-key-project-id-input' : undefined" />
      </PFormField>
      <PFormField v-if="!apiKeyMode || projectId.trim()" v-slot="field" label="Location" required
        :help="t('admin.accounts.vertexLocationHint')" data-testid="vertex-location">
        <PSelect :id="field.controlId" :model-value="location" :options="locations" label="Location"
          aria-required="true" :aria-describedby="field.describedBy"
          @update:model-value="value => { if (value !== null) location = value }" />
      </PFormField>
    </div>
  </div>
</template>

<style scoped>
.vertex-credentials { display: grid; min-inline-size: 0; gap: var(--p-space-16); }
.vertex-project-location { display: grid; min-inline-size: 0; gap: var(--p-space-16); }
.vertex-credentials :deep(input.vertex-code) { font-family: var(--p-font-mono); }
.vertex-credentials :deep(.p-select-trigger > span) { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.vertex-credentials :deep(.p-options [role="option"]) { overflow-wrap: anywhere; }
@media (min-width: 640px) { .vertex-project-location { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
