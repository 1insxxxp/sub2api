<template>
  <PSettingsSection
    data-testid="recharge-bonus-tier-editor"
    :title="t('admin.settings.payment.rechargeBonus.label')"
    :description="t('admin.settings.payment.rechargeBonus.hint')"
    layout="panel"
  >
    <template #aside>
      <PButton
        size="compact"
        variant="primary"
        class="shrink-0"
        :disabled="tiers.length >= MAX_RECHARGE_BONUS_TIERS"
        data-testid="recharge-bonus-tier-add"
        @click="addTier"
      >
        <template #leading><PIcon name="plus" size="small" /></template>
        {{ t('admin.settings.payment.rechargeBonus.addTier') }}
      </PButton>
    </template>
    <div class="space-y-4">
      <!-- 模式：整条阶梯共用 -->
      <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
        <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.settings.payment.rechargeBonus.modeLabel') }}
        </span>
        <PSegmentedControl
          :model-value="currentMode"
          :options="modeOptions"
          :label="t('admin.settings.payment.rechargeBonus.modeLabel')"
          @update:model-value="setMode"
        />
        <span class="text-xs text-gray-400 dark:text-gray-500">
          {{ currentMode === 'discount'
            ? t('admin.settings.payment.rechargeBonus.modeDiscountHint')
            : t('admin.settings.payment.rechargeBonus.modeBonusHint') }}
        </span>
      </div>

      <!-- 档位列表：紧凑表格 -->
      <div
        v-if="tiers.length === 0"
        class="rounded-xl border border-dashed border-gray-300 px-4 py-3 text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400"
      >
        {{ t('admin.settings.payment.rechargeBonus.empty') }}
      </div>
      <div v-else class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-600">
        <div
          class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_2rem] items-center gap-3 bg-gray-50 px-3 py-2 text-xs font-medium text-gray-500 dark:bg-dark-800 dark:text-gray-400"
        >
          <span>{{ t('admin.settings.payment.rechargeBonus.minAmountLabel') }}</span>
          <span>
            {{ currentMode === 'discount'
              ? t('admin.settings.payment.rechargeBonus.percentLabelDiscount')
              : t('admin.settings.payment.rechargeBonus.percentLabel') }}
          </span>
          <span></span>
        </div>
        <div class="divide-y divide-gray-100 dark:divide-dark-700">
          <div
            v-for="(tier, index) in tiers"
            :key="index"
            class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_2rem] items-center gap-3 px-3 py-2"
            data-testid="recharge-bonus-tier-row"
          >
            <PInput
              :model-value="inputValue(tier.min_amount)"
              type="number"
              min="0"
              step="0.01"
              :aria-label="t('admin.settings.payment.rechargeBonus.minAmountLabel')"
              placeholder="100"
              data-testid="recharge-bonus-tier-min-input"
              @update:model-value="updateMinAmount(index, $event)"
            />
            <PInput
              :model-value="inputValue(tier.bonus_percent)"
              type="number"
              min="0"
              :max="currentMode === 'discount' ? 99.99 : MAX_RECHARGE_BONUS_PERCENT"
              step="0.01"
              :aria-label="currentMode === 'discount'
                ? t('admin.settings.payment.rechargeBonus.percentLabelDiscount')
                : t('admin.settings.payment.rechargeBonus.percentLabel')"
              placeholder="20"
              data-testid="recharge-bonus-tier-percent-input"
              @update:model-value="updatePercent(index, $event)"
            >
              <template #suffix>
                <span
                  class="pr-2 text-xs font-medium"
                  :class="currentMode === 'discount' ? 'text-red-600 dark:text-red-400' : 'text-gray-400'"
                >{{ currentMode === 'discount' ? '% OFF' : '%' }}</span>
              </template>
            </PInput>
            <PIconButton
              icon="x"
              size="compact"
              variant="ghost"
              :label="t('admin.settings.payment.rechargeBonus.removeTier')"
              data-testid="recharge-bonus-tier-remove"
              @click="removeTier(index)"
            />
            <p
              v-if="rowError(index)"
              class="col-span-3 -mt-1 text-xs text-red-600 dark:text-red-400"
              data-testid="recharge-bonus-tier-error"
            >
              {{ t(`admin.settings.payment.rechargeBonus.${rowError(index)}`) }}
            </p>
            <p
              v-else-if="rowIncomplete(index)"
              class="col-span-3 -mt-1 text-xs text-gray-400 dark:text-gray-500"
              data-testid="recharge-bonus-tier-incomplete"
            >
              {{ t('admin.settings.payment.rechargeBonus.incompleteRow') }}
            </p>
          </div>
        </div>
      </div>

      <!-- 区间预览：单行内联 -->
      <p
        v-if="intervals.length > 0"
        class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-gray-400"
        data-testid="recharge-bonus-tier-preview"
      >
        <span class="font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.settings.payment.rechargeBonus.previewTitle') }}
        </span>
        <span
          v-for="(interval, index) in intervals"
          :key="index"
          class="rounded-md bg-gray-100 px-2 py-0.5 dark:bg-dark-700"
        >{{ intervalLabel(interval) }}</span>
      </p>

      <!-- 活动文案 -->
      <div class="border-t border-gray-100 pt-4 dark:border-dark-700">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300" for="recharge-bonus-notice">
          {{ t('admin.settings.payment.rechargeBonus.noticeLabel') }}
        </label>
        <PTextarea
          id="recharge-bonus-notice"
          :model-value="notice ?? ''"
          :rows="3"
          :placeholder="t('admin.settings.payment.rechargeBonus.noticePlaceholder')"
          data-testid="recharge-bonus-notice-input"
          @update:model-value="emit('update:notice', $event)"
        />
        <p class="mt-1 text-xs text-gray-400">
          {{ t('admin.settings.payment.rechargeBonus.noticeHint') }}
        </p>
      </div>
    </div>
  </PSettingsSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { PButton, PIcon, PIconButton, PInput, PSegmentedControl, PSettingsSection, PTextarea } from '@/components/passion'
