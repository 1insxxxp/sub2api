<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.walletTokenFill.title')"
    width="normal"
    :close-on-escape="!submitting"
    :show-close-button="!submitting"
    @close="emit('close')"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div v-if="previewing" class="text-sm text-slate-500 dark:text-slate-400" role="status">
        {{ t('admin.accounts.walletTokenFill.previewLoading') }}
      </div>

      <div v-else-if="preview" class="space-y-4">
        <div class="admin-form-section space-y-1 px-4 py-3">
          <div class="text-xs font-medium text-slate-500 dark:text-slate-400">
            {{ t('admin.accounts.walletTokenFill.baseUrl') }}
          </div>
          <div class="break-all font-mono text-sm text-slate-800 dark:text-slate-100" data-testid="wallet-token-base-url">
            {{ displayBaseUrl }}
          </div>
        </div>

        <div class="grid grid-cols-3 gap-2 text-center">
          <div class="admin-form-section px-2 py-3">
            <div class="text-lg font-semibold tabular-nums text-slate-900 dark:text-white">{{ preview.matched_count }}</div>
            <div class="text-xs text-slate-500 dark:text-slate-400">{{ t('admin.accounts.walletTokenFill.matched') }}</div>
          </div>
          <div class="admin-form-section px-2 py-3">
            <div class="text-lg font-semibold tabular-nums text-primary-600 dark:text-primary-300">{{ preview.blank_count }}</div>
            <div class="text-xs text-slate-500 dark:text-slate-400">{{ t('admin.accounts.walletTokenFill.blank') }}</div>
          </div>
          <div class="admin-form-section px-2 py-3">
            <div class="text-lg font-semibold tabular-nums text-slate-900 dark:text-white">{{ preview.existing_count }}</div>
            <div class="text-xs text-slate-500 dark:text-slate-400">{{ t('admin.accounts.walletTokenFill.existing') }}</div>
          </div>
        </div>

        <p v-if="preview.blank_count === 0" class="text-sm text-slate-500 dark:text-slate-400">
          {{ t('admin.accounts.walletTokenFill.noBlank') }}
        </p>
        <div v-else>
          <label for="wallet-access-token" class="input-label">
            {{ t('admin.accounts.walletTokenFill.token') }}
          </label>
          <input
            id="wallet-access-token"
            v-model="token"
            class="input"
            type="password"
            autocomplete="new-password"
            autocapitalize="off"
            spellcheck="false"
            :placeholder="t('admin.accounts.walletTokenFill.placeholder')"
            data-testid="wallet-token-input"
          />
        </div>
      </div>

      <div v-if="error" class="admin-warning-zone px-4 py-3 text-sm" role="alert">
        {{ error }}
      </div>
      <div v-if="result" class="admin-form-section px-4 py-3 text-sm text-slate-700 dark:text-slate-200" role="status">
        {{ t('admin.accounts.walletTokenFill.success', { updated: result.updated_count, skipped: result.skipped_count }) }}
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button class="btn btn-secondary" type="button" :disabled="submitting" @click="emit('close')">
          {{ t('common.close') }}
        </button>
        <button
          v-if="preview && preview.blank_count > 0"
          class="btn btn-primary"
          type="button"
          :disabled="previewing || submitting || !token.trim()"
          data-testid="wallet-token-submit"
          @click="submit"
        >
          {{ submitting ? t('admin.accounts.walletTokenFill.submitting') : t('admin.accounts.walletTokenFill.submit', { count: preview.blank_count }) }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { WalletTokenFillPreview, WalletTokenFillResult } from '@/api/admin/accounts'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { extractApiErrorMessage } from '@/utils/apiError'

interface Props {
  show: boolean
  accountId: number | null
}

interface Emits {
  (event: 'close'): void
  (event: 'completed'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()
const preview = ref<WalletTokenFillPreview | null>(null)
const result = ref<WalletTokenFillResult | null>(null)
const token = ref('')
const error = ref('')
const previewing = ref(false)
const submitting = ref(false)
let requestSequence = 0

const displayBaseUrl = computed(() => {
  if (!preview.value?.base_url) return ''
  try {
    const url = new URL(preview.value.base_url)
    return `${url.origin}${url.pathname}`.replace(/\/$/, '')
  } catch {
    return preview.value.base_url
  }
})

const loadPreview = async (accountId: number) => {
  const sequence = ++requestSequence
  previewing.value = true
  error.value = ''
  try {
    const response = await adminAPI.accounts.previewWalletTokenFill(accountId)
    if (sequence === requestSequence) preview.value = response
  } catch (cause) {
    if (sequence === requestSequence) {
      error.value = extractApiErrorMessage(cause, t('admin.accounts.walletTokenFill.previewFailed'))
    }
  } finally {
    if (sequence === requestSequence) previewing.value = false
  }
}

watch(
  () => [props.show, props.accountId] as const,
  ([isOpen, accountId]) => {
    requestSequence++
    preview.value = null
    result.value = null
    token.value = ''
    error.value = ''
    if (isOpen && accountId != null) void loadPreview(accountId)
  },
  { immediate: true }
)

const submit = async () => {
  if (!props.show || props.accountId == null || submitting.value || !token.value.trim()) return
  submitting.value = true
  error.value = ''
  try {
    result.value = await adminAPI.accounts.fillWalletAccessToken(props.accountId, token.value)
    token.value = ''
    emit('completed')
  } catch (cause) {
    error.value = extractApiErrorMessage(cause, t('admin.accounts.walletTokenFill.failed'))
  } finally {
    submitting.value = false
  }
}
</script>
