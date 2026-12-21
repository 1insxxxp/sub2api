<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { opsAPI } from '@/api/admin/ops'
import { PButton, PDialog, PFormField, PIconButton, PInlineAlert, PInput, PNumberInput, PSelect, PSettingsSection, PSkeleton, PSwitch } from '@/components/passion'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { OpsAlertRuntimeSettings, EmailNotificationConfig, OpsAdvancedSettings, OpsMetricThresholds } from '../types'

const { t } = useI18n()
const appStore = useAppStore()
const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const loading = ref(false)
const settingsLoaded = ref(false)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const saveDetails = ref('')
const saveFeedback = ref<HTMLElement>()
const runtimeSettings = ref<OpsAlertRuntimeSettings | null>(null)
const emailConfig = ref<EmailNotificationConfig | null>(null)
const advancedSettings = ref<OpsAdvancedSettings | null>(null)
const metricThresholds = ref<OpsMetricThresholds>({})
const recipientInputs = ref({ alert: '', report: '' })
const recipientErrors = ref({ alert: '', report: '' })
const numberValidity = ref<Record<string, boolean>>({})
let requestId = 0
onBeforeUnmount(() => { requestId++ })

async function loadAllSettings() {
  if (!props.show || saving.value) return
  const current = ++requestId
  settingsLoaded.value = false
  loading.value = true
  loadError.value = ''
  try {
    const [runtime, email, advanced, thresholds] = await Promise.all([
      opsAPI.getAlertRuntimeSettings(), opsAPI.getEmailNotificationConfig(),
      opsAPI.getAdvancedSettings(), opsAPI.getMetricThresholds()
    ])
    if (current !== requestId) return
    runtimeSettings.value = runtime
    emailConfig.value = email
    advancedSettings.value = {
      ...advanced,
      openai_account_quota_auto_pause: advanced.openai_account_quota_auto_pause ?? {
        default_threshold_5h: 0, default_threshold_7d: 0
      }
    }
    metricThresholds.value = {
      sla_percent_min: thresholds?.sla_percent_min ?? 99.5,
      ttft_p99_ms_max: thresholds?.ttft_p99_ms_max ?? 500,
      request_error_rate_percent_max: thresholds?.request_error_rate_percent_max ?? 5,
      upstream_error_rate_percent_max: thresholds?.upstream_error_rate_percent_max ?? 5
    }
    settingsLoaded.value = true
  } catch (error) {
    if (current === requestId) loadError.value = extractApiErrorMessage(error, t('admin.ops.settings.loadFailed'))
  } finally {
    if (current === requestId) loading.value = false
  }
}

watch(() => props.show, show => {
  requestId++
  if (show) {
    saveError.value = ''
    saveDetails.value = ''
    recipientInputs.value = { alert: '', report: '' }
    recipientErrors.value = { alert: '', report: '' }
    numberValidity.value = {}
    void loadAllSettings()
  } else {
    loading.value = false
    settingsLoaded.value = false
  }
}, { immediate: true })

function close() {
  if (!saving.value) emit('close')
}

type RecipientTarget = 'alert' | 'report'
const recipientSections = computed(() => [
  { target: 'alert' as const, title: t('admin.ops.settings.alertConfig'), enabled: t('admin.ops.settings.enableAlert'), label: t('admin.ops.settings.alertRecipients') },
  { target: 'report' as const, title: t('admin.ops.settings.reportConfig'), enabled: t('admin.ops.settings.enableReport'), label: t('admin.ops.settings.reportRecipients') }
])
const severityOptions = computed(() => [
  { value: '', label: t('admin.ops.email.minSeverityAll') },
  { value: 'critical', label: t('common.critical') },
  { value: 'warning', label: t('common.warning') },
  { value: 'info', label: t('common.info') }
])
const refreshOptions = computed(() => [15, 30, 60].map(value => ({ value, label: t(`admin.ops.settings.refreshInterval${value}s`) })))

function addRecipient(target: RecipientTarget) {
  if (!emailConfig.value || saving.value) return
  const email = recipientInputs.value[target].trim().toLowerCase()
  recipientErrors.value[target] = ''
  if (!email) return
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    recipientErrors.value[target] = t('common.invalidEmail')
    return
  }
  const recipients = emailConfig.value[target].recipients
  if (!recipients.includes(email)) recipients.push(email)
  recipientInputs.value[target] = ''
}

function removeRecipient(target: RecipientTarget, email: string) {
  if (!emailConfig.value || saving.value) return
  emailConfig.value[target].recipients = emailConfig.value[target].recipients.filter(value => value !== email)
}

