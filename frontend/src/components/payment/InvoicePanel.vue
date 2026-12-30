<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { INVOICE_FEE_PERCENT, invoices, invoiceQuote, money, type BillableOrder, type Invoice, type ReviewResult } from '@/api/invoices'
import { PButton, PCheckbox, PDialog, PEmptyState, PErrorState, PFormField, PIconButton, PInlineAlert, PInput, PRecordCard, PSegmentedControl, PSkeleton, PStatusBadge, PTextarea } from '@/components/passion'

const props = defineProps<{ mode: 'apply' | 'records' | 'review' }>()
const emit = defineEmits<{ submitted: [] }>()
const { t, locale } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const orders = ref<BillableOrder[]>([])
const records = ref<Invoice[]>([])
const filter = ref('pending')
const chosen = ref<number[]>([])
const selected = computed(() => orders.value.filter(o => chosen.value.includes(o.id)))
const quote = computed(() => invoiceQuote(selected.value))
const balance = computed(() => auth.user?.balance ?? 0)
const title = ref('')
const taxId = ref('')
const recipientEmail = ref('')
const open = ref(false)
const reviewing = ref<Invoice>()
const note = ref('')
const busy = ref(false)
const loading = ref(false)
const failed = ref(false)
const error = ref('')
const validEmail = computed(() => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(recipientEmail.value.trim()))
const invoiceFeePercent = `${INVOICE_FEE_PERCENT}%`
const valid = computed(() => !!title.value.trim() && /^[a-z0-9]{6,32}$/i.test(taxId.value.trim()) && validEmail.value &&
  quote.value.currency === 'CNY' && quote.value.debit > 0 && balance.value >= quote.value.debit)
const date = (value: string) => new Date(value).toLocaleDateString(locale.value)
const statusTone = (status: Invoice['status']) => status === 'issued' ? 'success' : status === 'rejected' ? 'danger' : 'warning'
let request = 0
async function load() {
  const id = ++request
  loading.value = true
  failed.value = false
  chosen.value = []
  try {
    if (props.mode === 'apply') {
      const { data } = await invoices.orders()
      if (id === request) orders.value = data
    } else {
      const { data } = await (props.mode === 'review' ? invoices.queue(filter.value) : invoices.list())
      if (id === request) records.value = data
    }
  } catch { if (id === request) failed.value = true }
  finally { if (id === request) loading.value = false }
}
watch([() => props.mode, filter], load, { immediate: true })

function select(order: BillableOrder, checked: boolean) {
  if (!checked) chosen.value = chosen.value.filter(id => id !== order.id)
  else if (order.currency === 'CNY' && chosen.value.length < 100 && (!chosen.value.length || quote.value.currency === order.currency)) chosen.value.push(order.id)
}

async function submit() {
  if (!valid.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await invoices.create(chosen.value, title.value.trim(), taxId.value.trim().toUpperCase(), recipientEmail.value.trim())
    open.value = false
    app.showSuccess(t('billing.submitted'))
    emit('submitted')
    void auth.refreshUser().catch(() => {})
  } catch (e) {
    const reason = (e as { reason?: string }).reason
    if (reason === 'INVOICE_ORDER_CONFLICT') {
      open.value = false
      app.showError(t('billing.changed'))
      await load()
    } else if (reason === 'INVOICE_BALANCE_INSUFFICIENT') error.value = t('billing.insufficient')
    else if (reason === 'INVOICE_CURRENCY_UNSUPPORTED') error.value = t('billing.currencyUnsupported')
    else error.value = t('common.operationFailed')
  } finally { busy.value = false }
}

async function review(result: ReviewResult) {
  if (!reviewing.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await invoices.review(reviewing.value.id, result, note.value.trim())
    reviewing.value = undefined
    app.showSuccess(t('billing.updated'))
    await load()
  } catch { error.value = t('common.operationFailed') }
  finally { busy.value = false }
}
</script>

