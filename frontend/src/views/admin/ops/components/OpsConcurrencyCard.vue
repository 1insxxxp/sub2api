<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { PBadge, PButton, PEmptyState, PIconButton, PInlineAlert, PProgress, PSkeleton, PSwitch } from '@/components/passion'
import type { Tone } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import { opsAPI, type OpsAccountAvailabilityStatsResponse, type OpsConcurrencyStatsResponse, type OpsUserConcurrencyStatsResponse } from '@/api/admin/ops'

interface Props {
  platformFilter?: string
  groupIdFilter?: number | null
  refreshToken: number
}

const props = withDefaults(defineProps<Props>(), {
  platformFilter: '',
  groupIdFilter: null
})

const { t } = useI18n()

const loading = ref(false)
const errorMessage = ref('')
const concurrency = ref<OpsConcurrencyStatsResponse | null>(null)
const availability = ref<OpsAccountAvailabilityStatsResponse | null>(null)
const userConcurrency = ref<OpsUserConcurrencyStatsResponse | null>(null)

// 用户视图开关
const showByUser = ref(false)

const realtimeEnabled = computed(() => {
  if (showByUser.value) return userConcurrency.value?.enabled ?? true
  return (concurrency.value?.enabled ?? true) && (availability.value?.enabled ?? true)
})

function safeNumber(n: unknown): number {
  return typeof n === 'number' && Number.isFinite(n) ? n : 0
}

// 计算显示维度
const displayDimension = computed<'platform' | 'group' | 'account' | 'user'>(() => {
  if (showByUser.value) {
    return 'user'
  }
  if (typeof props.groupIdFilter === 'number' && props.groupIdFilter > 0) {
    return 'account'
  }
  if (props.platformFilter) {
    return 'group'
  }
  return 'platform'
})

// 平台/分组汇总行数据
interface SummaryRow {
  key: string
  name: string
  platform?: string
  // 账号统计
  total_accounts: number
  available_accounts: number
  rate_limited_accounts: number
  error_accounts: number
  // 并发统计
  total_concurrency: number
  used_concurrency: number
  waiting_in_queue: number
  // 计算字段
  availability_percentage: number
  concurrency_percentage: number
}

// 账号详细行数据
interface AccountRow {
  key: string
  name: string
  platform: string
  group_name: string
  // 并发
  current_in_use: number
  max_capacity: number
  waiting_in_queue: number
  load_percentage: number
  // 状态
  is_available: boolean
  is_rate_limited: boolean
  rate_limit_remaining_sec?: number
  is_overloaded: boolean
  overload_remaining_sec?: number
  has_error: boolean
  error_message?: string
}

// 用户行数据
interface UserRow {
  key: string
  user_id: number
  user_email: string
  username: string
  current_in_use: number
  max_capacity: number
  waiting_in_queue: number
  load_percentage: number
}

// 平台维度汇总
const platformRows = computed((): SummaryRow[] => {
  const concStats = concurrency.value?.platform || {}
  const availStats = availability.value?.platform || {}

  const platforms = new Set([...Object.keys(concStats), ...Object.keys(availStats)])

  return Array.from(platforms).map(platform => {
    const conc = concStats[platform] || {}
    const avail = availStats[platform] || {}

    const totalAccounts = safeNumber(avail.total_accounts)
    const availableAccounts = safeNumber(avail.available_count)
    const totalConcurrency = safeNumber(conc.max_capacity)
    const usedConcurrency = safeNumber(conc.current_in_use)

    return {
      key: platform,
      name: platform.toUpperCase(),
      total_accounts: totalAccounts,
      available_accounts: availableAccounts,
      rate_limited_accounts: safeNumber(avail.rate_limit_count),


      error_accounts: safeNumber(avail.error_count),
      total_concurrency: totalConcurrency,
      used_concurrency: usedConcurrency,
      waiting_in_queue: safeNumber(conc.waiting_in_queue),
      availability_percentage: totalAccounts > 0 ? Math.round((availableAccounts / totalAccounts) * 100) : 0,
      concurrency_percentage: totalConcurrency > 0 ? Math.round((usedConcurrency / totalConcurrency) * 100) : 0
    }
  }).sort((a, b) => b.concurrency_percentage - a.concurrency_percentage)
})

