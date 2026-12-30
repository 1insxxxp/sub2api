<template>
  <div class="admin-form-section min-w-0 !space-y-0 p-3" tabindex="-1">
    <!-- Collapsed summary header (clickable) -->
    <div
      class="flex cursor-pointer select-none items-center gap-2"
      @click="collapsed = !collapsed"
    >
      <Icon
        :name="collapsed ? 'chevronRight' : 'chevronDown'"
        size="sm"
        :stroke-width="2"
        class="flex-shrink-0 text-gray-400 transition-transform duration-200"
      />

      <!-- Summary: model tags + billing badge -->
      <div v-if="collapsed" class="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
        <!-- Compact model tags (show first 3) -->
        <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1">
          <span
            v-for="(m, i) in entry.models.slice(0, 3)"
            :key="i"
            class="inline-flex shrink-0 rounded px-1.5 py-0.5 text-xs"
            :class="getPlatformTagClass(props.platform || '')"
          >
            {{ m }}
          </span>
          <span
            v-if="entry.models.length > 3"
            class="whitespace-nowrap text-xs text-gray-400"
          >
            +{{ entry.models.length - 3 }}
          </span>
          <span
            v-if="entry.models.length === 0"
            class="text-xs italic text-gray-400"
          >
            {{ t('admin.channels.form.noModels') }}
          </span>
        </div>

        <!-- Billing mode badge -->
        <span
          class="flex-shrink-0 rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
        >
          {{ billingModeLabel }}
        </span>
        <span
          v-if="hasRequiredModel"
          data-testid="pricing-entry-required"
          class="flex-shrink-0 rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-200"
        >
          {{ t('admin.groups.modelPricing.required') }}
        </span>
      </div>

      <!-- Expanded: show the label "Pricing Entry" or similar -->
      <div v-else class="flex-1 text-xs font-medium text-gray-500 dark:text-gray-400">
        {{ t('admin.channels.form.pricingEntry') }}
      </div>

      <!-- Remove button (always visible, stop propagation) -->
      <button
        v-if="props.removable !== false"
        type="button"
        @click.stop="emit('remove')"
        class="flex-shrink-0 rounded p-1 text-gray-400 hover:text-red-500"
      >
        <Icon name="trash" size="sm" />
      </button>
    </div>

    <!-- Expandable content with transition -->
    <div
      class="collapsible-content"
      :class="{ 'collapsible-content--collapsed': collapsed }"
    >
      <div class="collapsible-inner">
        <div
          v-if="hasRequiredModel"
          data-testid="pricing-entry-required"
          class="mt-3 rounded border border-amber-200 bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-200"
        >
          {{ t('admin.groups.modelPricing.requiredHint', { models: requiredModelNames.join(', ') }) }}
        </div>
        <!-- Header: Models + Billing Mode -->
        <div class="pricing-entry-header mt-3 grid items-start gap-2">
          <div class="pricing-entry-models min-w-0">
            <label class="block text-xs font-medium leading-4 text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.models') }} <span class="text-red-500">*</span>
            </label>
            <div v-if="props.readonlyModels" class="mt-1 break-all text-sm font-medium">{{ entry.models.join(', ') }}</div>
            <ModelTagInput v-else
              :models="entry.models"
              :platform="props.platform"
              @update:models="onModelsUpdate($event)"
              :placeholder="t('admin.channels.form.modelsPlaceholder')"
              class="mt-1"
            />
          </div>
          <div class="min-w-0">
            <label class="block text-xs font-medium leading-4 text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.billingMode') }}
            </label>
            <Select
              :modelValue="entry.billing_mode"
              @update:modelValue="emit('update', {
                ...entry,
                billing_mode: $event as BillingMode,
                intervals: [],
                time_pricing: { ...entry.time_pricing, periods: [] },
              })"
              :options="billingModeOptions"
              class="mt-1"
            />
          </div>
          <div class="min-w-0">
            <label class="block text-xs font-medium leading-4 text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.priceMultiplier') }}
            </label>
            <input
              :value="entry.price_multiplier ?? 1"
              :aria-label="t('admin.channels.form.priceMultiplier')"
              :aria-invalid="!isValidPositiveMultiplier(entry.price_multiplier)"
              data-testid="price-multiplier"
              @input="emitField('price_multiplier', ($event.target as HTMLInputElement).value)"
              type="number"
              step="any"
              min="0"
              class="input mt-1 text-sm"
              placeholder="1"
            />
          </div>
        </div>
        <p v-if="!isValidPositiveMultiplier(entry.price_multiplier)" role="alert" class="mt-1 text-xs text-red-500">
          {{ t('admin.channels.form.priceMultiplierPositive') }}
        </p>

        <!-- Token mode -->
        <div v-if="entry.billing_mode === 'token'">
          <!-- Default prices (fallback when no interval matches) -->
          <label class="mt-3 block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.defaultPrices') }}
            <span class="ml-1 font-normal text-gray-400">$/MTok</span>
          </label>
          <div class="pricing-fields-grid mt-1 grid gap-2">
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.inputPrice') }}</label>
              <input :value="entry.input_price" @input="emitField('input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.outputPrice') }}</label>
              <input :value="entry.output_price" @input="emitField('output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t(props.platform === 'openai' ? 'admin.channels.form.cacheWrite30mPrice' : 'admin.channels.form.cacheWrite5mPrice') }}</label>
              <input :value="entry.cache_write_price" @input="emitField('cache_write_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div v-if="props.platform !== 'openai'">
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.cacheWrite1hPrice') }}</label>
              <input :value="entry.cache_write_1h_price" @input="emitField('cache_write_1h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div v-if="props.platform === 'openai'">
              <label class="text-xs text-gray-400" :title="t('admin.channels.form.cacheWrite12hHint')">{{ t('admin.channels.form.cacheWrite12hPrice') }}</label>
              <input :value="entry.cache_write_12h_price" @input="emitField('cache_write_12h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.cacheReadPrice') }}</label>
              <input :value="entry.cache_read_price" @input="emitField('cache_read_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.imageInputPrice') }}</label>
              <input :value="entry.image_input_price" @input="emitField('image_input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.imageTokenPrice') }}</label>
              <input :value="entry.image_output_price" @input="emitField('image_output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
          </div>

          <div v-if="enableTierMultipliers" class="pricing-fields-grid mt-3 grid gap-2">
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.fastMultiplier') }}</label>
              <input :value="entry.fast_multiplier" @input="emitField('fast_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.flexMultiplier') }}</label>
              <input :value="entry.flex_multiplier" @input="emitField('flex_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
            <div v-if="props.platform === 'openai'">
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.ultrafastMultiplier') }}</label>
              <input :value="entry.ultrafast_multiplier" @input="emitField('ultrafast_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
          </div>

          <!-- Channel token intervals; the group long-context toggle controls whether tiers apply. -->
          <div v-if="!hideTokenIntervals" class="mt-3">
            <div class="flex items-center justify-between">
              <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
                {{ t('admin.channels.form.intervals') }}
                <span class="ml-1 font-normal text-gray-400">(min, max]</span>
              </label>
              <button type="button" @click="addInterval" class="text-xs text-primary-600 hover:text-primary-700">
                + {{ t('admin.channels.form.addInterval') }}
              </button>
            </div>
            <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
              <IntervalRow
                v-for="(iv, idx) in entry.intervals"
                :key="idx"
                :interval="iv"
                :platform="props.platform"
                :mode="entry.billing_mode"
                :enable-multipliers="enableTierMultipliers"
                @update="updateInterval(idx, $event)"
                @remove="removeInterval(idx)"
              />
            </div>
          </div>

          <TimePricingSection
            v-if="enableTimePricing"
            :model-value="entry.time_pricing"
            @update:model-value="emit('update', { ...entry, time_pricing: $event })"
          />
        </div>

        <!-- Per-request mode -->
        <div v-else-if="entry.billing_mode === 'per_request'">
          <!-- Default per-request price -->
          <label class="mt-3 block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.defaultPerRequestPrice') }}
            <span class="ml-1 font-normal text-gray-400">$</span>
          </label>
          <div class="mt-1 w-48">
            <input :value="entry.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="input text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>
          <div
            data-test="per-request-billing-hint"
            class="mt-2 space-y-1 text-xs text-gray-500 dark:text-gray-400"
          >
            <p>{{ t('admin.channels.form.perRequestSuccessHint') }}</p>
            <p>{{ t('admin.channels.form.perRequestFallbackHint') }}</p>
          </div>

          <!-- Tiers -->
          <div class="mt-3 flex items-center justify-between">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.requestTiers') }}
            </label>
            <button type="button" @click="addInterval" class="text-xs text-primary-600 hover:text-primary-700">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
          <div v-else class="mt-2 rounded border border-dashed border-gray-300 p-3 text-center text-xs text-gray-400 dark:border-dark-500">
            {{ t('admin.channels.form.noTiersYet') }}
          </div>
        </div>

        <!-- Image/video mode -->
        <div v-else-if="entry.billing_mode === 'image' || entry.billing_mode === 'video'">
          <!-- Default image price (per-request, same as per_request mode) -->
          <label class="mt-3 block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ entry.billing_mode === 'video' ? t('admin.channels.form.defaultVideoPrice') : t('admin.channels.form.defaultImagePrice') }}
            <span class="ml-1 font-normal text-gray-400">$</span>
          </label>
          <div class="mt-1 w-48">
            <input :value="entry.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="input text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>

          <!-- Image tiers -->
          <div class="mt-3 flex items-center justify-between">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ entry.billing_mode === 'video' ? t('admin.channels.form.videoTiers') : t('admin.channels.form.imageTiers') }}
            </label>
            <button type="button" @click="addMediaTier" class="text-xs text-primary-600 hover:text-primary-700">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
        </div>

        <div class="mt-3 border-t border-gray-200 pt-3 dark:border-dark-600" data-testid="reasoning-effort-multipliers">
          <div class="flex items-center justify-between gap-2">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.reasoningEffortMultipliers') }}
            </label>
            <button
              v-if="Object.keys(entry.reasoning_effort_multipliers || {}).length"
              type="button"
              class="text-xs text-gray-500 hover:text-red-500"
              @click="emit('update', { ...entry, reasoning_effort_multipliers: null })"
            >
              {{ t('admin.channels.form.clearReasoningEffortMultipliers') }}
            </button>
          </div>
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.channels.form.reasoningEffortMultipliersHint') }}</p>
          <div class="pricing-fields-grid mt-2 grid gap-2">
            <label v-for="effort in REASONING_EFFORT_LEVELS" :key="effort" class="text-xs text-gray-500 dark:text-gray-400">
              {{ effort }}
              <input
                :value="entry.reasoning_effort_multipliers?.[effort]"
                :aria-label="t('admin.channels.form.reasoningEffortMultiplierLabel', { effort })"
                :aria-invalid="!isValidPositiveMultiplier(entry.reasoning_effort_multipliers?.[effort])"
                :data-reasoning-effort="effort"
                @input="updateReasoningEffortMultiplier(effort, ($event.target as HTMLInputElement).value)"
                type="number"
                step="any"
                min="0"
                class="input mt-0.5 text-sm"
                :placeholder="t('admin.channels.form.reasoningEffortMultiplierDefault')"
              />
            </label>
          </div>
          <p v-if="reasoningEffortMultiplierError" role="alert" class="mt-1 text-xs text-red-500">
            {{ reasoningEffortMultiplierError }}
          </p>
        </div>

        <section v-if="isValidPositiveMultiplier(entry.price_multiplier)" data-testid="effective-prices" class="mt-3 min-w-0 border-t border-gray-200 pt-3 dark:border-dark-600">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.effectivePrices') }}
              <span class="ml-1 font-normal text-gray-400">{{ previewUnit }}</span>
            </h4>
            <div class="flex flex-wrap gap-2">
              <Select
                v-if="previewTiers.length"
                :model-value="previewTier"
                @update:model-value="previewTier = String($event ?? '')"
                :options="previewTierOptions"
                :searchable="false"
                :aria-label="t('admin.channels.form.previewTier')"
                data-testid="preview-tier"
                class="w-32 text-xs"
              />
              <Select
                v-if="previewEfforts.length"
                :model-value="previewEffort"
                @update:model-value="previewEffort = String($event ?? '')"
                :options="previewEffortOptions"
                :searchable="false"
                :aria-label="t('admin.channels.form.previewEffort')"
                data-testid="preview-effort"
                class="w-32 text-xs"
              />
              <Select
                v-if="previewPeriods.length"
                :model-value="previewTime"
                @update:model-value="previewTime = String($event ?? '')"
                :options="previewTimeOptions"
                :searchable="false"
                :aria-label="t('admin.channels.form.previewTime')"
                data-testid="preview-time"
                class="w-44 text-xs"
              />
            </div>
          </div>
          <div class="mt-2 overflow-x-auto">
            <table class="w-full text-left text-xs tabular-nums">
              <thead class="text-gray-400">
                <tr>
                  <th class="py-1 pr-3 font-normal">{{ t('admin.channels.form.models') }}</th>
                  <th v-for="field in previewFields" :key="field.key" class="whitespace-nowrap px-2 py-1 font-normal">{{ field.label }}</th>
                </tr>
              </thead>
              <tbody class="text-gray-600 dark:text-gray-300">
                <tr v-for="row in previewRows" :key="row.key" :data-preview-model="row.model || undefined" :data-preview-interval="row.interval" class="border-t border-gray-100 dark:border-dark-700">
                  <th class="max-w-48 break-words py-1.5 pr-3 font-normal">{{ row.label }}</th>
                  <td v-for="field in previewFields" :key="field.key" :data-price="field.key" class="whitespace-nowrap px-2 py-1.5">{{ formatScaled(row.prices[field.key] ?? null, 1) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.channels.form.previewGroupHint') }}</p>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import IntervalRow from './IntervalRow.vue'
import ModelTagInput from './ModelTagInput.vue'
import TimePricingSection from './TimePricingSection.vue'
import type { PricingFormEntry, IntervalFormEntry } from './types'
import { perTokenToMTok, getPlatformTagClass, isValidPositiveMultiplier, toNullableNumber, validateReasoningEffortMultipliers } from './types'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { REASONING_EFFORT_LEVELS, type ReasoningEffortLevel } from '@/constants/channel'
import type { BillingMode, ModelDefaultPricing } from '@/api/admin/channels'
import channelsAPI from '@/api/admin/channels'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  entry: PricingFormEntry
  removable?: boolean
  readonlyModels?: boolean
  platform?: string
  hideTokenIntervals?: boolean
  enableTimePricing?: boolean
  enableTierMultipliers?: boolean
  requiredModels?: string[]
}>(), {
  removable: true,
  hideTokenIntervals: false,
  enableTimePricing: false,
  enableTierMultipliers: false,
  requiredModels: () => [],
})