<template>
  <div class="invoice-panel">
    <div class="invoice-bar">
      <PSegmentedControl v-if="mode === 'review'" v-model="filter" :label="t('nav.invoiceReview')"
        :options="['pending', 'issued', 'rejected'].map(value => ({ value, label: t(`billing.${value}`) }))" />
      <template v-else-if="mode === 'apply'">
        <span class="invoice-selection">{{ t('billing.selected', { count: chosen.length }) }} <strong v-if="chosen.length">{{ money(quote.baseAmount, quote.currency) }} {{ quote.currency }}</strong></span>
        <PButton variant="primary" :disabled="!chosen.length || loading" @click="error = ''; open = true">{{ t('billing.apply') }}</PButton>
      </template>
      <span v-else class="invoice-count" role="status">{{ loading || failed ? '' : t('pagination.totalCount', { total: records.length }) }}</span>
      <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" />
    </div>
    <PSkeleton v-if="loading" :lines="4" height="44px" />
    <PErrorState v-else-if="failed" :title="t('common.error')" :message="t('common.loadFailed')" retryable :retry-label="t('common.retry')" @retry="load" />
    <template v-else-if="mode === 'apply'">
      <PEmptyState v-if="!orders.length" :title="t('billing.empty')" illustration="empty" />
      <template v-else>
        <p class="muted">{{ t('billing.limit') }}</p>
        <table>
          <thead><tr><th>{{ t('billing.number') }}</th><th>{{ t('billing.time') }}</th><th>{{ t('billing.paid') }}</th></tr></thead>
          <tbody><tr v-for="order in orders" :key="order.id" :class="{ chosen: chosen.includes(order.id) }">
            <td><PCheckbox :model-value="chosen.includes(order.id)" :label="`#${order.id}`"
              :disabled="!chosen.includes(order.id) && (order.currency !== 'CNY' || chosen.length >= 100 || (chosen.length > 0 && quote.currency !== order.currency))"
              @update:model-value="select(order, $event)" /></td>
            <td>{{ date(order.created_at) }}</td><td>{{ money(order.paid_amount, order.currency) }} {{ order.currency }}</td>
          </tr></tbody>
        </table>
      </template>
    </template>
    <template v-else>
      <PEmptyState v-if="!records.length" :title="t('billing.noRecords')" illustration="empty" />
      <div v-else class="invoice-records">
        <PRecordCard v-for="item in records" :key="item.id" class="invoice-record">
          <template #identity>
            <div class="invoice-record-identity">
              <strong>{{ item.title }}</strong>
              <span v-if="mode === 'review'">{{ t('billing.user') }} {{ item.user_id }} · {{ item.recipient_email || '—' }}</span>
              <span v-else>{{ item.recipient_email || '—' }}</span>
              <span>{{ item.taxpayer_id }}</span>
            </div>
          </template>
          <template #status><PStatusBadge :tone="statusTone(item.status)" :label="t(`billing.${item.status}`)" /></template>
          <template #summary>
            <dl class="invoice-record-summary">
              <div><dt>{{ t('billing.invoiceTotal') }}</dt><dd>{{ money(item.invoice_amount, item.currency) }} {{ item.currency }}</dd></div>
              <div><dt>{{ t('billing.fee') }}</dt><dd>{{ money(item.fee_amount, item.currency) }} {{ item.currency }}</dd></div>
              <div><dt>{{ t('billing.debit') }}</dt><dd>{{ money(item.balance_deduction) }}</dd></div>
            </dl>
          </template>
          <template #details>
            <div class="invoice-record-details">
              <span>{{ t('billing.number') }} #{{ item.order_ids.join(', #') }}</span>
              <span>{{ date(item.created_at) }}</span>
              <p v-if="item.admin_note">{{ item.admin_note }}</p>
            </div>
          </template>
          <template #actions>
            <PButton v-if="mode === 'review' && item.status === 'pending'" @click="reviewing = item; note = ''; error = ''">{{ t('billing.review') }}</PButton>
          </template>
        </PRecordCard>
      </div>
    </template>

    <PDialog v-model:open="open" :title="t('billing.apply')" width="wide" :close-label="t('common.close')" :dismissible="!busy">
      <form id="invoice-request" class="invoice-form" @submit.prevent="submit">
        <div class="summary"><strong>{{ t('billing.selected', { count: selected.length }) }}</strong><strong>{{ money(quote.baseAmount, quote.currency) }} {{ quote.currency }}</strong></div>
        <div class="chips"><code v-for="o in selected" :key="o.id">#{{ o.id }} · {{ money(o.paid_amount, o.currency) }}</code></div>
        <dl class="invoice-meta"><div><dt>{{ t('billing.type') }}</dt><dd>{{ t('billing.ordinary') }}</dd></div><div><dt>{{ t('billing.item') }}</dt><dd>{{ t('billing.service') }}</dd></div><div><dt>{{ t('billing.rate') }}</dt><dd>{{ invoiceFeePercent }}</dd></div></dl>
        <div class="fields">
          <PFormField id="invoice-title" v-slot="{ controlId }" :label="t('billing.title')" required>
            <PInput :id="controlId" v-model="title" required maxlength="200" autocomplete="organization" :disabled="busy" />
          </PFormField>
          <PFormField id="invoice-tax-id" v-slot="{ controlId }" :label="t('billing.taxId')" required>
            <PInput :id="controlId" v-model="taxId" required maxlength="32" :placeholder="t('billing.taxHint')" :disabled="busy" />
          </PFormField>
          <PFormField id="invoice-recipient-email" v-slot="{ controlId }" :label="t('billing.recipientEmail')" :help="t('billing.recipientEmailHint')" required>
            <PInput :id="controlId" v-model="recipientEmail" type="email" required maxlength="254" autocomplete="email" :disabled="busy" />
          </PFormField>
        </div>
        <dl class="preview">
          <div><dt>{{ t('billing.paidAmount') }}</dt><dd>{{ money(quote.baseAmount, quote.currency) }}</dd></div>
          <div><dt>{{ t('billing.fee') }} ({{ invoiceFeePercent }})</dt><dd>{{ money(quote.fee, quote.currency) }}</dd></div>
          <div><dt>{{ t('billing.invoiceTotal') }}</dt><dd><strong>{{ money(quote.amount, quote.currency) }}</strong></dd></div>
          <div><dt>{{ t('billing.feeDebit') }}</dt><dd><strong>-{{ money(quote.debit) }}</strong></dd></div>
          <div><dt>{{ t('billing.available') }}</dt><dd>{{ money(balance) }} → {{ money(balance - quote.debit) }}</dd></div>
        </dl>
        <p class="muted">{{ t('billing.rateHint') }}</p>
        <PInlineAlert class="invoice-processing-alert" tone="neutral">{{ t('billing.processingWindow') }}</PInlineAlert>
        <PInlineAlert v-if="quote.currency !== 'CNY'" tone="warning">{{ t('billing.currencyUnsupported') }}</PInlineAlert>
        <p v-if="error || balance < quote.debit" role="alert">{{ error || t('billing.insufficient') }}</p>
      </form>
      <template #footer>
        <PButton :disabled="busy" @click="open = false">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="invoice-request" variant="primary" :loading="busy" :disabled="!valid">{{ t('billing.submit') }}</PButton>
      </template>
    </PDialog>
    <PDialog :open="!!reviewing" :title="t('billing.review')" :close-label="t('common.close')" :dismissible="!busy" @close="reviewing = undefined">
      <div v-if="reviewing" class="invoice-form">
        <strong>{{ reviewing.title }} · {{ reviewing.taxpayer_id }}</strong>
        <p>{{ t('billing.recipientEmail') }} · {{ reviewing.recipient_email || '—' }}</p>
        <p>{{ t('billing.user') }} {{ reviewing.user_id }} · {{ t('billing.number') }} #{{ reviewing.order_ids.join(', #') }}</p>
        <p>{{ t('billing.ordinary') }} · {{ t('billing.service') }}</p>
        <p>{{ t('billing.invoiceTotal') }} · {{ money(reviewing.invoice_amount, reviewing.currency) }} {{ reviewing.currency }}</p>
        <p>{{ t('billing.fee') }} · {{ money(reviewing.fee_amount, reviewing.currency) }} {{ reviewing.currency }} · {{ t('billing.feeDebit') }} {{ money(reviewing.balance_deduction) }}</p>
        <PInlineAlert class="invoice-processing-alert" tone="neutral">{{ t('billing.processingWindow') }}</PInlineAlert>
        <PFormField id="review-note" v-slot="{ controlId }" :label="t('billing.note')" :help="t('billing.noteHint')"><PTextarea :id="controlId" v-model="note" maxlength="1000" :disabled="busy" /></PFormField>
        <p v-if="error" role="alert">{{ error }}</p>
      </div>
      <template #footer>
        <PButton variant="danger" :disabled="busy" @click="review('rejected')">{{ t('billing.reject') }}</PButton>
        <PButton variant="primary" :disabled="busy" @click="review('issued')">{{ t('billing.issue') }}</PButton>
      </template>
    </PDialog>
  </div>