// Required empty fields remain invalid; optional fields preserve null.
function numberModel(read: () => number | null | undefined, write: (value: number | null) => void, optional = false) {
  return computed({
    get: () => { const value = read(); return value == null || !Number.isFinite(value) ? null : value },
    set: (value: number | null) => write(value === null && !optional ? Number.NaN : value)
  })
}
const evaluationInterval = numberModel(() => runtimeSettings.value?.evaluation_interval_seconds, value => {
  if (runtimeSettings.value) runtimeSettings.value.evaluation_interval_seconds = Number(value)
})
const thresholdFields = [
  { key: 'sla_percent_min', label: 'slaMinPercent', help: 'slaMinPercentHint', max: 100, step: 0.1 },
  { key: 'ttft_p99_ms_max', label: 'ttftP99MaxMs', help: 'ttftP99MaxMsHint', max: undefined, step: 50 },
  { key: 'request_error_rate_percent_max', label: 'requestErrorRateMaxPercent', help: 'requestErrorRateMaxPercentHint', max: 100, step: 0.1 },
  { key: 'upstream_error_rate_percent_max', label: 'upstreamErrorRateMaxPercent', help: 'upstreamErrorRateMaxPercentHint', max: 100, step: 0.1 }
] as const
const thresholdModels = Object.fromEntries(thresholdFields.map(field => [field.key,
  numberModel(() => metricThresholds.value[field.key], value => { metricThresholds.value[field.key] = value }, true)
]))
const retentionFields = [
  { key: 'error_log_retention_days', label: 'errorLogRetentionDays' },
  { key: 'minute_metrics_retention_days', label: 'minuteMetricsRetentionDays' },
  { key: 'hourly_metrics_retention_days', label: 'hourlyMetricsRetentionDays' }
] as const
const retentionModels = Object.fromEntries(retentionFields.map(field => [field.key,
  numberModel(() => advancedSettings.value?.data_retention[field.key], value => {
    if (advancedSettings.value) advancedSettings.value.data_retention[field.key] = Number(value)
  })
]))
const quotaFields = [
  { key: 'default_threshold_5h', label: 'openaiQuotaAutoPauseDefault5h', testId: 'ops-quota-auto-pause-5h' },
  { key: 'default_threshold_7d', label: 'openaiQuotaAutoPauseDefault7d', testId: 'ops-quota-auto-pause-7d' }
] as const
const quotaModels = Object.fromEntries(quotaFields.map(field => [field.key, numberModel(() => {
  const value = advancedSettings.value?.openai_account_quota_auto_pause[field.key]
  return value != null && value !== 0 ? Math.round(value * 1000) / 10 : null
}, value => {
  if (advancedSettings.value) advancedSettings.value.openai_account_quota_auto_pause[field.key] = value == null ? 0 : value / 100
}, true)]))

const validation = computed(() => {
  const errors: string[] = []
  const inRange = (value: number, min: number, max = Infinity) => Number.isFinite(value) && value >= min && value <= max
  if (numberValidity.value.evaluation === false || runtimeSettings.value && !inRange(runtimeSettings.value.evaluation_interval_seconds, 1, 86400)) {
    errors.push(t('admin.ops.runtime.validation.evalIntervalRange'))
  }
  if (advancedSettings.value) {
    if (retentionFields.some(field => numberValidity.value[field.key] === false || !inRange(advancedSettings.value!.data_retention[field.key], 0, 365))) {
      errors.push(t('admin.ops.settings.validation.retentionDaysRange'))
    }
    if (quotaFields.some(field => numberValidity.value[field.key] === false || !inRange(advancedSettings.value!.openai_account_quota_auto_pause[field.key], 0, 1))) {
      errors.push(t('admin.ops.settings.validation.openaiQuotaAutoPauseRange'))
    }
  }
  const thresholdErrors = ['slaMinPercentRange', 'ttftP99MaxRange', 'requestErrorRateMaxRange', 'upstreamErrorRateMaxRange']
  thresholdFields.forEach((field, index) => {
    const value = metricThresholds.value[field.key]
    if (numberValidity.value[field.key] === false || value != null && !inRange(value, 0, field.max)) errors.push(t(`admin.ops.settings.validation.${thresholdErrors[index]}`))
  })
  return { valid: errors.length === 0, errors }
})

