<template>
  <header class="app-header-shell theme-crisp sticky top-0 z-50" @keydown.esc="closeCheckinPopover">
    <div class="app-header-ambient" aria-hidden="true"></div>
    <div class="app-header-toolbar">
      <!-- Left: Mobile Menu Toggle + Page Title -->
      <div class="app-header-title-group">
        <button
          @click="toggleMobileSidebar"
          class="app-header-mobile-action app-header-action-navigation btn-ghost btn-icon lg:hidden"
          aria-label="Toggle Menu"
          aria-controls="app-sidebar"
          :aria-expanded="appStore.mobileOpen"
        >
          <Icon name="menu" size="md" />
        </button>

        <div class="app-header-page-title min-w-0">
          <h1 class="truncate text-base font-bold text-slate-950 dark:text-white">
            {{ pageTitle }}
          </h1>
          <p v-if="pageDescription" class="mt-0.5 max-w-xl truncate text-xs text-slate-500 dark:text-dark-400">
            {{ pageDescription }}
          </p>
        </div>
      </div>

      <!-- Right: Announcements + Docs + Language + Subscriptions + Balance + User Dropdown -->
      <div class="app-header-actions">
        <!-- Announcement Bell -->
        <AnnouncementBell v-if="user" />

        <!-- Docs Link -->
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="app-header-doc-link hidden items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-semibold text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-950 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white sm:flex"
          :aria-label="t('nav.docs')"
          :title="t('nav.docs')"
        >
          <Icon name="book" size="sm" />
          <span class="hidden sm:inline">{{ t('nav.docs') }}</span>
        </a>

        <!-- Model Plaza Entry (icon only below sm) -->
        <router-link
          v-if="user && modelPlazaEnabled"
          to="/model-plaza"
          data-test="header-model-plaza-link"
          :aria-label="t('nav.modelPlaza')"
          :title="t('nav.modelPlaza')"
          class="app-header-mobile-action app-header-action-models inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200/80 bg-white/80 text-slate-600 shadow-sm shadow-slate-950/5 ring-1 ring-white/70 transition-colors hover:border-blue-200 hover:bg-blue-50 hover:text-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-white/10 dark:bg-white/[0.04] dark:text-slate-200 dark:ring-white/5 dark:hover:border-blue-400/25 dark:hover:bg-blue-500/10 dark:hover:text-blue-200 sm:h-auto sm:w-auto sm:gap-1.5 sm:px-2.5 sm:py-1.5 sm:text-sm sm:font-medium"
        >
          <Icon name="grid" size="sm" />
          <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
        </router-link>

        <!-- Language Switcher -->
        <div data-test="header-locale-switcher" class="hidden sm:block">
          <LocaleSwitcher />
        </div>

        <!-- Subscription Progress (for users with active subscriptions; not mounted at all when the feature is off) -->
        <SubscriptionProgressMini v-if="user && subscriptionFeatureEnabled" />

        <!-- Balance Display -->
        <div
          v-if="user"
          data-test="header-balance-pill"
          class="app-header-balance-pill group relative hidden sm:flex"
        >
          <svg
            class="h-4 w-4 text-blue-600 dark:text-blue-300"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="1.5"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M2.25 18.75a60.07 60.07 0 0115.797 2.101c.727.198 1.453-.342 1.453-1.096V18.75M3.75 4.5v.75A.75.75 0 013 6h-.75m0 0v-.375c0-.621.504-1.125 1.125-1.125H20.25M2.25 6v9m18-10.5v.75c0 .414.336.75.75.75h.75m-1.5-1.5h.375c.621 0 1.125.504 1.125 1.125v9.75c0 .621-.504 1.125-1.125 1.125h-.375m1.5-1.5H21a.75.75 0 00-.75.75v.75m0 0H3.75m0 0h-.375a1.125 1.125 0 01-1.125-1.125V15m1.5 1.5v-.75A.75.75 0 003 15h-.75M15 10.5a3 3 0 11-6 0 3 3 0 016 0zm3 0h.008v.008H18V10.5zm-12 0h.008v.008H6V10.5z"
            />
          </svg>
          <span class="text-sm font-semibold text-primary-700 dark:text-primary-300">
            {{ formatHeaderMoney(availableBalance) }}
          </span>
          <span
            v-if="frozenBalance > 0"
            class="rounded-full bg-amber-100 px-1.5 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/40 dark:text-amber-200"
          >
            {{ balanceFrozenLabel }}
          </span>
          <button
            type="button"
            data-test="header-balance-refresh"
            class="app-header-balance-refresh h-6 w-6"
            :title="t('common.refreshBalance')"
            :aria-label="t('common.refreshBalance')"
            :aria-busy="balanceRefreshing"
            :disabled="balanceRefreshing"
            @click="refreshBalance"
          >
            <Icon name="refresh" size="xs" aria-hidden="true" :class="{ 'motion-safe:animate-spin': balanceRefreshing }" />
          </button>
          <div
            class="pointer-events-none absolute right-0 top-full mt-2 hidden w-56 rounded-lg border border-gray-200 bg-white p-3 text-xs shadow-lg group-hover:block dark:border-dark-700 dark:bg-dark-800"
          >
            <div class="flex items-center justify-between">
              <span class="text-gray-500 dark:text-dark-400">{{ balanceAvailableText }}</span>
              <span class="font-medium text-gray-900 dark:text-white">{{ formatHeaderMoney(availableBalance) }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-gray-500 dark:text-dark-400">{{ balanceFrozenText }}</span>
              <span class="font-medium text-amber-700 dark:text-amber-200">{{ formatHeaderMoney(frozenBalance) }}</span>
            </div>
            <div class="mt-2 border-t border-gray-100 pt-2 dark:border-dark-700">
              <div class="flex items-center justify-between">
                <span class="text-gray-500 dark:text-dark-400">{{ balanceTotalText }}</span>
                <span class="font-semibold text-gray-900 dark:text-white">{{ formatHeaderMoney(totalBalance) }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Daily Check-in -->
        <div
          v-if="showCheckinButton"
          ref="checkinContainerRef"
          class="group/checkin relative inline-flex"
          @mouseenter="openCheckinPreview"
          @mouseleave="closeCheckinPreview"
          @focusin="openCheckinPreview"
          @focusout="handleCheckinFocusOut"
        >
          <button
            type="button"
            data-test="daily-checkin-button"
            :disabled="checkinButtonDisabled"
            :aria-busy="checkinLoading || checkinSubmitting"
            :title="checkinButtonTitle"
            :aria-label="checkinButtonLabel"
            aria-controls="daily-checkin-popover"
            aria-haspopup="dialog"
            :aria-expanded="checkinPopoverOpen"
            class="app-header-mobile-action app-header-action-checkin inline-flex items-center gap-1.5 rounded-lg border border-amber-200 bg-amber-50 px-2 py-1.5 text-sm font-semibold text-amber-700 shadow-sm shadow-amber-900/5 transition-colors hover:bg-amber-100 disabled:cursor-not-allowed disabled:border-slate-200 disabled:bg-slate-100 disabled:text-slate-400 min-[360px]:px-3 dark:border-amber-500/30 dark:bg-amber-900/20 dark:text-amber-200 dark:hover:bg-amber-900/30 dark:disabled:border-dark-700 dark:disabled:bg-dark-800 dark:disabled:text-dark-400"
            @click.stop="handleCheckinButton"
          >
            <Icon
              :name="checkinStatus?.checked_in ? 'check' : 'gift'"
              size="sm"
              :class="checkinSubmitting ? 'animate-pulse' : ''"
            />
            <span data-test="daily-checkin-label" class="hidden sm:inline-grid">
              <span class="col-start-1 row-start-1">{{ checkinButtonLabel }}</span>
              <span
                v-for="state in ['action', 'checked', 'unavailable', 'loading']"
                :key="state"
                class="invisible col-start-1 row-start-1"
                aria-hidden="true"
              >{{ t(`checkin.${state}`) }}</span>
            </span>
          </button>

          <Teleport to="body">
            <button
              v-if="checkinPopoverOpen && isMobileCheckinPopover"
              data-test="daily-checkin-backdrop"
              class="fixed inset-0 z-[100000019] bg-slate-950/35 backdrop-blur-[2px]"
              :aria-label="t('common.close')"
              @click="closeCheckinPopover"
            />
          </Teleport>
          <Teleport to="body" :disabled="!isMobileCheckinPopover">
            <Transition name="checkin-popover">
              <div
                v-show="checkinPopoverOpen"
                id="daily-checkin-popover"
                class="brand-floating-panel daily-checkin-popover overflow-hidden text-left"
                :class="
                  isMobileCheckinPopover
                    ? 'fixed inset-x-2 bottom-2 z-[100000020] mb-[env(safe-area-inset-bottom)] max-h-[calc(100dvh-1rem-env(safe-area-inset-top)-env(safe-area-inset-bottom))] rounded-2xl'
                    : 'absolute right-0 top-full z-50 mt-3 w-[25rem] max-w-[calc(100vw-1rem)]'
                "
                role="dialog"
                :aria-hidden="!checkinPopoverOpen"
                data-test="daily-checkin-popover"
          >
            <div class="brand-floating-header daily-checkin-popover-header px-6 py-5">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <div class="mb-3 flex items-center gap-3">
                    <div class="brand-floating-icon h-10 w-10 rounded-2xl">
                      <Icon :name="checkinStatus?.checked_in ? 'check' : 'gift'" size="sm" />
                    </div>
                    <div class="min-w-0">
                      <h3 class="text-sm font-semibold text-slate-950 dark:text-white">
                        {{ t('checkin.cardTitle') }}
                      </h3>
                      <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        {{ checkinStatus?.checked_in ? t('checkin.cardCheckedHint') : t('checkin.cardHint') }}
                      </p>
                    </div>
                  </div>
                </div>
                <span
                  v-if="checkinStatus?.checked_in && displayRewardAmount > 0"
                  class="brand-floating-chip shrink-0 bg-emerald-50/80 text-emerald-700 dark:bg-emerald-500/14 dark:text-emerald-200"
                >
                  +{{ formatUsd(displayRewardAmount) }}
                </span>
                <button v-if="isMobileCheckinPopover" type="button" class="grid h-9 w-9 shrink-0 place-items-center rounded-xl text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800" :aria-label="t('common.close')" @click="closeCheckinPopover">
                  <Icon name="x" size="sm" />
                </button>
              </div>
            </div>

            <div class="daily-checkin-popover-body p-4">
              <div class="grid grid-cols-2 gap-3">
                <div class="brand-floating-card">
                  <p class="text-xs text-slate-500 dark:text-slate-400">{{ t('checkin.currentStreak') }}</p>
                  <p class="mt-1 text-lg font-semibold text-slate-950 dark:text-white">
                    {{ t('checkin.days', { count: checkinStatus?.current_streak || 0 }) }}
                  </p>
                </div>
                <div class="brand-floating-card">
                  <p class="text-xs text-slate-500 dark:text-slate-400">{{ t('checkin.lifetimeDays') }}</p>
                  <p class="mt-1 text-lg font-semibold text-slate-950 dark:text-white">
                    {{ t('checkin.days', { count: checkinStatus?.lifetime_checkin_days || 0 }) }}
                  </p>
                </div>
              </div>

              <div class="brand-floating-card mt-3" data-test="daily-checkin-eligibility">
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-xs font-semibold text-slate-700 dark:text-slate-200">
                      {{ t('checkin.cumulativeEligibilityTitle') }}
                    </p>
                    <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                      {{ eligibilityMessage }}
                    </p>
                  </div>
                  <span
                    class="brand-floating-chip shrink-0 px-2.5 py-1 text-[11px]"
                    :class="cumulativeEligibilitySatisfied
                      ? 'bg-emerald-50/85 text-emerald-700 dark:bg-emerald-500/14 dark:text-emerald-200'
                      : 'bg-amber-50/85 text-amber-700 dark:bg-amber-500/14 dark:text-amber-200'"
                  >
                    {{ cumulativeEligibilitySatisfied ? t('checkin.eligibilityReadyBadge') : t('checkin.eligibilityPendingBadge') }}
                  </span>
                </div>
                <div v-if="eligibilityCriteria.length > 0" class="mt-3 space-y-3" data-test="daily-checkin-cumulative-criteria">
                  <div v-for="criterion in eligibilityCriteria" :key="criterion.key">
                    <div class="mb-1.5 flex items-center justify-between gap-3 text-[11px]">
                      <span class="font-medium text-slate-600 dark:text-slate-300">
                        {{ criterion.label }}
                      </span>
                      <span class="shrink-0 text-slate-500 dark:text-slate-400">
                        {{ t('checkin.criterionProgress', { current: formatUsd(criterion.current), min: formatUsd(criterion.min) }) }}
                      </span>
                    </div>
                    <div
                      class="checkin-progress-track"
                      :aria-label="criterion.label"
                    >
                      <div
                        class="checkin-progress-fill"
                        :data-test="`daily-checkin-${criterion.key}-progress`"
                        :style="{ width: `${criterion.percent}%` }"
                      >
                        <span class="checkin-progress-sheen" aria-hidden="true" />
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <div
                v-if="checkinMinDailyUsageCount > 0"
                class="brand-floating-card mt-3"
                data-test="daily-checkin-daily-usage"
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-xs font-semibold text-slate-700 dark:text-slate-200">
                      {{ t('checkin.dailyUsageSectionTitle') }}
                    </p>
                    <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                      {{ dailyUsageMessage }}
                    </p>
                  </div>
                  <span
                    class="brand-floating-chip shrink-0 px-2.5 py-1 text-[11px]"
                    :class="dailyUsageQualified
                      ? 'bg-emerald-50/85 text-emerald-700 dark:bg-emerald-500/14 dark:text-emerald-200'
                      : 'bg-amber-50/85 text-amber-700 dark:bg-amber-500/14 dark:text-amber-200'"
                  >
                    {{ dailyUsageQualified ? t('checkin.eligibilityReadyBadge') : t('checkin.eligibilityPendingBadge') }}
                  </span>
                </div>
                <div v-if="!checkinStatus?.whitelist_exempt && !checkinStatus?.daily_usage_count_exempt" class="mt-3">
                  <div class="mb-1.5 flex items-center justify-between gap-3 text-[11px]">
                    <span class="font-medium text-slate-600 dark:text-slate-300">
                      {{ t('checkin.dailyUsageCriterion') }}
                    </span>
                    <span class="shrink-0 text-slate-500 dark:text-slate-400">
                      {{ t('checkin.countCriterionProgress', { current: checkinTodayUsageCount, min: checkinMinDailyUsageCount }) }}
                    </span>
                  </div>
                  <div class="checkin-progress-track" :aria-label="t('checkin.dailyUsageCriterion')">
                    <div
                      class="checkin-progress-fill"
                      data-test="daily-checkin-count-progress"
                      :style="{ width: `${dailyUsageProgressPercent}%` }"
                    >
                      <span class="checkin-progress-sheen" aria-hidden="true" />
                    </div>
                  </div>
                </div>
              </div>

              <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
                <p class="text-xs font-semibold text-slate-700 dark:text-slate-200">
                  {{ t('checkin.rewardBreakdown') }}
                </p>
                <span
                  v-if="checkinRewardCampaignName"
                  data-test="checkin-reward-campaign"
                  class="brand-floating-chip min-w-0 max-w-full whitespace-normal break-words border border-cyan-200/80 bg-cyan-50/90 px-2.5 py-1 text-left text-[11px] font-semibold leading-4 text-cyan-800 [overflow-wrap:anywhere] focus:outline-none focus-visible:ring-2 focus-visible:ring-cyan-500/40 dark:border-cyan-400/25 dark:bg-cyan-400/10 dark:text-cyan-100 dark:focus-visible:ring-cyan-300/50"
                  :title="t('checkin.rewardCampaignLabel', { name: checkinRewardCampaignName })"
                  :aria-label="t('checkin.rewardCampaignLabel', { name: checkinRewardCampaignName })"
                  role="note"
                  tabindex="0"
                >
                  {{ checkinRewardCampaignName }}
                </span>
              </div>

              <dl class="brand-floating-card mt-2 grid grid-cols-[minmax(0,1fr),auto] gap-x-3 gap-y-2 px-3 py-3 text-xs">
                <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.baseReward') }}</dt>
                <dd data-test="checkin-base-reward" class="shrink-0 text-right font-semibold tabular-nums text-slate-900 dark:text-white">{{ baseRewardLabel }}</dd>

                <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.previousDayUsage') }}</dt>
                <dd data-test="checkin-previous-day-usage" class="shrink-0 text-right font-semibold tabular-nums text-slate-900 dark:text-white">{{ formatUsd(checkinStatus?.previous_day_usage_amount) }}</dd>

                <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">
                  {{ checkinStatus?.checked_in ? t('checkin.usageRebate') : t('checkin.estimatedUsageRebate') }}
                </dt>
                <dd data-test="checkin-usage-rebate" class="shrink-0 text-right font-semibold tabular-nums text-emerald-600 dark:text-emerald-300">{{ formatUsd(displayUsageRebate) }}</dd>

                <template v-if="displayStreakBonus > 0">
                  <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.streakBonus') }}</dt>
                  <dd data-test="checkin-streak-bonus" class="shrink-0 text-right font-semibold tabular-nums text-slate-900 dark:text-white">{{ formatUsd(displayStreakBonus) }}</dd>
                </template>

                <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.lotteryAttempts') }}</dt>
                <dd data-test="checkin-lottery-attempts" class="shrink-0 text-right font-semibold tabular-nums text-slate-900 dark:text-white">
                  {{ lotteryAttemptsLabel }}
                  <span v-if="checkinStatus?.checked_in && displayLotteryAttempts <= 0" class="sr-only">{{ t('checkin.noLotteryAttemptsToday') }}</span>
                </dd>

                <template v-if="checkinStatus?.checked_in">
                  <dt class="min-w-0 break-words border-t border-slate-100 pt-2 font-semibold text-slate-700 dark:border-white/10 dark:text-slate-200">{{ t('checkin.creditedToday') }}</dt>
                  <dd data-test="checkin-total-reward" class="shrink-0 border-t border-slate-100 pt-2 text-right font-bold tabular-nums text-emerald-600 dark:border-white/10 dark:text-emerald-300">{{ formatUsd(displayRewardAmount) }}</dd>
                </template>
              </dl>

              <div class="brand-floating-card mt-3 border-blue-100/80 bg-[linear-gradient(135deg,rgba(239,246,255,0.96),rgba(250,245,255,0.9))] px-3 py-2 text-xs text-blue-700 dark:border-blue-400/14 dark:bg-[linear-gradient(135deg,rgba(37,99,235,0.18),rgba(124,58,237,0.12))] dark:text-blue-200">
                <p class="font-semibold">{{ t('checkin.streakLotteryTitle') }}</p>
                <p class="mt-1">
                  {{ nextStreakLotteryMessage }}
                </p>
              </div>

              <div v-if="recentCheckinRecords.length > 0" class="mt-4 space-y-2">
                <p class="text-xs font-medium text-slate-500 dark:text-slate-400">
                  {{ t('checkin.recentRecords') }}
                </p>
                <div
                  v-for="record in recentCheckinRecords"
                  :key="record.id"
                  class="brand-floating-card px-3 py-2 text-xs"
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                    <p class="font-semibold text-slate-800 dark:text-slate-100">{{ record.checkin_date }}</p>
                    <p class="text-slate-500 dark:text-slate-400">
                      {{ t('checkin.streakDay', { day: record.streak_day || 1 }) }}
                    </p>
                    <span
                      v-if="normalizedCampaignName(record.reward_campaign_name)"
                      data-test="recent-checkin-reward-campaign"
                      class="mt-1 inline-flex min-w-0 max-w-full whitespace-normal break-words rounded-full border border-cyan-200/80 bg-cyan-50/90 px-2 py-0.5 text-left text-[10px] font-semibold leading-4 text-cyan-800 [overflow-wrap:anywhere] focus:outline-none focus-visible:ring-2 focus-visible:ring-cyan-500/40 dark:border-cyan-400/25 dark:bg-cyan-400/10 dark:text-cyan-100 dark:focus-visible:ring-cyan-300/50"
                      :title="t('checkin.rewardCampaignLabel', { name: normalizedCampaignName(record.reward_campaign_name) })"
                      :aria-label="t('checkin.rewardCampaignLabel', { name: normalizedCampaignName(record.reward_campaign_name) })"
                      role="note"
                      tabindex="0"
                    >
                      {{ normalizedCampaignName(record.reward_campaign_name) }}
                    </span>
                    </div>
                    <span data-test="recent-checkin-total" class="shrink-0 font-semibold tabular-nums text-emerald-600 dark:text-emerald-300">
                      +{{ formatUsd(record.total_reward_amount ?? record.reward_amount ?? 0) }}
                    </span>
                  </div>
                  <dl class="mt-2 grid grid-cols-[minmax(0,1fr),auto] gap-x-3 gap-y-1 border-t border-slate-100 pt-2 text-[11px] dark:border-white/10">
                    <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.baseReward') }}</dt>
                    <dd class="shrink-0 tabular-nums text-slate-700 dark:text-slate-200">{{ formatUsd(record.base_reward_amount) }}</dd>
                    <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.previousDayUsage') }}</dt>
                    <dd data-test="recent-checkin-previous-day-usage" class="shrink-0 tabular-nums text-slate-700 dark:text-slate-200">{{ formatUsd(record.previous_day_usage_amount) }}</dd>
                    <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.usageRebate') }}</dt>
                    <dd data-test="recent-checkin-usage-rebate" class="shrink-0 tabular-nums text-slate-700 dark:text-slate-200">{{ formatUsd(record.usage_rebate_amount) }}</dd>
                    <template v-if="(record.lottery_attempts_reward || 0) > 0">
                      <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.lotteryAttempts') }}</dt>
                      <dd class="shrink-0 tabular-nums text-violet-600 dark:text-violet-300">{{ record.lottery_attempts_reward }}</dd>
                    </template>
                    <template v-if="record.bonus_reward_amount > 0">
                      <dt class="min-w-0 break-words text-slate-500 dark:text-slate-400">{{ t('checkin.legacyStreakBonus') }}</dt>
                      <dd class="shrink-0 tabular-nums text-slate-700 dark:text-slate-200">{{ formatUsd(record.bonus_reward_amount) }}</dd>
                    </template>
                  </dl>
                </div>
              </div>
            </div>
              </div>
            </Transition>
          </Teleport>
        </div>

        <!-- User Dropdown -->
        <div v-if="user" class="relative z-[60] shrink-0" ref="dropdownRef">
          <button
            @click="toggleDropdown"
            class="app-header-mobile-action app-header-user-trigger group flex items-center gap-2 rounded-xl border border-transparent p-1.5 transition-all duration-200 hover:border-blue-200/70 hover:bg-blue-50/80 hover:shadow-sm hover:shadow-blue-600/10 focus:outline-none focus:ring-2 focus:ring-blue-500/25 dark:hover:border-blue-400/20 dark:hover:bg-blue-500/10"
            aria-label="User Menu"
            aria-haspopup="menu"
            :aria-expanded="dropdownOpen"
          >
            <div
              data-test="header-user-avatar"
              class="app-header-user-avatar flex h-8 w-8 items-center justify-center overflow-hidden rounded-xl bg-[linear-gradient(135deg,#2563eb,#3b82f6,#06b6d4)] text-sm font-semibold text-white shadow-sm shadow-blue-600/25 ring-1 ring-blue-300/40"
            >
              <img
                v-if="avatarUrl"
                :src="avatarUrl"
                :alt="displayName"
                class="h-full w-full object-cover"
              >
              <DefaultUserAvatar v-else size="sm" />
            </div>
            <div class="app-header-user-info hidden text-left lg:block">
              <div class="max-w-28 truncate text-sm font-semibold text-slate-950 dark:text-white">
                {{ displayName }}
              </div>
              <div class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.users.roles.' + user.role) }}
              </div>
            </div>
            <Icon
              name="chevronDown"
              size="sm"
              class="hidden text-slate-400 transition-transform duration-200 group-hover:text-blue-500 lg:block"
              :class="{ 'rotate-180 text-blue-500': dropdownOpen }"
            />
          </button>

          <!-- Dropdown Menu -->
          <transition name="dropdown">
            <div
              v-if="dropdownOpen"
              class="profile-menu absolute right-0 z-[70] mt-3 w-[19rem] max-w-[calc(100vw-1.5rem)]"
              role="menu"
            >
              <!-- User Info -->
              <div class="profile-menu-identity">
                <div class="profile-menu-avatar flex h-9 w-9 items-center justify-center overflow-hidden rounded-xl bg-[linear-gradient(135deg,#2563eb,#3b82f6,#06b6d4)] text-sm font-bold text-white shadow-sm shadow-blue-600/20 ring-1 ring-white/70 dark:ring-white/10">
                  <img
                    v-if="avatarUrl"
                    :src="avatarUrl"
                    :alt="displayName"
                    class="h-full w-full object-cover"
                  >
                  <DefaultUserAvatar v-else size="md" />
                </div>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-semibold text-slate-950 dark:text-white">
                    {{ displayName }}
                  </div>
                  <div class="mt-0.5 truncate text-xs text-slate-500 dark:text-slate-400">{{ user.email }}</div>
                </div>
              </div>

              <!-- Balance (mobile only) -->
              <div class="profile-menu-section sm:hidden">
                <div class="flex items-center justify-between gap-2 rounded-lg border border-blue-100/80 bg-blue-50/70 px-2.5 py-1.5 dark:border-blue-400/15 dark:bg-blue-500/10">
                  <div>
                    <div class="text-xs font-medium text-slate-500 dark:text-slate-400">
                      {{ t('common.balance') }}
                    </div>
                    <div class="mt-0.5 text-base font-semibold text-blue-700 dark:text-blue-200">
                      {{ formatHeaderMoney(availableBalance) }}
                    </div>
                    <div v-if="frozenBalance > 0" class="mt-1 text-xs text-amber-600 dark:text-amber-300">
                      {{ balanceFrozenText }} {{ formatHeaderMoney(frozenBalance) }}
                    </div>
                  </div>
                  <button
                    type="button"
                    class="app-header-balance-refresh h-11 w-11"
                    :title="t('common.refreshBalance')"
                    :aria-label="t('common.refreshBalance')"
                    :aria-busy="balanceRefreshing"
                    :disabled="balanceRefreshing"
                    @click="refreshBalance"
                  >
                    <Icon name="refresh" size="sm" aria-hidden="true" :class="{ 'motion-safe:animate-spin': balanceRefreshing }" />
                  </button>
                </div>
              </div>

              <div class="profile-menu-section">
                <router-link to="/profile" @click="closeDropdown" class="profile-menu-item" role="menuitem">
                  <span class="profile-menu-icon">
                    <Icon name="user" size="sm" />
                  </span>
                  <span>{{ t('nav.profile') }}</span>
                </router-link>

                <router-link to="/keys" @click="closeDropdown" class="profile-menu-item" role="menuitem">
                  <span class="profile-menu-icon">
                    <Icon name="key" size="sm" />
                  </span>
                  <span>{{ t('nav.apiKeys') }}</span>
                </router-link>

                <a
                  v-if="authStore.isAdmin"
                  href="https://github.com/Wei-Shaw/sub2api"
                  target="_blank"
                  rel="noopener noreferrer"
                  @click="closeDropdown"
                  class="profile-menu-item"
                  role="menuitem"
                >
                  <span class="profile-menu-icon">
                    <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                      <path
                        fill-rule="evenodd"
                        clip-rule="evenodd"
                        d="M12 2C6.477 2 2 6.477 2 12c0 4.42 2.865 8.17 6.839 9.49.5.092.682-.217.682-.482 0-.237-.008-.866-.013-1.7-2.782.604-3.369-1.34-3.369-1.34-.454-1.156-1.11-1.464-1.11-1.464-.908-.62.069-.608.069-.608 1.003.07 1.531 1.03 1.531 1.03.892 1.529 2.341 1.087 2.91.831.092-.646.35-1.086.636-1.336-2.22-.253-4.555-1.11-4.555-4.943 0-1.091.39-1.984 1.029-2.683-.103-.253-.446-1.27.098-2.647 0 0 .84-.269 2.75 1.025A9.578 9.578 0 0112 6.836c.85.004 1.705.114 2.504.336 1.909-1.294 2.747-1.025 2.747-1.025.546 1.377.203 2.394.1 2.647.64.699 1.028 1.592 1.028 2.683 0 3.842-2.339 4.687-4.566 4.935.359.309.678.919.678 1.852 0 1.336-.012 2.415-.012 2.743 0 .267.18.578.688.48C19.138 20.167 22 16.418 22 12c0-5.523-4.477-10-10-10z"
                      />
                    </svg>
                  </span>
                  <span>{{ t('nav.github') }}</span>
                </a>

              </div>

              <!-- Contact Support (only show if configured) -->
              <div
                v-if="contactInfo"
                class="profile-menu-section"
              >
                <div class="profile-menu-contact-card">
                  <div class="profile-menu-contact-row">
                    <svg
                      class="h-4 w-4 flex-shrink-0 text-blue-500 dark:text-blue-300"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="1.5"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M20.25 8.511c.884.284 1.5 1.128 1.5 2.097v4.286c0 1.136-.847 2.1-1.98 2.193-.34.027-.68.052-1.02.072v3.091l-3-3c-1.354 0-2.694-.055-4.02-.163a2.115 2.115 0 01-.825-.242m9.345-8.334a2.126 2.126 0 00-.476-.095 48.64 48.64 0 00-8.048 0c-1.131.094-1.976 1.057-1.976 2.192v4.286c0 .837.46 1.58 1.155 1.951m9.345-8.334V6.637c0-1.621-1.152-3.026-2.76-3.235A48.455 48.455 0 0011.25 3c-2.115 0-4.198.137-6.24.402-1.608.209-2.76 1.614-2.76 3.235v6.226c0 1.621 1.152 3.026 2.76 3.235.577.075 1.157.14 1.74.194V21l4.155-4.155"
                      />
                    </svg>
                    <span class="shrink-0 font-medium">{{ t('common.contactSupport') }}</span>
                    <span class="profile-menu-contact-value">{{ contactInfo }}</span>
                  </div>
                </div>
              </div>

              <div v-if="showOnboardingButton" class="profile-menu-section">
                <button @click="handleReplayGuide" class="profile-menu-item w-full" role="menuitem">
                  <span class="profile-menu-icon">
                    <Icon name="questionCircle" size="sm" />
                  </span>
                  <span>{{ $t('onboarding.restartTour') }}</span>
                </button>
              </div>

              <div class="profile-menu-section">
                <button
                  @click="handleLogout"
                  class="profile-menu-item profile-menu-item-danger w-full"
                  role="menuitem"
                >
                  <span class="profile-menu-icon profile-menu-icon-danger">
                    <Icon name="login" size="sm" />
                  </span>
                  <span>{{ t('nav.logout') }}</span>
                </button>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { getCheckinStatus, submitCheckin, type CheckinStatus } from '@/api/checkin'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import DefaultUserAvatar from '@/components/common/DefaultUserAvatar.vue'
import Icon from '@/components/icons/Icon.vue'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const onboardingStore = useOnboardingStore()

const user = computed(() => authStore.user)
const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const checkinStatus = ref<CheckinStatus | null>(null)
const checkinLoading = ref(false)
const checkinSubmitting = ref(false)
const checkinPopoverPinned = ref(false)
const checkinPopoverPreview = ref(false)
const isMobileCheckinPopover = ref(typeof window !== 'undefined' && isMobileCheckinViewport())
const checkinPopoverOpen = computed(() => checkinPopoverPinned.value || checkinPopoverPreview.value)
const checkinContainerRef = ref<HTMLElement | null>(null)
let checkinStatusRequest = 0
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() => t('common.availableBalance') === 'common.availableBalance' ? '可用余额' : t('common.availableBalance'))
const balanceFrozenText = computed(() => t('common.frozenBalance') === 'common.frozenBalance' ? '冻结金额' : t('common.frozenBalance'))
const balanceTotalText = computed(() => t('common.totalBalance') === 'common.totalBalance' ? '总余额' : t('common.totalBalance'))
const balanceFrozenLabel = computed(() => `${balanceFrozenText.value} ${formatHeaderMoney(frozenBalance.value)}`)
const balanceRefreshing = ref(false)

async function refreshBalance(): Promise<void> {
  if (balanceRefreshing.value) return
  balanceRefreshing.value = true
  try {
    await authStore.refreshUser()
  } catch {
    appStore.showError(t('common.refreshBalanceFailed'))
  } finally {
    balanceRefreshing.value = false
  }
}

const showCheckinButton = computed(() => {
  return Boolean(
    user.value &&
    (checkinLoading.value || (checkinStatus.value?.enabled && !checkinStatus.value.blacklisted))
  )
})

const checkinButtonDisabled = computed(() => {
  return !checkinStatus.value || checkinLoading.value || checkinSubmitting.value
})

const checkinCanSubmit = computed(() => {
  const status = checkinStatus.value
  return Boolean(status?.enabled && !status.blacklisted && !status.checked_in && status.eligible !== false)
})

const checkinButtonLabel = computed(() => {
  if (checkinSubmitting.value || checkinLoading.value) return t('checkin.loading')
  if (checkinStatus.value?.checked_in) return t('checkin.checked')
  if (checkinStatus.value?.eligible === false) return t('checkin.unavailable')
  return t('checkin.action')
})

const checkinButtonTitle = computed(() => {
  const status = checkinStatus.value
  if (!status) return checkinButtonLabel.value
  if (
    status.eligible === false &&
    ['insufficient_spend', 'insufficient_usage_or_recharge', 'insufficient_daily_usage'].includes(status.ineligible_reason ?? '')
  ) {
    return eligibilityMessage.value
  }
  return checkinButtonLabel.value
})

const displayRewardAmount = computed(() => {
  const status = checkinStatus.value
  return Number(status?.total_reward_amount ?? status?.reward_amount ?? 0)
})

const checkinMinSpend = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.min_total_usage_usd ?? 0))
})

