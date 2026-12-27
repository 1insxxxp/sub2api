<template>
  <div class="plaza-pricing-table">
    <PTable :caption="caption || t('modelPlaza.title')">
      <colgroup><col class="identity-col" /></colgroup>
      <colgroup v-for="side in sides" :key="side"><col /><col /><col class="cache-col" /></colgroup>
      <colgroup><col class="rate-col" /></colgroup>
      <thead>
        <tr>
          <th rowspan="2" scope="col">{{ t('modelPlaza.table.model') }}</th>
          <th v-for="side in sides" :key="side" :class="side" colspan="3" scope="colgroup">
            {{ priceTitle(side) }} <span>{{ t('modelPlaza.table.unitPerMillion') }}</span>
          </th>
          <th rowspan="2" scope="col" data-align="end">{{ t('modelPlaza.table.rate') }}</th>
        </tr>
        <tr>
          <template v-for="side in sides" :key="side">
            <th v-for="field in fields" :key="field" :class="side" scope="col" data-align="end">{{ fieldLabel(field) }}</th>
          </template>
        </tr>
      </thead>
      <tbody>
        <tr v-for="{ model: m, period, key, prices } in rows" :key="key"
          :data-paid="priceTitle('paid')" :data-official="priceTitle('official')"
          :data-unit="t('modelPlaza.table.unitPerMillion')">
          <td class="identity">
            <div class="model-name">
              <span>{{ m.name }}</span>
              <PIconButton icon="copy" size="compact" :label="t('modelPlaza.table.copyModelId', { model: m.name })"
                @click="copyToClipboard(m.name)" />
            </div>
            <div class="flags">
              <PBadge v-if="period" :title="timePricingRowHint(m)" tone="brand">
                <span v-if="m.time_pricing?.weekdays_only">{{ t('modelPlaza.table.timePricingWeekdays') }}</span>
                {{ formatTimeWindow(period) }}
              </PBadge>
              <PBadge v-if="platform && m.platform !== platform">{{ platformLabel(m.platform) }}</PBadge>
              <PBadge v-if="billingMode(m) !== BILLING_MODE_TOKEN">{{ billingModeLabel(m) }}</PBadge>
              <PBadge v-if="m.long_context_basis === 'marginal'" :title="t('modelPlaza.table.tierHintMarginal')">
                {{ t('modelPlaza.table.marginalBadge') }}
              </PBadge>
              <PBadge v-for="([effort, multiplier]) in reasoningEffortMultipliers(m)" :key="effort" tone="warning"
                :title="t('modelPlaza.table.reasoningMultiplierHint', { effort, multiplier })" :data-reasoning-effort="effort">
                {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
              </PBadge>
            </div>
          </td>
          <template v-for="price in prices" :key="price.side">
            <td v-if="price.side === 'paid' && billingMode(m) !== BILLING_MODE_TOKEN" class="paid by-request" colspan="3" data-align="end">
              <template v-if="requestIntervals(m).length">
                <div v-for="(iv, idx) in requestIntervals(m)" :key="idx">
                  <span class="hint">{{ tierLabel(iv) }}</span> {{ paidRequestPrice(m, iv.per_request_price) }}
                  <span class="hint">{{ perUnitSuffix(m) }}</span>
                </div>
              </template>
              <template v-else-if="m.pricing?.per_request_price != null">
                {{ paidRequestPrice(m, m.pricing.per_request_price) }} <span class="hint">{{ perUnitSuffix(m) }}</span>
              </template>
              <template v-else>-</template>
            </td>
            <template v-else>
              <td v-for="field in fields" :key="field" :class="price.side" :data-field="field" :data-label="fieldLabel(field)" data-align="end">
                <template v-if="field === 'cache'">
                  <div v-for="(iv, idx) in price.cache" :key="idx" class="cache-values"
                    :class="{ 'leading-5': price.tieredCache }" :title="price.tieredCache ? price.hint : undefined"
                    :data-tier="price.tieredCache ? tierLabel(price.intervals[idx]) : undefined">
                    <template v-if="hasCachePricing(iv)">
                      <span><span class="hint">{{ t(price.tieredCache ? 'modelPlaza.table.cacheWriteShort' : 'modelPlaza.table.cacheWrite') }} 5m</span> {{ price.format(iv.cache_write_price) }}</span>
                      <span v-if="iv.cache_write_1h_price != null">(1h {{ price.format(iv.cache_write_1h_price) }})</span>
                      <span v-if="iv.cache_write_12h_price != null">(12h {{ price.format(iv.cache_write_12h_price) }})</span>
                      <span><span class="hint">{{ t(price.tieredCache ? 'modelPlaza.table.cacheReadShort' : 'modelPlaza.table.cacheRead') }}</span> {{ price.format(iv.cache_read_price) }}</span>
                    </template>
                    <template v-else>-</template>
                  </div>
                  <template v-if="!price.cache.length">-</template>
                </template>
                <template v-else-if="price.intervals.length">
                  <div v-for="(iv, idx) in price.intervals" :key="idx" class="leading-5"
                    :data-tier="field === 'output' ? tierLabel(iv) : undefined" :title="price.hint">
                    <span v-if="field === 'input'" class="hint" :title="price.hint">{{ tierLabel(iv) }}</span>
                    {{ price.format(field === 'input' ? iv.input_price : iv.output_price) }}
                  </div>
                </template>
                <template v-else>{{ price.format(field === 'input' ? price.base?.input_price : price.base?.output_price) }}</template>
              </td>
            </template>
          </template>
          <td class="rate" data-align="end" :data-label="t('modelPlaza.table.rate')">
            <strong v-if="period" :title="t('modelPlaza.table.timePricingRateHint', { rate: effectiveRate, multiplier: period.multiplier })">{{ periodRate(period) }}x</strong>
            <b v-else-if="usesIndependentMediaRate(m)">{{ requestRate(m) }}x</b>
            <template v-else-if="hasCustomRate">
              <s class="line-through">{{ rateMultiplier }}x</s> <strong>{{ effectiveRate }}x</strong>
            </template>
            <b v-else>{{ effectiveRate }}x</b>
          </td>
        </tr>
      </tbody>
    </PTable>
    <div class="plaza-mobile-cards" :aria-label="caption || t('modelPlaza.title')">
      <article v-for="{ model: m, period, key, prices } in rows" :key="key" class="plaza-mobile-card">
        <header class="mobile-card-header">
          <div class="mobile-card-identity">
            <div class="model-name">
              <span>{{ m.name }}</span>
              <PIconButton icon="copy" size="compact" :label="t('modelPlaza.table.copyModelId', { model: m.name })"
                @click="copyToClipboard(m.name)" />
            </div>
            <div class="flags">
              <PBadge v-if="period" :title="timePricingRowHint(m)" tone="brand">
                <span v-if="m.time_pricing?.weekdays_only">{{ t('modelPlaza.table.timePricingWeekdays') }}</span>
                {{ formatTimeWindow(period) }}
              </PBadge>
              <PBadge v-if="platform && m.platform !== platform">{{ platformLabel(m.platform) }}</PBadge>
              <PBadge v-if="billingMode(m) !== BILLING_MODE_TOKEN">{{ billingModeLabel(m) }}</PBadge>
              <PBadge v-if="m.long_context_basis === 'marginal'">{{ t('modelPlaza.table.marginalBadge') }}</PBadge>
            </div>
          </div>
          <div class="mobile-card-rate">
            <span>{{ t('modelPlaza.table.rate') }}</span>
            <strong v-if="period">{{ periodRate(period) }}x</strong>
            <b v-else-if="usesIndependentMediaRate(m)">{{ requestRate(m) }}x</b>
            <template v-else-if="hasCustomRate">
              <s>{{ rateMultiplier }}x</s><strong>{{ effectiveRate }}x</strong>
            </template>
            <b v-else>{{ effectiveRate }}x</b>
          </div>
        </header>
        <div class="mobile-price-columns">
          <section v-for="price in prices" :key="price.side" class="mobile-price-side" :class="price.side">
            <header class="mobile-price-side-header">
              <strong>{{ priceTitle(price.side) }}</strong>
              <span>{{ t('modelPlaza.table.unitPerMillion') }}</span>
            </header>
            <div v-if="price.side === 'paid' && billingMode(m) !== BILLING_MODE_TOKEN" class="mobile-price-request">
              <template v-if="requestIntervals(m).length">
                <div v-for="(iv, idx) in requestIntervals(m)" :key="idx">
                  <span class="hint">{{ tierLabel(iv) }}</span> {{ paidRequestPrice(m, iv.per_request_price) }}
                  <span class="hint">{{ perUnitSuffix(m) }}</span>
                </div>
              </template>
              <template v-else-if="m.pricing?.per_request_price != null">
                {{ paidRequestPrice(m, m.pricing.per_request_price) }} <span class="hint">{{ perUnitSuffix(m) }}</span>
              </template>
              <template v-else>-</template>
            </div>
            <template v-else>
              <div v-for="field in fields" :key="field" class="mobile-price-field">
                <span class="mobile-price-label">{{ fieldLabel(field) }}</span>
                <div class="mobile-price-value">
                  <template v-if="field === 'cache'">
                    <div v-for="(iv, idx) in price.cache" :key="idx" class="cache-values"
                      :class="{ 'leading-5': price.tieredCache }"
                      :data-tier="price.tieredCache ? tierLabel(price.intervals[idx]) : undefined">
                      <template v-if="hasCachePricing(iv)">
                        <span><span class="hint">{{ t(price.tieredCache ? 'modelPlaza.table.cacheWriteShort' : 'modelPlaza.table.cacheWrite') }} 5m</span> {{ price.format(iv.cache_write_price) }}</span>
                        <span v-if="iv.cache_write_1h_price != null">(1h {{ price.format(iv.cache_write_1h_price) }})</span>
                        <span v-if="iv.cache_write_12h_price != null">(12h {{ price.format(iv.cache_write_12h_price) }})</span>
                        <span><span class="hint">{{ t(price.tieredCache ? 'modelPlaza.table.cacheReadShort' : 'modelPlaza.table.cacheRead') }}</span> {{ price.format(iv.cache_read_price) }}</span>
                      </template>
                      <template v-else>-</template>
                    </div>
                    <template v-if="!price.cache.length">-</template>
                  </template>
                  <template v-else-if="price.intervals.length">
                    <div v-for="(iv, idx) in price.intervals" :key="idx" class="leading-5" :data-tier="field === 'output' ? tierLabel(iv) : undefined">
                      <span v-if="field === 'input'" class="hint">{{ tierLabel(iv) }}</span>
                      {{ price.format(field === 'input' ? iv.input_price : iv.output_price) }}
                    </div>
                  </template>
                  <template v-else>{{ price.format(field === 'input' ? price.base?.input_price : price.base?.output_price) }}</template>
                </div>
              </div>
            </template>
          </section>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PIconButton, PTable } from '@/components/passion'
