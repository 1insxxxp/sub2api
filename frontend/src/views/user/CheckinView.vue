<template>
  <AppLayout>
    <div :data-theme="appearance['data-theme']" data-palette="blue" data-workspace-page="checkin" class="passion-ui user-workspace checkin-page">
      <PPageHeader :title="t('checkin.pageTitle')" />
      <div v-if="loading" class="checkin-loading" role="status">
        <span class="p-visually-hidden">{{ t('checkin.loadingStatus') }}</span>
        <PSkeleton width="9rem" height="1.75rem" />
        <PSkeleton width="60%" />
        <PSkeleton :lines="5" height="2.75rem" shape="rect" />
      </div>
      <div v-else-if="loadError" class="checkin-load-error" role="alert">
        <p>{{ t('checkin.statusUnavailable') }}</p>
        <PButton variant="secondary" size="compact" @click="loadStatus">{{ t('common.retry') }}</PButton>
      </div>

      <template v-else-if="status">
        <section class="checkin-overview" aria-labelledby="checkin-overview-title">
          <div class="checkin-today">
            <div class="checkin-overview-copy" aria-live="polite">
              <span class="checkin-reward-icon"><PIcon :name="status.checked_in ? 'checkCircle' : 'gift'" /></span>
              <h2 id="checkin-overview-title">
                {{ status.checked_in ? t('checkin.creditedToday') : basePreview ? t('checkin.todayBaseReward') : t('checkin.todayReward') }}
              </h2>
              <strong v-if="rewardText" class="checkin-amount" data-test="checkin-overview-reward">{{ rewardText }}</strong>
              <strong v-else class="checkin-state">{{ canCheckin ? t('checkin.todayReady') : t('checkin.unavailable') }}</strong>
            </div>
            <div class="checkin-overview-meta">
              <p v-if="status.enabled && !status.blacklisted && status.streak_enabled !== false && status.next_streak_rule?.lottery_attempts" class="checkin-next-streak">
                <PIcon name="sparkles" size="small" />
                {{ t('checkin.nextStreakLottery', { day: status.next_streak_rule.day, count: status.next_streak_rule.lottery_attempts }) }}
              </p>
            </div>
            <PButton v-if="canCheckin" data-test="checkin-submit" variant="primary" size="comfortable"
              :loading="submitting" class="checkin-submit-button" @click="handleCheckin">
              <template #leading><PIcon name="calendar" /></template>
              {{ t('checkin.action') }}
            </PButton>
            <span v-else-if="status.checked_in" class="checkin-complete"><PIcon name="check" />{{ t('checkin.checked') }}</span>
          </div>
          <div class="checkin-stats" role="group" :aria-label="t('checkin.summaryLabel')">
            <PStat :label="t('checkin.totalRewardAmount')" :value="status.lifetime_reward_amount ?? 0" :format-value="formatUsd" animated="updates" />
            <PStat :label="t('checkin.streakCount')" :value="status.current_streak" :unit="t('checkin.dayUnit')" animated="updates" />
            <PStat :label="t('checkin.totalDays')" :value="status.lifetime_checkin_days" :unit="t('checkin.dayUnit')" animated="updates" />
            <PStat :label="t('checkin.monthRewardTotal')" :value="monthRewardTotal" :format-value="formatUsd" animated="updates" />
          </div>
        </section>

        <div class="checkin-workspace">
          <section class="checkin-calendar-panel" :aria-label="t('checkin.calendarLabel')">
            <header class="checkin-calendar-header">
              <h2 aria-live="polite">{{ monthLabel }}</h2>
              <div class="checkin-month-controls" role="group" :aria-label="t('checkin.calendarLabel')">
                <PButton variant="secondary" size="compact" @click="goToToday">{{ t('checkin.today') }}</PButton>
                <PIconButton icon="chevronLeft" size="compact" :disabled="!canGoPreviousMonth" :label="t('checkin.previousMonth')" @click="changeMonth(-1)" />
                <PIconButton icon="chevronRight" size="compact" :disabled="!canGoNextMonth" :label="t('checkin.nextMonth')" @click="changeMonth(1)" />
              </div>
            </header>
            <div class="checkin-calendar-grid" role="group" :aria-label="monthLabel">
              <span v-for="weekday in weekdayLabels" :key="weekday" class="checkin-weekday" aria-hidden="true">{{ weekday }}</span>
              <span v-for="blank in leadingBlankCount" :key="`blank-${blank}`" class="checkin-calendar-blank" aria-hidden="true" />
              <button v-for="cell in monthDays" :key="cell.date" type="button" class="checkin-calendar-day"
                :class="{ 'is-checked': checkedDates.has(cell.date), 'is-today': cell.date === todayKey, 'is-selected': cell.date === selectedDate }"
                :disabled="!cell.available || cell.date > todayKey"
                :aria-label="calendarDayLabel(cell.date)" :aria-pressed="cell.date === selectedDate"
                :aria-current="cell.date === todayKey ? 'date' : undefined" @click="selectedDate = cell.date">
                <span class="checkin-day-number">{{ cell.day }}</span>
                <span v-if="calendarRecord(cell.date)" class="checkin-day-reward" data-test="checkin-day-reward">
                  {{ formatUsd(recordReward(calendarRecord(cell.date)!)) }}
                </span>
                <span v-if="checkedDates.has(cell.date)" class="checkin-day-check"><PIcon name="check" size="small" /></span>
                <span v-if="cell.date === todayKey" class="checkin-day-today-dot" aria-hidden="true" />
              </button>
              <span v-for="blank in trailingBlankCount" :key="`end-${blank}`" class="checkin-calendar-blank" aria-hidden="true" />
            </div>
            <div class="checkin-calendar-legend">
              <span><PIcon name="check" size="small" />{{ t('checkin.calendarLegendChecked') }}</span>
              <span><i aria-hidden="true" />{{ t('checkin.calendarLegendToday') }}</span>
            </div>
          </section>

          <aside class="checkin-detail-panel" :aria-label="consumptionBased ? t('checkin.rewardRulesTitle') : t('checkin.eligibilityTitle')"
            :data-test="consumptionBased ? 'consumption-reward-rules' : undefined">
            <section v-if="consumptionBased" class="checkin-reward-rules">
              <h2><PIcon name="gift" />{{ t('checkin.rewardRulesTitle') }}</h2>
              <table class="checkin-rule-tiers">
                <thead><tr><th scope="col">{{ t('checkin.previousDayUsage') }}</th><th scope="col">{{ t('checkin.tierReward') }}</th></tr></thead>
                <tbody>
                  <tr v-for="tier in rewardTiers" :key="tier.label" :aria-current="tier === selectedTier ? 'true' : undefined">
                    <th scope="row">
                      {{ t(tier.label) }}
                      <PIcon v-if="tier === selectedTier" name="checkCircle" size="small" :label="t('checkin.currentTier')" />
                    </th>
                    <td>{{ t(tier.reward) }}</td>
                  </tr>
                </tbody>
              </table>
              <div class="checkin-rebate"><strong>{{ t('checkin.rewardRuleRebate') }}</strong><span>{{ t('checkin.rewardRuleRebateValue') }}</span></div>
            </section>

            <section class="checkin-eligibility">
              <h2>{{ consumptionBased ? t('checkin.rewardRuleEligibility') : t('checkin.eligibilityTitle') }}</h2>
              <p>{{ eligibilityRule }}</p>
              <div v-if="eligibilityCriteria.length" class="checkin-rule-progress" data-test="checkin-rule-progress">
                <div v-for="criterion in eligibilityCriteria" :key="criterion.key" class="checkin-rule-progress-item">
                  <div class="checkin-rule-progress-label">
                    <span>{{ criterion.label }}</span>
                    <strong>{{ formatUsd(criterion.current) }} / {{ formatUsd(criterion.min) }}</strong>
                  </div>
                  <PProgress :label="criterion.label" :value="criterion.percent"
                    :value-text="t('checkin.criterionProgress', { current: formatUsd(criterion.current), min: formatUsd(criterion.min) })" />
                </div>
              </div>
              <div v-if="!consumptionBased && status.enabled && !status.blacklisted && !status.whitelist_exempt && status.min_daily_usage_count"
                class="checkin-daily-criterion">
                <div class="checkin-rule-progress-label">
                  <span>{{ t('checkin.dailyUsageCriterion') }}</span>
                  <strong v-if="!status.daily_usage_count_exempt">{{ status.today_usage_count || 0 }} / {{ status.min_daily_usage_count }}</strong>
                </div>
                <p v-if="status.daily_usage_count_exempt">{{ t('checkin.dailyUsageWeekdayExempt') }}</p>
                <PProgress v-else :label="t('checkin.dailyUsageCriterion')" :value="dailyUsageProgress" />
              </div>
            </section>
          </aside>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getCheckinStatus, submitCheckin, type CheckinRecord, type CheckinStatus } from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore, useAuthStore } from '@/stores'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import { PButton, PIcon, PIconButton, PPageHeader, PProgress, PSkeleton, PStat } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()
