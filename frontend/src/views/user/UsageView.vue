<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace user-usage-workspace">
      <PPageHeader :title="t('nav.usage')" />
      <section class="usage-analytics-layout" :class="{ 'usage-analytics-expanded': usageAnalyticsExpanded }" data-testid="usage-analytics-panel">
        <div class="usage-range-bar">
          <DateRangePicker passion :aria-label="t('admin.dashboard.timeRange')"
            v-model:start-date="startDate"
            v-model:end-date="endDate"
            @change="onDateRangeChange"
          />
          <PButton
            class="usage-chart-toggle"
            :aria-label="t('usage.analytics.title')"
            :aria-expanded="usageAnalyticsExpanded"
            aria-controls="usage-analytics-content"
            :title="usageAnalyticsExpanded ? t('usage.analytics.collapse') : t('usage.analytics.expand')"
            @click="toggleUsageAnalytics"
          >
            <template #leading><PIcon name="chart" /></template>
            <span class="usage-chart-toggle-label">{{ t('usage.analytics.title') }}</span>
            <template #trailing><PIcon name="chevronDown" size="small" class="usage-chart-toggle-chevron" :class="{ 'rotate-180': usageAnalyticsExpanded }" /></template>
          </PButton>
        </div>

        <div id="usage-analytics-content" v-show="usageAnalyticsExpanded" class="usage-analytics-content">
          <UsageStatsCards v-if="usageStats" passion always-expanded data-testid="usage-stats-grid" class="workspace-stats workspace-panel" :stats="usageStats" :show-account-cost="false" :strike-standard-cost="true" />
          <PSpinner v-else-if="endpointStatsLoading" :label="t('common.loading')" />
          <PErrorState v-else-if="!isLimited" :title="t('nav.usage')" :message="t('usage.statsUnavailable')" retryable :retry-label="t('common.retry')" @retry="retryStats" />

          <div v-if="usageAnalyticsEmpty" class="usage-analytics-empty" data-testid="usage-analytics-empty">
            <PEmptyState compact icon="chart" :title="t('common.noData')" />
          </div>
          <template v-else-if="analyticsRequested && !(isLimited && (chartsFailed || modelsFailed))">
            <div class="usage-chart-granularity">
              <span class="usage-control-label">{{ t('admin.dashboard.granularity') }}</span>
              <div class="w-28">
                <PSelect v-model="granularity" :label="t('admin.dashboard.granularity')" :options="passionGranularityOptions" :disabled="isLimited" @update:model-value="loadChartData" />
              </div>
            </div>
            <div class="grid min-w-0 grid-cols-1 gap-4 xl:grid-cols-2">
              <PErrorState v-if="modelsFailed" :title="t('nav.usage')" :message="t('usage.statsUnavailable')" retryable :retry-label="t('common.retry')" @retry="loadModelStats" />
              <ModelDistributionChart v-else passion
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
              <PErrorState v-if="chartsFailed" :title="t('nav.usage')" :message="t('usage.statsUnavailable')" retryable :retry-label="t('common.retry')" @retry="loadChartData" />
              <GroupDistributionChart v-else passion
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
              <EndpointDistributionChart v-if="endpointStatsLoading || usageStats" passion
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
              <TokenUsageTrend v-if="!chartsFailed" detailed class="workspace-chart" :trend-data="trendData" :loading="chartsLoading" />
            </div>
          </template>
        </div>
      </section>

      <section class="usage-records-section workspace-panel" :aria-label="activeResultsLabel" data-testid="usage-records-section">
      <PFilterPanel layout="bar" class="usage-record-filter-panel" :label="t('common.filter')" :active-count="activeFilterCount">
        <template #leading>
          <div data-testid="usage-record-tabs" class="usage-record-tabs usage-record-tabs-segmented p-segment-buttons" role="group" :aria-label="t('nav.usage')">
            <button type="button" class="tab" :aria-pressed="activeTab === 'usage'" :class="{ 'tab-active': activeTab === 'usage' }" @click="selectTab('usage')">
              <span>{{ t('usage.tabs.usage') }}</span>
            </button>
            <button v-if="errorViewEnabled" type="button" class="tab" :aria-pressed="activeTab === 'errors'" :class="{ 'tab-active': activeTab === 'errors' }" @click="selectTab('errors')">
              <span>{{ t('usage.tabs.errors') }}</span>
            </button>
            <button data-testid="empty-response-tab" type="button" class="tab" :aria-pressed="activeTab === 'emptyResponses'" :class="{ 'tab-active': activeTab === 'emptyResponses' }" @click="selectTab('emptyResponses')">
              <span>{{ t('usage.tabs.emptyResponses') }}</span>
            </button>
          </div>
          <span class="usage-results-count" aria-live="polite">
            <template v-if="activeResultsTotal > 0">{{ t('common.total') }} {{ activeResultsTotal.toLocaleString() }}</template>
          </span>
        </template>
        <template v-if="activeTab !== 'emptyResponses'" #actions>
          <PIconButton icon="x" :label="t('common.reset')" @click="resetFilters" />
          <PButton v-if="activeTab === 'usage'" class="usage-export" :title="t('usage.exportCsv')" :aria-label="exporting ? t('usage.exporting') : t('usage.exportCsv')" :disabled="isLimited" :loading="exporting" @click="exportToCSV">
            <template #leading><PIcon name="download" /></template>
            <span class="hidden sm:inline">{{ exporting ? t('usage.exporting') : t('usage.exportCsv') }}</span>
          </PButton>
          <div class="usage-column-control" ref="columnDropdownRef" @keydown.esc.stop="closeColumnDropdown" @focusout="onColumnFocusOut">
            <button ref="columnTriggerRef" type="button" data-testid="usage-column-settings" class="p-icon-button" :title="t('admin.users.columnSettings')" :aria-label="t('admin.users.columnSettings')" :aria-expanded="showColumnDropdown" aria-controls="usage-column-menu" @click="showColumnDropdown = !showColumnDropdown">
              <PIcon name="grid" />
            </button>
            <div v-if="showColumnDropdown" id="usage-column-menu" class="usage-column-menu">
              <button v-for="col in currentToggleableColumns" :key="col.key" type="button" :data-testid="`usage-column-toggle-${col.key}`" :aria-pressed="isCurrentColumnVisible(col.key)" @click="toggleCurrentColumn(col.key)">
                <span>{{ col.label }}</span><PIcon v-if="isCurrentColumnVisible(col.key)" name="check" />
              </button>
            </div>
          </div>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="currentPrimaryLoading" :disabled="isLimited" @click="refreshData" />
        </template>
        <template v-if="activeTab !== 'emptyResponses'" #default>
          <div v-if="activeTab === 'errors'" class="usage-filter-grid">
            <div class="min-w-0">
              <span class="input-label">{{ t('usage.errors.keyName') }}</span>
              <PSelect v-model="errorKeySelectValue" :label="t('usage.errors.keyName')" :options="passionErrorKeyOptions" @update:model-value="applyErrorFilters" />
            </div>
            <div class="min-w-0">
              <span class="input-label">{{ t('usage.errors.model') }}</span>
              <PCombobox v-model="errorFilter.model" v-model:query="errorModelSelectQuery"
                :label="t('usage.errors.model')" :options="errorModelOptions"
                :placeholder="t('usage.errors.modelPlaceholder')" :search-placeholder="t('usage.errors.modelPlaceholder')"
                :empty-label="t('common.noData')" :loading-label="t('common.loading')"
                allow-custom :custom-label="t('usage.errors.useCustomModel')"
                clearable :clear-label="t('usage.errors.clearModel')" @update:model-value="applyErrorFilters"
              />
            </div>
            <div class="min-w-0">
              <span class="input-label">{{ t('usage.errors.category') }}</span>
              <PSelect v-model="errorFilter.category" :label="t('usage.errors.category')" :options="passionErrorCategoryOptions" @update:model-value="applyErrorFilters" />
            </div>
            <div class="min-w-0">
              <span class="input-label">{{ t('usage.errors.status') }}</span>
              <PSelect v-model="errorStatusSelectValue" :label="t('usage.errors.status')" :options="passionErrorStatusOptions" @update:model-value="applyErrorFilters" />
            </div>
          </div>
          <div v-else-if="activeTab === 'usage'" class="usage-filter-grid usage-log-filters" :class="{ 'usage-log-filters-short': !subscriptionFeatureEnabled }">
            <div class="min-w-0 usage-filter-primary">
              <span class="input-label">{{ t('usage.apiKeyFilter') }}</span>
              <PSelect v-model="apiKeySelectValue" :label="t('usage.apiKeyFilter')" :options="passionApiKeyOptions" @update:model-value="applyFilters" />
            </div>
            <div class="min-w-0 usage-filter-primary usage-filter-model">
              <span class="input-label">{{ t('usage.model') }}</span>
              <PCombobox v-model="modelSelectValue" v-model:query="modelSelectQuery" :label="t('usage.model')" :options="passionModelOptions" :placeholder="t('admin.usage.allModels')" :search-placeholder="t('usage.model')" :empty-label="t('common.noData')" :loading-label="t('common.loading')"
                :loading="modelStatsLoading" :query-error="modelsFailed ? t('usage.statsUnavailable') : undefined"
                :retry-label="isLimited ? undefined : t('common.retry')" @retry="loadModelStats"
                @update:open="onModelPickerOpen" @update:model-value="applyFilters" />
            </div>
            <div class="min-w-0 usage-filter-primary">
              <span class="input-label">{{ t('admin.usage.group') }}</span>
              <PCombobox v-model="groupSelectValue" v-model:query="groupSelectQuery" :label="t('admin.usage.group')" :options="passionGroupOptions" :placeholder="t('admin.usage.allGroups')" :search-placeholder="t('admin.usage.group')" :empty-label="t('common.noData')" :loading-label="t('common.loading')" @update:model-value="applyFilters" />
            </div>
            <div class="min-w-0 usage-filter-secondary usage-filter-secondary-start">
              <span class="input-label">{{ t('usage.type') }}</span>
              <PSelect v-model="requestTypeSelectValue" :label="t('usage.type')" :options="passionRequestTypeOptions" @update:model-value="applyFilters" />
            </div>
            <div class="min-w-0 usage-filter-secondary">
              <span class="input-label">{{ t('usage.compactionFilter') }}</span>
              <PSelect v-model="compactionSelectValue" :label="t('usage.compactionFilter')" :options="passionCompactionOptions" @update:model-value="applyFilters" />
            </div>
            <div v-if="subscriptionFeatureEnabled" class="min-w-0 usage-filter-secondary">
              <span class="input-label">{{ t('admin.usage.billingType') }}</span>
              <PSelect v-model="billingTypeSelectValue" :label="t('admin.usage.billingType')" :options="passionBillingTypeOptions" @update:model-value="applyFilters" />
            </div>
            <div class="min-w-0 usage-filter-secondary usage-filter-secondary-last">
              <span class="input-label">{{ t('admin.usage.billingMode') }}</span>
              <PSelect v-model="billingModeSelectValue" :label="t('admin.usage.billingMode')" :options="passionBillingModeOptions" @update:model-value="applyFilters" />
            </div>
          </div>
        </template>
      </PFilterPanel>

      <div v-if="activeTab === 'emptyResponses'" class="usage-empty-response-intro">
        <div class="usage-claim-heading">
          <div>
            <h3>{{ t('usage.emptyResponse.bulk.title') }}</h3>
            <p>{{ t('usage.emptyResponse.bulk.subtitle') }}</p>
          </div>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="currentPrimaryLoading" :disabled="isLimited" @click="refreshData" />
        </div>
        <dl class="usage-claim-rules">
          <div>
            <dt>{{ t('usage.emptyResponse.bulk.scopeLabel') }}</dt>
            <dd>{{ t('usage.emptyResponse.bulk.scopeValue') }}</dd>
          </div>
          <div>
            <dt>{{ t('usage.emptyResponse.outputTokens') }}</dt>
            <dd>{{ t('usage.emptyResponse.bulk.outputLimit') }}</dd>
          </div>
          <div>
            <dt>{{ t('usage.emptyResponse.bulk.dailyLabel') }}</dt>
            <dd>{{ t('usage.emptyResponse.bulk.dailyValue') }}</dd>
            <dd v-if="emptyResponseDailyRemaining !== null">{{ t('usage.emptyResponse.bulk.dailyRemaining', { count: emptyResponseDailyRemaining }) }}</dd>
          </div>
          <div>
            <dt>{{ t('usage.emptyResponse.capTitle') }}</dt>
            <dd>{{ t('usage.emptyResponse.bulk.capValue') }}</dd>
          </div>
        </dl>
      </div>

      <p v-if="isLimited && !recordFailure" class="usage-control-label usage-retry-notice" role="status">{{ retryMessage }}</p>
      <PErrorState v-if="recordFailure" :title="t('nav.usage')" :message="isLimited ? retryMessage : recordFailure.title" :retryable="!isLimited" :retry-label="t('common.retry')" @retry="recordFailure?.retry()" />
      <template v-else-if="activeTab === 'usage'">
        <div class="usage-results-panel">
        <div class="workspace-records usage-records-surface usage-table-surface">
          <UsageTable
            passion compact-mobile inline-mobile-details flat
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
          variant="compact" passion compact-mobile
          class="usage-record-pagination"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
        </div>
      </template>

      <div v-else-if="activeTab === 'emptyResponses'" class="usage-results-panel">
        <div class="workspace-surface usage-records-surface usage-empty-response-panel overflow-hidden">
        <div v-if="emptyResponseLoading" class="usage-empty-response-loading"><PSpinner :label="t('common.loading')" /></div>
        <PEmptyState v-else-if="emptyResponseRows.length === 0" compact icon="inbox" :title="t('usage.emptyResponse.bulk.empty')" />
        <div v-else>
          <div data-testid="empty-response-mobile-list" class="usage-empty-response-mobile-list">
            <article
              v-for="row in emptyResponseRows"
              :key="`mobile-${row.usage_log_id}`"
              :data-testid="`empty-response-mobile-card-${row.usage_log_id}`"
              class="usage-claim-card"
            >
              <div class="usage-claim-header">
                <div class="usage-claim-identity">
                  <div class="usage-claim-title-row">
                    <span class="usage-claim-status shrink-0 whitespace-nowrap">
                      {{ t(`usage.emptyResponse.status.${row.status}`) }}
                    </span>
                    <span
                      :data-testid="`empty-response-mobile-model-${row.usage_log_id}`"
                      class="usage-claim-model"
                      :title="row.model"
                    >
                      {{ row.model }}
                    </span>
                  </div>
                  <div class="usage-claim-meta">
                    <span>{{ formatDateTime(row.created_at) }}</span>
                    <span class="usage-claim-meta-separator">/</span>
                    <span class="usage-claim-meta-value" :title="row.api_key_name || '-'">{{ row.api_key_name || '-' }}</span>
                  </div>
                </div>
                <PButton
                  v-if="canClaimEmptyResponseRow(row)"
                  variant="primary" size="compact"
                  :data-testid="`claim-empty-response-mobile-${row.usage_log_id}`"
                  class="usage-claim-action"
                  :loading="emptyResponseClaimingRowId === row.usage_log_id"
                  :disabled="isLimited"
                  @click="claimEmptyResponseRow(row)"
                >
                  {{ emptyResponseClaimingRowId === row.usage_log_id ? t('usage.emptyResponse.claimingOne') : t('usage.emptyResponse.claimOne') }}
                </PButton>
              </div>

              <div class="usage-claim-metrics">
                <div class="usage-claim-metric">
                  <p class="usage-claim-metric-label">{{ t('usage.emptyResponse.originalCharge') }}</p>
                  <p class="usage-claim-metric-value">{{ formatMoney(row.actual_cost) }}</p>
                </div>
                <div class="usage-claim-metric usage-claim-refund">
                  <p class="usage-claim-metric-label usage-claim-metric-label-refund">{{ t('usage.emptyResponse.refunded') }}</p>
                  <p class="usage-claim-metric-value usage-claim-metric-value-refund">{{ formatMoney(row.refunded_amount) }}</p>
                </div>
                <div class="usage-claim-metric usage-claim-metric-wide">
                  <p class="usage-claim-metric-label">{{ t('usage.emptyResponse.expectedRefund') }}</p>
                  <p class="usage-claim-metric-value">{{ Number.isFinite(row.estimated_refund) ? formatMoney(row.estimated_refund!) : '—' }}</p>
                </div>
              </div>

              <div
                :data-testid="`empty-response-mobile-token-${row.usage_log_id}`"
                class="usage-claim-token-grid"
                :title="t('usage.emptyResponse.tokenDetail', {
                  input: formatTokenCount(row.input_tokens),
                  output: formatTokenCount(row.output_tokens),
                  cache: formatTokenCount(row.cache_tokens),
                  total: formatTokenCount(row.total_tokens),
                })"
              >
                <span class="usage-claim-token">
                  <Icon name="arrowDown" size="sm" class="usage-claim-token-icon" data-tone="input" />
                  <span class="usage-claim-token-label">In</span>
                  <span class="usage-claim-token-value">{{ formatTokenCount(row.input_tokens) }}</span>
                </span>
                <span class="usage-claim-token">
                  <Icon name="arrowUp" size="sm" class="usage-claim-token-icon" data-tone="output" />
                  <span class="usage-claim-token-label">Out</span>
                  <span class="usage-claim-token-value">{{ formatTokenCount(row.output_tokens) }}</span>
                </span>
                <span class="usage-claim-token">
                  <Icon name="database" size="sm" class="usage-claim-token-icon" data-tone="cache" />
                  <span class="usage-claim-token-label">Cache</span>
                  <span class="usage-claim-token-value">{{ formatTokenCount(row.cache_tokens) }}</span>
                </span>
                <span class="usage-claim-token usage-claim-total">
                  <span>{{ t('usage.totalTokens') }}</span>
                  <span class="usage-claim-token-value">{{ formatTokenCount(row.total_tokens) }}</span>
                </span>
              </div>

              <div class="usage-claim-meta-list">
                <div class="usage-claim-meta-row">
                  <span class="usage-claim-meta-label">{{ t('admin.usage.group') }}</span>
                  <span class="usage-claim-meta-value" :title="row.group_name || '-'">{{ row.group_name || '-' }}</span>
                </div>
                <div class="usage-claim-meta-row">
                  <span class="usage-claim-meta-label">{{ t('usage.endpoint') }}</span>
                  <span class="usage-claim-meta-value usage-claim-meta-value-code" :title="row.inbound_endpoint || '-'">{{ row.inbound_endpoint || '-' }}</span>
                </div>
                <div class="usage-claim-meta-row">
                  <span class="usage-claim-meta-label">{{ t('usage.emptyResponse.reason') }}</span>
                  <span class="usage-claim-meta-value" :title="claimReason(row.reason_code)">{{ claimReason(row.reason_code) }}</span>
                </div>
              </div>
            </article>
          </div>

          <div data-testid="empty-response-table-scroll" class="usage-claim-table-scroll hidden lg:block">
          <table data-testid="empty-response-table" class="usage-claim-table w-full min-w-[1280px] table-fixed text-sm">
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
            <thead class="text-xs">
              <tr>
                <th class="usage-claim-cell usage-claim-cell-action">{{ t('common.actions') }}</th>
                <th class="usage-claim-cell usage-claim-cell-time">{{ t('usage.time') }}</th>
                <th class="usage-claim-cell usage-claim-cell-key">{{ t('usage.apiKeyFilter') }}</th>
                <th class="usage-claim-cell usage-claim-cell-model">{{ t('usage.model') }}</th>
                <th class="usage-claim-cell usage-claim-cell-group">{{ t('admin.usage.group') }}</th>
                <th class="usage-claim-cell usage-claim-cell-endpoint">{{ t('usage.endpoint') }}</th>
                <th class="usage-claim-cell usage-claim-cell-tokens">{{ t('usage.emptyResponse.tokens') }}</th>
                <th class="usage-claim-cell usage-claim-cell-money">{{ t('usage.emptyResponse.originalCharge') }}</th>
                <th class="usage-claim-cell usage-claim-cell-money">{{ t('usage.emptyResponse.refunded') }}</th>
                <th class="usage-claim-cell usage-claim-cell-money">{{ t('usage.emptyResponse.expectedRefund') }}</th>
                <th class="usage-claim-cell usage-claim-cell-status">{{ t('usage.emptyResponse.statusLabel') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in emptyResponseRows" :key="row.usage_log_id">
                <td class="usage-claim-cell usage-claim-cell-action">
                  <PButton
                    v-if="canClaimEmptyResponseRow(row)"
                    variant="primary" size="compact"
                    :data-testid="`claim-empty-response-desktop-${row.usage_log_id}`"
                    class="whitespace-nowrap"
                    :loading="emptyResponseClaimingRowId === row.usage_log_id"
                    :disabled="isLimited"
                    @click="claimEmptyResponseRow(row)"
                  >
                    {{ emptyResponseClaimingRowId === row.usage_log_id ? t('usage.emptyResponse.claimingOne') : t('usage.emptyResponse.claimOne') }}
                  </PButton>
                </td>
                <td class="usage-claim-cell usage-claim-cell-time">{{ formatDateTime(row.created_at) }}</td>
                <td class="usage-claim-cell usage-claim-cell-key">
                  <span class="usage-claim-key" :title="row.api_key_name || '-'">{{ row.api_key_name || '-' }}</span>
                </td>
                <td class="usage-claim-cell usage-claim-cell-model">
                  <span :data-testid="`empty-response-model-${row.usage_log_id}`" class="usage-claim-model" :title="row.model">{{ row.model }}</span>
                  <span class="usage-claim-reason" :title="claimReason(row.reason_code)">{{ claimReason(row.reason_code) }}</span>
                </td>
                <td class="usage-claim-cell usage-claim-cell-group">
                  <span
                    v-if="row.group_name"
                    class="usage-claim-group inline-flex max-w-full items-center truncate px-2 py-0.5 text-xs font-medium"
                    :title="row.group_name"
                  >
                    {{ row.group_name }}
                  </span>
                  <span v-else class="usage-claim-empty">-</span>
                </td>
                <td class="usage-claim-cell usage-claim-cell-endpoint">
                  <span class="usage-claim-endpoint" :title="row.inbound_endpoint || '-'">{{ row.inbound_endpoint || '-' }}</span>
                </td>
                <td
                  :data-testid="`empty-response-token-${row.usage_log_id}`"
                  class="usage-claim-cell usage-claim-cell-tokens"
                  :title="t('usage.emptyResponse.tokenDetail', {
                    input: formatTokenCount(row.input_tokens),
                    output: formatTokenCount(row.output_tokens),
                    cache: formatTokenCount(row.cache_tokens),
                    total: formatTokenCount(row.total_tokens),
                  })"
                >
                  <div class="usage-claim-token-grid usage-claim-token-grid-desktop">
                    <span class="usage-claim-token">
                      <Icon name="arrowDown" size="sm" class="usage-claim-token-icon" data-tone="input" />
                      <span class="usage-claim-token-value">{{ formatTokenCount(row.input_tokens) }}</span>
                    </span>
                    <span class="usage-claim-token">
                      <Icon name="arrowUp" size="sm" class="usage-claim-token-icon" data-tone="output" />
                      <span class="usage-claim-token-value">{{ formatTokenCount(row.output_tokens) }}</span>
                    </span>
                    <span class="usage-claim-token">
                      <Icon name="database" size="sm" class="usage-claim-token-icon" data-tone="cache" />
                      <span class="usage-claim-token-value">{{ formatTokenCount(row.cache_tokens) }}</span>
                    </span>
                    <span class="usage-claim-token usage-claim-total">
                      <span class="usage-claim-token-label">{{ t('usage.totalTokens') }}</span>
                      <span class="usage-claim-token-value">{{ formatTokenCount(row.total_tokens) }}</span>
                    </span>
                  </div>
                </td>
                <td class="usage-claim-cell usage-claim-cell-money"><span class="usage-claim-money">{{ formatMoney(row.actual_cost) }}</span></td>
                <td class="usage-claim-cell usage-claim-cell-money"><span class="usage-claim-money usage-claim-money-refund">{{ formatMoney(row.refunded_amount) }}</span></td>
                <td class="usage-claim-cell usage-claim-cell-money"><span class="usage-claim-money">{{ Number.isFinite(row.estimated_refund) ? formatMoney(row.estimated_refund!) : '—' }}</span></td>
                <td class="usage-claim-cell usage-claim-cell-status">
                  <span class="usage-claim-status whitespace-nowrap">
                    {{ t(`usage.emptyResponse.status.${row.status}`) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
          </div>

          <Pagination
            v-if="emptyResponsePagination.total > 0"
            variant="compact" passion compact-mobile
            class="p-3"
            :page="emptyResponsePagination.page"
            :total="emptyResponsePagination.total"
            :page-size="emptyResponsePagination.page_size"
            @update:page="handleEmptyResponsePageChange"
            @update:pageSize="handleEmptyResponsePageSizeChange"
          />
        </div>
      </div>
      </div>

      <div v-else-if="activeTab === 'errors' && errorViewEnabled" class="usage-results-panel">
        <UserErrorRequestsTable
          class="workspace-records"
          passion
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
      </div>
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
import '@/styles/usage-records.css'
import { PButton, PCombobox, PEmptyState, PErrorState, PFilterPanel, PIcon, PIconButton, PPageHeader, PSelect, PSpinner } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { keysAPI, usageAPI, userGroupsAPI } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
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

type UsageSelectOption = { value: string | number | boolean | null; label: string; disabled?: boolean }

const { t, te } = useI18n()
const claimReason = (reason: string) => {
  const key = `usage.emptyResponse.reasonCode.${reason}`
  return reason && te(key) ? t(key) : '-'
}
const appStore = useAppStore()
const route = useRoute()
const appearance = usePassionAppearance()
const activeFilterCount = computed(() => activeTab.value === 'errors'
  ? Object.values(errorFilter.value).filter(value => value !== null && value !== '' && value !== undefined).length
  : [filters.value.api_key_id, filters.value.model, filters.value.group_id, filters.value.request_type, filters.value.native_compaction_v2, filters.value.billing_type, filters.value.billing_mode].filter(value => value !== null && value !== '' && value !== undefined).length)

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

type UsageFilterSelectValue = string | number
type UsageFilterOption = { value: UsageFilterSelectValue; label: string; disabled?: boolean }
const allFilterValue = '\u0000passion-all'
const trueFilterValue = '\u0000passion-true'
const falseFilterValue = '\u0000passion-false'

const encodeFilterValue = (value: UsageSelectOption['value'] | undefined): UsageFilterSelectValue => {
  if (value == null) return allFilterValue
  if (typeof value === 'boolean') return value ? trueFilterValue : falseFilterValue
  return value
}

const decodeFilterValue = (value: UsageFilterSelectValue): string | number | boolean | null => {
  if (value === allFilterValue) return null
  if (value === trueFilterValue) return true
  if (value === falseFilterValue) return false
  return value
}

const toPassionOptions = (options: readonly UsageSelectOption[]): UsageFilterOption[] => options.map(option => ({
  value: encodeFilterValue(option.value),
  label: option.label,
  disabled: option.disabled,
}))

const errorKeyOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('usage.errors.allKeys') },
  ...apiKeys.value.map((k) => ({ value: k.id, label: k.name })),
])
const passionErrorKeyOptions = computed(() => toPassionOptions(errorKeyOptions.value))
const errorKeySelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(errorFilter.value.api_key_id),
  set: value => {
    const decoded = decodeFilterValue(value)
    errorFilter.value.api_key_id = decoded === null ? null : Number(decoded)
  },
})

