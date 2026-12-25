<template>
  <div class="balance-transfer-panel">
    <section v-if="canGenerate" class="transfer-tools">
      <form ref="transferFormRef" class="transfer-form" data-test="workbench-transfer-form" @submit.prevent="handleGenerate">
        <header>
          <h2 v-if="scope === 'workbench'">{{ t('adminWorkbench.balanceTransfer.title') }}</h2>
          <p>{{ t('adminWorkbench.balanceTransfer.subtitle') }}</p>
        </header>
        <div class="transfer-fields">
          <PFormField v-slot="{ controlId }" :label="t('adminWorkbench.balanceTransfer.amount')">
            <PInput :id="controlId" :model-value="form.amount" @update:model-value="form.amount = String($event)" data-test="workbench-transfer-amount" type="number" min="0.01" step="0.01"
              inputmode="decimal" :placeholder="t('adminWorkbench.balanceTransfer.amountPlaceholder')" />
          </PFormField>
          <PFormField v-slot="{ controlId }" :label="t('adminWorkbench.balanceTransfer.count')">
            <PInput :id="controlId" :model-value="form.count" @update:model-value="form.count = String($event)" data-test="workbench-transfer-count" type="number" min="1" max="100" step="1" inputmode="numeric" />
          </PFormField>
          <PFormField v-slot="{ controlId }" :label="t('adminWorkbench.balanceTransfer.expiresInDays')">
            <PInput :id="controlId" :model-value="form.expires_in_days" @update:model-value="form.expires_in_days = String($event)" data-test="workbench-transfer-expiry" type="number" min="1" max="3650" step="1" inputmode="numeric" />
          </PFormField>
        </div>
        <PFormField v-slot="{ controlId }" :label="t('adminWorkbench.balanceTransfer.notes')">
          <PTextarea :id="controlId" v-model="form.notes" data-test="workbench-transfer-notes" :rows="3" :placeholder="t('adminWorkbench.balanceTransfer.notesPlaceholder')" />
        </PFormField>
        <div class="transfer-option">
          <PCheckbox v-model="form.single_use_per_user" data-test="workbench-transfer-single-use" :label="t('adminWorkbench.balanceTransfer.singleUsePerUser')" :aria-describedby="singleHint" />
          <p :id="singleHint">{{ t('adminWorkbench.balanceTransfer.singleUsePerUserHint') }}</p>
        </div>
        <div class="transfer-option w-full min-w-0" data-test="workbench-transfer-threshold-exempt-option">
          <PCheckbox v-model="form.threshold_exempt" data-test="workbench-transfer-threshold-exempt" :label="t('adminWorkbench.balanceTransfer.giftCredit')" :aria-describedby="giftHint" />
          <p :id="giftHint" data-test="workbench-transfer-threshold-exempt-copy" class="min-w-0">{{ t('adminWorkbench.balanceTransfer.giftCreditHint') }}</p>
        </div>
        <PInlineAlert v-if="errorMessage" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>
        <div class="transfer-bar">
          <PStat :label="t('adminWorkbench.balanceTransfer.totalValue')" :value="'$' + totalValue.toFixed(2)" />
          <PButton type="submit" variant="primary" :loading="generating">
            {{ generating ? t('adminWorkbench.balanceTransfer.generating') : t('adminWorkbench.balanceTransfer.generate') }}
          </PButton>
        </div>
      </form>
      <section class="admin-workbench-generated-now overflow-hidden" data-test="workbench-generated-now-card" :style="generatedNowPanelStyle">
        <div class="transfer-bar">
          <h2>{{ t('adminWorkbench.balanceTransfer.generatedNow') }}</h2>
          <PIconButton icon="copy" :label="t('common.copy')" :disabled="!generatedResults.length" @click="copyGeneratedResults" />
        </div>
        <PEmptyState v-if="!generatedResults.length" compact icon="key" :title="t('adminWorkbench.balanceTransfer.noGeneratedNow')" />
        <ul v-else data-test="workbench-generated-results" tabindex="0" :aria-label="t('adminWorkbench.balanceTransfer.generatedNow')"
          class="admin-workbench-generated-results min-h-0 flex-1 overflow-y-auto">
          <li v-for="item in generatedResults" :key="item.id" data-test="workbench-generated-code">
            <code>{{ item.code }}</code>
            <PBadge v-if="item.threshold_exempt" :data-test="'generated-now-gift-badge-' + item.id" tone="brand">{{ t('adminWorkbench.balanceTransfer.giftBadge') }}</PBadge>
            <p v-if="item.notes">{{ t('adminWorkbench.balanceTransfer.notes') }}: {{ item.notes }}</p>
          </li>
        </ul>
      </section>
    </section>
    <PInlineAlert v-else data-test="balance-transfer-permission-notice">{{ t('adminWorkbench.balanceTransfer.generationNotEnabled') }}</PInlineAlert>
    <section data-test="workbench-generated-history" class="transfer-history" :aria-busy="loadingGenerated">
      <div class="transfer-bar">
        <header>
          <h2>{{ t('adminWorkbench.balanceTransfer.generatedList') }}</h2>
          <p>{{ t('adminWorkbench.balanceTransfer.generatedListHint') }}</p>
        </header>
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loadingGenerated" @click="fetchGeneratedCodes" />
      </div>
      <div class="transfer-bar transfer-batch">
        <PCheckbox v-if="deletableGeneratedCodes.length" data-test="select-all-generated-codes" :model-value="allDeletableGeneratedCodesSelected"
          :label="t('adminWorkbench.balanceTransfer.selectAll')" :disabled="batchDeletingGeneratedCodes"
          :indeterminate="selectedGeneratedCodeIds.length > 0 && !allDeletableGeneratedCodesSelected" @update:model-value="handleSelectAllGeneratedCodes" />
        <p v-if="selectedGeneratedCodeIds.length" role="status">{{ t('adminWorkbench.balanceTransfer.selectedCount', { count: selectedGeneratedCodeIds.length }) }}</p>
        <div class="p-actions">
          <PIconButton icon="copy" :label="t('adminWorkbench.balanceTransfer.copySelected')" data-test="copy-selected-generated-codes"
            :disabled="!selectedGeneratedCodeIds.length || batchDeletingGeneratedCodes" @click="copySelectedGeneratedCodes" />
          <PIconButton icon="trash" class="p-danger" :label="t('adminWorkbench.balanceTransfer.batchDelete')" data-test="delete-selected-generated-codes"
            :disabled="!selectedGeneratedCodeIds.length" :loading="batchDeletingGeneratedCodes" @click="handleDeleteSelectedGeneratedCodes" />
        </div>
      </div>
      <PSkeleton v-if="loadingGenerated" :lines="3" height="44px" />
      <PEmptyState v-else-if="!generatedCodes.length" compact :title="t('adminWorkbench.balanceTransfer.empty')" />
      <article v-for="item in loadingGenerated ? [] : generatedCodes" :key="item.id" class="transfer-row">
        <PCheckbox v-if="canDeleteGeneratedCode(item)" :model-value="selectedGeneratedCodeIds.includes(item.id)" :label="item.code" hide-label
          :data-test="'select-generated-code-' + item.id" :disabled="deletingIds.includes(item.id) || batchDeletingGeneratedCodes"
          @update:model-value="selectGeneratedCode(item.id, $event)" />
        <span v-else aria-hidden="true" />
        <div class="transfer-meta">
          <code>{{ item.code }}</code>
          <div class="transfer-tags">
            <strong>${{ item.value.toFixed(2) }}</strong>
            <PStatusBadge :label="getGeneratedStatusLabel(item.status)" :tone="generatedTone(item.status)" />
            <PBadge v-if="item.single_use_per_user" tone="warning">{{ t('adminWorkbench.balanceTransfer.singleUseBadge') }}</PBadge>
            <PBadge v-if="item.threshold_exempt" :data-test="'generated-gift-badge-' + item.id" tone="brand">{{ t('adminWorkbench.balanceTransfer.giftBadge') }}</PBadge>
          </div>
          <p>{{ formatDateTime(item.created_at) }}
            <span v-if="item.expires_at"> · {{ t('adminWorkbench.balanceTransfer.expiresAt') }} {{ formatDateTime(item.expires_at) }}</span>
            <span v-if="item.used_at"> · {{ t('adminWorkbench.balanceTransfer.usedAt') }} {{ formatDateTime(item.used_at) }}</span>
          </p>
          <p v-if="item.notes">{{ t('adminWorkbench.balanceTransfer.notes') }}: {{ item.notes }}</p>
        </div>
        <div class="workbench-history-actions">
          <PIconButton icon="copy" :label="t('common.copy')" :data-test="'generated-code-copy-' + item.id" @click="copyCode(item.code)" />
          <PIconButton v-if="canDeleteGeneratedCode(item)" icon="trash" class="p-danger" :label="t('common.delete')"
            :data-test="'generated-code-delete-' + item.id" :loading="deletingIds.includes(item.id)" :disabled="batchDeletingGeneratedCodes" @click="handleDeleteGeneratedCode(item)" />
        </div>
      </article>
      <Pagination v-if="generatedPagination.total > generatedPagination.page_size" passion :loading="loadingGenerated"
        :page="generatedPagination.page" :page-size="generatedPagination.page_size" :total="generatedPagination.total" :page-size-options="[10, 20, 50]"
        @update:page="handleGeneratedPageChange" @update:page-size="handleGeneratedPageSizeChange" />
    </section>
    <ActionConfirmation />
  </div>
