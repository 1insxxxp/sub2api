<template>
  <AppLayout>
    <div class="user-workspace usage-workspace">
      <UsageStatsCards v-if="usageStats" data-testid="usage-stats-grid" class="workspace-stats" :stats="usageStats" :show-account-cost="false" :strike-standard-cost="true" />

      <p v-else class="card p-4 text-sm text-gray-500" role="status">
        {{ endpointStatsLoading ? t('common.loading') : t('usage.statsUnavailable') }}
      </p>

      <div class="usage-analytics-layout">
        <div class="workspace-toolbar">
          <div class="usage-filter-bar flex flex-wrap items-center gap-4">
            <div class="usage-filter-item flex items-center gap-2">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.dashboard.timeRange') }}:</span>
              <DateRangePicker
                v-model:start-date="startDate"
                v-model:end-date="endDate"
                @change="onDateRangeChange"
              />
            </div>
            <div class="usage-filter-item usage-filter-item-granularity ml-auto flex items-center gap-2">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.dashboard.granularity') }}:</span>
              <div class="w-28">
                <Select v-model="granularity" :options="granularityOptions" @change="loadChartData" />
              </div>
            </div>
          </div>
        </div>

        <section
          class="usage-analytics"
          :class="{ 'usage-analytics-expanded': usageAnalyticsExpanded }"
          data-testid="usage-analytics-panel"
        >
          <button
            type="button"
            class="usage-analytics-toggle"
            :aria-expanded="usageAnalyticsExpanded"
            aria-controls="usage-analytics-content"
            @click="toggleUsageAnalytics"
          >
            <span class="usage-analytics-toggle-label">{{ t('usage.analytics.title') }}</span>
            <span class="usage-analytics-toggle-action">
              {{ usageAnalyticsExpanded ? t('usage.analytics.collapse') : t('usage.analytics.expand') }}
              <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': usageAnalyticsExpanded }" />
            </span>
          </button>

          <div id="usage-analytics-content" class="usage-analytics-content">
            <div class="grid min-w-0 grid-cols-1 gap-4 xl:grid-cols-2">
              <ModelDistributionChart
                class="workspace-chart"
                v-model:metric="modelDistributionMetric"
                :model-stats="requestedModelStats"
                :loading="modelStatsLoading"
                :show-source-toggle="false"
                :show-metric-toggle="true"
                :enable-breakdown="false"
                :show-account-cost="false"
                :start-date="startDate"
                :end-date="endDate"
              />
              <GroupDistributionChart
                class="workspace-chart"
                v-model:metric="groupDistributionMetric"
                :group-stats="groupStats"
                :loading="chartsLoading"
                :show-metric-toggle="true"
                :enable-breakdown="false"
                :show-account-cost="false"
                :start-date="startDate"
                :end-date="endDate"
              />
            </div>

            <div class="grid min-w-0 grid-cols-1 gap-4 xl:grid-cols-2">
              <EndpointDistributionChart
                class="workspace-chart"
                v-model:source="endpointDistributionSource"
                v-model:metric="endpointDistributionMetric"
                :endpoint-stats="inboundEndpointStats"
                :upstream-endpoint-stats="upstreamEndpointStats"
                :endpoint-path-stats="endpointPathStats"
                :loading="endpointStatsLoading"
                :show-source-toggle="false"
                :show-metric-toggle="true"
                :enable-breakdown="false"
                :show-account-cost="false"
                :title="t('usage.endpointDistribution')"
                :start-date="startDate"
                :end-date="endDate"
              />
              <TokenUsageTrend class="workspace-chart" :trend-data="trendData" :loading="chartsLoading" />
            </div>
          </div>
        </section>
      </div>

      <section class="usage-records-section">
        <div data-testid="usage-record-tabs" class="usage-record-tabs usage-record-tabs-segmented" role="group" :aria-label="t('nav.usage')">
        <button type="button" class="tab" :aria-pressed="activeTab === 'usage'" :class="{ 'tab-active': activeTab === 'usage' }" @click="activeTab = 'usage'">
          {{ t('usage.tabs.usage') }}
        </button>
        <button v-if="errorViewEnabled" type="button" class="tab" :aria-pressed="activeTab === 'errors'" :class="{ 'tab-active': activeTab === 'errors' }" @click="switchToErrors">
          {{ t('usage.tabs.errors') }}
        </button>
        <button data-testid="empty-response-tab" type="button" class="tab" :aria-pressed="activeTab === 'emptyResponses'" :class="{ 'tab-active': activeTab === 'emptyResponses' }" @click="switchToEmptyResponses">
          {{ t('usage.tabs.emptyResponses') }}
        </button>
        </div>

      <div class="usage-records-toolbar">
        <div class="flex min-w-0 flex-col gap-3">
          <div v-if="activeTab === 'errors'" class="usage-filter-grid">
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.errors.keyName') }}</label>
              <Select v-model="errorFilter.api_key_id" :options="errorKeyOptions" @change="applyErrorFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.errors.model') }}</label>
              <Select
                v-model="errorFilter.model"
                :options="errorModelOptions"
                searchable
                creatable
                clearable
                :placeholder="t('usage.errors.modelPlaceholder')"
                @change="applyErrorFilters"
              />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('usage.errors.category') }}</label>
              <Select v-model="errorFilter.category" :options="errorCategoryOptions" @change="applyErrorFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.errors.status') }}</label>
              <Select v-model="errorFilter.status_code" :options="errorStatusOptions" @change="applyErrorFilters" />
            </div>
          </div>
          <div v-else-if="activeTab === 'usage'" class="usage-filter-grid">
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.apiKeyFilter') }}</label>
              <Select v-model="filters.api_key_id" :options="apiKeyOptions" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.model') }}</label>
              <Select v-model="filters.model" :options="modelOptions" searchable @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.group') }}</label>
              <Select v-model="filters.group_id" :options="groupOptions" searchable @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.type') }}</label>
              <Select v-model="filters.request_type" :options="requestTypeOptions" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.compactionFilter') }}</label>
              <Select v-model="filters.native_compaction_v2" :options="compactionOptions" @change="applyFilters" />
            </div>
            <div v-if="subscriptionFeatureEnabled" class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.billingType') }}</label>
              <Select v-model="filters.billing_type" :options="billingTypeOptions" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.billingMode') }}</label>
              <Select v-model="filters.billing_mode" :options="billingModeOptions" @change="applyFilters" />
            </div>
          </div>
          <div v-else class="flex flex-1 flex-col gap-1">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ t('usage.emptyResponse.bulk.title') }}</h3>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              {{ t('usage.emptyResponse.bulk.subtitle') }}
              <span v-if="emptyResponseDailyRemaining !== null" class="ml-2 font-medium text-primary-600 dark:text-primary-400">
                {{ t('usage.emptyResponse.bulk.dailyRemaining', { count: emptyResponseDailyRemaining }) }}
              </span>
            </p>
            <div class="mt-2 flex flex-wrap gap-2 text-[11px] font-medium">
              <span class="rounded border border-amber-100 bg-amber-50 px-2 py-1 text-amber-700 dark:border-amber-500/20 dark:bg-amber-500/10 dark:text-amber-300">
                {{ t('usage.emptyResponse.claimRules.tavernOnly') }}
              </span>
              <span class="rounded border border-primary-100 bg-primary-50 px-2 py-1 text-primary-700 dark:border-primary-500/20 dark:bg-primary-500/10 dark:text-primary-300">
                {{ t('usage.emptyResponse.claimRules.dailyLimit') }}
              </span>
              <span class="rounded border border-emerald-100 bg-emerald-50 px-2 py-1 text-emerald-700 dark:border-emerald-500/20 dark:bg-emerald-500/10 dark:text-emerald-300">
                {{ t('usage.emptyResponse.claimRules.tokenLimit') }}
              </span>
            </div>
            <EmptyResponseCompensationRules class="mt-3 max-w-2xl" />
          </div>

          <div class="usage-record-actions flex w-full flex-wrap items-center gap-2">
            <button type="button" @click="refreshData" :disabled="currentPrimaryLoading" class="btn btn-secondary workspace-icon-button" :title="t('common.refresh')" :aria-label="t('common.refresh')">
              <Icon name="refresh" size="sm" :class="{ 'animate-spin': currentPrimaryLoading }" />
            </button>
            <button v-if="activeTab !== 'emptyResponses'" type="button" @click="resetFilters" class="btn btn-secondary workspace-icon-button" :title="t('common.reset')" :aria-label="t('common.reset')">
              <Icon name="x" size="sm" />
            </button>
            <div v-if="activeTab !== 'emptyResponses'" class="relative" ref="columnDropdownRef" @keydown.esc.stop="closeColumnDropdown" @keydown.tab="showColumnDropdown = false">
              <button
                ref="columnTriggerRef"
                type="button"
                data-testid="usage-column-settings"
                @click="showColumnDropdown = !showColumnDropdown"
                class="btn btn-secondary px-2 md:px-3"
                :title="t('admin.users.columnSettings')"
                :aria-label="t('admin.users.columnSettings')"
                :aria-expanded="showColumnDropdown"
                aria-controls="usage-column-menu"
              >
                <Icon name="grid" size="sm" />
                <span class="hidden md:inline">{{ t('admin.users.columnSettings') }}</span>
              </button>
              <Transition name="workspace-menu">
                <div
                  v-if="showColumnDropdown"
                  id="usage-column-menu"
                  class="workspace-menu absolute left-0 top-full mt-2 max-h-80 overflow-y-auto"
                >
                  <button
                    v-for="col in currentToggleableColumns"
                    :key="col.key"
                    type="button"
                    :data-testid="`usage-column-toggle-${col.key}`"
                    :aria-pressed="isCurrentColumnVisible(col.key)"
                    @click="toggleCurrentColumn(col.key)"
                    class="flex w-full items-center justify-between px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700"
                  >
                    <span>{{ col.label }}</span>
                    <Icon v-if="isCurrentColumnVisible(col.key)" name="check" size="sm" class="text-primary-500" />
                  </button>
                </div>
              </Transition>
            </div>
            <button v-if="activeTab === 'usage'" type="button" @click="exportToCSV" :disabled="exporting" class="btn btn-primary ml-auto">
              <Icon name="download" size="sm" />
              {{ exporting ? t('usage.exporting') : t('usage.exportCsv') }}
            </button>
          </div>
        </div>
      </div>

      <template v-if="activeTab === 'usage'">
        <div class="workspace-records">
          <UsageTable
            flat
            :data="usageLogs"
            :loading="loading"
            :columns="visibleColumns"
            :server-side-sort="true"
            :show-account-billing="false"
            :show-usage-diagnostics="false"
            :show-billed-tokens="true"
            :show-upstream-endpoint="false"
            :show-compensation-action="false"
            default-sort-key="created_at"
            default-sort-order="desc"
            @sort="handleSort"
            @ipGeoBatchFailed="handleIpGeoBatchFailed"
            @compensationClaim="openEmptyResponseClaim"
          />
        </div>

        <Pagination
          v-if="pagination.total > 0"
          variant="compact"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>

      <div v-else-if="activeTab === 'emptyResponses'" class="workspace-surface overflow-hidden">
        <div v-if="emptyResponseLoading" class="empty-state py-12 text-sm text-gray-400">
          {{ t('common.loading') }}
        </div>
        <div v-else-if="emptyResponseRows.length === 0" class="empty-state py-12 text-sm text-gray-400">
          {{ t('usage.emptyResponse.bulk.empty') }}
        </div>
        <div v-else>
          <div data-testid="empty-response-mobile-list" class="space-y-3 p-3 md:hidden">
            <article
              v-for="row in emptyResponseRows"
              :key="`mobile-${row.usage_log_id}`"
              :data-testid="`empty-response-mobile-card-${row.usage_log_id}`"
              class="rounded-lg border border-gray-200 bg-white p-3 shadow-sm dark:border-dark-700 dark:bg-dark-800"
            >
              <div class="flex items-start gap-3">
                <div class="min-w-0 flex-1">
                  <div class="flex min-w-0 items-center gap-2">
                    <span class="inline-flex shrink-0 whitespace-nowrap rounded-full bg-primary-50 px-2 py-1 text-[11px] font-semibold text-primary-700 dark:bg-primary-500/10 dark:text-primary-300">
                      {{ t(`usage.emptyResponse.status.${row.status}`) }}
                    </span>
                    <span
                      :data-testid="`empty-response-mobile-model-${row.usage_log_id}`"
                      class="min-w-0 truncate font-mono text-sm font-semibold text-gray-900 dark:text-white"
                      :title="row.model"
                    >
                      {{ row.model }}
                    </span>
                  </div>
                  <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-gray-500 dark:text-gray-400">
                    <span>{{ formatDateTime(row.created_at) }}</span>
                    <span class="text-gray-300 dark:text-dark-500">/</span>
                    <span class="truncate" :title="row.api_key_name || '-'">{{ row.api_key_name || '-' }}</span>
                  </div>
                </div>
                <button
                  v-if="canClaimEmptyResponseRow(row)"
                  type="button"
                  :data-testid="`claim-empty-response-mobile-${row.usage_log_id}`"
                  class="btn btn-primary btn-sm min-w-[72px] shrink-0 justify-center whitespace-nowrap"
                  :disabled="emptyResponseClaimingRowId === row.usage_log_id"
                  @click="claimEmptyResponseRow(row)"
                >
                  {{ emptyResponseClaimingRowId === row.usage_log_id ? t('usage.emptyResponse.claimingOne') : t('usage.emptyResponse.claimOne') }}
                </button>
              </div>

              <div class="mt-3 grid grid-cols-2 gap-2 text-xs">
                <div class="rounded-md bg-gray-50 px-2.5 py-2 dark:bg-dark-900/60">
                  <p class="text-gray-500 dark:text-gray-400">{{ t('usage.emptyResponse.originalCharge') }}</p>
                  <p class="mt-1 font-mono font-semibold text-gray-900 dark:text-white">{{ formatMoney(row.actual_cost) }}</p>
                </div>
                <div class="rounded-md bg-emerald-50 px-2.5 py-2 dark:bg-emerald-500/10">
                  <p class="text-emerald-700 dark:text-emerald-300">{{ t('usage.emptyResponse.refunded') }}</p>
                  <p class="mt-1 font-mono font-semibold text-emerald-700 dark:text-emerald-300">{{ formatMoney(row.refunded_amount) }}</p>
                </div>
                <div class="col-span-2 rounded-md bg-gray-50 px-2.5 py-2 dark:bg-dark-900/60">
                  <p class="text-gray-500 dark:text-gray-400">{{ t('usage.emptyResponse.expectedRefund') }}</p>
                  <p class="mt-1 font-mono font-semibold text-gray-900 dark:text-white">{{ Number.isFinite(row.estimated_refund) ? formatMoney(row.estimated_refund!) : '—' }}</p>
                </div>
              </div>

              <div
                :data-testid="`empty-response-mobile-token-${row.usage_log_id}`"
                class="mt-3 grid grid-cols-2 gap-2 text-xs"
                :title="t('usage.emptyResponse.tokenDetail', {
                  input: formatTokenCount(row.input_tokens),
                  output: formatTokenCount(row.output_tokens),
                  cache: formatTokenCount(row.cache_tokens),
                  total: formatTokenCount(row.total_tokens),
                })"
              >
                <span class="inline-flex items-center gap-1 rounded-md bg-gray-50 px-2.5 py-2 dark:bg-dark-900/60">
                  <Icon name="arrowDown" size="sm" class="h-3.5 w-3.5 text-emerald-500" />
                  <span class="text-gray-500 dark:text-gray-400">In</span>
                  <span class="ml-auto font-mono font-semibold text-gray-900 dark:text-white">{{ formatTokenCount(row.input_tokens) }}</span>
                </span>
                <span class="inline-flex items-center gap-1 rounded-md bg-gray-50 px-2.5 py-2 dark:bg-dark-900/60">
                  <Icon name="arrowUp" size="sm" class="h-3.5 w-3.5 text-violet-500" />
                  <span class="text-gray-500 dark:text-gray-400">Out</span>
                  <span class="ml-auto font-mono font-semibold text-gray-900 dark:text-white">{{ formatTokenCount(row.output_tokens) }}</span>
                </span>
                <span class="inline-flex items-center gap-1 rounded-md bg-gray-50 px-2.5 py-2 dark:bg-dark-900/60">
                  <Icon name="database" size="sm" class="h-3.5 w-3.5 text-sky-500" />
                  <span class="text-gray-500 dark:text-gray-400">Cache</span>
                  <span class="ml-auto font-mono font-semibold text-gray-900 dark:text-white">{{ formatTokenCount(row.cache_tokens) }}</span>
                </span>
                <span class="inline-flex items-center gap-1 rounded-md bg-primary-50 px-2.5 py-2 text-primary-700 dark:bg-primary-500/10 dark:text-primary-300">
                  <span>{{ t('usage.totalTokens') }}</span>
                  <span class="ml-auto font-mono font-semibold">{{ formatTokenCount(row.total_tokens) }}</span>
                </span>
              </div>

              <div class="mt-3 space-y-1 text-xs text-gray-500 dark:text-gray-400">
                <div class="flex min-w-0 items-center gap-2">
                  <span class="shrink-0 text-gray-400">{{ t('admin.usage.group') }}</span>
                  <span class="min-w-0 truncate text-gray-700 dark:text-gray-200" :title="row.group_name || '-'">{{ row.group_name || '-' }}</span>
                </div>
                <div class="flex min-w-0 items-center gap-2">
                  <span class="shrink-0 text-gray-400">{{ t('usage.endpoint') }}</span>
                  <span class="min-w-0 truncate font-mono text-gray-700 dark:text-gray-200" :title="row.inbound_endpoint || '-'">{{ row.inbound_endpoint || '-' }}</span>
                </div>
                <div class="flex min-w-0 items-center gap-2">
                  <span class="shrink-0 text-gray-400">{{ t('usage.emptyResponse.reason') }}</span>
                  <span class="min-w-0 truncate text-gray-700 dark:text-gray-200" :title="t(`usage.emptyResponse.reasonCode.${row.reason_code}`)">{{ t(`usage.emptyResponse.reasonCode.${row.reason_code}`) }}</span>
                </div>
              </div>
            </article>
          </div>

          <div data-testid="empty-response-table-scroll" class="hidden overflow-x-auto overscroll-x-contain touch-pan-x md:block">
          <table data-testid="empty-response-table" class="w-full min-w-[1280px] table-fixed divide-y divide-gray-200 text-sm dark:divide-dark-700">
            <colgroup>
              <col class="w-[112px]" />
              <col class="w-[150px]" />
              <col class="w-[88px]" />
              <col class="w-[190px]" />
              <col class="w-[210px]" />
              <col class="w-[180px]" />
              <col class="w-[200px]" />
              <col class="w-[112px]" />
              <col class="w-[112px]" />
              <col class="w-[128px]" />
              <col class="w-[112px]" />
            </colgroup>
            <thead class="bg-gray-50 text-xs uppercase tracking-wider text-gray-500 dark:bg-dark-900/60 dark:text-gray-400">
              <tr>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('common.actions') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.time') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.apiKeyFilter') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.model') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('admin.usage.group') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.endpoint') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.emptyResponse.tokens') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.emptyResponse.originalCharge') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.emptyResponse.refunded') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.emptyResponse.expectedRefund') }}</th>
                <th class="whitespace-nowrap px-4 py-3 text-left font-medium">{{ t('usage.emptyResponse.statusLabel') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
              <tr v-for="row in emptyResponseRows" :key="row.usage_log_id" class="hover:bg-gray-50/80 dark:hover:bg-dark-700/40">
                <td class="px-4 py-3 text-left">
                  <button
                    v-if="canClaimEmptyResponseRow(row)"
                    type="button"
                    :data-testid="`claim-empty-response-desktop-${row.usage_log_id}`"
                    class="btn btn-primary btn-sm min-w-[72px] justify-center whitespace-nowrap"
                    :disabled="emptyResponseClaimingRowId === row.usage_log_id"
                    @click="claimEmptyResponseRow(row)"
                  >
                    {{ emptyResponseClaimingRowId === row.usage_log_id ? t('usage.emptyResponse.claimingOne') : t('usage.emptyResponse.claimOne') }}
                  </button>
                </td>
                <td class="whitespace-nowrap px-4 py-3 text-gray-600 dark:text-gray-300">{{ formatDateTime(row.created_at) }}</td>
                <td class="px-4 py-3 font-medium text-gray-800 dark:text-gray-100">
                  <span class="block truncate" :title="row.api_key_name || '-'">{{ row.api_key_name || '-' }}</span>
                </td>
                <td class="px-4 py-3 font-mono text-xs text-gray-800 dark:text-gray-100">
                  <span :data-testid="`empty-response-model-${row.usage_log_id}`" class="block truncate font-medium" :title="row.model">{{ row.model }}</span>
                  <span class="mt-1 block truncate text-[11px] text-gray-400" :title="t(`usage.emptyResponse.reasonCode.${row.reason_code}`)">{{ t(`usage.emptyResponse.reasonCode.${row.reason_code}`) }}</span>
                </td>
                <td class="px-4 py-3 text-gray-600 dark:text-gray-300">
                  <span
                    v-if="row.group_name"
                    class="inline-flex max-w-full items-center truncate rounded bg-indigo-100 px-2 py-0.5 text-xs font-medium text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200"
                    :title="row.group_name"
                  >
                    {{ row.group_name }}
                  </span>
                  <span v-else class="text-gray-400 dark:text-gray-500">-</span>
                </td>
                <td class="px-4 py-3 font-mono text-xs text-gray-500 dark:text-gray-400">
                  <span class="block truncate" :title="row.inbound_endpoint || '-'">{{ row.inbound_endpoint || '-' }}</span>
                </td>
                <td
                  :data-testid="`empty-response-token-${row.usage_log_id}`"
                  class="px-4 py-3 font-mono text-xs text-gray-600 dark:text-gray-300"
                  :title="t('usage.emptyResponse.tokenDetail', {
                    input: formatTokenCount(row.input_tokens),
                    output: formatTokenCount(row.output_tokens),
                    cache: formatTokenCount(row.cache_tokens),
                    total: formatTokenCount(row.total_tokens),
                  })"
                >
                  <div class="grid grid-cols-[max-content_max-content] items-center gap-x-3 gap-y-1 whitespace-nowrap">
                    <span class="inline-flex items-center gap-1">
                      <Icon name="arrowDown" size="sm" class="h-3.5 w-3.5 text-emerald-500" />
                      <span class="font-medium text-gray-900 dark:text-white">{{ formatTokenCount(row.input_tokens) }}</span>
                    </span>
                    <span class="inline-flex items-center gap-1">
                      <Icon name="arrowUp" size="sm" class="h-3.5 w-3.5 text-violet-500" />
                      <span class="font-medium text-gray-900 dark:text-white">{{ formatTokenCount(row.output_tokens) }}</span>
                    </span>
                    <span class="inline-flex items-center gap-1 text-sky-600 dark:text-sky-400">
                      <Icon name="database" size="sm" class="h-3.5 w-3.5" />
                      <span class="font-medium">{{ formatTokenCount(row.cache_tokens) }}</span>
                    </span>
                    <span class="font-semibold text-primary-600 dark:text-primary-300">
                      {{ formatTokenCount(row.total_tokens) }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-3 font-mono font-semibold text-gray-800 dark:text-gray-100">{{ formatMoney(row.actual_cost) }}</td>
                <td class="whitespace-nowrap px-4 py-3 font-mono font-semibold text-emerald-600 dark:text-emerald-300">{{ formatMoney(row.refunded_amount) }}</td>
                <td class="whitespace-nowrap px-4 py-3 font-mono font-semibold text-gray-800 dark:text-gray-100">{{ Number.isFinite(row.estimated_refund) ? formatMoney(row.estimated_refund!) : '—' }}</td>
                <td class="px-4 py-3">
                  <span class="inline-flex whitespace-nowrap rounded-full bg-primary-50 px-2.5 py-1 text-xs font-semibold text-primary-700 dark:bg-primary-500/10 dark:text-primary-300">
                    {{ t(`usage.emptyResponse.status.${row.status}`) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
          </div>

          <Pagination
            v-if="emptyResponsePagination.total > 0"
            variant="compact"
            class="p-3"
            :page="emptyResponsePagination.page"
            :total="emptyResponsePagination.total"
            :page-size="emptyResponsePagination.page_size"
            @update:page="handleEmptyResponsePageChange"
            @update:pageSize="handleEmptyResponsePageSizeChange"
          />
        </div>
      </div>

      <UserErrorRequestsTable
        class="workspace-records"
        v-else-if="activeTab === 'errors' && errorViewEnabled"
        :rows="errorRows"
        :total="errorTotal"
        :loading="errorLoading"
        :page="errorPage"
        :page-size="errorPageSize"
        :visible-column-keys="errVisibleColumnKeys"
        @sort="onErrorSort"
        @update:page="onErrorPage"
        @update:pageSize="onErrorPageSize"
        @ipGeoBatchFailed="handleIpGeoBatchFailed"
      />
      </section>
    </div>
  </AppLayout>

  <EmptyResponseClaimDialog
    :show="Boolean(selectedClaimLog)"
    :log="selectedClaimLog"
    :submitting="claimSubmitting"
    @close="selectedClaimLog = null"
    @submit="submitEmptyResponseClaim"
  />

</template>

<script setup lang="ts">
import { exportBilledUsageTokenCount } from '@/utils/usageTokenSource'
import { formatUsageBillingCost, usageBillingStatusLabel } from '@/utils/usageBillingState'
import '@/styles/user-workspace.css'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { keysAPI, usageAPI, userGroupsAPI } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import UsageStatsCards from '@/components/admin/usage/UsageStatsCards.vue'
import UsageTable from '@/components/admin/usage/UsageTable.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import GroupDistributionChart from '@/components/charts/GroupDistributionChart.vue'
import EndpointDistributionChart from '@/components/charts/EndpointDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import Icon from '@/components/icons/Icon.vue'
import UserErrorRequestsTable from '@/components/user/UserErrorRequestsTable.vue'
import EmptyResponseClaimDialog from '@/components/usage/EmptyResponseClaimDialog.vue'
import EmptyResponseCompensationRules from '@/components/usage/EmptyResponseCompensationRules.vue'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { formatReasoningEffort } from '@/utils/format'
import { getBillingModeLabel, getDisplayBillingMode as resolveDisplayBillingMode } from '@/utils/billingMode'
import { resolveUsageRequestType, requestTypeToLegacyStream } from '@/utils/usageRequestType'
import type {
  ApiKey,
  EndpointStat,
  Group,
  GroupStat,
  ModelStat,
  TrendDataPoint,
  UsageLog,
  UsageQueryParams,
  UsageStatsResponse,
  UserErrorRequest,
  EmptyResponseRecord,
} from '@/types'
import type { Column } from '@/components/common/types'
import { COMMON_ERROR_STATUS_CODES } from '@/utils/errorBadges'

const { t } = useI18n()
const appStore = useAppStore()
const route = useRoute()

type DistributionMetric = 'tokens' | 'actual_cost'
type EndpointSource = 'inbound' | 'upstream' | 'path'
type UsageTab = 'usage' | 'errors' | 'emptyResponses'

const usageStats = ref<UsageStatsResponse | null>(null)
const usageLogs = ref<UsageLog[]>([])
const selectedClaimLog = ref<UsageLog | null>(null)
const claimSubmitting = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const requestedModelStats = ref<ModelStat[]>([])
const groupStats = ref<GroupStat[]>([])
const inboundEndpointStats = ref<EndpointStat[]>([])
const upstreamEndpointStats = ref<EndpointStat[]>([])
const endpointPathStats = ref<EndpointStat[]>([])

const loading = ref(false)
const chartsLoading = ref(false)
const modelStatsLoading = ref(false)
const endpointStatsLoading = ref(false)
const exporting = ref(false)
const errorRows = ref<UserErrorRequest[]>([])
const errorLoading = ref(false)
const emptyResponseRows = ref<EmptyResponseRecord[]>([])
const emptyResponseLoading = ref(false)
const emptyResponseClaimingRowId = ref<number | null>(null)
const emptyResponseDailyRemaining = ref<number | null>(null)
const errorPage = ref(1)
const errorPageSize = ref(20)
const errorSortBy = ref('created_at')
const errorSortOrder = ref<'asc' | 'desc'>('desc')
const errorTotal = ref(0)
const usageAnalyticsExpanded = ref(false)
const usageAnalyticsStorageKey = 'user-usage-analytics-expanded'
const errorFilter = ref<{ model: string | null; category: string; api_key_id: number | null; status_code: number | null }>({
  model: '',
  category: '',
  api_key_id: null,
  status_code: null,
})

const errorKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allKeys') },
  ...apiKeys.value.map((k) => ({ value: k.id, label: k.name })),
])

// 模型候选取自当前已加载错误中出现过的模型；creatable 允许输入任意片段做后端模糊。
const errorModelOptions = computed<SelectOption[]>(() => {
  const seen = new Set<string>()
  const opts: SelectOption[] = []
  for (const r of errorRows.value) {
    if (r.model && !seen.has(r.model)) {
      seen.add(r.model)
      opts.push({ value: r.model, label: r.model })
    }
  }
  return opts
})

const errorCategoryCodes = ['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber']

const errorCategoryOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('usage.errors.allCategories') },
  ...errorCategoryCodes.map((c) => ({ value: c, label: t('usage.errors.categories.' + c) })),
])