// 模型候选取自当前已加载错误中出现过的模型；creatable 允许输入任意片段做后端模糊。
const errorModelOptions = computed<Array<{ value: string; label: string }>>(() => {
  const seen = new Set<string>()
  const opts: Array<{ value: string; label: string }> = []
  for (const r of errorRows.value) {
    if (r.model && !seen.has(r.model)) {
      seen.add(r.model)
      opts.push({ value: r.model, label: r.model })
    }
  }
  return opts
})
const errorModelSelectQuery = ref('')

const errorCategoryCodes = ['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber']

const errorCategoryOptions = computed<UsageSelectOption[]>(() => [
  { value: '', label: t('usage.errors.allCategories') },
  ...errorCategoryCodes.map((c) => ({ value: c, label: t('usage.errors.categories.' + c) })),
])
const passionErrorCategoryOptions = computed(() => toPassionOptions(errorCategoryOptions.value))

// 状态码候选用固定常用列表(与管理端 UsageFilters 共用常量),不受当前页数据限制:
// 后端 status_code 过滤对全量生效,若只列当前页出现过的码,用户就选不到仅在后续页的码。
const errorStatusOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('usage.errors.allStatuses') },
  ...COMMON_ERROR_STATUS_CODES.map((c) => ({ value: c, label: String(c) })),
])
const passionErrorStatusOptions = computed(() => toPassionOptions(errorStatusOptions.value))
const errorStatusSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(errorFilter.value.status_code),
  set: value => {
    const decoded = decodeFilterValue(value)
    errorFilter.value.status_code = decoded === null ? null : Number(decoded)
  },
})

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
const activeResultsLabel = computed(() => {
  if (activeTab.value === 'errors') return t('usage.tabs.errors')
  if (activeTab.value === 'emptyResponses') return t('usage.tabs.emptyResponses')
  return t('usage.tabs.usage')
})
const activeResultsTotal = computed(() => {
  if (recordFailure.value) return 0
  if (activeTab.value === 'errors') return errorTotal.value
  if (activeTab.value === 'emptyResponses') return emptyResponsePagination.total
  return pagination.total
})
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc',
})

