<template>
  <component :is="authStore.isAuthenticated ? AppLayout : 'div'" class="model-status-page model-status-workspace" v-bind="authStore.isAuthenticated ? {} : appearance" :class="{ 'passion-ui public-data status-guest': !authStore.isAuthenticated, 'status-capture-mode': captureMode }">
    <PlazaNavBar v-if="!standalone && !authStore.isAuthenticated && !captureMode" login-redirect="/model-status" />
    <component :is="authStore.isAuthenticated ? 'section' : 'main'" v-bind="appearance" class="passion-ui status-content" :class="authStore.isAuthenticated ? 'status-content-embedded user-workspace' : 'public-data'" :aria-busy="loading">
      <div
        class="status-heading p-page-header"
        :class="{ 'sr-only': captureMode }"
        :data-page-heading="authStore.isAuthenticated && !captureMode ? '' : undefined"
      >
        <h1 class="p-page-title">{{ t('modelStatus.title') }}</h1>
        <span v-if="report && !captureMode && !authStore.isAuthenticated && !mobile" class="model-count">{{ t('modelStatus.modelCount', { count: filteredModelCount }) }}</span>
        <a v-if="standalone && !captureMode" class="status-home-link" href="https://api.passionapi.com/">
          <PublicLogo width="16" height="16" /> Passion API <PIcon name="externalLink" size="small" />
        </a>
      </div>
      <div v-if="!captureMode" ref="toolbar" class="status-toolbar-shell workspace-toolbar">
        <div class="status-filters">
          <PSearchInput v-model="modelSearch" size="comfortable" :label="t('modelStatus.searchPlaceholder')"
            :placeholder="t(mobile ? 'modelStatus.searchShort' : 'modelStatus.searchPlaceholder')" :clear-label="t('modelStatus.clearSearch')"
            inputmode="search" data-testid="model-search" />
          <Select v-if="mobile" v-model="groupFilter" class="group-filter" :class="{ selected: groupFilter }"
            :options="groupOptions" :aria-label="t('modelStatus.group')" mobile-sheet passion>
            <template #selected><PIcon name="filter" /></template>
          </Select>
          <PSelect v-else :model-value="groupFilter" :options="groupOptions" :label="t('modelStatus.group')"
            @update:model-value="groupFilter = $event ?? ''" />
          <span v-if="report && authStore.isAuthenticated && !mobile" class="model-count">{{ t('modelStatus.modelCount', { count: filteredModelCount }) }}</span>
          <span class="refresh-countdown" data-testid="refresh-countdown" role="timer">
            {{ loading ? t('modelStatus.refreshing') : t('modelStatus.autoRefreshIn', { seconds: refreshCountdown }) }}
          </span>
          <PIconButton class="refresh-button" data-testid="refresh" icon="refresh" size="comfortable" variant="secondary"
            :label="t('common.refresh')" :loading="loading" @click="refreshAll" />
        </div>
        <div v-if="mobile && report" class="group-context">
          <span class="group-context-name">{{ showGroupContext && activeGroup ? activeGroup.name : selectedGroupLabel }}</span>
          <span>{{ t('modelStatus.modelCount', { count: filteredModelCount }) }}</span>
        </div>
        <PInlineAlert v-if="customGroupsLoadFailed" data-testid="custom-group-load-warning" tone="warning" class="status-notice">
          {{ t('modelStatus.customGroupsLoadFailed') }}
        </PInlineAlert>
      </div>

      <PInlineAlert v-if="loadFailed" urgent tone="danger" class="status-notice">
        {{ t(report ? 'modelStatus.refreshFailed' : 'modelStatus.loadFailed') }}
        <template #actions>
          <PButton data-testid="retry" class="status-recovery-action" size="compact" :loading="loading" @click="loadReport">
            <PIcon name="refresh" size="small" />{{ t('common.retry') }}
          </PButton>
        </template>
      </PInlineAlert>
      <div v-if="loading && !report" role="status" class="status-empty">
        <PSpinner label="" /> {{ t('modelStatus.loading') }}
      </div>

      <template v-if="report">
        <PInlineAlert v-if="stale" tone="warning" class="status-notice">
          {{ t('modelStatus.staleData', { minutes: staleReportThresholdMinutes }) }}
        </PInlineAlert>
        <PEmptyState v-if="!report.groups.length || !filteredGroups.length" class="status-empty" :title="t(emptyStateKey)"
          :illustration="modelSearch || groupFilter ? 'search' : 'empty'">
          <template #action>
            <PButton v-if="groupFilter && report.groups.length" class="status-recovery-action" data-testid="clear-filter" @click="clearGroupFilter">
              {{ t('modelStatus.allGroups') }}
            </PButton>
          </template>
        </PEmptyState>

        <div v-if="visibleGroups.length" ref="statusGroups" class="status-groups">
          <div v-if="hasTimeline" class="recent-heading">
            <span>{{ t('modelStatus.fifteenMinuteBuckets') }}</span>
            <ul class="interval-legend" :aria-label="t('modelStatus.intervalLegend')">
              <li><i class="bucket-success" />&gt; 80%</li>
              <li><i class="bucket-degraded" />50–80%</li>
              <li><i class="bucket-failure" />&lt; 50%</li>
              <li><i class="unrated-swatch" />{{ t('modelStatus.unrated') }}</li>
            </ul>
          </div>
          <section v-for="group in visibleGroups" :key="group.id" v-memo="[group, locale, bucketAnchorKey.startsWith(`${group.id}:`) ? bucketAnchorKey : '']" class="status-group" :aria-labelledby="`status-group-${group.id}`">
            <header class="group-heading" :data-group-id="group.id">
              <span class="group-provider-icons" aria-hidden="true">
                <span v-if="getKeyGroupProvider(group) === 'image' || getKeyGroupProvider(group) === 'other'" class="group-provider-icon group-provider-icon-fallback">
                  <Icon :name="getKeyGroupProvider(group) === 'image' ? 'sparkles' : 'grid'" size="sm" />
                </span>
                <span
                  v-for="platform in KEY_GROUP_PROVIDER_ICONS[getKeyGroupProvider(group)]"
                  :key="platform"
                  class="group-provider-icon"
                  :class="platformBadgeLightClass(platform)"
                >
                  <PlatformIcon :platform="platform" size="sm" />
                </span>
              </span>
              <h2 :id="`status-group-${group.id}`">{{ group.name }}</h2>
              <span class="group-size">{{ formatCount(group.models.length) }}</span>
            </header>
            <div class="model-grid">
              <article v-for="model in group.visibleModels" :key="`${model.platform}:${model.name}`" class="model-row workspace-surface" data-testid="model-row">
                <div class="model-identity model-identity-stack">
                  <div class="model-title">
                    <h3>{{ model.name }}</h3>
                  </div>
                  <span class="model-status-rate">
                    <span class="sr-only">{{ t('modelStatus.successRate') }}</span>
                    <strong>{{ formatRate(modelMetricsForDisplay(model)) }}</strong>
                  </span>
                  <span class="sr-only model-health"><span class="badge health-badge health-badge-readable" :class="healthBadgeClasses[modelHealthForDisplay(model)]">{{ t(`modelStatus.health.${modelHealthForDisplay(model)}`) }}</span></span>
                  <span class="sr-only health-light" :class="{ 'health-light-observed': hasObservedOutcomes(modelMetricsForDisplay(model)) }" :data-health="modelHealthForDisplay(model)" :style="healthLightStyle(modelMetricsForDisplay(model))" />
                  <span class="sr-only outcome-counts" aria-hidden="true">{{ formatCount(modelMetricsForDisplay(model).success) }} {{ formatCount(modelMetricsForDisplay(model).failure) }} {{ formatCount(modelMetricsForDisplay(model).empty) }}</span>
                </div>

                <div class="recent-results">
                  <template v-if="model.buckets?.length">
                  <div class="recent-bars status-bucket-grid" role="group" :aria-label="`${model.name} · ${t('modelStatus.fifteenMinuteBuckets')}`" @keydown="navigateBuckets" @pointercancel="closeBucket">
                    <button
                      v-for="(bucket, index) in modelBuckets(model)"
                      :key="`${bucket.start_at}:${index}`"
                      type="button"
                      class="recent-bar bucket-light"
                      :tabindex="index === 0 ? 0 : -1"
                      data-testid="status-bucket"
                      :class="`bucket-${bucketOutcome(bucket)}`"
                      :data-outcome="bucketOutcome(bucket) === 'unknown' || bucket.total <= 0 ? undefined : bucketOutcome(bucket)"
                      :aria-expanded="bucketAnchorKey === bucketKey(`${group.id}:${model.platform}:${model.name}`, bucket)"
                      :aria-label="bucketLabel(bucket)"
                      @focus="focusBucket($event, bucket, `${group.id}:${model.platform}:${model.name}`)"
                      @pointerenter="$event.pointerType === 'mouse' && showBucket($event, bucket, `${group.id}:${model.platform}:${model.name}`)"
                      @pointerleave="$event.pointerType === 'mouse' && closeBucket()"
                      @pointerup="$event.isPrimary && $event.pointerType !== 'mouse' && showBucket($event, bucket, `${group.id}:${model.platform}:${model.name}`)"
                      @click="$event.detail === 0 && toggleBucket($event, bucket, `${group.id}:${model.platform}:${model.name}`)"
                      @blur="$event.currentTarget === bucketAnchor && closeBucket()"
                    />
                  </div>
                  <div class="recent-heading-axis"><span>{{ t('modelStatus.dayAgo') }}</span><span>{{ t('modelStatus.latest') }}</span></div>
                  </template>
                  <template v-else>
                    <div class="recent-bars" :aria-label="t('modelStatus.recentRequests', { count: 30 })">
                      <span v-for="index in Math.max(0, 30 - (model.recent?.length ?? 0))" :key="`placeholder-${index}`" class="recent-placeholder" aria-hidden="true" />
                      <span v-for="(result, index) in model.recent ?? []" :key="`${result.at}:${index}`" class="recent-bar" :class="result.outcome === 'unknown' ? 'recent-incomplete' : `outcome-${result.outcome}`" :data-outcome="result.outcome === 'unknown' ? undefined : result.outcome" :title="resultLabel(result.at, result.outcome, result.status_code)" />
                    </div>
                    <div class="recent-heading-axis"><span>{{ t('modelStatus.recentRequests', { count: 30 }) }}</span><span>{{ t('modelStatus.newer') }}</span></div>
                  </template>
                </div>

              </article>
            </div>
          </section>
        </div>
        <span v-if="captureMode && !loading && !loadFailed" data-testid="model-status-ready" aria-hidden="true" />
        <div v-if="hasMoreModels" class="load-more-wrap">
          <PButton class="load-more-models" :loading="loadingMoreModels" aria-live="polite" @click="loadMoreModels">
            {{ t(loadingMoreModels ? 'modelStatus.loadingMoreModels' : 'modelStatus.loadMoreModels') }}
          </PButton>
          <span ref="loadMoreSentinel" class="load-more-sentinel" aria-hidden="true" />
        </div>
      </template>
    </component>
    <PIconButton v-if="showBackToTop && !captureMode" v-bind="appearance" class="passion-ui back-to-top"
      variant="primary" icon="arrowUp" data-testid="back-to-top" :label="t('modelStatus.backToTop')" @click="scrollToTop" />
    <Teleport to="body">
      <div v-if="selectedBucket" ref="bucketPopover" data-testid="bucket-popover" v-bind="appearance" class="passion-ui bucket-popover" :class="{ 'public-data': !authStore.isAuthenticated }" :style="bucketPosition" role="status">
        <p class="bucket-popover-time">{{ formatRange(selectedBucket.start_at, selectedBucket.end_at) }}</p>
        <div class="bucket-popover-status">
          <span class="bucket-popover-dot" :class="`bucket-${bucketOutcome(selectedBucket)}`" aria-hidden="true" />
          {{ bucketStatusLabel(selectedBucket) }}
        </div>
        <p class="bucket-popover-rate">
          <span>{{ t('modelStatus.successRate') }}</span>
          <strong>{{ bucketSuccessRate(selectedBucket) }}</strong>
        </p>
      </div>
    </Teleport>
  </component>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type CSSProperties } from 'vue'