import { useClipboard } from '@/composables/useClipboard'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { platformLabel } from '@/utils/platformColors'
import {
  BILLING_MODE_TOKEN,
  BILLING_MODE_IMAGE,
  BILLING_MODE_VIDEO,
  REASONING_EFFORT_LEVELS,
  type BillingMode
} from '@/constants/channel'
import type { PlazaModel, PlazaTimePricingPeriod } from '@/api/modelPlaza'
import type { UserPricingInterval } from '@/api/channels'

function reasoningEffortMultipliers(model: PlazaModel): [string, number][] {
  const multipliers = model.pricing?.reasoning_effort_multipliers
  return REASONING_EFFORT_LEVELS.flatMap(effort => {
    const multiplier = multipliers?.[effort]
    return typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier > 0
      ? [[effort, multiplier] as [string, number]]
      : []
  })
}

const props = defineProps<{
  models: PlazaModel[]
  caption?: string
  platform?: string
  /** 分组默认倍率。 */
  rateMultiplier: number
  /** 用户专属倍率;与默认不同,实付价按此计算并划线展示原倍率。 */
  userRateMultiplier?: number | null
  /** 生图独立倍率:true 时图片计费模型的实付倍率取 imageRateMultiplier,不取分组/专属倍率。 */
  imageRateIndependent?: boolean
  imageRateMultiplier?: number | null
  /** 视频独立倍率开启时，覆盖分组/用户专属倍率，与后端视频计费保持一致。 */
  videoRateIndependent?: boolean
  videoRateMultiplier?: number | null
  /**
   * 高峰窗口描述(含倍率与服务器时区标注),空串/缺省 = 分组未启用高峰。
   * 表格所有价格均为不含高峰因子的口径,该窗口仅用于分时时段行的 tooltip 披露:
   * 与高峰重叠的部分实付还会再乘高峰倍率。
   */
  peakWindow?: string
  peakRateMultiplier?: number | null
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

const sides = ['paid', 'official'] as const
const fields = ['input', 'output', 'cache'] as const
type Side = typeof sides[number]
const priceTitle = (side: Side) => t(`modelPlaza.table.${side}Price`)
const fieldLabel = (field: typeof fields[number]) => t(`modelPlaza.table.${field}`)

const PER_MILLION = 1_000_000

/**
 * 展示顺序:
 * 1. token 计费的排在前,按图/按次计费的沉到末尾——它们的官方 token 价与实付的按张/按次价不同量纲,混排无意义;
 * 2. 组内按官方输出价从高到低,无官方价的排最后;
 * 3. 同价按名称降序(新版本号在前,如 gpt-5.6 先于 gpt-5.5)。
 */
const sortedModels = computed(() => {
  return [...props.models].sort((a, b) => {
    const ta = billingMode(a) === BILLING_MODE_TOKEN
    const tb = billingMode(b) === BILLING_MODE_TOKEN
    if (ta !== tb) return ta ? -1 : 1
    const pa = a.official_pricing?.output_price ?? null
    const pb = b.official_pricing?.output_price ?? null
    if (pa != null && pb != null && pa !== pb) return pb - pa
    if (pa != null && pb == null) return -1
    if (pa == null && pb != null) return 1
    return b.name.localeCompare(a.name)
  })
})

const effectiveRate = computed(() => props.userRateMultiplier ?? props.rateMultiplier)
const hasCustomRate = computed(
  () => props.userRateMultiplier != null && props.userRateMultiplier !== props.rateMultiplier
)

function billingMode(m: PlazaModel): BillingMode {
  return (m.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode
}

function billingModeLabel(m: PlazaModel): string {
  return billingMode(m) === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perImage')
    : t('modelPlaza.table.perRequest')
}

/** 价格统一保底 2 位小数,更长的有效小数原样保留。 */
const MIN_DECIMALS = 2

/** 表格行:每个模型一行标准价;配置了分时倍率的模型再按时段各加一行。 */
const rows = computed(() =>
  sortedModels.value.flatMap(model => {
    const columns = sides.map(side => {
      const base = side === 'paid' ? model.pricing : model.official_pricing
      const intervals = side === 'paid' ? tokenIntervals(model) : officialIntervals(model)
      const tieredCache = hasTierCachePricing(intervals)
      const cache = tieredCache ? intervals : base && hasCachePricing(base) ? [base] : []
      const hint = side === 'paid' ? tierHint(model) : t('modelPlaza.table.tierHint')
      return { side, base, intervals, tieredCache, cache, hint }
    })
    return [null, ...timePeriods(model)].map((period, index) => ({
      model, period, key: `${model.platform}:${model.name}:${index}`,
      prices: columns.map(column => ({
        ...column,
        format: column.side === 'paid' ? (value?: number | null) => paidPerMillion(value, period) : official
      }))
    }))
  })
)

/** 时段行的生效倍率 = 生效倍率 × 时段倍率(去掉浮点噪声)。 */
function periodRate(period: PlazaTimePricingPeriod): number {
  return Math.round(effectiveRate.value * period.multiplier * 1000) / 1000
}

/** 实付价 = 渠道单价 × 生效倍率(时段行再乘时段倍率),按 $/1M token 展示。 */
function paidPerMillion(value: number | null | undefined, period: PlazaTimePricingPeriod | null = null): string {
  if (value == null) return '-'
  const rate = period ? periodRate(period) : effectiveRate.value
  return formatScaled(value * rate, PER_MILLION, MIN_DECIMALS)
}

/** 图片和视频分别使用对应的独立倍率开关。 */
function usesIndependentMediaRate(m: PlazaModel): boolean {
  return (billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true) ||
    (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true)
}

/** 非 token 行的生效倍率，图片和视频可分别覆盖通用倍率。 */
function requestRate(m: PlazaModel): number {
  if (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true) {
    return Math.max(0, props.videoRateMultiplier ?? 1)
  }
  return billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true
    ? (props.imageRateMultiplier ?? 1)
    : effectiveRate.value
}

/** 非 token 单价乘该行生效倍率，不换算为每百万 token。 */
function paidRequestPrice(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * requestRate(m), 1, MIN_DECIMALS)
}

/** 官方参考价不乘倍率。 */
function official(value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value, PER_MILLION, MIN_DECIMALS)
}