const status = ref<CheckinStatus | null>(null)
const loading = ref(true)
const loadError = ref(false)
const submitting = ref(false)
const selectedDate = ref('')
const visibleMonth = ref('')
let requestId = 0

const todayKey = computed(() => status.value?.checkin_date || '')
const consumptionBased = computed(() => status.value?.reward_mode === 'consumption_based')
const canCheckin = computed(() => {
  const current = status.value
  return current?.enabled && !current.blacklisted && current.eligible && !current.checked_in
})
const basePreview = computed(() => {
  if (!canCheckin.value || !consumptionBased.value) return ''
  const min = status.value?.estimated_base_reward_min
  const max = status.value?.estimated_base_reward_max
  if (min == null || max == null || max <= 0) return ''
  return min === max ? formatUsd(min) : `${formatUsd(min)}–${formatUsd(max)}`
})
const rewardText = computed(() => status.value?.checked_in ? formatUsd(recordReward(status.value)) : basePreview.value)

// These thresholds only highlight the explanatory row. Reward estimates come from the server.
const rewardTiers = [
  { below: 0.1, label: 'checkin.rewardRuleUnderTenCents', reward: 'checkin.rewardRuleUnavailable' },
  { below: 5, label: 'checkin.rewardRuleTenCentsToFive', reward: 'checkin.rewardRuleFixedTenCents' },
  { below: 50, label: 'checkin.rewardRuleFiveToFifty', reward: 'checkin.rewardRuleRandomTenToFifty' },
  { below: 100, label: 'checkin.rewardRuleFiftyToHundred', reward: 'checkin.rewardRuleRandomFiftyToOne' },
  { below: Infinity, label: 'checkin.rewardRuleHundredPlus', reward: 'checkin.rewardRuleRandomOneToFive' },
]
const records = computed(() => status.value?.recent_records ?? [])
const recordsByDate = computed(() => {
  const map = new Map<string, CheckinRecord | CheckinStatus>()

  for (const record of records.value) {
    map.set(record.checkin_date, record)
  }

  if (status.value?.checked_in && todayKey.value && !map.has(todayKey.value)) {
    map.set(todayKey.value, status.value)
  }

  return map
})
const checkedDates = computed(() => new Set(recordsByDate.value.keys()))
const selectedRecord = computed(() => recordsByDate.value.get(selectedDate.value))
const selectedTier = computed(() => {
  const usage = selectedDate.value === todayKey.value
    ? status.value?.previous_day_usage_amount ?? selectedRecord.value?.previous_day_usage_amount
    : selectedRecord.value?.previous_day_usage_amount
  return usage == null ? undefined : rewardTiers.find(tier => usage < tier.below)
})
const calendarMonthKey = computed(() => visibleMonth.value || todayKey.value.slice(0, 7))
const monthRewardTotal = computed(() => [...recordsByDate.value].reduce((total, [date, record]) => (
  date.startsWith(calendarMonthKey.value) ? total + recordReward(record) : total
), 0))
const minRecordDate = computed(() => records.value.reduce((earliest, record) => record.checkin_date < earliest ? record.checkin_date : earliest, todayKey.value || '9999-99-99'))
const canGoPreviousMonth = computed(() => Boolean(minRecordDate.value && visibleMonth.value > minRecordDate.value.slice(0, 7)))
const canGoNextMonth = computed(() => Boolean(todayKey.value && visibleMonth.value < todayKey.value.slice(0, 7)))
const [visibleYear, visibleMonthNumber] = [
  computed(() => Number(visibleMonth.value.slice(0, 4))),
  computed(() => Number(visibleMonth.value.slice(5, 7))),
]

