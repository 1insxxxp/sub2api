<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput, PNumberInput, PRadioGroup, PSelect, PSettingsSection, PSwitch } from '@/components/passion'
import './accountAdvancedFields.css'

const props = defineProps<{ tlsFingerprintProfiles: { id: number; name: string }[] }>()
const windowCostEnabled = defineModel<boolean>('windowCostEnabled', { required: true })
const windowCostLimit = defineModel<number | null>('windowCostLimit', { required: true })
const windowCostStickyReserve = defineModel<number | null>('windowCostStickyReserve', { required: true })
const sessionLimitEnabled = defineModel<boolean>('sessionLimitEnabled', { required: true })
const maxSessions = defineModel<number | null>('maxSessions', { required: true })
const sessionIdleTimeout = defineModel<number | null>('sessionIdleTimeout', { required: true })
const rpmLimitEnabled = defineModel<boolean>('rpmLimitEnabled', { required: true })
const baseRpm = defineModel<number | null>('baseRpm', { required: true })
const rpmStrategy = defineModel<'tiered' | 'sticky_exempt'>('rpmStrategy', { required: true })
const rpmStickyBuffer = defineModel<number | null>('rpmStickyBuffer', { required: true })
const userMsgQueueMode = defineModel<string>('userMsgQueueMode', { required: true })
const tlsFingerprintEnabled = defineModel<boolean>('tlsFingerprintEnabled', { required: true })
const tlsFingerprintProfileId = defineModel<number | null>('tlsFingerprintProfileId', { required: true })
const sessionIdMaskingEnabled = defineModel<boolean>('sessionIdMaskingEnabled', { required: true })
const cacheTtlOverrideEnabled = defineModel<boolean>('cacheTtlOverrideEnabled', { required: true })
const cacheTtlOverrideTarget = defineModel<string>('cacheTtlOverrideTarget', { required: true })
const customBaseUrlEnabled = defineModel<boolean>('customBaseUrlEnabled', { required: true })
const customBaseUrl = defineModel<string>('customBaseUrl', { required: true })
const { t } = useI18n()

const strategyOptions = computed(() => [
  { value: 'tiered' as const, label: t('admin.accounts.quotaControl.rpmLimit.strategyTiered'), description: t('admin.accounts.quotaControl.rpmLimit.strategyTieredHint') },
  { value: 'sticky_exempt' as const, label: t('admin.accounts.quotaControl.rpmLimit.strategyStickyExempt'), description: t('admin.accounts.quotaControl.rpmLimit.strategyStickyExemptHint') },
])
const queueOptions = computed(() => [
  { value: '', label: t('admin.accounts.quotaControl.rpmLimit.umqModeOff') },
  { value: 'throttle', label: t('admin.accounts.quotaControl.rpmLimit.umqModeThrottle') },
  { value: 'serialize', label: t('admin.accounts.quotaControl.rpmLimit.umqModeSerialize') },
])
const fingerprintOptions = computed(() => [
  { value: '', label: t('admin.accounts.quotaControl.tlsFingerprint.defaultProfile') },
  ...(props.tlsFingerprintProfiles.length ? [{ value: -1, label: t('admin.accounts.quotaControl.tlsFingerprint.randomProfile') }] : []),
  ...props.tlsFingerprintProfiles.map(profile => ({ value: profile.id, label: profile.name })),
])
const fingerprint = computed<string | number>({
  get: () => tlsFingerprintProfileId.value ?? '',
  set: value => { tlsFingerprintProfileId.value = value === '' ? null : Number(value) },
})
const cacheOptions = [{ value: '5m', label: '5m' }, { value: '1h', label: '1h' }]
</script>