const checkinCurrentSpend = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.total_usage_usd ?? 0))
})

const checkinMinRecharge = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.min_total_recharge_usd ?? 0))
})

const checkinCurrentRecharge = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.total_recharge_usd ?? 0))
})

const checkinMinDailyUsageCount = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.min_daily_usage_count ?? 0))
})

const checkinTodayUsageCount = computed(() => {
  return Math.max(0, Number(checkinStatus.value?.today_usage_count ?? 0))
})

const eligibilityCriteria = computed(() => {
  if (checkinStatus.value?.whitelist_exempt) return []

  const criteria: Array<{
    key: 'usage' | 'recharge'
    label: string
    min: number
    current: number
    percent: number
  }> = []
  if (checkinMinSpend.value > 0) {
    criteria.push({
      key: 'usage',
      label: t('checkin.usageCriterion'),
      min: checkinMinSpend.value,
      current: checkinCurrentSpend.value,
      percent: Math.min(100, (checkinCurrentSpend.value / checkinMinSpend.value) * 100),
    })
  }
  if (checkinMinRecharge.value > 0) {
    criteria.push({
      key: 'recharge',
      label: t('checkin.rechargeCriterion'),
      min: checkinMinRecharge.value,
      current: checkinCurrentRecharge.value,
      percent: Math.min(100, (checkinCurrentRecharge.value / checkinMinRecharge.value) * 100),
    })
  }
  return criteria
})