const emit = defineEmits<{
  update: [entry: PricingFormEntry]
  remove: []
}>()

// Collapse state: entries with existing models default to collapsed
const normalizedRequiredModels = computed(() =>
  new Set(props.requiredModels.map((model) => model.trim().toLowerCase()).filter(Boolean))
)
const requiredModelNames = computed(() =>
  props.entry.models.filter((model) => normalizedRequiredModels.value.has(model.trim().toLowerCase()))
)
const hasRequiredModel = computed(() => requiredModelNames.value.length > 0)
const collapsed = ref(props.entry.models.length > 0 && !hasRequiredModel.value)

watch(hasRequiredModel, (required) => {
  if (required) collapsed.value = false
})

const billingModeOptions = computed(() => [
  { value: 'token', label: t('admin.channels.billingMode.token') },
  { value: 'per_request', label: t('admin.channels.billingMode.perRequest') },
  { value: 'image', label: t('admin.channels.billingMode.image') },
  { value: 'video', label: t('admin.channels.billingMode.video') }
])

const billingModeLabel = computed(() => {
  const opt = billingModeOptions.value.find(o => o.value === props.entry.billing_mode)
  return opt ? opt.label : props.entry.billing_mode
})

const reasoningEffortMultiplierError = computed(() =>
  validateReasoningEffortMultipliers(props.entry.reasoning_effort_multipliers, t)
)

