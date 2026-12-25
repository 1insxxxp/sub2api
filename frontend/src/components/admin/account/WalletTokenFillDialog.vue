<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.walletTokenFill.title')"
    width="normal"
    :close-on-escape="!submitting"
    :show-close-button="!submitting"
    @close="emit('close')"
  >
    <form class="wallet-token-fill p-fields" @submit.prevent="submit">
      <div v-if="previewing" class="wallet-token-loading" role="status">
        <PSpinner :label="t('admin.accounts.walletTokenFill.previewLoading')" :announce="false" />
        {{ t('admin.accounts.walletTokenFill.previewLoading') }}
      </div>

      <template v-else-if="preview">
        <dl class="wallet-token-origin">
          <dt>{{ t('admin.accounts.walletTokenFill.baseUrl') }}</dt>
          <dd data-testid="wallet-token-base-url" dir="auto">{{ displayBaseUrl }}</dd>
        </dl>

        <div class="wallet-token-counts">
          <PStat :label="t('admin.accounts.walletTokenFill.matched')" :value="preview.matched_count" />
          <PStat :label="t('admin.accounts.walletTokenFill.blank')" :value="preview.blank_count" />
          <PStat :label="t('admin.accounts.walletTokenFill.existing')" :value="preview.existing_count" />
        </div>

        <PInlineAlert v-if="preview.blank_count === 0" tone="neutral">
          {{ t('admin.accounts.walletTokenFill.noBlank') }}
        </PInlineAlert>
        <PFormField v-else v-slot="field" :label="t('admin.accounts.walletTokenFill.token')" required>
          <PInput
            :id="field.controlId"
            v-model="token"
            type="password"
            autocomplete="new-password"
            autocapitalize="off"
            :spellcheck="false"
            :disabled="submitting"
            required
            :placeholder="t('admin.accounts.walletTokenFill.placeholder')"
            data-testid="wallet-token-input"
          />
        </PFormField>
      </template>

      <PInlineAlert v-if="error" tone="danger" urgent>
        {{ error }}
        <template v-if="!preview && accountId != null" #actions>
          <PButton variant="secondary" @click="loadPreview(accountId)">{{ t('common.retry') }}</PButton>
        </template>
      </PInlineAlert>
      <PInlineAlert v-if="result" tone="success">
        {{ t('admin.accounts.walletTokenFill.success', { updated: result.updated_count, skipped: result.skipped_count }) }}
      </PInlineAlert>
    </form>

    <template #footer>
      <div class="wallet-token-actions">
        <PButton variant="secondary" :disabled="submitting" @click="emit('close')">
          {{ t('common.close') }}
        </PButton>
        <PButton
          v-if="preview && preview.blank_count > 0"
          variant="primary"
          :disabled="previewing || submitting || !token.trim()"
          :loading="submitting"
          data-testid="wallet-token-submit"
          @click="submit"
        >
          {{ submitting ? t('admin.accounts.walletTokenFill.submitting') : t('admin.accounts.walletTokenFill.submit', { count: preview.blank_count }) }}
        </PButton>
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
import { PButton, PFormField, PInlineAlert, PInput, PSpinner, PStat } from '@/components/passion'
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

<style scoped>
.wallet-token-fill { min-inline-size: 0; color: var(--p-color-text); }
.wallet-token-loading { display: flex; align-items: center; gap: var(--p-space-8); min-block-size: 96px; font: var(--p-type-label); color: var(--p-color-text-secondary); }
.wallet-token-origin { display: grid; min-inline-size: 0; gap: var(--p-space-8); margin: 0; }
.wallet-token-origin dt { font: var(--p-type-label); color: var(--p-color-text-secondary); }
.wallet-token-origin dd { margin: 0; overflow-wrap: anywhere; font: var(--p-type-code); }
.wallet-token-counts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-16); padding-block: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); }
.wallet-token-counts :deep(.p-stat dd) { font: var(--p-type-section); }
.wallet-token-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--p-space-8); inline-size: 100%; }
@media (max-width: 479px) {
  .wallet-token-counts { column-gap: var(--p-space-8); }
  .wallet-token-counts :deep(.p-stat dt) { font: var(--p-type-caption); }
  .wallet-token-actions > .p-button { flex: 1; }
}
</style>