import { useI18n } from 'vue-i18n'
import { getModelStatus, type ModelStatusBucket, type ModelStatusHealth, type ModelStatusMetrics, type ModelStatusModel, type ModelStatusOutcome, type ModelStatusResponse } from '@/api/modelStatus'
import { filterModelStatusGroups, normalizeModelStatusSearch } from './modelStatusSearch'
import { customGroupsAPI } from '@/api/customGroups'
import type { UserCustomGroup } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { KEY_GROUP_PROVIDER_ICONS, getKeyGroupProvider } from '@/utils/keyGroupProviders'
import { platformBadgeLightClass } from '@/utils/platformColors'
import '@/styles/public-brand.css'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import { PButton, PEmptyState, PIcon, PIconButton, PInlineAlert, PSearchInput, PSelect, PSpinner } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import Select from '@/components/common/Select.vue'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'

defineProps<{ standalone?: boolean }>()

const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const countFormatter = computed(() => new Intl.NumberFormat(locale.value))
const rateFormatter = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }))
const bucketStartFormatter = computed(() => new Intl.DateTimeFormat(locale.value, {
  month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false,
}))
const bucketEndFormatter = computed(() => new Intl.DateTimeFormat(locale.value, {
  hour: '2-digit', minute: '2-digit', hour12: false,
}))
const authStore = useAuthStore()
const appStore = useAppStore()
const report = ref<ModelStatusResponse | null>(null)
const customGroups = ref<UserCustomGroup[]>([])
const customGroupsReady = ref(false)
const customGroupsLoadFailed = ref(false)
const loading = ref(true)
const loadFailed = ref(false)
const captureMode = typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('capture') === 'all'
const captureSearch = typeof window !== 'undefined' ? (new URLSearchParams(window.location.search).get('search') ?? '').trim() : ''
const modelSearch = ref(captureSearch)
const groupFilterStorageKey = 'model-status-group-filter'
const captureGroupFilter = typeof window !== 'undefined' ? (new URLSearchParams(window.location.search).get('group_id') ?? '').trim() : ''
const groupFilter = ref(captureMode ? captureGroupFilter : readStoredGroupFilter())
const visibleModelLimit = ref(40)
const loadingMoreModels = ref(false)
const loadMoreSentinel = ref<HTMLElement | null>(null)
const now = ref(Date.now())
const mobileBreakpoint = 767
const mobile = ref(window.innerWidth <= mobileBreakpoint)
const backToTopThreshold = 320
const toolbar = ref<HTMLElement | null>(null)
const refreshIntervalSeconds = 30
const refreshCountdown = ref(refreshIntervalSeconds)
const showBackToTop = ref(false)
const activeGroupId = ref('')
const showGroupContext = ref(false)
const statusGroups = ref<HTMLElement | null>(null)
const healthBadgeClasses: Record<ModelStatusHealth, string> = {
  healthy: 'badge-success',
  degraded: 'badge-warning',
  unavailable: 'badge-danger',
  insufficient_data: 'badge-gray',
  no_data: 'badge-gray',
  unknown: 'badge-gray',
}
let request: AbortController | null = null
let customGroupsRequest: AbortController | null = null
let timer: ReturnType<typeof setInterval> | undefined
let refreshCountdownTimer: ReturnType<typeof setInterval> | undefined
let loadMoreObserver: IntersectionObserver | null = null
let loadMoreTimer: ReturnType<typeof setTimeout> | undefined
let groupContextObserver: IntersectionObserver | null = null
let disposed = false