</template>

<style scoped>
.invoice-panel, .invoice-form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; font-size: 14px; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.invoice-processing-alert {
  border: 1px solid var(--p-color-border-subtle);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
  box-shadow: none;
}
.invoice-processing-alert :deep(.p-icon) { color: var(--p-color-brand); }
.invoice-bar, .summary, .preview div, .chips { display: flex; align-items: center; flex-wrap: wrap; justify-content: space-between; gap: 8px; }
.invoice-bar > :first-child { margin-inline-end: auto; max-width: 100%; min-width: 0; }
.invoice-bar > .p-segment { overflow-x: auto; }
.invoice-count, .invoice-selection { font: var(--p-type-label); color: var(--p-color-text-secondary); }
.invoice-selection { flex: 1; }
.invoice-selection strong { color: var(--p-color-text); }
.chips { justify-content: flex-start; max-height: 112px; overflow-y: auto; }
code { font-size: 12px; border: 1px solid var(--p-color-border-subtle); padding: 4px 8px; border-radius: 6px; }
table { width: 100%; text-align: left; }
td, th { border-bottom: 1px solid var(--p-color-border-subtle); padding: 12px 8px; }
th, dt, .muted { font-size: 13px; color: var(--p-color-text-secondary); font-weight: 400; }
th:last-child, td:last-child { text-align: right; }
tr.chosen, tbody tr:hover { background: var(--p-color-surface-muted); }
.preview { display: grid; gap: 10px; }
.invoice-meta, .fields { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.invoice-meta > div { min-width: 0; }
.invoice-meta dd { margin: 6px 0 0; overflow-wrap: anywhere; }
.fields { grid-template-columns: repeat(2,minmax(0,1fr)); }
.preview { border-block: 1px solid var(--p-color-border-subtle); padding-block: 16px; }
.invoice-records { display: grid; gap: 12px; }
.invoice-record-identity { display: grid; min-width: 0; gap: 3px; }
.invoice-record-identity > span { color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.invoice-record-summary { grid-column: 1 / -1; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px 16px; }
.invoice-record-summary > div { display: grid; min-width: 0; gap: 4px; }
.invoice-record-summary dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.invoice-record-summary dd { color: var(--p-color-text); font: var(--p-type-label); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.invoice-record-details { display: flex; min-width: 0; flex-wrap: wrap; align-items: center; gap: 8px 16px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.invoice-record-details p { flex-basis: 100%; color: var(--p-color-text); white-space: pre-wrap; }
[role=alert] { color: var(--p-color-danger); }
@media (max-width: 767px) {
  .invoice-panel, .invoice-records { gap: var(--p-space-8); }
  .invoice-selection strong { display: block; }
  .invoice-bar { gap: var(--p-space-4); }
  .invoice-record :deep(header) { align-items: flex-start; }
  .invoice-record :deep(.p-record-footer) { border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-8); }
  .invoice-record-details { justify-content: space-between; flex: 1 1 auto; }
  .invoice-record-summary { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-4); }
  .invoice-record-summary > div { grid-template-columns: minmax(0, 1fr) fit-content(55%); align-items: baseline; gap: var(--p-space-8); }
  .invoice-record-summary dd { text-align: end; }
}
@media (max-width: 580px) {
  .fields { grid-template-columns: minmax(0,1fr); }
  .invoice-meta { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  td, th { padding: 10px 3px; font-size: 12px; }
  td :deep(.p-check) { min-height: 44px; }
}
</style>