const previewTier = ref('')
const previewEffort = ref('')
const previewTime = ref('')
const defaultPricing = ref<Record<string, ModelDefaultPricing>>({})
const defaultPricingRequests = new Map<string, Promise<ModelDefaultPricing>>()

function loadDefaultPricing(model: string): Promise<ModelDefaultPricing> {
  const existing = defaultPricingRequests.get(model)
  if (existing) return existing
  const request = Promise.resolve(channelsAPI.getModelDefaultPricing(model)).then(result => {
    const pricing = result || { found: false }
    defaultPricing.value = { ...defaultPricing.value, [model]: pricing }
    return pricing
  }).catch(error => {
    defaultPricingRequests.delete(model)
    throw error
  })
  defaultPricingRequests.set(model, request)
  return request
}

watch([collapsed, () => props.entry.models.join('\n'), () => props.entry.billing_mode], () => {
  if (collapsed.value || props.entry.billing_mode !== 'token') return
  for (const model of props.entry.models) {
    void loadDefaultPricing(model).catch(() => {})
  }
}, { immediate: true })

const tokenPriceFields = [
  'input_price', 'output_price', 'cache_write_price', 'cache_write_1h_price',
  'cache_write_12h_price', 'cache_read_price', 'image_input_price', 'image_output_price',
] as const
const priorityPriceFields = ['input_price', 'output_price', 'cache_write_price', 'cache_read_price'] as const
type PreviewPriceField = typeof tokenPriceFields[number] | 'per_request_price'
type PreviewPrices = Partial<Record<PreviewPriceField, number | null>>