const monthLabel = computed(() => {
  if (!visibleMonth.value) return ''
  return new Intl.DateTimeFormat(locale.value, { year: 'numeric', month: 'long' }).format(new Date(visibleYear.value, visibleMonthNumber.value - 1, 1))
})
const weekdayLabels = computed(() => Array.from({ length: 7 }, (_, index) =>
  new Intl.DateTimeFormat(locale.value, { weekday: 'short' }).format(new Date(2024, 0, index + 1)),
))
const firstWeekdayOffset = computed(() => (new Date(visibleYear.value, visibleMonthNumber.value - 1, 1).getDay() + 6) % 7)
const leadingBlankCount = computed(() => firstWeekdayOffset.value)
const monthDays = computed(() => {
  const daysInMonth = new Date(visibleYear.value, visibleMonthNumber.value, 0).getDate()
  return Array.from({ length: daysInMonth }, (_, index) => {
    const day = index + 1
    const date = `${visibleMonth.value}-${String(day).padStart(2, '0')}`
    return { day, date, available: !minRecordDate.value || date >= minRecordDate.value }
  })
})

const trailingBlankCount = computed(() => (7 - (leadingBlankCount.value + monthDays.value.length) % 7) % 7)

const eligibilityCriteria = computed(() => {
  const current = status.value
  if (!current || current.whitelist_exempt) return []
  const values = [
    { key: 'usage', label: t('checkin.usageCriterion'), min: Number(current.min_total_usage_usd || 0), current: Number(current.total_usage_usd || 0) },
    { key: 'recharge', label: t('checkin.rechargeCriterion'), min: Number(current.min_total_recharge_usd || 0), current: Number(current.total_recharge_usd || 0) },
  ]
  return values.filter((item) => item.min > 0).map((item) => ({ ...item, percent: Math.max(0, Math.min(100, item.current / item.min * 100)) }))
})
const eligibilityRule = computed(() => {
  const current = status.value
  if (!current) return ''
  if (current.whitelist_exempt) return t('checkin.rewardRuleWhitelistExempt')
  const usageMin = Number(current.min_total_usage_usd || 0)
  const rechargeMin = Number(current.min_total_recharge_usd || 0)
  if (usageMin > 0 && rechargeMin > 0) {
    return t('checkin.rewardRuleEitherThreshold', {
      usage: formatUsd(usageMin),
      recharge: formatUsd(rechargeMin),
    })
  }
  if (usageMin > 0) return t('checkin.rewardRuleUsageThreshold', { amount: formatUsd(usageMin) })
  if (rechargeMin > 0) return t('checkin.rewardRuleRechargeThreshold', { amount: formatUsd(rechargeMin) })
  return t('checkin.rewardRuleNoThreshold')
})
const dailyUsageProgress = computed(() => {
  const current = status.value
  if (!current?.min_daily_usage_count) return 0
  if (current.whitelist_exempt || current.daily_usage_count_exempt) return 100
  return Math.min(100, Number(current.today_usage_count || 0) / current.min_daily_usage_count * 100)
})
async function loadStatus() {
  const id = ++requestId
  loading.value = true
  loadError.value = false
  try {
    const result = await getCheckinStatus()
    if (id !== requestId) return
    status.value = result
    if (!visibleMonth.value || visibleMonth.value === '0000-00') visibleMonth.value = result.checkin_date.slice(0, 7)
    if (!selectedDate.value) selectedDate.value = result.checkin_date
  } catch {
    if (id === requestId) loadError.value = true
  } finally {
    if (id === requestId) loading.value = false
  }
}

