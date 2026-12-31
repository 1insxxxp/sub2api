<template>
  <AppLayout>
    <div class="admin-operations checkins-admin-page space-y-6">
      <PPageHeader :title="t('admin.checkins.title')" :description="t('admin.checkins.description')">
        <template #actions>
          <PButton
            type="button"
            :disabled="configSaving || configLoading || statsLoading || recordsLoading || blacklistLoading"
            @click="refreshAll"
          >
            <Icon name="refresh" size="sm" :class="(configLoading || statsLoading || recordsLoading || blacklistLoading) ? 'animate-spin' : ''" />
            {{ t('common.refresh') }}
          </PButton>
          <PButton
            type="button"
            data-test="save-checkin-config"
            variant="primary"
            :disabled="configSaving || configLoading || !configReady"
            @click="handleSaveConfig"
          >
            <Icon name="check" size="sm" />
            {{ configSaving ? t('common.saving') : t('common.save') }}
          </PButton>
        </template>
      </PPageHeader>
      <div class="admin-toolbar-surface" data-test="checkins-action-toolbar">
        <div class="admin-toolbar">
          <div class="admin-toolbar-group flex-1">
            <PBadge :tone="configForm.enabled ? 'success' : 'neutral'">
              {{ configForm.enabled ? t('admin.checkins.enabledStatus') : t('admin.checkins.disabledStatus') }}
            </PBadge>
            <span class="admin-page-meta-chip">
              <span>{{ t('admin.checkins.activeBlacklist') }}</span>
              <strong>{{ stats?.active_blacklist_count ?? 0 }}</strong>
            </span>
          </div>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="item in statsCards"
          :key="item.key"
          class="checkins-stat-card"
        >
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
                {{ item.label }}
              </p>
              <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
                {{ item.value }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ item.meta }}
              </p>
            </div>
            <div
              class="checkins-stat-icon"
              :class="item.iconClass"
            >
              <Icon :name="item.icon" size="sm" />
            </div>
          </div>
        </div>
      </div>

      <section class="checkins-rule-layout">
        <div class="admin-surface checkins-editor-card">
          <div class="admin-panel-header">
            <div class="flex items-center gap-3">
              <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-300">
                <Icon name="shield" size="sm" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.checkins.baseRules') }}
                </h3>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkins.baseRulesHint') }}
                  <span class="block">{{ t('checkin.rewardRuleRebate') }}: {{ t('checkin.rewardRuleRebateValue') }}</span>
                </p>
              </div>
            </div>
          </div>

          <div class="space-y-5 p-5">
            <label
              class="admin-form-section flex cursor-pointer items-center justify-between gap-4 !space-y-0 px-4 py-3 transition-colors"
              :class="configForm.enabled ? 'border-primary-200 bg-primary-50/70 dark:border-primary-500/30 dark:bg-primary-900/10' : ''"
            >
              <span>
                <span class="block text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.checkins.enabled') }}
                </span>
                <span class="mt-1 block text-xs text-gray-500 dark:text-dark-400">
                  {{ configForm.enabled ? t('admin.checkins.enabledStatus') : t('admin.checkins.disabledStatus') }}
                </span>
              </span>
              <input
                v-model="configForm.enabled"
                type="checkbox"
                class="h-5 w-5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              />
            </label>

            <div>
              <label class="input-label">{{ t('admin.checkins.minTotalUsageUsd') }}</label>
              <div class="relative">
                <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-semibold text-gray-400">$</span>
                <input
                  v-model.number="configForm.min_total_usage_usd"
                  type="number"
                  min="0"
                  step="0.01"
                  class="input pl-7"
                />
              </div>
              <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.minSpendHint') }}
              </p>
            </div>

            <div>
              <label class="input-label">{{ t('admin.checkins.minTotalRechargeUsd') }}</label>
              <div class="relative">
                <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-semibold text-gray-400">$</span>
                <input
                  v-model.number="configForm.min_total_recharge_usd"
                  data-test="min-total-recharge-usd"
                  type="number"
                  min="0"
                  step="0.01"
                  class="input pl-7"
                />
              </div>
              <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.minRechargeHint') }}
              </p>
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">{{ t('admin.checkins.whitelist') }}</label>
              <textarea
                v-model="configForm.whitelistText"
                data-test="checkin-whitelist"
                rows="4"
                class="input min-h-24 resize-y font-mono text-sm"
                :placeholder="t('admin.checkins.whitelistPlaceholder')"
              ></textarea>
              <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.whitelistHint') }}
              </p>
            </div>
          </div>
        </div>

        <div class="admin-surface checkins-editor-card">
          <div class="admin-panel-header">
            <div class="flex items-center gap-3">
              <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-900/20 dark:text-amber-300">
                <Icon name="gift" size="sm" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.checkins.streakMilestones') }}</h3>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkins.streakRulesHint') }}</p>
              </div>
            </div>
          </div>

          <div class="p-5">
            <section>
              <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
                <div class="flex flex-wrap items-center gap-2">
                  <label class="inline-flex items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200">
                    <input
                      v-model="configForm.streak_enabled"
                      type="checkbox"
                      class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                    />
                    {{ t('admin.checkins.streakEnabled') }}
                  </label>
                  <PButton type="button" size="compact" @click="addStreakRule">
                    <Icon name="plus" size="sm" />
                    {{ t('admin.checkins.addStreakRule') }}
                  </PButton>
                </div>
              </div>

              <div class="checkins-streak-schedule mb-4 grid gap-3 p-3 sm:grid-cols-[minmax(0,1fr),auto] sm:items-end">
                <div>
                  <label class="input-label" for="streak-reward-end-at">{{ t('admin.checkins.streakRewardEndAt') }}</label>
                  <PInput
                    id="streak-reward-end-at"
                    v-model="configForm.streak_reward_end_at"
                    data-test="streak-reward-end-at"
                    type="datetime-local"
                    class="mt-1 max-w-xs"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkins.streakRewardEndAtHint') }}</p>
                </div>
                <div class="text-sm sm:text-right" data-test="streak-reward-countdown">
                  <span class="block text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkins.streakRewardCountdownLabel') }}</span>
                  <strong :class="streakRewardClosed ? 'text-gray-500 dark:text-dark-400' : 'text-primary-600 dark:text-primary-300'">
                    {{ streakRewardClosed ? t('admin.checkins.streakRewardClosed') : streakRewardCountdownText }}
                  </strong>
                </div>
              </div>

              <div v-if="configForm.streak_enabled" class="grid gap-3 md:grid-cols-2 2xl:grid-cols-3">
                <div
                  v-for="(rule, index) in configForm.streak_rules"
                  :key="`streak-rule-${index}`"
                  class="checkins-streak-card p-3"
                >
                  <div class="mb-3 flex items-center justify-between gap-2">
                    <PBadge>
                      {{ t('admin.checkins.streakDayValue', { day: rule.day || 0 }) }}
                    </PBadge>
                    <PIconButton
                      icon="trash"
                      data-test="remove-streak-rule"
                      :label="t('common.delete')"
                      @click="removeStreakRule(index)"
                    />
                  </div>
                  <div class="grid grid-cols-2 gap-2">
                    <div>
                      <label class="input-label">{{ t('admin.checkins.streakDay') }}</label>
                      <input v-model.number="rule.day" type="number" min="1" step="1" class="input h-9" />
                    </div>
                    <div>
                      <label class="input-label">{{ t('admin.checkins.streakLotteryAttempts') }}</label>
                      <input
                        v-model.number="rule.lottery_attempts"
                        data-test="streak-lottery-attempts"
                        type="number"
                        min="1"
                        step="1"
                        class="input h-9"
                      />
                    </div>
                  </div>
                </div>
                <p v-if="configForm.streak_rules.length === 0" class="admin-form-section !space-y-0 p-4 text-sm text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkins.emptyStreakRules') }}
                </p>
              </div>
            </section>
          </div>
        </div>
      </section>

      <CheckinRiskPanel />

      <section data-test="checkin-records-section" class="admin-surface checkins-table-card rounded-2xl">
        <div class="admin-panel-header">
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('admin.checkins.recordsTitle') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              {{ t('admin.checkins.recordsHint') }}
            </p>
          </div>
        </div>

        <div class="px-4 pb-4 pt-4 sm:px-5">
          <AdminListToolbar
            data-test="checkin-records-toolbar"
            inline-filters
            filter-id="checkin-records-filters"
            :active-filters="activeRecordFilterCount"
          >
            <template #search>
              <div class="w-full min-w-0 sm:w-72">
                <PSearchInput
                  v-model="recordFilters.search"
                  :label="t('admin.checkins.recordsSearchPlaceholder')"
                  :placeholder="t('admin.checkins.recordsSearchPlaceholder')"
                  :clear-label="t('common.clear')"
                  @search="handleRecordSearch"
                />
              </div>
            </template>
            <template #filters>
              <PFormField
                class="w-full sm:w-44"
                :label="t('admin.checkins.columns.checkinDate')"
                v-slot="{ controlId }"
              >
                <PInput
                  :id="controlId"
                  v-model="recordFilters.date"
                  type="date"
                  @change="reloadRecordsFromFirstPage"
                />
              </PFormField>
            </template>
            <template #actions>
              <PIconButton icon="refresh" :label="t('common.refresh')" :loading="recordsLoading" @click="loadRecords" />
            </template>
          </AdminListToolbar>
        </div>

        <DataTable passion :desktop-breakpoint="1024"
          :columns="recordColumns" :mobile-layout="{ title: 'user', subtitle: 'checkin_date', summary: ['streak_day', 'reward_amount'] }"
          :data="records"
          :loading="recordsLoading"
          row-key="id"
          :sticky-actions-column="false"
        >
          <template #cell-user="{ row }">
            <div>
              <div class="text-sm font-medium text-gray-900 dark:text-white">
                {{ userLabel(row) }}
              </div>
              <div class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.userId', { id: row.user_id }) }}
              </div>
            </div>
          </template>
          <template #cell-reward_amount="{ value }">
            <span class="font-semibold text-amber-600 dark:text-amber-400">
              +{{ formatUsd(value) }}
            </span>
          </template>
          <template #cell-streak_day="{ value }">
            <span class="text-sm text-gray-700 dark:text-gray-200">
              {{ t('admin.checkins.streakDayValue', { day: value || 1 }) }}
            </span>
          </template>
          <template #cell-reward_detail="{ row }">
            <div class="min-w-56">
              <span
                v-if="normalizedCampaignName(row.reward_campaign_name)"
                data-test="record-reward-campaign"
                class="mb-2 inline-flex min-w-0 max-w-full whitespace-normal break-words rounded-full border border-cyan-200 bg-cyan-50 px-2.5 py-1 text-left text-[11px] font-semibold leading-4 text-cyan-800 [overflow-wrap:anywhere] focus:outline-none focus-visible:ring-2 focus-visible:ring-cyan-500/40 dark:border-cyan-400/25 dark:bg-cyan-400/10 dark:text-cyan-100 dark:focus-visible:ring-cyan-300/50"
                :title="t('admin.checkins.rewardCampaignLabel', { name: normalizedCampaignName(row.reward_campaign_name) })"
                :aria-label="t('admin.checkins.rewardCampaignLabel', { name: normalizedCampaignName(row.reward_campaign_name) })"
                role="note"
                tabindex="0"
              >
                {{ normalizedCampaignName(row.reward_campaign_name) }}
              </span>
              <dl class="grid grid-cols-[minmax(0,1fr),auto] gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
              <dt>{{ t('admin.checkins.baseReward') }}</dt>
              <dd data-test="record-base-reward" class="text-right tabular-nums">{{ formatUsd(row.base_reward_amount || row.reward_amount) }}</dd>
              <dt>{{ t('admin.checkins.previousDayUsage') }}</dt>
              <dd data-test="record-previous-day-usage" class="text-right tabular-nums">{{ formatUsd(row.previous_day_usage_amount) }}</dd>
              <dt>{{ t('admin.checkins.usageRebate') }}</dt>
              <dd data-test="record-usage-rebate" class="text-right tabular-nums">{{ formatUsd(row.usage_rebate_amount) }}</dd>
              <template v-if="row.bonus_reward_amount > 0">
                <dt>{{ t('admin.checkins.streakBonus') }}</dt>
                <dd data-test="record-streak-bonus" class="text-right tabular-nums">{{ formatUsd(row.bonus_reward_amount) }}</dd>
              </template>
              <dt>{{ t('admin.checkins.lotteryAttemptsReward') }}</dt>
              <dd data-test="record-lottery-attempts" class="text-right tabular-nums">{{ row.lottery_attempts_reward || 0 }}</dd>
              <dt>{{ t('admin.checkins.capAdjustment') }}</dt>
              <dd data-test="record-cap-adjustment" class="text-right tabular-nums">{{ formatUsd(row.reward_cap_adjustment) }}</dd>
              <dt class="font-semibold text-gray-700 dark:text-gray-200">{{ t('admin.checkins.totalReward') }}</dt>
              <dd data-test="record-total-reward" class="text-right font-semibold tabular-nums text-gray-900 dark:text-white">{{ formatUsd(row.total_reward_amount || row.reward_amount) }}</dd>
              </dl>
            </div>
          </template>
          <template #cell-balance_before="{ value }">
            {{ formatUsd(value) }}
          </template>
          <template #cell-balance_after="{ value }">
            {{ formatUsd(value) }}
          </template>
          <template #cell-created_at="{ value }">
            <span class="text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
          </template>
        </DataTable>

        <Pagination passion
          v-if="recordsPagination.total > 0"
          :page="recordsPagination.page"
          :total="recordsPagination.total"
          :page-size="recordsPagination.page_size"
          @update:page="handleRecordsPageChange"
          @update:pageSize="handleRecordsPageSizeChange"
        />
      </section>

      <section class="grid gap-6 xl:grid-cols-[minmax(0,420px),minmax(0,1fr)]">
        <div class="admin-surface checkins-blacklist-form rounded-2xl p-4">
          <div class="mb-4">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('admin.checkins.addBlacklist') }}
            </h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              {{ t('admin.checkins.addBlacklistHint') }}
            </p>
          </div>

          <div class="space-y-4">
            <div>
              <label class="input-label">{{ t('admin.checkins.searchUser') }}</label>
              <div class="flex gap-2">
                <input
                  v-model="blacklistUserSearch"
                  data-test="blacklist-user-search"
                  type="text"
                  class="input"
                  :placeholder="t('admin.checkins.userSearchPlaceholder')"
                  @keyup.enter="searchBlacklistUsers"
                />
                <PButton
                  type="button"
                  data-test="search-blacklist-user"
                  :disabled="userSearchLoading"
                  @click="searchBlacklistUsers"
                >
                  <Icon name="search" size="sm" />
                </PButton>
              </div>
            </div>

            <div
              v-if="userCandidates.length > 0"
              class="admin-list-surface max-h-56 overflow-y-auto"
            >
              <button
                v-for="candidate in userCandidates"
                :key="candidate.id"
                type="button"
                :data-test="`select-blacklist-user-${candidate.id}`"
                class="admin-list-row flex w-full items-center justify-between gap-3 border-b border-gray-100 px-3 py-2 text-left last:border-b-0 dark:border-dark-700"
                @click="selectBlacklistUser(candidate)"
              >
                <span class="min-w-0">
                  <span class="block truncate text-sm font-medium text-gray-900 dark:text-white">
                    {{ candidate.email }}
                  </span>
                  <span class="block text-xs text-gray-500 dark:text-dark-400">
                    {{ candidate.username || t('admin.checkins.userId', { id: candidate.id }) }}
                  </span>
                </span>
                <Icon v-if="selectedBlacklistUser?.id === candidate.id" name="check" size="sm" class="text-primary-500" />
              </button>
            </div>

            <div
              v-if="selectedBlacklistUser"
              class="checkins-selected-user admin-form-section !space-y-0 px-3 py-2 text-sm text-gray-700 dark:text-gray-200"
            >
              {{ selectedBlacklistUser.email }}
            </div>

            <div>
              <label class="input-label">{{ t('admin.checkins.reason') }}</label>
              <textarea
                v-model="blacklistReason"
                data-test="blacklist-reason"
                rows="3"
                class="input"
                :placeholder="t('admin.checkins.reasonPlaceholder')"
              ></textarea>
            </div>

            <PButton
              type="button"
              data-test="add-blacklist"
              variant="primary" class="w-full"
              :disabled="!selectedBlacklistUser || addingBlacklist"
              @click="handleAddBlacklist"
            >
              {{ addingBlacklist ? t('common.saving') : t('admin.checkins.addToBlacklist') }}
            </PButton>
          </div>
        </div>

        <div class="admin-surface checkins-table-card rounded-2xl">
          <div class="admin-panel-header">
            <div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.checkins.blacklistTitle') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.blacklistHint') }}
              </p>
            </div>
          </div>

          <div class="px-4 pb-4 pt-4 sm:px-5">
            <div class="admin-toolbar-surface">
              <div class="admin-toolbar">
                <div class="admin-toolbar-group flex-1">
                  <div class="min-w-56 flex-1 lg:w-72 lg:flex-none">
                    <input
                      v-model="blacklistFilters.search"
                      type="text"
                      class="input"
                      :placeholder="t('admin.checkins.blacklistSearchPlaceholder')"
                      @input="handleBlacklistSearch"
                    />
                  </div>
                </div>
                <div class="admin-toolbar-group lg:ml-auto">
                  <PIconButton icon="refresh" :label="t('common.refresh')" :loading="blacklistLoading" @click="loadBlacklist" />
                </div>
              </div>
            </div>
          </div>

          <DataTable passion :desktop-breakpoint="1024"
            :columns="blacklistColumns" :mobile-layout="{ title: 'user', summary: ['reason', 'created_at'] }"
            :data="blacklist"
            :loading="blacklistLoading"
            row-key="id"
          >
            <template #cell-user="{ row }">
              <div>
                <div class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ userLabel(row) }}
                </div>
                <div class="text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkins.userId', { id: row.user_id }) }}
                </div>
              </div>
            </template>
            <template #cell-reason="{ value }">
              <span class="text-gray-600 dark:text-gray-300">{{ value || '-' }}</span>
            </template>
            <template #cell-created_at="{ value }">
              <span class="text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
            </template>
            <template #cell-actions="{ row }">
              <PButton
                type="button"
                size="compact"
                :disabled="removingUserId === row.user_id"
                @click="handleRemoveBlacklist(row.user_id)"
              >
                {{ t('admin.checkins.removeBlacklist') }}
              </PButton>
            </template>
          </DataTable>

          <Pagination passion
            v-if="blacklistPagination.total > 0"
            :page="blacklistPagination.page"
            :total="blacklistPagination.total"
            :page-size="blacklistPagination.page_size"
            @update:page="handleBlacklistPageChange"
            @update:pageSize="handleBlacklistPageSizeChange"
          />
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { PBadge, PButton, PFormField, PIconButton, PInput, PPageHeader, PSearchInput } from '@/components/passion'
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  AdminCheckinBlacklistEntry,
  AdminCheckinConfig,
  AdminCheckinRecord,
  AdminCheckinStats,
  CheckinStreakRule,
} from '@/api/admin'
import type { AdminUser } from '@/types'
import type { Column } from '@/components/common/types'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import AppLayout from '@/components/layout/AppLayout.vue'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import CheckinRiskPanel from '@/components/admin/checkin/CheckinRiskPanel.vue'

