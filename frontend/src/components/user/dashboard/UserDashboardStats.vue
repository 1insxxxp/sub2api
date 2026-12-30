<template>
  <section class="dashboard-stats">
    <div class="dashboard-stat-grid" :class="{ simple: isSimple }">
      <PStat v-if="!isSimple" :label="t('dashboard.balance')" :value="'$' + formatBalance(balance)" :trend="t('common.available')" />
      <PStat :label="t('dashboard.apiKeys')" :value="stats.total_api_keys ?? 0" :trend="(stats.active_api_keys ?? 0) + ' ' + t('common.active')" />
      <PStat :label="t('dashboard.todayRequests')" :value="formatNumber(stats.today_requests ?? 0)"
        :trend="t('common.total') + ' ' + formatNumber(stats.total_requests ?? 0)" />
      <div class="cost-stat">
        <PStat :label="t('dashboard.todayCost')" :value="'$' + formatCost(stats.today_actual_cost ?? 0)"
          :unit="t('dashboard.actual')" />
        <p>{{ t('dashboard.standard') }} ${{ formatCost(stats.today_cost ?? 0) }}</p>
        <p class="cost-total">
          {{ t('common.total') }}
          <span :title="t('dashboard.actual')"><span class="cost-label">{{ t('dashboard.actual') }}</span> ${{ formatCost(stats.total_actual_cost ?? 0) }}</span>
          <span class="cost-divider"> / </span>
          <span :title="t('dashboard.standard')"><span class="cost-label">{{ t('dashboard.standard') }}</span> ${{ formatCost(stats.total_cost ?? 0) }}</span>
        </p>
      </div>
    </div>
    <div class="dashboard-stat-grid secondary">
      <div v-for="period in periods" :key="period">
        <PStat :label="t(period === 'today' ? 'dashboard.todayTokens' : 'dashboard.totalTokens')" :value="formatTokens(stats[`${period}_tokens`] ?? 0)" />
        <div class="token-details">
          <span>{{ t('dashboard.input') }} <span>{{ formatTokens(stats[`${period}_input_tokens`] ?? 0) }}</span></span>
          <span>{{ t('dashboard.output') }} <span>{{ formatTokens(stats[`${period}_output_tokens`] ?? 0) }}</span></span>
          <span>{{ t('dashboard.cache') }} <span>{{ formatTokens((stats[`${period}_cache_creation_tokens`] ?? 0) + (stats[`${period}_cache_read_tokens`] ?? 0)) }}</span></span>
        </div>
      </div>
      <PStat :label="t('dashboard.performance')" :value="formatTokens(stats.rpm ?? 0)" unit="RPM" :trend="formatTokens(stats.tpm ?? 0) + ' TPM'" />
      <PStat :label="t('dashboard.avgResponse')" :value="formatDuration(stats.average_duration_ms ?? 0)" :trend="t('dashboard.averageTime')" />
    </div>
    <details v-if="!isSimple && platformCards.length" class="dashboard-platforms" open>
      <summary>{{ t('dashboard.platformBreakdown') }} <span>{{ t('dashboard.platformCount', { count: platformCount }) }}</span></summary>
      <div class="platform-grid">
        <article v-for="item in platformCards" :key="item.platform" data-testid="platform-card" :data-platform="item.platform">
          <header>
            <PlatformIcon v-if="!item.isOther" :platform="item.platform as GroupPlatform" :class="platformIconClass(item.platform)" size="sm" />
            <strong>{{ item.isOther ? t('dashboard.platformOther') : platformLabel(item.platform) }}</strong>
            <strong :title="t('dashboard.actual')">${{ formatCost(item.total_actual_cost) }}</strong>
          </header>
          <dl>
            <div><dt>{{ t('dashboard.todayCost') }}</dt><dd>${{ formatCost(item.today_actual_cost) }}</dd></div>
            <div><dt>{{ t('dashboard.requests') }}</dt><dd>{{ item.total_requests > 0 ? formatNumber(item.total_requests) : '-' }}</dd></div>
            <div><dt>{{ t('dashboard.tokens') }}</dt><dd>{{ item.total_tokens > 0 ? formatTokens(item.total_tokens) : '-' }}</dd></div>
          </dl>
          <div v-if="!item.isOther && hasAnyLimit(item.quota)" class="quota">
            <h3>{{ t('dashboard.platformQuota.title') }}</h3>
            <div v-for="window in quotaWindows(item.quota)" :key="window.key">
              <p><span>{{ t('dashboard.platformQuota.' + window.key) }}</span>
                <span v-if="window.limit === 0" class="disabled">{{ t('dashboard.platformQuota.disabled') }}</span>
                <span v-else>${{ formatUsd(window.usage) }} / ${{ formatUsd(window.limit) }}</span>
              </p>
              <PProgress :label="t('dashboard.platformQuota.' + window.key)" :value="window.percent" :tone="window.tone"
                :value-text="window.limit === 0 ? t('dashboard.platformQuota.disabled') : undefined" />
              <p v-if="window.limit && window.reset">{{ t('dashboard.platformQuota.resetsAt', { time: formatResetTime(window.reset) }) }}</p>
            </div>
          </div>
        </article>
      </div>
    </details>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PProgress, PStat, type Tone } from '@/components/passion'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformIconClass } from '@/utils/platformColors'