const cumulativeEligibilitySatisfied = computed(() => {
  if (checkinStatus.value?.whitelist_exempt) return true
  const usageEnabled = checkinMinSpend.value > 0
  const rechargeEnabled = checkinMinRecharge.value > 0
  if (!usageEnabled && !rechargeEnabled) return true
  return (usageEnabled && checkinCurrentSpend.value >= checkinMinSpend.value) ||
    (rechargeEnabled && checkinCurrentRecharge.value >= checkinMinRecharge.value)
})

const dailyUsageQualified = computed(() => Boolean(
  checkinStatus.value?.whitelist_exempt ||
  checkinStatus.value?.daily_usage_count_exempt ||
  checkinTodayUsageCount.value >= checkinMinDailyUsageCount.value
))

const dailyUsageProgressPercent = computed(() => {
  if (checkinMinDailyUsageCount.value <= 0) return 0
  return Math.min(100, (checkinTodayUsageCount.value / checkinMinDailyUsageCount.value) * 100)
})

const dailyUsageMessage = computed(() => {
  if (checkinStatus.value?.whitelist_exempt) return t('checkin.whitelistExempt')
  if (checkinStatus.value?.daily_usage_count_exempt) return t('checkin.dailyUsageWeekdayExempt')
  if (checkinTodayUsageCount.value < checkinMinDailyUsageCount.value) {
    return t('checkin.dailyUsagePending', {
      min: checkinMinDailyUsageCount.value,
      current: checkinTodayUsageCount.value,
    })
  }
  return t('checkin.dailyUsageSatisfied', { count: checkinTodayUsageCount.value })
})

