<script setup lang="ts">
import { computed, getCurrentInstance, ref, watch } from 'vue'
import { PEmptyState, PIcon } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import AvailableChannelOfferingCard from './AvailableChannelOfferingCard.vue'
import AvailableChannelBrandIcon from './AvailableChannelBrandIcon.vue'
import AvailableChannelPlatformBadge from './AvailableChannelPlatformBadge.vue'
import type { CatalogModelListEntry, CatalogModelOffering, CatalogPriceValue } from './availableChannelCatalog'
import { compareOfferingPrice, formatCatalogMoney, formatCatalogMoneyRange, summarizeOfferingPrice } from './availableChannelPriceDisplay'

const props = withDefaults(defineProps<{ entries: CatalogModelListEntry[]; headingLevel?: 'h2' | 'h3' }>(), { headingLevel: 'h2' })
const { t } = useI18n()
const expanded = ref(new Set<string>())
const uid = `available-model-list-${getCurrentInstance()?.uid ?? 0}`

const activeKeys = computed(() => new Set(props.entries.map((entry) => entry.key)))
function isExpanded(key: string) { return expanded.value.has(key) }
function toggle(key: string) {
  const next = new Set(expanded.value)
  next.has(key) ? next.delete(key) : next.add(key)
  expanded.value = next
}
function representative(entry: CatalogModelListEntry): CatalogModelOffering | null {
  return entry.offerings.find((offering) => offering.hasPricing) ?? entry.offerings[0] ?? null
}
function price(offering: CatalogModelOffering, currency: '$' | '¥') {
  const summary = summarizeOfferingPrice(offering)
  if (summary.kind === 'tiered') return t('availableChannels.catalog.tieredSummary')
  if (summary.kind === 'unpriced') return t('availableChannels.catalog.unpriced')
  const formatted = currency === '$'
    ? formatCatalogMoney(summary.value?.official ?? null, summary.scale, currency)
    : formatCatalogMoneyRange(summary.value?.site, summary.value?.siteMax, summary.scale, currency)
  return formatted === '-' ? t('availableChannels.catalog.unpriced') : `${formatted} ${t(`availableChannels.catalog.${summary.unitKey}`)}`
}
function comparison(offering: CatalogModelOffering) { return compareOfferingPrice(offering) }
function platform(entry: CatalogModelListEntry) { return entry.platforms[0] || 'AI' }
function dimensionValue(value: CatalogPriceValue, currency: '$' | '¥', scale: number) {
  return currency === '$'
    ? formatCatalogMoney(value.official, scale, currency)
    : formatCatalogMoneyRange(value.site, value.siteMax, scale, currency)
}
function priceDimensions(offering: CatalogModelOffering) {
  const tokenDimensions = [
    ['input', offering.prices.input], ['output', offering.prices.output],
    ['cacheWrite', offering.prices.cacheWrite], ['cacheRead', offering.prices.cacheRead],
    ['imageInput', offering.prices.imageInput], ['imageOutput', offering.prices.imageOutput],
  ] as const
  const rows: Array<{ label: string; value: CatalogPriceValue; scale: number }> = tokenDimensions
    .filter((entry): entry is [typeof entry[0], CatalogPriceValue] => entry[1] != null && (entry[1].official != null || entry[1].site != null || entry[1].siteMax != null))
    .map(([label, value]) => ({ label, value, scale: 1_000_000 }))
  if (offering.prices.request && (offering.prices.request.official != null || offering.prices.request.site != null || offering.prices.request.siteMax != null)) {
    rows.push({ label: offering.model.billingMode === 'image' ? 'priceImage' : 'priceRequest', value: offering.prices.request, scale: 1 })
  }
  return rows.slice(0, 4)
}
function detailsId(key: string) {
  let hash = 2166136261
  for (let index = 0; index < key.length; index += 1) {
    hash ^= key.charCodeAt(index)
    hash = Math.imul(hash, 16777619)
  }
  // Keep the exact encoded key alongside the readable hash. The hash keeps IDs
  // compact for normal keys, while the encoded key makes collisions impossible
  // even for adversarial model names that share an FNV-1a digest.
  return `${uid}-details-${(hash >>> 0).toString(36)}-${encodeURIComponent(key)}`
}

// Keep only still-present stable keys after parent list refresh/reorder.
watch(activeKeys, (keys) => { expanded.value = new Set([...expanded.value].filter((key) => keys.has(key))) }, { immediate: true })
</script>