const { t } = useI18n()
const appStore = useAppStore()

function normalizedCampaignName(value?: string | null): string {
  return value?.trim() ?? ''
}

const stats = ref<AdminCheckinStats | null>(null)
const configReady = ref(false)
const records = ref<AdminCheckinRecord[]>([])
const blacklist = ref<AdminCheckinBlacklistEntry[]>([])
const userCandidates = ref<AdminUser[]>([])
const selectedBlacklistUser = ref<AdminUser | null>(null)

const statsLoading = ref(false)
const configLoading = ref(false)
const configSaving = ref(false)
let configGeneration = 0
const recordsLoading = ref(false)
const blacklistLoading = ref(false)
const userSearchLoading = ref(false)
const addingBlacklist = ref(false)
const removingUserId = ref<number | null>(null)

const recordFilters = reactive({
  search: '',
  date: '',
})
const activeRecordFilterCount = computed(() => Number(Boolean(recordFilters.date)))

const blacklistFilters = reactive({
  search: '',
})

const recordsPagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})

const blacklistPagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})

const blacklistUserSearch = ref('')
const blacklistReason = ref('')
const configForm = reactive({
  enabled: true,
  min_total_usage_usd: 0,
  min_total_recharge_usd: 0,
  whitelistText: '',
  streak_enabled: true,
  streak_rules: [] as CheckinStreakRule[],
  streak_reward_end_at: '2027-01-01T00:00',
})
const streakClock = ref(Date.now())
let streakCountdownTimer: ReturnType<typeof setInterval> | undefined