const eligibilityMessage = computed(() => {
  if (checkinStatus.value?.whitelist_exempt) return t('checkin.whitelistExempt')
  const usageEnabled = checkinMinSpend.value > 0
  const rechargeEnabled = checkinMinRecharge.value > 0
  if (!usageEnabled && !rechargeEnabled) {
    return t('checkin.eligibilityNoThreshold')
  }
  if (usageEnabled && rechargeEnabled) {
    return !cumulativeEligibilitySatisfied.value
      ? t('checkin.eligibilityEitherPending')
      : t('checkin.eligibilityEitherSatisfied')
  }
  if (usageEnabled) {
    const params = {
      min: formatUsd(checkinMinSpend.value),
      current: formatUsd(checkinCurrentSpend.value),
    }
    return !cumulativeEligibilitySatisfied.value
      ? t('checkin.eligibilityPending', params)
      : t('checkin.eligibilitySatisfied', params)
  }
  const params = {
    min: formatUsd(checkinMinRecharge.value),
    current: formatUsd(checkinCurrentRecharge.value),
  }
  return !cumulativeEligibilitySatisfied.value
    ? t('checkin.eligibilityRechargePending', params)
    : t('checkin.eligibilityRechargeSatisfied', params)
})

const baseRewardLabel = computed(() => {
  const status = checkinStatus.value
  const amount = Number(status?.base_reward_amount ?? status?.reward_amount ?? 0)
  if (!status?.checked_in || amount <= 0) {
    return t('checkin.randomReward')
  }
  return formatUsd(amount)
})