// 状态码候选用固定常用列表(与管理端 UsageFilters 共用常量),不受当前页数据限制:
// 后端 status_code 过滤对全量生效,若只列当前页出现过的码,用户就选不到仅在后续页的码。
const errorStatusOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allStatuses') },
  ...COMMON_ERROR_STATUS_CODES.map((c) => ({ value: c, label: String(c) })),
])

const applyErrorFilters = () => {
  errorPage.value = 1
  void loadErrors()
}

let abortController: AbortController | null = null
let chartReqSeq = 0
let statsReqSeq = 0
let errorReqSeq = 0
let modelStatsReqSeq = 0

const formatLocalDate = (date: Date): string =>
  `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`

const getLast24HoursRangeDates = () => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return { start: formatLocalDate(start), end: formatLocalDate(end) }
}

const getGranularityForRange = (start: string, end: string): 'day' | 'hour' => {
  const startTime = new Date(`${start}T00:00:00`).getTime()
  const endTime = new Date(`${end}T00:00:00`).getTime()
  return Math.ceil((endTime - startTime) / (1000 * 60 * 60 * 24)) <= 1 ? 'hour' : 'day'
}

const getSingleQueryValue = (value: string | null | Array<string | null> | undefined): string | undefined => {
  if (Array.isArray(value)) return value.find((item): item is string => typeof item === 'string' && item.length > 0)
  return typeof value === 'string' && value.length > 0 ? value : undefined
}