</template>

<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import { computed, nextTick, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { redeemAPI, type GeneratedRedeemCode } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import Pagination from '@/components/common/Pagination.vue'
import { PBadge, PButton, PCheckbox, PEmptyState, PFormField, PIconButton, PInlineAlert, PInput, PSkeleton, PStat, PStatusBadge, PTextarea, type Tone } from '@/components/passion'
import { formatDateTime } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = withDefaults(defineProps<{ scope?: 'user' | 'workbench' }>(), {
  scope: 'workbench'
})

const { t } = useI18n()
const authStore = useAuthStore()
const { ask, ActionConfirmation } = useActionConfirmation(() => `${props.scope}:${authStore.user?.id}`)
const appStore = useAppStore()

const canGenerate = computed(() => props.scope === 'workbench'
  || authStore.user?.balance_redeem_code_enabled === true
  || authStore.user?.role === 'admin'
  || authStore.user?.role === 'sub_admin')
const availableBalance = computed(() => authStore.user?.balance ?? 0)
const transferApi = computed(() => props.scope === 'user' ? {
  generate: redeemAPI.generateUserBalanceTransferCodes,
  list: redeemAPI.getUserGenerated,
  remove: redeemAPI.deleteUserGenerated,
  removeBatch: redeemAPI.deleteUserGeneratedBatch
} : {
  generate: redeemAPI.generateBalanceTransferCodes,
  list: redeemAPI.getGenerated,
  remove: redeemAPI.deleteGenerated,
  removeBatch: redeemAPI.deleteGeneratedBatch
})

const singleHint = useId()
const giftHint = useId()
const form = reactive({
  amount: '',
  count: '1',
  expires_in_days: '30',
  notes: '',
  single_use_per_user: false,
  threshold_exempt: false
})

const generatedResults = ref<GeneratedRedeemCode[]>([])
const generatedCodes = ref<GeneratedRedeemCode[]>([])
const loadingGenerated = ref(false)
const generating = ref(false)
const batchDeletingGeneratedCodes = ref(false)
const deletingIds = ref<number[]>([])
const selectedGeneratedCodeIds = ref<number[]>([])
const errorMessage = ref('')

const generatedPagination = reactive({
  page: 1,
  page_size: 10,
  total: 0
})
const transferFormRef = ref<HTMLElement | null>(null)
const generatedNowHeight = ref<number | null>(null)
let transferFormResizeObserver: ResizeObserver | null = null

const generatedNowPanelStyle = computed(() => {
  if (generatedNowHeight.value == null) {
    return undefined
  }
  return { height: `${generatedNowHeight.value}px` }
})

const totalValue = computed(() => {
  const amount = Number(form.amount)
  const count = Number(form.count)
  if (!Number.isFinite(amount) || !Number.isFinite(count)) {
    return 0
  }
  return Math.max(0, amount) * Math.max(0, count)
})

const deletableGeneratedCodes = computed(() => generatedCodes.value.filter(canDeleteGeneratedCode))

const allDeletableGeneratedCodesSelected = computed(() => {
  if (deletableGeneratedCodes.value.length === 0) {
    return false
  }
  const selected = new Set(selectedGeneratedCodeIds.value)
  return deletableGeneratedCodes.value.every((item) => selected.has(item.id))
})

async function fetchGeneratedCodes() {
  loadingGenerated.value = true
  try {
    const response = await transferApi.value.list({
      page: generatedPagination.page,
      page_size: generatedPagination.page_size
    })
    generatedCodes.value = response.items
    const visibleDeletableIds = new Set(response.items.filter(canDeleteGeneratedCode).map((item) => item.id))
    selectedGeneratedCodeIds.value = selectedGeneratedCodeIds.value.filter((id) => visibleDeletableIds.has(id))
    generatedPagination.total = response.total
    generatedPagination.page = response.page
    generatedPagination.page_size = response.page_size
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('adminWorkbench.balanceTransfer.failedToLoad')))
  } finally {
    loadingGenerated.value = false
  }
}

