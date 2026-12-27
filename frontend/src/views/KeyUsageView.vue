<template>
  <div class="passion-ui key-usage-page" v-bind="appearance">
    <header class="key-usage-header">
      <nav>
        <RouterLink class="site" to="/home">
          <PublicLogo width="28" height="28" />
          <span>{{ siteName }}</span>
        </RouterLink>
        <a v-if="docUrl" class="docs-link p-button p-icon-button" data-variant="ghost" :href="docUrl" target="_blank"
          rel="noopener noreferrer" :title="t('home.viewDocs')" :aria-label="t('home.viewDocs')"><PIcon name="book" /></a>
        <PublicPreferences />
      </nav>
    </header>

    <main>
      <PPageHeader :title="t('keyUsage.title')" :description="t('keyUsage.subtitle')" />
      <form class="key-query" @submit.prevent="queryKey">
        <PFormField v-slot="field" id="usage-api-key" :label="t('keyUsage.keyLabel')" :help="t('keyUsage.privacyNote')" :error="inputError" required>
          <div class="key-query-row">
            <PInput :id="field.controlId" ref="keyInput" v-model="apiKey" :type="keyVisible ? 'text' : 'password'"
              :aria-invalid="field.invalid" :aria-describedby="field.describedBy" :placeholder="t('keyUsage.placeholder')"
              autocomplete="off" autocapitalize="off" spellcheck="false" :disabled="isQuerying"
              @keydown.enter.prevent="queryKey" @input="clearPreviousQuery">
              <template #prefix><PIcon name="key" /></template>
              <template #suffix><PIconButton :icon="keyVisible ? 'eyeOff' : 'eye'" :label="t(keyVisible ? 'keyUsage.hideKey' : 'keyUsage.showKey')"
                :aria-controls="field.controlId" :aria-pressed="keyVisible" @click="keyVisible = !keyVisible" /></template>
            </PInput>
            <PButton type="submit" variant="primary" :loading="isQuerying" class="key-query-submit" data-test="usage-query">
              <template #leading><PIcon name="search" size="small" /></template>{{ t('keyUsage.query') }}
            </PButton>
          </div>
        </PFormField>
      </form>

      <span class="p-visually-hidden" role="status">{{ isQuerying ? t('keyUsage.querying') : resultData && !queryError ? t('keyUsage.querySuccess') : '' }}</span>
      <PErrorState v-if="queryError && !resultData" :title="t('keyUsage.queryFailed')" :message="queryError" retryable
        :retry-label="t('common.retry')" :retrying="isQuerying" @retry="queryKey" />
      <div v-if="isQuerying && !resultData" class="key-loading">
        <PSkeleton shape="rect" height="96px" />
        <PSkeleton :lines="4" />
      </div>
      <PEmptyState
        v-else-if="!queryError && !inputError && !resultData"
        class="key-first-use"
        data-test="key-usage-empty"
        icon="key"
        :title="t('keyUsage.emptyTitle')"
        :description="t('keyUsage.emptyDescription')"
      />
      <div v-if="resultData" class="key-results" :aria-busy="isQuerying">
        <PInlineAlert v-if="queryError" tone="warning" :title="t('keyUsage.refreshFailed')" urgent>
          {{ queryError }}
          <template #actions><PButton :loading="isQuerying" @click="queryKey">{{ t('common.retry') }}</PButton></template>
        </PInlineAlert>
        <section v-if="statusInfo" class="key-section key-overview" aria-labelledby="key-status">
          <div class="key-section-header">
            <h2 id="key-status" dir="auto">{{ statusInfo.label }}</h2>
            <PBadge :tone="statusInfo.isActive ? 'success' : 'danger'">{{ statusInfo.statusText }}</PBadge>
          </div>
          <div v-if="quotaItems.length" class="key-quota-grid">
            <div v-for="(item, index) in quotaItems" :key="`${item.title}-${index}`" class="key-quota">
              <div class="key-quota-heading"><PIcon :name="item.iconType" size="small" /><span>{{ item.title }}</span></div>
              <strong>{{ item.amount }}</strong>
              <template v-if="!item.isBalance">
                <PProgress :label="item.title" :value="item.pct" :value-text="item.amount" :tone="usageTone(item.pct)" />
                <div class="key-quota-caption">
                  <span>{{ t('keyUsage.used') }} {{ displayPcts[index] ?? item.pct }}%</span>
                  <span v-if="item.resetAt && formatResetTime(item.resetAt)"><PIcon name="clock" size="small" />{{ formatResetTime(item.resetAt) }}</span>
                </div>
              </template>
            </div>
          </div>
        </section>

        <section v-if="detailRows.length" class="key-section" aria-labelledby="key-details">
          <h2 id="key-details">{{ t('keyUsage.detailInfo') }}</h2>
          <dl class="key-details">
            <div v-for="row in detailRows" :key="row.label">
              <dt><PIcon :name="row.icon" size="small" />{{ row.label }}</dt>
              <dd :data-tone="row.tone" dir="auto">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="usageStatCells.length" class="key-section" aria-labelledby="key-stats">
          <h2 id="key-stats">{{ t('keyUsage.tokenStats') }}</h2>
          <div class="key-stats"><PStat v-for="cell in usageStatCells" :key="cell.label" :label="cell.label" :value="cell.value" /></div>
        </section>

        <section v-if="showDailyUsage" class="key-section" aria-labelledby="key-daily">
          <div class="key-section-header">
            <h2 id="key-daily">{{ t('keyUsage.dailyDetail') }}</h2>
            <PSegmentedControl :model-value="dailyUsageDays" :options="dailyUsageOptions" :label="t('keyUsage.dailyDetail')"
              :disabled="isQuerying" data-test="usage-days" @update:model-value="setDailyUsageDays" />
          </div>
          <KeyUsageBreakdown v-if="dailyUsageRows.length" :caption="t('keyUsage.dailyDetail')" :identity="t('keyUsage.date')"
            :columns="dailyColumns" :rows="dailyRows" />
          <PEmptyState v-else :title="t('keyUsage.noDailyUsage')" compact />
        </section>

        <section class="key-section" aria-labelledby="key-models">
          <div class="key-section-header">
            <h2 id="key-models">{{ t('keyUsage.modelStats') }}</h2>
            <PSegmentedControl :model-value="currentRange" :options="dateRanges" :label="t('keyUsage.dateRange')"
              :disabled="isQuerying" data-test="usage-range" @update:model-value="setDateRange" />
          </div>
          <form v-if="currentRange === 'custom'" class="key-custom-range" @submit.prevent="queryKey">
            <PFormField v-slot="field" :label="t('keyUsage.startDate')"><PInput :id="field.controlId" v-model="customStartDate" :disabled="isQuerying" type="date" data-test="usage-start" /></PFormField>
            <PFormField v-slot="field" :label="t('keyUsage.endDate')"><PInput :id="field.controlId" v-model="customEndDate" :disabled="isQuerying" type="date" data-test="usage-end" /></PFormField>
            <PButton type="submit" :loading="isQuerying" data-test="usage-apply">{{ t('keyUsage.apply') }}</PButton>
          </form>
          <KeyUsageBreakdown v-if="modelRows.length" :caption="t('keyUsage.modelStats')" :identity="t('keyUsage.model')"
            :columns="modelColumns" :rows="modelRows" />
          <PEmptyState v-else :title="t('keyUsage.noModelUsage')" compact />
        </section>
      </div>
    </main>

    <footer>
      <span>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</span>
      <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { PBadge, PButton, PEmptyState, PErrorState, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PPageHeader, PProgress, PSegmentedControl, PSkeleton, PStat, type IconName, type Tone } from '@/components/passion'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'
