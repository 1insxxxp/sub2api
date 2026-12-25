<template>
  <AppLayout>
    <div class="admin-lottery-page passion-ui" v-bind="appearance">
      <PPageHeader :title="t('lottery.admin.title')" :description="t('lottery.admin.description')">
        <template #actions>
          <a href="#lottery-draw-records" data-test="lottery-draw-records-shortcut" class="p-button" data-variant="secondary"><PIcon name="clock" size="small" />{{ t('lottery.admin.drawRecords') }}</a>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading || recordsLoading || attemptBalancesLoading" @click="refreshAll" />
        </template>
      </PPageHeader>
      <PErrorState v-if="loadError" :title="t('lottery.admin.loadFailed')" :message="loadError" retryable :retry-label="t('common.retry')" @retry="loadConfig" />
      <div v-else-if="loading" class="lottery-loading"><PSpinner :label="t('common.loading')" /></div>
      <template v-else>
        <PSettingsSection :title="t('lottery.admin.activity')" :description="t('lottery.admin.activityHint')" :saving="savingActivity">
          <div class="lottery-form-grid">
            <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.name')" required><PInput :id="field.controlId" v-model="activityForm.name" :placeholder="t('lottery.admin.namePlaceholder')" /></PFormField>
            <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.descriptionLabel')"><PTextarea :id="field.controlId" v-model="activityForm.description" :placeholder="t('lottery.admin.descriptionPlaceholder')" :rows="3" /></PFormField>
            <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.status')"><PSelect :id="field.controlId" :model-value="activityForm.status" :options="activityStatusOptions" :label="t('lottery.admin.status')" @update:model-value="$event && (activityForm.status = $event)" /></PFormField>
            <PFormField v-slot="field" :label="t('lottery.admin.startsAt')"><PInput :id="field.controlId" v-model="activityForm.starts_at" type="datetime-local" /></PFormField>
            <PFormField v-slot="field" :label="t('lottery.admin.endsAt')"><PInput :id="field.controlId" v-model="activityForm.ends_at" type="datetime-local" /></PFormField>
          </div>
          <template #actions><PButton data-test="save-lottery-activity" variant="primary" :loading="savingActivity" @click="saveActivityForm"><template #leading><PIcon name="check" size="small" /></template>{{ t('lottery.admin.saveActivity') }}</PButton></template>
        </PSettingsSection>
        <PSettingsSection :title="t('lottery.admin.grantAttempts')" :description="t('lottery.admin.grantAttemptsHint')" data-test="lottery-attempt-grant">
          <PSegmentedControl v-model="grantTarget" class="lottery-grant-target" :label="t('lottery.admin.grantAttempts')" :options="grantTargetOptions" :disabled="grantSaving" />
          <div v-if="grantTarget === 'selected'" class="lottery-grant-users">
            <ul v-if="selectedGrantUsers.length" class="lottery-selected-users"><li v-for="user in selectedGrantUsers" :key="user.id"><span>{{ user.email || user.username || '#' + user.id }}</span><PIconButton icon="x" :label="t('lottery.admin.removeGrantUser')" :disabled="grantSaving" @click="removeGrantUser(user.id)" /></li></ul>
            <div class="lottery-search-row"><PInput v-model="grantUserSearch" data-test="lottery-grant-user-search" :aria-label="t('lottery.admin.grantUserSearchPlaceholder')" :placeholder="t('lottery.admin.grantUserSearchPlaceholder')" :disabled="grantSaving" @keyup.enter="searchGrantUsers" /><PButton data-test="lottery-grant-search" :loading="grantSearching" :disabled="grantSaving" @click="searchGrantUsers"><template #leading><PIcon name="search" size="small" /></template>{{ t('common.search') }}</PButton></div>
            <ul v-if="grantUserResults.length" class="lottery-search-results"><li v-for="user in grantUserResults" :key="user.id"><PButton :data-test="'lottery-grant-user-result-' + user.id" variant="ghost" :disabled="grantSaving" @click="selectGrantUser(user)"><span>{{ user.email || user.username || '#' + user.id }}</span><small>#{{ user.id }}</small></PButton></li></ul>
          </div>
          <div v-if="grantTarget === 'active'" class="lottery-active-preview">
            <PFormField v-slot="field" :label="t('lottery.admin.grantActiveWindow')"><PSelect :id="field.controlId" :model-value="activeDays" data-test="lottery-grant-active-days" :label="t('lottery.admin.grantActiveWindow')" :options="activeDayOptions" :disabled="grantSaving" @update:model-value="$event && (activeDays = $event)" /></PFormField>
            <p v-if="grantPreviewLoading" data-test="lottery-grant-preview" class="p-help" role="status">{{ t('lottery.admin.grantPreviewLoading') }}</p>
            <PInlineAlert v-else-if="grantPreviewError" tone="danger" data-test="lottery-grant-preview">{{ grantPreviewError }}<template #actions><PButton size="compact" @click="loadGrantPreview">{{ t('common.retry') }}</PButton></template></PInlineAlert>
            <p v-else-if="grantPreviewCount !== null" data-test="lottery-grant-preview" class="p-help" role="status">{{ t('lottery.admin.grantPreviewCount', { count: grantPreviewCount }) }}</p>
          </div>
          <div class="lottery-form-grid">
            <PFormField v-slot="field" :label="t('lottery.admin.grantAmount')" required><div class="p-input"><input :id="field.controlId" v-model.number="grantAmount" data-test="lottery-grant-amount" type="number" min="1" step="1" :disabled="grantSaving" /></div></PFormField>
            <PFormField v-slot="field" :label="t('lottery.admin.grantDescription')"><PInput :id="field.controlId" v-model="grantDescription" data-test="lottery-grant-description" :placeholder="t('lottery.admin.grantDescriptionPlaceholder')" :disabled="grantSaving" /></PFormField>
          </div>
          <PInlineAlert v-if="grantResult" data-test="lottery-grant-result" tone="success">{{ t('lottery.admin.grantSuccess') }} · {{ grantResult.affected }} {{ t('lottery.admin.grantUsersAffected') }} · {{ grantResult.total_granted }} {{ t('lottery.admin.grantAttemptsIssued') }}</PInlineAlert>
          <template #actions><PButton data-test="lottery-grant-submit" variant="primary" :loading="grantSaving" :disabled="grantTarget === 'active' && (grantPreviewLoading || !!grantPreviewError || grantPreviewCount === null || grantPreviewCount === 0)" @click="submitGrantAttempts"><template #leading><PIcon name="gift" size="small" /></template>{{ t('lottery.admin.grantSubmit') }}</PButton></template>
        </PSettingsSection>
        <section class="lottery-section" data-test="lottery-attempt-balances">
          <div class="lottery-section-heading"><div><h2>{{ t('lottery.admin.attemptBalances') }}</h2><p>{{ t('lottery.admin.attemptBalancesHint') }}</p></div><span class="p-help">{{ t('lottery.admin.attemptBalanceCount', { count: attemptBalancePagination.total }) }}</span></div>
          <div class="lottery-search-row"><PInput v-model="attemptBalanceSearch" data-test="lottery-attempt-balance-search" :aria-label="t('lottery.admin.attemptBalanceSearchPlaceholder')" :placeholder="t('lottery.admin.attemptBalanceSearchPlaceholder')" @keyup.enter="searchAttemptBalances" /><PButton data-test="lottery-attempt-balance-search-submit" :loading="attemptBalancesLoading" @click="searchAttemptBalances"><template #leading><PIcon name="search" size="small" /></template>{{ t('common.search') }}</PButton></div>
          <PErrorState v-if="attemptBalancesError" :title="t('lottery.admin.attemptBalancesLoadFailed')" :message="attemptBalancesError" retryable :retry-label="t('common.retry')" @retry="loadAttemptBalances()" />
          <div v-else-if="attemptBalancesLoading" class="lottery-loading"><PSpinner :label="t('lottery.admin.attemptBalancesLoading')" /></div>
          <template v-else-if="attemptBalances.length">
            <PTable class="lottery-desktop-table" :caption="t('lottery.admin.attemptBalances')"><thead><tr><th scope="col">{{ t('lottery.admin.attemptBalanceUser') }}</th><th scope="col">{{ t('lottery.admin.attemptBalanceStatus') }}</th><th scope="col">{{ t('lottery.admin.totalAttemptsRemaining') }}</th></tr></thead><tbody><tr v-for="balance in attemptBalances" :key="balance.user_id" :data-test="'lottery-attempt-balance-row-' + balance.user_id"><td><strong>{{ balance.user_email || balance.user_name || '#' + balance.user_id }}</strong><small v-if="balance.user_name && balance.user_email">{{ balance.user_name }}</small><small>ID {{ balance.user_id }}</small></td><td><PBadge :tone="balance.user_status === 'active' ? 'success' : 'neutral'">{{ formatUserStatus(balance.user_status) }}</PBadge></td><td class="lottery-numeric">{{ balance.total_remaining }}</td></tr></tbody></PTable>
            <div class="lottery-mobile-records"><PRecordCard v-for="balance in attemptBalances" :key="balance.user_id"><template #identity><strong>{{ balance.user_email || balance.user_name || '#' + balance.user_id }}</strong><small>ID {{ balance.user_id }}</small></template><template #status><PBadge :tone="balance.user_status === 'active' ? 'success' : 'neutral'">{{ formatUserStatus(balance.user_status) }}</PBadge></template><template #summary><span>{{ t('lottery.admin.totalAttemptsRemaining') }}</span><strong>{{ balance.total_remaining }}</strong></template></PRecordCard></div>
          </template>
          <PEmptyState v-else :title="t('lottery.admin.attemptBalancesEmpty')" icon="users" compact />
          <Pagination v-if="attemptBalancePagination.total > 0" passion :page="attemptBalancePagination.page" :total="attemptBalancePagination.total" :page-size="attemptBalancePagination.page_size" :loading="attemptBalancesLoading" @update:page="handleAttemptBalancePageChange" @update:pageSize="handleAttemptBalancePageSizeChange" />
        </section>
        <section class="lottery-section">
          <div class="lottery-section-heading"><div><h2>{{ t('lottery.admin.prizes') }}</h2><p>{{ t('lottery.admin.prizesHint') }}</p></div><PButton :disabled="!activityId" @click="startNewPrize"><template #leading><PIcon name="plus" size="small" /></template>{{ t('lottery.admin.addPrize') }}</PButton></div>
          <div v-if="prizes.length" class="lottery-admin-prizes">
            <article v-for="prize in prizes" :key="prize.id" class="lottery-admin-prize">
              <div class="lottery-prize-heading"><PIcon :name="prize.type === 'balance' ? 'creditCard' : 'gift'" /><div><h3>{{ prize.name }}</h3><p v-if="prize.description">{{ prize.description }}</p></div><PBadge :tone="prize.enabled ? 'success' : 'neutral'">{{ prize.enabled ? t('lottery.admin.enabled') : t('lottery.admin.disabledStatus') }}</PBadge></div>
              <dl class="lottery-prize-metrics"><div><dt>{{ t('lottery.admin.prizeType') }}</dt><dd>{{ formatPrizeType(prize.type) }}</dd></div><div><dt>{{ prize.type === 'balance' ? t('lottery.admin.balanceAmount') : t('lottery.admin.inventory') }}</dt><dd>{{ prize.type === 'balance' ? formatAmount(prize.balance_amount) : t('lottery.admin.available', { count: prize.available_item_count }) }}</dd></div><div><dt>{{ t('lottery.admin.weight') }}</dt><dd>{{ prize.weight }}</dd></div><div><dt>{{ t('lottery.admin.sortOrder') }}</dt><dd>{{ prize.sort_order }}</dd></div></dl>
              <div class="lottery-prize-actions"><PButton v-if="prize.type === 'product'" :aria-expanded="inventoryOpen === prize.id" @click="toggleInventory(prize.id)"><template #leading><PIcon name="gift" size="small" /></template>{{ t('lottery.admin.inventory') }}</PButton><PIconButton icon="edit" :label="t('lottery.admin.editPrize')" @click="editPrize(prize)" /><PIconButton icon="trash" :label="t('lottery.admin.deletePrize')" @click="removePrize(prize)" /></div>
              <div v-if="inventoryOpen === prize.id" class="lottery-inventory">
                <div v-if="inventoryLoading" class="lottery-loading"><PSpinner :label="t('common.loading')" /></div>
                <PErrorState v-else-if="inventoryError" :title="t('lottery.admin.loadFailed')" :message="inventoryError" retryable :retry-label="t('common.retry')" @retry="loadInventory(prize.id)" />
                <template v-else>
                  <div class="lottery-section-heading"><h4>{{ t('lottery.admin.inventory') }}</h4><span class="p-help">{{ t('lottery.admin.available', { count: inventoryItems.filter(item => item.status === 'available').length }) }}</span></div>
                  <ul v-if="inventoryItems.length" class="lottery-inventory-list"><li v-for="item in inventoryItems" :key="item.id"><label v-if="item.status === 'available'" class="p-check"><input v-model="selectedItemIds" type="checkbox" :value="item.id" :aria-label="t('lottery.admin.deleteAvailable') + ' #' + item.id" /><code>{{ item.content }}</code></label><code v-else class="lottery-claimed">{{ item.content }}</code><PBadge>{{ item.status }}</PBadge></li></ul>
                  <PEmptyState v-else :title="t('lottery.admin.noInventory')" icon="gift" compact />
                  <PButton v-if="selectedItemIds.length" variant="danger" @click="deleteSelectedItems(prize.id)">{{ t('lottery.admin.deleteAvailable') }} ({{ selectedItemIds.length }})</PButton>
                  <PFormField v-slot="field" :label="t('lottery.admin.appendInventory')" :help="t('lottery.admin.inventoryHint')"><PTextarea :id="field.controlId" v-model="inventoryText" :aria-describedby="field.describedBy" :rows="4" :placeholder="t('lottery.admin.inventoryPlaceholder')" /></PFormField>
                  <PButton variant="primary" :disabled="!inventoryText.trim()" :loading="inventorySaving" @click="appendInventory(prize.id)"><template #leading><PIcon name="upload" size="small" /></template>{{ t('lottery.admin.appendInventory') }}</PButton>
                </template>
              </div>
            </article>
          </div>
          <PEmptyState v-else :title="t('lottery.noPrizes')" icon="gift" compact />
        </section>
      </template>
      <section id="lottery-draw-records" class="lottery-section" data-test="lottery-draw-records">
        <div class="lottery-section-heading"><div><h2>{{ t('lottery.admin.drawRecords') }}</h2><p>{{ t('lottery.admin.drawRecordsHint') }}</p></div><div class="lottery-row-actions"><span class="p-help">{{ t('lottery.admin.drawRecordCount', { count: recordsPagination.total }) }}</span><PIconButton icon="refresh" :label="t('common.refresh')" :loading="recordsLoading" @click="loadDraws(1)" /></div></div>
        <PSegmentedControl class="lottery-record-mode" :model-value="recordMode" :options="recordModeOptions" :label="t('lottery.admin.drawResultFilter')" @update:model-value="setRecordMode" />
        <div class="lottery-record-filters"><PInput v-model="recordFilters.user_id" data-test="lottery-draw-user-filter" inputmode="numeric" :aria-label="t('lottery.admin.drawUserFilterPlaceholder')" :placeholder="t('lottery.admin.drawUserFilterPlaceholder')" @keyup.enter="applyRecordFilters" /><PSelect v-model="recordFilters.prize_type" data-test="lottery-draw-prize-filter" :options="recordPrizeOptions" :label="t('lottery.admin.prizeType')" /><PSelect v-model="recordFilters.attempt_source" data-test="lottery-draw-source-filter" :options="recordSourceOptions" :label="t('lottery.admin.drawSource')" /><div class="lottery-row-actions"><PButton data-test="lottery-draw-apply-filters" variant="primary" @click="applyRecordFilters"><template #leading><PIcon name="search" size="small" /></template>{{ t('common.search') }}</PButton><PButton v-if="hasRecordFilters" data-test="lottery-draw-reset-filters" @click="resetRecordFilters">{{ t('common.reset') }}</PButton></div></div>
        <PErrorState v-if="recordsError" :title="t('lottery.admin.recordsLoadFailed')" :message="recordsError" retryable :retry-label="t('common.retry')" @retry="loadDraws()" />
        <div v-else-if="recordsLoading" class="lottery-loading"><PSpinner :label="t('lottery.admin.recordsLoading')" /></div>
        <template v-else-if="records.length">
          <PTable class="lottery-desktop-table" :caption="t('lottery.admin.drawRecords')"><thead><tr><th scope="col">{{ t('lottery.admin.drawUser') }}</th><th scope="col">{{ t('lottery.admin.drawPrize') }}</th><th scope="col">{{ t('lottery.admin.drawReward') }}</th><th scope="col">{{ t('lottery.admin.drawSource') }}</th><th scope="col">{{ t('lottery.admin.drawTime') }}</th></tr></thead><tbody><tr v-for="record in records" :key="record.id" :data-test="'lottery-draw-record-' + record.id"><td><strong>{{ formatDrawUser(record) }}</strong><small>ID {{ record.user_id }}</small></td><td><strong :data-test="'lottery-draw-prize-' + record.id">{{ record.prize_name }}</strong><small>{{ formatPrizeType(record.prize_type) }}</small></td><td><code v-if="record.prize_type === 'product'">{{ record.product_content || '—' }}</code><span v-else>{{ formatDrawReward(record) }}</span></td><td>{{ formatAttemptSource(record.attempt_source) }}</td><td>{{ formatDateTime(record.created_at) }}</td></tr></tbody></PTable>
          <div class="lottery-mobile-records"><PRecordCard v-for="record in records" :key="record.id" :data-test="'lottery-draw-mobile-record-' + record.id"><template #identity><strong>{{ formatDrawUser(record) }}</strong><small>ID {{ record.user_id }}</small></template><template #status><PBadge>{{ formatPrizeType(record.prize_type) }}</PBadge></template><template #summary><strong>{{ record.prize_name }}</strong><code>{{ formatDrawReward(record) }}</code></template><template #details><div class="lottery-record-meta"><span>{{ formatAttemptSource(record.attempt_source) }}</span><time :datetime="record.created_at">{{ formatDateTime(record.created_at) }}</time></div></template></PRecordCard></div>
        </template>
        <PEmptyState v-else :data-test="hasRecordFilters ? 'lottery-draw-filtered-empty' : 'lottery-draw-empty'" :title="hasRecordFilters ? t('lottery.admin.recordsFilteredEmpty') : t('lottery.admin.recordsEmpty')" icon="clock" compact />
        <Pagination v-if="recordsPagination.total > 0" passion :page="recordsPagination.page" :total="recordsPagination.total" :page-size="recordsPagination.page_size" :loading="recordsLoading" @update:page="handleRecordsPageChange" @update:pageSize="handleRecordsPageSizeChange" />
      </section>
      <PDialog :open="!!editing" :title="editing?.id ? t('lottery.admin.editPrize') : t('lottery.admin.newPrize')" :close-label="t('lottery.close')" :dismissible="!savingPrize" @update:open="!$event && (editing = null)">
        <div v-if="editing" class="lottery-form-grid">
          <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.prizeName')" required><PInput :id="field.controlId" v-model="editing.name" data-test="lottery-prize-name" maxlength="120" /></PFormField>
          <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.prizeType')"><PSelect :id="field.controlId" :model-value="editing.type" data-test="lottery-prize-type" :label="t('lottery.admin.prizeType')" :options="prizeTypeOptions" @update:model-value="$event && editing && (editing.type = $event)" /></PFormField>
          <PFormField v-slot="field" class="lottery-wide" :label="t('lottery.admin.prizeDescription')"><PInput :id="field.controlId" v-model="editing.description" /></PFormField>
          <PFormField v-if="editing.type === 'balance'" v-slot="field" :label="t('lottery.admin.balanceAmount')" required><div class="p-input"><input :id="field.controlId" v-model.number="editing.balance_amount" data-test="lottery-prize-balance-amount" type="number" min="0.01" step="0.01" /></div></PFormField>
          <PFormField v-slot="field" :label="t('lottery.admin.weight')"><div class="p-input"><input :id="field.controlId" v-model.number="editing.weight" data-test="lottery-prize-weight" type="number" min="1" step="1" /></div></PFormField>
          <PFormField v-slot="field" :label="t('lottery.admin.sortOrder')"><div class="p-input"><input :id="field.controlId" v-model.number="editing.sort_order" data-test="lottery-prize-sort-order" type="number" step="1" /></div></PFormField>
          <PCheckbox v-model="editing.enabled" :label="t('lottery.admin.enabled')" />
        </div>
        <template #footer><PButton :disabled="savingPrize" @click="editing = null">{{ t('lottery.close') }}</PButton><PButton data-test="lottery-save-prize" variant="primary" :loading="savingPrize" @click="savePrize"><template #leading><PIcon name="check" size="small" /></template>{{ t('lottery.admin.savePrize') }}</PButton></template>
      </PDialog>
    </div>
    <ActionConfirmation />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PBadge, PButton, PCheckbox, PDialog, PEmptyState, PErrorState, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PPageHeader, PRecordCard, PSegmentedControl, PSelect, PSettingsSection, PSpinner, PTable, PTextarea } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import Pagination from '@/components/common/Pagination.vue'