function validateForm(): boolean {
  const amount = Number(form.amount)
  const count = Number(form.count)
  const expiresInDays = Number(form.expires_in_days)
  errorMessage.value = ''

  if (!Number.isFinite(amount) || amount <= 0) {
    errorMessage.value = t('adminWorkbench.balanceTransfer.invalidAmount')
    appStore.showError(errorMessage.value)
    return false
  }
  if (!Number.isInteger(count) || count < 1 || count > 100) {
    errorMessage.value = t('adminWorkbench.balanceTransfer.invalidCount')
    appStore.showError(errorMessage.value)
    return false
  }
  if (amount * count > availableBalance.value) {
    errorMessage.value = t('adminWorkbench.balanceTransfer.insufficientBalance')
    appStore.showError(errorMessage.value)
    return false
  }
  if (!Number.isInteger(expiresInDays) || expiresInDays < 1 || expiresInDays > 3650) {
    errorMessage.value = t('adminWorkbench.balanceTransfer.invalidExpiry')
    appStore.showError(errorMessage.value)
    return false
  }
  return true
}

async function handleGenerate() {
  if (!canGenerate.value || generating.value || !validateForm()) {
    return
  }

  const amount = Number(form.amount)
  const count = Number(form.count)
  const expiresInDays = Number(form.expires_in_days)

  generating.value = true
  try {
    const codes = await transferApi.value.generate({
      amount,
      count,
      expires_in_days: expiresInDays,
      notes: form.notes.trim(),
      single_use_per_user: form.single_use_per_user,
      threshold_exempt: form.threshold_exempt
    })
    generatedResults.value = codes
    form.amount = ''
    form.notes = ''
    form.threshold_exempt = false
    await authStore.refreshUser()
    generatedPagination.page = 1
    await fetchGeneratedCodes()
    appStore.showSuccess(t('adminWorkbench.balanceTransfer.generated'))
  } catch (error: any) {
    errorMessage.value = extractApiErrorMessage(error, t('adminWorkbench.balanceTransfer.failedToGenerate'))
    appStore.showError(errorMessage.value)
  } finally {
    generating.value = false
  }
}