function parseStreakRewardEndAt(value: string): number {
  const trimmed = value.trim()
  if (!trimmed) return Number.NaN
  if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(trimmed)) return Date.parse(`${trimmed}:00+08:00`)
  return Date.parse(trimmed)
}

function streakRewardEndAtInput(value?: string): string {
  return value ? value.slice(0, 16) : '2027-01-01T00:00'
}

function streakRewardEndAtPayload(value: string): string {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(value) ? `${value}:00+08:00` : value
}

const streakRewardRemainingSeconds = computed(() => {
  const endAt = parseStreakRewardEndAt(configForm.streak_reward_end_at)
  return Number.isFinite(endAt) ? Math.max(0, Math.ceil((endAt - streakClock.value) / 1000)) : 0
})
const streakRewardExpired = computed(() => streakRewardRemainingSeconds.value <= 0)
const streakRewardClosed = computed(() => !configForm.streak_enabled || streakRewardExpired.value)
const streakRewardCountdownText = computed(() => {
  const remaining = streakRewardRemainingSeconds.value
  return t('admin.checkins.streakRewardCountdown', {
    days: Math.floor(remaining / 86400),
    hours: String(Math.floor((remaining % 86400) / 3600)).padStart(2, '0'),
    minutes: String(Math.floor((remaining % 3600) / 60)).padStart(2, '0'),
    seconds: String(remaining % 60).padStart(2, '0'),
  })
})
let recordSearchTimeout: ReturnType<typeof setTimeout> | undefined
let blacklistSearchTimeout: ReturnType<typeof setTimeout> | undefined