import { adminAPI } from '@/api/admin'
import { lotteryAdminAPI, type LotteryAdminAttemptBalance, type LotteryAdminDraw, type LotteryPrizeItem } from '@/api/admin/lottery'
import type { LotteryActivity, LotteryPrize } from '@/api/lottery'
import type { AdminUser } from '@/types'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const loading = ref(true)
const loadError = ref('')
const savingActivity = ref(false)
const savingPrize = ref(false)
const inventorySaving = ref(false)
const activityId = ref(0)
const { ask, ActionConfirmation } = useActionConfirmation(activityId)
const prizes = ref<LotteryPrize[]>([])
const editing = ref<PrizeDraft | null>(null)
const inventoryOpen = ref(0)
const inventoryLoading = ref(false)
const inventoryError = ref('')
let inventoryRequestID = 0
const inventoryText = ref('')
const inventoryItems = ref<LotteryPrizeItem[]>([])
const selectedItemIds = ref<number[]>([])
const recordsLoading = ref(true)
const recordsError = ref('')
const records = ref<LotteryAdminDraw[]>([])
const recordsPagination = reactive({ page: 1, page_size: 10, total: 0 })
const recordMode = ref<'all' | 'winners'>('all')
const recordFilters = reactive({ user_id: '', prize_type: '', attempt_source: '' })
const hasRecordFilters = computed(() => recordMode.value === 'winners' || !!recordFilters.user_id.trim() || !!recordFilters.prize_type || !!recordFilters.attempt_source)
const attemptBalancesLoading = ref(true)
const attemptBalancesError = ref('')
const attemptBalances = ref<LotteryAdminAttemptBalance[]>([])
const attemptBalanceSearch = ref('')
const attemptBalancePagination = reactive({ page: 1, page_size: 10, total: 0 })
const grantTarget = ref<'selected' | 'all' | 'active'>('selected')
const activeDays = ref<7 | 30>(7)
const grantPreviewLoading = ref(false)
const grantPreviewError = ref('')
const grantPreviewCount = ref<number | null>(null)
let grantPreviewRequestID = 0
const grantUserSearch = ref('')
const grantUserResults = ref<AdminUser[]>([])
const selectedGrantUsers = ref<AdminUser[]>([])
const grantAmount = ref(1)
const grantDescription = ref('')
const grantSearching = ref(false)
const grantSaving = ref(false)
const grantResult = ref<{ affected: number; total_granted: number } | null>(null)
const newGrantRequestKey = () => {
  const cryptoAPI = globalThis.crypto as (Crypto & { randomUUID?: () => string }) | undefined
  return cryptoAPI?.randomUUID?.() || `lottery-${Date.now()}-${Math.random().toString(36).slice(2)}`
}
const grantRequestKey = ref(newGrantRequestKey())