const displayUsageRebate = computed(() => {
  const status = checkinStatus.value
  if (status?.checked_in) return Number(status.usage_rebate_amount ?? 0)
  return Number(status?.estimated_usage_rebate ?? 0)
})

const displayStreakBonus = computed(() => Math.max(0, Number(checkinStatus.value?.bonus_reward_amount ?? 0)))

const displayLotteryAttempts = computed(() => Math.max(0, Number(checkinStatus.value?.lottery_attempts_reward ?? 0)))

const lotteryAttemptsLabel = computed(() => {
  const status = checkinStatus.value
  if (!status?.checked_in) {
    return t('checkin.lotteryAttemptsWhenReached')
  }
  return String(displayLotteryAttempts.value)
})

const nextStreakLotteryMessage = computed(() => {
  const rule = checkinStatus.value?.next_streak_rule
  if (!rule) {
    return t('checkin.noUpcomingStreakLottery')
  }
  return t('checkin.nextStreakLottery', {
    day: rule.day,
    count: rule.lottery_attempts,
  })
})

const recentCheckinRecords = computed(() => {
  return checkinStatus.value?.recent_records?.slice(0, 3) ?? []
})

function normalizedCampaignName(value?: string | null): string {
  return value?.trim() ?? ''
}

const checkinRewardCampaignName = computed(() => {
  return normalizedCampaignName(checkinStatus.value?.reward_campaign_name)
})

// Only show the onboarding replay button for admins in standard mode.
const showOnboardingButton = computed(() => {
  return !authStore.isSimpleMode && user.value?.role === 'admin'
})

const displayName = computed(() => {
  if (!user.value) return ''
  return user.value.username || user.value.email?.split('@')[0] || ''
})

// 订阅功能关闭时不挂载顶栏订阅徽章（组件 onMounted 会拉取订阅接口）。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

// /purchase 的标题/描述随站点计费模式切换，与 document.title 共用同一解析。
const routeMetaKeys = computed(() => resolveRouteMetaKeys(route, {
  billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
}))

const pageTitle = computed(() => {
  // For custom pages, use the menu item's label instead of generic "鑷畾涔夐〉闈?
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})

const pageDescription = computed(() => {
  const descKey = routeMetaKeys.value.descriptionKey
  if (descKey) {
    return t(descKey)
  }
  return (route.meta.description as string) || ''
})

function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    // Ignore logout errors - still redirect to login
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