const statsCards = computed(() => [
  {
    key: 'today',
    label: t('admin.checkins.todayCount'),
    value: stats.value?.today_count ?? 0,
    meta: formatUsd(stats.value?.today_reward_total ?? 0),
    icon: 'calendar' as const,
    iconClass: '',
  },
  {
    key: 'seven',
    label: t('admin.checkins.sevenDayCount'),
    value: stats.value?.seven_day_count ?? 0,
    meta: formatUsd(stats.value?.seven_day_reward_total ?? 0),
    icon: 'chart' as const,
    iconClass: '',
  },
  {
    key: 'thirty',
    label: t('admin.checkins.thirtyDayCount'),
    value: stats.value?.thirty_day_count ?? 0,
    meta: formatUsd(stats.value?.thirty_day_reward_total ?? 0),
    icon: 'trendingUp' as const,
    iconClass: '',
  },
  {
    key: 'blacklist',
    label: t('admin.checkins.activeBlacklist'),
    value: stats.value?.active_blacklist_count ?? 0,
    meta: stats.value?.current_checkin_day || '-',
    icon: 'ban' as const,
    iconClass: 'checkins-stat-icon-danger',
  },
])
const recordColumns = computed<Column[]>(() => [
  { key: 'user', label: t('admin.checkins.columns.user') },
  { key: 'checkin_date', label: t('admin.checkins.columns.checkinDate') },
  { key: 'streak_day', label: t('admin.checkins.columns.streakDay') },
  { key: 'reward_amount', label: t('admin.checkins.columns.reward') },
  { key: 'reward_detail', label: t('admin.checkins.columns.rewardDetail') },
  { key: 'balance_before', label: t('admin.checkins.columns.balanceBefore') },
  { key: 'balance_after', label: t('admin.checkins.columns.balanceAfter') },
  { key: 'created_at', label: t('admin.checkins.columns.createdAt') },
])