import {
  MAX_RECHARGE_BONUS_PERCENT,
  MAX_RECHARGE_BONUS_TIERS,
  describeRechargeBonusIntervals,
  formatRechargeBonusNumber,
  isDuplicateRechargeBonusMinAmount,
  isRechargeBonusMinAmountValid,
  isRechargeBonusPercentValidForMode,
  normalizeRechargeBonusMode,
  sanitizeRechargeBonusTiersForSubmit,
  type RechargeBonusInterval,
  type RechargeBonusMode,
  type RechargeBonusTierDraft,
} from '@/utils/rechargeBonus'

const { t } = useI18n()

const props = defineProps<{
  modelValue?: RechargeBonusTierDraft[] | null
  mode?: RechargeBonusMode | string | null
  notice?: string | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: RechargeBonusTierDraft[]): void
  (e: 'update:mode', value: RechargeBonusMode): void
  (e: 'update:notice', value: string): void
}>()

const tiers = computed(() => props.modelValue ?? [])
const currentMode = computed<RechargeBonusMode>(() => normalizeRechargeBonusMode(props.mode))

const modeOptions = computed<{ value: RechargeBonusMode; label: string }[]>(() => [
  { value: 'bonus', label: t('admin.settings.payment.rechargeBonus.modeBonus') },
  { value: 'discount', label: t('admin.settings.payment.rechargeBonus.modeDiscount') },
])

const intervals = computed(() => describeRechargeBonusIntervals(sanitizeRechargeBonusTiersForSubmit(tiers.value)))

function setMode(mode: RechargeBonusMode) {
  if (mode === currentMode.value) return
  emit('update:mode', mode)
}

function cloneTiers(): RechargeBonusTierDraft[] {
  return tiers.value.map((tier) => ({ min_amount: tier.min_amount, bonus_percent: tier.bonus_percent }))
}

function addTier() {
  if (tiers.value.length >= MAX_RECHARGE_BONUS_TIERS) return
  emit('update:modelValue', [...cloneTiers(), { min_amount: null, bonus_percent: null }])
}

function removeTier(index: number) {
  const next = cloneTiers()
  next.splice(index, 1)
  emit('update:modelValue', next)
}

function inputValue(value: number | null | undefined): string {
  return value == null ? '' : String(value)
}

function parseNumberInput(value: string): number | null {
  if (value === '') return null
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : null
}

function updateMinAmount(index: number, value: string) {
  const next = cloneTiers()
  next[index]!.min_amount = parseNumberInput(value)
  emit('update:modelValue', next)
}

function updatePercent(index: number, value: string) {
  const next = cloneTiers()
  next[index]!.bonus_percent = parseNumberInput(value)
  emit('update:modelValue', next)
}

type RowError = '' | 'invalidMinAmount' | 'invalidPercent' | 'invalidDiscountPercent' | 'duplicateMinAmount'

function rowError(index: number): RowError {
  const tier = tiers.value[index]
  if (!tier) return ''
  if (tier.min_amount !== null && !isRechargeBonusMinAmountValid(tier.min_amount)) return 'invalidMinAmount'
  if (tier.bonus_percent !== null && !isRechargeBonusPercentValidForMode(tier.bonus_percent, currentMode.value)) {
    return currentMode.value === 'discount' && isRechargeBonusPercentValidForMode(tier.bonus_percent, 'bonus')
      ? 'invalidDiscountPercent'
      : 'invalidPercent'
  }
  if (isDuplicateRechargeBonusMinAmount(tiers.value, index)) return 'duplicateMinAmount'
  return ''
}

function rowIncomplete(index: number): boolean {
  const tier = tiers.value[index]
  return !!tier && (tier.min_amount === null || tier.bonus_percent === null)
}

function intervalLabel(interval: RechargeBonusInterval): string {
  const from = formatRechargeBonusNumber(interval.from)
  const percent = formatRechargeBonusNumber(interval.percent)
  const discount = currentMode.value === 'discount'
  if (interval.to === null) {
    if (interval.percent <= 0) return t('admin.settings.payment.rechargeBonus.previewOpenNone', { from })
    return discount
      ? t('admin.settings.payment.rechargeBonus.previewOpenDiscount', { from, percent })
      : t('admin.settings.payment.rechargeBonus.previewOpen', { from, percent })
  }
  const to = formatRechargeBonusNumber(interval.to)
  if (interval.percent <= 0) return t('admin.settings.payment.rechargeBonus.previewRangeNone', { from, to })
  return discount
    ? t('admin.settings.payment.rechargeBonus.previewRangeDiscount', { from, to, percent })
    : t('admin.settings.payment.rechargeBonus.previewRange', { from, to, percent })
}
</script>