import KeyUsageBreakdown from '@/components/usage/KeyUsageBreakdown.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { buildGatewayUrl } from '@/api/client'
import { formatDateLocalInput } from '@/utils/format'
import { sanitizeUrl } from '@/utils/url'

const { t, locale } = useI18n()
const appStore = useAppStore()
const appearance = usePassionAppearance()
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

// ==================== Site Settings (same as HomeView) ====================

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Passion')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))

const currentYear = computed(() => new Date().getFullYear())

// ==================== Key Query State ====================

const apiKey = ref('')
const keyInput = ref<InstanceType<typeof PInput>>()
const inputError = ref('')
const queryError = ref('')
const keyVisible = ref(false)
const isQuerying = ref(false)
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const resultData = ref<any>(null)
const now = ref(new Date())
let resetTimer: ReturnType<typeof setInterval> | null = null

// ==================== Date Range State ====================

type DateRangeKey = 'today' | '7d' | '30d' | 'custom'
const currentRange = ref<DateRangeKey>('today')
const customStartDate = ref('')
const customEndDate = ref('')
const dailyUsageDays = ref<7 | 30 | 90>(30)

const dateRanges = computed(() => [
  { value: 'today' as const, label: t('keyUsage.dateRangeToday') },
  { value: '7d' as const, label: t('keyUsage.dateRange7d') },
  { value: '30d' as const, label: t('keyUsage.dateRange30d') },
  { value: 'custom' as const, label: t('keyUsage.dateRangeCustom') },
])