const blacklistColumns = computed<Column[]>(() => [
  { key: 'user', label: t('admin.checkins.columns.user') },
  { key: 'reason', label: t('admin.checkins.columns.reason') },
  { key: 'created_at', label: t('admin.checkins.columns.createdAt') },
  { key: 'actions', label: t('admin.checkins.columns.actions') },
])

function formatUsd(value: number): string {
  const amount = Number.isFinite(value) ? value : 0
  return `$${amount.toFixed(2)}`
}

function safeNumber(value: unknown): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

function cloneStreakRules(rules: CheckinStreakRule[] | undefined): CheckinStreakRule[] {
  return (rules || []).map((rule) => ({
    day: Math.floor(safeNumber(rule.day)),
    lottery_attempts: Math.max(1, Math.floor(safeNumber(rule.lottery_attempts))),
  }))
}

function userLabel(row: { user_email?: string; username?: string; user_id: number }): string {
  return row.user_email || row.username || t('admin.checkins.userId', { id: row.user_id })
}

async function loadStats() {
  statsLoading.value = true
  try {
    stats.value = await adminAPI.checkins.getStats()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToLoadStats')))
  } finally {
    statsLoading.value = false
  }
}

function applyConfig(config: AdminCheckinConfig) {
  configForm.enabled = config.enabled
  configForm.min_total_usage_usd = config.min_total_usage_usd
  configForm.min_total_recharge_usd = config.min_total_recharge_usd
  configForm.whitelistText = (config.whitelist ?? []).join('\n')
  configForm.streak_enabled = config.streak_enabled
  configForm.streak_rules = cloneStreakRules(config.streak_rules)
  configForm.streak_reward_end_at = streakRewardEndAtInput(config.streak_reward_end_at)
  configReady.value = true
}