interface ActivityForm { id?: number; name: string; description: string; status: string; starts_at: string; ends_at: string }
interface PrizeDraft { id?: number; name: string; description: string; type: 'balance' | 'product'; weight: number; balance_amount?: number | null; enabled: boolean; sort_order: number }

const activityForm = reactive<ActivityForm>({ name: '', description: '', status: 'draft', starts_at: '', ends_at: '' })
const formatAmount = (value?: number | null) => `$${Number(value || 0).toFixed(2)}`
const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '—'
const formatPrizeType = (type: LotteryAdminDraw['prize_type']) => type === 'balance' ? t('lottery.admin.balanceType') : type === 'product' ? t('lottery.admin.productType') : t('lottery.admin.noPrizeType')
const formatAttemptSource = (source?: LotteryAdminDraw['attempt_source']) => source === 'wallet' ? t('lottery.admin.walletSource') : source === 'activity' ? t('lottery.admin.activitySource') : '—'
const formatDrawUser = (record: LotteryAdminDraw) => record.user_deleted ? t('lottery.admin.deletedUser') : (record.user_email || record.user_name || '#' + record.user_id)
const formatDrawReward = (record: LotteryAdminDraw) => record.prize_type === 'balance' ? formatAmount(record.balance_amount) : record.prize_type === 'product' ? (record.product_content || '—') : '—'
const formatUserStatus = (status: string) => status === 'active' ? t('lottery.admin.active') : status === 'disabled' ? t('lottery.admin.disabledStatus') : status
const toDateTimeLocal = (value?: string | null) => value ? new Date(value).toISOString().slice(0, 16) : ''
const toISOStringOrNull = (value: string) => value ? new Date(value).toISOString() : null

