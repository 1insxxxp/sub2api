<template>
  <BaseDialog :show="Boolean(pending)" title="确认模型价格" width="extra-wide" :z-index="90" @close="cancel">
    <div class="space-y-4">
      <p class="text-sm text-gray-600 dark:text-gray-300">请确认新增模型是否使用默认价格，也可以单独填写价格。</p>
      <section v-for="(target, ti) in targets" :key="target.key" class="border-t border-gray-200 pt-3 dark:border-gray-700">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <h4 class="text-sm font-medium">{{ target.channel_name || '选择定价渠道' }}</h4>
          <span class="text-xs text-gray-500">{{ target.group_names.join('、') }}</span>
        </div>
        <div v-if="target.unassigned_group_ids.length" class="mb-3 grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs text-gray-500">定价渠道</label>
            <Select :model-value="target.channel_id ? String(target.channel_id) : 'new'" :options="channelOptions" :disabled="busy" @update:model-value="selectChannel(target, $event)" />
          </div>
          <div v-if="!target.channel_id">
            <label class="mb-1 block text-xs text-gray-500">新建渠道名称</label>
            <input v-model="target.newName" class="input w-full" placeholder="请输入渠道名称" :disabled="busy" />
          </div>
        </div>
        <div class="space-y-3">
          <div v-for="(model, mi) in target.models" :key="model.platform + model.model" class="space-y-3 border-b border-gray-100 pb-4 last:border-0 last:pb-0 dark:border-gray-800">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="min-w-0 break-all font-mono text-sm font-medium">{{ model.model }}</span>
              <span class="text-xs" :class="model.has_channel_price ? 'text-emerald-700 dark:text-emerald-400' : 'text-amber-700 dark:text-amber-300'">{{ model.has_channel_price ? '已匹配渠道价格，无需补充定价' : '尚未配置渠道价格' }}</span>
            </div>
            <div v-if="model.default_pricing" class="space-y-2">
              <p class="break-all text-xs text-gray-500 dark:text-gray-400">默认价格来自{{ model.has_channel_price ? '渠道定价' : '系统默认定价' }}<span v-if="model.default_pricing.models.length"> · {{ model.default_pricing.models.join('、') }}</span></p>
              <dl class="grid grid-cols-2 gap-x-5 gap-y-2 text-xs sm:grid-cols-3">
                <div v-for="rate in defaultRates(model)" :key="rate.label" class="flex min-w-0 flex-wrap items-baseline justify-between gap-x-2 gap-y-1">
                  <dt class="text-gray-500 dark:text-gray-400">{{ rate.label }}</dt>
                  <dd class="font-mono tabular-nums text-gray-900 dark:text-gray-100">{{ rate.value }}</dd>
                </div>
              </dl>
              <p v-if="model.default_pricing.intervals?.length" class="text-xs text-gray-500">另含 {{ model.default_pricing.intervals.length }} 档上下文价格。</p>
              <fieldset class="flex flex-wrap gap-x-5 gap-y-2 pt-1 text-sm">
                <legend class="sr-only">{{ model.model }} 的定价方式</legend>
                <label class="inline-flex cursor-pointer items-center gap-2"><input v-model="target.selections[mi]" type="radio" :name="`${target.key}/${mi}`" value="default" :disabled="busy" />使用默认价格</label>
                <label class="inline-flex cursor-pointer items-center gap-2"><input v-model="target.selections[mi]" type="radio" :name="`${target.key}/${mi}`" value="custom" :disabled="busy" />自定义价格</label>
              </fieldset>
            </div>
            <p v-if="model.group_override" class="mb-2 text-xs text-amber-700 dark:text-amber-300">{{ model.model }} 已设置分组价格，实际计费仍优先使用分组价格，已有倍率继续叠加。</p>
            <p v-if="!model.default_pricing" class="mb-2 text-xs text-gray-500">{{ model.model }} 没有系统默认价格，请填写单价。免费模型请明确填写 0。</p>
            <PricingEntryCard v-if="target.selections[mi] === 'custom'" :entry="target.forms[mi]!" :platform="model.platform" :index="mi" :default-collapsed="false" :required-models="[model.model]" :removable="false" :readonly-models="true" @update="updateForm(ti, mi, $event)" />
          </div>
          <p v-if="!target.models.length" class="text-sm text-gray-500">该渠道已覆盖新增模型，保存时仅关联分组。</p>
        </div>
      </section>
    </div>
    <template #footer>
      <div class="w-full space-y-3">
        <PInlineAlert v-if="error" tone="danger">{{ error }}</PInlineAlert>
        <div class="flex flex-wrap justify-end gap-2">
          <button class="btn btn-secondary" :disabled="busy" @click="cancel">取消</button>
          <button class="btn btn-primary" :disabled="busy || !targets.length" @click="confirm">{{ busy ? '检查中…' : '保存定价并继续' }}</button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { PInlineAlert } from '@/components/passion'