// 分组维度汇总
const groupRows = computed((): SummaryRow[] => {
  const concStats = concurrency.value?.group || {}
  const availStats = availability.value?.group || {}

  const groupIds = new Set([...Object.keys(concStats), ...Object.keys(availStats)])

  const rows = Array.from(groupIds)
    .map(gid => {
      const conc = concStats[gid] || {}
      const avail = availStats[gid] || {}

      // 只显示匹配的平台
      if (props.platformFilter && conc.platform !== props.platformFilter && avail.platform !== props.platformFilter) {
        return null
      }

      const totalAccounts = safeNumber(avail.total_accounts)
      const availableAccounts = safeNumber(avail.available_count)
      const totalConcurrency = safeNumber(conc.max_capacity)
      const usedConcurrency = safeNumber(conc.current_in_use)

      return {
        key: gid,
        name: String(conc.group_name || avail.group_name || `Group ${gid}`),
        platform: String(conc.platform || avail.platform || ''),
        total_accounts: totalAccounts,
        available_accounts: availableAccounts,
        rate_limited_accounts: safeNumber(avail.rate_limit_count),
        error_accounts: safeNumber(avail.error_count),
        total_concurrency: totalConcurrency,
        used_concurrency: usedConcurrency,
        waiting_in_queue: safeNumber(conc.waiting_in_queue),
        availability_percentage: totalAccounts > 0 ? Math.round((availableAccounts / totalAccounts) * 100) : 0,
        concurrency_percentage: totalConcurrency > 0 ? Math.round((usedConcurrency / totalConcurrency) * 100) : 0
      }
    })
    .filter((row): row is NonNullable<typeof row> => row !== null)

  return rows.sort((a, b) => b.concurrency_percentage - a.concurrency_percentage)
})

// 账号维度详细
const accountRows = computed((): AccountRow[] => {
  const concStats = concurrency.value?.account || {}
  const availStats = availability.value?.account || {}

  const accountIds = new Set([...Object.keys(concStats), ...Object.keys(availStats)])

  const rows = Array.from(accountIds)
    .map(aid => {
      const conc = concStats[aid] || {}
      const avail = availStats[aid] || {}

      // 只显示匹配的分组
      if (typeof props.groupIdFilter === 'number' && props.groupIdFilter > 0) {
        if (conc.group_id !== props.groupIdFilter && avail.group_id !== props.groupIdFilter) {
          return null
        }
      }

      return {
        key: aid,
        name: String(conc.account_name || avail.account_name || `Account ${aid}`),
        platform: String(conc.platform || avail.platform || ''),
        group_name: String(conc.group_name || avail.group_name || ''),
        current_in_use: safeNumber(conc.current_in_use),
        max_capacity: safeNumber(conc.max_capacity),
        waiting_in_queue: safeNumber(conc.waiting_in_queue),
        load_percentage: safeNumber(conc.load_percentage),
        is_available: avail.is_available || false,
        is_rate_limited: avail.is_rate_limited || false,
        rate_limit_remaining_sec: avail.rate_limit_remaining_sec,
        is_overloaded: avail.is_overloaded || false,
        overload_remaining_sec: avail.overload_remaining_sec,
        has_error: avail.has_error || false,
        error_message: avail.error_message || ''
      }
    })
    .filter((row): row is NonNullable<typeof row> => row !== null)

  return rows.sort((a, b) => {
    // 优先显示异常账号
    if (a.has_error !== b.has_error) return a.has_error ? -1 : 1
    if (a.is_rate_limited !== b.is_rate_limited) return a.is_rate_limited ? -1 : 1
    // 然后按负载排序
    return b.load_percentage - a.load_percentage
  })
})

// 用户维度详细
const userRows = computed((): UserRow[] => {
  const userStats = userConcurrency.value?.user || {}

  return Object.keys(userStats)
    .map(uid => {
      const u = userStats[uid] || {}
      return {
        key: uid,
        user_id: safeNumber(u.user_id),
        user_email: u.user_email || `User ${uid}`,
        username: u.username || '',
        current_in_use: safeNumber(u.current_in_use),
        max_capacity: safeNumber(u.max_capacity),
        waiting_in_queue: safeNumber(u.waiting_in_queue),
        load_percentage: safeNumber(u.load_percentage)
      }
    })
    .sort((a, b) => b.current_in_use - a.current_in_use || b.load_percentage - a.load_percentage)
})

// 根据维度选择数据
const displayRows = computed(() => {
  if (displayDimension.value === 'user') return userRows.value
  if (displayDimension.value === 'account') return accountRows.value
  if (displayDimension.value === 'group') return groupRows.value
  return platformRows.value
})