function readStoredGroupFilter(): string {
  try {
    return window.localStorage.getItem(groupFilterStorageKey) ?? ''
  } catch {
    return ''
  }
}

function persistGroupFilter(value: string) {
  try {
    if (value) {
      window.localStorage.setItem(groupFilterStorageKey, value)
    } else {
      window.localStorage.removeItem(groupFilterStorageKey)
    }
  } catch {
    // Storage can be unavailable in private browsing or restricted webviews.
  }
}

function isCustomGroupFilter(value: string): boolean {
  return value.startsWith('custom:')
}

function modelSourceKey(groupId: number, modelName: string): string {
  return `${groupId}:${modelName.trim().toLocaleLowerCase()}`
}

function authIdentity(): string {
  if (!authStore.isAuthenticated) return 'guest'
  return `user:${authStore.user?.id ?? 'unknown'}`
}

function validateGroupFilter(groups: ModelStatusResponse['groups']) {
  if (!groupFilter.value || isCustomGroupFilter(groupFilter.value)) return
  if (!groups.some(group => String(group.id) === groupFilter.value)) groupFilter.value = ''
}

function validateCustomGroupFilter() {
  if (!isCustomGroupFilter(groupFilter.value) || !customGroupsReady.value) return
  if (!selectedCustomGroup.value) groupFilter.value = ''
}