const activityStatusOptions = computed(() => ['draft', 'active', 'disabled', 'ended'].map(value => ({ value, label: t('lottery.admin.' + (value === 'disabled' ? 'disabledStatus' : value)) })))
const grantTargetOptions = computed(() => [
  { value: 'selected', label: t('lottery.admin.grantSelectedUsers') },
  { value: 'all', label: t('lottery.admin.grantAllUsers') },
  { value: 'active', label: t('lottery.admin.grantActiveUsers') },
] as const)
const activeDayOptions = computed(() => [{ value: 7, label: t('lottery.admin.grantActive7Days') }, { value: 30, label: t('lottery.admin.grantActive30Days') }] as const)
const prizeTypeOptions = computed(() => [{ value: 'balance', label: t('lottery.admin.balanceType') }, { value: 'product', label: t('lottery.admin.productType') }] as const)
const recordModeOptions = computed(() => [{ value: 'all', label: t('lottery.admin.allDraws') }, { value: 'winners', label: t('lottery.admin.winnersOnly') }] as const)
const recordPrizeOptions = computed(() => [{ value: '', label: t('lottery.admin.allPrizeTypes') }, ...prizeTypeOptions.value, { value: 'none', label: t('lottery.admin.noPrizeType') }])
const recordSourceOptions = computed(() => [{ value: '', label: t('lottery.admin.allAttemptSources') }, { value: 'wallet', label: t('lottery.admin.walletSource') }, { value: 'activity', label: t('lottery.admin.activitySource') }])

