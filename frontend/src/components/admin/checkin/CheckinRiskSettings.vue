<template>
  <p v-if="loading" role="status">{{ t('common.loading') }}</p>
  <div v-else-if="error" role="alert" class="space-y-2">
    <p>{{ error }}</p>
    <button type="button" class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
  </div>
  <form v-else-if="settings" data-test="risk-settings-form" class="space-y-4" @submit.prevent="save">
    <fieldset :disabled="saving" class="space-y-5">
      <div class="flex items-start justify-between gap-4">
        <div class="min-w-0 space-y-1">
          <p class="text-sm font-medium text-gray-900 dark:text-gray-100">{{ tr('checkinProtection') }}</p>
          <p id="checkin-protection-hint" class="max-w-2xl text-sm text-gray-500 dark:text-dark-400">{{ tr('checkinProtectionHint') }}</p>
        </div>
        <Toggle v-model="checkinEnabled" :disabled="saving" :aria-label="tr('checkinProtection')" aria-describedby="checkin-protection-hint" class="mt-0.5 motion-reduce:transition-none" />
      </div>
      <div class="flex items-start justify-between gap-4 border-t border-gray-200/60 pt-4 dark:border-dark-600/60">
        <div class="min-w-0 space-y-1">
          <p class="text-sm font-medium text-gray-900 dark:text-gray-100">{{ tr('registrationIdentityLimit') }}</p>
          <p id="registration-identity-limit-hint" class="max-w-2xl text-sm text-gray-500 dark:text-dark-400">{{ tr('registrationIdentityLimitHint') }}</p>
        </div>
        <Toggle v-model="settings.registration_identity_limit_enabled" :disabled="saving" :aria-label="tr('registrationIdentityLimit')" aria-describedby="registration-identity-limit-hint" class="mt-0.5 motion-reduce:transition-none" />
      </div>
      <div class="grid gap-4 border-t border-gray-200/60 pt-4 dark:border-dark-600/60 sm:grid-cols-2 lg:grid-cols-3">
        <label>
          <span class="input-label">{{ tr('registration_mode') }}</span>
          <Select v-model="settings.registration_mode" :options="modeOptions" :aria-label="tr('registration_mode')" :searchable="false" :disabled="saving" />
          <span class="mt-1 block text-xs text-gray-500 dark:text-dark-400">{{ tr('registration_modeHint') }}</span>
        </label>
        <label>
          <span class="input-label">{{ tr('association_threshold') }}</span>
          <input v-model.number="settings.association_threshold" name="association_threshold" required type="number" min="1" max="100" step="1" class="input" />
          <span class="mt-1 block text-xs text-gray-500 dark:text-dark-400">{{ tr('association_thresholdHint') }}</span>
        </label>
        <label v-for="field in numberFields" :key="field.key">
          <span class="input-label">{{ tr(field.key) }}</span>
          <input v-model.number="settings[field.key]" :name="field.key" required type="number" min="1" :max="field.max" step="1" class="input" />
        </label>
      </div>
    </fieldset>
    <p v-if="hits" class="text-sm">{{ tr('hitsToday', hits) }}</p>
    <p v-if="settings.cooldown_count <= settings.challenge_count" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ tr('thresholdError') }}</p>
    <button type="submit" class="btn btn-primary" :disabled="saving || settings.cooldown_count <= settings.challenge_count">{{ t('common.save') }}</button>
  </form>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { checkinRisk, type RiskConfig, type RiskSettings } from '@/api/admin/checkinRisk'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'

const { t } = useI18n()
const tr = (key: string, params = {}) => t('admin.checkinRisk.' + key, params)
const app = useAppStore()
const settings = ref<RiskSettings>()
const hits = ref<RiskConfig['registration_hits_today']>()
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const checkinEnabled = computed({
  get: () => settings.value?.checkin_mode === 'enforce' || settings.value?.checkin_mode === 'strict',
  set: (enabled: boolean) => {
    if (settings.value && !saving.value) settings.value.checkin_mode = enabled ? 'enforce' : 'observe'
  },
})
const modeOptions = computed(() => [
  { value: 'observe', label: tr('observe') },
  { value: 'enforce', label: tr('enforce') },
])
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
    registration_identity_limit_enabled: editable.registration_identity_limit_enabled ?? true,
    association_threshold: editable.association_threshold ?? 6,
    association_require_browser: false,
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
  if (!settings.value || saving.value || settings.value.cooldown_count <= settings.value.challenge_count) return
  if (!Number.isInteger(settings.value.association_threshold) || settings.value.association_threshold < 1 || settings.value.association_threshold > 100) {
    app.showError(tr('associationThresholdError'))
    return
  }
  saving.value = true
  try {
    applyConfig(await checkinRisk.saveConfig({
      ...settings.value,
      checkin_mode: checkinEnabled.value ? 'enforce' : 'observe',
      association_threshold: settings.value.association_threshold,
      association_require_browser: false,
    }))
    app.showSuccess(tr('saved'))
  } catch (e) {
    app.showError(extractApiErrorMessage(e, tr('saveError')))
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>