/** 非 token 计费的单位后缀:按图片 → “/ 张”,按次 → “/ 次”。 */
function perUnitSuffix(m: PlazaModel): string {
  return billingMode(m) === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perUnitImage')
    : t('modelPlaza.table.perUnitRequest')
}

function hasCachePricing(o: Pick<UserPricingInterval, 'cache_write_price' | 'cache_read_price' | 'cache_write_1h_price' | 'cache_write_12h_price'>): boolean {
  return o.cache_write_price != null || o.cache_read_price != null || o.cache_write_1h_price != null || o.cache_write_12h_price != null
}

/** 分时倍率时段(后端只给出倍率 ≠ 1 的时段,已升序)。 */
function timePeriods(m: PlazaModel): PlazaTimePricingPeriod[] {
  return m.time_pricing?.periods ?? []
}

/**
 * 时段行 tooltip:仅工作日生效的配置换用带周末回落说明的文案;
 * 分组启用高峰倍率时追加披露——本行价格不含高峰因子,与高峰窗口重叠的部分实付再乘高峰倍率。
 */
function timePricingRowHint(m: PlazaModel): string {
  const key = m.time_pricing?.weekdays_only
    ? 'modelPlaza.table.timePricingRowHintWeekdays'
    : 'modelPlaza.table.timePricingRowHint'
  let hint = t(key, { timezone: m.time_pricing?.timezone })
  if (props.peakWindow) {
    hint += t('modelPlaza.table.timePricingRowHintPeak', {
      window: props.peakWindow,
      multiplier: props.peakRateMultiplier ?? 1
    })
  }
  return hint
}