const dailyUsageOptions = computed(() => [
  { value: 7 as const, label: t('keyUsage.dateRange7d') },
  { value: 30 as const, label: t('keyUsage.dateRange30d') },
  { value: 90 as const, label: t('keyUsage.dateRange90d') },
])

function setDateRange(key: DateRangeKey) {
  currentRange.value = key
  if (key !== 'custom') {
    queryKey()
  }
}

function getDateParams(): string {
  const now = new Date()
  const params = new URLSearchParams()

  if (currentRange.value === 'custom') {
    if (customStartDate.value && customEndDate.value) {
      params.set('start_date', customStartDate.value)
      params.set('end_date', customEndDate.value)
    }
  } else {
    const end = formatDateLocalInput(now)
    let start: string
    switch (currentRange.value) {
      case 'today': start = end; break
      case '7d': start = formatDateLocalInput(new Date(now.getTime() - 7 * 86400000)); break
      case '30d': start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000)); break
      default: start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000))
    }
    params.set('start_date', start)
    params.set('end_date', end)
  }
  params.set('days', String(dailyUsageDays.value))
  params.set('timezone', getBrowserTimezone())
  return params.toString()
}

function setDailyUsageDays(days: 7 | 30 | 90) {
  if (dailyUsageDays.value === days) return
  dailyUsageDays.value = days
  if (resultData.value && apiKey.value.trim()) {
    queryKey()
  }
}

// Only the first quota read animates; the progress and dollar amounts are always current.

let unmounted = false
const displayPcts = ref<number[]>([])
let animationVersion = 0
let animationFrame: number | undefined
let animationDelay: ReturnType<typeof setTimeout> | undefined

interface QuotaItem {
  title: string
  pct: number
  amount: string
  isBalance?: boolean
  iconType: 'clock' | 'calendar' | 'dollar'
  resetAt?: string | null
}

function stopAnimation() {
  animationVersion++
  if (animationFrame !== undefined) cancelAnimationFrame(animationFrame)
  if (animationDelay !== undefined) clearTimeout(animationDelay)
  animationFrame = undefined
  animationDelay = undefined
}

function animatePercentages(items: QuotaItem[]) {
  stopAnimation()
  const version = animationVersion
  const targets = items.map(item => item.isBalance ? 0 : item.pct)
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches || document.hidden || !targets.some(Boolean)) {
    displayPcts.value = targets
    return
  }
  displayPcts.value = items.map(() => 0)

  nextTick(() => {
    if (unmounted || version !== animationVersion) return
    animationFrame = requestAnimationFrame(() => {
      if (unmounted || version !== animationVersion) return
      animationDelay = setTimeout(() => {
        if (unmounted || version !== animationVersion) return

        // Animate percentage numbers
        const duration = 1000
        const startTime = performance.now()

        function tick() {
          if (unmounted || version !== animationVersion) return
          const elapsed = performance.now() - startTime
          const p = Math.min(elapsed / duration, 1)
          const ease = 1 - Math.pow(1 - p, 3)
          displayPcts.value = targets.map(target => Math.round(ease * target))
          if (p < 1) animationFrame = requestAnimationFrame(tick)
        }
        animationFrame = requestAnimationFrame(tick)
      }, 50)
    })
  })
}

// ==================== Computed Data ====================

const statusInfo = computed(() => {
  const data = resultData.value
  if (!data) return null

  if (data.mode === 'quota_limited') {
    const isValid = data.isValid !== false
    const statusMap: Record<string, string> = {
      active: t('keyUsage.active'),
      quota_exhausted: t('keyUsage.quotaExhausted'),
      expired: t('keyUsage.expired'),
    }
    return {
      label: t('keyUsage.quotaMode'),
      statusText: statusMap[data.status] || data.status || t('common.unknown'),
      isActive: isValid && data.status === 'active',
    }
  }

  return {
    label: data.planName || t('keyUsage.walletBalance'),
    statusText: t('keyUsage.active'),
    isActive: true,
  }
})