async function loadCustomGroups() {
  if (captureMode || !authStore.isAuthenticated || disposed) {
    customGroupsRequest?.abort()
    customGroupsRequest = null
    customGroups.value = []
    customGroupsReady.value = true
    customGroupsLoadFailed.value = false
    validateCustomGroupFilter()
    return
  }

  customGroupsRequest?.abort()
  const controller = new AbortController()
  const identity = authIdentity()
  customGroupsRequest = controller
  customGroups.value = []
  customGroupsReady.value = false
  customGroupsLoadFailed.value = false

  try {
    const groups = await customGroupsAPI.list({ signal: controller.signal })
    if (disposed || controller.signal.aborted || identity !== authIdentity()) return
    customGroups.value = groups.filter(group => group.status === 'active')
    customGroupsLoadFailed.value = false
    customGroupsReady.value = true
    validateCustomGroupFilter()
  } catch {
    if (controller.signal.aborted || disposed || identity !== authIdentity()) return
    customGroups.value = []
    customGroupsLoadFailed.value = true
    customGroupsReady.value = true
    validateCustomGroupFilter()
  } finally {
    if (customGroupsRequest === controller) customGroupsRequest = null
  }
}

// The backend keeps a completed report cached for five minutes. Allow a
// small buffer before warning so normal cache reuse is not reported as stale;
// the notice is for a genuinely stuck refresh (older than six minutes).
const staleReportThresholdMinutes = 6
const stale = computed(() => !!report.value && !report.value.snapshot_at && now.value - Date.parse(report.value.generated_at) > staleReportThresholdMinutes * 60_000)
const selectedBucket = ref<ModelStatusBucket | null>(null)
const bucketPopover = ref<HTMLElement | null>(null)
const bucketAnchorKey = ref('')
const bucketPosition = ref<CSSProperties>({ top: '0px', left: '0px', visibility: 'hidden' })
let bucketAnchor: HTMLElement | null = null
const activeCustomGroups = computed(() => customGroups.value.filter(group => group.status === 'active'))
const selectedCustomGroup = computed(() => {
  if (captureMode || !groupFilter.value.startsWith('custom:')) return null
  const id = Number(groupFilter.value.slice('custom:'.length))
  return activeCustomGroups.value.find(group => group.id === id) ?? null
})
const customGroupFilterPending = computed(() => isCustomGroupFilter(groupFilter.value) && !customGroupsReady.value)
const groupOptions = computed(() => [
  { value: '', label: t('modelStatus.allGroups'), platform: 'composite' },
  ...(report.value?.groups ?? []).map(group => ({ value: String(group.id), label: group.name, platform: group.platform })),
  ...(customGroupFilterPending.value ? [{ value: groupFilter.value, label: t('modelStatus.customGroupLoading'), platform: 'custom' }] : []),
  ...(!captureMode ? activeCustomGroups.value.map(group => ({
    value: `custom:${group.id}`,
    label: `${t('modelStatus.customGroupPrefix')}: ${group.name}`,
    platform: 'custom',
  })) : []),
])
const selectedGroupLabel = computed(() => groupOptions.value.find(option => option.value === groupFilter.value)?.label ?? t('modelStatus.allGroups'))
const filteredGroups = computed(() => {
  const customSources = new Set(
    selectedCustomGroup.value?.models
      .filter(source => source.source_available !== false)
      .map(source => modelSourceKey(source.source_group_id, source.source_model)) ?? [],
  )
  const groups = (report.value?.groups ?? [])
    .filter(group => !groupFilter.value || customGroupFilterPending.value || selectedCustomGroup.value || String(group.id) === groupFilter.value)
    .map(group => {
      const models = selectedCustomGroup.value
        ? group.models.filter(model => customSources.has(modelSourceKey(group.id, model.name)))
        : group.models
      return models.length ? { ...group, models } : null
    })
    .filter((group): group is NonNullable<typeof group> => !!group)
  if (captureMode) {
    const query = normalizeModelStatusSearch(modelSearch.value)
    return groups.filter(group => !query || group.name.toLocaleLowerCase().includes(query) || group.models.some(model => `${model.name} ${model.platform}`.toLocaleLowerCase().includes(query)))
  }
  return filterModelStatusGroups(groups, modelSearch.value)
})
const filteredModelCount = computed(() => filteredGroups.value.reduce((count, group) => count + group.models.length, 0))
const emptyStateKey = computed(() => {
  if (!report.value?.groups.length) return 'modelStatus.noModels'
  if (selectedCustomGroup.value) return 'modelStatus.noCustomGroupMatches'
  if (normalizeModelStatusSearch(modelSearch.value)) return 'modelStatus.noSearchMatches'
  return 'modelStatus.noMatches'
})
const visibleGroups = computed(() => {
  if (captureMode) {
    return filteredGroups.value
      .filter(group => group.models.length)
      .map(group => ({ ...group, visibleModels: group.models }))
  }
  let remaining = visibleModelLimit.value
  return filteredGroups.value.flatMap(group => {
    const visibleModels = group.models.slice(0, remaining)
    remaining -= visibleModels.length
    return visibleModels.length ? [{ ...group, visibleModels }] : []
  })
})
const activeGroup = computed(() => visibleGroups.value.find(group => String(group.id) === activeGroupId.value) ?? visibleGroups.value[0] ?? null)
const hasTimeline = computed(() => visibleGroups.value.some(group => group.visibleModels.some(model => model.buckets?.length)))
const renderedModelCount = computed(() => visibleGroups.value.reduce((count, group) => count + group.visibleModels.length, 0))
const hasMoreModels = computed(() => renderedModelCount.value < filteredModelCount.value)
type ModelStatusBucketOutcome = ModelStatusOutcome | 'degraded' | 'no-data'

function formatCount(value: number): string {
  return countFormatter.value.format(value)
}