const isValidDateInput = (value: string): boolean => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const date = new Date(`${value}T00:00:00Z`)
  return !Number.isNaN(date.getTime()) && date.toISOString().slice(0, 10) === value
}

const defaultRange = getLast24HoursRangeDates()
const routeStartDate = getSingleQueryValue(route.query.start_date)
const routeEndDate = getSingleQueryValue(route.query.end_date)
const initialRange = routeStartDate && routeEndDate
  && isValidDateInput(routeStartDate)
  && isValidDateInput(routeEndDate)
  && routeStartDate <= routeEndDate
  ? { start: routeStartDate, end: routeEndDate }
  : defaultRange
const startDate = ref(initialRange.start)
const endDate = ref(initialRange.end)
const granularity = ref<'day' | 'hour'>(getGranularityForRange(startDate.value, endDate.value))

const modelDistributionMetric = ref<DistributionMetric>('tokens')
const groupDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionSource = ref<EndpointSource>('inbound')
const activeTab = ref<UsageTab>('usage')
const errorViewEnabled = computed(() => appStore.cachedPublicSettings?.allow_user_view_error_requests ?? false)
const currentPrimaryLoading = computed(() => {
  if (activeTab.value === 'errors') return errorLoading.value
  if (activeTab.value === 'emptyResponses') return emptyResponseLoading.value || emptyResponseClaimingRowId.value !== null
  return loading.value
})

