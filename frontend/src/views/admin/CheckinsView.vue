<template>
  <AppLayout>
    <div class="admin-operations checkins-admin-page space-y-6">
      <PPageHeader :title="t('admin.checkins.title')" :description="t('admin.checkins.description')">
        <template #actions>
          <PButton
            type="button"
            :disabled="configLoading || statsLoading || recordsLoading || blacklistLoading"
            @click="refreshAll"
          >
            <Icon name="refresh" size="sm" :class="(configLoading || statsLoading || recordsLoading || blacklistLoading) ? 'animate-spin' : ''" />
            {{ t('common.refresh') }}
          </PButton>
          <PButton
            type="button"
            data-test="save-checkin-config"
            variant="primary"
            :disabled="configSaving || configLoading"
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
            <span class="admin-page-meta-chip">
              <span>{{ t('admin.checkins.rewardRules') }}</span>
              <strong>{{ t('admin.checkins.tierCount', { count: configForm.tiers.length }) }}</strong>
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

            <section class="admin-form-section space-y-4 p-4" data-test="checkin-reward-mode-settings">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('admin.checkins.rewardModeTitle') }}
                  </h4>
                  <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkins.rewardModeHint') }}
                  </p>
                </div>
                <PBadge :tone="effectiveRewardMode === 'consumption_based' ? 'success' : 'neutral'">
                  {{ t(effectiveRewardMode === 'consumption_based' ? 'admin.checkins.consumptionMode' : 'admin.checkins.legacyMode') }}
                </PBadge>
              </div>

              <div>
                <label class="input-label" for="checkin-reward-mode">{{ t('admin.checkins.immediateRewardMode') }}</label>
                <select id="checkin-reward-mode" v-model="configForm.reward_mode" data-test="checkin-reward-mode" class="input">
                  <option value="legacy">{{ t('admin.checkins.legacyMode') }}</option>
                  <option value="consumption_based">{{ t('admin.checkins.consumptionMode') }}</option>
                </select>
              </div>

              <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-200">
                <input
                  v-model="configForm.schedule_enabled"
                  data-test="checkin-schedule-enabled"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
                {{ t('admin.checkins.scheduleRewardMode') }}
              </label>

              <div v-if="configForm.schedule_enabled" class="grid gap-3 sm:grid-cols-2">
                <div>
                  <label class="input-label" for="checkin-scheduled-reward-mode">{{ t('admin.checkins.scheduledRewardMode') }}</label>
                  <select
                    id="checkin-scheduled-reward-mode"
                    v-model="configForm.scheduled_reward_mode"
                    data-test="checkin-scheduled-reward-mode"
                    class="input"
                  >
                    <option value="legacy">{{ t('admin.checkins.legacyMode') }}</option>
                    <option value="consumption_based">{{ t('admin.checkins.consumptionMode') }}</option>
                  </select>
                </div>
                <div>
                  <label class="input-label" for="checkin-scheduled-reward-date">{{ t('admin.checkins.scheduledRewardDate') }}</label>
                  <input
                    id="checkin-scheduled-reward-date"
                    v-model="configForm.scheduled_reward_date"
                    data-test="checkin-scheduled-reward-date"
                    type="date"
                    class="input"
                  />
                </div>
              </div>
            </section>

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

            <div>
              <label class="input-label">{{ t('admin.checkins.minDailyUsageCount') }}</label>
              <input
                v-model.number="configForm.min_daily_usage_count"
                data-test="min-daily-usage-count"
                type="number"
                min="0"
                step="1"
                class="input"
              />
              <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.minDailyUsageCountHint') }}
              </p>
            </div>

            <div class="sm:col-span-2">
              <label class="input-label">{{ t('admin.checkins.minDailyUsageBypassWeekdays') }}</label>
              <div class="mt-2 flex flex-wrap gap-2">
                <label
                  v-for="weekday in weekdays"
                  :key="weekday.value"
                  class="inline-flex cursor-pointer items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200"
                >
                  <input
                    v-model="configForm.min_daily_usage_bypass_weekdays"
                    :data-test="`checkin-bypass-weekday-${weekday.value}`"
                    type="checkbox"
                    :value="weekday.value"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  />
                  {{ t(weekday.label) }}
                </label>
              </div>
              <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkins.minDailyUsageBypassWeekdaysHint') }}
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

            <div class="checkins-summary-strip admin-form-section !space-y-0 px-4 py-3">
              <div class="flex items-center justify-between gap-3 text-sm">
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.checkins.rewardRules') }}</span>
                <span class="font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.checkins.tierCount', { count: configForm.tiers.length }) }}
                </span>
              </div>
              <div class="mt-2 flex items-center justify-between gap-3 text-sm">
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.checkins.streakRules') }}</span>
                <span class="font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.checkins.ruleCount', { count: configForm.streak_rules.length }) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <div class="admin-surface checkins-editor-card">
          <div class="admin-panel-header">
            <div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
              <div>
                <div class="flex items-center gap-3">
                  <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-900/20 dark:text-amber-300">
                    <Icon name="gift" size="sm" />
                  </div>
                  <div>
                    <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                      {{ t('admin.checkins.rewardStrategy') }}
                    </h3>
                    <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                      {{ t('admin.checkins.rewardRulesHint') }}
                    </p>
                  </div>
                </div>
              </div>
              <div
                class="flex flex-wrap items-center gap-2 rounded-lg px-3 py-2 text-xs"
                :class="rewardProbabilityTotalValid ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-200' : 'bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-200'"
              >
                <span class="font-semibold">{{ t('admin.checkins.probabilityTotal', { total: rewardProbabilityTotal.toFixed(2) }) }}</span>
                <span class="text-gray-400 dark:text-dark-500">/</span>
                <span>{{ t('admin.checkins.averageReward', { amount: formatUsd(estimatedAverageReward) }) }}</span>
              </div>
            </div>
          </div>

          <div class="space-y-6 p-5">
            <section>
              <div class="mb-3 flex items-center justify-between gap-3">
                <div>
                  <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('admin.checkins.rewardRules') }}
                  </h4>
                  <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkins.rewardRulesHint') }}
                  </p>
                </div>
                <PButton type="button" size="compact" @click="addRewardTier">
                  <Icon name="plus" size="sm" />
                  {{ t('admin.checkins.addTier') }}
                </PButton>
              </div>

              <div class="checkins-grid-panel">
                <div class="checkins-tier-row checkins-tier-heading">
                  <span>{{ t('admin.checkins.rewardAmountUsd') }}</span>
                  <span>{{ t('admin.checkins.probabilityPercent') }}</span>
                  <span class="text-right">{{ t('admin.checkins.columns.actions') }}</span>
                </div>
                <div
                  v-for="(tier, index) in configForm.tiers"
                  :key="`reward-tier-${index}`"
                  class="checkins-tier-row"
                >
                  <div class="flex items-center gap-2">
                    <span class="hidden min-w-8 text-xs font-semibold text-gray-400 sm:inline">
                      #{{ index + 1 }}
                    </span>
                    <input v-model.number="tier.amount" type="number" min="0.01" step="0.01" class="input h-9" />
                  </div>
                  <input v-model.number="tier.probability" type="number" min="0.01" step="0.01" class="input h-9" />
                  <div class="flex justify-end">
                    <PIconButton
                      icon="trash"
                      data-test="remove-reward-tier"
                      :disabled="configForm.tiers.length <= 1"
                      :label="t('common.delete')"
                      @click="removeRewardTier(index)"
                    />
                  </div>
                </div>
              </div>
            </section>

            <section class="border-t border-gray-100 pt-5 dark:border-dark-700">
              <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div class="min-w-0">
                  <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('admin.checkins.usageRebateTitle') }}
                  </h4>
                  <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkins.usageRebateHint') }}
                  </p>
                </div>
                <label class="inline-flex shrink-0 cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-200">
                  <input
                    v-model="configForm.usage_rebate_enabled"
                    data-test="usage-rebate-enabled"
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  />
                  {{ t('admin.checkins.usageRebateEnabled') }}
                </label>
              </div>

              <div v-if="configForm.usage_rebate_enabled" class="space-y-4">
                <div class="grid gap-3 sm:grid-cols-3">
                  <div>
                    <label class="input-label">{{ t('admin.checkins.usageRebateRate') }}</label>
                    <div class="relative">
                      <input
                        v-model.number="configForm.usage_rebate_rate_percent"
                        data-test="usage-rebate-rate"
                        type="number"
                        min="0.01"
                        max="100"
                        step="0.01"
                        class="input pr-8"
                      />
                      <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-sm font-semibold text-gray-400">%</span>
                    </div>
                  </div>
                  <div>
                    <label class="input-label">{{ t('admin.checkins.usageRebateCap') }}</label>
                    <div class="relative">
                      <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-semibold text-gray-400">$</span>
                      <input
                        v-model.number="configForm.usage_rebate_cap"
                        data-test="usage-rebate-cap"
                        type="number"
                        min="0.01"
                        step="0.01"
                        class="input pl-7"
                      />
                    </div>
                  </div>
                  <div>
                    <label class="input-label">{{ t('admin.checkins.totalRewardCap') }}</label>
                    <div class="relative">
                      <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-semibold text-gray-400">$</span>
                      <input
                        v-model.number="configForm.total_reward_cap"
                        data-test="total-reward-cap"
                        type="number"
                        min="0.01"
                        step="0.01"
                        class="input pl-7"
                      />
                    </div>
                  </div>
                </div>

                <div class="admin-form-section !space-y-0 overflow-hidden">
                  <div class="checkins-rebate-row text-xs font-semibold text-gray-500 dark:text-dark-300">
                    <span>{{ t('admin.checkins.previewUsage') }}</span>
                    <span class="text-right">{{ t('admin.checkins.previewRebate') }}</span>
                    <span class="text-right">{{ t('admin.checkins.previewAverageTotal') }}</span>
                  </div>
                  <div
                    v-for="usage in usagePreviewAmounts"
                    :key="usage"
                    :data-test="`usage-rebate-preview-${usage}`"
                    class="checkins-rebate-row text-sm"
                  >
                    <span class="text-gray-600 dark:text-gray-300">{{ formatUsd(usage) }}</span>
                    <span class="text-right font-medium tabular-nums text-emerald-600 dark:text-emerald-300">{{ formatUsd(previewUsageRebate(usage)) }}</span>
                    <span class="text-right font-semibold tabular-nums text-gray-900 dark:text-white">{{ formatUsd(previewAverageTotal(usage)) }}</span>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkins.previewAverageBase', { amount: formatUsd(estimatedAverageReward) }) }}
                </p>
              </div>
            </section>

            <section class="border-t border-gray-100 pt-5 dark:border-dark-700">
              <div class="mb-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div>
                  <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('admin.checkins.streakMilestones') }}
                  </h4>
                  <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkins.streakRulesHint') }}
                  </p>
                </div>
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

      <CheckinRewardCampaignPanel
        :default-tiers="campaignDefaultTiers"
        :default-tiers-ready="campaignDefaultTiersReady"
        :create-disabled="configLoading || !campaignDefaultTiersReady"
        :default-tiers-loading="configLoading"
      />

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
  CheckinRewardTier,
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
import CheckinRewardCampaignPanel from '@/components/admin/checkin/CheckinRewardCampaignPanel.vue'