function canDeleteGeneratedCode(item: GeneratedRedeemCode): boolean {
  const source = item.source?.trim()
  return item.type === 'balance' && (!source || source === 'user_balance_transfer')
}

function getGeneratedStatusLabel(status: GeneratedRedeemCode['status'] | string): string {
  const labels: Record<string, string> = {
    unused: t('adminWorkbench.balanceTransfer.status.unused'),
    used: t('adminWorkbench.balanceTransfer.status.used'),
    expired: t('adminWorkbench.balanceTransfer.status.expired'),
    disabled: t('adminWorkbench.balanceTransfer.status.disabled'),
    active: t('adminWorkbench.balanceTransfer.status.active')
  }
  return labels[status] || status
}

function generatedTone(status: string): Tone {
  if (status === 'unused' || status === 'active') return 'success'
  if (status === 'used') return 'info'
  if (status === 'expired') return 'warning'
  return 'neutral'
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    appStore.showSuccess(t('common.copied'))
  } catch {
    appStore.showError(t('common.copyFailed'))
  }
}

function copyCode(code: string) {
  void copyText(code)
}

function copyGeneratedResults() {
  if (generatedResults.value.length === 0) {
    return
  }
  void copyText(generatedResults.value.map((item) => item.code).join('\n'))
}

function copySelectedGeneratedCodes() {
  const selectedIds = new Set(selectedGeneratedCodeIds.value)
  const codes = generatedCodes.value.filter((item) => selectedIds.has(item.id)).map((item) => item.code)
  if (codes.length === 0) {
    return
  }
  void copyText(codes.join('\n'))
}