import { computed, onMounted, onUnmounted, ref, shallowRef } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import PricingEntryCard from '@/components/admin/channel/PricingEntryCard.vue'
import { apiIntervalsToForm, apiTimePricingToForm, formIntervalsToAPI, formTimePricingToAPI, mTokToPerToken, perTokenToMTok, toNullableNumber, isValidPositiveMultiplier, type PricingFormEntry } from '@/components/admin/channel/types'
import { previewAccountModelPricing, registerAccountPricingPrompt, type AccountPricingDraft, type AccountPricingPreview, type AccountPricingTarget, type AccountPricingChange } from '@/api/admin/accountModelPricing'
import type { ChannelModelPricing } from '@/api/admin/channels'

interface TargetForm extends AccountPricingTarget { key: string; newName: string; forms: PricingFormEntry[]; selections: ('default' | 'custom')[] }
const pending = shallowRef<{ draft: AccountPricingDraft; resolve: (changes: AccountPricingChange[]) => void; reject: (error: Error) => void }>()
const targets = ref<TargetForm[]>([])
const channels = ref<{ id: number; name: string }[]>([])
const assignments = ref<Record<number, number>>({})
const busy = ref(false)
const error = ref('')
const channelOptions = computed(() => [
  { value: 'new', label: '新建定价渠道' },
  ...channels.value.map(channel => ({ value: String(channel.id), label: channel.name })),
])
let unregister: (() => void) | undefined
let requestVersion = 0

function defaultRates(model: AccountPricingTarget['models'][number]) {
  const price = model.default_pricing!
  const money = (value: number) => `$${value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 6 })}`
  if (price.billing_mode && price.billing_mode !== 'token') {
    return [{ label: '按次单价', value: price.per_request_price == null ? '按分段价格' : `${money(price.per_request_price)} / 次` }, { label: '价格倍率', value: `×${price.price_multiplier ?? 1}` }]
  }
  const rates: { label: string; value: string }[] = []
  for (const [label, value] of [
    ['输入', price.input_price], ['输出', price.output_price], ['缓存读取', price.cache_read_price],
    ['缓存写入', price.cache_write_price], ['1h 缓存写入', price.cache_write_1h_price], ['12h 缓存写入', price.cache_write_12h_price],
    ['图片输入', price.image_input_price], ['图片输出', price.image_output_price],
  ] as const) {
    if (value != null) rates.push({ label, value: `${money(value * 1_000_000)} / 百万 Token` })
  }
  rates.push({ label: '价格倍率', value: `×${price.price_multiplier ?? 1}` })
  return rates
}

function toForm(model: AccountPricingTarget['models'][number]): PricingFormEntry {
  const p = model.default_pricing
  return {
    models: [model.model], billing_mode: p?.billing_mode || 'token', price_multiplier: p?.price_multiplier ?? 1,
    input_price: perTokenToMTok(p?.input_price), output_price: perTokenToMTok(p?.output_price),
    cache_write_price: perTokenToMTok(p?.cache_write_price), cache_write_1h_price: perTokenToMTok(p?.cache_write_1h_price),
    cache_write_12h_price: perTokenToMTok(p?.cache_write_12h_price), cache_read_price: perTokenToMTok(p?.cache_read_price),
    image_input_price: perTokenToMTok(p?.image_input_price), image_output_price: perTokenToMTok(p?.image_output_price),
    fast_multiplier: p?.fast_multiplier, flex_multiplier: p?.flex_multiplier, ultrafast_multiplier: p?.ultrafast_multiplier,
    reasoning_effort_multipliers: p?.reasoning_effort_multipliers ? { ...p.reasoning_effort_multipliers } : undefined,
    per_request_price: p?.per_request_price ?? null, intervals: apiIntervalsToForm(p?.intervals || []), time_pricing: apiTimePricingToForm(p?.time_pricing),
  }
}

function loadPreview(preview: AccountPricingPreview) {
  const previous = targets.value
  if (preview.channels) channels.value = preview.channels
  targets.value = preview.targets.map(target => {
    const key = `${target.channel_id}/${target.group_ids.join(',')}`
    const old = previous.find(item => item.key === key && item.revision === target.revision)
    const selections: TargetForm['selections'] = []
    const forms = target.models.map(model => {
      const index = old?.models.findIndex(item => item.model === model.model && item.platform === model.platform) ?? -1
      selections.push(model.default_pricing ? (index >= 0 && old ? old.selections[index]! : 'default') : 'custom')
      return index >= 0 && old ? old.forms[index]! : toForm(model)
    })
    return { ...target, key, newName: old?.newName || '', forms, selections }
  })
}

