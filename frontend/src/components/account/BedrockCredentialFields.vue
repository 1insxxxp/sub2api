<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PCheckbox, PFormField, PInput, PRadioGroup, PSelect } from '@/components/passion'

defineProps<{ apiKeyMode: boolean; allowAuthChange?: boolean; creating?: boolean }>()
const authMode = defineModel<'sigv4' | 'apikey'>('authMode', { default: 'sigv4' })
const accessKeyId = defineModel<string>('accessKeyId', { default: '' })
const secretAccessKey = defineModel<string>('secretAccessKey', { default: '' })
const sessionToken = defineModel<string>('sessionToken', { default: '' })
const apiKey = defineModel<string>('apiKey', { default: '' })
const region = defineModel<string>('region', { default: 'us-east-1' })
const forceGlobal = defineModel<boolean>('forceGlobal', { default: false })
const { t } = useI18n()
const modes = computed(() => [
  { value: 'sigv4' as const, label: t('admin.accounts.bedrockAuthModeSigv4') },
  { value: 'apikey' as const, label: t('admin.accounts.bedrockAuthModeApikey') },
])
const regions = [
  ['US', [
    ['us-east-1', 'N. Virginia'], ['us-east-2', 'Ohio'], ['us-west-1', 'N. California'], ['us-west-2', 'Oregon'],
    ['us-gov-east-1', 'GovCloud US-East'], ['us-gov-west-1', 'GovCloud US-West'],
  ]],
  ['Europe', [
    ['eu-west-1', 'Ireland'], ['eu-west-2', 'London'], ['eu-west-3', 'Paris'], ['eu-central-1', 'Frankfurt'],
    ['eu-central-2', 'Zurich'], ['eu-south-1', 'Milan'], ['eu-south-2', 'Spain'], ['eu-north-1', 'Stockholm'],
  ]],
  ['Asia Pacific', [
    ['ap-northeast-1', 'Tokyo'], ['ap-northeast-2', 'Seoul'], ['ap-northeast-3', 'Osaka'], ['ap-south-1', 'Mumbai'],
    ['ap-south-2', 'Hyderabad'], ['ap-southeast-1', 'Singapore'], ['ap-southeast-2', 'Sydney'],
  ]],
  ['Canada', [['ca-central-1', 'Canada']]],
  ['South America', [['sa-east-1', 'S\u00e3o Paulo']]],
] as const
const regionOptions = regions.flatMap(([group, options]) => options.map(([value, name]) => ({ value, label: `${value} (${name})`, group })))
</script>

<template>
  <div class="bedrock-credentials" data-testid="bedrock-credentials">
    <PRadioGroup v-if="allowAuthChange" v-model="authMode" :label="t('admin.accounts.bedrockAuthMode')"
      :options="modes" orientation="horizontal" data-testid="bedrock-auth-mode" />
    <template v-if="!apiKeyMode">
      <PFormField v-slot="field" :label="t('admin.accounts.bedrockAccessKeyId')" :required="creating">
        <PInput :id="field.controlId" v-model="accessKeyId" type="text" :required="creating" class="bedrock-code"
          placeholder="AKIA..." data-testid="bedrock-access-key-id" autocomplete="off" />
      </PFormField>
      <PFormField v-slot="field" :label="t('admin.accounts.bedrockSecretAccessKey')" :required="creating"
        :help="creating ? undefined : t('admin.accounts.bedrockSecretKeyLeaveEmpty')">
        <PInput :id="field.controlId" v-model="secretAccessKey" type="password" :required="creating" class="bedrock-code"
          :aria-describedby="field.describedBy" :placeholder="creating ? undefined : t('admin.accounts.bedrockSecretKeyLeaveEmpty')"
          autocomplete="new-password" data-1p-ignore data-lpignore="true" data-bwignore="true" data-testid="bedrock-secret-access-key" />
      </PFormField>
      <PFormField v-slot="field" :label="t('admin.accounts.bedrockSessionToken')" :help="t('admin.accounts.bedrockSessionTokenHint')">
        <PInput :id="field.controlId" v-model="sessionToken" type="password" class="bedrock-code"
          :aria-describedby="field.describedBy" :placeholder="creating ? undefined : t('admin.accounts.bedrockSecretKeyLeaveEmpty')"
          autocomplete="new-password" data-1p-ignore data-lpignore="true" data-bwignore="true" data-testid="bedrock-session-token" />
      </PFormField>
    </template>
    <PFormField v-else v-slot="field" :label="t('admin.accounts.bedrockApiKeyInput')" :required="creating"
      :help="creating ? undefined : t('admin.accounts.bedrockApiKeyLeaveEmpty')">
      <PInput :id="field.controlId" v-model="apiKey" type="password" :required="creating" class="bedrock-code"
        :aria-describedby="field.describedBy" :placeholder="creating ? undefined : t('admin.accounts.bedrockApiKeyLeaveEmpty')"
        autocomplete="new-password" data-1p-ignore data-lpignore="true" data-bwignore="true" data-testid="bedrock-api-key" />
    </PFormField>
    <PFormField v-slot="field" :label="t('admin.accounts.bedrockRegion')" :help="t('admin.accounts.bedrockRegionHint')">
      <PSelect v-if="creating" :id="field.controlId" :model-value="region" :label="t('admin.accounts.bedrockRegion')"
        :options="regionOptions" :aria-describedby="field.describedBy" data-testid="bedrock-region"
        @update:model-value="value => { if (value !== null) region = value }" />
      <PInput v-else :id="field.controlId" v-model="region" type="text" :aria-describedby="field.describedBy"
        placeholder="us-east-1" class="bedrock-code" data-testid="bedrock-region" />
    </PFormField>
    <PCheckbox v-model="forceGlobal" :label="t('admin.accounts.bedrockForceGlobal')" data-testid="bedrock-force-global">
      <template #description>{{ t('admin.accounts.bedrockForceGlobalHint') }}</template>
    </PCheckbox>
  </div>
</template>

<style scoped>
.bedrock-credentials { display: grid; min-inline-size: 0; gap: var(--p-space-16); }
.bedrock-credentials :deep(input.bedrock-code) { font-family: var(--p-font-mono); }
.bedrock-credentials :deep(.p-select-trigger > span) { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