const granularityOptions = computed<UsageSelectOption[]>(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') },
])
const passionGranularityOptions = computed(() => toPassionOptions(granularityOptions.value))
const requestTypeOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'ws_v2', label: t('usage.ws') },
  { value: 'live', label: t('usage.live') },
  { value: 'stream', label: t('usage.stream') },
  { value: 'sync', label: t('usage.sync') },
])
const passionRequestTypeOptions = computed(() => toPassionOptions(requestTypeOptions.value))
const requestTypeSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.request_type),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.request_type = decoded === null ? undefined : decoded as UsageQueryParams['request_type']
  },
})
const compactionOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('usage.allCompactionTypes') },
  { value: true, label: t('usage.compactionOnly') },
])
const passionCompactionOptions = computed(() => toPassionOptions(compactionOptions.value))
const compactionSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.native_compaction_v2),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.native_compaction_v2 = decoded === null ? null : Boolean(decoded)
  },
})
// 订阅功能关闭后只剩余额计费，「计费类型」筛选（余额/订阅）失去意义，整块隐藏。
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))
const billingTypeOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingTypes') },
  { value: 0, label: t('admin.usage.billingTypeBalance') },
  { value: 1, label: t('admin.usage.billingTypeSubscription') },
])
const passionBillingTypeOptions = computed(() => toPassionOptions(billingTypeOptions.value))
const billingTypeSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.billing_type),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.billing_type = decoded === null ? null : Number(decoded)
  },
})
const billingModeOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingModes') },
  { value: 'token', label: t('admin.usage.billingModeToken') },
  { value: 'per_request', label: t('admin.usage.billingModePerRequest') },
  { value: 'image', label: t('admin.usage.billingModeImage') },
  { value: 'video', label: t('admin.usage.billingModeVideo') },
])
const passionBillingModeOptions = computed(() => toPassionOptions(billingModeOptions.value))
const billingModeSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.billing_mode),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.billing_mode = decoded === null ? null : String(decoded)
  },
})

