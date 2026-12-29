<template>
  <AppLayout>
    <div class="manager-page">
      <PPageHeader :title="t('manager.title')" :description="t('manager.description')">
        <template #actions>
          <PStat :label="t('manager.currentBalance')" :value="`$${currentBalance.toFixed(2)}`" />
        </template>
      </PPageHeader>

      <div class="manager-grid">
        <section class="manager-surface manager-form-surface">
          <header class="manager-surface-header">
            <div class="manager-surface-heading">
              <span class="manager-surface-icon"><PIcon name="gift" size="large" /></span>
              <div>
                <h2>{{ t('manager.balanceToCodes') }}</h2>
                <p>{{ t('manager.balanceToCodesDesc') }}</p>
              </div>
            </div>
          </header>

          <form class="manager-form" @submit.prevent="handleGenerate">
            <PFormField :label="t('manager.singleValue')" id="manager-single-value">
              <template #default="{ controlId }">
                <PInput :id="controlId" v-model="form.value" type="number" min="0.01" step="0.01" />
              </template>
            </PFormField>
            <PFormField :label="t('manager.count')" id="manager-count">
              <template #default="{ controlId }">
                <PInput :id="controlId" v-model="form.count" type="number" min="1" max="100" step="1" />
              </template>
            </PFormField>

            <div class="manager-breakdown">
              <div>
                <span>{{ t('manager.totalValue') }}</span>
                <strong>${{ totalValue.toFixed(2) }}</strong>
              </div>
              <div>
                <span>{{ t('manager.remainingBalance') }}</span>
                <strong :class="{ 'manager-negative': remainingBalance < 0 }">${{ remainingBalance.toFixed(2) }}</strong>
              </div>
            </div>

            <PButton type="submit" variant="primary" :loading="submitting" :disabled="!canSubmit">
              <template #leading><PIcon name="refresh" size="small" /></template>
              {{ submitting ? t('manager.generating') : t('manager.generate') }}
            </PButton>
          </form>
        </section>

        <section class="manager-surface manager-results-surface">
          <header class="manager-surface-header manager-results-header">
            <div>
              <h2>{{ t('manager.generatedCodes') }}</h2>
            </div>
            <PButton v-if="generatedCodes.length" size="compact" @click="copyAllCodes">
              <template #leading><PIcon name="copy" size="small" /></template>
              {{ t('manager.copyAll') }}
            </PButton>
          </header>

          <div class="manager-results-body">
            <div v-if="generatedCodes.length" class="manager-code-list">
              <div v-for="code in generatedCodes" :key="code.code" class="manager-code-row">
                <div>
                  <code>{{ code.code }}</code>
                  <span>${{ code.value.toFixed(2) }}</span>
                </div>
                <PIconButton icon="copy" :label="t('keys.copyToClipboard')" @click="copyCode(code.code)" />
              </div>
            </div>
            <PEmptyState v-else icon="inbox" :title="t('manager.noCodes')" compact />
          </div>
        </section>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { redeemAPI } from '@/api'
import { useAppStore, useAuthStore } from '@/stores'
import { useClipboard } from '@/composables/useClipboard'
import type { RedeemCode } from '@/types'
import { PButton, PEmptyState, PFormField, PIcon, PIconButton, PInput, PPageHeader, PStat } from '@/components/passion'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const form = reactive({
  value: '10',
  count: '1'
})
const submitting = ref(false)
const generatedCodes = ref<RedeemCode[]>([])

const currentBalance = computed(() => authStore.user?.balance ?? 0)
const totalValue = computed(() => {
  const value = Number(form.value) || 0
  const count = Number(form.count) || 0
  return Number((value * count).toFixed(2))
})
const remainingBalance = computed(() => Number((currentBalance.value - totalValue.value).toFixed(2)))
const canSubmit = computed(() => {
  const value = Number(form.value)
  const count = Number(form.count)
  return value > 0 && count >= 1 && count <= 100 && totalValue.value <= currentBalance.value
})
const generatedCodesText = computed(() => generatedCodes.value.map((code) => code.code).join('\n'))