const { t } = useI18n()
const appStore = useAppStore()

function normalizedCampaignName(value?: string | null): string {
  return value?.trim() ?? ''
}

const stats = ref<AdminCheckinStats | null>(null)
const config = ref<AdminCheckinConfig | null>(null)
const records = ref<AdminCheckinRecord[]>([])
const blacklist = ref<AdminCheckinBlacklistEntry[]>([])
const userCandidates = ref<AdminUser[]>([])
const selectedBlacklistUser = ref<AdminUser | null>(null)

const statsLoading = ref(false)
const configLoading = ref(false)
const configSaving = ref(false)
const campaignDefaultTiersReady = ref(false)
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
  min_daily_usage_count: 5,
  min_daily_usage_bypass_weekdays: [] as number[],
  whitelistText: '',
  tiers: [] as CheckinRewardTier[],
  streak_enabled: true,
  streak_rules: [] as CheckinStreakRule[],
  streak_reward_end_at: '2027-01-01T00:00',
  usage_rebate_enabled: false,
  usage_rebate_rate_percent: 0,
  usage_rebate_cap: 0,
  total_reward_cap: 0,
  reward_mode: 'legacy' as 'legacy' | 'consumption_based',
  schedule_enabled: false,
  scheduled_reward_mode: 'consumption_based' as 'legacy' | 'consumption_based',
  scheduled_reward_date: '',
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
const usagePreviewAmounts = [0, 10, 20, 50, 100]
const weekdays = [
  { value: 1, label: 'admin.checkins.weekdayMonday' },
  { value: 2, label: 'admin.checkins.weekdayTuesday' },
  { value: 3, label: 'admin.checkins.weekdayWednesday' },
  { value: 4, label: 'admin.checkins.weekdayThursday' },
  { value: 5, label: 'admin.checkins.weekdayFriday' },
  { value: 6, label: 'admin.checkins.weekdaySaturday' },
  { value: 7, label: 'admin.checkins.weekdaySunday' },
]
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
const effectiveRewardMode = computed(() => config.value?.effective_reward_mode ?? configForm.reward_mode)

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