import type { PlatformDashboardStats, UserDashboardStats as UserStatsType } from '@/api/usage'
import { formatTokenCount } from '@/utils/format'
import type { GroupPlatform, PlatformQuotaItem } from '@/types'

interface FusedPlatformCard {
  platform: string
  total_actual_cost: number
  today_actual_cost: number
  total_requests: number
  total_tokens: number
  isOther?: boolean
  quota?: PlatformQuotaItem
}

const props = defineProps<{
  stats: UserStatsType
  balance: number
  isSimple: boolean
  platformQuotas?: PlatformQuotaItem[] | null
}>()
const { t } = useI18n()
const periods = ['today', 'total'] as const

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
  typesafe: 'TypeSafe / Jev',
}

const platformLabel = (p: string) => PLATFORM_LABELS[p] ?? p

// 处理"各平台之和 < 总值"的差值：后端按平台聚合时过滤了无法归属平台的行
// （group 与 account 都缺 platform）。这里把差值作为"其他"卡片显式展示，
// 避免 Row 1 总值与 Row 3 平台拆分加总对不上、用户困惑。
const OTHER_THRESHOLD = 0.0001
const platformCards = computed<FusedPlatformCard[]>(() => {
  // 建立 by_platform Map
  const byPlat = new Map<string, PlatformDashboardStats>()
  for (const item of props.stats?.by_platform ?? []) byPlat.set(item.platform, item)

  // 建立 quota Map。三档全空的记录不产生卡片，挂到卡片上也不渲染配额区。
  const byQuota = new Map<string, PlatformQuotaItem>()
  for (const q of props.platformQuotas ?? []) byQuota.set(q.platform, q)

  // 卡片集合 = 有用量的平台 ∪ 至少配置了一档限额的平台。
  // 三档全空的限额记录等价于不限额，不单独产生卡片。
  // 后端 by_platform / quota 接口均不会返回 platform='__other__'，
  // 无需显式排除；__other__ 由下方差值补差逻辑单独追加。
  const platforms = new Set<string>(byPlat.keys())
  for (const [platform, q] of byQuota) {
    if (hasAnyLimit(q)) platforms.add(platform)
  }

  const PLATFORM_ORDER = ['anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'typesafe']
  const cards: FusedPlatformCard[] = []

  for (const p of platforms) {
    const stat = byPlat.get(p)
    cards.push({
      platform: p,
      total_actual_cost: stat?.total_actual_cost ?? 0,
      today_actual_cost: stat?.today_actual_cost ?? 0,
      total_requests: stat?.total_requests ?? 0,
      total_tokens: stat?.total_tokens ?? 0,
      quota: byQuota.get(p),
    })
  }

  // 排序：按 PLATFORM_ORDER，未知平台按名称排序
  cards.sort((a, b) => {
    const ai = PLATFORM_ORDER.indexOf(a.platform)
    const bi = PLATFORM_ORDER.indexOf(b.platform)
    if (ai === -1 && bi === -1) return a.platform.localeCompare(b.platform)
    if (ai === -1) return 1
    if (bi === -1) return -1
    return ai - bi
  })

  // __other__ 补差逻辑：只对 by_platform 有 usage 数据的总和计算
  const total = props.stats?.total_actual_cost ?? 0
  const today = props.stats?.today_actual_cost ?? 0
  const sumTotal = cards.reduce((s, c) => s + c.total_actual_cost, 0)
  const sumToday = cards.reduce((s, c) => s + c.today_actual_cost, 0)
  const diffTotal = Math.max(0, total - sumTotal)
  const diffToday = Math.max(0, today - sumToday)

  if (diffTotal > OTHER_THRESHOLD || diffToday > OTHER_THRESHOLD) {
    cards.push({
      platform: '__other__',
      total_actual_cost: diffTotal,
      today_actual_cost: diffToday,
      total_requests: 0,
      total_tokens: 0,
      isOther: true,
    })
  }

  return cards
})

// 标题右侧的平台计数 = 实际渲染的平台卡片数，不含"其他"差额卡。
const platformCount = computed(() => platformCards.value.filter((c) => !c.isOther).length)

// Quota helpers

function quotaWindows(q?: PlatformQuotaItem) {
  if (!q) return []
  return (['daily', 'weekly', 'monthly'] as const).flatMap(key => {
    const limit = q[`${key}_limit_usd`]
    if (limit == null) return []
    const usage = q[`${key}_usage_usd`] ?? 0
    const percent = limit === 0 ? 100 : calcPercent(usage, limit)
    const tone: Tone = percent >= 95 ? 'danger' : percent >= 75 ? 'warning' : 'success'
    return [{ key, limit, usage, percent, tone, reset: q[`${key}_window_resets_at`] }]
  })
}

function hasAnyLimit(q: PlatformQuotaItem | undefined): boolean {
  if (!q) return false
  return q.daily_limit_usd != null || q.weekly_limit_usd != null || q.monthly_limit_usd != null
}

function calcPercent(usage: number, limit: number): number {
  if (!limit || limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((usage / limit) * 100)))
}