function applyActivity(activity?: LotteryActivity | null) {
  activityId.value = activity?.id || 0
  activityForm.id = activity?.id
  activityForm.name = activity?.name || ''
  activityForm.description = activity?.description || ''
  activityForm.status = activity?.status || 'draft'
  activityForm.starts_at = toDateTimeLocal(activity?.starts_at)
  activityForm.ends_at = toDateTimeLocal(activity?.ends_at)
}

async function loadConfig() {
  loading.value = true
  loadError.value = ''
  try {
    const config = await lotteryAdminAPI.getConfig()
    applyActivity(config.activity)
    prizes.value = config.prizes || []
  } catch (error: any) {
    loadError.value = error?.message || t('lottery.admin.loadFailed')
  } finally { loading.value = false }
}

async function loadDraws(page = recordsPagination.page) {
  recordsLoading.value = true
  recordsError.value = ''
  try {
    const userID = Number(recordFilters.user_id)
    const response = await lotteryAdminAPI.listDraws({
      page,
      page_size: recordsPagination.page_size,
      ...(recordFilters.user_id.trim() && userID > 0 ? { user_id: userID } : {}),
      ...(recordFilters.prize_type ? { prize_type: recordFilters.prize_type as 'balance' | 'product' | 'none' } : {}),
      ...(recordFilters.attempt_source ? { attempt_source: recordFilters.attempt_source as 'activity' | 'wallet' } : {}),
      ...(recordMode.value === 'winners' ? { winners_only: true } : {}),
    })
    records.value = response.items || []
    recordsPagination.page = response.page || page
    recordsPagination.page_size = response.page_size || recordsPagination.page_size
    recordsPagination.total = response.total || 0
  } catch (error: any) {
    recordsError.value = error?.message || t('lottery.admin.recordsLoadFailed')
  } finally { recordsLoading.value = false }
}