const rewardProbabilityTotal = computed(() => {
  return configForm.tiers.reduce((sum, tier) => sum + safeNumber(tier.probability), 0)
})

const rewardProbabilityTotalValid = computed(() => Math.abs(rewardProbabilityTotal.value - 100) < 0.0001)

const estimatedAverageReward = computed(() => {
  return configForm.tiers.reduce((sum, tier) => {
    return sum + safeNumber(tier.amount) * safeNumber(tier.probability) / 100
  }, 0)
})

const campaignDefaultTiers = computed(() => cloneTiers(configForm.tiers))

function previewUsageRebate(usage: number): number {
  const rawRebate = usage * safeNumber(configForm.usage_rebate_rate_percent) / 100
  return Math.max(0, Math.min(rawRebate, safeNumber(configForm.usage_rebate_cap)))
}

function previewAverageTotal(usage: number): number {
  const uncapped = estimatedAverageReward.value + previewUsageRebate(usage)
  return Math.max(0, Math.min(uncapped, safeNumber(configForm.total_reward_cap)))
}

function formatUsd(value: number): string {
  const amount = Number.isFinite(value) ? value : 0
  return `$${amount.toFixed(2)}`
}

function safeNumber(value: unknown): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

function cloneTiers(tiers: CheckinRewardTier[] | undefined): CheckinRewardTier[] {
  return (tiers || []).map((tier, index) => ({
    amount: safeNumber(tier.amount),
    probability: safeNumber(tier.probability),
    sort_order: index + 1,
  }))
}