function priorityOverridePrice(standard: number | null, priority: number | null, override: number | null): number | null {
  if (override == null) return priority
  return standard != null && standard > 0 && priority != null && priority > 0 ? override * (priority / standard) : 0
}

const previewFields = computed<{ key: PreviewPriceField; label: string }[]>(() => {
  if (props.entry.billing_mode !== 'token') {
    return [{ key: 'per_request_price', label: t(`admin.channels.form.${props.entry.billing_mode === 'video' ? 'defaultVideoPrice' : 'perRequestPrice'}`) }]
  }
  const labels: Record<typeof tokenPriceFields[number], string> = {
    input_price: 'inputPrice', output_price: 'outputPrice',
    cache_write_price: props.platform === 'openai' ? 'cacheWrite30mPrice' : 'cacheWrite5mPrice',
    cache_write_1h_price: 'cacheWrite1hPrice', cache_write_12h_price: 'cacheWrite12hPrice',
    cache_read_price: 'cacheReadPrice', image_input_price: 'imageInputPrice', image_output_price: 'imageTokenPrice',
  }
  return tokenPriceFields
    .filter(field => field !== (props.platform === 'openai' ? 'cache_write_1h_price' : 'cache_write_12h_price'))
    .map(key => ({ key, label: t(`admin.channels.form.${labels[key]}`) }))
})
const previewUnit = computed(() => props.entry.billing_mode === 'token' ? '$/MTok' : props.entry.billing_mode === 'video' ? '$/s' : '$')
const previewTiers = computed(() => {
  if (!props.enableTierMultipliers || props.entry.billing_mode !== 'token') return []
  const hasCatalogPriority = props.entry.models.some(model => priorityPriceFields.some(field =>
    (defaultPricing.value[model]?.[`${field}_priority`] ?? 0) > 0
  ))
  return [
    { key: 'fast', label: 'Fast', value: props.entry.fast_multiplier },
    { key: 'flex', label: 'Flex', value: props.entry.flex_multiplier },
    { key: 'ultrafast', label: 'Ultra Fast', value: props.platform === 'openai' ? props.entry.ultrafast_multiplier : null },
  ].filter(tier => (tier.key === 'fast' && hasCatalogPriority && toNullableNumber(tier.value) == null) ||
    (toNullableNumber(tier.value) != null && isValidPositiveMultiplier(tier.value)))
})
const previewEfforts = computed(() => REASONING_EFFORT_LEVELS.filter(effort =>
  toNullableNumber(props.entry.reasoning_effort_multipliers?.[effort]) != null
))
const previewPeriods = computed(() => props.enableTimePricing && props.entry.billing_mode === 'token' ? props.entry.time_pricing?.periods || [] : [])
const previewTierOptions = computed(() => [
  { value: '', label: t('admin.channels.form.previewDefault') },
  ...previewTiers.value.map(tier => ({ value: tier.key, label: tier.label })),
])
const previewEffortOptions = computed(() => [
  { value: '', label: t('admin.channels.form.previewDefault') },
  ...previewEfforts.value.map(effort => ({ value: effort, label: effort })),
])
const previewTimeOptions = computed(() => [
  { value: '', label: t('admin.channels.form.previewDefault') },
  ...previewPeriods.value.map((period, index) => ({ value: String(index), label: `${period.start_time}–${period.end_time}` })),
])