const filters = ref<UsageQueryParams>({
  start_date: startDate.value,
  end_date: endDate.value,
  request_type: undefined,
  native_compaction_v2: null,
  billing_type: null,
  billing_mode: null,
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})
const emptyResponsePagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc',
})

const granularityOptions = computed<SelectOption[]>(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') },
])
const requestTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'ws_v2', label: t('usage.ws') },
  { value: 'live', label: t('usage.live') },
  { value: 'stream', label: t('usage.stream') },
  { value: 'sync', label: t('usage.sync') },
])
const compactionOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allCompactionTypes') },
  { value: true, label: t('usage.compactionOnly') },
])
// 订阅功能关闭后只剩余额计费，「计费类型」筛选（余额/订阅）失去意义，整块隐藏。
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))
const billingTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingTypes') },
  { value: 0, label: t('admin.usage.billingTypeBalance') },
  { value: 1, label: t('admin.usage.billingTypeSubscription') },
])
const billingModeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingModes') },
  { value: 'token', label: t('admin.usage.billingModeToken') },
  { value: 'per_request', label: t('admin.usage.billingModePerRequest') },
  { value: 'image', label: t('admin.usage.billingModeImage') },
  { value: 'video', label: t('admin.usage.billingModeVideo') },
])

const apiKeys = ref<ApiKey[]>([])
const groups = ref<Group[]>([])
const modelOptionValues = ref<string[]>([])

const apiKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allApiKeys') },
  ...apiKeys.value.map((key) => ({ value: key.id, label: key.name })),
])
const groupOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allGroups') },
  ...groups.value.map((group) => ({ value: group.id, label: group.name })),
])
const modelOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allModels') },
  ...modelOptionValues.value.map((model) => ({ value: model, label: model })),
])

const normalizedFilters = computed<UsageQueryParams>(() => {
  const requestType = filters.value.request_type
  const legacyStream = requestType ? requestTypeToLegacyStream(requestType) : filters.value.stream
  return {
    ...filters.value,
    start_date: startDate.value,
    end_date: endDate.value,
    stream: legacyStream === null ? undefined : legacyStream,
  }
})

const buildUsageListParams = (page: number, pageSize: number): UsageQueryParams => ({
  page,
  page_size: pageSize,
  ...normalizedFilters.value,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order,
})

const loadLogs = async () => {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  loading.value = true
  try {
    const res = await usageAPI.query(buildUsageListParams(pagination.page, pagination.page_size), {
      signal: controller.signal,
    })
    if (!controller.signal.aborted) {
      usageLogs.value = res.items
      pagination.total = res.total
    }
  } catch (error: any) {
    if (error?.name !== 'AbortError' && error?.code !== 'ERR_CANCELED') {
      appStore.showError(t('usage.failedToLoad'))
    }
  } finally {
    if (abortController === controller) loading.value = false
  }
}

const loadEmptyResponses = async () => {
  emptyResponseLoading.value = true
  try {
    const res = await usageAPI.listRecentEmptyResponses({
      page: emptyResponsePagination.page,
      page_size: emptyResponsePagination.page_size,
    })
    emptyResponseRows.value = res.items
    emptyResponsePagination.total = res.total
    emptyResponsePagination.page = res.page
    emptyResponsePagination.page_size = res.page_size
  } catch (error) {
    console.error('[UsageView] loadEmptyResponses failed:', error)
    appStore.showError(t('usage.emptyResponse.bulk.loadFailed'))
  } finally {
    emptyResponseLoading.value = false
  }
}

const canClaimEmptyResponseRow = (row: EmptyResponseRecord) =>
  row.status === 'claimable' && emptyResponseDailyRemaining.value !== 0
    && Number.isFinite(row.estimated_refund) && row.estimated_refund! > 0

const markEmptyResponseRowDailyLimited = (row: EmptyResponseRecord) => {
  row.status = 'daily_limited'
  row.reason_code = 'daily_limit_manual_review'
  emptyResponseDailyRemaining.value = 0
}

const claimEmptyResponseRow = async (row: EmptyResponseRecord) => {
  if (!canClaimEmptyResponseRow(row) || emptyResponseClaimingRowId.value !== null) return
  emptyResponseClaimingRowId.value = row.usage_log_id
  try {
    const claim = await usageAPI.submitEmptyResponseClaim(row.usage_log_id, { reason: '' })
    row.claim_id = claim.id
    row.status = claim.status
    row.reason_code = claim.reason_code
    row.refunded_amount = claim.refunded_amount
    row.estimated_refund = claim.estimated_refund
    if (emptyResponseDailyRemaining.value !== null) {
      emptyResponseDailyRemaining.value = Math.max(0, emptyResponseDailyRemaining.value - 1)
    }
    appStore.showSuccess(t('usage.emptyResponse.singleClaimSuccess'))
  } catch (error: any) {
    console.error('[UsageView] claimEmptyResponseRow failed:', error)
    if (error?.status === 429 || error?.reason === 'EMPTY_RESPONSE_CLAIM_DAILY_LIMIT_EXCEEDED') {
      markEmptyResponseRowDailyLimited(row)
      appStore.showWarning(t('usage.emptyResponse.dailyLimitReached'))
    } else {
      appStore.showError(t('usage.emptyResponse.submitFailed'))
    }
  } finally {
    emptyResponseClaimingRowId.value = null
  }
}

const openEmptyResponseClaim = (log: UsageLog) => {
  if (!log.compensation_eligible) return
  selectedClaimLog.value = log
}

const submitEmptyResponseClaim = async (reason: string) => {
  const selected = selectedClaimLog.value
  if (!selected || claimSubmitting.value) return
  claimSubmitting.value = true
  try {
    const claim = await usageAPI.submitEmptyResponseClaim(selected.id, { reason })
    const row = usageLogs.value.find((item) => item.id === selected.id)
    if (row) {
      row.claim_status = claim.status
      row.compensation_reason_code = claim.reason_code
      row.compensation_eligible = false
      row.compensation_eligibility = 'claimed'
      row.compensated_cost = Math.min(row.actual_cost, Math.max(0, claim.refunded_amount))
      row.net_actual_cost = Math.max(0, row.actual_cost - row.compensated_cost)
    }
    selectedClaimLog.value = null
    appStore.showSuccess(t('usage.emptyResponse.submitSuccess'))
  } catch (error) {
    console.error('Failed to submit empty response claim:', error)
    appStore.showError(t('usage.emptyResponse.submitFailed'))
  } finally {
    claimSubmitting.value = false
  }
}

const loadStats = async () => {
  const seq = ++statsReqSeq
  usageStats.value = null
  endpointStatsLoading.value = true
  try {
    const stats = await usageAPI.getStats(normalizedFilters.value)
    if (seq !== statsReqSeq) return
    usageStats.value = stats
    inboundEndpointStats.value = stats.endpoints || []
    upstreamEndpointStats.value = []
    endpointPathStats.value = []
  } catch (error) {
    if (seq !== statsReqSeq) return
    console.error('Failed to load usage stats:', error)
    inboundEndpointStats.value = []
    upstreamEndpointStats.value = []
    endpointPathStats.value = []
  } finally {
    if (seq === statsReqSeq) endpointStatsLoading.value = false
  }
}

const loadModelStats = async () => {
  const seq = ++modelStatsReqSeq
  modelStatsLoading.value = true
  try {
    const response = await usageAPI.getDashboardModels({
      ...normalizedFilters.value,
      model_source: 'requested',
    })
    if (seq !== modelStatsReqSeq) return
    requestedModelStats.value = response.models || []
    refreshModelOptions(response.models || [])
  } catch (error) {
    if (seq !== modelStatsReqSeq) return
    console.error('Failed to load model stats:', error)
    requestedModelStats.value = []
  } finally {
    if (seq === modelStatsReqSeq) modelStatsLoading.value = false
  }
}