async function handleCheckin() {
  if (!canCheckin.value || submitting.value) return
  submitting.value = true
  try {
    const result = await submitCheckin()
    status.value = result
    goToToday()
    if (authStore.user && Number.isFinite(result.balance_after)) {
      authStore.user = { ...authStore.user, balance: result.balance_after }
    }
    const amount = Number(result.total_reward_amount ?? result.reward_amount ?? 0)
    appStore.showSuccess(t('checkin.success', { amount: amount.toFixed(2) }))
    await authStore.refreshUser()
  } catch (error) {
    const code = extractApiErrorCode(error)
    const checkinErrorCodes = [
      'CHECKIN_BROWSER_COOKIE_REQUIRED', 'CHECKIN_REVIEW_REQUIRED', 'CHECKIN_REVIEW_REJECTED',
      'CHECKIN_INSUFFICIENT_PREVIOUS_DAY_USAGE',
      'CHECKIN_INVITATION_IP_REVIEW_REQUIRED', 'CHECKIN_INVITATION_IP_REVIEW_REJECTED',
      'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REQUIRED', 'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REJECTED',
      'CHECKIN_SHARED_IP_REVIEW_REQUIRED', 'CHECKIN_SHARED_IP_REVIEW_REJECTED',
      'CHECKIN_ASSOCIATION_REVIEW_REQUIRED', 'CHECKIN_ASSOCIATION_REVIEW_REJECTED',
    ]
    appStore.showError(code && checkinErrorCodes.includes(code)
      ? t(`checkin.errors.${code}`)
      : extractApiErrorMessage(error, t('checkin.failed')))
  } finally {
    submitting.value = false
  }
}