const displayTitle = computed(() => {
  if (displayDimension.value === 'user') return t('admin.ops.concurrency.byUser')
  if (displayDimension.value === 'account') return t('admin.ops.concurrency.byAccount')
  if (displayDimension.value === 'group') return t('admin.ops.concurrency.byGroup')
  return t('admin.ops.concurrency.byPlatform')
})

let requestSequence = 0
onBeforeUnmount(() => { requestSequence++ })
async function loadData() {
  const sequence = ++requestSequence
  loading.value = true
  errorMessage.value = ''
  try {
    if (showByUser.value) {
      // 用户视图模式只加载用户并发数据
      const userData = await opsAPI.getUserConcurrencyStats()
      if (sequence !== requestSequence) return
      userConcurrency.value = userData
    } else {
      // 常规模式加载账号/平台/分组数据
      const [concData, availData] = await Promise.all([
        opsAPI.getConcurrencyStats(props.platformFilter, props.groupIdFilter),
        opsAPI.getAccountAvailabilityStats(props.platformFilter, props.groupIdFilter)
      ])
      if (sequence !== requestSequence) return
      concurrency.value = concData
      availability.value = availData
    }
  } catch (err: any) {
    if (sequence !== requestSequence) return
    errorMessage.value = err?.response?.data?.detail || t('admin.ops.concurrency.loadFailed')
  } finally {
    if (sequence === requestSequence) loading.value = false
  }
}

// 刷新节奏由父组件统一控制（OpsDashboard Header 的刷新状态/倒计时）
watch(
  () => props.refreshToken,
  () => {
    if (!realtimeEnabled.value) return
    loadData()
  }
)

watch(() => [showByUser.value, props.platformFilter, props.groupIdFilter], () => {
  concurrency.value = null
  availability.value = null
  userConcurrency.value = null
  loadData()
}, { immediate: true })

function loadTone(load: number): Tone {
  return load >= 90 ? 'danger' : load >= 50 ? 'warning' : 'success'
}
function accountStatus(row: AccountRow): { label: string; tone: Tone } {
  if (row.is_available) return { label: t('admin.ops.accountAvailability.available'), tone: 'success' }
  if (row.is_rate_limited) return { label: t('admin.ops.accountAvailability.rateLimited') + ' ' + formatDuration(row.rate_limit_remaining_sec || 0), tone: 'warning' }
  if (row.is_overloaded) return { label: t('admin.ops.accountAvailability.overloaded') + ' ' + formatDuration(row.overload_remaining_sec || 0), tone: 'danger' }
  if (row.has_error) return { label: t('admin.ops.accountAvailability.accountError'), tone: 'danger' }
  return { label: t('admin.ops.accountAvailability.unavailable'), tone: 'neutral' }
}