// 与 formatBalance 一致使用 Intl.NumberFormat 做半偶舍入，避免 toFixed 在不同 JS 引擎
// 下偶发截断而非四舍五入（与后端展示精度不一致）。
const usdFormatter = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})
function formatUsd(n: number): string {
  if (!Number.isFinite(n)) return '0.00'
  return usdFormatter.format(n)
}

function formatResetTime(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

const formatBalance = (b: number) =>
  new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  }).format(b)

const formatNumber = (n: number) => n.toLocaleString()
const formatCost = (c: number) => c.toFixed(4)
const formatTokens = (t: number) => {
  return formatTokenCount(t)
}
const formatDuration = (ms: number) => ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${ms.toFixed(0)}ms`
</script>

<style scoped>
.dashboard-stats { container: stats / inline-size; min-width: 0; }
.dashboard-stat-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); row-gap: var(--p-space-16); }
.dashboard-stat-grid.simple { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.dashboard-stat-grid > * { padding-inline: var(--p-space-20); min-width: 0; overflow-wrap: anywhere; }
.dashboard-stat-grid > :first-child { padding-inline-start: 0; }
.dashboard-stat-grid > :last-child { padding-inline-end: 0; }
.dashboard-stat-grid > * + * { border-inline-start: 1px solid var(--p-color-border-subtle); }
.secondary, details { margin-top: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); }
.secondary { padding-top: var(--p-space-16); }
.secondary :deep(.p-stat dd:first-of-type) { font: var(--p-type-page); }
.cost-stat :deep(dd:first-of-type) { color: var(--p-color-brand); }
.cost-label { display: none; }
.cost-stat p, .token-details, .dashboard-stat-grid :deep(.p-help), summary span, .quota { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.token-details { display: flex; flex-wrap: wrap; column-gap: var(--p-space-8); }
summary { padding-block: var(--p-space-12); font: var(--p-type-section); cursor: pointer; }
summary span { margin-inline-start: var(--p-space-8); }
.platform-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 232px), 1fr)); gap: var(--p-space-12); }
article { min-width: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); padding: var(--p-space-16); }
header, article dl > div, .quota p { display: flex; align-items: center; gap: var(--p-space-8); justify-content: space-between; }
header strong:first-of-type { margin-inline-end: auto; }
header strong:last-child, dd { text-align: end; }
article dl { display: grid; gap: var(--p-space-4); margin-top: var(--p-space-12); font: var(--p-type-label); }
dt { color: var(--p-color-text-secondary); }
.quota { display: grid; gap: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-8); margin-top: var(--p-space-12); }
.quota progress { display: block; margin-block: var(--p-space-4); }
.disabled { color: var(--p-color-danger); }
@container stats (max-width: 767px) {
  .dashboard-stat-grid, .dashboard-stat-grid.simple {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: var(--p-space-24);
  }
  .dashboard-stat-grid > * { position: relative; }
  .dashboard-stat-grid > :nth-child(n + 3)::before {
    content: '';
    position: absolute;
    inset: calc(-1 * var(--p-space-12)) 0 auto;
    border-block-start: 1px solid var(--p-color-border-subtle);
  }
  .dashboard-stat-grid > :nth-child(odd) { padding-inline: 0 var(--p-space-12); border-inline-start: 0; }
  .dashboard-stat-grid > :nth-child(even) { padding-inline: var(--p-space-12) 0; }
  .dashboard-stat-grid.simple > :last-child { grid-column: 1 / -1; padding: 0; }
  .dashboard-stat-grid :deep(.p-stat dt) { font: var(--p-type-caption); }
  .dashboard-stat-grid :deep(.p-stat dd:first-of-type) {
    margin-block: var(--p-space-2);
    font: var(--p-type-metric);
    font-size: 1.125rem;
    line-height: 1.35;
  }
  .dashboard-stat-grid :deep(.p-stat small) { font: var(--p-type-caption); }
  .cost-total > span { display: inline-block; max-width: 100%; }
  .token-details { display: grid; gap: var(--p-space-2); }
  .token-details > span { display: flex; justify-content: space-between; gap: var(--p-space-4); }
  .token-details > span > span { text-align: end; font-variant-numeric: tabular-nums; }
  summary { font: var(--p-type-label); min-height: var(--p-size-touch-target); }
  article { padding: var(--p-space-12); }
  .platform-grid { gap: var(--p-space-8); }
}
@container stats (max-width: 420px) {
  .cost-total { display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: var(--p-space-4); }
  .cost-total > span { grid-column: 2; }
  .cost-total .cost-divider { display: none; }
  .cost-label { display: inline; }
}
</style>