function changeMonth(delta: number) {
  const next = new Date(visibleYear.value, visibleMonthNumber.value - 1 + delta, 1)
  visibleMonth.value = `${next.getFullYear()}-${String(next.getMonth() + 1).padStart(2, '0')}`
  selectedDate.value = visibleMonth.value === todayKey.value.slice(0, 7)
    ? todayKey.value
    : [...monthDays.value].reverse().find(cell => checkedDates.value.has(cell.date))?.date ?? `${visibleMonth.value}-01`
}

function goToToday() {
  if (!todayKey.value) return
  visibleMonth.value = todayKey.value.slice(0, 7)
  selectedDate.value = todayKey.value
}

function calendarDayLabel(date: string) {
  const parsed = parseDateKey(date)
  const dateLabel = new Intl.DateTimeFormat(locale.value, { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }).format(parsed)
  const record = calendarRecord(date)
  const rewardLabel = record ? `, ${formatUsd(recordReward(record))}` : ''
  return checkedDates.value.has(date) ? `${dateLabel}, ${t('checkin.checked')}${rewardLabel}` : dateLabel
}

function calendarRecord(date: string) {
  return recordsByDate.value.get(date)
}

function parseDateKey(value: string) {
  const [year, month, day] = value.split('-').map(Number)
  return new Date(year, month - 1, day)
}

function formatUsd(value: number | null | undefined) {
  return `$${(Number.isFinite(value) ? Number(value) : 0).toFixed(2)}`
}

function recordReward(record: CheckinRecord | CheckinStatus) {
  return Number(record.total_reward_amount ?? record.reward_amount ?? 0)
}

onMounted(() => void loadStatus())
</script>