onMounted(() => {
  unregister = registerAccountPricingPrompt((draft, preview, retryReason) => new Promise((resolve, reject) => {
    if (!retryReason) {
      assignments.value = {}
      targets.value = []
      channels.value = []
    } else {
      assignments.value = Object.fromEntries(preview.targets.flatMap(target =>
        target.unassigned_group_ids.map(id => [id, target.channel_id])
      ))
    }
    error.value = retryReason === 'ACCOUNT_PRICING_CHANGED'
      ? '定价配置已发生变化，请核对后重新保存。'
      : retryReason ? '保存失败，部分模型仍需要渠道定价，请核对后重新保存。' : ''
    busy.value = false
    pending.value = { draft, resolve, reject }
    loadPreview(preview)
  }))
})
onUnmounted(() => { unregister?.(); cancel() })

function cancel() {
  requestVersion++
  pending.value?.reject(new Error('已取消定价，账号草稿已保留。'))
  pending.value = undefined
  busy.value = false
}

async function selectChannel(target: TargetForm, value: string | number | boolean | null | undefined) {
  if (!pending.value) return
  const before = { ...assignments.value }
  for (const id of target.unassigned_group_ids) assignments.value[id] = value === 'new' ? 0 : Number(value)
  const version = ++requestVersion
  busy.value = true
  error.value = ''
  try {
    const preview = await previewAccountModelPricing({ ...pending.value.draft, assignments: Object.entries(assignments.value).map(([id, channel_id]) => ({ group_id: Number(id), channel_id })) })
    if (version === requestVersion && pending.value) loadPreview(preview)
  } catch (e) {
    if (version === requestVersion) { assignments.value = before; error.value = (e as { message?: string })?.message || '无法检查该渠道定价' }
  } finally { if (version === requestVersion) busy.value = false }
}

function updateForm(ti: number, mi: number, value: PricingFormEntry) {
  const target = targets.value[ti]
  if (target) target.forms[mi] = { ...value, models: [target.models[mi]!.model] }
}

function toAPI(platform: string, form: PricingFormEntry): ChannelModelPricing {
  return {
    ...form, platform, price_multiplier: Number(form.price_multiplier ?? 1),
    input_price: mTokToPerToken(form.input_price), output_price: mTokToPerToken(form.output_price),
    cache_write_price: mTokToPerToken(form.cache_write_price), cache_write_1h_price: mTokToPerToken(form.cache_write_1h_price),
    cache_write_12h_price: mTokToPerToken(form.cache_write_12h_price), cache_read_price: mTokToPerToken(form.cache_read_price),
    image_input_price: mTokToPerToken(form.image_input_price), image_output_price: mTokToPerToken(form.image_output_price),
    fast_multiplier: toNullableNumber(form.fast_multiplier), flex_multiplier: toNullableNumber(form.flex_multiplier), ultrafast_multiplier: toNullableNumber(form.ultrafast_multiplier),
    reasoning_effort_multipliers: form.reasoning_effort_multipliers ? Object.fromEntries(Object.entries(form.reasoning_effort_multipliers).map(([key, value]) => [key, Number(value)])) : null,
    per_request_price: toNullableNumber(form.per_request_price), intervals: formIntervalsToAPI(form.intervals), time_pricing: formTimePricingToAPI(form.time_pricing),
  }
}

function confirm() {
  error.value = ''
  try {
    const changes = targets.value.map(target => {
      if (!target.channel_id && !target.newName.trim()) throw new Error('请选择定价渠道或填写新渠道名称。')
      const pricing = target.models.flatMap((model, index) => {
        const useDefault = target.selections[index] === 'default'
        if (useDefault && model.has_channel_price) return []
        const form = useDefault ? toForm(model) : target.forms[index]!
        if (!isValidPositiveMultiplier(form.price_multiplier)) throw new Error(`${model.model} 的价格倍率必须大于 0。`)
        const price = toAPI(model.platform, form)
        if (price.billing_mode === 'token' && (price.input_price == null || price.output_price == null)) throw new Error(`${model.model} 请填写输入和输出单价，免费时填写 0。`)
        if (price.billing_mode !== 'token' && price.per_request_price == null) throw new Error(`${model.model} 请填写按次价格，免费时填写 0。`)
        for (const value of [price.input_price, price.output_price, price.cache_read_price, price.cache_write_price, price.cache_write_1h_price, price.cache_write_12h_price, price.image_input_price, price.image_output_price, price.per_request_price]) {
          if (value != null && (!Number.isFinite(value) || value < 0)) throw new Error(`${model.model} 的单价必须为非负数。`)
        }
        return [price]
      })
      return { channel_id: target.channel_id, new_channel_name: target.channel_id ? undefined : target.newName.trim(), revision: target.revision, group_ids: target.group_ids, pricing }
    })
    pending.value?.resolve(changes)
    pending.value = undefined
  } catch (e) { error.value = e instanceof Error ? e.message : '请检查模型价格' }
}
</script>