function formatRate(metrics: ModelStatusMetrics): string {
  const value = metrics.success_rate
  return metrics.total === 0 || value == null ? '-' : `${rateFormatter.value.format(value)}%`
}

// The API metrics are the rolling 24-hour aggregate. Buckets are only the
// visual timeline and must not replace the card's overall success rate with
// the most recent (potentially very small) 30-minute sample.
function modelMetricsForDisplay(model: ModelStatusModel): ModelStatusMetrics {
  return model.metrics
}

function modelHealthForDisplay(model: ModelStatusModel): ModelStatusHealth {
  const metrics = modelMetricsForDisplay(model)
  if (metrics.total === 0) return 'no_data'
  if (!model.buckets?.length) return model.status
  const knownTotal = observedOutcomeTotal(metrics)
  if (knownTotal === 0) return 'unknown'
  // Match the backend health thresholds using the same bucket as the card metrics.
  if (knownTotal < 5 || metrics.success_rate === null) return 'insufficient_data'
  if (metrics.success_rate >= 99) return 'healthy'
  if (metrics.success_rate >= 80) return 'degraded'
  return 'unavailable'
}

function observedOutcomeTotal(metrics: Pick<ModelStatusMetrics, 'success' | 'failure'>): number {
  return metrics.success + metrics.failure
}

function hasObservedOutcomes(metrics: ModelStatusModel['metrics']): boolean {
  return observedOutcomeTotal(metrics) > 0
}

function healthLightStyle(metrics: ModelStatusModel['metrics']): Record<string, string> | undefined {
  const total = observedOutcomeTotal(metrics)
  if (total <= 0) return undefined
  const successRatio = Math.max(0, Math.min(1, metrics.success / total))
  return { '--health-hue': `${Math.round(successRatio * 120)}deg` }
}

function resultLabel(at: string, outcome: ModelStatusOutcome, statusCode?: number): string {
  const label = requestOutcomeLabel(outcome, statusCode)
  return `${label} · ${new Date(at).toLocaleString(locale.value, { hour12: false })}`
}

function modelBuckets(model: ModelStatusModel): ModelStatusBucket[] {
  return model.buckets ?? []
}

function bucketOutcome(bucket: ModelStatusBucket): ModelStatusBucketOutcome {
  if (bucket.total <= 0) return 'no-data'
  const knownTotal = observedOutcomeTotal(bucket)
  if (knownTotal === 0) return bucket.empty > 0 ? 'empty' : 'unknown'
  const successRate = bucket.success / knownTotal
  if (successRate > 0.8) return 'success'
  if (successRate >= 0.5) return 'degraded'
  return 'failure'
}

function bucketStatusLabel(bucket: ModelStatusBucket): string {
  const outcome = bucketOutcome(bucket)
  return outcome === 'no-data'
    ? t('modelStatus.noRequestsInBucket')
    : outcome === 'unknown'
      ? t('modelStatus.noRatedRequests')
      : outcome === 'degraded'
        ? t('modelStatus.bucketStatus.degraded')
        : t(`modelStatus.outcome.${outcome}`)
}

function bucketSuccessRate(bucket: ModelStatusBucket): string {
  const knownTotal = observedOutcomeTotal(bucket)
  if (knownTotal === 0) return '-'
  return `${rateFormatter.value.format((bucket.success / knownTotal) * 100)}%`
}

function bucketLabel(bucket: ModelStatusBucket): string {
  return `${formatRange(bucket.start_at, bucket.end_at)} · ${bucketStatusLabel(bucket)}`
}

function bucketKey(modelName: string, bucket: ModelStatusBucket): string {
  return `${modelName}:${bucket.start_at}`
}

function formatRange(start: string, end: string): string {
  return `${bucketStartFormatter.value.format(new Date(start))} - ${bucketEndFormatter.value.format(new Date(end))}`
}

// Keep one Tab stop per timeline, even when a catalog contains hundreds of models.
function navigateBuckets(event: KeyboardEvent) {
  const current = event.target
  if (!(current instanceof HTMLButtonElement)) return
  const target = {
    ArrowLeft: current.previousElementSibling,
    ArrowRight: current.nextElementSibling,
    Home: current.parentElement?.firstElementChild,
    End: current.parentElement?.lastElementChild,
  }[event.key]
  if (!(target instanceof HTMLButtonElement)) return
  event.preventDefault()
  current.tabIndex = -1
  target.tabIndex = 0
  target.focus({ preventScroll: true })
}

function focusBucket(event: FocusEvent, bucket: ModelStatusBucket, modelIdentity: string) {
  if ((event.currentTarget as HTMLElement).matches(':focus-visible')) void showBucket(event, bucket, modelIdentity)
}

function toggleBucket(event: MouseEvent, bucket: ModelStatusBucket, modelIdentity: string) {
  if (event.currentTarget === bucketAnchor) closeBucket()
  else void showBucket(event, bucket, modelIdentity)
}

async function showBucket(event: MouseEvent | FocusEvent, bucket: ModelStatusBucket, modelIdentity: string) {
  const anchor = event.currentTarget as HTMLElement
  bucketAnchor = anchor
  bucketAnchorKey.value = bucketKey(modelIdentity, bucket)
  selectedBucket.value = bucket
  bucketPosition.value = { top: '0px', left: '0px', visibility: 'hidden' }
  await nextTick()
  if (anchor !== bucketAnchor || !bucketPopover.value) return

  const rect = anchor.getBoundingClientRect()
  const { width, height } = bucketPopover.value.getBoundingClientRect()
  const margin = 8
  const left = Math.max(margin, Math.min(rect.left + (rect.width - width) / 2, window.innerWidth - width - margin))
  const top = rect.bottom + height + margin <= window.innerHeight - margin
    ? rect.bottom + margin
    : Math.max(margin, rect.top - height - margin)
  bucketPosition.value = { top: `${top}px`, left: `${left}px`, visibility: 'visible' }
}