<style scoped>
.checkin-page {
  --rule: 1px solid var(--p-color-border-subtle);
  --muted: var(--p-color-text-secondary);
  --inset: var(--p-space-24);
  container-type: inline-size;
  width: 100%;
  gap: 0;
  font-variant-numeric: tabular-nums;
}
.checkin-loading,
.checkin-load-error { display: grid; gap: var(--p-space-16); padding-block: var(--p-space-24); }
.checkin-load-error { min-height: 14rem; place-content: center; justify-items: center; color: var(--muted); }
.checkin-overview,
.checkin-calendar-grid,
.checkin-rule-tiers {
  border: var(--rule);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  box-shadow: var(--workspace-panel-shadow, none);
}
.checkin-today {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--p-space-16);
  padding: var(--p-space-16) var(--inset);
}
.checkin-overview-copy {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: var(--p-space-2) var(--p-space-12);
}
.checkin-reward-icon {
  display: grid;
  place-items: center;
  grid-row: span 2;
  width: 2.5rem;
  height: 2.5rem;
  border-radius: var(--p-radius-surface);
  color: var(--p-color-brand);
  background: var(--p-color-brand-soft);
}
.checkin-reward-icon :deep(svg) { width: 1.25rem; height: 1.25rem; }
.checkin-detail-panel h2,
.checkin-complete,
.checkin-next-streak,
.checkin-calendar-legend span { display: flex; align-items: center; gap: var(--p-space-6); }
.checkin-overview h2 { font: var(--p-type-label); color: var(--muted); }
.checkin-amount,
.checkin-state { font: var(--p-type-page); }
.checkin-amount { font-size: 1.875rem; line-height: 1.2; white-space: nowrap; }
.checkin-overview-meta {
  display: grid;
  gap: var(--p-space-6);
  color: var(--muted);
  font: var(--p-type-label);
  font-weight: 400;
}
.checkin-next-streak :deep(svg),
.checkin-complete { color: var(--p-color-brand); }
.checkin-complete { font: var(--p-type-label); white-space: nowrap; }
.checkin-submit-button { min-width: 8rem; }

