<template>
  <p v-if="loading" role="status">{{ t('common.loading') }}</p>
  <div v-else-if="error" role="alert" class="space-y-2">
    <p>{{ error }}</p>
    <button type="button" class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
  </div>
  <form v-else-if="settings" data-test="risk-settings-form" class="space-y-4" @submit.prevent="save">
    <fieldset :disabled="saving" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <label v-for="field in modeFields" :key="field">
        <span class="input-label">{{ tr(field) }}</span>
        <Select v-model="settings[field]" :options="field === 'checkin_mode' ? checkinModeOptions : modeOptions" :aria-label="tr(field)" :searchable="false" :disabled="saving" />
        <span class="mt-1 block text-xs text-gray-500 dark:text-dark-400">{{ tr(field + 'Hint') }}</span>
        <span v-if="field === 'checkin_mode' && settings.checkin_mode === 'strict'" class="mt-1 block text-xs text-gray-500 dark:text-dark-400">{{ tr('strictHint') }}</span>
      </label>
      <div class="space-y-2">
        <label for="checkin-association-threshold" class="input-label">{{ tr('association_threshold') }}</label>
        <input id="checkin-association-threshold" v-model.number="settings.association_threshold" name="association_threshold" required type="number" min="1" max="3" step="1" class="input max-w-24" :aria-invalid="invalidAssociationThreshold" :aria-describedby="invalidAssociationThreshold ? 'checkin-association-hint checkin-association-error' : 'checkin-association-hint'" />
        <p id="checkin-association-hint" class="text-xs text-gray-500 dark:text-dark-400">{{ tr('association_thresholdHint') }}</p>
        <label class="flex items-center gap-2 text-sm">
          <input v-model="settings.association_require_browser" name="association_require_browser" type="checkbox" class="h-4 w-4 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-500 dark:bg-dark-800" aria-describedby="checkin-association-browser-hint" />
          <span>{{ tr('association_require_browser') }}</span>
        </label>
        <p id="checkin-association-browser-hint" class="text-xs text-gray-500 dark:text-dark-400">{{ tr('association_require_browserHint') }}</p>
      </div>
      <label v-for="field in numberFields" :key="field.key">
        <span class="input-label">{{ tr(field.key) }}</span>
        <input v-model.number="settings[field.key]" :name="field.key" required type="number" min="1" :max="field.max" step="1" class="input" />
      </label>
    </fieldset>
    <p v-if="hits" class="text-sm">{{ tr('hitsToday', hits) }}</p>
    <p v-if="invalidAssociationThreshold" id="checkin-association-error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ tr('associationThresholdError') }}</p>
    <p v-if="settings.cooldown_count <= settings.challenge_count" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ tr('thresholdError') }}</p>
    <button type="submit" class="btn btn-primary" :disabled="saving || invalidAssociationThreshold || settings.cooldown_count <= settings.challenge_count">{{ t('common.save') }}</button>
  </form>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { checkinRisk, type RiskConfig, type RiskSettings } from '@/api/admin/checkinRisk'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import Select from '@/components/common/Select.vue'

const { t } = useI18n()
const tr = (key: string, params = {}) => t('admin.checkinRisk.' + key, params)
const app = useAppStore()
const settings = ref<RiskSettings>()
const hits = ref<RiskConfig['registration_hits_today']>()
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const invalidAssociationThreshold = computed(() => {
  const threshold = settings.value?.association_threshold
  return typeof threshold !== 'number' || !Number.isInteger(threshold) || threshold < 1 || threshold > 3
})
const modeFields = ['registration_mode', 'checkin_mode'] as const
const modeOptions = computed(() => [
  { value: 'observe', label: tr('observe') },
  { value: 'enforce', label: tr('enforce') },
])
const checkinModeOptions = computed(() => [...modeOptions.value, { value: 'strict', label: tr('strict') }])
const numberFields = [
  { key: 'window_minutes', max: 1440 },
  { key: 'challenge_count', max: 10000 },
  { key: 'cooldown_count', max: 10000 },
  { key: 'cooldown_minutes', max: 10080 },
] as const

function applyConfig(config: RiskConfig) {
  const { registration_hits_today, ...editable } = config
  settings.value = {
    ...editable,
    association_threshold: editable.association_threshold ?? 2,
    association_require_browser: editable.association_require_browser ?? true,
  }
  if (registration_hits_today) hits.value = registration_hits_today
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    applyConfig(await checkinRisk.config())
  } catch (e) {
    error.value = extractApiErrorMessage(e, tr('loadError'))
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!settings.value || saving.value || invalidAssociationThreshold.value || settings.value.cooldown_count <= settings.value.challenge_count) return
  saving.value = true
  try {
    applyConfig(await checkinRisk.saveConfig({ ...settings.value }))
    app.showSuccess(tr('saved'))
  } catch (e) {
    app.showError(extractApiErrorMessage(e, tr('saveError')))
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>