async function loadConfig() {
  const generation = ++configGeneration
  configLoading.value = true
  configReady.value = false
  try {
    const nextConfig = await adminAPI.checkins.getConfig()
    if (generation !== configGeneration) return
    applyConfig(nextConfig)
  } catch (error) {
    if (generation !== configGeneration) return
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToLoadConfig')))
  } finally {
    if (generation === configGeneration) configLoading.value = false
  }
}

async function handleSaveConfig() {
  if (!Number.isFinite(configForm.min_total_usage_usd) || configForm.min_total_usage_usd < 0) {
    appStore.showError(t('admin.checkins.invalidMinTotalUsageUsd'))
    return
  }
  if (!Number.isFinite(configForm.min_total_recharge_usd) || configForm.min_total_recharge_usd < 0) {
    appStore.showError(t('admin.checkins.invalidMinTotalRechargeUsd'))
    return
  }
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(configForm.streak_reward_end_at) || !Number.isFinite(parseStreakRewardEndAt(configForm.streak_reward_end_at))) {
    appStore.showError(t('admin.checkins.invalidStreakRewardEndAt'))
    return
  }
  const whitelist = configForm.whitelistText
    .split(/[\n,]+/)
    .map((entry) => entry.trim())
    .filter(Boolean)
  if (!validateStreakRules()) return
  configSaving.value = true
  try {
    const saved = await adminAPI.checkins.updateConfig({
      enabled: configForm.enabled,
      min_total_usage_usd: Number(configForm.min_total_usage_usd),
      min_total_recharge_usd: Number(configForm.min_total_recharge_usd),
      whitelist,
      streak_enabled: configForm.streak_enabled,
      streak_rules: configForm.streak_rules.map((rule) => ({
        day: Math.floor(Number(rule.day)),
        lottery_attempts: Math.floor(Number(rule.lottery_attempts)),
      })),
      streak_reward_end_at: streakRewardEndAtPayload(configForm.streak_reward_end_at),
    })
    applyConfig(saved)
    appStore.showSuccess(t('admin.checkins.configSaved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToSaveConfig')))
  } finally {
    configSaving.value = false
  }
}

