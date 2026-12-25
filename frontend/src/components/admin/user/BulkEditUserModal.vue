<template>
  <BaseDialog
    :show="show"
    :title="t('admin.users.bulkLimits.title')"
    width="normal"
    @close="emit('close')"
  >
    <form id="bulk-edit-user-limits-form" class="bulk-limits" @submit.prevent="handleSubmit">
      <p>
        {{ t('admin.users.bulkLimits.selectedCount', { count: selectedIds.length }) }}
      </p>

      <div class="bulk-limit-field">
        <div class="bulk-limit-heading">
          <label :for="enableConcurrency ? 'bulk-concurrency' : 'bulk-enable-concurrency'">
            {{ t('admin.users.columns.concurrency') }}
          </label>
          <PSwitch
            id="bulk-enable-concurrency"
            v-model="enableConcurrency"
            :label="t('admin.users.bulkLimits.enableConcurrency')" hide-label
            data-test="enable-concurrency"
          />
        </div>
        <PNumberInput
          v-if="enableConcurrency"
          id="bulk-concurrency"
          v-model="concurrencyValue"
          :min="0" :precision="0"
          @validity-change="concurrencyValid = $event.valid"
          data-test="concurrency-input"
        />
      </div>

      <div class="bulk-limit-field">
        <div class="bulk-limit-heading">
          <label :for="enableRPMLimit ? 'bulk-rpm-limit' : 'bulk-enable-rpm'">
            {{ t('admin.users.form.rpmLimit') }}
          </label>
          <PSwitch
            id="bulk-enable-rpm"
            v-model="enableRPMLimit"
            :label="t('admin.users.bulkLimits.enableRPMLimit')" hide-label
            data-test="enable-rpm-limit"
          />
        </div>
        <PNumberInput
          v-if="enableRPMLimit"
          id="bulk-rpm-limit"
          v-model="rpmLimitValue"
          :min="0" :precision="0"
          :help="parsedRPMLimit === 0 ? t('admin.users.bulkLimits.unlimited') : undefined"
          @validity-change="rpmValid = $event.valid"
          data-test="rpm-limit-input"
        />
      </div>

      <PInlineAlert v-if="hasInvalidValue" tone="danger" urgent>
        {{ t('admin.users.bulkLimits.nonNegativeInteger') }}
      </PInlineAlert>
      <PInlineAlert v-if="selectionTooLarge" tone="danger" urgent>
        {{ t('admin.users.bulkLimits.selectionLimit', { max: MAX_BATCH_USER_IDS }) }}
      </PInlineAlert>
    </form>

    <template #footer>
      <PButton @click="emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton type="submit" form="bulk-edit-user-limits-form" variant="primary" :loading="submitting" :disabled="!canSubmit" data-test="submit">
        {{ submitting ? t('admin.users.bulkLimits.applying') : t('admin.users.bulkLimits.apply') }}
      </PButton>
    </template>
    <ActionConfirmation />
  </BaseDialog>
</template>

<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { BatchUpdateUserLimitsRequest } from '@/api/admin/users'
import { useAppStore } from '@/stores/app'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PInlineAlert, PNumberInput, PSwitch } from '@/components/passion'

const props = defineProps<{
  show: boolean
  selectedIds: number[]
}>()

const emit = defineEmits<{
  close: []
  success: [affected: number]
}>()

const { t } = useI18n()
const { ask, ActionConfirmation } = useActionConfirmation(() => props.show ? props.selectedIds.join(',') : null)
const appStore = useAppStore()
const enableConcurrency = ref(false)
const enableRPMLimit = ref(false)
const concurrencyValue = ref<number | null>(null)
const rpmLimitValue = ref<number | null>(null)
const concurrencyValid = ref(true)
const rpmValid = ref(true)
const submitting = ref(false)
const MAX_BATCH_USER_IDS = 500

const parsedConcurrency = computed(() =>
  enableConcurrency.value && concurrencyValid.value ? concurrencyValue.value : undefined
)
const parsedRPMLimit = computed(() =>
  enableRPMLimit.value && rpmValid.value ? rpmLimitValue.value : undefined
)
const hasInvalidValue = computed(() =>
  (enableConcurrency.value && !concurrencyValid.value) || (enableRPMLimit.value && !rpmValid.value)
)
const hasUpdate = computed(() =>
  (parsedConcurrency.value !== undefined && parsedConcurrency.value !== null)
  || (parsedRPMLimit.value !== undefined && parsedRPMLimit.value !== null)
)
const selectionTooLarge = computed(() => props.selectedIds.length > MAX_BATCH_USER_IDS)
const canSubmit = computed(() =>
  props.selectedIds.length > 0
  && !selectionTooLarge.value
  && hasUpdate.value
  && !hasInvalidValue.value
  && !submitting.value
)

const reset = () => {
  enableConcurrency.value = false
  enableRPMLimit.value = false
  concurrencyValue.value = null
  rpmLimitValue.value = null
  concurrencyValid.value = true
  rpmValid.value = true
  submitting.value = false
}

watch(
  () => props.show,
  (show) => {
    if (show) reset()
  }
)

const handleSubmit = async () => {
  if (!canSubmit.value) return

  const request: BatchUpdateUserLimitsRequest = {
    user_ids: [...props.selectedIds],
    all: false
  }
  const fields: string[] = []
  if (parsedConcurrency.value !== undefined && parsedConcurrency.value !== null) {
    request.concurrency = parsedConcurrency.value
    fields.push(
      t('admin.users.bulkLimits.concurrencyValue', { value: parsedConcurrency.value })
    )
  }
  if (parsedRPMLimit.value !== undefined && parsedRPMLimit.value !== null) {
    request.rpm_limit = parsedRPMLimit.value
    fields.push(
      parsedRPMLimit.value === 0
        ? t('admin.users.bulkLimits.rpmUnlimitedValue')
        : t('admin.users.bulkLimits.rpmValue', { value: parsedRPMLimit.value })
    )
  }

  const confirmed = await ask({
    action: t('admin.users.bulkLimits.apply'),
    message: t('admin.users.bulkLimits.confirm', {
      count: props.selectedIds.length,
      fields: fields.join(', ')
    })
  })
  if (!confirmed) return

  submitting.value = true
  try {
    const result = await adminAPI.users.batchUpdateLimits(request)
    appStore.showSuccess(
      t('admin.users.bulkLimits.success', { count: result.affected })
    )
    emit('success', result.affected)
    emit('close')
  } catch (error: any) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.users.bulkLimits.failed'))
    )
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.bulk-limits, .bulk-limit-field { display: grid; gap: var(--p-space-12); }
.bulk-limits > p { color: var(--p-color-text-secondary); }
.bulk-limit-field { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.bulk-limit-heading { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); font: var(--p-type-label); }
</style>