const apiKeys = ref<ApiKey[]>([])
const groups = ref<Group[]>([])
const modelOptionValues = ref<string[]>([])

const apiKeyOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('usage.allApiKeys') },
  ...apiKeys.value.map((key) => ({ value: key.id, label: key.name })),
])
const passionApiKeyOptions = computed(() => toPassionOptions(apiKeyOptions.value))
const apiKeySelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.api_key_id),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.api_key_id = decoded === null ? undefined : Number(decoded)
  },
})
const groupOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('admin.usage.allGroups') },
  ...groups.value.map((group) => ({ value: group.id, label: group.name })),
])
const passionGroupOptions = computed(() => toPassionOptions(groupOptions.value))
const groupSelectQuery = ref('')
const groupSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.group_id),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.group_id = decoded === null ? undefined : Number(decoded)
  },
})
const modelOptions = computed<UsageSelectOption[]>(() => [
  { value: null, label: t('admin.usage.allModels') },
  ...modelOptionValues.value.map((model) => ({ value: model, label: model })),
])
const passionModelOptions = computed(() => toPassionOptions(modelOptions.value))
const modelSelectQuery = ref('')
const modelSelectValue = computed<UsageFilterSelectValue>({
  get: () => encodeFilterValue(filters.value.model),
  set: value => {
    const decoded = decodeFilterValue(value)
    filters.value.model = decoded === null ? undefined : String(decoded)
  },
})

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

