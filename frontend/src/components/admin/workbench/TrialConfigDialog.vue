<template>
  <BaseDialog
    :show="!closed"
    :title="t('onsiteSupport.admin.settings')"
    width="normal"
    appearance="neutral"
    :close-on-escape="!saving"
    :show-close-button="!saving"
    @close="close"
  >
    <p v-if="loading" role="status" class="trial-loading">
      {{ t('onsiteSupport.loading') }}
    </p>
    <PInlineAlert v-if="errorKey" tone="danger" urgent class="trial-error">
      {{ t(errorKey) }}
      <template v-if="!loaded && !forbidden" #actions>
        <PButton @click="load">{{ t('onsiteSupport.retry') }}</PButton>
      </template>
    </PInlineAlert>
    <form
      v-if="loaded"
      id="trial-config-form"
      class="trial-config"
      @submit.prevent="save"
    >
      <label class="trial-option">
        <input
          v-model="enabled"
          data-test="trial-config-enabled"
          type="checkbox"
          :disabled="saving || forbidden"
        />
        {{ t('onsiteSupport.admin.enabled') }}
      </label>
      <label class="config-field">
        {{ t('onsiteSupport.amount') }}
        <span class="p-input">
          <input
            v-model="amount"
            data-test="trial-config-amount"
            type="number"
            min="1"
            max="1000"
            step="1"
            required
            :aria-invalid="!validAmount"
            :aria-describedby="!validAmount ? 'trial-amount-error' : undefined"
            :disabled="saving || forbidden"
          />
        </span>
      </label>
      <PInlineAlert v-if="!validAmount" id="trial-amount-error" tone="danger" urgent>
        {{ t('onsiteSupport.errors.amount') }}
      </PInlineAlert>
      <label class="config-field">
        {{ t('onsiteSupport.admin.aiBaseUrl') }}
        <PInput
          v-model="baseUrl"
          data-test="trial-config-url"
          type="url"
          :disabled="saving || forbidden"
        />
      </label>
      <label class="config-field">
        {{ t('onsiteSupport.admin.aiModel') }}
        <PInput
          v-model="model"
          data-test="trial-config-model"
          :disabled="saving || forbidden"
        />
      </label>
      <label class="config-field">
        {{ t('onsiteSupport.admin.aiKey') }}
        <PInput
          v-model="apiKey"
          data-test="trial-config-key"
          type="password"
          autocomplete="new-password"
          :placeholder="t(keyConfigured ? 'onsiteSupport.admin.keyConfigured' : 'onsiteSupport.admin.keyUnconfigured')"
          :disabled="saving || forbidden || clearKey"
        />
      </label>
      <label v-if="keyConfigured" class="trial-option">
        <input
          v-model="clearKey"
          data-test="trial-config-clear-key"
          type="checkbox"
          :disabled="saving || forbidden"
          @change="apiKey = ''"
        />
        {{ t('onsiteSupport.admin.clearKey') }}
      </label>
    </form>
    <template #footer>
      <PButton :disabled="saving" @click="close">
        {{ t('common.cancel') }}
      </PButton>
      <PButton
        data-test="trial-config-save"
        type="submit"
        form="trial-config-form"
        variant="primary"
        :loading="saving"
        :disabled="!loaded || loading || saving || forbidden || !validAmount"
      >
        {{ t(saving ? 'onsiteSupport.admin.saving' : 'onsiteSupport.admin.save') }}
      </PButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PInlineAlert, PInput } from '@/components/passion'
import { getTrialConfig, saveTrialConfig, type TrialConfigInput } from '@/api/admin/trials'

const emit = defineEmits<{
  close: []
  saved: []
}>()
const { t } = useI18n()
const auth = useAuthStore()
const identity = () => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`
const actor = identity()
const closed = ref(false)
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const forbidden = ref(false)
const errorKey = ref('')
const enabled = ref(true)
const amount = ref<number | string>(15)
const baseUrl = ref('')
const model = ref('')
const apiKey = ref('')
const keyConfigured = ref(false)
const clearKey = ref(false)
const validAmount = computed(() =>
  Number.isInteger(Number(amount.value)) && Number(amount.value) >= 1 && Number(amount.value) <= 1000
)
let controller: AbortController | undefined

function current(request: AbortController) {
  return !closed.value && !request.signal.aborted && actor === identity() && auth.user?.role === 'admin'
}

function fail(error: unknown, fallback: string) {
  const failure = error as { status?: number; response?: { status?: number } }
  const status = failure?.status ?? failure?.response?.status
  forbidden.value = status === 401 || status === 403
  errorKey.value = forbidden.value ? 'onsiteSupport.errors.forbidden' : fallback
}

function terminate() {
  closed.value = true
  controller?.abort()
  apiKey.value = ''
  emit('close')
}

function close() {
  if (!saving.value) {
    terminate()
  }
}

async function load() {
  if (loading.value || auth.user?.role !== 'admin') {
    return
  }

  const request = new AbortController()
  controller = request
  loading.value = true
  errorKey.value = ''
  try {
    const data = await getTrialConfig(request.signal)
    if (!current(request)) {
      return
    }

    enabled.value = data.enabled
    amount.value = data.amount
    baseUrl.value = data.ai_base_url
    model.value = data.ai_model
    keyConfigured.value = data.ai_key_configured
    loaded.value = true
  } catch (error) {
    if (current(request)) {
      fail(error, 'onsiteSupport.errors.config')
    }
  } finally {
    if (current(request)) {
      loading.value = false
    }
  }
}

async function save() {
  if (
    !loaded.value ||
    saving.value ||
    forbidden.value ||
    !validAmount.value ||
    auth.user?.role !== 'admin'
  ) {
    return
  }

  const body: TrialConfigInput = {
    enabled: enabled.value,
    amount: Number(amount.value),
    ai_base_url: baseUrl.value.trim(),
    ai_model: model.value.trim(),
  }
  if (clearKey.value) {
    body.clear_ai_key = true
  } else if (apiKey.value.trim()) {
    body.ai_api_key = apiKey.value.trim()
  }

  const request = new AbortController()
  controller = request
  saving.value = true
  errorKey.value = ''
  try {
    await saveTrialConfig(body, request.signal)
    if (!current(request)) {
      return
    }

    closed.value = true
    apiKey.value = ''
    emit('saved')
  } catch (error) {
    if (current(request)) {
      fail(error, 'onsiteSupport.errors.save')
    }
  } finally {
    if (current(request)) {
      saving.value = false
    }
  }
}

watch(identity, terminate)

onBeforeUnmount(() => {
  controller?.abort()
  apiKey.value = ''
})

void load()
</script>

<style scoped>
.trial-config { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; color: var(--p-color-text); font-size: 14px; line-height: 20px; }
.trial-loading { color: var(--p-color-text-secondary); font-size: 14px; }
.trial-error { margin-bottom: 12px; overflow-wrap: anywhere; }
.config-field { display: grid; grid-template-columns: minmax(0, 1fr); gap: 6px; font-weight: 500; }
.config-field :deep(input) { min-width: 0; font-weight: 400; }
.trial-option { display: flex; gap: 10px; align-items: center; min-height: 32px; cursor: pointer; }
.trial-option input { width: 16px; height: 16px; flex-shrink: 0; accent-color: var(--p-color-primary); }
@media (max-width: 1023px), (pointer: coarse) {
  .trial-option, .config-field :deep(.p-input) { min-height: 44px; }
}
</style>