const quotaItems = computed<QuotaItem[]>(() => {
  const data = resultData.value
  if (!data) return []

  const items: QuotaItem[] = []

  if (data.mode === 'quota_limited') {
    if (data.quota) {
      const pct = data.quota.limit > 0 ? Math.min(Math.round((data.quota.used / data.quota.limit) * 100), 100) : 0
      items.push({ title: t('keyUsage.totalQuota'), pct, amount: `${usd(data.quota.used)} / ${usd(data.quota.limit)}`, iconType: 'dollar' })
    }
    if (data.rate_limits) {
      const windowLabels: Record<string, string> = { '5h': t('keyUsage.limit5h'), '1d': t('keyUsage.limitDaily'), '7d': t('keyUsage.limit7d') }
      const windowIcons: Record<string, 'clock' | 'calendar'> = { '5h': 'clock', '1d': 'calendar', '7d': 'calendar' }
      for (const rl of data.rate_limits) {
        const pct = rl.limit > 0 ? Math.min(Math.round((rl.used / rl.limit) * 100), 100) : 0
        items.push({
          title: windowLabels[rl.window] || rl.window,
          pct,
          amount: `${usd(rl.used)} / ${usd(rl.limit)}`,
          iconType: windowIcons[rl.window] || 'clock',
          resetAt: rl.reset_at,
        })
      }
    }
  } else {
    if (data.subscription) {
      const sub = data.subscription
      const limits = [
        { label: t('keyUsage.limitDaily'), usage: sub.daily_usage_usd, limit: sub.daily_limit_usd },
        { label: t('keyUsage.limitWeekly'), usage: sub.weekly_usage_usd, limit: sub.weekly_limit_usd },
        { label: t('keyUsage.limitMonthly'), usage: sub.monthly_usage_usd, limit: sub.monthly_limit_usd },
      ]
      for (const l of limits) {
        if (l.limit != null && l.limit > 0) {
          const pct = Math.min(Math.round((l.usage / l.limit) * 100), 100)
          items.push({ title: l.label, pct, amount: `${usd(l.usage)} / ${usd(l.limit)}`, iconType: 'calendar' })
        }
      }
    }
    if (!data.subscription && data.balance != null) {
      items.push({ title: t('keyUsage.walletBalance'), pct: 0, amount: usd(data.balance), isBalance: true, iconType: 'dollar' })
    }
  }

  return items
})

interface DetailRow {
  icon: IconName
  label: string
  value: string
  tone?: Tone
}

function usageTone(pct: number): Tone {
  if (pct > 90) return 'danger'
  if (pct > 70) return 'warning'
  return 'brand'
}

const detailRows = computed<DetailRow[]>(() => {
  const data = resultData.value
  if (!data) return []

  const rows: DetailRow[] = []

  if (data.mode === 'quota_limited') {
    if (data.quota) {
      const remainColor = data.quota.remaining <= 0 ? 'danger'
        : data.quota.remaining < data.quota.limit * 0.1 ? 'warning'
        : 'success'
      rows.push({
        icon: 'shield', label: t('keyUsage.remainingQuota'), value: usd(data.quota.remaining), tone: remainColor,
      })
    }
    if (data.expires_at) {
      const daysLeft = data.days_until_expiry
      let expiryStr = formatDate(data.expires_at)
      if (daysLeft != null) {
        expiryStr += daysLeft > 0 ? ` ${t('keyUsage.daysLeft', { days: daysLeft })}` : daysLeft === 0 ? ` ${t('keyUsage.todayExpires')}` : ''
      }
      rows.push({
        icon: 'calendar', label: t('keyUsage.expiresAt'), value: expiryStr,
      })
    }
  } else {
    rows.push({
      icon: 'check',
      // 订阅功能关闭后这一行只会是「钱包余额」，标签改用不带「订阅」字样的「计费方式」。
      label: subscriptionFeatureEnabled.value ? t('keyUsage.subscriptionType') : t('keyUsage.billingType'),
      value: data.planName || t('keyUsage.walletBalance'),
    })

    if (data.subscription?.expires_at) {
      rows.push({
        icon: 'calendar', label: t('keyUsage.subscriptionExpires'), value: formatDate(data.subscription.expires_at),
      })
    }

    const remainColor = data.remaining != null
      ? (data.remaining <= 0 ? 'danger' : data.remaining < 10 ? 'warning' : 'success')
      : undefined
    rows.push({
      icon: 'shield', label: t('keyUsage.remainingQuota'), value: usd(data.remaining), tone: remainColor,
    })
  }

  return rows
})