const loadChartData = async () => {
  const seq = ++chartReqSeq
  chartsLoading.value = true
  try {
    const snapshot = await usageAPI.getDashboardSnapshotV2({
      ...normalizedFilters.value,
      granularity: granularity.value,
      include_trend: true,
      include_model_stats: false,
      include_group_stats: true,
    })
    if (seq !== chartReqSeq) return
    trendData.value = snapshot.trend || []
    groupStats.value = snapshot.groups || []
  } catch (error) {
    if (seq !== chartReqSeq) return
    console.error('Failed to load chart data:', error)
    trendData.value = []
    groupStats.value = []
  } finally {
    if (seq === chartReqSeq) chartsLoading.value = false
  }
}

const refreshModelOptions = (models: ModelStat[]) => {
  const current = filters.value.model
  const set = new Set(modelOptionValues.value)
  models.forEach((item) => {
    if (item.model) set.add(item.model)
  })
  if (current) set.add(current)
  modelOptionValues.value = Array.from(set).sort()
}

const applyFilters = () => {
  pagination.page = 1
  void loadLogs()
  void loadStats()
  void loadModelStats()
  void loadChartData()
  resetErrorRows()
}

const refreshData = () => {
  void loadLogs()
  void loadStats()
  void loadModelStats()
  void loadChartData()
  if (activeTab.value === 'errors') void loadErrors()
  if (activeTab.value === 'emptyResponses') void loadEmptyResponses()
}

const resetFilters = () => {
  const range = getLast24HoursRangeDates()
  startDate.value = range.start
  endDate.value = range.end
  filters.value = {
    start_date: range.start,
    end_date: range.end,
    request_type: undefined,
    native_compaction_v2: null,
    billing_type: null,
    billing_mode: null,
  }
  granularity.value = getGranularityForRange(range.start, range.end)
  applyFilters()
  if (activeTab.value === 'errors') {
    errorFilter.value = { model: '', category: '', api_key_id: null, status_code: null }
    applyErrorFilters()
  }
}

const onDateRangeChange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  startDate.value = range.startDate
  endDate.value = range.endDate
  filters.value.start_date = range.startDate
  filters.value.end_date = range.endDate
  granularity.value = getGranularityForRange(range.startDate, range.endDate)
  applyFilters()
}

const handlePageChange = (page: number) => {
  pagination.page = page
  void loadLogs()
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadLogs()
}

const handleEmptyResponsePageChange = (page: number) => {
  emptyResponsePagination.page = page
  void loadEmptyResponses()
}

const handleEmptyResponsePageSizeChange = (pageSize: number) => {
  emptyResponsePagination.page_size = pageSize
  emptyResponsePagination.page = 1
  void loadEmptyResponses()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  void loadLogs()
}

const handleIpGeoBatchFailed = () => {
  appStore.showError(t('usage.ipGeo.batchFailed'))
}

const getRequestTypeExportText = (log: UsageLog): string => {
  const requestType = resolveUsageRequestType(log)
  if (requestType === 'cyber') return 'Cyber'
  if (requestType === 'live') return 'Live'
  if (requestType === 'ws_v2') return 'WS'
  if (requestType === 'stream') return 'Stream'
  if (requestType === 'sync') return 'Sync'
  return 'Unknown'
}

const getDisplayBillingMode = (
  row: Pick<UsageLog, 'billing_mode' | 'image_count'> | null | undefined
): string | null | undefined => resolveDisplayBillingMode(row)