/** “00:30–08:30”;整分钟的 HH:mm:ss 省略秒。 */
function formatTimeWindow(p: PlazaTimePricingPeriod): string {
  const clock = (v: string) => v.replace(/^(\d{2}:\d{2}):00$/, '$1')
  return `${clock(p.start_time)}–${clock(p.end_time)}`
}

/** 上下文档位按下限升序展示(后端已升序,此处兜底)。 */
function sortByContext(intervals: UserPricingInterval[]): UserPricingInterval[] {
  return [...intervals].sort((a, b) => a.min_tokens - b.min_tokens)
}

/** token 模式的阶梯定价(内联进输入/输出/缓存列)。 */
function tokenIntervals(m: PlazaModel): UserPricingInterval[] {
  return sortByContext(m.pricing?.intervals ?? []).map(iv => resolveIntervalPrices(iv, m.pricing!))
}

/** 官方阶梯(后端按目录规则合成,不受分组开关影响)。 */
function officialIntervals(m: PlazaModel): UserPricingInterval[] {
  return sortByContext(m.official_pricing?.intervals ?? [])
}

/** 任一档带缓存价才按档渲染缓存列;否则沿用平价的写入/读取两行。 */
function hasTierCachePricing(intervals: UserPricingInterval[]): boolean {
  return intervals.some((iv) =>
    iv.cache_write_price != null || iv.cache_write_1h_price != null || iv.cache_write_12h_price != null || iv.cache_read_price != null ||
    iv.cache_write_multiplier != null || iv.cache_read_multiplier != null
  )
}