interface StatCell {
  label: string
  value: string
}

const usageStatCells = computed<StatCell[]>(() => {
  const usage = resultData.value?.usage
  if (!usage) return []

  const today = usage.today || {}
  const total = usage.total || {}

  return [
    { label: t('keyUsage.todayRequests'), value: fmtNum(today.requests) },
    { label: t('keyUsage.todayInputTokens'), value: fmtNum(today.input_tokens) },
    { label: t('keyUsage.todayOutputTokens'), value: fmtNum(today.output_tokens) },
    { label: t('keyUsage.todayTokens'), value: fmtNum(today.total_tokens) },
    { label: t('keyUsage.todayCacheCreation'), value: fmtNum(today.cache_creation_tokens) },
    { label: t('keyUsage.todayCacheRead'), value: fmtNum(today.cache_read_tokens) },
    { label: t('keyUsage.todayCost'), value: usd(today.actual_cost) },
    { label: t('keyUsage.rpmTpm'), value: `${fmtNum(usage.rpm)} / ${fmtNum(usage.tpm)}` },
    { label: t('keyUsage.totalRequests'), value: fmtNum(total.requests) },
    { label: t('keyUsage.totalInputTokens'), value: fmtNum(total.input_tokens) },
    { label: t('keyUsage.totalOutputTokens'), value: fmtNum(total.output_tokens) },
    { label: t('keyUsage.totalTokensLabel'), value: fmtNum(total.total_tokens) },
    { label: t('keyUsage.totalCacheCreation'), value: fmtNum(total.cache_creation_tokens) },
    { label: t('keyUsage.totalCacheRead'), value: fmtNum(total.cache_read_tokens) },
    { label: t('keyUsage.totalCost'), value: usd(total.actual_cost) },
    { label: t('keyUsage.avgDuration'), value: usage.average_duration_ms != null ? `${Math.round(usage.average_duration_ms)} ms` : '-' },
  ]
})

interface UsageRow {
  requests: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cost: number
  actual_cost?: number | null
}

interface DailyUsageRow extends UsageRow {
  date: string
  cache_write_tokens: number
}

interface ModelUsageRow extends UsageRow {
  model: string
  cache_creation_tokens: number
  total_tokens: number
}

const dailyUsageRows = computed<DailyUsageRow[]>(() => {
  const rows = resultData.value?.daily_usage
  return Array.isArray(rows) ? rows : []
})

const showDailyUsage = computed(() => Boolean(resultData.value && Array.isArray(resultData.value.daily_usage)))
const sharedColumns = computed(() => [t('keyUsage.requests'), t('keyUsage.inputTokens'), t('keyUsage.outputTokens')])
const dailyColumns = computed(() => [...sharedColumns.value, t('keyUsage.cacheReadTokens'), t('keyUsage.cacheWriteTokens'), t('keyUsage.cost')])
const modelColumns = computed(() => [...sharedColumns.value, t('keyUsage.cacheCreationTokens'), t('keyUsage.cacheReadTokens'), t('keyUsage.totalTokens'), t('keyUsage.cost')])
const sharedCells = (row: UsageRow) => [fmtNum(row.requests), fmtNum(row.input_tokens), fmtNum(row.output_tokens)]
const dailyRows = computed(() => dailyUsageRows.value.map(row => ({
  id: row.date, label: row.date,
  cells: [...sharedCells(row), fmtNum(row.cache_read_tokens), fmtNum(row.cache_write_tokens), usd(row.actual_cost ?? row.cost)],
})))
const modelRows = computed(() => {
  const rows: ModelUsageRow[] = Array.isArray(resultData.value?.model_stats) ? resultData.value.model_stats : []
  return rows.map((row, index) => ({
    id: `${index}-${row.model}`, label: row.model || '-',
    cells: [...sharedCells(row), fmtNum(row.cache_creation_tokens), fmtNum(row.cache_read_tokens), fmtNum(row.total_tokens), usd(row.actual_cost ?? row.cost)],
  }))
})

// ==================== Utility Functions ====================

function usd(value: number | null | undefined): string {
  if (value == null || value < 0) return '-'
  return '$' + Number(value).toFixed(2)
}