.checkin-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(20rem, 1fr);
  align-items: start;
  margin-top: var(--p-space-24);
}
.checkin-calendar-panel { min-width: 0; padding-right: var(--inset); }
.checkin-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  padding: var(--p-space-16) var(--inset);
  border-top: var(--rule);
  border-radius: 0 0 var(--p-radius-surface) var(--p-radius-surface);
}
.checkin-stats :deep(.p-stat) { display: flex; flex-direction: column; justify-content: space-between; }
.checkin-stats :deep(.p-stat + .p-stat) { padding-left: var(--inset); border-left: var(--rule); }
.checkin-stats :deep(.p-stat small) { color: var(--muted); }
.checkin-calendar-header,
.checkin-rule-progress-label { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); }
.checkin-calendar-header { margin-bottom: var(--p-space-12); }
.checkin-calendar-header h2,
.checkin-detail-panel h2 { font: var(--p-type-section); }
.checkin-month-controls { display: flex; align-items: center; gap: var(--p-space-4); flex: none; }
.checkin-calendar-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  padding: var(--p-space-6) var(--p-space-4);
  row-gap: var(--p-space-4);
  column-gap: var(--p-space-2);
}
.checkin-weekday,
.checkin-calendar-blank,
.checkin-calendar-day {
  display: grid;
  min-width: 0;
  place-items: center;
  background: var(--p-color-surface);
}
.checkin-weekday {
  min-height: 2rem;
  color: var(--muted);
  font: var(--p-type-caption);
  font-weight: 500;
}
.checkin-calendar-day {
  position: relative;
  min-height: 3.75rem;
  border-radius: var(--p-radius-control);
  align-content: center;
  gap: 2px;
  padding: var(--p-space-4);
  font-weight: 500;
  transition: background-color var(--p-motion-control);
}
.checkin-day-number { line-height: 1.1; }
.checkin-day-reward {
  color: var(--p-color-brand);
  font-size: .6875rem;
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
}
.checkin-calendar-day.is-selected .checkin-day-reward { color: var(--p-color-text); }
.checkin-calendar-day:disabled { color: var(--p-color-text-disabled); cursor: default; opacity: 1; }
.checkin-calendar-day:focus-visible { outline-offset: -3px; }
.checkin-calendar-day.is-checked { background: var(--p-color-brand-soft); color: var(--p-color-brand); }
.checkin-calendar-day.is-today { box-shadow: inset 0 0 0 1px var(--p-color-brand); color: var(--p-color-brand); }
.checkin-calendar-day.is-selected { background: var(--p-color-active); color: var(--p-color-text); box-shadow: inset 0 0 0 1px var(--p-color-text-secondary); }
[data-theme="light"] .checkin-calendar-day.is-today.is-selected { background: color-mix(in srgb, var(--p-color-surface) 98%, var(--p-color-logo)); }
.checkin-day-check { position: absolute; top: 3px; right: 4px; display: flex; }
.checkin-day-check :deep(svg) { width: 13px; height: 13px; stroke-width: 2.25; }
.checkin-day-today-dot,
.checkin-calendar-legend i { width: 5px; height: 5px; border-radius: 50%; background: currentColor; }
.checkin-day-today-dot { position: absolute; bottom: 5px; color: var(--p-color-brand); }
.is-checked .checkin-day-today-dot { inset: 5px auto auto 5px; }
.checkin-calendar-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--p-space-6) var(--p-space-16);
  margin-top: var(--p-space-16);
  color: var(--muted);
  font: var(--p-type-caption);
}
.checkin-calendar-legend :deep(svg), .checkin-calendar-legend i { color: var(--p-color-brand); }
.checkin-detail-panel { min-width: 0; padding-left: var(--inset); border-left: var(--rule); }
.checkin-detail-panel p { margin-top: var(--p-space-6); color: var(--muted); font: var(--p-type-label); font-weight: 400; }
.checkin-rule-tiers {
  width: 100%;
  margin-top: var(--p-space-12);
  overflow: hidden;
  border-collapse: separate;
  border-spacing: 0;
  font: var(--p-type-label);
}
.checkin-rule-tiers :is(th, td) { padding: 10px var(--p-space-12); font-weight: 400; text-align: left; }
.checkin-rule-tiers :last-child:is(th, td) { text-align: right; }
.checkin-rule-tiers thead th { background: var(--p-color-surface-muted); color: var(--muted); font: var(--p-type-caption); }
.checkin-rule-tiers tbody :is(th, td) { border-top: 1px solid var(--p-color-border-subtle); }
.checkin-rule-tiers td { font-weight: 500; }
.checkin-rule-tiers [aria-current] > * { color: var(--p-color-text); background: var(--p-color-active); font-weight: 600; }
.checkin-rule-tiers [aria-current] :deep(svg) { color: var(--p-color-brand); }
.checkin-rule-tiers :deep(svg) { display: inline; margin-left: 2px; vertical-align: -3px; }
.checkin-rebate { display: flex; align-items: baseline; gap: var(--p-space-12); padding-block: var(--p-space-16); font: var(--p-type-label); }
.checkin-rebate strong { flex: none; font-weight: 600; }
.checkin-rebate span { color: var(--muted); font-weight: 400; }
.checkin-reward-rules + .checkin-eligibility { padding-top: var(--p-space-20); border-top: var(--rule); }
.checkin-rule-progress,
.checkin-daily-criterion { display: grid; gap: var(--p-space-16); margin-top: var(--p-space-16); }
.checkin-rule-progress-item,
.checkin-daily-criterion { display: grid; gap: var(--p-space-8); }
.checkin-rule-progress-label { font: var(--p-type-label); }
.checkin-eligibility { padding-inline-end: var(--p-space-24); }
.checkin-reward-rules h2 { min-height: var(--p-space-32); }
.checkin-rule-progress-label strong { text-align: right; font-weight: 500; }
.checkin-eligibility :deep(progress) { --p-color-surface-muted: var(--p-color-border-subtle); height: 6px; }