function setRecordMode(mode: 'all' | 'winners') {
  if (recordMode.value === mode) return
  recordMode.value = mode
  recordsPagination.page = 1
  loadDraws(1)
}

function applyRecordFilters() {
  const rawUserID = recordFilters.user_id.trim()
  if (rawUserID && (!/^\d+$/.test(rawUserID) || Number(rawUserID) <= 0)) {
    appStore.showError(t('lottery.admin.drawUserFilterInvalid'))
    return
  }
  recordsPagination.page = 1
  loadDraws(1)
}

function resetRecordFilters() {
  recordMode.value = 'all'
  recordFilters.user_id = ''
  recordFilters.prize_type = ''
  recordFilters.attempt_source = ''
  recordsPagination.page = 1
  loadDraws(1)
}

async function loadAttemptBalances(page = attemptBalancePagination.page) {
  attemptBalancesLoading.value = true
  attemptBalancesError.value = ''
  try {
    const response = await lotteryAdminAPI.listAttemptBalances({ page, page_size: attemptBalancePagination.page_size, search: attemptBalanceSearch.value.trim() })
    attemptBalances.value = response.items || []
    attemptBalancePagination.page = response.page || page
    attemptBalancePagination.page_size = response.page_size || attemptBalancePagination.page_size
    attemptBalancePagination.total = response.total || 0
  } catch (error: any) {
    attemptBalancesError.value = error?.message || t('lottery.admin.attemptBalancesLoadFailed')
  } finally { attemptBalancesLoading.value = false }
}

function searchAttemptBalances() {
  attemptBalancePagination.page = 1
  loadAttemptBalances(1)
}

async function searchGrantUsers() {
  const search = grantUserSearch.value.trim()
  if (!search) {
    appStore.showError(t('lottery.admin.grantUserSearchRequired'))
    return
  }
  grantSearching.value = true
  try {
    const response = await adminAPI.users.list(1, 8, { search })
    const selected = new Set(selectedGrantUsers.value.map(user => user.id))
    grantUserResults.value = (response.items || []).filter(user => !selected.has(user.id))
  } catch (error: any) {
    appStore.showError(error?.message || t('lottery.admin.grantSearchFailed'))
  } finally { grantSearching.value = false }
}

async function loadGrantPreview() {
  const requestID = ++grantPreviewRequestID
  if (grantTarget.value !== 'active') {
    grantPreviewLoading.value = false
    grantPreviewError.value = ''
    grantPreviewCount.value = null
    return
  }
  grantPreviewLoading.value = true
  grantPreviewError.value = ''
  grantPreviewCount.value = null
  try {
    const result = await lotteryAdminAPI.previewAttemptGrant({ target: 'active', active_days: activeDays.value })
    if (requestID === grantPreviewRequestID) grantPreviewCount.value = result.count
  } catch (error: any) {
    if (requestID === grantPreviewRequestID) {
      grantPreviewError.value = error?.message || t('lottery.admin.grantPreviewFailed')
      appStore.showError(grantPreviewError.value)
    }
  } finally {
    if (requestID === grantPreviewRequestID) grantPreviewLoading.value = false
  }
}

function selectGrantUser(user: AdminUser) {
  if (!selectedGrantUsers.value.some(item => item.id === user.id)) selectedGrantUsers.value.push(user)
  grantUserResults.value = grantUserResults.value.filter(item => item.id !== user.id)
}

function removeGrantUser(userID: number) {
  selectedGrantUsers.value = selectedGrantUsers.value.filter(user => user.id !== userID)
}

async function submitGrantAttempts() {
  grantResult.value = null
  const amount = Math.floor(Number(grantAmount.value) || 0)
  if (amount <= 0) {
    appStore.showError(t('lottery.admin.grantAmountInvalid'))
    return
  }
  if (grantTarget.value === 'selected' && selectedGrantUsers.value.length === 0) {
    appStore.showError(t('lottery.admin.grantUsersRequired'))
    return
  }
  if (grantTarget.value === 'active' && (grantPreviewLoading.value || !!grantPreviewError.value || grantPreviewCount.value === null || grantPreviewCount.value === 0)) {
    appStore.showError(grantPreviewError.value || t('lottery.admin.grantPreviewEmpty'))
    return
  }
  grantSaving.value = true
  try {
    const request = grantTarget.value === 'active'
      ? { target: 'active' as const, active_days: activeDays.value, amount, description: grantDescription.value.trim(), request_key: grantRequestKey.value }
      : grantTarget.value === 'all'
      ? { all: true, amount, description: grantDescription.value.trim(), request_key: grantRequestKey.value }
      : { user_ids: selectedGrantUsers.value.map(user => user.id), amount, description: grantDescription.value.trim(), request_key: grantRequestKey.value }
    grantResult.value = await lotteryAdminAPI.grantAttempts(request)
    appStore.showSuccess(t('lottery.admin.grantSuccess'))
    selectedGrantUsers.value = []
    grantUserResults.value = []
    grantUserSearch.value = ''
    grantDescription.value = ''
    grantRequestKey.value = newGrantRequestKey()
    await loadAttemptBalances(1)
    if (grantTarget.value === 'active') await loadGrantPreview()
  } catch (error: any) {
    appStore.showError(error?.message || t('lottery.admin.grantFailed'))
  } finally { grantSaving.value = false }
}

watch([grantTarget, activeDays], () => {
  grantResult.value = null
  void loadGrantPreview()
})