const previewRows = computed(() => {
  const entry = props.entry
  const modelMultiplier = toNullableNumber(entry.price_multiplier) ?? 1
  const tier = previewTiers.value.find(tier => tier.key === previewTier.value)
  const tierMultiplier = toNullableNumber(tier?.value) ?? (tier?.key === 'fast' ? 2 : 1)
  const timeMultiplier = previewTime.value === '' ? 1 : Number(previewPeriods.value[Number(previewTime.value)]?.multiplier ?? 1)
  const effortMultiplier = toNullableNumber(entry.reasoning_effort_multipliers?.[previewEffort.value]) ?? 1
  return (entry.models.length ? entry.models : ['']).flatMap(model => {
    const defaults = defaultPricing.value[model]
    const base = Object.fromEntries(tokenPriceFields.map(field => [field,
      toNullableNumber(entry[field]) ?? perTokenToMTok(defaults?.[field]),
    ])) as Record<typeof tokenPriceFields[number], number | null>
    const cacheWriteOverride = toNullableNumber(entry.cache_write_price)
    const catalogCacheWrite = perTokenToMTok(defaults?.cache_write_base_price ?? defaults?.cache_write_price)
    const genericCacheWrite = cacheWriteOverride ?? catalogCacheWrite
    const supportsCacheBreakdown = (defaults?.supports_cache_breakdown ?? defaults?.cache_write_1h_price != null) ||
      toNullableNumber(entry.cache_write_1h_price) != null || entry.intervals.some(iv => toNullableNumber(iv.cache_write_1h_price) != null)
    base.cache_write_price = cacheWriteOverride ?? perTokenToMTok(defaults?.cache_write_5m_price ?? defaults?.cache_write_price)
    // A flat override clears the catalog 12h price. A missing 12h price follows the resolved generic write price.
    base.cache_write_1h_price = toNullableNumber(entry.cache_write_1h_price) ?? cacheWriteOverride ?? base.cache_write_1h_price ?? base.cache_write_price
    base.cache_write_12h_price = toNullableNumber(entry.cache_write_12h_price) ?? (cacheWriteOverride == null ? base.cache_write_12h_price : null)
    // Catalog image output zero falls back to text, while an explicit form zero stays free.
    base.image_output_price = toNullableNumber(entry.image_output_price) ?? (base.image_output_price || null)
    const priorityBase = Object.fromEntries(priorityPriceFields.map(field => [field, priorityOverridePrice(
      field === 'cache_write_price' ? catalogCacheWrite : perTokenToMTok(defaults?.[field]),
      perTokenToMTok(defaults?.[`${field}_priority`]), toNullableNumber(entry[field]),
    )])) as PreviewPrices

    const scalePrices = (prices: PreviewPrices, priority: PreviewPrices = {}, cacheWrite = genericCacheWrite) => {
      const usePriority = tier?.key === 'fast' && toNullableNumber(entry.fast_multiplier) == null &&
        priorityPriceFields.some(field => (priority[field] ?? 0) > 0)
      const effective = { ...prices }
      if (entry.billing_mode === 'token') {
        if (usePriority) {
          for (const field of priorityPriceFields) {
            if ((priority[field] ?? 0) > 0) effective[field] = priority[field]
          }
        }
        const resolvedCacheWrite = usePriority && (priority.cache_write_price ?? 0) > 0 ? priority.cache_write_price : cacheWrite
        if (props.platform === 'openai' || !supportsCacheBreakdown ||
          !((prices.cache_write_price ?? 0) > 0 || (prices.cache_write_1h_price ?? 0) > 0)) {
          effective.cache_write_price = resolvedCacheWrite
          effective.cache_write_1h_price = resolvedCacheWrite
        } else {
          // Anthropic TTL writes use their own prices even when the generic priority price differs.
          effective.cache_write_price = prices.cache_write_price
        }
        let cacheRatio = 1
        if (usePriority) {
          cacheRatio = cacheWrite != null && cacheWrite > 0 ? (resolvedCacheWrite ?? 0) / cacheWrite
            : prices.input_price != null && prices.input_price > 0 ? (effective.input_price ?? 0) / prices.input_price : 2
        }
        effective.cache_write_12h_price = prices.cache_write_12h_price == null ? resolvedCacheWrite : prices.cache_write_12h_price * cacheRatio
        effective.image_input_price = prices.image_input_price || effective.input_price
        effective.image_output_price = prices.image_output_price ?? effective.output_price
      }
      const multiplier = modelMultiplier * (usePriority ? 1 : tierMultiplier) * effortMultiplier * timeMultiplier
      return Object.fromEntries(previewFields.value.map(({ key }) => {
        const price = effective[key]
        return [key, price != null && Number.isFinite(price * multiplier) ? price * multiplier : null]
      }))
    }
    const prices = entry.billing_mode === 'token' ? base : { per_request_price: toNullableNumber(entry.per_request_price) }
    const rows = [{ key: `${model}-default`, model, interval: undefined as number | undefined,
      label: model || t('admin.channels.form.previewDefault'), prices: scalePrices(prices, priorityBase) }]
    if (entry.billing_mode === 'token' && props.hideTokenIntervals) return rows
    return rows.concat((entry.intervals || []).map((interval, index) => {
      const numeric = {
        ...interval,
        input_price: toNullableNumber(interval.input_price),
        output_price: toNullableNumber(interval.output_price),
        cache_write_price: toNullableNumber(interval.cache_write_price),
        cache_write_1h_price: toNullableNumber(interval.cache_write_1h_price),
        cache_write_12h_price: toNullableNumber(interval.cache_write_12h_price),
        cache_read_price: toNullableNumber(interval.cache_read_price),
        input_multiplier: toNullableNumber(interval.input_multiplier),
        output_multiplier: toNullableNumber(interval.output_multiplier),
        cache_write_multiplier: toNullableNumber(interval.cache_write_multiplier),
        cache_read_multiplier: toNullableNumber(interval.cache_read_multiplier),
        per_request_price: toNullableNumber(interval.per_request_price),
      }
      const intervalPrices = entry.billing_mode === 'token'
        ? { ...base, ...resolveIntervalPrices(numeric, base) }
        : { per_request_price: numeric.per_request_price ?? toNullableNumber(entry.per_request_price) }
      const intervalPriority = Object.fromEntries(priorityPriceFields.map(field => {
        const standard = field === 'cache_write_price' ? genericCacheWrite : base[field]
        const multiplierField = `${field.replace('_price', '')}_multiplier` as 'input_multiplier' | 'output_multiplier' | 'cache_write_multiplier' | 'cache_read_multiplier'
        const priority = priorityOverridePrice(standard, priorityBase[field] ?? null, numeric[field])
        return [field, priority == null ? null : priority * (numeric[field] == null ? numeric[multiplierField] ?? 1 : 1)]
      })) as PreviewPrices
      const intervalCacheWrite = numeric.cache_write_price ?? (genericCacheWrite == null ? null : genericCacheWrite * (numeric.cache_write_multiplier ?? 1))
      return { key: `${model}-${index}`, model, interval: index,
        label: `${model} ${interval.tier_label || `(${interval.min_tokens}, ${interval.max_tokens ?? '∞'}]`}`.trim(),
        prices: scalePrices(intervalPrices, intervalPriority, intervalCacheWrite),
      }
    }))
  })
})

