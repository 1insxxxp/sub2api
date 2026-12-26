<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput, PRadioGroup, PSwitch } from '@/components/passion'

defineProps<{ allowTypeChange?: boolean; creating?: boolean; showProbe?: boolean }>()
const accountType = defineModel<'oauth' | 'upstream'>('accountType', { required: true })
const projectId = defineModel<string>('projectId', { default: '' })
const baseUrl = defineModel<string>('baseUrl', { default: '' })
const apiKey = defineModel<string>('apiKey', { default: '' })
const probeEnabled = defineModel<boolean>('probeEnabled', { default: false })
const { t } = useI18n()
const types = computed(() => [
  { value: 'oauth' as const, label: 'OAuth', description: t('admin.accounts.types.antigravityOauth') },
  { value: 'upstream' as const, label: 'API Key', description: t('admin.accounts.types.antigravityApikey') },
])
</script>

<template>
  <div class="antigravity-credentials" data-testid="antigravity-credentials">
    <PRadioGroup v-if="allowTypeChange" v-model="accountType" :label="t('admin.accounts.accountType')"
      :options="types" orientation="horizontal" data-testid="antigravity-account-type" />
    <PFormField v-if="accountType === 'oauth'" v-slot="field" :label="t('admin.accounts.antigravityProjectIdLabel')"
      :help="t('admin.accounts.antigravityProjectIdHint')">
      <PInput :id="field.controlId" v-model="projectId" type="text" class="antigravity-code"
        :aria-describedby="field.describedBy" :placeholder="t('admin.accounts.antigravityProjectIdPlaceholder')"
        data-testid="antigravity-project-id-input" />
    </PFormField>
    <template v-else>
      <PFormField v-slot="field" :label="t('admin.accounts.upstream.baseUrl')" :required="creating"
        :help="t('admin.accounts.upstream.baseUrlHint')">
        <PInput :id="field.controlId" v-model="baseUrl" type="text" :required="creating"
          :aria-describedby="field.describedBy" placeholder="https://cloudcode-pa.googleapis.com"
          data-testid="antigravity-upstream-base-url" />
      </PFormField>
      <PFormField v-slot="field" :label="t('admin.accounts.upstream.apiKey')" :required="creating"
        :help="t(creating ? 'admin.accounts.upstream.apiKeyHint' : 'admin.accounts.leaveEmptyToKeep')">
        <PInput :id="field.controlId" v-model="apiKey" type="password" :required="creating" class="antigravity-code"
          :aria-describedby="field.describedBy" autocomplete="new-password" data-1p-ignore data-lpignore="true"
          data-bwignore="true" placeholder="sk-..." data-testid="antigravity-upstream-api-key" />
      </PFormField>
      <PFormField v-if="showProbe" v-slot="field" class="antigravity-probe"
        :label="t('admin.accounts.upstreamBilling.autoProbe')" :help="t('admin.accounts.upstreamBilling.autoProbeHint')">
        <PSwitch :id="field.controlId" v-model="probeEnabled" :label="t('admin.accounts.upstreamBilling.autoProbe')"
          hide-label :aria-describedby="field.describedBy" data-testid="upstream-billing-auto-probe-antigravity" />
      </PFormField>
    </template>
  </div>
</template>

<style scoped>
.antigravity-credentials { display: grid; min-width: 0; gap: var(--p-space-16); }
.antigravity-credentials :deep(input.antigravity-code) { font-family: var(--p-font-mono); }
.antigravity-probe { grid-template-columns: minmax(0, 1fr) auto; column-gap: var(--p-space-16); padding-block-start: var(--p-space-16); border-block-start: 1px solid var(--p-color-border-subtle); }
.antigravity-probe :deep(.p-switch) { grid-column: 2; grid-row: 1 / span 2; align-self: center; }
.antigravity-probe :deep(.p-help) { grid-column: 1; }
</style>