function closeBucket() {
  selectedBucket.value = null
  bucketAnchorKey.value = ''
  bucketAnchor = null
}

function handleBucketOutsideClick(event: PointerEvent) {
  if (bucketAnchor && event.target instanceof Node && !bucketAnchor.contains(event.target) && !bucketPopover.value?.contains(event.target)) {
    closeBucket()
  }
}

function handleBucketEscape(event: KeyboardEvent) {
  if (event.key === 'Escape') closeBucket()
}

function requestOutcomeLabel(outcome: ModelStatusOutcome, statusCode?: number): string {
  if (outcome === 'unknown' && statusCode !== undefined && statusCode >= 400 && statusCode < 500) {
    return t('modelStatus.clientErrorExcluded')
  }
  return outcome === 'unknown' ? t('modelStatus.incompleteResult') : t(`modelStatus.outcome.${outcome}`)
}

function loadMoreModels() {
  if (loadingMoreModels.value || !hasMoreModels.value) return
  loadingMoreModels.value = true
  loadMoreTimer = setTimeout(() => {
    loadMoreTimer = undefined
    visibleModelLimit.value += 40
    loadingMoreModels.value = false
  }, 160)
}

function clearGroupFilter() {
  groupFilter.value = ''
}

async function loadReport() {
  if (request || disposed) return
  const controller = new AbortController()
  request = controller
  loading.value = true
  try {
    const data = await getModelStatus({ signal: controller.signal })
    if (disposed) return
    report.value = data
    loadFailed.value = false
    validateGroupFilter(data.groups)
  } catch {
    if (!controller.signal.aborted) loadFailed.value = true
  } finally {
    if (request === controller) request = null
    loading.value = false
    refreshCountdown.value = refreshIntervalSeconds
    now.value = Date.now()
  }
}

function refreshAll() {
  void loadReport()
  void loadCustomGroups()
}

function handleVisibilityChange() {
  if (document.visibilityState === 'visible') refreshAll()
}

function updateMobileStatusChrome() {
  const scrollY = Math.max(0, window.scrollY || 0)
  showBackToTop.value = window.innerWidth <= mobileBreakpoint && scrollY > backToTopThreshold
}

function handleWindowResize() {
  mobile.value = window.innerWidth <= mobileBreakpoint
  updateMobileStatusChrome()
  void nextTick().then(observeStatusGroups)
}

function scrollToTop() {
  const behavior = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
  window.scrollTo({ top: 0, behavior })
}

function observeStatusGroups() {
  groupContextObserver?.disconnect()
  groupContextObserver = null
  const headings = statusGroups.value?.querySelectorAll<HTMLElement>('[data-group-id]')
  if (!headings?.length) {
    activeGroupId.value = ''
    showGroupContext.value = false
    return
  }
  activeGroupId.value = headings[0].dataset.groupId ?? ''
  showGroupContext.value = false
  if (window.innerWidth > mobileBreakpoint || typeof IntersectionObserver === 'undefined') return
  const mobileStatusToolbarHeight = (toolbar.value?.offsetHeight ?? 0) + (Number.parseFloat(toolbar.value ? getComputedStyle(toolbar.value).top : '') || 0)
  groupContextObserver = new IntersectionObserver(entries => {
    if (!entries.length) return
    const passedHeadings = Array.from(headings)
      .filter(heading => heading.getBoundingClientRect().top <= mobileStatusToolbarHeight)
      .sort((left, right) => left.getBoundingClientRect().top - right.getBoundingClientRect().top)
    const current = passedHeadings[passedHeadings.length - 1] ?? headings[0]
    activeGroupId.value = current.dataset.groupId ?? activeGroupId.value
    showGroupContext.value = passedHeadings.length > 0
  }, { rootMargin: `-${mobileStatusToolbarHeight}px 0px -70% 0px`, threshold: [0, 1] })
  headings.forEach(heading => groupContextObserver?.observe(heading))
}

watch(groupFilter, value => {
  persistGroupFilter(value)
  visibleModelLimit.value = 40
})

watch(() => `${authStore.isAuthenticated}:${authStore.user?.id ?? ''}`, () => {
  void loadCustomGroups()
}, { flush: 'post' })

watch(visibleGroups, () => {
  closeBucket()
  void nextTick().then(observeStatusGroups)
}, { flush: 'post' })

watch(loadMoreSentinel, element => {
  loadMoreObserver?.disconnect()
  loadMoreObserver = null
  if (!element || typeof IntersectionObserver === 'undefined') return
  loadMoreObserver = new IntersectionObserver(entries => {
    if (entries.some(entry => entry.isIntersecting)) loadMoreModels()
  }, { rootMargin: '240px 0px' })
  loadMoreObserver.observe(element)
}, { flush: 'post' })

watch(modelSearch, value => {
  if (typeof window === 'undefined') return
  const url = new URL(window.location.href)
  const normalized = normalizeModelStatusSearch(value)
  if (normalized) url.searchParams.set('search', value.trim())
  else url.searchParams.delete('search')
  window.history.replaceState(window.history.state, '', `${url.pathname}${url.search}${url.hash}`)
})

onMounted(() => {
  void appStore.fetchPublicSettings().catch(() => {})
  refreshAll()
  refreshCountdownTimer = setInterval(() => {
    refreshCountdown.value = Math.max(0, refreshCountdown.value - 1)
  }, 1000)
  timer = setInterval(() => {
    now.value = Date.now()
    void loadReport()
  }, refreshIntervalSeconds * 1000)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  updateMobileStatusChrome()
  window.addEventListener('scroll', updateMobileStatusChrome, { passive: true })
  window.addEventListener('resize', handleWindowResize)
  window.addEventListener('resize', closeBucket)
  window.addEventListener('scroll', closeBucket, true)
  document.addEventListener('pointerdown', handleBucketOutsideClick)
  document.addEventListener('keydown', handleBucketEscape)
})

