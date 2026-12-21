<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CatalogModelOffering, CatalogPriceCollection, CatalogPriceValue, CatalogPricingInterval } from './availableChannelCatalog'
import { formatCatalogMoney, formatCatalogMoneyRange, formatCatalogValueRange } from './availableChannelPriceDisplay'
import { formatAvailableChannelRate } from './availableChannelRateDisplay'
import AvailableChannelPlatformBadge from './AvailableChannelPlatformBadge.vue'

const props = defineProps<{ offering: CatalogModelOffering }>()
const { t } = useI18n()
const catalogKey = 'availableChannels.catalog'

interface Metric { key: string; label: string; value: CatalogPriceValue; scale: number; unit: string }
function hasValue(value: CatalogPriceValue | null): value is CatalogPriceValue {
  return value != null && (value.official != null
    || value.site != null
    || value.siteMax != null
    || value.peakSite != null
    || value.peakSiteMax != null)
}
function metrics(prices: CatalogPriceCollection): Metric[] {
  const token = [
    ['input', prices.input], ['output', prices.output], ['cacheWrite', prices.cacheWrite],
    ['cacheRead', prices.cacheRead], ['imageInput', prices.imageInput], ['imageOutput', prices.imageOutput],
  ] as const
  const result: Metric[] = token.filter((item): item is [typeof item[0], CatalogPriceValue] => hasValue(item[1]))
    .map(([key, value]) => ({ key, label: t(`${catalogKey}.${key}`), value, scale: 1_000_000, unit: t(`${catalogKey}.perMillion`) }))
  if (hasValue(prices.request)) {
    const image = props.offering.model.billingMode === 'image'
    result.push({ key: 'request', label: t(`${catalogKey}.${image ? 'priceImage' : 'priceRequest'}`), value: prices.request, scale: 1, unit: t(`${catalogKey}.${image ? 'perImage' : 'perRequest'}`) })
  }
  return result
}
function officialMoney(value: number | null, scale: number) { return formatCatalogMoney(value, scale, '$') }
function siteMoney(value: CatalogPriceValue, scale: number) { return formatCatalogMoneyRange(value.site, value.siteMax, scale, '¥') }
function peakMoney(value: CatalogPriceValue, scale: number) { return formatCatalogMoneyRange(value.peakSite, value.peakSiteMax, scale, '¥') }
function hasPeak(value: CatalogPriceValue) { return value.peakSite != null || value.peakSiteMax != null }
function tierLabel(interval: CatalogPricingInterval) {
  if (interval.tierLabel) return interval.tierLabel
  const min = new Intl.NumberFormat('en-US').format(interval.minTokens)
  if (interval.maxTokens == null) return t(`${catalogKey}.rangeFrom`, { min })
  return t(`${catalogKey}.rangeBetween`, { min, max: new Intl.NumberFormat('en-US').format(interval.maxTokens) })
}
const directMetrics = computed(() => metrics(props.offering.prices))
const tiers = computed(() => props.offering.intervals.map(interval => ({ ...interval, label: tierLabel(interval), metrics: metrics(interval.prices) })))
const hasAnyPrice = computed(() => directMetrics.value.length > 0 || tiers.value.some(tier => tier.metrics.length > 0))
const effectiveRateRange = computed(() => {
  const minimum = props.offering.model.effectiveRate
  const maximum = props.offering.model.effectiveRateMax ?? minimum
  return formatCatalogValueRange(
    minimum,
    maximum,
    value => `${formatAvailableChannelRate(value)}×`,
  )
})
const sections = computed(() => [
  ...(directMetrics.value.length ? [{ key: 'direct', label: '', metrics: directMetrics.value }] : []),
  ...tiers.value,
])
</script>

<template>
  <article data-testid="flat-offering-card" class="offering-row">
    <header>
      <div class="offering-heading"><h4>{{ offering.channelName }}</h4><AvailableChannelPlatformBadge :platform="offering.platform" /></div>
      <p>{{ offering.groupName }}</p>
      <dl>
        <div><dt>{{ t(catalogKey + '.groupRate') }}</dt><dd>{{ formatAvailableChannelRate(offering.model.normalRate) }}×</dd></div>
        <div><dt>{{ t(catalogKey + '.effectiveRate') }}</dt><dd>{{ effectiveRateRange }}</dd></div>
      </dl>
    </header>
    <div v-for="section in sections" :key="section.key" :data-testid="section.label ? 'pricing-tier-flat' : 'offering-price-table'">
      <h5 v-if="section.label">{{ section.label }}</h5>
      <template v-if="section.metrics.length">
        <div data-testid="offering-price-heading" class="metric-line headings">
          <span /><span>{{ t(catalogKey + '.officialPrice') }}</span><span>{{ t(catalogKey + '.sitePrice') }}</span>
        </div>
        <section v-for="metric in section.metrics" :key="metric.key" data-testid="offering-price-cell" class="metric-line">
          <div>{{ metric.label }}<p>{{ metric.unit }}</p></div>
          <span>{{ officialMoney(metric.value.official, metric.scale) }}</span>
          <div>
            <strong>{{ siteMoney(metric.value, metric.scale) }}</strong>
            <p v-if="hasPeak(metric.value)" class="peak">{{ t(catalogKey + '.peakPrice') }} {{ peakMoney(metric.value, metric.scale) }}</p>
          </div>
        </section>
      </template>
      <p v-else>{{ t(catalogKey + '.unpriced') }}</p>
    </div>
    <p v-if="!hasAnyPrice && !tiers.length" data-testid="offering-unpriced">{{ t(catalogKey + '.unpriced') }}</p>
  </article>
</template>

<style scoped>
.offering-row { padding: 12px 16px; border-top: 1px solid var(--p-color-border-subtle); overflow-wrap: anywhere; background: var(--p-color-surface-muted); font: var(--p-type-caption); }
h4, h5, dd { color: var(--p-color-text); font: var(--p-type-label); }
.offering-heading { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
h5 { margin-block: 12px 4px; }
p, dt, .headings { color: var(--p-color-text-secondary); }
dl { display: flex; justify-content: space-between; gap: 8px; padding-block: 8px; }
dl div:last-child { text-align: end; }
.metric-line { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, .95fr) minmax(0, 1.5fr); align-items: baseline; gap: 6px; padding-block: 6px; text-align: end; }
.metric-line > :first-child { text-align: start; }
section.metric-line { border-top: 1px solid var(--p-color-border-subtle); }
section.metric-line > span, strong, dd { font-family: var(--p-font-mono); }
.peak { color: var(--p-color-warning); }
</style>