<template>
  <div class="account-session-settings" data-testid="account-session-settings">
    <header class="account-session-heading">
      <h3>{{ t('admin.accounts.quotaControl.title') }}</h3>
      <p class="p-help">{{ t('admin.accounts.quotaControl.hint') }}</p>
    </header>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.windowCost.label')" :description="t('admin.accounts.quotaControl.windowCost.hint')">
      <template #aside><PSwitch v-model="windowCostEnabled" :label="t('admin.accounts.quotaControl.windowCost.label')" hide-label /></template>
      <div v-if="windowCostEnabled" class="account-settings-fields">
        <PNumberInput v-model="windowCostLimit" :label="t('admin.accounts.quotaControl.windowCost.limit')" :min="0"
          :placeholder="t('admin.accounts.quotaControl.windowCost.limitPlaceholder')" :help="t('admin.accounts.quotaControl.windowCost.limitHint')" data-testid="window-cost-limit">
          <template #prefix><span class="account-settings-unit">$</span></template>
        </PNumberInput>
        <PNumberInput v-model="windowCostStickyReserve" :label="t('admin.accounts.quotaControl.windowCost.stickyReserve')" :min="0"
          :placeholder="t('admin.accounts.quotaControl.windowCost.stickyReservePlaceholder')" :help="t('admin.accounts.quotaControl.windowCost.stickyReserveHint')" data-testid="window-cost-sticky-reserve">
          <template #prefix><span class="account-settings-unit">$</span></template>
        </PNumberInput>
      </div>
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.sessionLimit.label')" :description="t('admin.accounts.quotaControl.sessionLimit.hint')">
      <template #aside><PSwitch v-model="sessionLimitEnabled" :label="t('admin.accounts.quotaControl.sessionLimit.label')" hide-label /></template>
      <div v-if="sessionLimitEnabled" class="account-settings-fields">
        <PNumberInput v-model="maxSessions" :label="t('admin.accounts.quotaControl.sessionLimit.maxSessions')" :min="1" :precision="0"
          :placeholder="t('admin.accounts.quotaControl.sessionLimit.maxSessionsPlaceholder')" :help="t('admin.accounts.quotaControl.sessionLimit.maxSessionsHint')" data-testid="max-sessions" />
        <PNumberInput v-model="sessionIdleTimeout" :label="t('admin.accounts.quotaControl.sessionLimit.idleTimeout')" :min="1" :precision="0"
          :placeholder="t('admin.accounts.quotaControl.sessionLimit.idleTimeoutPlaceholder')" :help="t('admin.accounts.quotaControl.sessionLimit.idleTimeoutHint')" data-testid="session-idle-timeout">
          <template #suffix><span class="account-settings-unit">{{ t('common.minutes') }}</span></template>
        </PNumberInput>
      </div>
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.rpmLimit.label')" :description="t('admin.accounts.quotaControl.rpmLimit.hint')">
      <template #aside><PSwitch v-model="rpmLimitEnabled" :label="t('admin.accounts.quotaControl.rpmLimit.label')" hide-label /></template>
      <template v-if="rpmLimitEnabled">
        <PNumberInput v-model="baseRpm" :label="t('admin.accounts.quotaControl.rpmLimit.baseRpm')" :min="1" :max="1000" :precision="0"
          :placeholder="t('admin.accounts.quotaControl.rpmLimit.baseRpmPlaceholder')" :help="t('admin.accounts.quotaControl.rpmLimit.baseRpmHint')" data-testid="base-rpm" />
        <PRadioGroup v-model="rpmStrategy" :options="strategyOptions" :label="t('admin.accounts.quotaControl.rpmLimit.strategy')" orientation="horizontal" data-testid="rpm-strategy" />
        <PNumberInput v-if="rpmStrategy === 'tiered'" v-model="rpmStickyBuffer" :label="t('admin.accounts.quotaControl.rpmLimit.stickyBuffer')" :min="1" :precision="0"
          :placeholder="t('admin.accounts.quotaControl.rpmLimit.stickyBufferPlaceholder')" :help="t('admin.accounts.quotaControl.rpmLimit.stickyBufferHint')" data-testid="rpm-sticky-buffer" />
      </template>
      <PRadioGroup v-model="userMsgQueueMode" :options="queueOptions" :label="t('admin.accounts.quotaControl.rpmLimit.userMsgQueue')"
        :help="t('admin.accounts.quotaControl.rpmLimit.userMsgQueueHint')" orientation="horizontal" data-testid="user-message-queue-mode" />
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.tlsFingerprint.label')" :description="t('admin.accounts.quotaControl.tlsFingerprint.hint')">
      <template #aside><PSwitch v-model="tlsFingerprintEnabled" :label="t('admin.accounts.quotaControl.tlsFingerprint.label')" hide-label /></template>
      <PFormField v-if="tlsFingerprintEnabled" v-slot="field" :label="t('admin.accounts.quotaControl.tlsFingerprint.label')">
        <PSelect :id="field.controlId" v-model="fingerprint" :options="fingerprintOptions" :label="t('admin.accounts.quotaControl.tlsFingerprint.label')" />
      </PFormField>
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.sessionIdMasking.label')" :description="t('admin.accounts.quotaControl.sessionIdMasking.hint')">
      <template #aside><PSwitch v-model="sessionIdMaskingEnabled" :label="t('admin.accounts.quotaControl.sessionIdMasking.label')" hide-label /></template>
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.cacheTTLOverride.label')" :description="t('admin.accounts.quotaControl.cacheTTLOverride.hint')">
      <template #aside><PSwitch v-model="cacheTtlOverrideEnabled" :label="t('admin.accounts.quotaControl.cacheTTLOverride.label')" hide-label /></template>
      <PFormField v-if="cacheTtlOverrideEnabled" v-slot="field" :label="t('admin.accounts.quotaControl.cacheTTLOverride.target')" :help="t('admin.accounts.quotaControl.cacheTTLOverride.targetHint')">
        <PSelect :id="field.controlId" v-model="cacheTtlOverrideTarget" :options="cacheOptions" :label="t('admin.accounts.quotaControl.cacheTTLOverride.target')" :aria-describedby="field.describedBy" />
      </PFormField>
    </PSettingsSection>

    <PSettingsSection class="account-settings-section" :title="t('admin.accounts.quotaControl.customBaseUrl.label')" :description="t('admin.accounts.quotaControl.customBaseUrl.hint')">
      <template #aside><PSwitch v-model="customBaseUrlEnabled" :label="t('admin.accounts.quotaControl.customBaseUrl.label')" hide-label /></template>
      <PFormField v-if="customBaseUrlEnabled" v-slot="field" :label="t('admin.accounts.quotaControl.customBaseUrl.label')">
        <PInput :id="field.controlId" v-model="customBaseUrl" :placeholder="t('admin.accounts.quotaControl.customBaseUrl.urlHint')" data-testid="session-relay-url" />
      </PFormField>
    </PSettingsSection>
  </div>
</template>

<style scoped>
.account-session-settings { min-width: 0; border-block-start: 1px solid var(--p-color-border-subtle); }
.account-session-heading { display: grid; gap: var(--p-space-4); padding-block: var(--p-space-20); }
.account-session-heading h3 { color: var(--p-color-text); font: var(--p-type-body); font-weight: 500; }
.account-session-heading .p-help { font: var(--p-type-caption); }
.account-settings-unit { padding-inline: var(--p-space-12); color: var(--p-color-text-secondary); font: var(--p-type-label); white-space: nowrap; }
</style>