/** 档位说明:整单按档计价,或(平台旧规则)仅超出部分按档计价。 */
function tierHint(m: PlazaModel): string {
  return m.long_context_basis === 'marginal'
    ? t('modelPlaza.table.tierHintMarginal')
    : t('modelPlaza.table.tierHint')
}


/** 按次/按图模式的阶梯定价(仅保留配了按次价的档位)。 */
function requestIntervals(m: PlazaModel): UserPricingInterval[] {
  return (m.pricing?.intervals ?? []).filter((iv) => iv.per_request_price != null)
}

/**
 * 档位标签:优先后端/管理员给出的 tier_label,否则按区间生成统一形态——
 * 有上限为「≤上限」,末档为「>下限」;档位升序排列,相邻的 ≤100K / ≤200K 即表示 (100K,200K]。
 */
function tierLabel(iv: UserPricingInterval): string {
  if (iv.tier_label) return iv.tier_label
  const { min_tokens: min, max_tokens: max } = iv
  return max == null ? `>${formatTokenCount(min)}` : `≤${formatTokenCount(max)}`
}

function formatTokenCount(n: number): string {
  if (n >= 1_000_000) return `${trimZero(n / 1_000_000)}M`
  if (n >= 1_000) return `${trimZero(n / 1_000)}K`
  return String(n)
}