async function refreshAll() {
  await Promise.all([loadConfig(), loadDraws(1), loadAttemptBalances(1)])
}

function handleRecordsPageChange(page: number) {
  recordsPagination.page = page
  loadDraws(page)
}

function handleRecordsPageSizeChange(pageSize: number) {
  recordsPagination.page_size = pageSize
  recordsPagination.page = 1
  loadDraws(1)
}

function handleAttemptBalancePageChange(page: number) {
  attemptBalancePagination.page = page
  loadAttemptBalances(page)
}

function handleAttemptBalancePageSizeChange(pageSize: number) {
  attemptBalancePagination.page_size = pageSize
  attemptBalancePagination.page = 1
  loadAttemptBalances(1)
}

async function saveActivityForm() {
  if (!activityForm.name.trim()) { appStore.showError(t('lottery.admin.saveFailed')); return }
  savingActivity.value = true
  try {
    const saved = await lotteryAdminAPI.saveActivity({ id: activityForm.id, name: activityForm.name.trim(), description: activityForm.description, status: activityForm.status, starts_at: toISOStringOrNull(activityForm.starts_at), ends_at: toISOStringOrNull(activityForm.ends_at) })
    applyActivity(saved)
    await loadAttemptBalances(1)
    appStore.showSuccess(t('lottery.admin.saved'))
  } catch (error: any) { appStore.showError(error?.message || t('lottery.admin.saveFailed')) } finally { savingActivity.value = false }
}

function startNewPrize() {
  if (!activityId.value) { appStore.showWarning(t('lottery.admin.saveFailed')); return }
  editing.value = { name: '', description: '', type: 'balance', weight: 1, balance_amount: 1, enabled: true, sort_order: prizes.value.length }
}

function editPrize(prize: LotteryPrize) {
  editing.value = { id: prize.id, name: prize.name, description: prize.description, type: prize.type, weight: prize.weight, balance_amount: prize.balance_amount, enabled: prize.enabled, sort_order: prize.sort_order }
}

async function savePrize() {
  if (!editing.value || !activityId.value) return
  const draft = editing.value
  const name = draft.name.trim()
  if (!name || name.length > 120) {
    appStore.showError(t('lottery.admin.prizeNameInvalid'))
    return
  }
  if (draft.type !== 'balance' && draft.type !== 'product') {
    appStore.showError(t('lottery.admin.prizeTypeInvalid'))
    return
  }
  const balanceAmount = draft.type === 'balance' ? Number(draft.balance_amount) : null
  if (draft.type === 'balance' && (balanceAmount === null || !Number.isFinite(balanceAmount) || balanceAmount <= 0)) {
    appStore.showError(t('lottery.admin.prizeBalanceAmountInvalid'))
    return
  }

  savingPrize.value = true
  try {
    const request = { name, description: draft.description, type: draft.type, weight: Math.max(1, Number(draft.weight) || 1), balance_amount: balanceAmount, enabled: draft.enabled, sort_order: Number(draft.sort_order) || 0 }
    const saved = draft.id ? await lotteryAdminAPI.updatePrize(draft.id, request) : await lotteryAdminAPI.createPrize({ ...request, activity_id: activityId.value })
    const index = prizes.value.findIndex(item => item.id === saved.id)
    if (index >= 0) prizes.value[index] = saved
    else prizes.value.push(saved)
    editing.value = null
    appStore.showSuccess(t('lottery.admin.prizeSaved'))
  } catch (error: any) { appStore.showError(error?.message || t('lottery.admin.saveFailed')) } finally { savingPrize.value = false }
}

async function removePrize(prize: LotteryPrize) {
  if (!await ask({ action: t('lottery.admin.deletePrize'), subject: prize.name, message: t('lottery.admin.deleteConfirm') })) return
  try { await lotteryAdminAPI.deletePrize(prize.id); prizes.value = prizes.value.filter(item => item.id !== prize.id); if (inventoryOpen.value === prize.id) inventoryOpen.value = 0; appStore.showSuccess(t('lottery.admin.prizeDeleted')) } catch (error: any) { appStore.showError(error?.message || t('lottery.admin.saveFailed')) }
}

async function loadInventory(prizeId: number) {
  const requestID = ++inventoryRequestID
  inventoryLoading.value = true
  inventoryError.value = ''
  inventoryItems.value = []
  selectedItemIds.value = []
  try {
    const items = await lotteryAdminAPI.listPrizeItems(prizeId)
    if (requestID === inventoryRequestID && inventoryOpen.value === prizeId) inventoryItems.value = items
  } catch (error: any) {
    if (requestID === inventoryRequestID) inventoryError.value = error?.message || t('lottery.admin.loadFailed')
  } finally {
    if (requestID === inventoryRequestID) inventoryLoading.value = false
  }
}

async function toggleInventory(prizeId: number) {
  if (inventoryOpen.value === prizeId) { inventoryOpen.value = 0; ++inventoryRequestID; return }
  inventoryOpen.value = prizeId
  inventoryText.value = ''
  await loadInventory(prizeId)
}

async function appendInventory(prizeId: number) {
  const contents = inventoryText.value.split(/\r?\n/).map(item => item.trim()).filter(Boolean)
  if (!contents.length) return
  inventorySaving.value = true
  try { const result = await lotteryAdminAPI.appendPrizeItems(prizeId, contents); inventoryText.value = ''; inventoryItems.value = await lotteryAdminAPI.listPrizeItems(prizeId); await loadConfig(); inventoryOpen.value = prizeId; appStore.showSuccess(t('lottery.admin.inventoryAdded', { count: result.added })) } catch (error: any) { appStore.showError(error?.message || t('lottery.admin.saveFailed')) } finally { inventorySaving.value = false }
}