function updateReasoningEffortMultiplier(effort: ReasoningEffortLevel, value: string) {
  const multipliers = { ...props.entry.reasoning_effort_multipliers }
  if (value === '') delete multipliers[effort]
  else multipliers[effort] = value
  emit('update', {
    ...props.entry,
    reasoning_effort_multipliers: Object.keys(multipliers).length ? multipliers : null,
  })
}

function emitField(field: keyof PricingFormEntry, value: string) {
  emit('update', { ...props.entry, [field]: value === '' ? null : value })
}

function addInterval() {
  const intervals = [...(props.entry.intervals || [])]
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    input_multiplier: null, output_multiplier: null,
    cache_write_multiplier: null, cache_read_multiplier: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function addMediaTier() {
  const intervals = [...(props.entry.intervals || [])]
  const labels = props.entry.billing_mode === 'video'
    ? ['480p', '720p', '1080p']
    : ['1K', '2K', '4K', '8K', 'HD']
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: labels[intervals.length] || '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    input_multiplier: null, output_multiplier: null,
    cache_write_multiplier: null, cache_read_multiplier: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function updateInterval(idx: number, updated: IntervalFormEntry) {
  const intervals = [...(props.entry.intervals || [])]
  intervals[idx] = updated
  emit('update', { ...props.entry, intervals })
}

function removeInterval(idx: number) {
  const intervals = [...(props.entry.intervals || [])]
  intervals.splice(idx, 1)
  emit('update', { ...props.entry, intervals })
}

async function onModelsUpdate(newModels: string[]) {
  const oldModels = props.entry.models
  emit('update', { ...props.entry, models: newModels })

  // 仅在「空条目首次加入单个模型」时自动填充默认价：
  // 条目已有模型时（即使价格留空、按各模型的官方默认价回退）追加模型不应改写整条价格，
  // 一次加入多个模型也不应把第一个模型的价格套用到整条，否则条目内所有模型都会被静默改价。
  const addedModels = newModels.filter(m => !oldModels.includes(m))
  if (oldModels.length !== 0 || addedModels.length !== 1) return

  // 检查是否所有价格字段都为空
  const e = props.entry
  const hasPrice = e.input_price != null || e.output_price != null ||
                   e.cache_write_price != null || e.cache_write_1h_price != null || e.cache_write_12h_price != null || e.cache_read_price != null
  if (hasPrice) return

  // 查询第一个新增模型的默认价格
  try {
    const result = await loadDefaultPricing(addedModels[0])
    if (result.found) {
      emit('update', {
        ...props.entry,
        models: newModels,
        input_price: perTokenToMTok(result.input_price ?? null),
        output_price: perTokenToMTok(result.output_price ?? null),
        cache_write_price: perTokenToMTok(result.cache_write_price ?? null),
        cache_write_1h_price: perTokenToMTok(result.cache_write_1h_price ?? null),
        cache_write_12h_price: perTokenToMTok(result.cache_write_12h_price ?? null),
        cache_read_price: perTokenToMTok(result.cache_read_price ?? null),
        image_input_price: perTokenToMTok(result.image_input_price ?? null),
        image_output_price: perTokenToMTok(result.image_output_price ?? null),
        reasoning_effort_multipliers: props.entry.reasoning_effort_multipliers ?? result.reasoning_effort_multipliers ?? null,
      })
    }
  } catch {
    // 查询失败不影响用户操作
  }
}
</script>

<style scoped>
.pricing-entry-header {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.pricing-entry-models {
  grid-column: 1 / -1;
}

.pricing-fields-grid {
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 8rem), 1fr));
}

.pricing-fields-grid > * {
  min-width: 0;
}

.pricing-fields-grid label {
  display: block;
  line-height: 1rem;
}

.pricing-entry-header .input,
.pricing-entry-header :deep(.select-trigger),
.pricing-fields-grid .input {
  height: 2.75rem;
  min-height: 2.75rem;
}

@media (min-width: 640px) {
  .pricing-entry-header {
    grid-template-columns: minmax(0, 1fr) repeat(2, minmax(0, 10rem));
  }

  .pricing-entry-models {
    grid-column: auto;
  }
}

.collapsible-content {
  display: grid;
  grid-template-rows: 1fr;
  transition: grid-template-rows 0.25s ease;
}

.collapsible-content--collapsed {
  grid-template-rows: 0fr;
}

.collapsible-inner {
  overflow: hidden;
}
</style>