function validateStreakRules(): boolean {
  const days = new Set<number>()
  for (const rule of configForm.streak_rules) {
    const day = Math.floor(safeNumber(rule.day))
    const attempts = safeNumber(rule.lottery_attempts)
    if (day <= 0 || !Number.isInteger(attempts) || attempts <= 0) {
      appStore.showError(t('admin.checkins.invalidStreakRule'))
      return false
    }
    if (days.has(day)) {
      appStore.showError(t('admin.checkins.duplicateStreakDay'))
      return false
    }
    days.add(day)
  }
  return true
}

function addStreakRule() {
  const maxDay = configForm.streak_rules.reduce((max, rule) => Math.max(max, safeNumber(rule.day)), 0)
  configForm.streak_rules.push({
    day: Math.max(1, Math.floor(maxDay) + 7),
    lottery_attempts: 1,
  })
}

function removeStreakRule(index: number) {
  configForm.streak_rules.splice(index, 1)
}

async function loadRecords() {
  recordsLoading.value = true
  try {
    const response = await adminAPI.checkins.listRecords(
      recordsPagination.page,
      recordsPagination.page_size,
      {
        search: recordFilters.search.trim() || undefined,
        date: recordFilters.date || undefined,
      }
    )
    records.value = response.items
    recordsPagination.total = response.total
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToLoadRecords')))
  } finally {
    recordsLoading.value = false
  }
}

async function loadBlacklist() {
  blacklistLoading.value = true
  try {
    const response = await adminAPI.checkins.listBlacklist(
      blacklistPagination.page,
      blacklistPagination.page_size,
      {
        active_only: true,
        search: blacklistFilters.search.trim() || undefined,
      }
    )
    blacklist.value = response.items
    blacklistPagination.total = response.total
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToLoadBlacklist')))
  } finally {
    blacklistLoading.value = false
  }
}

function reloadRecordsFromFirstPage() {
  recordsPagination.page = 1
  void loadRecords()
}

function handleRecordSearch() {
  clearTimeout(recordSearchTimeout)
  recordSearchTimeout = setTimeout(reloadRecordsFromFirstPage, 300)
}