<template>
  <section v-if="entries.length" data-testid="available-model-list" class="model-catalog">
    <component :is="headingLevel" class="sr-only">{{ t('availableChannels.catalog.modelColumn') }}</component>
    <div data-testid="model-card-grid" class="grid model-grid">
      <article v-for="entry in entries" :key="entry.key" data-testid="model-card" class="model-card-surface">
        <header>
          <AvailableChannelBrandIcon :platform="platform(entry)" />
          <div>
            <component :is="headingLevel === 'h2' ? 'h3' : 'h4'">{{ entry.name }}</component>
            <div class="platforms">
              <AvailableChannelPlatformBadge v-for="item in entry.platforms" :key="item" :platform="item" />
            </div>
          </div>
        </header>
        <div v-if="representative(entry)" data-testid="model-price-summary" class="summary">
          <div class="site-row">
            <div data-testid="representative-site">
              <span>{{ t('availableChannels.catalog.sitePrice') }}</span>
              <p data-testid="primary-site-price" class="site-price">{{ price(representative(entry)!, '¥') }}</p>
            </div>
            <span v-if="comparison(representative(entry)!).savingsText != null" data-testid="savings-badge" class="savings">
              {{ t('availableChannels.catalog.savePercent', { count: comparison(representative(entry)!).savingsText! }) }}
            </span>
          </div>
          <div data-testid="representative-official" class="official-row">
            <span>{{ t('availableChannels.catalog.officialPrice') }}</span>
            <span data-testid="primary-official-price" :class="{ 'line-through': comparison(representative(entry)!).savingsText != null }">{{ price(representative(entry)!, '$') }}</span>
            <span>{{ t('availableChannels.catalog.representativePrice') }}</span>
          </div>
          <div v-if="priceDimensions(representative(entry)!).length" class="dimensions">
            <div><span /><span>{{ t('availableChannels.catalog.officialPrice') }}</span><span>{{ t('availableChannels.catalog.sitePrice') }}</span></div>
            <div v-for="dimension in priceDimensions(representative(entry)!)" :key="dimension.label" data-testid="price-dimension-row">
              <span>{{ t('availableChannels.catalog.' + dimension.label) }}</span>
              <span>{{ dimensionValue(dimension.value, '$', dimension.scale) }}</span>
              <strong>{{ dimensionValue(dimension.value, '¥', dimension.scale) }}</strong>
            </div>
          </div>
        </div>
        <p v-else class="unpriced">{{ t('availableChannels.catalog.unpriced') }}</p>
        <div class="counts">
          <span>{{ t('availableChannels.catalog.channelsCount', { count: entry.channelCount }) }}</span>
          <span>{{ t('availableChannels.catalog.groupsCount', { count: entry.groupCount }) }}</span>
          <span>{{ entry.offerings.length }} {{ t('availableChannels.catalog.offeringsColumn') }}</span>
        </div>
        <button type="button" data-testid="model-offering-toggle" class="offering-toggle min-h-11"
          :aria-expanded="isExpanded(entry.key)" :aria-controls="detailsId(entry.key)" @click="toggle(entry.key)"
          @keydown.enter.prevent="toggle(entry.key)" @keydown.space.prevent="toggle(entry.key)">
          <span>{{ isExpanded(entry.key) ? t('availableChannels.catalog.hideOfferings') : t('availableChannels.catalog.showOfferings', { count: entry.offerings.length }) }}</span>
          <PIcon name="chevronDown" size="small" />
        </button>
        <div v-if="isExpanded(entry.key)" :id="detailsId(entry.key)" data-testid="offering-details">
          <AvailableChannelOfferingCard v-for="offering in entry.offerings" :key="offering.key" :offering="offering" />
        </div>
      </article>
    </div>
  </section>
  <PEmptyState v-else data-testid="model-list-empty" compact :title="t('availableChannels.catalog.noModels')" />
</template>

<style scoped>
.model-catalog { min-width: 0; container: channel-models / inline-size; }
.model-grid { grid-template-columns: minmax(0, 1fr); align-items: start; gap: 16px; }
@container channel-models (min-width: 656px) { .model-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@container channel-models (min-width: 992px) { .model-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
.model-card-surface {
  content-visibility: auto;
  contain-intrinsic-size: auto 30rem;
  color: var(--p-color-text);
  background: var(--p-color-surface);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  overflow: hidden;
  overflow-wrap: anywhere;
  min-width: 0;
  font: var(--p-type-body);
  font-variant-numeric: tabular-nums;
}
header, .platforms, .site-row, .official-row, .counts, .offering-toggle { display: flex; gap: 8px; align-items: center; }
header { padding: 16px; gap: 12px; }
header h3, header h4 { font: var(--p-type-section); }
.platforms, .counts, .official-row, .site-row { flex-wrap: wrap; row-gap: 4px; }
.platforms { margin-top: 4px; }
.summary, .counts, .unpriced { margin-inline: 16px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.site-row { justify-content: space-between; }
.site-price { font: var(--p-type-section); color: var(--p-color-text); }
.savings { color: var(--p-color-success); background: var(--p-color-success-soft); padding: 2px 6px; border-radius: var(--p-radius-small); }
.official-row { margin-top: 4px; }
.dimensions { border-top: 1px solid var(--p-color-border-subtle); margin-top: 12px; padding-top: 8px; }
.dimensions > div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, .95fr) minmax(0, 1.5fr); align-items: baseline; gap: 6px; text-align: end; padding-block: 3px; }
.dimensions > div > :first-child { text-align: start; }
.dimensions > div:not(:first-child) > :not(:first-child) { font-family: var(--p-font-mono); }
.dimensions strong { color: var(--p-color-text); }
.counts { margin-block: 12px; }
.offering-toggle { width: 100%; justify-content: space-between; color: var(--p-color-brand); border-top: 1px solid var(--p-color-border-subtle); padding: 8px 16px; font: var(--p-type-label); }
.offering-toggle:hover { background: var(--p-color-hover); }
.offering-toggle:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: -2px; }
.offering-toggle[aria-expanded="true"] > :last-child { transform: rotate(180deg); }
.unpriced { color: var(--p-color-warning); }
</style>