// The usage endpoints share one per-user rate limit, including the three analytics requests.
const retrySeconds = ref(0)
const isLimited = computed(() => retrySeconds.value > 0)
const retryMessage = computed(() => t('usage.retryAfter', { seconds: retrySeconds.value }))
let retryAt = 0
const cooldown = useIntervalFn(() => {
  retrySeconds.value = Math.max(0, Math.ceil((retryAt - Date.now()) / 1000))
  if (!retrySeconds.value) cooldown.pause()
}, 1000, { immediate: false })

const handleRateLimit = (error: unknown) => {
  const failure = error as { status?: number; retry_after_seconds?: number } | null
  if (failure?.status !== 429) return false
  const seconds = Math.max(1, Math.ceil(failure.retry_after_seconds ?? 60))
  retryAt = Math.max(retryAt, Date.now() + seconds * 1000)
  retrySeconds.value = Math.ceil((retryAt - Date.now()) / 1000)
  cooldown.resume()
  return true
}

// A pending, empty or failed list is not an invitation to fetch it again on tab change.
const requestedTabs = new Set<UsageTab>()
const recordFailures = reactive({ usage: false, errors: false, emptyResponses: false })
const beginListRequest = (tab: UsageTab) => {
  requestedTabs.add(tab)
  recordFailures[tab] = isLimited.value
  return !isLimited.value
}
const recordFailure = computed(() => {
  if (!recordFailures[activeTab.value]) return null
  if (activeTab.value === 'errors') return { title: t('usage.errors.failedToLoad'), retry: loadErrors }
  if (activeTab.value === 'emptyResponses') return { title: t('usage.emptyResponse.bulk.loadFailed'), retry: loadEmptyResponses }
  return { title: t('usage.failedToLoad'), retry: loadLogs }
})

