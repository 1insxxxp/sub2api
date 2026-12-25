<template>
  <BaseDialog
    :show="show"
    :title="t('admin.users.platformQuota.title')"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="user" class="quota-editor">
      <PInlineAlert v-if="hasActiveSubscription" tone="warning">{{ t('admin.users.platformQuota.subscriptionWarning') }}</PInlineAlert>
      <p>{{ t('admin.users.platformQuota.subtitle', { email: user.email }) }}</p>
      <PSpinner v-if="loading" :label="t('common.loading')" announce />
      <PInlineAlert v-else-if="loadFailed" tone="danger" urgent>
        {{ t('admin.users.platformQuota.loadFailed') }}
        <template #actions><PButton data-quota-retry size="compact" @click="load">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <template v-else>
        <table :key="draftVersion" class="quota-table" :aria-label="t('admin.users.platformQuota.title')">
          <thead>
            <tr>
              <th scope="col">{{ t('admin.users.platformQuota.columns.platform') }}</th>
              <th v-for="period in periods" :key="period" scope="col">{{ periodName(period) }}</th>
              <th scope="col">{{ t('admin.users.platformQuota.columns.usage') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in quotas" :key="row.platform">
              <td class="quota-platform">{{ row.platform }}</td>
              <td v-for="period in periods" :key="period" class="quota-period">
                <span class="quota-mobile-label" aria-hidden="true">{{ periodName(period) }}</span>
                <div class="quota-field">
                  <PNumberInput v-model="row[`${period}_limit_usd`]" :min="0" :step="0.01"
                    :aria-label="`${row.platform} ${periodName(period)}`" :placeholder="t('admin.users.platformQuota.placeholder')"
                    @validity-change="setValidity(row.platform, period, $event.valid)" />
                  <PIconButton data-quota-reset icon="refresh" size="compact" :tooltip="false"
                    :label="`${row.platform} ${periodName(period)} ${t('admin.users.platformQuota.reset.button')}`"
                    :disabled="!savedConfigured.has(row.platform) || submitting" :loading="resetting[`${row.platform}.${period}`]"
                    :title="t(savedConfigured.has(row.platform) ? 'admin.users.platformQuota.reset.button' : 'admin.users.platformQuota.reset.unavailable')"
                    @click="onReset(row.platform, period)" />
                </div>
              </td>
              <td class="quota-usage">
                <span class="quota-mobile-label">{{ t('admin.users.platformQuota.columns.usage') }}</span>
                <span class="quota-totals">
                  <span v-for="period in periods" :key="period">
                    <span class="p-visually-hidden">{{ periodName(period) }}</span>
                    {{ formatUsage(row[`${period}_usage_usd`]) }}
                  </span>
                </span>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="quota-tools">
          <span>{{ t('admin.users.platformQuota.hint') }}</span>
          <PButton size="compact" :disabled="submitting" @click="onClearAll">{{ t('admin.users.platformQuota.clearAll') }}</PButton>
        </div>
      </template>
    </div>
    <template #footer>
      <PButton @click="$emit('close')">{{ t('admin.users.platformQuota.cancel') }}</PButton>
      <PButton data-quota-save variant="primary" :loading="submitting" :disabled="!user || loading || loadFailed" @click="onSave">
        {{ submitting ? t('admin.users.platformQuota.saving') : t('admin.users.platformQuota.save') }}
      </PButton>
    </template>
    <ActionConfirmation />
  </BaseDialog>
</template>

<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import { ref, reactive, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { platformQuotaPlatforms } from '@/api/admin/users'
import type { AdminUser, PlatformQuotaItem, PlatformQuotaPlatform, PlatformQuotaWindow } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PIconButton, PInlineAlert, PNumberInput, PSpinner } from '@/components/passion'

const props = defineProps<{ show: boolean; user: AdminUser | null }>()
const emit = defineEmits(['close', 'success'])

const { t } = useI18n()
const { ask, ActionConfirmation } = useActionConfirmation(() => props.show ? props.user?.id : null)
const appStore = useAppStore()
const periods = ['daily', 'weekly', 'monthly'] as const
const periodName = (period: PlatformQuotaWindow) => t(`admin.users.platformQuota.columns.${period}`)
const invalidDrafts = new Set<string>()
const draftVersion = ref(0)

function setValidity(platform: string, period: PlatformQuotaWindow, valid: boolean) {
  const key = `${platform}.${period}`
  if (valid) invalidDrafts.delete(key)
  else invalidDrafts.add(key)
}

// Invalid text can differ from the last valid model value even when that value is null.
function resetDrafts() {
  invalidDrafts.clear()
  draftVersion.value++
}

interface QuotaRow {
  platform: PlatformQuotaPlatform
  daily_limit_usd: number | null
  weekly_limit_usd: number | null
  monthly_limit_usd: number | null
  daily_usage_usd: number
  weekly_usage_usd: number
  monthly_usage_usd: number
}

const hasActiveSubscription = computed(() =>
  props.user?.subscriptions?.some((s) => s.status === 'active') ?? false
)

const loading = ref(false)
const loadFailed = ref(false)
let revision = 0
const submitting = ref(false)
const resetting = reactive<Record<string, boolean>>({})
const quotas = ref<QuotaRow[]>([])
// 已保存且至少配置了一档限额的平台。只有这些平台在后端有配额记录，重置用量窗口才有对象。
const savedConfigured = ref<Set<PlatformQuotaPlatform>>(new Set())

function configuredPlatforms(items: PlatformQuotaItem[]): Set<PlatformQuotaPlatform> {
  const out = new Set<PlatformQuotaPlatform>()
  for (const it of items) {
    if (it.daily_limit_usd != null || it.weekly_limit_usd != null || it.monthly_limit_usd != null) {
      out.add(it.platform)
    }
  }
  return out
}

function emptyRow(p: PlatformQuotaPlatform): QuotaRow {
  return {
    platform: p,
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    daily_usage_usd: 0,
    weekly_usage_usd: 0,
    monthly_usage_usd: 0,
  }
}

function normalize(items: PlatformQuotaItem[]): QuotaRow[] {
  const byPlatform = new Map<string, PlatformQuotaItem>()
  for (const it of items) byPlatform.set(it.platform, it)
  const platforms = platformQuotaPlatforms()
  const rows = platforms.map((p) => {
    const it = byPlatform.get(p)
    if (!it) return emptyRow(p)
    return {
      platform: p,
      daily_limit_usd: it.daily_limit_usd ?? null,
      weekly_limit_usd: it.weekly_limit_usd ?? null,
      monthly_limit_usd: it.monthly_limit_usd ?? null,
      daily_usage_usd: it.daily_usage_usd ?? 0,
      weekly_usage_usd: it.weekly_usage_usd ?? 0,
      monthly_usage_usd: it.monthly_usage_usd ?? 0,
    }
  })
  // 稳健性护栏：保留响应中前端未收录（后端新加）的平台行。整体替换语义下丢弃
  // 这些行，管理员不做任何修改直接保存也会软删其配额（限额 fail-open）。
  // platform 在前端收录前以服务端返回值透传（服务端返回即其白名单成员）。
  for (const it of items) {
    // PUT /admin/users/:id/platform-quotas 是整体替换语义：列表缺平台 = 保存即静默删行。
    if (platforms.includes(it.platform)) continue
    rows.push({
      platform: it.platform as PlatformQuotaPlatform,
      daily_limit_usd: it.daily_limit_usd ?? null,
      weekly_limit_usd: it.weekly_limit_usd ?? null,
      monthly_limit_usd: it.monthly_limit_usd ?? null,
      daily_usage_usd: it.daily_usage_usd ?? 0,
      weekly_usage_usd: it.weekly_usage_usd ?? 0,
      monthly_usage_usd: it.monthly_usage_usd ?? 0,
    })
  }
  return rows
}

function formatUsage(n: number): string {
  if (n == null || Number.isNaN(n)) return '-'
  return n.toFixed(2)
}

async function load() {
  if (!props.user || !props.show) return
  const request = ++revision
  loading.value = true
  loadFailed.value = false
  resetDrafts()
  try {
    const data = await adminAPI.users.getPlatformQuotas(props.user.id)
    if (request !== revision) return
    quotas.value = normalize(data.platform_quotas || [])
    savedConfigured.value = configuredPlatforms(data.platform_quotas || [])
  } catch {
    if (request === revision) loadFailed.value = true
  } finally {
    if (request === revision) loading.value = false
  }
}

watch(
  () => props.show ? props.user?.id : undefined,
  id => {
    if (id !== undefined) void load()
    else revision++
  },
  { immediate: true },
)

async function onClearAll() {
  // 二次确认：一键清空全部平台的 daily/weekly/monthly 限额属于高风险批量操作，
  // 误点后所有平台变为"无限额"，且本地无 undo 机制（需要逐个手动重填或取消保存）。
  const confirmed = await ask({
    action: t('common.clear'), subject: t('admin.users.platformQuota.title'),
    message: t('admin.users.platformQuota.clearAllConfirm')
  })
  if (!confirmed) return
  resetDrafts()
  for (const row of quotas.value) {
    row.daily_limit_usd = null
    row.weekly_limit_usd = null
    row.monthly_limit_usd = null
  }
}

async function onSave() {
  if (!props.user || submitting.value || loading.value || loadFailed.value) return
  const request = revision
  // 拒绝非法数值，避免 normalizeLimit 将其静默转换为 null（无限额）。
  const invalid = [...invalidDrafts]
  for (const row of quotas.value) {
    for (const win of periods) {
      const v = row[`${win}_limit_usd` as const]
      if (typeof v === 'number' && (!Number.isFinite(v) || v < 0)) {
        invalid.push(`${row.platform}.${win}`)
      }
    }
  }
  if (invalid.length > 0) {
    appStore.showError(t('admin.users.platformQuota.invalidNumber', { fields: invalid.join(', ') }))
    return
  }

  submitting.value = true
  try {
    const payload = quotas.value.map((r) => ({
      platform: r.platform,
      daily_limit_usd: normalizeLimit(r.daily_limit_usd),
      weekly_limit_usd: normalizeLimit(r.weekly_limit_usd),
      monthly_limit_usd: normalizeLimit(r.monthly_limit_usd),
    }))
    await adminAPI.users.updatePlatformQuotas(props.user.id, payload)
    if (revision !== request) return
    appStore.showSuccess(t('admin.users.platformQuota.updateSuccess'))
    emit('success')
    emit('close')
  } catch (e: any) {
    if (revision === request) appStore.showError(e?.response?.data?.message || t('admin.users.platformQuota.updateFailed'))
  } finally {
    submitting.value = false
  }
}

// 仅在合法输入下返回数字：null/undefined/NaN/±Inf/负数 → null（视为"无限额"）。
// 调用方在保存前拦截非法数值（见 onSave）。
function normalizeLimit(v: number | null | undefined): number | null {
  if (v === null || v === undefined) return null
  if (typeof v === 'number' && Number.isFinite(v) && v >= 0) return v
  return null
}

async function onReset(platform: PlatformQuotaPlatform, quotaWindow: PlatformQuotaWindow) {
  if (!props.user) return
  const windowLabel = t(`admin.users.platformQuota.window${quotaWindow.charAt(0).toUpperCase() + quotaWindow.slice(1)}`)
  const confirmed = await ask({
    action: t('admin.users.platformQuota.reset.button'), subject: props.user.email,
    message: t('admin.users.platformQuota.reset.confirm', { platform, window: windowLabel })
  })
  if (!confirmed) return
  const key = `${platform}.${quotaWindow}`
  const request = revision
  resetting[key] = true
  try {
    const data = await adminAPI.users.resetPlatformQuotaWindow(props.user.id, platform, quotaWindow)
    if (revision !== request) return
    // Reset is immediate, but unsaved edits to other limits belong to this form.
    const updated = normalize(data.platform_quotas || []).find(row => row.platform === platform)
    const current = quotas.value.find(row => row.platform === platform)
    if (updated && current) current[`${quotaWindow}_usage_usd`] = updated[`${quotaWindow}_usage_usd`]
    savedConfigured.value = configuredPlatforms(data.platform_quotas || [])
    appStore.showSuccess(t('admin.users.platformQuota.reset.success', { platform, window: windowLabel }))
  } catch (e: any) {
    if (revision === request) appStore.showError(e?.response?.data?.message || t('admin.users.platformQuota.reset.failed'))
  } finally {
    resetting[key] = false
  }
}
</script>

<style scoped>
.quota-editor { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); container-type: inline-size; }
.quota-editor > p, .quota-tools, .quota-usage { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.quota-table { width: 100%; table-layout: fixed; border-collapse: collapse; text-align: left; }
.quota-table th, .quota-table td { padding: var(--p-space-8); border-bottom: 1px solid var(--p-color-border-subtle); overflow-wrap: anywhere; }
.quota-table th { color: var(--p-color-text-secondary); font: var(--p-type-label); background: var(--p-color-surface-muted); }
.quota-table th:first-child { width: 17%; }
.quota-platform { font: var(--p-type-label); }
.quota-field { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-4); }
.quota-field .p-icon-button { color: var(--p-color-text-secondary); }
.quota-totals, .quota-tools { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.quota-totals > span + span::before { content: '/'; margin-inline-end: var(--p-space-8); }
.quota-tools { justify-content: space-between; }
.quota-mobile-label { display: none; }
@container (max-width: 779px) {
  .quota-table, .quota-table tbody { display: block; }
  .quota-table thead { position: absolute; width: 1px; height: 1px; clip-path: inset(50%); overflow: hidden; }
  .quota-table tr { display: grid; gap: var(--p-space-8); padding-block: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
  .quota-table tr:first-child { padding-top: 0; }
  .quota-table td { padding: 0; border: 0; min-width: 0; }
  .quota-platform { font: var(--p-type-body); font-weight: 600; }
  .quota-period, .quota-usage { display: grid; grid-template-columns: minmax(0, 32%) minmax(0, 1fr); align-items: center; gap: var(--p-space-8); }
  .quota-mobile-label { display: block; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
}
</style>