async function saveAllSettings() {
  if (loading.value || !settingsLoaded.value || saving.value || !validation.value.valid
    || !runtimeSettings.value || !emailConfig.value || !advancedSettings.value) return
  saving.value = true
  saveError.value = ''
  saveDetails.value = ''
  const email = {
    ...emailConfig.value,
    alert: { ...emailConfig.value.alert, recipients: [...emailConfig.value.alert.recipients] },
    report: { ...emailConfig.value.report, recipients: [...emailConfig.value.report.recipients] }
  }
  if (!email.alert.recipients.length) email.alert.enabled = false
  if (!email.report.recipients.length) email.report.enabled = false
  const operations: Array<{ label: string; run: () => Promise<unknown> }> = [
    { label: t('admin.ops.settings.dataCollection'), run: () => opsAPI.updateAlertRuntimeSettings(runtimeSettings.value!) },
    { label: t('admin.ops.settings.emailSettings'), run: () => opsAPI.updateEmailNotificationConfig(email) },
    { label: t('admin.ops.settings.advancedSettings'), run: () => opsAPI.updateAdvancedSettings(advancedSettings.value!) },
    { label: t('admin.ops.settings.metricThresholds'), run: () => opsAPI.updateMetricThresholds(metricThresholds.value) }
  ]
  try {
    // All four independent writes must settle before the form can be edited or retried.
    const results = await Promise.allSettled(operations.map(operation => Promise.resolve().then(operation.run)))
    const failed = results.flatMap((result, index) => result.status === 'rejected' ? [operations[index].label] : [])
    if (failed.length) {
      saveDetails.value = results.flatMap((result, index) => result.status === 'rejected'
        ? [`${operations[index].label} - ${extractApiErrorMessage(result.reason, t('admin.ops.settings.saveFailed'))}`] : []).join('\n')
      saveError.value = failed.length === operations.length
        ? t('admin.ops.settings.saveFailed')
        : t('admin.ops.settings.partialSaveFailed', { sections: failed.join(', ') })
      await nextTick()
      saveFeedback.value?.focus()
      return
    }
    emailConfig.value = email
    appStore.showSuccess(t('admin.ops.settings.saveSuccess'))
    emit('saved')
    emit('close')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <PDialog :open="show" :title="t('admin.ops.settings.title')" :close-label="t('common.close')"
    width="extra-wide" :dismissible="!saving" @close="close">
    <div v-if="loading" class="ops-settings-loading" role="status" :aria-label="t('common.loading')">
      <PSkeleton v-for="row in 6" :key="row" height="40px" />
    </div>
    <PInlineAlert v-else-if="loadError" tone="danger" :title="t('admin.ops.settings.loadFailed')">
      <p v-if="loadError !== t('admin.ops.settings.loadFailed')">{{ loadError }}</p>
      <template #actions><PButton @click="loadAllSettings">{{ t('common.retry') }}</PButton></template>
    </PInlineAlert>
    <form v-else-if="settingsLoaded && runtimeSettings && emailConfig && advancedSettings" id="ops-settings-form"
      class="ops-settings-form" novalidate :aria-busy="saving" @submit.prevent="saveAllSettings">
      <div v-if="saveError" ref="saveFeedback" class="ops-settings-feedback" tabindex="-1">
        <PInlineAlert tone="danger" :title="saveError"><p class="ops-settings-errors">{{ saveDetails }}</p></PInlineAlert>
      </div>
      <PInlineAlert v-if="!validation.valid" tone="warning" :title="t('admin.ops.settings.validation.title')">
        <ul><li v-for="error in validation.errors" :key="error">{{ error }}</li></ul>
      </PInlineAlert>
      <fieldset :disabled="saving" class="ops-settings-fields">
        <PSettingsSection :title="t('admin.ops.settings.dataCollection')">
          <PFormField v-slot="field" :label="t('admin.ops.settings.evaluationInterval')" :help="t('admin.ops.settings.evaluationIntervalHint')">
            <PNumberInput :id="field.controlId" v-model="evaluationInterval" :min="1" :max="86400" :aria-describedby="field.describedBy"
              @validity-change="numberValidity.evaluation = $event.valid" />
          </PFormField>
        </PSettingsSection>
        <PSettingsSection v-for="section in recipientSections" :key="section.target" :title="section.title">
          <PSwitch v-model="emailConfig[section.target].enabled" :label="section.enabled" />
          <template v-if="emailConfig[section.target].enabled">
            <PFormField v-slot="field" :label="section.label" :help="t('admin.ops.settings.recipientsHint')" :error="recipientErrors[section.target]">
              <div class="ops-recipient-input">
                <PInput :id="field.controlId" v-model="recipientInputs[section.target]" type="email"
                  :placeholder="t('admin.ops.settings.emailPlaceholder')" :aria-describedby="field.describedBy" :aria-invalid="field.invalid"
                  @input="recipientErrors[section.target] = ''" @keydown.enter.prevent="addRecipient(section.target)" />
                <PIconButton icon="plus" variant="secondary" :label="t('admin.ops.settings.addRecipient')" @click="addRecipient(section.target)" />
              </div>
            </PFormField>
            <ul v-if="emailConfig[section.target].recipients.length" class="ops-recipients" :aria-label="section.label">
              <li v-for="email in emailConfig[section.target].recipients" :key="email">
                <span>{{ email }}</span>
                <PIconButton icon="x" :label="t('admin.ops.settings.removeRecipient', { email })" @click="removeRecipient(section.target, email)" />
              </li>
            </ul>
            <PFormField v-if="section.target === 'alert'" v-slot="field" :label="t('admin.ops.settings.minSeverity')">
              <PSelect :id="field.controlId" :model-value="emailConfig.alert.min_severity" :label="t('admin.ops.settings.minSeverity')"
                :options="severityOptions" :disabled="saving" @update:model-value="emailConfig.alert.min_severity = ($event ?? '') as EmailNotificationConfig['alert']['min_severity']" />
            </PFormField>
            <template v-else>
              <PSwitch v-model="emailConfig.report.daily_summary_enabled" :label="t('admin.ops.settings.dailySummary')" />
              <PFormField v-if="emailConfig.report.daily_summary_enabled" v-slot="field" :label="t('admin.ops.settings.dailySchedule')">
                <PInput :id="field.controlId" v-model="emailConfig.report.daily_summary_schedule" placeholder="0 9 * * *" />
              </PFormField>
              <PSwitch v-model="emailConfig.report.weekly_summary_enabled" :label="t('admin.ops.settings.weeklySummary')" />
              <PFormField v-if="emailConfig.report.weekly_summary_enabled" v-slot="field" :label="t('admin.ops.settings.weeklySchedule')">
                <PInput :id="field.controlId" v-model="emailConfig.report.weekly_summary_schedule" placeholder="0 9 * * 1" />
              </PFormField>
            </template>
          </template>
        </PSettingsSection>
        <PSettingsSection :title="t('admin.ops.settings.metricThresholds')" :description="t('admin.ops.settings.metricThresholdsHint')">
          <div class="ops-settings-grid">
            <PFormField v-for="setting in thresholdFields" :key="setting.key" v-slot="field"
              :label="t(`admin.ops.settings.${setting.label}`)" :help="t(`admin.ops.settings.${setting.help}`)">
              <PNumberInput :id="field.controlId" v-model="thresholdModels[setting.key].value" :min="0" :max="setting.max" :step="setting.step" :aria-describedby="field.describedBy"
                @validity-change="numberValidity[setting.key] = $event.valid" />
            </PFormField>
          </div>
        </PSettingsSection>
        <details class="ops-settings-advanced">
          <summary>{{ t('admin.ops.settings.advancedSettings') }}</summary>
          <PSettingsSection :title="t('admin.ops.settings.dataRetention')" :description="t('admin.ops.settings.retentionDaysHint')">
            <PSwitch v-model="advancedSettings.data_retention.cleanup_enabled" :label="t('admin.ops.settings.enableCleanup')" />
            <PFormField v-slot="field" :label="t('admin.ops.settings.cleanupSchedule')" :help="t('admin.ops.settings.cleanupScheduleHint')">
              <PInput :id="field.controlId" v-model="advancedSettings.data_retention.cleanup_schedule" placeholder="0 2 * * *" :aria-describedby="field.describedBy" />
            </PFormField>
            <div class="ops-settings-grid">
              <PFormField v-for="setting in retentionFields" :key="setting.key" v-slot="field" :label="t(`admin.ops.settings.${setting.label}`)">
                <PNumberInput :id="field.controlId" v-model="retentionModels[setting.key].value" :min="0" :max="365"
                  @validity-change="numberValidity[setting.key] = $event.valid" />
              </PFormField>
            </div>
          </PSettingsSection>
          <PSettingsSection :title="t('admin.ops.settings.aggregation')" :description="t('admin.ops.settings.aggregationHint')">
            <PSwitch v-model="advancedSettings.aggregation.aggregation_enabled" :label="t('admin.ops.settings.enableAggregation')" />
          </PSettingsSection>
          <PSettingsSection :title="t('admin.ops.settings.openaiQuotaAutoPause')" :description="t('admin.ops.settings.openaiQuotaAutoPauseHint')">
            <div class="ops-settings-grid">
              <PFormField v-for="setting in quotaFields" :key="setting.key" v-slot="field" :label="t(`admin.ops.settings.${setting.label}`)" :help="t('admin.ops.settings.openaiQuotaAutoPauseThresholdHint')">
                <PNumberInput :id="field.controlId" v-model="quotaModels[setting.key].value" :min="0" :max="100" :step="0.1" :data-testid="setting.testId" :aria-describedby="field.describedBy"
                  @validity-change="numberValidity[setting.key] = $event.valid" />
              </PFormField>
            </div>
          </PSettingsSection>
          <PSettingsSection :title="t('admin.ops.settings.errorFiltering')">
            <PSwitch v-model="advancedSettings.ignore_count_tokens_errors" :label="t('admin.ops.settings.ignoreCountTokensErrors')" aria-describedby="ops-ignore-count-help" />
            <p id="ops-ignore-count-help" class="p-help">{{ t('admin.ops.settings.ignoreCountTokensErrorsHint') }}</p>
            <PSwitch v-model="advancedSettings.ignore_context_canceled" :label="t('admin.ops.settings.ignoreContextCanceled')" aria-describedby="ops-ignore-canceled-help" />
            <p id="ops-ignore-canceled-help" class="p-help">{{ t('admin.ops.settings.ignoreContextCanceledHint') }}</p>
          </PSettingsSection>
          <PSettingsSection :title="t('admin.ops.settings.autoRefresh')" :description="t('admin.ops.settings.enableAutoRefreshHint')">
            <PSwitch v-model="advancedSettings.auto_refresh_enabled" :label="t('admin.ops.settings.enableAutoRefresh')" />
            <PFormField v-if="advancedSettings.auto_refresh_enabled" v-slot="field" :label="t('admin.ops.settings.refreshInterval')">
              <PSelect :id="field.controlId" :model-value="advancedSettings.auto_refresh_interval_seconds" :label="t('admin.ops.settings.refreshInterval')"
                :options="refreshOptions" :disabled="saving" @update:model-value="advancedSettings.auto_refresh_interval_seconds = $event ?? advancedSettings.auto_refresh_interval_seconds" />
            </PFormField>
          </PSettingsSection>
          <PSettingsSection :title="t('admin.ops.settings.dashboardCards')">
            <PSwitch v-model="advancedSettings.display_alert_events" :label="t('admin.ops.settings.displayAlertEvents')" aria-describedby="ops-alert-events-help" />
            <p id="ops-alert-events-help" class="p-help">{{ t('admin.ops.settings.displayAlertEventsHint') }}</p>
            <PSwitch v-model="advancedSettings.display_openai_token_stats" :label="t('admin.ops.settings.displayOpenAITokenStats')" aria-describedby="ops-token-stats-help" />
            <p id="ops-token-stats-help" class="p-help">{{ t('admin.ops.settings.displayOpenAITokenStatsHint') }}</p>
          </PSettingsSection>
        </details>
      </fieldset>
    </form>
    <template #footer>
      <PButton :disabled="saving" @click="close">{{ t('common.cancel') }}</PButton>
      <PButton form="ops-settings-form" type="submit" variant="primary" :loading="saving"
        :disabled="loading || !settingsLoaded || !validation.valid">{{ t('common.save') }}</PButton>
    </template>
  </PDialog>
</template>

<style scoped>
.ops-settings-loading { display: grid; gap: 16px; padding-block: 16px; }
.ops-settings-form { display: grid; gap: 16px; }
.ops-settings-errors { white-space: pre-line; overflow-wrap: anywhere; }
.ops-settings-fields { min-width: 0; border: 0; margin: 0; padding: 0; }
.ops-settings-fields > .p-settings:first-child { border-top: 0; padding-top: 0; }
.ops-settings-fields :deep(.p-switch) { justify-self: start; justify-content: flex-start; text-align: start; }
.ops-settings-fields :deep(.p-switch > span) { flex: none; }
.ops-settings-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.ops-recipient-input { display: flex; align-items: center; gap: 8px; min-width: 0; }
.ops-recipient-input > .p-input { flex: 1; min-width: 0; }
.ops-recipients { display: grid; gap: 4px; margin: 0; padding: 0; list-style: none; }
.ops-recipients li { display: flex; align-items: center; justify-content: space-between; gap: 8px; min-width: 0; border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-recipients li > span { min-width: 0; overflow-wrap: anywhere; }
.ops-recipients .p-icon-button { flex: none; }
.ops-settings-advanced { border-top: 1px solid var(--p-color-border-subtle); }
.ops-settings-advanced > summary { padding-block: 16px; cursor: pointer; font-weight: 600; }
.ops-settings-form ul:not(.ops-recipients) { margin: 0; padding-inline-start: 20px; }
@media (max-width: 767px) { .ops-settings-grid { grid-template-columns: minmax(0, 1fr); } }
</style>