const escapeCSVValue = (value: unknown): string => {
  if (value == null) return ''
  const str = String(value)
  const escaped = str.replace(/"/g, '""')
  if (str === '-') return str
  if (/^[=+\-@\t\r]/.test(str)) return `"\'${escaped}"`
  if (/[,"\n\r]/.test(str)) return `"${escaped}"`
  return str
}

const EXPORT_PAGE_SIZE = 1000
const EXPORT_RATE_LIMIT_MAX_RETRIES = 3
const EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS = 60

// 导出逐页请求计入按用户的重查询限流；429 时按 Retry-After 等待后重试同一页。
const queryExportPage = async (params: UsageQueryParams) => {
  for (let attempt = 0; ; attempt++) {
    try {
      return await usageAPI.query(params)
    } catch (error: any) {
      if (error?.status !== 429 || attempt >= EXPORT_RATE_LIMIT_MAX_RETRIES) throw error
      const waitSeconds = Math.min(
        Math.max(error.retry_after_seconds ?? EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS, 1),
        EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS
      )
      appStore.showInfo(t('usage.exportRateLimited', { seconds: waitSeconds }))
      await new Promise((resolve) => setTimeout(resolve, waitSeconds * 1000))
    }
  }
}

const exportToCSV = async () => {
  if (pagination.total === 0) {
    appStore.showWarning(t('usage.noDataToExport'))
    return
  }
  exporting.value = true
  appStore.showInfo(t('usage.preparingExport'))
  try {
    const allLogs: UsageLog[] = []
    const exportParams = buildUsageListParams(1, EXPORT_PAGE_SIZE)
    const totalPages = Math.ceil(pagination.total / EXPORT_PAGE_SIZE)
    for (let page = 1; page <= totalPages; page++) {
      const response = await queryExportPage({ ...exportParams, page })
      allLogs.push(...response.items)
    }
    if (allLogs.length === 0) {
      appStore.showWarning(t('usage.noDataToExport'))
      return
    }
    const headers = [
      'Time',
      'API Key Name',
      'Model',
      'Reasoning Effort',
      'Inbound Endpoint',
      'IP Address',
      'Type',
      'Billing Mode',
      t('usage.billedInputTokens'),
      t('usage.billedOutputTokens'),
      'Cache Read Tokens',
      'Cache Creation Tokens',
      'Rate Multiplier',
      'Billed Cost',
      'Original Cost',
      'First Token (ms)',
      'Duration (ms)',
      'Billing Status',
      'Compensated Cost',
      'Net Charge',
      'Request Status',
    ]
    const rows = allLogs.map((log) => [
      log.created_at,
      log.api_key?.name || '',
      log.model,
      formatReasoningEffort(log.reasoning_effort),
      log.inbound_endpoint || '',
      log.ip_address || '',
      getRequestTypeExportText(log),
      getBillingModeLabel(getDisplayBillingMode(log), t),
      exportBilledUsageTokenCount(log.input_tokens, log),
      exportBilledUsageTokenCount(log.output_tokens, log),
      log.cache_read_tokens,
      log.cache_creation_tokens,
      log.rate_multiplier,
      formatUsageBillingCost(log.actual_cost, log, t, 8),
      formatUsageBillingCost(log.total_cost, log, t, 8),
      log.first_token_ms ?? '',
      log.duration_ms ?? '',
      usageBillingStatusLabel(log, t),
      formatUsageBillingCost(log.compensated_cost ?? 0, log, t, 8),
      formatUsageBillingCost(log.net_actual_cost ?? Math.max(0, (log.actual_cost ?? 0) - (log.compensated_cost ?? 0)), log, t, 8),
      log.request_status ?? 'unknown',
    ].map(escapeCSVValue))
    const csvContent = [
      headers.map(escapeCSVValue).join(','),
      ...rows.map((row) => row.join(',')),
    ].join('\n')
    const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `usage_${exportParams.start_date}_to_${exportParams.end_date}.csv`
    link.click()
    window.URL.revokeObjectURL(url)
    appStore.showSuccess(t('usage.exportSuccess'))
  } catch (error) {
    console.error('CSV Export failed:', error)
    appStore.showError(t('usage.exportFailed'))
  } finally {
    exporting.value = false
  }
}

const ALWAYS_VISIBLE = ['created_at']
const DEFAULT_HIDDEN_COLUMNS = ['user_agent']
const HIDDEN_COLUMNS_KEY = 'user-usage-hidden-columns'

const allColumns = computed<Column[]>(() => [
  { key: 'api_key', label: t('usage.apiKeyFilter'), sortable: false },
  { key: 'model', label: t('usage.model'), sortable: true },
  { key: 'reasoning_effort', label: t('usage.reasoningEffort'), sortable: false },
  { key: 'endpoint', label: t('usage.endpoint'), sortable: false },
  { key: 'ip_address', label: 'IP', sortable: false },
  { key: 'group', label: t('admin.usage.group'), sortable: false },
  { key: 'stream', label: t('usage.type'), sortable: false },
  { key: 'billing_mode', label: t('admin.usage.billingMode'), sortable: false },
  { key: 'tokens', label: t('usage.billedTokens'), sortable: false },
  { key: 'cost', label: t('usage.cost'), sortable: false },
  { key: 'latency', label: t('usage.latency'), sortable: false },
  { key: 'created_at', label: t('usage.time'), sortable: true },
  { key: 'user_agent', label: t('usage.userAgent'), sortable: false },
])

const hiddenColumns = reactive<Set<string>>(new Set())
const toggleableColumns = computed(() => allColumns.value.filter((col) => !ALWAYS_VISIBLE.includes(col.key)))
const visibleColumns = computed(() =>
  allColumns.value.filter((col) => ALWAYS_VISIBLE.includes(col.key) || !hiddenColumns.has(col.key))
)
const isColumnVisible = (key: string) => !hiddenColumns.has(key)
const toggleColumn = (key: string) => {
  if (hiddenColumns.has(key)) hiddenColumns.delete(key)
  else hiddenColumns.add(key)
  localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
}
const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    const values = saved ? JSON.parse(saved) as string[] : DEFAULT_HIDDEN_COLUMNS
    values.forEach((key) => hiddenColumns.add(key))
  } catch {
    DEFAULT_HIDDEN_COLUMNS.forEach((key) => hiddenColumns.add(key))
  }
}

// 错误请求 tab 独立列设置(机制同用量列设置,存储互不影响)
const ERR_ALWAYS_VISIBLE = ['status', 'created_at']
const ERR_DEFAULT_HIDDEN_COLUMNS = ['user_agent']
const ERR_HIDDEN_COLUMNS_KEY = 'user-usage-error-hidden-columns'

// key 须与 UserErrorRequestsTable 的 allColumns 一致
const errAllColumns = computed<Column[]>(() => [
  { key: 'key_name', label: t('usage.errors.keyName') },
  { key: 'model', label: t('usage.errors.model') },
  { key: 'endpoint', label: t('usage.errors.endpoint') },
  { key: 'client_ip', label: 'IP' },
  { key: 'group', label: t('admin.usage.group') },
  { key: 'type', label: t('usage.type') },
  { key: 'category', label: t('usage.errors.category') },
  { key: 'status', label: t('usage.errors.status') },
  { key: 'message', label: t('usage.errors.message') },
  { key: 'created_at', label: t('usage.errors.time') },
  { key: 'user_agent', label: t('usage.userAgent') },
])

const errHiddenColumns = reactive<Set<string>>(new Set())
const errToggleableColumns = computed(() =>
  errAllColumns.value.filter((col) => !ERR_ALWAYS_VISIBLE.includes(col.key))
)
const errVisibleColumnKeys = computed(() =>
  errAllColumns.value
    .filter((col) => ERR_ALWAYS_VISIBLE.includes(col.key) || !errHiddenColumns.has(col.key))
    .map((col) => col.key)
)
const isErrColumnVisible = (key: string) => !errHiddenColumns.has(key)
const toggleErrColumn = (key: string) => {
  if (errHiddenColumns.has(key)) errHiddenColumns.delete(key)
  else errHiddenColumns.add(key)
  localStorage.setItem(ERR_HIDDEN_COLUMNS_KEY, JSON.stringify([...errHiddenColumns]))
}
const loadSavedErrColumns = () => {
  try {
    const saved = localStorage.getItem(ERR_HIDDEN_COLUMNS_KEY)
    const values = saved ? (JSON.parse(saved) as string[]) : ERR_DEFAULT_HIDDEN_COLUMNS
    values.forEach((key) => errHiddenColumns.add(key))
  } catch {
    ERR_DEFAULT_HIDDEN_COLUMNS.forEach((key) => errHiddenColumns.add(key))
  }
}

// 列设置下拉按当前 tab 分发
const currentToggleableColumns = computed(() =>
  activeTab.value === 'errors' ? errToggleableColumns.value : activeTab.value === 'usage' ? toggleableColumns.value : []
)
const isCurrentColumnVisible = (key: string) =>
  activeTab.value === 'errors' ? isErrColumnVisible(key) : activeTab.value === 'usage' ? isColumnVisible(key) : false
const toggleCurrentColumn = (key: string) => {
  if (activeTab.value === 'errors') toggleErrColumn(key)
  else if (activeTab.value === 'usage') toggleColumn(key)
}

const showColumnDropdown = ref(false)
const columnDropdownRef = ref<HTMLElement | null>(null)
const columnTriggerRef = ref<HTMLButtonElement | null>(null)
const closeColumnDropdown = () => {
  showColumnDropdown.value = false
  columnTriggerRef.value?.focus()
}
const handleColumnClickOutside = (event: MouseEvent) => {
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(event.target as HTMLElement)) {
    showColumnDropdown.value = false
  }
}

const loadApiKeys = async () => {
  const firstPage = await keysAPI.list(1, 100)
  const keys = [...firstPage.items]
  for (let page = 2; page <= firstPage.pages && keys.length > 0; page++) {
    const response = await keysAPI.list(page, 100)
    if (response.items.length === 0) break
    keys.push(...response.items)
  }
  return keys
}

const loadFilterOptions = async () => {
  try {
    const [keys, availableGroups] = await Promise.all([
      loadApiKeys(),
      userGroupsAPI.getAvailable(),
    ])
    apiKeys.value = keys
    groups.value = availableGroups
  } catch (error) {
    console.error('Failed to load usage filter options:', error)
  }
}

const resetErrorRows = () => {
  errorPage.value = 1
  if (activeTab.value === 'errors') {
    void loadErrors()
  } else {
    ++errorReqSeq
    errorLoading.value = false
    errorRows.value = []
    errorTotal.value = 0
  }
}

const loadErrors = async () => {
  const seq = ++errorReqSeq
  errorLoading.value = true
  try {
    const resp = await usageAPI.listMyErrorRequests({
      page: errorPage.value,
      page_size: errorPageSize.value,
      start_date: startDate.value,
      end_date: endDate.value,
      model: (errorFilter.value.model ?? '').trim() || undefined,
      category: errorFilter.value.category || undefined,
      api_key_id: errorFilter.value.api_key_id ?? undefined,
      status_code: errorFilter.value.status_code ?? undefined,
      sort_by: errorSortBy.value,
      sort_order: errorSortOrder.value,
    })
    if (seq !== errorReqSeq) return
    errorRows.value = resp.items
    errorTotal.value = resp.total
  } catch (error) {
    if (seq !== errorReqSeq) return
    errorRows.value = []
    errorTotal.value = 0
    console.error('[UsageView] loadErrors failed:', error)
    appStore.showError(t('usage.errors.failedToLoad'))
  } finally {
    if (seq === errorReqSeq) errorLoading.value = false
  }
}

const onErrorSort = (sortBy: string, sortOrder: 'asc' | 'desc') => {
  errorSortBy.value = sortBy
  errorSortOrder.value = sortOrder
  errorPage.value = 1
  void loadErrors()
}

const onErrorPage = (page: number) => {
  errorPage.value = page
  void loadErrors()
}

const onErrorPageSize = (pageSize: number) => {
  errorPageSize.value = pageSize
  errorPage.value = 1
  void loadErrors()
}

const switchToErrors = () => {
  activeTab.value = 'errors'
  if (errorRows.value.length === 0) void loadErrors()
}

const switchToEmptyResponses = () => {
  activeTab.value = 'emptyResponses'
  if (emptyResponseRows.value.length === 0) void loadEmptyResponses()
}