function fmtNum(val: number | null | undefined): string {
  if (val == null) return '-'
  return val.toLocaleString()
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '-'
  const d = new Date(iso)
  const loc = locale.value === 'zh' ? 'zh-CN' : 'en-US'
  return d.toLocaleDateString(loc, { year: 'numeric', month: 'long', day: 'numeric' })
}

function getBrowserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

// ==================== API Query ====================

let queryController: AbortController | undefined

function clearPreviousQuery() {
  stopAnimation()
  inputError.value = ''
  queryError.value = ''
  resultData.value = null
  displayPcts.value = []
}

async function fetchUsage(key: string, signal: AbortSignal) {
  const dateParams = getDateParams()
  const url = buildGatewayUrl('/v1/usage') + (dateParams ? '?' + dateParams : '')
  const res = await fetch(url, {
    headers: { 'Authorization': 'Bearer ' + key },
    signal,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    const msg = body?.error?.message || body?.message || `${t('keyUsage.queryFailed')} (${res.status})`
    throw new Error(msg)
  }
  return await res.json()
}

async function queryKey() {
  if (isQuerying.value) return
  const key = apiKey.value.trim()
  if (!key) {
    inputError.value = t('keyUsage.enterApiKey')
    keyInput.value?.focus()
    return
  }

  inputError.value = ''
  queryError.value = ''
  const controller = new AbortController()
  queryController = controller
  isQuerying.value = true
  const refreshing = resultData.value !== null

  try {
    const data = await fetchUsage(key, controller.signal)
    if (unmounted || controller.signal.aborted || key !== apiKey.value.trim()) return
    resultData.value = data
    if (refreshing) {
      stopAnimation()
      displayPcts.value = quotaItems.value.map(item => item.pct)
    } else {
      animatePercentages(quotaItems.value)
    }
  } catch (err) {
    if (unmounted || controller.signal.aborted || key !== apiKey.value.trim()) return
    const message = (err as Error).message || t('keyUsage.queryFailedRetry')
    queryError.value = message.split(key).join('***')
  } finally {
    queryController = undefined
    isQuerying.value = false
  }
}

// ==================== Lifecycle ====================

function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  const shouldUseDark =
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', shouldUseDark)
  appStore.syncThemeFromDocument()
}

function formatResetTime(resetAt: string | null | undefined): string {
  if (!resetAt) return ''
  const diff = new Date(resetAt).getTime() - now.value.getTime()
  if (diff <= 0) return t('keyUsage.resetNow')
  const days = Math.floor(diff / 86400000)
  const hours = Math.floor((diff % 86400000) / 3600000)
  const mins = Math.floor((diff % 3600000) / 60000)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

onMounted(() => {
  initTheme()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
  resetTimer = setInterval(() => { now.value = new Date() }, 60000)
})

onUnmounted(() => {
  unmounted = true
  queryController?.abort()
  stopAnimation()
  if (resetTimer) clearInterval(resetTimer)
})
</script>

<style scoped>
.key-usage-page {
  display: flex;
  flex-direction: column;
  min-height: 100dvh;
  background: var(--p-color-canvas);
}

.key-usage-header {
  position: sticky;
  z-index: var(--p-layer-navigation);
  top: 0;
  border-block-end: 1px solid var(--p-color-border-subtle);
  background: var(--p-color-surface);
}

nav, main, footer {
  width: 100%;
  max-width: 1200px;
  margin-inline: auto;
  padding-inline: var(--p-gutter);
}

nav, .site, .key-section-header, .key-quota-heading, .key-quota-caption,
.key-quota-caption span, .key-details dt, footer {
  display: flex;
  align-items: center;
  gap: var(--p-space-8);
}

nav { min-height: var(--p-size-header); }

.site {
  min-width: 0;
  margin-inline-end: auto;
  color: var(--p-color-text);
  font: var(--p-type-section);
  text-decoration: none;
}

.site:hover { color: var(--p-color-brand); }
.site img { flex: none; }
.site span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.docs-link { flex: none; color: var(--p-color-text-secondary); }

main {
  flex: 1;
  padding-block: 48px 64px;
}

main :deep(.p-page-header) {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--p-space-24);
  margin-block: 0;
}

main :deep(.p-page-title) {
  color: var(--p-color-text);
  font: var(--p-type-page);
  letter-spacing: 0;
}