async function handleDeleteGeneratedCode(item: GeneratedRedeemCode) {
  if (!canDeleteGeneratedCode(item) || deletingIds.value.includes(item.id)) {
    return
  }
  if (!await ask({
    action: t('common.delete'), subject: `#${item.id}`,
    message: t('adminWorkbench.balanceTransfer.deleteConfirm')
  })) return
  deletingIds.value = [...deletingIds.value, item.id]
  try {
    await transferApi.value.remove(item.id)
    await authStore.refreshUser()
    await fetchGeneratedCodes()
    selectedGeneratedCodeIds.value = selectedGeneratedCodeIds.value.filter((id) => id !== item.id)
    appStore.showSuccess(t('adminWorkbench.balanceTransfer.deleted'))
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('adminWorkbench.balanceTransfer.failedToDelete')))
  } finally {
    deletingIds.value = deletingIds.value.filter((id) => id !== item.id)
  }
}

function selectGeneratedCode(id: number, selected: boolean) {
  const ids = new Set(selectedGeneratedCodeIds.value)
  if (selected) ids.add(id)
  else ids.delete(id)
  selectedGeneratedCodeIds.value = [...ids]
}

function handleSelectAllGeneratedCodes(checked: boolean) {
  selectedGeneratedCodeIds.value = checked ? deletableGeneratedCodes.value.map((item) => item.id) : []
}

async function handleDeleteSelectedGeneratedCodes() {
  const deletableIds = new Set(deletableGeneratedCodes.value.map((item) => item.id))
  const ids = selectedGeneratedCodeIds.value.filter((id) => deletableIds.has(id))
  if (ids.length === 0 || batchDeletingGeneratedCodes.value) {
    return
  }
  if (!await ask({
    action: t('adminWorkbench.balanceTransfer.batchDelete'),
    subject: t('adminWorkbench.balanceTransfer.selectedCount', { count: ids.length }),
    message: t('adminWorkbench.balanceTransfer.batchDeleteConfirm')
  })) return

  batchDeletingGeneratedCodes.value = true
  try {
    await transferApi.value.removeBatch(ids)
    selectedGeneratedCodeIds.value = []
    await authStore.refreshUser()
    generatedPagination.page = 1
    await fetchGeneratedCodes()
    appStore.showSuccess(t('adminWorkbench.balanceTransfer.batchDeleted'))
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('adminWorkbench.balanceTransfer.failedToBatchDelete')))
  } finally {
    batchDeletingGeneratedCodes.value = false
  }
}

function handleGeneratedPageChange(page: number) {
  generatedPagination.page = page
  void fetchGeneratedCodes()
}

function handleGeneratedPageSizeChange(pageSize: number) {
  generatedPagination.page_size = pageSize
  generatedPagination.page = 1
  void fetchGeneratedCodes()
}