const toggleUsageAnalytics = () => {
  usageAnalyticsExpanded.value = !usageAnalyticsExpanded.value
  try {
    localStorage.setItem(usageAnalyticsStorageKey, usageAnalyticsExpanded.value ? '1' : '0')
  } catch {
    // Restricted storage should not block the page interaction.
  }
}

const formatMoney = (value: number) => `$${Number(value || 0).toFixed(6)}`
const formatTokenCount = (value: number) => Number(value || 0).toLocaleString()
const formatDateTime = (value: string) => new Date(value).toLocaleString()

onMounted(() => {
  try {
    usageAnalyticsExpanded.value = localStorage.getItem(usageAnalyticsStorageKey) === '1'
  } catch {
    usageAnalyticsExpanded.value = false
  }
  loadSavedColumns()
  loadSavedErrColumns()
  document.addEventListener('click', handleColumnClickOutside)
  void loadFilterOptions()
  refreshData()
})

onUnmounted(() => {
  ++errorReqSeq
  abortController?.abort()
  document.removeEventListener('click', handleColumnClickOutside)
})

watch(endpointDistributionSource, () => {
  // Endpoint source switching is handled by the chart component using already loaded stats.
})
</script>

<style scoped>
.usage-filter-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 0.75rem; align-items: end; }
.usage-filter-grid > div { width: 100%; min-width: 0; }
.usage-filter-grid .input-label { margin-bottom: 0.375rem; color: var(--workspace-muted); font-size: 0.75rem; font-weight: 500; }
.usage-analytics-layout { display: flex; min-width: 0; flex-direction: column; gap: 1rem; }
.usage-analytics { min-width: 0; }
.usage-analytics-content { display: flex; min-width: 0; flex-direction: column; gap: 1rem; }
.usage-analytics-toggle { display: none; }
.usage-records-section { display: flex; min-width: 0; flex-direction: column; gap: 1rem; }
.usage-record-tabs { display: flex; min-width: 0; gap: 1.5rem; border-bottom: 1px solid var(--workspace-rule); }
.usage-record-tabs .tab { position: relative; min-width: 0; min-height: 2.75rem; padding: 0.625rem 0.125rem; border: 0; border-radius: 0; background: transparent; color: var(--workspace-muted); font-size: 0.875rem; font-weight: 500; box-shadow: none; }
.usage-record-tabs .tab-active { color: var(--workspace-ink); font-weight: 600; }
.usage-record-tabs .tab-active::after { content: ''; position: absolute; right: 0; bottom: -1px; left: 0; height: 2px; background: rgb(var(--brand-rgb)); }
.usage-record-tabs .tab:focus-visible { outline: 2px solid rgb(var(--brand-rgb) / 50%); outline-offset: 2px; }
.usage-workspace :deep(.workspace-records) { isolation: isolate; }
.usage-workspace :deep(.workspace-records .admin-data-table) { border-color: var(--workspace-rule); border-radius: 8px; background: var(--workspace-surface); box-shadow: var(--workspace-shadow); }
.usage-workspace :deep(.workspace-records .admin-data-table-head) { background: var(--workspace-hover); }
.usage-workspace :deep(.workspace-records .sticky-header-cell) { background: var(--workspace-control); letter-spacing: 0; }
.usage-workspace :deep(.workspace-records tbody .sticky-col) { background: var(--workspace-surface); }
.usage-workspace :deep(.workspace-records .admin-data-table-body) { background: transparent; }
.usage-workspace :deep(.workspace-records > .card) { border: 0; border-radius: 0; background: transparent; box-shadow: none; }
.usage-workspace :deep(.workspace-records [data-mobile-table-row]) { padding: 0.875rem; }
.usage-workspace :deep(.workspace-records .admin-surface::before) { content: none; }
@media (max-width: 767px) {
  .usage-workspace { gap: 0.75rem; }
  .usage-analytics-layout { display: contents; }
  .usage-analytics-layout > .workspace-toolbar { order: 2; }
  .usage-records-section { order: 3; gap: 0.625rem; }
  .usage-analytics { order: 4; }
  .usage-analytics-layout > .workspace-toolbar { padding-block: 0; }
  .usage-analytics-toggle {
    display: flex;
    min-height: 2.75rem;
    width: 100%;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.75rem 0;
    border: 0;
    border-bottom: 1px solid var(--workspace-rule);
    background: transparent;
    color: var(--workspace-ink);
    font-size: 0.875rem;
    font-weight: 600;
    text-align: left;
  }
  .usage-analytics-toggle:focus-visible { outline: 2px solid rgb(var(--brand-rgb) / 50%); outline-offset: 3px; }
  .usage-analytics-toggle-label { min-width: 0; }
  .usage-analytics-toggle-action { display: inline-flex; align-items: center; gap: 0.375rem; color: var(--workspace-muted); font-size: 0.75rem; font-weight: 500; }
  .usage-analytics-toggle-action :deep(svg) { transition: transform 160ms ease; }
  .usage-analytics-content { display: none; padding-top: 0.75rem; }
  .usage-analytics-expanded .usage-analytics-content { display: flex; }
  .usage-filter-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .usage-record-tabs-segmented {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0.25rem;
    padding: 0.25rem;
    border: 1px solid var(--workspace-rule);
    border-radius: 8px;
    background: linear-gradient(135deg, var(--workspace-highlight), transparent), var(--workspace-control);
    box-shadow: var(--workspace-shadow);
  }
  .usage-record-tabs-segmented .tab {
    display: flex;
    min-height: 2.5rem;
    align-items: center;
    justify-content: center;
    padding: 0.5rem 0.375rem;
    border-radius: 6px;
    color: var(--workspace-muted);
    font-size: 0.8125rem;
    font-weight: 500;
    line-height: 1.25;
    white-space: nowrap;
  }
  .usage-record-tabs-segmented .tab-active {
    color: #fff;
    background: rgb(var(--brand-rgb));
    box-shadow: inset 0 1px 0 rgb(255 255 255 / 25%), 0 2px 5px rgb(var(--brand-rgb) / 16%);
  }
  .usage-record-tabs-segmented .tab-active::after { display: none; }
  .usage-record-tabs-segmented .tab:focus-visible { outline-offset: -2px; }
}
@media (max-width: 639px) {
  .usage-workspace .workspace-stats { gap: 0.5rem; }
  .usage-workspace .workspace-stats :deep(.stat-card) { gap: 0.5rem !important; padding: 0.625rem !important; }
  .usage-workspace .workspace-stats :deep(.stat-icon) { width: 1.75rem; height: 1.75rem; }
  .usage-workspace .workspace-stats :deep(.stat-icon svg) { width: 0.875rem; height: 0.875rem; }
  .usage-workspace .workspace-stats :deep(.stat-label) { font-size: 0.75rem; line-height: 1.2; }
  .usage-workspace .workspace-stats :deep(.stat-value) { font-size: 1.125rem !important; line-height: 1.2; }
  .usage-workspace .workspace-stats :deep(.stat-trend) { font-size: 0.6875rem; line-height: 1.2; }
  .usage-filter-grid { gap: 0.5rem; }
  .usage-filter-bar { display: grid; grid-template-columns: minmax(0, 1fr); gap: 0.5rem; }
  .usage-filter-item { min-width: 0; flex-wrap: wrap; }
  .usage-filter-item { gap: 0.375rem; }
  .usage-filter-item > span { color: var(--workspace-muted); font-size: 0.75rem; line-height: 1.25; }
  .usage-filter-item:first-child > div,
  .usage-filter-item :deep(.date-picker-trigger) { width: 100%; }
  .usage-filter-item-granularity { width: 100%; margin-left: 0; justify-content: space-between; }
  .usage-record-tabs-segmented .tab { min-height: 2.375rem; padding-inline: 0.25rem; }
  .usage-record-actions { gap: 0.5rem !important; }
  .usage-record-actions .workspace-menu { left: 50%; right: auto; translate: -50% 0; }
  .usage-record-actions .btn-primary { padding-inline: 0.75rem; font-size: 0.8125rem; }
}
@media (prefers-reduced-motion: reduce) {
  .usage-analytics-toggle-action :deep(svg) { transition: none; }
}
</style>