async function deleteSelectedItems(prizeId: number) {
  if (!selectedItemIds.value.length) return
  try { await lotteryAdminAPI.deletePrizeItems(prizeId, selectedItemIds.value); inventoryItems.value = await lotteryAdminAPI.listPrizeItems(prizeId); selectedItemIds.value = []; await loadConfig(); inventoryOpen.value = prizeId } catch (error: any) { appStore.showError(error?.message || t('lottery.admin.saveFailed')) }
}

onMounted(() => {
  loadConfig()
  loadDraws()
  loadAttemptBalances()
})
</script>

<style scoped>
.admin-lottery-page { display: grid; gap: 24px; width: 100%; max-width: 1280px; margin-inline: auto; padding-bottom: 32px; color: var(--p-color-text); }
.lottery-section { display: grid; gap: 20px; min-width: 0; padding-block: 24px; border-top: 1px solid var(--p-color-border-subtle); scroll-margin-top: 80px; }
.lottery-section-heading { display: flex; align-items: flex-start; flex-wrap: wrap; justify-content: space-between; gap: 16px; }
.lottery-section-heading h2 { font: var(--p-type-section); }
.lottery-section-heading p { margin-top: 4px; font: var(--p-type-label); color: var(--p-color-text-secondary); }
.lottery-section-heading > .p-help { white-space: nowrap; }
.lottery-form-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.lottery-wide { grid-column: 1 / -1; }
.lottery-search-row { display: flex; align-items: stretch; gap: 8px; }
.lottery-search-row > .p-input { flex: 1; min-width: 0; }
.lottery-search-row > .p-button { flex-shrink: 0; }
.lottery-search-results { list-style: none; padding: 0; max-height: 240px; overflow-y: auto; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
.lottery-search-results .p-button { width: 100%; justify-content: flex-start; }
.lottery-search-results :deep(.p-button-content) { justify-content: space-between; width: 100%; }
.lottery-search-results span { min-width: 0; overflow-wrap: anywhere; text-align: start; }
.lottery-search-results small { flex-shrink: 0; }
.lottery-grant-users, .lottery-active-preview { display: grid; gap: 12px; min-width: 0; }
.lottery-selected-users { display: flex; flex-wrap: wrap; gap: 8px; padding: 0; list-style: none; }
.lottery-selected-users li { display: flex; align-items: center; gap: 4px; max-width: 100%; padding-inline-start: 12px; background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); font: var(--p-type-label); }
.lottery-selected-users span { min-width: 0; overflow-wrap: anywhere; }
.lottery-selected-users .p-icon-button { flex-shrink: 0; }
.lottery-row-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.lottery-loading { display: grid; min-height: 160px; place-items: center; }
.lottery-admin-prizes { display: grid; gap: 12px; }
.lottery-admin-prize { display: grid; gap: 16px; padding: 20px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.lottery-prize-heading { display: flex; align-items: flex-start; gap: 12px; }
.lottery-prize-heading > .p-icon { flex-shrink: 0; margin-top: 2px; color: var(--p-color-brand); }
.lottery-prize-heading > div { flex: 1; min-width: 0; }
.lottery-prize-heading h3 { font: var(--p-type-section); overflow-wrap: anywhere; }
.lottery-prize-heading p { margin-top: 4px; font: var(--p-type-label); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.lottery-prize-metrics { display: grid; grid-template-columns: 1fr 2fr 1fr 1fr; gap: 16px; }
.lottery-prize-metrics dt { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.lottery-prize-metrics dd { margin-top: 4px; font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.lottery-prize-actions { display: flex; align-items: center; justify-content: flex-end; gap: 8px; }
.lottery-inventory { display: grid; gap: 16px; min-width: 0; padding-top: 20px; border-top: 1px solid var(--p-color-border-subtle); }
.lottery-inventory-list { list-style: none; padding: 0; max-height: 240px; overflow: auto; }
.lottery-inventory-list li { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; border-bottom: 1px solid var(--p-color-border-subtle); padding-block: 8px; }
.lottery-inventory-list .p-check { min-width: 0; align-items: flex-start; }
.lottery-inventory-list code { overflow-wrap: anywhere; font: var(--p-type-code); }
.lottery-claimed { text-decoration: line-through; color: var(--p-color-text-secondary); }
.lottery-record-filters { display: grid; grid-template-columns: minmax(100px, 1fr) repeat(2, minmax(140px, 1fr)) auto; gap: 8px; }
.lottery-mobile-records { display: none; }
.lottery-desktop-table :deep(table) { table-layout: fixed; width: 100%; }
.lottery-desktop-table :deep(th), .lottery-desktop-table :deep(td) { padding-block: 12px; vertical-align: top; overflow-wrap: anywhere; }
.lottery-desktop-table strong, .lottery-mobile-records strong { font: var(--p-type-label); font-weight: 600; }
.lottery-desktop-table small, .lottery-mobile-records small { display: block; margin-top: 4px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.lottery-desktop-table code, .lottery-mobile-records code { font: var(--p-type-code); overflow-wrap: anywhere; }
.lottery-numeric { font-variant-numeric: tabular-nums; }
.lottery-record-meta { display: grid; gap: 4px; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
@media (max-width: 1100px) { .lottery-record-filters { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 760px) {
  .lottery-desktop-table { display: none; }
  .lottery-mobile-records { display: grid; gap: 12px; }
  .lottery-mobile-records :deep(.p-record-summary) { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
  .lottery-mobile-records strong { overflow-wrap: anywhere; }
  .lottery-mobile-records code { max-width: 60%; }
  .lottery-prize-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 540px) {
  .admin-lottery-page { gap: 20px; }
  .lottery-form-grid { grid-template-columns: minmax(0, 1fr); }
  .lottery-record-filters { grid-template-columns: minmax(0, 1fr); }
  .lottery-admin-prize { padding: 16px; }
  .lottery-prize-heading { flex-wrap: wrap; }
  .lottery-section-heading > .p-button { width: 100%; }
}
</style>