async function loadCheckinStatus() {
  if (!user.value) {
    checkinStatus.value = null
    return
  }

  const requestId = ++checkinStatusRequest
  checkinLoading.value = true
  try {
    const status = await getCheckinStatus()
    if (requestId === checkinStatusRequest) {
      checkinStatus.value = status
    }
  } catch (error) {
    if (requestId === checkinStatusRequest) {
      checkinStatus.value = null
    }
    console.error('Failed to load check-in status:', error)
  } finally {
    if (requestId === checkinStatusRequest) {
      checkinLoading.value = false
    }
  }
}

async function handleCheckin() {
  if (!user.value || checkinButtonDisabled.value || !checkinCanSubmit.value) return

  checkinSubmitting.value = true
  try {
    const result = await submitCheckin()
    checkinStatus.value = result
    if (authStore.user && Number.isFinite(result.balance_after)) {
      authStore.user = {
        ...authStore.user,
        balance: result.balance_after
      }
    }
    const creditedAmount = result.total_reward_amount ?? result.reward_amount ?? 0
    appStore.showSuccess(t('checkin.success', { amount: creditedAmount.toFixed(2) }))
    await authStore.refreshUser()
  } catch (error) {
    const reason = extractApiErrorCode(error)
    if (reason && ['CHECKIN_BROWSER_COOKIE_REQUIRED', 'CHECKIN_REVIEW_REQUIRED', 'CHECKIN_REVIEW_REJECTED',
      'CHECKIN_INVITATION_IP_REVIEW_REQUIRED', 'CHECKIN_INVITATION_IP_REVIEW_REJECTED',
      'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REQUIRED', 'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REJECTED',
      'CHECKIN_SHARED_IP_REVIEW_REQUIRED', 'CHECKIN_SHARED_IP_REVIEW_REJECTED',
      'CHECKIN_ASSOCIATION_REVIEW_REQUIRED', 'CHECKIN_ASSOCIATION_REVIEW_REJECTED'].includes(reason)) {
      appStore.showError(t(`checkin.errors.${reason}`))
    } else {
      appStore.showError(extractApiErrorMessage(error, t('checkin.failed')))
    }
  } finally {
    checkinSubmitting.value = false
  }
}

function handleCheckinButton() {
  if (checkinButtonDisabled.value) return
  isMobileCheckinPopover.value = isMobileCheckinViewport()
  checkinPopoverPinned.value = true
  window.dispatchEvent(new CustomEvent('app-header-floating-panel-open', { detail: 'checkin' }))
  if (checkinCanSubmit.value) {
    void handleCheckin()
  }
}

function openCheckinPreview() {
  if (checkinButtonDisabled.value || isMobileCheckinViewport()) return
  checkinPopoverPreview.value = true
}

function isMobileCheckinViewport() {
  return window.innerWidth < 768
}

function closeCheckinPreview() {
  checkinPopoverPreview.value = false
}

function closeCheckinPopover() {
  checkinPopoverPinned.value = false
  checkinPopoverPreview.value = false
}

function handleCheckinFocusOut(event: FocusEvent) {
  const nextTarget = event.relatedTarget
  if (!(nextTarget instanceof Node) || !checkinContainerRef.value?.contains(nextTarget)) {
    closeCheckinPreview()
  }
}

function formatUsd(value: number | null | undefined): string {
  const amount = Number.isFinite(value) ? Number(value) : 0
  return `$${amount.toFixed(2)}`
}

function formatHeaderMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toFixed(2)}`
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
  const target = event.target as Element
  if (target.closest?.('[data-test="daily-checkin-popover"]')) return
  if (checkinContainerRef.value && !checkinContainerRef.value.contains(target)) {
    closeCheckinPopover()
  }
}

function handleFloatingPanelOpen(event: Event) {
  if ((event as CustomEvent<string>).detail !== 'checkin') closeCheckinPopover()
}

function handleHeaderResize() {
  const mobile = isMobileCheckinViewport()
  if (mobile === isMobileCheckinPopover.value) return
  if (checkinPopoverOpen.value) closeCheckinPopover()
  isMobileCheckinPopover.value = mobile
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  window.addEventListener('resize', handleHeaderResize)
  window.addEventListener('app-header-floating-panel-open', handleFloatingPanelOpen)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  window.removeEventListener('resize', handleHeaderResize)
  window.removeEventListener('app-header-floating-panel-open', handleFloatingPanelOpen)
})

watch(
  () => user.value?.id,
  (id) => {
    checkinStatus.value = null
    checkinLoading.value = false
    closeCheckinPopover()
    checkinStatusRequest += 1
    if (id) {
      void loadCheckinStatus()
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.app-header-shell {
  --header-ink: #596474;
  --header-accent: #5274a8;
  --header-active-ink: var(--brand-700);
  --header-soft: linear-gradient(145deg, rgb(255 255 255 / 90%), rgb(248 250 252 / 64%));
  --header-hover: linear-gradient(rgb(var(--brand-rgb) / 7%), rgb(var(--brand-rgb) / 7%)), rgb(255 255 255 / 90%);
  --header-active-rule: rgb(var(--brand-rgb) / 25%);
  --header-rule: rgb(148 163 184 / 18%);
  --header-control-shadow: inset 0 1px 0 rgb(255 255 255 / 95%), 0 1px 2px rgb(15 23 42 / 3%);
  --header-sheen-tint: rgb(var(--brand-rgb) / 7%);
  --header-sheen-light: rgb(255 255 255 / 44%);
  border-bottom-color: rgb(var(--brand-rgb) / 14%);
  background: linear-gradient(110deg, rgb(var(--brand-rgb) / 8%), rgb(var(--brand-rgb) / 3%) 44%, transparent 78%), rgb(255 255 255 / 92%);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 90%), 0 2px 8px rgb(15 23 42 / 2%);
}

.dark .app-header-shell {
  --header-ink: #b8c0cc;
  --header-accent: #9abcf0;
  --header-active-ink: #bfdbfe;
  --header-soft: linear-gradient(145deg, rgb(255 255 255 / 6%), rgb(255 255 255 / 2%));
  --header-hover: rgb(96 165 250 / 12%);
  --header-active-rule: rgb(96 165 250 / 28%);
  --header-rule: rgb(255 255 255 / 9%);
  --header-control-shadow: inset 0 1px 0 rgb(255 255 255 / 4%), 0 1px 2px rgb(0 0 0 / 8%);
  --header-sheen-tint: rgb(96 165 250 / 6%);
  --header-sheen-light: rgb(191 219 254 / 4%);
  border-bottom-color: rgb(147 197 253 / 14%);
  background: linear-gradient(110deg, rgb(96 165 250 / 8%), rgb(96 165 250 / 3%) 44%, transparent 78%), rgb(31 34 39 / 96%) !important;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 3%), 0 2px 8px rgb(0 0 0 / 6%);
}

/* Clip only the decorative layer so anchored menus can extend below the header. */
.app-header-ambient {
  position: absolute;
  inset: 0;
  z-index: -1;
  overflow: hidden;
  pointer-events: none;
}

.app-header-ambient::before {
  content: '';
  position: absolute;
  inset: 0 -40%;
  background: linear-gradient(108deg, transparent 15%, var(--header-sheen-tint) 35%, var(--header-sheen-light) 50%, var(--header-sheen-tint) 65%, transparent 85%);
  animation: header-ambient-drift 12s ease-in-out infinite alternate;
}

.app-header-shell:focus-within .app-header-ambient::before,
.app-header-shell:has([aria-expanded="true"]) .app-header-ambient::before {
  animation-play-state: paused;
}

@keyframes header-ambient-drift {
  from { transform: translate3d(-16%, 0, 0); opacity: 0.5; }
  to { transform: translate3d(16%, 0, 0); opacity: 0.9; }
}

.app-header-shell .app-header-title-group { gap: 0.5rem; }
.app-header-shell .app-header-page-title { overflow: hidden; }
.app-header-shell .app-header-page-title h1 { font-weight: 600; line-height: 1.5; }
.app-header-shell .app-header-action-navigation,
.app-header-shell .app-header-actions { flex-shrink: 0; }
.app-header-shell .app-header-toolbar { padding-inline: clamp(0.875rem, 0.55rem + 1.05vw, 2rem); }
.app-header-shell .app-header-actions { gap: 0.5rem; }

.app-header-shell :deep(.app-header-mobile-action:not(.app-header-user-trigger)),
.app-header-shell .app-header-doc-link,
.app-header-shell :deep([data-test="header-locale-switcher"] > div > button) {
  border: 1px solid var(--header-rule) !important;
  border-radius: 8px;
  min-height: 2.25rem;
  background: var(--header-soft) !important;
  color: var(--header-ink) !important;
  box-shadow: var(--header-control-shadow);
  transition: background-color 160ms ease, border-color 160ms ease, color 160ms ease, box-shadow 160ms ease;
}

.app-header-shell .app-header-mobile-action.app-header-action-navigation {
  border-color: transparent !important;
  background: transparent !important;
  color: var(--header-accent) !important;
  box-shadow: none;
}
.app-header-shell :deep(.app-header-mobile-action > svg),
.app-header-shell :deep(.subscription-progress-trigger-icon) { width: 1.125rem; height: 1.125rem; }

.app-header-shell :deep(.app-header-mobile-action:not(.app-header-user-trigger):hover:not(:disabled)),
.app-header-shell .app-header-doc-link:hover,
.app-header-shell :deep([data-test="header-locale-switcher"] > div > button:hover),
.app-header-shell .app-header-action-models.router-link-active,
.app-header-shell :deep(.app-header-mobile-action[aria-expanded="true"]:not(.app-header-user-trigger)) {
  background: var(--header-hover) !important;
  border-color: var(--header-active-rule) !important;
  color: var(--header-active-ink) !important;
  box-shadow: var(--header-control-shadow);
}

.app-header-shell :deep(.app-header-mobile-action:disabled) { opacity: 0.45; }
.app-header-shell .app-header-action-checkin:not(:disabled) { color: #059669 !important; }
.dark .app-header-shell .app-header-action-checkin:not(:disabled) { color: #6ee7b7 !important; }

.app-header-shell :deep(.subscription-progress-trigger),
.app-header-shell .app-header-balance-pill {
  min-height: 2.25rem;
  border: 1px solid var(--header-rule) !important;
  border-radius: 8px;
  background: var(--header-soft) !important;
  box-shadow: var(--header-control-shadow);
}

.app-header-balance-refresh {
  display: inline-grid;
  flex-shrink: 0;
  place-items: center;
  border-radius: 0.375rem;
  color: var(--header-ink);
}
.app-header-balance-refresh:hover:not(:disabled),
.app-header-balance-refresh:focus-visible {
  color: var(--header-active-ink);
  background: var(--header-hover);
}
.app-header-balance-refresh:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: -2px;
}
.app-header-balance-refresh:disabled { opacity: 0.6; }

.app-header-shell :deep(.subscription-progress-trigger) {
  justify-content: center;
  transition: background-color 160ms ease, border-color 160ms ease;
}
.app-header-shell :deep(.subscription-progress-trigger:hover),
.app-header-shell :deep(.subscription-progress-trigger[aria-expanded="true"]) {
  background: var(--header-hover) !important;
  border-color: var(--header-active-rule) !important;
}
.app-header-shell :deep(.subscription-progress-trigger-icon),
.app-header-shell :deep(.subscription-progress-trigger-count) { color: var(--header-ink) !important; }
.app-header-shell :deep(.subscription-progress-trigger:is(:hover, [aria-expanded="true"]) .subscription-progress-trigger-icon) { color: var(--header-active-ink) !important; }
.app-header-shell :deep(.subscription-progress-trigger-count) { font-weight: 600; font-variant-numeric: tabular-nums; }

.app-header-shell .app-header-user-trigger {
  border-color: transparent !important;
  background: transparent !important;
  box-shadow: none;
}
.app-header-shell .app-header-user-trigger:hover,
.app-header-shell .app-header-user-trigger[aria-expanded="true"] { background: var(--header-hover) !important; }
.app-header-shell .app-header-user-avatar {
  border-radius: 50%;
  box-shadow: 0 0 0 1px var(--header-rule), 0 2px 4px rgb(15 23 42 / 8%) !important;
}
.dark .app-header-shell .app-header-user-avatar {
  box-shadow: 0 0 0 1px rgb(255 255 255 / 16%), 0 2px 4px rgb(0 0 0 / 16%) !important;
}

.app-header-shell :deep(.app-header-mobile-action:focus-visible),
.app-header-shell :deep(.subscription-progress-trigger:focus-visible) {
  outline: 2px solid rgb(var(--brand-rgb) / 0.6);
  outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .app-header-ambient { display: none; }
  .app-header-ambient::before { animation: none; }
  .app-header-shell :deep(.app-header-mobile-action),
  .app-header-shell :deep(.subscription-progress-trigger) { transition: none; }
}

@media (max-width: 1023px) {
  .app-header-shell .app-header-page-title p { display: none; }
  .app-header-shell .app-header-page-title h1 { font-size: 0.9375rem; }
}

@media (min-width: 640px) and (max-width: 1279px) {
  .app-header-shell .app-header-actions { gap: 0.5rem; }
  .app-header-shell .app-header-action-models,
  .app-header-shell .app-header-action-checkin,
  .app-header-shell .app-header-doc-link {
    width: 2.25rem;
    height: 2.25rem;
    flex-shrink: 0;
    justify-content: center;
    gap: 0;
    padding: 0;
  }
  .app-header-shell .app-header-action-models > span,
  .app-header-shell .app-header-action-checkin > span,
  .app-header-shell .app-header-doc-link > span,
  .app-header-shell .app-header-user-info,
  .app-header-shell .app-header-user-trigger > svg { display: none; }
}

@media (min-width: 640px) and (max-width: 767px) {
  .app-header-shell .app-header-page-title { display: none; }
}

@media (max-width: 639px) {
  .app-header-shell .app-header-toolbar { --app-header-mobile-subscription-width: 4rem; }
  .app-header-shell .app-header-title-group { flex: 1; }
  .app-header-shell .app-header-actions { gap: 0.25rem; }
  .app-header-shell :deep(.subscription-progress-trigger) { width: auto; padding-inline: 0.375rem !important; }
  .app-header-shell :deep(.subscription-progress-trigger-status) { gap: 0.25rem; }
  .app-header-shell :deep([data-test="subscription-progress-dot"]) { width: 0.375rem; height: 0.375rem; }
}

@media (min-width: 420px) and (max-width: 639px) {
  .app-header-shell .app-header-toolbar { --app-header-mobile-control-size: 2.5rem; }
  .app-header-shell :deep(.subscription-progress-trigger) { min-height: 2.5rem; }
  .app-header-shell .app-header-actions { gap: 0.375rem; }
}

@media (max-width: 389px) {
  .app-header-shell .app-header-toolbar { gap: 0.125rem; padding-inline: 0.75rem; }
  .app-header-shell .app-header-title-group { gap: 0.25rem; }
  .app-header-shell .app-header-actions { gap: 0.125rem; }
}

@media (max-width: 359px) {
  .app-header-shell:has([data-test="header-model-plaza-link"]):has([data-test="daily-checkin-button"]) .app-header-page-title { display: none; }
}

:global(html.model-status-mobile-header-hidden .app-header-shell) {
  opacity: 0;
  pointer-events: none;
  transform: translateY(-100%);
  visibility: hidden;
}

@media (max-width: 767px) {
  :global(.app-header-shell) {
    max-height: 6rem;
    overflow: visible;
    transition: opacity 180ms ease, transform 180ms ease, visibility 180ms ease;
  }

  :global(html.model-status-mobile-header-hidden .app-header-shell) {
    max-height: 6rem;
  }
}

.daily-checkin-popover {
  display: flex;
  max-height: min(42rem, calc(100dvh - 5rem));
  flex-direction: column;
  isolation: isolate;
  opacity: 1 !important;
}

.daily-checkin-popover-header {
  flex: 0 0 auto;
}

.daily-checkin-popover-body {
  min-height: 0;
  flex: 1 1 auto;
  overflow-y: auto;
  overscroll-behavior: contain;
  -webkit-overflow-scrolling: touch;
}

@media (max-width: 420px) {
  :global(.app-header-shell) {
    -webkit-backdrop-filter: none;
    backdrop-filter: none;
  }

  .daily-checkin-popover {
    position: fixed;
    top: auto;
    right: 0.75rem;
    bottom: max(0.75rem, env(safe-area-inset-bottom, 0px));
    left: 0.75rem;
    width: auto;
    max-width: none;
    max-height: min(38rem, calc(100dvh - env(safe-area-inset-top, 0px) - env(safe-area-inset-bottom, 0px) - 5.5rem));
    margin-top: 0;
    border-radius: 1.25rem;
    box-shadow:
      0 24px 64px rgba(15, 23, 42, 0.26),
      0 1px 0 rgba(255, 255, 255, 0.86) inset;
  }

  .daily-checkin-popover-header {
    padding: 0.95rem 1rem 0.85rem;
  }

  .daily-checkin-popover-body {
    padding: 0.75rem 0.85rem 0.95rem;
  }
}

.profile-menu {
  overflow: hidden;
  border-radius: 12px;
  padding: 0;
  border-color: rgba(226, 232, 240, 0.96);
  background: rgba(255, 255, 255, 0.97);
  box-shadow:
    0 10px 28px rgba(15, 23, 42, 0.12),
    0 1px 0 rgba(255, 255, 255, 0.86) inset;
  backdrop-filter: blur(12px);
}

:global(html.dark .profile-menu) {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(2, 6, 23, 0.96);
  box-shadow:
    0 14px 34px rgba(0, 0, 0, 0.34),
    0 1px 0 rgba(255, 255, 255, 0.06) inset;
}

.profile-menu-identity {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  border-bottom: 1px solid rgba(226, 232, 240, 0.82);
  background: rgba(248, 250, 252, 0.72);
}

:global(html.dark .profile-menu-identity) {
  border-bottom-color: rgba(255, 255, 255, 0.08);
  background: rgba(15, 23, 42, 0.72);
}

.profile-menu-section {
  padding: 6px;
  border-top: 1px solid rgba(226, 232, 240, 0.82);
}

.profile-menu-identity + .profile-menu-section {
  border-top: 0;
}

:global(html.dark .profile-menu-section) {
  border-top-color: rgba(255, 255, 255, 0.08);
}

.profile-menu-item {
  display: flex;
  min-height: 36px;
  width: 100%;
  align-items: center;
  gap: 9px;
  border-radius: 10px;
  padding: 7px 8px;
  color: rgb(51 65 85);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.25;
  transition:
    background-color 160ms ease,
    color 160ms ease;
}

.profile-menu-item:hover,
.profile-menu-item:focus-visible {
  color: rgb(29 78 216);
  background: rgba(37, 99, 235, 0.08);
  outline: none;
}

:global(html.dark .profile-menu-item) {
  color: rgb(203 213 225);
}

:global(html.dark .profile-menu-item:hover),
:global(html.dark .profile-menu-item:focus-visible) {
  color: rgb(191 219 254);
  background: rgba(59, 130, 246, 0.12);
}

.profile-menu-icon {
  display: inline-flex;
  height: 24px;
  width: 24px;
  flex: none;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  color: rgb(37 99 235);
  background: rgba(37, 99, 235, 0.08);
  box-shadow: 0 1px 0 rgba(255, 255, 255, 0.8) inset;
}

:global(html.dark .profile-menu-icon) {
  color: rgb(147 197 253);
  background: rgba(59, 130, 246, 0.14);
  box-shadow: 0 1px 0 rgba(255, 255, 255, 0.06) inset;
}

.profile-menu-contact-card {
  border-radius: 10px;
  border: 1px solid rgba(203, 213, 225, 0.86);
  background: rgba(248, 250, 252, 0.9);
  padding: 8px 9px;
  color: rgb(100 116 139);
  font-size: 12px;
}

:global(html.dark .profile-menu-contact-card) {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.045);
  color: rgb(148 163 184);
}

.profile-menu-contact-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  line-height: 1.45;
}

.profile-menu-contact-value {
  min-width: 0;
  overflow-wrap: anywhere;
  color: rgb(51 65 85);
  font-weight: 600;
}

:global(html.dark .profile-menu-contact-value) {
  color: rgb(226 232 240);
}

.profile-menu-item-danger {
  color: rgb(220 38 38);
}

.profile-menu-item-danger:hover,
.profile-menu-item-danger:focus-visible {
  color: rgb(185 28 28);
  background: rgba(239, 68, 68, 0.09);
}

:global(html.dark .profile-menu-item-danger) {
  color: rgb(248 113 113);
}

:global(html.dark .profile-menu-item-danger:hover),
:global(html.dark .profile-menu-item-danger:focus-visible) {
  color: rgb(252 165 165);
  background: rgba(239, 68, 68, 0.12);
}

.profile-menu-icon-danger {
  color: rgb(220 38 38);
  background: rgba(239, 68, 68, 0.10);
}

:global(html.dark .profile-menu-icon-danger) {
  color: rgb(248 113 113);
  background: rgba(239, 68, 68, 0.14);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition:
    opacity 180ms ease,
    transform 180ms ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.98) translateY(-4px);
}

.checkin-popover-enter-active,
.checkin-popover-leave-active {
  transition: transform 240ms cubic-bezier(0.22, 1, 0.36, 1);
}

.checkin-popover-enter-from,
.checkin-popover-leave-to {
  transform: translateY(100%);
}

@media (min-width: 768px) {
  .checkin-popover-enter-active,
  .checkin-popover-leave-active {
    transition-duration: 180ms;
  }

  .checkin-popover-enter-from,
  .checkin-popover-leave-to {
    transform: scale(0.985) translateY(-4px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .dropdown-enter-active,
  .dropdown-leave-active,
  .checkin-popover-enter-active,
  .checkin-popover-leave-active { transition: none; }
  .dropdown-enter-from,
  .dropdown-leave-to,
  .checkin-popover-enter-from,
  .checkin-popover-leave-to { transform: none; }
}

.checkin-progress-track {
  position: relative;
  overflow: hidden;
  height: 0.875rem;
  border-radius: 9999px;
  border: 1px solid rgba(191, 219, 254, 0.72);
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.98), rgba(241, 245, 249, 0.94));
  box-shadow:
    inset 0 1px 2px rgba(148, 163, 184, 0.18),
    0 1px 0 rgba(255, 255, 255, 0.9);
}

.checkin-progress-track::after {
  content: '';
  position: absolute;
  inset: 2px;
  border-radius: 9999px;
  background-image:
    linear-gradient(
      90deg,
      rgba(148, 163, 184, 0.08) 0,
      rgba(148, 163, 184, 0.08) 10px,
      transparent 10px,
      transparent 20px
    );
  pointer-events: none;
}

.checkin-progress-fill {
  position: relative;
  height: 100%;
  border-radius: 9999px;
  background:
    linear-gradient(90deg, rgba(37, 99, 235, 0.96), rgba(59, 130, 246, 0.94), rgba(6, 182, 212, 0.92));
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.3),
    0 8px 18px rgba(37, 99, 235, 0.22);
  transition:
    width 240ms ease,
    box-shadow 240ms ease;
}

.checkin-progress-sheen {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background:
    linear-gradient(120deg, transparent 0%, rgba(255, 255, 255, 0.16) 38%, rgba(255, 255, 255, 0.52) 50%, rgba(255, 255, 255, 0.16) 62%, transparent 100%);
  background-size: 160% 100%;
  animation: checkin-progress-flow 2.4s linear infinite;
  pointer-events: none;
}

.dark .checkin-progress-track {
  border-color: rgba(96, 165, 250, 0.24);
  background:
    linear-gradient(180deg, rgba(2, 6, 23, 0.92), rgba(15, 23, 42, 0.92));
  box-shadow:
    inset 0 1px 3px rgba(2, 6, 23, 0.6),
    0 1px 0 rgba(255, 255, 255, 0.04);
}

.dark .checkin-progress-track::after {
  background-image:
    linear-gradient(
      90deg,
      rgba(96, 165, 250, 0.1) 0,
      rgba(96, 165, 250, 0.1) 10px,
      transparent 10px,
      transparent 20px
    );
}

.dark .checkin-progress-fill {
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.14),
    0 10px 22px rgba(37, 99, 235, 0.28);
}

@keyframes checkin-progress-flow {
  from {
    background-position: 160% 0;
  }
  to {
    background-position: -60% 0;
  }
}
</style>

<style scoped>
@media (max-width: 767px) {
  .daily-checkin-popover { backdrop-filter: none; -webkit-backdrop-filter: none; }
}
</style>