function formatDuration(seconds: number): string {
  if (seconds <= 0) return '0s'
  if (seconds < 60) return `${Math.round(seconds)}s`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m`
  const hours = Math.floor(minutes / 60)
  return `${hours}h`
}


</script>

<template>
  <section class="ops-concurrency" :aria-busy="loading">
    <header><h2>{{ t('admin.ops.concurrency.title') }}</h2><div class="ops-concurrency-actions"><PSwitch v-model="showByUser" :label="t('admin.ops.concurrency.byUser')" /><PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadData" /></div></header>
    <PInlineAlert v-if="errorMessage" tone="warning" :title="errorMessage"><template #actions><PButton variant="ghost" @click="loadData">{{ t('common.retry') }}</PButton></template></PInlineAlert>
    <PEmptyState v-if="!realtimeEnabled" :title="t('admin.ops.concurrency.disabledHint')" />
    <template v-else>
      <div class="ops-concurrency-caption"><span>{{ displayTitle }}</span><span>{{ t('admin.ops.concurrency.totalRows', { count: displayRows.length }) }}</span></div>
      <PSkeleton v-if="loading && !displayRows.length" height="240px" />
      <PEmptyState v-else-if="!displayRows.length && !errorMessage" :title="t('admin.ops.concurrency.empty')" />
      <div v-else class="ops-concurrency-list" tabindex="0" :aria-label="displayTitle">
        <template v-if="displayDimension === 'user'">
          <article v-for="row in userRows" :key="row.key">
            <div class="ops-concurrency-name"><h3>{{ row.username || row.user_email }}</h3><strong>{{ row.current_in_use }} / {{ row.max_capacity }}</strong></div>
            <p v-if="row.username">{{ row.user_email }}</p>
            <PProgress :value="Math.max(0, Math.min(100, row.load_percentage))" :label="row.username || row.user_email" :value-text="row.load_percentage + '%'" :tone="loadTone(row.load_percentage)" />
            <dl><div><dt>{{ t('admin.ops.concurrency.load') }}</dt><dd>{{ Math.round(row.load_percentage) }}%</dd></div><div><dt>{{ t('admin.ops.queue') }}</dt><dd>{{ row.waiting_in_queue }}</dd></div></dl>
          </article>
        </template>
        <template v-else-if="displayDimension === 'account'">
          <article v-for="row in accountRows" :key="row.key">
            <div class="ops-concurrency-name"><h3>{{ row.name }}</h3><strong>{{ row.current_in_use }} / {{ row.max_capacity }}</strong></div>
            <p>{{ row.group_name }}</p><PBadge :tone="accountStatus(row).tone">{{ accountStatus(row).label }}</PBadge>
            <PProgress :value="Math.max(0, Math.min(100, row.load_percentage))" :label="row.name" :tone="loadTone(row.load_percentage)" />
            <dl><div><dt>{{ t('admin.ops.concurrency.load') }}</dt><dd>{{ Math.round(row.load_percentage) }}%</dd></div><div><dt>{{ t('admin.ops.queue') }}</dt><dd>{{ row.waiting_in_queue }}</dd></div></dl>
            <p v-if="row.has_error && row.error_message" class="ops-concurrency-error">{{ row.error_message }}</p>
          </article>
        </template>
        <template v-else>
          <article v-for="row in displayRows as SummaryRow[]" :key="row.key">
            <div class="ops-concurrency-name"><h3>{{ row.name }}</h3><strong>{{ row.used_concurrency }} / {{ row.total_concurrency }}</strong></div>
            <p v-if="row.platform">{{ row.platform }}</p>
            <PProgress :value="Math.max(0, Math.min(100, row.concurrency_percentage))" :label="row.name" :tone="loadTone(row.concurrency_percentage)" />
            <dl><div><dt>{{ t('admin.ops.concurrency.load') }}</dt><dd>{{ row.concurrency_percentage }}%</dd></div><div><dt>{{ t('admin.ops.accountAvailability.available') }}</dt><dd>{{ row.available_accounts }} / {{ row.total_accounts }} ({{ row.availability_percentage }}%)</dd></div><div><dt>{{ t('admin.ops.accountAvailability.rateLimited') }}</dt><dd>{{ row.rate_limited_accounts }}</dd></div><div><dt>{{ t('admin.ops.accountAvailability.accountError') }}</dt><dd>{{ row.error_accounts }}</dd></div><div><dt>{{ t('admin.ops.queue') }}</dt><dd>{{ row.waiting_in_queue }}</dd></div></dl>
          </article>
        </template>
      </div>
    </template>
  </section>
</template>

<style scoped>
.ops-concurrency { display: grid; align-content: start; gap: 12px; min-width: 0; color: var(--p-color-text); }
.ops-concurrency header, .ops-concurrency-name, .ops-concurrency-caption { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; }
.ops-concurrency h2 { margin: 0; font-size: 14px; font-weight: 600; }
.ops-concurrency-actions { display: flex; align-items: center; gap: 8px; }
.ops-concurrency-caption { font-size: 12px; color: var(--p-color-text-secondary); }
.ops-concurrency-list { min-width: 0; max-height: 360px; overflow: auto; scrollbar-width: thin; overscroll-behavior: contain; }
.ops-concurrency-list:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-concurrency article { display: grid; gap: 8px; padding-block: 12px; border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-concurrency h3 { margin: 0; font-size: 13px; font-weight: 600; overflow-wrap: anywhere; }
.ops-concurrency strong { font-size: 13px; font-weight: 600; font-variant-numeric: tabular-nums; }
.ops-concurrency p { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.ops-concurrency dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 6px 12px; margin: 0; font-size: 12px; }
.ops-concurrency dl > div { display: flex; flex-wrap: wrap; gap: 4px; }
.ops-concurrency dt { color: var(--p-color-text-secondary); }.ops-concurrency dd { margin: 0; font-variant-numeric: tabular-nums; }
.ops-concurrency .ops-concurrency-error { color: var(--p-color-danger); }
@media (max-width: 639px) {
  .ops-concurrency-list { max-height: none; }
  .ops-concurrency article { padding-block: 10px; }
  .ops-concurrency-actions { margin-inline-start: auto; }
}
</style>