async function handleGenerate() {
  const value = Number(form.value)
  const count = Number(form.count)
  if (value <= 0 || !Number.isFinite(value)) {
    appStore.showError(t('manager.amountRequired'))
    return
  }
  if (count < 1 || count > 100 || !Number.isInteger(count)) {
    appStore.showError(t('manager.countRequired'))
    return
  }
  if (totalValue.value > currentBalance.value) {
    appStore.showError(t('manager.insufficientBalance'))
    return
  }

  submitting.value = true
  try {
    const result = await redeemAPI.convertBalanceToRedeemCodes(value, count)
    generatedCodes.value = result.codes
    await authStore.refreshUser()
    appStore.showSuccess(t('manager.generateSuccess'))
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('manager.generateFailed'))
  } finally {
    submitting.value = false
  }
}

function copyCode(code: string) {
  copyToClipboard(code, t('manager.copied'))
}

function copyAllCodes() {
  copyToClipboard(generatedCodesText.value, t('manager.copied'))
}
</script>

<style scoped>
.manager-page { display: grid; gap: var(--p-space-24); max-width: 1120px; margin-inline: auto; min-width: 0; }
.manager-page :deep(.p-page-header) { align-items: end; }
.manager-page :deep(.p-stat) { min-width: 132px; text-align: end; }
.manager-grid { display: grid; grid-template-columns: minmax(280px, 420px) minmax(0, 1fr); gap: var(--p-space-16); align-items: start; }
.manager-surface { min-width: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); box-shadow: var(--p-color-shadow-surface); }
.manager-form-surface { overflow: hidden; }
.manager-surface-header { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); padding: var(--p-space-16) var(--p-space-20); border-block-end: 1px solid var(--p-color-border-subtle); }
.manager-surface-heading { display: flex; align-items: flex-start; gap: var(--p-space-12); min-width: 0; }
.manager-surface-heading h2, .manager-results-header h2 { font: var(--p-type-section); }
.manager-surface-heading p { margin-top: var(--p-space-4); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.manager-surface-icon { display: inline-grid; place-items: center; flex: none; width: 36px; height: 36px; border-radius: var(--p-radius-control); background: var(--p-color-brand-soft); color: var(--p-color-brand); }
.manager-form { display: grid; gap: var(--p-space-16); padding: var(--p-space-20); }
.manager-form > .p-button { width: 100%; }
.manager-breakdown { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-8); }
.manager-breakdown > div { display: grid; gap: var(--p-space-4); min-width: 0; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.manager-breakdown span { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.manager-breakdown strong { font: var(--p-type-body-large); font-variant-numeric: tabular-nums; }
.manager-negative { color: var(--p-color-danger); }
.manager-results-surface { min-height: 360px; overflow: hidden; }
.manager-results-header { min-height: 68px; }
.manager-results-body { padding: var(--p-space-16) var(--p-space-20); }
.manager-code-list { display: grid; gap: var(--p-space-8); }
.manager-code-row { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); min-width: 0; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.manager-code-row > div { display: grid; gap: var(--p-space-4); min-width: 0; }
.manager-code-row code { overflow: hidden; color: var(--p-color-text); font: var(--p-type-code); text-overflow: ellipsis; white-space: nowrap; }
.manager-code-row span { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.manager-code-row .p-icon-button { min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
@media (max-width: 767px) {
  .manager-page { gap: var(--p-space-16); }
  .manager-page :deep(.p-page-header) { align-items: start; }
  .manager-page :deep(.p-page-header .p-actions) { width: 100%; justify-content: start; }
  .manager-page :deep(.p-stat) { text-align: start; }
  .manager-grid { grid-template-columns: minmax(0, 1fr); }
  .manager-surface-header { padding-inline: var(--p-space-16); }
  .manager-form, .manager-results-body { padding: var(--p-space-16); }
}
@media (prefers-reduced-motion: reduce) {
  .manager-page :deep(*) { scroll-behavior: auto; }
}
</style>