function cloneStreakRules(rules: CheckinStreakRule[] | undefined): CheckinStreakRule[] {
  return (rules || []).map((rule) => ({
    day: Math.floor(safeNumber(rule.day)),
    lottery_attempts: Math.max(1, Math.floor(safeNumber(rule.lottery_attempts) || (safeNumber(rule.bonus_amount) > 0 ? 1 : 0))),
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

async function loadConfig() {
  const generation = ++configGeneration
  configLoading.value = true
  campaignDefaultTiersReady.value = false
  try {
    const nextConfig = await adminAPI.checkins.getConfig()
    if (generation !== configGeneration) return
    config.value = nextConfig
    configForm.enabled = nextConfig.enabled
    configForm.min_total_usage_usd = nextConfig.min_total_usage_usd
    configForm.min_total_recharge_usd = nextConfig.min_total_recharge_usd
    configForm.min_daily_usage_count = nextConfig.min_daily_usage_count ?? 5
    configForm.min_daily_usage_bypass_weekdays = [...(nextConfig.min_daily_usage_bypass_weekdays ?? [])]
    configForm.whitelistText = (nextConfig.whitelist ?? []).join('\n')
    configForm.tiers = cloneTiers(nextConfig.tiers)
    configForm.streak_enabled = nextConfig.streak_enabled
    configForm.streak_rules = cloneStreakRules(nextConfig.streak_rules)
    configForm.streak_reward_end_at = streakRewardEndAtInput(nextConfig.streak_reward_end_at)
    configForm.usage_rebate_enabled = nextConfig.usage_rebate_enabled
    configForm.usage_rebate_rate_percent = safeNumber(nextConfig.usage_rebate_rate_percent)
    configForm.usage_rebate_cap = safeNumber(nextConfig.usage_rebate_cap)
    configForm.total_reward_cap = safeNumber(nextConfig.total_reward_cap)
    configForm.reward_mode = nextConfig.reward_mode ?? 'legacy'
    configForm.schedule_enabled = Boolean(nextConfig.scheduled_reward_mode)
    configForm.scheduled_reward_mode = nextConfig.scheduled_reward_mode || 'consumption_based'
    configForm.scheduled_reward_date = nextConfig.scheduled_reward_date || ''
    campaignDefaultTiersReady.value = configForm.tiers.length > 0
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
  if (!Number.isInteger(Number(configForm.min_daily_usage_count)) || configForm.min_daily_usage_count < 0) {
    appStore.showError(t('admin.checkins.invalidMinDailyUsageCount'))
    return
  }
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(configForm.streak_reward_end_at) || !Number.isFinite(parseStreakRewardEndAt(configForm.streak_reward_end_at))) {
    appStore.showError(t('admin.checkins.invalidStreakRewardEndAt'))
    return
  }
  if (configForm.schedule_enabled && !/^\d{4}-\d{2}-\d{2}$/.test(configForm.scheduled_reward_date)) {
    appStore.showError(t('admin.checkins.invalidScheduledRewardDate'))
    return
  }
  const whitelist = configForm.whitelistText
    .split(/[\n,]+/)
    .map((entry) => entry.trim())
    .filter(Boolean)
  if (!validateRewardRules()) return
  if (!validateUsageRebateSettings()) return
  configSaving.value = true
  try {
    config.value = await adminAPI.checkins.updateConfig({
      enabled: configForm.enabled,
      min_total_usage_usd: Number(configForm.min_total_usage_usd),
      min_total_recharge_usd: Number(configForm.min_total_recharge_usd),
      min_daily_usage_count: Number(configForm.min_daily_usage_count),
      min_daily_usage_bypass_weekdays: [...configForm.min_daily_usage_bypass_weekdays].sort((a, b) => a - b),
      whitelist,
      tiers: configForm.tiers.map((tier, index) => ({
        amount: Number(tier.amount),
        probability: Number(tier.probability),
        sort_order: index + 1,
      })),
      streak_enabled: configForm.streak_enabled,
      streak_rules: configForm.streak_rules.map((rule) => ({
        day: Math.floor(Number(rule.day)),
        lottery_attempts: Math.floor(Number(rule.lottery_attempts)),
      })),
      streak_reward_end_at: streakRewardEndAtPayload(configForm.streak_reward_end_at),
      usage_rebate_enabled: configForm.usage_rebate_enabled,
      usage_rebate_rate_percent: Number(configForm.usage_rebate_rate_percent),
      usage_rebate_cap: Number(configForm.usage_rebate_cap),
      total_reward_cap: Number(configForm.total_reward_cap),
      reward_mode: configForm.reward_mode,
      scheduled_reward_mode: configForm.schedule_enabled ? configForm.scheduled_reward_mode : '',
      scheduled_reward_date: configForm.schedule_enabled ? configForm.scheduled_reward_date : '',
      probability_total: rewardProbabilityTotal.value,
      preview: {
        min_reward: 0,
        max_reward: 0,
        average_reward: estimatedAverageReward.value,
      },
    })
    configForm.enabled = config.value.enabled
    configForm.min_total_usage_usd = config.value.min_total_usage_usd
    configForm.min_total_recharge_usd = config.value.min_total_recharge_usd
    configForm.min_daily_usage_count = config.value.min_daily_usage_count ?? configForm.min_daily_usage_count
    configForm.min_daily_usage_bypass_weekdays = [...(config.value.min_daily_usage_bypass_weekdays ?? [])]
    configForm.whitelistText = (config.value.whitelist ?? []).join('\n')
    configForm.tiers = cloneTiers(config.value.tiers)
    campaignDefaultTiersReady.value = configForm.tiers.length > 0
    configForm.streak_enabled = config.value.streak_enabled
    configForm.streak_rules = cloneStreakRules(config.value.streak_rules)
    configForm.streak_reward_end_at = streakRewardEndAtInput(config.value.streak_reward_end_at)
    configForm.usage_rebate_enabled = config.value.usage_rebate_enabled
    configForm.usage_rebate_rate_percent = safeNumber(config.value.usage_rebate_rate_percent)
    configForm.usage_rebate_cap = safeNumber(config.value.usage_rebate_cap)
    configForm.total_reward_cap = safeNumber(config.value.total_reward_cap)
    configForm.reward_mode = config.value.reward_mode ?? configForm.reward_mode
    configForm.schedule_enabled = Boolean(config.value.scheduled_reward_mode)
    configForm.scheduled_reward_mode = config.value.scheduled_reward_mode || 'consumption_based'
    configForm.scheduled_reward_date = config.value.scheduled_reward_date || ''
    appStore.showSuccess(t('admin.checkins.configSaved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkins.failedToSaveConfig')))
  } finally {
    configSaving.value = false
  }
}

function validateRewardRules(): boolean {
  if (configForm.tiers.length === 0) {
    appStore.showError(t('admin.checkins.rewardTierRequired'))
    return false
  }
  if (!rewardProbabilityTotalValid.value) {
    appStore.showError(t('admin.checkins.invalidProbabilityTotal'))
    return false
  }
  const amounts = new Set<string>()
  for (const tier of configForm.tiers) {
    if (safeNumber(tier.amount) <= 0 || safeNumber(tier.probability) <= 0) {
      appStore.showError(t('admin.checkins.invalidRewardTier'))
      return false
    }
    const amountKey = safeNumber(tier.amount).toFixed(2)
    if (amounts.has(amountKey)) {
      appStore.showError(t('admin.checkins.duplicateRewardAmount'))
      return false
    }
    amounts.add(amountKey)
  }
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

function validateUsageRebateSettings(): boolean {
  if (!configForm.usage_rebate_enabled) return true
  const rate = Number(configForm.usage_rebate_rate_percent)
  const rebateCap = Number(configForm.usage_rebate_cap)
  const totalCap = Number(configForm.total_reward_cap)
  if (!Number.isFinite(rate) || rate <= 0 || rate > 100) {
    appStore.showError(t('admin.checkins.invalidUsageRebateRate'))
    return false
  }
  if (!Number.isFinite(rebateCap) || rebateCap <= 0) {
    appStore.showError(t('admin.checkins.invalidUsageRebateCap'))
    return false
  }
  if (!Number.isFinite(totalCap) || totalCap <= 0) {
    appStore.showError(t('admin.checkins.invalidTotalRewardCap'))
    return false
  }
  const minimumTier = Math.min(...configForm.tiers.map((tier) => safeNumber(tier.amount)))
  if (totalCap < minimumTier) {
    appStore.showError(t('admin.checkins.totalRewardCapBelowTier'))
    return false
  }
  return true
}

function addRewardTier() {
  configForm.tiers.push({
    amount: 1,
    probability: 1,
    sort_order: configForm.tiers.length + 1,
  })
}

function removeRewardTier(index: number) {
  configForm.tiers.splice(index, 1)
  configForm.tiers.forEach((tier, idx) => {
    tier.sort_order = idx + 1
  })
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

.checkins-summary-strip,
.checkins-grid-panel {
  min-width: 0;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface);
  box-shadow: none;
}

.checkins-grid-panel {
  overflow: hidden;
}

.checkins-tier-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) var(--p-size-touch-target);
  align-items: center;
  gap: var(--p-space-12);
  padding: var(--p-space-8) var(--p-space-12);
}

.checkins-tier-row + .checkins-tier-row {
  border-top: 1px solid var(--p-color-border-subtle);
}

.checkins-tier-row > *,
.checkins-tier-row input,
.checkins-streak-card input {
  min-width: 0;
}

.checkins-tier-heading {
  color: var(--p-color-text-secondary);
  background: var(--p-color-surface-muted);
  font: var(--p-type-caption);
}

.checkins-rebate-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--p-space-8);
  padding: var(--p-space-8) var(--p-space-12);
  overflow-wrap: anywhere;
}

.checkins-rebate-row:not(:last-child) {
  border-bottom: 1px solid var(--p-color-border-subtle);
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