function updateGeneratedNowHeight() {
  if (window.innerWidth < 1024) {
    generatedNowHeight.value = null
    return
  }
  const height = transferFormRef.value?.getBoundingClientRect().height ?? 0
  generatedNowHeight.value = height > 0 ? Math.ceil(height) : null
}

function disconnectTransferFormResizeObserver() {
  transferFormResizeObserver?.disconnect()
  transferFormResizeObserver = null
}

function syncTransferFormLayout() {
  disconnectTransferFormResizeObserver()

  if (!canGenerate.value) {
    generatedNowHeight.value = null
    return
  }

  updateGeneratedNowHeight()
  if (typeof ResizeObserver !== 'undefined' && transferFormRef.value) {
    transferFormResizeObserver = new ResizeObserver(updateGeneratedNowHeight)
    transferFormResizeObserver.observe(transferFormRef.value)
  }
}

watch(canGenerate, () => {
  void nextTick(syncTransferFormLayout)
})

onMounted(() => {
  void fetchGeneratedCodes()
  syncTransferFormLayout()
  window.addEventListener('resize', updateGeneratedNowHeight)
})

onActivated(() => {
  void nextTick(syncTransferFormLayout)
  window.addEventListener('resize', updateGeneratedNowHeight)
})

onDeactivated(() => {
  disconnectTransferFormResizeObserver()
  window.removeEventListener('resize', updateGeneratedNowHeight)
})

onBeforeUnmount(() => {
  disconnectTransferFormResizeObserver()
  window.removeEventListener('resize', updateGeneratedNowHeight)
})
</script>

<style scoped>
.balance-transfer-panel { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); font: var(--p-type-body); color: var(--p-color-text); overflow-wrap: anywhere; }
.transfer-tools, .transfer-form, .transfer-fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
.transfer-tools { align-items: start; gap: var(--p-space-24); }
.transfer-fields { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-12); align-items: end; }
h2 { font: var(--p-type-section); }
header p, .transfer-option p, .transfer-meta p, li p, .transfer-batch p { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.transfer-option p { padding-inline-start: var(--p-space-24); }
.transfer-bar, .transfer-tags, .workbench-history-actions { display: flex; align-items: center; gap: var(--p-space-8); }
.transfer-bar { justify-content: space-between; }
.transfer-bar header { min-width: 0; }
.transfer-form .transfer-bar, .transfer-batch, .transfer-tags { flex-wrap: wrap; }
.transfer-batch { justify-content: start; margin-block: var(--p-space-8); }
.transfer-batch .p-actions { margin-inline-start: auto; }
.admin-workbench-generated-now { display: flex; flex-direction: column; gap: var(--p-space-12); }
.admin-workbench-generated-results { max-height: 18rem; overscroll-behavior: contain; }
.transfer-row, .admin-workbench-generated-results li { border-top: 1px solid var(--p-color-border-subtle); padding-block: var(--p-space-12); }
.transfer-row { display: grid; grid-template-columns: var(--p-size-touch-target) minmax(0, 1fr) auto; align-items: start; gap: var(--p-space-8); }
.transfer-meta { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-4); }
code { font: var(--p-type-code); user-select: all; white-space: normal; }
strong { font-variant-numeric: tabular-nums; }
@media (min-width: 1024px) {
  .transfer-tools { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .admin-workbench-generated-now { border-inline-start: 1px solid var(--p-color-border-subtle); padding-inline-start: var(--p-space-24); }
  .admin-workbench-generated-results { max-height: none; }
}
@media (max-width: 767px) {
  .transfer-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .transfer-fields > :first-child { grid-column: 1 / -1; }
  .transfer-row { grid-template-columns: var(--p-size-touch-target) minmax(0, 1fr); }
  .workbench-history-actions { grid-column: 2; justify-content: flex-end; }
  .workbench-history-actions :deep(button) { width: var(--p-size-touch-target); height: var(--p-size-touch-target); }
}
</style>