onBeforeUnmount(() => {
  disposed = true
  request?.abort()
  customGroupsRequest?.abort()
  loadMoreObserver?.disconnect()
  if (loadMoreTimer) clearTimeout(loadMoreTimer)
  clearInterval(timer)
  clearInterval(refreshCountdownTimer)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  groupContextObserver?.disconnect()
  window.removeEventListener('scroll', updateMobileStatusChrome)
  window.removeEventListener('resize', handleWindowResize)
  window.removeEventListener('resize', closeBucket)
  window.removeEventListener('scroll', closeBucket, true)
  document.removeEventListener('pointerdown', handleBucketOutsideClick)
  document.removeEventListener('keydown', handleBucketEscape)
})
</script>

<style scoped>
.model-status-page { min-width: 0; min-height: 100vh; }
.status-content {
  container: model-status / inline-size;
  max-width: var(--p-layout-content-max);
  min-width: 0;
  margin: 0 auto;
  padding: var(--p-space-40) var(--p-gutter) var(--p-space-64);
  background: transparent;
}
.status-content[data-theme='light'], .bucket-popover[data-theme='light'] {
  --status-color-success: var(--p-color-status-success-signal);
  --status-color-warning: var(--p-color-status-warning-signal);
  --status-color-danger: var(--p-color-status-danger-signal);
}
.status-content-embedded { max-width: none; margin: 0; padding: 0; }
.status-heading:not(.sr-only), .group-context, .recent-heading, .recent-heading-axis, .model-identity, .bucket-popover-rate {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--p-space-8);
}
.status-heading:not(.sr-only) { justify-content: flex-start; gap: var(--p-space-16); margin-bottom: 0; }
.status-heading h1 { font: var(--p-type-metric); }
.status-heading .model-count { border-inline-start: 1px solid var(--public-rule); padding-inline-start: var(--p-space-16); font: var(--p-type-body); }
.status-home-link { display: inline-flex; margin-left: auto; flex: none; align-items: center; gap: var(--p-space-6); min-height: var(--p-target); color: var(--p-color-primary); font: var(--p-type-label); }
.status-home-link:hover { text-decoration: underline; }
.status-filters { display: flex; align-items: center; gap: var(--p-space-12); }
.status-filters :deep(.p-query) { flex: 1 1 320px; max-width: var(--p-layout-detail-panel-max); }
.status-filters :deep(.p-input:focus-within) { box-shadow: none; }
.status-filters :deep(:is(.p-select-trigger, .select-trigger)) { --p-control-focus-shadow: none; }
.status-filters :deep(.p-select) { flex: 0 1 240px; min-width: 0; }
.status-filters :deep(.p-select-trigger) { --p-height: var(--p-size-control-comfortable); }
.status-filters :deep(.p-select-trigger > span), .group-context-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.status-filters :deep(.p-options [role=option]) { overflow-wrap: anywhere; }
.model-count, .refresh-countdown, .group-context, .recent-heading, .recent-heading-axis, .group-size, .bucket-popover-time, .bucket-popover-rate span {
  color: var(--p-color-text-secondary);
  font: var(--p-type-caption);
  font-variant-numeric: tabular-nums;
}
.model-count, .refresh-countdown { flex: none; white-space: nowrap; }
.status-filters .model-count { margin-left: auto; }
.refresh-countdown { min-width: 7rem; text-align: right; }
.status-filters:not(:has(.model-count)) .refresh-countdown { margin-left: auto; }
.group-context { margin-top: var(--p-space-8); }
.group-context span:last-child { flex: none; }
.status-notice { margin-top: var(--p-space-12); }
.status-empty { min-height: 200px; display: flex; align-items: center; justify-content: center; gap: var(--p-space-12); color: var(--p-color-text-secondary); }
.recent-heading { flex-wrap: wrap; margin-top: var(--p-space-16); }
.interval-legend, .interval-legend li, .group-heading { display: flex; align-items: center; }
.interval-legend { flex-wrap: wrap; gap: var(--p-space-4) var(--p-space-16); padding: 0; margin: 0; list-style: none; }
.interval-legend li { gap: var(--p-space-6); white-space: nowrap; }
.interval-legend i { width: var(--p-space-8); height: var(--p-space-8); border-radius: var(--p-space-2); background: currentColor; }
.status-group { margin-block: var(--p-space-32); }
.group-heading { gap: var(--p-space-8); margin-bottom: var(--p-space-12); }
.group-provider-icons { display: inline-flex; flex: none; align-items: center; gap: var(--p-space-4); }
.group-provider-icon { display: inline-flex; width: var(--p-space-24); height: var(--p-space-24); align-items: center; justify-content: center; border-radius: var(--p-radius-control); }
.group-provider-icon-fallback { background: var(--p-color-hover); color: var(--p-color-text-secondary); }
.group-heading::after { content: ''; height: 1px; flex: 1; background: var(--public-rule, var(--p-color-border-subtle)); margin-left: var(--p-space-4); }
.group-size { border-radius: var(--p-radius-round); background: var(--p-color-hover); min-width: 24px; padding: 1px var(--p-space-6); text-align: center; }
.group-heading h2, .model-title h3 { overflow-wrap: anywhere; }
.model-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-12); }
.model-row {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: var(--p-space-12);
  padding: var(--p-space-16) var(--p-space-16) var(--p-space-12);
  border: 1px solid var(--public-rule, var(--p-color-border-subtle));
  border-radius: var(--p-radius-surface);
  background: var(--public-control, var(--p-color-surface));
}
@media (hover: hover) {
  .model-row:hover { border-color: var(--p-color-border-control); }
}
@media (prefers-reduced-motion: no-preference) {
  .model-row { transition: border-color var(--p-motion-control); }
}
.model-identity { align-items: baseline; }
.model-title { min-width: 0; }
.model-title h3 { font: var(--p-type-body); font-weight: 550; margin: 0; }
.recent-results { margin-top: auto; }
.model-status-rate { flex: none; font: var(--p-type-body); font-variant-numeric: tabular-nums; }
.model-status-rate strong { font-weight: 600; }
.recent-heading-axis { margin-top: var(--p-space-6); }
.recent-bars { display: grid; grid-template-columns: repeat(30, minmax(0, 1fr)); gap: var(--p-space-2); }
.status-bucket-grid { grid-template-columns: repeat(48, minmax(0, 1fr)); }
.recent-bar, .recent-placeholder, .bucket-popover-dot {
  display: block;
  min-width: 0;
  height: var(--p-space-24);
  border-radius: var(--p-space-2);
  background: currentColor;
}
.bucket-light { padding: 0; border: 0; touch-action: manipulation; position: relative; scroll-margin-top: 160px; }
.bucket-light::before { content: ''; position: absolute; inset: -4px -1px; }
.bucket-light:focus-visible { outline-offset: 0; }
.unrated-swatch, .bucket-no-data, .bucket-unknown, .bucket-empty, .recent-placeholder, .outcome-empty {
  color: color-mix(in srgb, var(--p-color-text) 14%, var(--public-control, var(--p-color-surface)));
}
.bucket-success, .outcome-success { color: var(--status-color-success, var(--p-color-success)); }
.bucket-failure, .outcome-failure { color: var(--status-color-danger, var(--p-color-danger)); }
.bucket-degraded { color: var(--status-color-warning, var(--p-color-warning)); }
.recent-incomplete { background: transparent; border: 1px solid var(--status-color-warning, var(--p-color-warning)); }
.bucket-light[aria-expanded="true"] { background: color-mix(in srgb, currentColor 62%, var(--p-color-surface)); }
.bucket-light:is(.bucket-unknown,.bucket-empty,.bucket-no-data)[aria-expanded="true"] { background: var(--p-color-text-secondary); }
.bucket-popover {
  position: fixed;
  z-index: var(--p-layer-popover);
  pointer-events: none;
  width: min(216px, calc(100vw - 16px));
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  padding: var(--p-space-12);
  background: var(--p-color-surface-raised);
  box-shadow: var(--p-color-shadow-popover);
  font: var(--p-type-label);
}
.bucket-popover.public-data { background: var(--public-control); border-color: var(--public-rule); }
.bucket-popover-status { display: flex; align-items: center; gap: var(--p-space-6); font-weight: 600; margin-top: var(--p-space-4); }
.bucket-popover-dot { width: 7px; height: 7px; border-radius: 50%; flex: none; }
.bucket-popover-rate { border-top: 1px solid var(--p-color-border-subtle); margin-top: var(--p-space-8); padding-top: var(--p-space-8); }
.bucket-popover-rate strong { font-variant-numeric: tabular-nums; }
.load-more-wrap { position: relative; display: flex; justify-content: center; padding-bottom: var(--p-space-24); }
.load-more-sentinel { position: absolute; inset: auto 0 0; height: 1px; pointer-events: none; }
.back-to-top { position: fixed; right: max(16px, env(safe-area-inset-right)); bottom: max(16px, env(safe-area-inset-bottom)); z-index: var(--p-layer-floating-assistant); }
@container model-status (max-width: 899px) {
  .model-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .refresh-countdown { display: none; }
  .refresh-button { margin-inline-start: auto; }
}
@container model-status (max-width: 600px) {
  .model-grid { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
  .model-row { gap: var(--p-space-8); padding: var(--p-space-12); }
  .status-filters .model-count { display: none; }
  .interval-legend { gap: var(--p-space-4) var(--p-space-12); }
  .recent-heading { margin-top: var(--p-space-8); }
  .status-filters { gap: var(--p-space-8); }
}
@media (max-width: 767px) {
  .status-guest .status-content { padding-block: var(--p-space-20) var(--p-space-40); }
  .status-heading:not(.sr-only) { margin-bottom: var(--p-space-8); }
  .status-heading h1 { font: var(--p-type-page); }
  .status-toolbar-shell {
    position: sticky;
    top: 0;
    z-index: var(--p-layer-sticky);
    background: var(--p-color-canvas);
    padding: var(--p-space-8) 0;
  }
  .status-content-embedded .status-toolbar-shell { top: var(--p-size-header); }
  .status-group { margin-block: var(--p-space-24); }
  .status-filters :deep(.p-query) { max-width: none; }
  .status-filters .model-count { display: none; }
  .group-filter { flex: 0 0 var(--p-size-touch-target); }
  .group-filter :deep(.select-trigger) {
    width: var(--p-size-touch-target);
    height: var(--p-size-touch-target);
    justify-content: center;
    padding: 0;
    border: 1px solid var(--p-color-border-control);
    border-radius: var(--p-radius-control);
    background: var(--public-control, var(--p-color-surface));
    color: inherit;
    box-shadow: none;
  }
  .group-filter :deep(.select-trigger:is(:focus, :focus-visible)) {
    border-color: var(--p-color-input-focus);
    outline: none;
    box-shadow: none;
  }
  .group-filter.selected :deep(.select-trigger) { color: var(--p-color-text); background: var(--p-color-active); border-color: var(--p-color-border-control); }
  .group-filter :deep(.select-value) { flex: none; }
  .group-filter :deep(.select-icon) { display: none; }
}
</style>