@media (hover: hover) {
  .checkin-calendar-day:enabled:not(.is-selected):hover { background: var(--p-color-hover); }
}
@container (max-width: 52rem) {
  .checkin-workspace, .checkin-overview { --inset: var(--p-space-16); }
  .checkin-workspace { grid-template-columns: minmax(0, 1fr) minmax(18rem, 42%); }
  .checkin-amount { font-size: 1.5rem; }
  .checkin-submit-button { min-width: 6rem; min-height: var(--p-size-touch-target); }
  .checkin-day-check { right: 2px; top: 2px; }
}
@container (max-width: 43rem) {
  .checkin-workspace { grid-template-columns: minmax(0, 1fr); margin-top: var(--p-space-16); gap: var(--p-space-20); }
  .checkin-calendar-panel { padding-right: 0; }
  .checkin-detail-panel { padding: 0; border-left: 0; }
  .checkin-eligibility { padding-inline-end: var(--p-space-12); }
  .checkin-reward-rules h2 { min-height: 0; }
  .checkin-today { grid-template-columns: minmax(0, 1fr) auto; gap: var(--p-space-12); padding-block: var(--p-space-12); }
  .checkin-overview-meta { grid-area: 2 / 1 / auto / -1; }
  .checkin-overview-meta:empty { display: none; }
  .checkin-state, .checkin-amount { font-size: 1.25rem; line-height: 1.25; }
  .checkin-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); row-gap: var(--p-space-12); padding-block: var(--p-space-12); }
  .checkin-stats :deep(.p-stat:nth-child(odd)) { padding-left: 0; border-left: 0; }
  .checkin-stats :deep(.p-stat dd:first-of-type) { font-size: 1.125rem; }
  .checkin-stats :deep(.p-stat dt), .checkin-stats :deep(.p-stat small) { font: var(--p-type-caption); }
  .checkin-calendar-header { margin-bottom: var(--p-space-8); }
  .checkin-calendar-grid { padding-inline: var(--p-space-4); gap: var(--p-space-4); }
  .checkin-calendar-day { min-height: var(--p-size-touch-target); padding-inline: 0; }
  .checkin-day-check :deep(svg) { width: 10px; height: 10px; }
  .checkin-calendar-legend { margin-top: var(--p-space-12); }
  .checkin-rule-tiers :is(th, td) { padding-block: var(--p-space-8); }
}
@container (max-width: 23rem) {
  .checkin-overview { --inset: var(--p-space-12); }
  .checkin-overview-copy { column-gap: var(--p-space-8); }
  .checkin-amount { font-size: 1rem; }
  .checkin-reward-icon { width: 2rem; height: 2rem; }
  .checkin-submit-button { min-width: 0; padding-inline: var(--p-space-12); }
  .checkin-month-controls { gap: var(--p-space-2); }
  .checkin-calendar-header h2 { font-size: .875rem; }
  .checkin-day-reward { font-size: .625rem; }
  .checkin-rule-tiers :is(th, td) { padding-inline: var(--p-space-8); font-size: .75rem; }
}
/* Embedded browsers without container queries must not reserve a desktop sidebar. */
@supports not (container-type: inline-size) {
  @media (max-width: 52rem) {
    .checkin-page { --inset: var(--p-space-12); }
    .checkin-workspace { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); margin-top: var(--p-space-16); }
    .checkin-calendar-panel { padding-right: 0; }
    .checkin-detail-panel { padding: 0; border-left: 0; }
    .checkin-today { grid-template-columns: minmax(0, 1fr) auto; gap: var(--p-space-8); }
    .checkin-overview-meta { grid-area: 2 / 1 / auto / -1; }
    .checkin-overview-meta:empty { display: none; }
    .checkin-state, .checkin-amount { font-size: 1rem; }
    .checkin-submit-button { min-width: 0; padding-inline: var(--p-space-12); }
    .checkin-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); row-gap: var(--p-space-12); }
    .checkin-stats :deep(.p-stat:nth-child(odd)) { padding-left: 0; border-left: 0; }
    .checkin-stats :deep(.p-stat dd:first-of-type) { font-size: 1.125rem; }
    .checkin-calendar-grid { padding-inline: var(--p-space-4); gap: var(--p-space-4); }
    .checkin-calendar-day { min-height: var(--p-size-touch-target); padding-inline: 0; }
    .checkin-day-check { top: 2px; right: 2px; }
    .checkin-day-check :deep(svg) { width: 10px; height: 10px; }
    .checkin-day-reward { font-size: .625rem; }
    .checkin-rule-tiers :is(th, td) { padding: var(--p-space-8); font-size: .75rem; }
  }
}
@media (prefers-reduced-motion: reduce) {
  .checkin-calendar-day { transition: none; }
}
</style>