function handleBlacklistSearch() {
  clearTimeout(blacklistSearchTimeout)
  blacklistSearchTimeout = setTimeout(() => {
    blacklistPagination.page = 1
    void loadBlacklist()
  }, 300)
}

function handleRecordsPageChange(page: number) {
  recordsPagination.page = page
  void loadRecords()
}

function handleRecordsPageSizeChange(pageSize: number) {
  recordsPagination.page_size = pageSize
  recordsPagination.page = 1
  void loadRecords()
}

function handleBlacklistPageChange(page: number) {
  blacklistPagination.page = page
  void loadBlacklist()
}

function handleBlacklistPageSizeChange(pageSize: number) {
  blacklistPagination.page_size = pageSize
  blacklistPagination.page = 1
  void loadBlacklist()
}

function refreshAll() {
  void Promise.all([loadConfig(), loadStats(), loadRecords(), loadBlacklist()])
}

async function searchBlacklistUsers() {
  const search = blacklistUserSearch.value.trim()
  if (!search) {
    appStore.showError(t('admin.checkins.userSearchRequired'))
    return
  }
  userSearchLoading.value = true
  try {
    const response = await adminAPI.users.list(1, 8, { search })
    userCandidates.value = response.items
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToSearchUsers')))
  } finally {
    userSearchLoading.value = false
  }
}

function selectBlacklistUser(user: AdminUser) {
  selectedBlacklistUser.value = user
}

async function handleAddBlacklist() {
  if (!selectedBlacklistUser.value) {
    appStore.showError(t('admin.checkins.selectUserRequired'))
    return
  }
  addingBlacklist.value = true
  try {
    await adminAPI.checkins.addBlacklist({
      user_id: selectedBlacklistUser.value.id,
      reason: blacklistReason.value.trim(),
    })
    appStore.showSuccess(t('admin.checkins.blacklistAdded'))
    selectedBlacklistUser.value = null
    blacklistUserSearch.value = ''
    blacklistReason.value = ''
    userCandidates.value = []
    await Promise.all([loadStats(), loadBlacklist()])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToAddBlacklist')))
  } finally {
    addingBlacklist.value = false
  }
}

async function handleRemoveBlacklist(userId: number) {
  removingUserId.value = userId
  try {
    await adminAPI.checkins.removeBlacklist(userId)
    appStore.showSuccess(t('admin.checkins.blacklistRemoved'))
    await Promise.all([loadStats(), loadBlacklist()])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToRemoveBlacklist')))
  } finally {
    removingUserId.value = null
  }
}

onMounted(() => {
  streakCountdownTimer = setInterval(() => { streakClock.value = Date.now() }, 1000)
  void Promise.all([loadConfig(), loadStats(), loadRecords(), loadBlacklist()])
})

onUnmounted(() => {
  configGeneration += 1
  if (streakCountdownTimer) clearInterval(streakCountdownTimer)
  clearTimeout(recordSearchTimeout)
  clearTimeout(blacklistSearchTimeout)
})
</script>

<style scoped>
.checkins-admin-page {
  min-width: 0;
}

.checkins-rule-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-24);
}

.checkins-rule-layout > * {
  min-width: 0;
}

.checkins-editor-card,
.checkins-table-card,
.checkins-blacklist-form {
  min-width: 0;
}

.checkins-stat-card {
  min-width: 0;
  height: 100%;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  padding: var(--p-space-16);
  background: var(--p-color-surface);
  box-shadow: none;
}

.checkins-stat-icon {
  display: grid;
  flex: none;
  width: var(--p-size-control-default);
  height: var(--p-size-control-default);
  place-items: center;
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-secondary);
  background: var(--p-color-surface-muted);
}

.checkins-stat-icon-danger {
  color: var(--p-color-danger);
  background: var(--p-color-danger-soft);
}

.checkins-streak-card input {
  min-width: 0;
}

.checkins-streak-card {
  min-width: 0;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface);
  box-shadow: none;
}
.checkins-streak-schedule {
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted);
}

.checkins-selected-user {
  border: 1px solid var(--p-color-border-control);
  color: var(--p-color-text);
  background: var(--p-color-surface-muted);
  overflow-wrap: anywhere;
}

@media (min-width: 1280px) {
  .checkins-rule-layout {
    grid-template-columns: minmax(0, 360px) minmax(0, 1fr);
  }
}
</style>
