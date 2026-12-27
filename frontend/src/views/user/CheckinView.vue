<template>
  <AppLayout>
    <div v-bind="appearance" data-workspace-page="checkin" class="passion-ui user-workspace checkin-page">
      <PPageHeader :title="t('checkin.pageTitle')" :description="t('checkin.pageDescription')">
        <template #actions>
          <PButton variant="secondary" size="compact" :disabled="!status" @click="goToToday">
            <template #leading><Icon name="calendar" size="sm" /></template>
            {{ t('checkin.today') }}
          </PButton>
        </template>
      </PPageHeader>

    <div v-if="loading" class="checkin-loading" role="status">
      <span class="checkin-spinner" aria-hidden="true" />
      {{ t('checkin.loadingStatus') }}
    </div>
    <div v-else-if="loadError" class="checkin-load-error" role="alert">
      <p>{{ t('checkin.statusUnavailable') }}</p>
      <PButton variant="secondary" size="compact" @click="loadStatus">{{ t('common.retry') }}</PButton>
    </div>

    <template v-else-if="status">
      <section class="checkin-stats" :aria-label="t('checkin.summaryLabel')">
        <PStat :label="t('checkin.streakCount')" :value="status.current_streak" :unit="t('checkin.days', { count: status.current_streak })" />
        <PStat :label="t('checkin.totalDays')" :value="status.lifetime_checkin_days" :unit="t('checkin.days', { count: status.lifetime_checkin_days })" />
        <PStat :label="t('checkin.monthCheckins')" :value="monthCheckinCount" />
      </section>

      <div class="checkin-workspace">
        <section class="checkin-calendar-panel" :aria-label="t('checkin.calendarLabel')">
          <header class="checkin-calendar-header">
            <div class="checkin-month-copy">
              <h2>{{ monthLabel }}</h2>
              <p>{{ t('checkin.calendarHistory') }}</p>
            </div>
            <div class="checkin-month-controls">
              <button
                type="button"
                class="checkin-month-button"
                :disabled="!canGoPreviousMonth"
                :aria-label="t('checkin.previousMonth')"
                @click="changeMonth(-1)"
              ><Icon name="chevronLeft" size="sm" /></button>
              <button
                type="button"
                class="checkin-month-button"
                :disabled="!canGoNextMonth"
                :aria-label="t('checkin.nextMonth')"
                @click="changeMonth(1)"
              ><Icon name="chevronRight" size="sm" /></button>
            </div>
          </header>

          <div class="checkin-calendar-grid" role="grid" :aria-label="monthLabel">
            <div v-for="weekday in weekdayLabels" :key="weekday" class="checkin-weekday" role="columnheader">
              {{ weekday }}
            </div>
            <span v-for="blank in leadingBlankCount" :key="`blank-${blank}`" class="checkin-calendar-blank" aria-hidden="true" />
            <button
              v-for="cell in monthDays"
              :key="cell.date"
              type="button"
              role="gridcell"
              class="checkin-calendar-day"
              :class="{
                'is-checked': checkedDates.has(cell.date),
                'is-today': cell.date === todayKey,
                'is-selected': cell.date === selectedDate,
                'is-out-of-range': !cell.available || cell.date > todayKey,
              }"
              :disabled="!cell.available || cell.date > todayKey"
              :aria-label="calendarDayLabel(cell.date)"
              :aria-selected="cell.date === selectedDate"
              @click="selectedDate = cell.date"
            >
              <span class="checkin-day-number">{{ cell.day }}</span>
              <span v-if="checkedDates.has(cell.date)" class="checkin-day-check" aria-hidden="true">
                <Icon name="check" size="xs" />
              </span>
              <span v-else-if="cell.date === todayKey" class="checkin-day-today-dot" aria-hidden="true" />
            </button>
          </div>

          <footer class="checkin-calendar-legend">
            <span><i class="legend-check" aria-hidden="true"><Icon name="check" size="xs" /></i>{{ t('checkin.calendarLegendChecked') }}</span>
            <span><i class="legend-today" aria-hidden="true" />{{ t('checkin.calendarLegendToday') }}</span>
          </footer>
        </section>

        <aside class="checkin-detail-panel" aria-live="polite">
          <div class="checkin-detail-heading">
            <span class="checkin-detail-icon"><Icon :name="selectedRecord ? 'check' : 'calendar'" size="md" /></span>
            <div class="min-w-0">
              <p>{{ t('checkin.selectedDay') }}</p>
              <h2>{{ selectedDateLabel }}</h2>
            </div>
            <span v-if="selectedDate === todayKey" class="checkin-today-badge">{{ t('checkin.today') }}</span>
          </div>

          <template v-if="selectedRecord">
            <div class="checkin-selected-reward">
              <span>{{ t('checkin.checkedReward') }}</span>
              <strong>{{ formatUsd(recordReward(selectedRecord)) }}</strong>
            </div>
            <dl class="checkin-record-details">
              <div><dt>{{ t('checkin.streakDay', { day: selectedRecord.streak_day }) }}</dt><dd>{{ t('checkin.days', { count: selectedRecord.streak_day }) }}</dd></div>
              <div v-if="selectedRecord.base_reward_amount > 0"><dt>{{ t('checkin.baseReward') }}</dt><dd>{{ formatUsd(selectedRecord.base_reward_amount) }}</dd></div>
              <div v-if="selectedRecord.bonus_reward_amount > 0"><dt>{{ t('checkin.streakBonus') }}</dt><dd>{{ formatUsd(selectedRecord.bonus_reward_amount) }}</dd></div>
              <div v-if="selectedRecord.usage_rebate_amount > 0"><dt>{{ t('checkin.usageRebate') }}</dt><dd>{{ formatUsd(selectedRecord.usage_rebate_amount) }}</dd></div>
              <div v-if="selectedRecord.lottery_attempts_reward"><dt>{{ t('checkin.lotteryAttempts') }}</dt><dd>{{ selectedRecord.lottery_attempts_reward }}</dd></div>
              <div v-if="selectedRecord.reward_campaign_name"><dt>{{ t('checkin.rewardCampaign') }}</dt><dd>{{ selectedRecord.reward_campaign_name }}</dd></div>
            </dl>
          </template>

          <template v-else-if="selectedDate === todayKey">
            <p v-if="!status.enabled" class="checkin-status-note">{{ t('checkin.checkinDisabled') }}</p>
            <p v-else-if="status.blacklisted" class="checkin-status-note">{{ t('checkin.unavailable') }}</p>
            <p v-else-if="status.eligible === false" class="checkin-status-note">{{ eligibilityMessage }}</p>
            <p v-else class="checkin-status-note">{{ t('checkin.cardHint') }}</p>

            <div v-if="status.enabled && !status.blacklisted && eligibilityCriteria.length" class="checkin-criteria">
              <div v-for="criterion in eligibilityCriteria" :key="criterion.key" class="checkin-criterion">
                <div class="checkin-criterion-label"><span>{{ criterion.label }}</span><strong>{{ formatUsd(criterion.current) }} / {{ formatUsd(criterion.min) }}</strong></div>
                <div class="checkin-criterion-track"><span :style="{ width: `${criterion.percent}%` }" /></div>
              </div>
            </div>
            <div v-if="status.enabled && !status.blacklisted && status.min_daily_usage_count" class="checkin-daily-criterion">
              <span>{{ t('checkin.dailyUsageCriterion') }}</span>
              <strong>{{ status.today_usage_count || 0 }} / {{ status.min_daily_usage_count }}</strong>
              <div class="checkin-criterion-track"><span :style="{ width: `${dailyUsageProgress}%` }" /></div>
            </div>

            <PButton
              v-if="status.enabled && !status.blacklisted"
              data-test="checkin-submit"
              variant="primary"
              :loading="submitting"
              :disabled="status.checked_in || status.eligible === false"
              class="checkin-submit-button"
              @click="handleCheckin"
            >
              <template #leading><Icon :name="status.checked_in ? 'check' : 'gift'" size="sm" /></template>
              {{ status.checked_in ? t('checkin.checked') : status.eligible === false ? t('checkin.unavailable') : t('checkin.action') }}
            </PButton>
            <div v-if="status.next_streak_rule" class="checkin-next-streak">
              <Icon name="sparkles" size="sm" />
              <span>{{ t('checkin.nextStreakLottery', { day: status.next_streak_rule.day, count: status.next_streak_rule.lottery_attempts || 0 }) }}</span>
            </div>
          </template>

          <p v-else class="checkin-status-note">{{ t('checkin.notCheckedIn') }}</p>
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
import { PButton, PPageHeader, PStat } from '@/components/passion'
import Icon from '@/components/icons/Icon.vue'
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
const records = computed(() => status.value?.recent_records ?? [])
const checkedDates = computed(() => {
  const dates = new Set(records.value.map((record) => record.checkin_date))
  if (status.value?.checked_in && todayKey.value) dates.add(todayKey.value)
  return dates
})
const selectedRecord = computed(() => records.value.find((record) => record.checkin_date === selectedDate.value))
const monthCheckinCount = computed(() => records.value.filter((record) => record.checkin_date.startsWith(visibleMonth.value.slice(0, 7))).length)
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
const selectedDateLabel = computed(() => {
  if (!selectedDate.value) return ''
  return new Intl.DateTimeFormat(locale.value, { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }).format(parseDateKey(selectedDate.value))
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

const eligibilityCriteria = computed(() => {
  const current = status.value
  if (!current || current.whitelist_exempt) return []
  const values = [
    { key: 'usage', label: t('checkin.usageCriterion'), min: Number(current.min_total_usage_usd || 0), current: Number(current.total_usage_usd || 0) },
    { key: 'recharge', label: t('checkin.rechargeCriterion'), min: Number(current.min_total_recharge_usd || 0), current: Number(current.total_recharge_usd || 0) },
  ]
  return values.filter((item) => item.min > 0).map((item) => ({ ...item, percent: Math.min(100, item.current / item.min * 100) }))
})
const dailyUsageProgress = computed(() => {
  const current = status.value
  if (!current?.min_daily_usage_count) return 0
  if (current.whitelist_exempt || current.daily_usage_count_exempt) return 100
  return Math.min(100, Number(current.today_usage_count || 0) / current.min_daily_usage_count * 100)
})
const eligibilityMessage = computed(() => {
  const current = status.value
  if (!current) return ''
  if (current.whitelist_exempt) return t('checkin.whitelistExempt')
  if (current.ineligible_reason === 'insufficient_daily_usage') {
    if (current.daily_usage_count_exempt) return t('checkin.dailyUsageWeekdayExempt')
    return t('checkin.dailyUsagePending', { min: current.min_daily_usage_count || 0, current: current.today_usage_count || 0 })
  }
  const usageEnabled = current.min_total_usage_usd > 0
  const rechargeEnabled = current.min_total_recharge_usd > 0
  if (usageEnabled && rechargeEnabled) return t(current.eligible ? 'checkin.eligibilityEitherSatisfied' : 'checkin.eligibilityEitherPending')
  if (usageEnabled) {
    const params = { min: formatUsd(current.min_total_usage_usd), current: formatUsd(current.total_usage_usd) }
    return t(current.eligible ? 'checkin.eligibilitySatisfied' : 'checkin.eligibilityPending', params)
  }
  if (rechargeEnabled) {
    const params = { min: formatUsd(current.min_total_recharge_usd), current: formatUsd(current.total_recharge_usd) }
    return t(current.eligible ? 'checkin.eligibilityRechargeSatisfied' : 'checkin.eligibilityRechargePending', params)
  }
  return t('checkin.eligibilityNoThreshold')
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
  if (!status.value || submitting.value || status.value.checked_in || status.value.eligible === false) return
  submitting.value = true
  try {
    const result = await submitCheckin()
    status.value = result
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
  selectedDate.value = `${visibleMonth.value}-01`
}

function goToToday() {
  if (!todayKey.value) return
  visibleMonth.value = todayKey.value.slice(0, 7)
  selectedDate.value = todayKey.value
}

function calendarDayLabel(date: string) {
  const parsed = parseDateKey(date)
  const dateLabel = new Intl.DateTimeFormat(locale.value, { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }).format(parsed)
  return checkedDates.value.has(date) ? `${dateLabel}, ${t('checkin.checked')}` : dateLabel
}

function parseDateKey(value: string) {
  const [year, month, day] = value.split('-').map(Number)
  return new Date(year, month - 1, day)
}

function formatUsd(value: number | null | undefined) {
  return `$${(Number.isFinite(value) ? Number(value) : 0).toFixed(2)}`
}

function recordReward(record: CheckinRecord) {
  return Number(record.total_reward_amount ?? record.reward_amount ?? 0)
}

onMounted(() => void loadStatus())
</script>

<style scoped>
.checkin-page { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); width: 100%; min-width: 0; max-width: 88rem; margin: 0 auto; }
.checkin-loading,
.checkin-load-error { display: flex; min-height: 12rem; flex-direction: column; align-items: center; justify-content: center; gap: 0.875rem; color: var(--p-color-text-secondary); font-size: 0.875rem; }
.checkin-load-error p { margin: 0; }
.checkin-spinner { width: 1.5rem; height: 1.5rem; border: 2px solid var(--p-color-border-subtle); border-top-color: var(--p-color-brand); border-radius: 50%; animation: checkin-spin 700ms linear infinite; }
.checkin-stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-12); }
.checkin-workspace { display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(17rem, 0.8fr); align-items: start; gap: var(--p-space-16); }
.checkin-calendar-panel,
.checkin-detail-panel { min-width: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); box-shadow: none; }
.checkin-calendar-header { display: flex; align-items: center; justify-content: space-between; gap: 1rem; padding: 1rem 1.125rem; border-bottom: 1px solid var(--p-color-border-subtle); }
.checkin-month-copy { min-width: 0; }
.checkin-month-copy h2 { margin: 0; color: var(--p-color-text); font-size: 1rem; font-weight: 600; }
.checkin-month-copy p { margin: 0.25rem 0 0; color: var(--p-color-text-secondary); font-size: 0.75rem; }
.checkin-month-controls { display: flex; flex: 0 0 auto; gap: 0.375rem; }
.checkin-month-button { display: grid; width: 2.25rem; height: 2.25rem; place-items: center; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control, 0.5rem); color: var(--p-color-text-secondary); }
.checkin-month-button:hover:not(:disabled) { background: var(--p-color-hover); color: var(--p-color-text); }
.checkin-month-button:disabled { cursor: not-allowed; opacity: 0.38; }
.checkin-calendar-grid { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 0.375rem; padding: 0.75rem 1rem; }
.checkin-weekday { display: grid; min-height: 2rem; place-items: center; color: var(--p-color-text-tertiary); font-size: 0.6875rem; font-weight: 600; }
.checkin-calendar-blank { min-height: 3rem; }
.checkin-calendar-day { position: relative; display: flex; min-width: 0; min-height: 3rem; align-items: center; justify-content: center; border: 1px solid transparent; border-radius: 0.5rem; color: var(--p-color-text); font-size: 0.8125rem; transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease; }
.checkin-calendar-day:hover:not(:disabled) { background: var(--p-color-hover); }
.checkin-calendar-day.is-checked { border-color: color-mix(in srgb, var(--p-color-brand) 20%, transparent); background: color-mix(in srgb, var(--p-color-brand) 8%, transparent); color: var(--p-color-brand); font-weight: 600; }
.checkin-calendar-day.is-today { box-shadow: inset 0 0 0 1px var(--p-color-brand); }
.checkin-calendar-day.is-selected { background: var(--p-color-brand); color: var(--p-color-on-brand, white); box-shadow: none; }
.checkin-calendar-day.is-selected.is-checked { background: var(--p-color-brand); }
.checkin-calendar-day.is-out-of-range { cursor: not-allowed; color: var(--p-color-text-tertiary); opacity: 0.42; }
.checkin-day-number { position: relative; z-index: 1; }
.checkin-day-check { position: absolute; right: 0.35rem; bottom: 0.25rem; display: grid; width: 0.875rem; height: 0.875rem; place-items: center; border-radius: 50%; background: var(--p-color-brand); color: var(--p-color-on-brand, white); }
.checkin-calendar-day.is-selected .checkin-day-check { background: var(--p-color-on-brand, white); color: var(--p-color-brand); }
.checkin-day-today-dot { position: absolute; right: 0.45rem; bottom: 0.35rem; width: 0.375rem; height: 0.375rem; border-radius: 50%; background: var(--p-color-brand); }
.checkin-calendar-day.is-selected .checkin-day-today-dot { background: currentColor; }
.checkin-calendar-legend { display: flex; flex-wrap: wrap; gap: 1rem; padding: 0.75rem 1.125rem 1rem; border-top: 1px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); font-size: 0.6875rem; }
.checkin-calendar-legend > span { display: inline-flex; align-items: center; gap: 0.4rem; }
.checkin-calendar-legend i { display: inline-grid; width: 1rem; height: 1rem; place-items: center; border-radius: 50%; font-style: normal; }
.legend-check { background: var(--p-color-brand); color: var(--p-color-on-brand, white); }
.legend-today { border: 1px solid var(--p-color-brand); }
.checkin-detail-panel { padding: 1rem; }
.checkin-detail-heading { display: flex; align-items: center; gap: 0.75rem; padding-bottom: 1rem; border-bottom: 1px solid var(--p-color-border-subtle); }
.checkin-detail-icon { display: grid; width: 2.5rem; height: 2.5rem; flex: 0 0 auto; place-items: center; border: 1px solid color-mix(in srgb, var(--p-color-brand) 18%, transparent); border-radius: 0.625rem; background: color-mix(in srgb, var(--p-color-brand) 7%, transparent); color: var(--p-color-brand); }
.checkin-detail-heading > div { flex: 1; }
.checkin-detail-heading p { margin: 0 0 0.125rem; color: var(--p-color-text-secondary); font-size: 0.6875rem; }
.checkin-detail-heading h2 { overflow: hidden; margin: 0; color: var(--p-color-text); font-size: 0.875rem; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.checkin-today-badge { flex: 0 0 auto; padding: 0.2rem 0.45rem; border-radius: 999px; background: color-mix(in srgb, var(--p-color-brand) 10%, transparent); color: var(--p-color-brand); font-size: 0.6875rem; font-weight: 600; }
.checkin-selected-reward { display: flex; align-items: baseline; justify-content: space-between; gap: 0.75rem; padding: 1rem 0; }
.checkin-selected-reward span { color: var(--p-color-text-secondary); font-size: 0.75rem; }
.checkin-selected-reward strong { color: var(--p-color-text); font-size: 1.25rem; font-variant-numeric: tabular-nums; }
.checkin-record-details { margin: 0; border-top: 1px solid var(--p-color-border-subtle); }
.checkin-record-details > div { display: flex; justify-content: space-between; gap: 1rem; padding: 0.625rem 0; border-bottom: 1px solid var(--p-color-border-subtle); font-size: 0.75rem; }
.checkin-record-details dt { color: var(--p-color-text-secondary); }
.checkin-record-details dd { margin: 0; color: var(--p-color-text); font-weight: 500; text-align: right; }
.checkin-status-note { margin: 1rem 0; color: var(--p-color-text-secondary); font-size: 0.8125rem; line-height: 1.55; }
.checkin-criteria { display: grid; gap: 0.875rem; margin: 1rem 0; }
.checkin-criterion-label { display: flex; justify-content: space-between; gap: 0.75rem; margin-bottom: 0.375rem; color: var(--p-color-text-secondary); font-size: 0.6875rem; }
.checkin-criterion-label strong { color: var(--p-color-text); font-variant-numeric: tabular-nums; font-weight: 500; }
.checkin-criterion-track { overflow: hidden; height: 0.375rem; border-radius: 999px; background: var(--p-color-hover); }
.checkin-criterion-track > span { display: block; height: 100%; border-radius: inherit; background: var(--p-color-brand); transition: width 180ms ease; }
.checkin-daily-criterion { display: grid; grid-template-columns: 1fr auto; gap: 0.4rem 0.75rem; margin: 1rem 0; color: var(--p-color-text-secondary); font-size: 0.6875rem; }
.checkin-daily-criterion strong { color: var(--p-color-text); font-variant-numeric: tabular-nums; font-weight: 500; }
.checkin-daily-criterion .checkin-criterion-track { grid-column: 1 / -1; }
.checkin-submit-button { width: 100%; margin-top: 0.875rem; }
.checkin-next-streak { display: flex; align-items: flex-start; gap: 0.5rem; margin-top: 1rem; padding: 0.625rem; border: 1px solid var(--p-color-border-subtle); border-radius: 0.5rem; color: var(--p-color-text-secondary); font-size: 0.6875rem; line-height: 1.45; }
.checkin-next-streak :deep(svg) { flex: 0 0 auto; color: var(--p-color-brand); }
@keyframes checkin-spin { to { transform: rotate(360deg); } }
@media (max-width: 767px) {
  .checkin-stats { gap: var(--p-space-8); }
  .checkin-stats :deep(.p-stat) { min-width: 0; padding: 0.625rem; }
  .checkin-stats :deep(.p-stat dt) { font-size: 0.625rem; }
  .checkin-stats :deep(.p-stat dd) { overflow-wrap: anywhere; font-size: 1rem; }
  .checkin-workspace { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
  .checkin-calendar-header { padding-inline: 0.75rem; }
  .checkin-calendar-grid { gap: 0.125rem; padding-inline: 0.5rem; }
  .checkin-calendar-blank,
  .checkin-calendar-day { min-height: clamp(2.35rem, 10vw, 3rem); }
  .checkin-day-check { right: 0.2rem; bottom: 0.2rem; width: 0.75rem; height: 0.75rem; }
}
@media (prefers-reduced-motion: reduce) {
  .checkin-spinner { animation: none; }
  .checkin-month-button,
  .checkin-calendar-day,
  .checkin-criterion-track > span { transition: none; }
}
</style>