function onColumnFocusOut(event: FocusEvent) {
  if (event.relatedTarget instanceof Node && !columnDropdownRef.value?.contains(event.relatedTarget)) {
    showColumnDropdown.value = false
  }
}

const loadLogs = async () => {
  abortController?.abort()
  if (!beginListRequest('usage')) return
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
      if (!controller.signal.aborted) {
        handleRateLimit(error)
        recordFailures.usage = true
      }
    }
  } finally {
    if (abortController === controller) loading.value = false
  }
}

let emptyResponseReqSeq = 0
const loadEmptyResponses = async () => {
  const seq = ++emptyResponseReqSeq
  if (!beginListRequest('emptyResponses')) {
    emptyResponseLoading.value = false
    return
  }
  emptyResponseLoading.value = true
  try {
    const res = await usageAPI.listRecentEmptyResponses({
      page: emptyResponsePagination.page,
      page_size: emptyResponsePagination.page_size,
    })
    if (seq !== emptyResponseReqSeq) return
    emptyResponseRows.value = res.items
    emptyResponsePagination.total = res.total
    emptyResponsePagination.page = res.page
    emptyResponsePagination.page_size = res.page_size
  } catch (error) {
    if (seq !== emptyResponseReqSeq) return
    if (!handleRateLimit(error)) console.error('[UsageView] loadEmptyResponses failed:', error)
    recordFailures.emptyResponses = true
  } finally {
    if (seq === emptyResponseReqSeq) emptyResponseLoading.value = false
  }
}