function trimZero(n: number): string {
  return String(Math.round(n * 100) / 100)
}
</script>

<style scoped>
.plaza-pricing-table { container: prices / inline-size; min-width: 0; }
.plaza-pricing-table :deep(.p-table-scroll) {
  overflow-x: auto;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.plaza-pricing-table :deep(.p-table) { table-layout: fixed; }
.identity-col { width: 23%; }
.cache-col { width: 17%; }
.rate-col { width: 8%; }
.plaza-pricing-table th, .plaza-pricing-table td { padding: var(--p-space-8); vertical-align: middle; }
.plaza-pricing-table thead th { background: var(--p-color-surface-muted); border-bottom: 1px solid var(--p-color-border-subtle); }
.plaza-pricing-table tbody tr + tr td { border-top: 1px solid var(--p-color-border-subtle); }
.plaza-pricing-table tbody tr:hover { background: var(--p-color-hover); }
.plaza-pricing-table th[colspan] { text-align: center; }
th span, .hint, .rate s, [data-tier]::before, [data-label]::before { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.plaza-pricing-table .paid { background: var(--p-color-surface-muted); }
.plaza-pricing-table th.paid, strong { color: var(--p-color-brand); }
td:not(.identity) { font: var(--p-type-code); }
td.paid { font-weight: 600; }
td.official { color: var(--p-color-text-secondary); }
.model-name, .flags { display: flex; align-items: center; gap: var(--p-space-4); }
.model-name { font-weight: 600; }
.model-name span { min-width: 0; overflow-wrap: anywhere; }
.model-name button { flex: none; color: var(--p-color-text-secondary); }
.flags { flex-wrap: wrap; }
.flags:not(:empty) { margin-top: var(--p-space-4); }
.cache-values { display: flex; justify-content: flex-end; flex-wrap: wrap; column-gap: var(--p-space-6); font-size: 0.75rem; }
.cache-values > span { min-width: 0; }
[data-tier]::before { content: attr(data-tier); margin-inline-end: var(--p-space-4); }
.cache-values[data-tier]::before { flex-basis: 100%; margin: 0; }
.leading-5 + .leading-5 { margin-top: var(--p-space-4); }
.plaza-mobile-cards { display: none; }
@container prices (max-width: 960px) {
  .plaza-pricing-table :deep(.p-table), tbody { display: block; }
  colgroup { display: none; }
  thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  tbody { display: grid; gap: var(--p-space-12); }
  tbody tr {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    overflow: hidden;
    border: 1px solid var(--p-color-border-subtle);
    border-radius: var(--p-radius-surface);
    background: var(--p-color-surface);
  }
  .plaza-pricing-table td { min-width: 0; height: auto; border: 0; padding: var(--p-space-6) var(--p-space-8); }
  .plaza-pricing-table .identity { grid-area: 1 / 1 / 2 / 4; align-self: center; padding: var(--p-space-12); }
  .model-name { justify-content: space-between; }
  .plaza-pricing-table .rate { grid-area: 1 / 4; align-self: center; padding: var(--p-space-12) var(--p-space-12) var(--p-space-12) var(--p-space-6); }
  .paid, tbody tr::before { grid-column: 1 / 3; }
  .official, tbody tr::after { grid-column: 3 / 5; }
  tbody tr::before, tbody tr::after {
    grid-row: 2;
    white-space: pre-line;
    font: var(--p-type-caption);
    padding: var(--p-space-8);
    text-align: end;
    background: var(--p-color-surface-muted);
    border-top: 1px solid var(--p-color-border-subtle);
  }
  tbody tr::before { content: attr(data-paid) '\A' attr(data-unit); color: var(--p-color-brand); background: var(--p-color-surface-muted); }
  tbody tr:has(.by-request)::before { content: attr(data-paid); }
  tbody tr::after { content: attr(data-official) '\A' attr(data-unit); color: var(--p-color-text-secondary); }
  [data-field="input"] { grid-row: 3; }
  [data-field="output"] { grid-row: 4; }
  [data-field="cache"] { grid-row: 5; }
  .by-request { grid-row: 3 / 6; }
  .plaza-pricing-table td[data-field] { padding: var(--p-space-8); }
  .plaza-pricing-table td[data-field].paid { background: var(--p-color-surface-muted); }
  .plaza-pricing-table td[data-field].official { background: var(--p-color-surface); }
  [data-label]::before { display: block; content: attr(data-label); }
  .cache-values { flex-direction: column; align-items: flex-end; }
  .cache-values > span { max-width: 100%; }
}
@container prices (max-width: 639px) {
  .plaza-pricing-table :deep(.p-table-scroll) { display: none; }
  .plaza-mobile-cards { display: grid; gap: var(--p-space-12); }
  .plaza-mobile-card {
    min-width: 0;
    overflow: hidden;
    border: 1px solid var(--p-color-border-subtle);
    border-radius: var(--p-radius-surface);
    background: var(--p-color-surface);
  }
  .mobile-card-header { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--p-space-8); padding: var(--p-space-12); }
  .mobile-card-identity { min-width: 0; }
  .mobile-card-identity .model-name { align-items: start; }
  .mobile-card-identity .model-name span { font: var(--p-type-label); font-weight: 600; }
  .mobile-card-rate { display: grid; align-content: start; justify-items: end; gap: 2px; min-width: 3.5rem; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
  .mobile-card-rate strong, .mobile-card-rate b { color: var(--p-color-brand); font: var(--p-type-label); }
  .mobile-card-rate s { color: var(--p-color-text-secondary); }
  .mobile-price-columns { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); border-block-start: 1px solid var(--p-color-border-subtle); }
  .mobile-price-side { min-width: 0; }
  .mobile-price-side + .mobile-price-side { border-inline-start: 1px solid var(--p-color-border-subtle); }
  .mobile-price-side-header { display: grid; gap: 2px; padding: var(--p-space-8); text-align: center; color: var(--p-color-text-secondary); background: var(--p-color-surface-muted); font: var(--p-type-caption); }
  .mobile-price-side.paid .mobile-price-side-header strong { color: var(--p-color-brand); }
  .mobile-price-request, .mobile-price-field { min-width: 0; padding: var(--p-space-8); border-block-start: 1px solid var(--p-color-border-subtle); }
  .mobile-price-request { min-height: 10rem; text-align: end; font: var(--p-type-code); }
  .mobile-price-field { display: grid; gap: 4px; min-height: 4rem; }
  .mobile-price-label { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
  .mobile-price-value { min-width: 0; text-align: end; overflow-wrap: anywhere; font: var(--p-type-code); }
  .mobile-price-value .cache-values { align-items: end; }
  .mobile-price-value .leading-5 + .leading-5 { margin-top: var(--p-space-2); }
}
@container prices (min-width: 560px) and (max-width: 960px) {
  .plaza-pricing-table td[data-field] { padding-inline: var(--p-space-12); }
  [data-field]::before { float: inline-start; }
  tbody tr::before, tbody tr::after { white-space: normal; padding-inline: var(--p-space-12); }
  .cache-values { flex-direction: row; margin-inline-start: var(--p-space-48); }
  .cache-values[data-tier]::before { flex-basis: auto; }
}
</style>