main :deep(.p-page-description) {
  max-width: 56ch;
  margin-block-start: var(--p-space-8);
  color: var(--p-color-text-secondary);
}

.key-query {
  max-width: 100%;
  margin-block-start: var(--p-space-32);
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}

.key-query-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: stretch;
  gap: var(--p-space-12);
}

.key-query-row :deep(.p-input) { padding-inline-end: var(--p-space-2); background: var(--p-color-surface-muted); }
.key-query-row :deep(.p-input > .p-icon) { color: var(--p-color-text-secondary); }
.key-query-row :deep(input) { font-family: var(--p-font-mono); }

.key-loading, .key-results {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-32);
  margin-block-start: var(--p-space-32);
}

.key-first-use {
  min-height: 11rem;
  margin-block-start: var(--p-space-24);
  align-content: center;
}

.key-section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-16);
  padding-block-start: 28px;
  border-block-start: 1px solid var(--p-color-border-subtle);
}

.key-section-header { justify-content: space-between; flex-wrap: wrap; gap: var(--p-space-12); }
.key-section-header h2, .key-section > h2 { font: var(--p-type-section); }

.key-quota-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr));
  gap: var(--p-space-12);
}

.key-quota {
  display: grid;
  gap: var(--p-space-12);
  align-content: start;
  min-width: 0;
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  transition: border-color var(--p-motion-control), background-color var(--p-motion-control);
}

.key-quota:hover { border-color: var(--p-color-border-control); background: var(--p-color-surface-raised); }
.key-quota-heading, .key-quota-caption { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.key-quota-heading .p-icon { color: var(--p-color-brand); }
.key-quota strong { color: var(--p-color-text); font: var(--p-type-section); }
.key-quota-caption { justify-content: space-between; flex-wrap: wrap; }
.key-quota-caption span { gap: var(--p-space-4); }

.key-details { display: grid; }
.key-details > div { display: flex; justify-content: space-between; align-items: baseline; gap: var(--p-space-16); padding-block: var(--p-space-12); }
.key-details > div + div { border-block-start: 1px solid var(--p-color-border-subtle); }
.key-details dt { color: var(--p-color-text-secondary); }
.key-details dd { text-align: end; font-weight: 500; }
.key-details dd[data-tone=success] { color: var(--p-color-success); }
.key-details dd[data-tone=warning] { color: var(--p-color-warning); }
.key-details dd[data-tone=danger] { color: var(--p-color-danger); }

.key-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-24) var(--p-space-16); }
.key-stats :deep(.p-stat) { min-width: 0; }
.key-stats :deep(.p-stat dd) { color: var(--p-color-text); font: var(--p-type-section); }
.key-custom-range { display: flex; gap: var(--p-space-12); align-items: end; flex-wrap: wrap; }
.key-custom-range > .p-field { min-width: 0; flex: 0 1 190px; }

footer {
  justify-content: space-between;
  flex-wrap: wrap;
  padding-block: var(--p-space-24);
  border-block-start: 1px solid var(--p-color-border-subtle);
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
}

footer a { color: var(--p-color-primary); }

@media (prefers-reduced-motion: reduce) {
  .key-quota { transition: none; }
}

@media (max-width: 760px) {
  main { padding-block: var(--p-space-32) 48px; }
  main :deep(.p-page-header) { align-items: flex-start; flex-direction: column; gap: var(--p-space-12); }
  .key-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .key-custom-range { display: grid; grid-template-columns: minmax(0, 1fr); }
  .key-section-header :deep(.p-segment) { width: 100%; flex-wrap: wrap; }
  .key-section-header :deep(.p-segment span) { padding-inline: var(--p-space-6); }
}

@media (max-width: 640px) {
  .key-query-row { grid-template-columns: minmax(0, 1fr); }
  .key-query-row :deep(.key-query-submit) { width: 100%; }
  .key-first-use :deep(span) { max-width: 34ch; }
}

@media (max-width: 420px) {
  nav, main, footer { padding-inline: var(--p-layout-page-padding-phone); }
  main { padding-block-start: var(--p-space-24); }
  main :deep(.p-page-title) { font-size: 1.375rem; line-height: 1.35; }
  .key-query { padding: var(--p-space-12); }
  .key-stats { gap: var(--p-space-16) var(--p-space-12); }
  .key-details > div { align-items: flex-start; flex-direction: column; gap: var(--p-space-4); }
  .key-details dd { text-align: start; }
}
</style>