const canClaimEmptyResponseRow = (row: EmptyResponseRecord) =>
  row.status === 'claimable' && emptyResponseDailyRemaining.value !== 0
    && Number.isFinite(row.estimated_refund) && row.estimated_refund! > 0

const handleClaimError = (error: unknown, row?: EmptyResponseRecord) => {
  const failure = error as { reason?: string; code?: string } | null
  const dailyLimit = 'EMPTY_RESPONSE_CLAIM_DAILY_LIMIT_EXCEEDED'
  if (failure?.reason === dailyLimit || failure?.code === dailyLimit) {
    if (row) {
      row.status = 'daily_limited'
      row.reason_code = 'daily_limit_manual_review'
    }
    emptyResponseDailyRemaining.value = 0
    appStore.showWarning(t('usage.emptyResponse.dailyLimitReached'))
  } else if (handleRateLimit(error)) {
    appStore.showWarning(retryMessage.value)
  } else {
    appStore.showError(t('usage.emptyResponse.submitFailed'))
  }
}

const claimEmptyResponseRow = async (row: EmptyResponseRecord) => {
  if (isLimited.value || !canClaimEmptyResponseRow(row) || emptyResponseClaimingRowId.value !== null) return
  emptyResponseClaimingRowId.value = row.usage_log_id
  try {
    const claim = await usageAPI.submitEmptyResponseClaim(row.usage_log_id, { reason: '' })
    row.claim_id = claim.id
    row.status = claim.status
    row.reason_code = claim.reason_code
    row.refunded_amount = claim.refunded_amount
    row.estimated_refund = claim.estimated_refund
    requestedTabs.delete('usage')
    if (emptyResponseDailyRemaining.value !== null) {
      emptyResponseDailyRemaining.value = Math.max(0, emptyResponseDailyRemaining.value - 1)
    }
    appStore.showSuccess(t('usage.emptyResponse.singleClaimSuccess'))
  } catch (error) {
    handleClaimError(error, row)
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
  if (isLimited.value) {
    appStore.showWarning(retryMessage.value)
    return
  }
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
    requestedTabs.delete('emptyResponses')
    appStore.showSuccess(t('usage.emptyResponse.submitSuccess'))
  } catch (error) {
    handleClaimError(error)
  } finally {
    claimSubmitting.value = false
  }
}

const loadStats = async () => {
  if (isLimited.value) return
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
    if (!handleRateLimit(error)) console.error('Failed to load usage stats:', error)
    inboundEndpointStats.value = []
    upstreamEndpointStats.value = []
    endpointPathStats.value = []
  } finally {
    if (seq === statsReqSeq) endpointStatsLoading.value = false
  }
}

const modelsFailed = ref(false)
const chartsFailed = ref(false)
const analyticsRequested = ref(false)
const usageAnalyticsEmpty = computed(() => {
  if (!analyticsRequested.value || !usageStats.value) return false
  // Summary metrics can exist even when the chart endpoints return no
  // buckets. In that case, rendering four empty chart shells consumes most
  // of the first viewport and pushes the records below the fold.
  const hasChartData = Boolean(
    requestedModelStats.value.length || groupStats.value.length ||
    inboundEndpointStats.value.length || upstreamEndpointStats.value.length ||
    endpointPathStats.value.length || trendData.value.length,
  )

  return !hasChartData && !endpointStatsLoading.value && !modelStatsLoading.value &&
    !chartsLoading.value && !modelsFailed.value && !chartsFailed.value
})

let modelsRequested = false
const onModelPickerOpen = (open: boolean) => {
  if (open && !modelsRequested) void loadModelStats()
}

const loadModelStats = async () => {
  if (isLimited.value) return
  modelsRequested = true
  modelsFailed.value = false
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
    modelsFailed.value = true
    if (!handleRateLimit(error)) console.error('Failed to load model stats:', error)
    requestedModelStats.value = []
  } finally {
    if (seq === modelStatsReqSeq) modelStatsLoading.value = false
  }
}

const loadChartData = async () => {
  if (isLimited.value) return
  chartsFailed.value = false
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
    chartsFailed.value = true
    if (!handleRateLimit(error)) console.error('Failed to load chart data:', error)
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

const ensureAnalytics = () => {
  if (!usageAnalyticsExpanded.value || analyticsRequested.value || isLimited.value) return
  analyticsRequested.value = true
  void loadStats()
  if (!modelsRequested) void loadModelStats()
  void loadChartData()
}

const retryStats = () => analyticsRequested.value ? loadStats() : ensureAnalytics()

const invalidateAnalytics = () => {
  analyticsRequested.value = false
  modelsRequested = false
  ++statsReqSeq
  ++modelStatsReqSeq
  ++chartReqSeq
  endpointStatsLoading.value = false
  modelStatsLoading.value = false
  chartsLoading.value = false
  modelsFailed.value = false
  chartsFailed.value = false
  usageStats.value = null
  requestedModelStats.value = []
  inboundEndpointStats.value = []
  groupStats.value = []
  trendData.value = []
}

const loadActiveList = () => {
  if (activeTab.value === 'errors') return loadErrors()
  if (activeTab.value === 'emptyResponses') return loadEmptyResponses()
  return loadLogs()
}

const selectTab = (tab: UsageTab) => {
  activeTab.value = tab
  if (!requestedTabs.has(tab)) void loadActiveList()
}

const applyFilters = () => {
  reloadFilteredData(false)
}

const reloadFilteredData = (resetErrors: boolean) => {
  pagination.page = 1
  pagination.total = 0
  usageLogs.value = []
  abortController?.abort()
  requestedTabs.delete('usage')
  if (resetErrors) {
    ++errorReqSeq
    errorLoading.value = false
    errorRows.value = []
    errorTotal.value = 0
    errorPage.value = 1
    requestedTabs.delete('errors')
  }
  // Empty responses always cover the last seven days, independently of the date picker.
  if (activeTab.value !== 'emptyResponses') void loadActiveList()
  invalidateAnalytics()
  ensureAnalytics()
}

const refreshData = () => {
  if (isLimited.value || currentPrimaryLoading.value) return
  void loadActiveList()
  if (activeTab.value !== 'usage') return
  invalidateAnalytics()
  ensureAnalytics()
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
  if (activeTab.value === 'errors') {
    errorFilter.value = { model: '', category: '', api_key_id: null, status_code: null }
  }
  reloadFilteredData(true)
}

const onDateRangeChange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  startDate.value = range.startDate
  endDate.value = range.endDate
  filters.value.start_date = range.startDate
  filters.value.end_date = range.endDate
  granularity.value = getGranularityForRange(range.startDate, range.endDate)
  reloadFilteredData(true)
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
  { key: 'model', label: t('usage.model'), sortable: true, class: 'usage-model-cell' },
  { key: 'api_key', label: t('usage.apiKeyFilter'), sortable: false, class: 'usage-key-cell' },
  { key: 'group', label: t('admin.usage.group'), sortable: false, class: 'usage-group-cell' },
  { key: 'tokens', label: t('usage.billedTokens'), sortable: false, align: 'end', class: 'usage-tokens-cell' },
  { key: 'cost', label: t('usage.cost'), sortable: false, align: 'end', class: 'usage-cost-cell' },
  { key: 'created_at', label: t('usage.time'), sortable: true },
  { key: 'latency', label: t('usage.latency'), sortable: false },
  { key: 'stream', label: t('usage.type'), sortable: false },
  { key: 'billing_mode', label: t('admin.usage.billingMode'), sortable: false },
  { key: 'reasoning_effort', label: t('usage.reasoningEffort'), sortable: false },
  { key: 'endpoint', label: t('usage.endpoint'), sortable: false },
  { key: 'ip_address', label: 'IP', sortable: false },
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


const loadErrors = async () => {
  const seq = ++errorReqSeq
  if (!beginListRequest('errors')) {
    errorLoading.value = false
    return
  }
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
    if (!handleRateLimit(error)) console.error('[UsageView] loadErrors failed:', error)
    recordFailures.errors = true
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


const toggleUsageAnalytics = () => {
  usageAnalyticsExpanded.value = !usageAnalyticsExpanded.value
  ensureAnalytics()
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
  ++emptyResponseReqSeq
  ++statsReqSeq
  ++modelStatsReqSeq
  ++chartReqSeq
  abortController?.abort()
  document.removeEventListener('click', handleColumnClickOutside)
})

watch(endpointDistributionSource, () => {
  // Endpoint source switching is handled by the chart component using already loaded stats.
})
</script>
