<template>
  <AppLayout>
    <AccountModelPricingDialog v-if="authStore.isAdmin" />
    <div class="admin-workbench-page accounts-admin-page w-full min-w-0 space-y-6">
      <TablePageLayout>
      <template #header>
        <PPageHeader :title="t('admin.accounts.title')" />
      </template>
      <template #filters>
        <PListToolbar v-model:filters-open="filtersOpen" class="accounts-toolbar" :active-filters="activeFilterCount" :filter-label="t('common.filter')">
          <template #search>
            <PSearchInput
              v-model="params.search"
              :label="t('admin.accounts.searchAccounts')"
              :clear-label="t('common.clear')"
              :placeholder="t('admin.accounts.searchAccounts')"
              @search="debouncedReload"
            />
          </template>
          <template #actions>
            <AccountTableActions
              :loading="loading"
              @refresh="handleManualRefresh"
              @create="showCreate = true"
            >
              <template #after>
              <button v-if="authStore.isAdmin" type="button" class="p-button p-icon-button account-toolbar-action" data-variant="secondary" :title="t('admin.accounts.clientModels.title')" :aria-label="t('admin.accounts.clientModels.title')" @click="openClientModels()">
                <Icon name="eye" size="sm" />
                <span class="hidden xl:inline">{{ t('admin.accounts.clientModels.title') }}</span>
              </button>
              <!-- Auto Refresh Dropdown -->
              <div class="relative" ref="autoRefreshDropdownRef">
                <button
                  ref="autoRefreshTriggerRef"
                  @click="toggleAutoRefreshDropdown"
                  type="button" class="p-button p-icon-button account-toolbar-action" data-variant="secondary"
                  :title="t('admin.accounts.autoRefresh')"
                  :aria-label="t('admin.accounts.autoRefresh')"
                  :aria-expanded="showAutoRefreshDropdown"
                >
                  <Icon name="clock" size="sm" :class="{ 'text-primary-500': autoRefreshEnabled }" />
                  <span class="hidden xl:inline">
                    {{
                      autoRefreshEnabled
                        ? t('admin.accounts.autoRefreshCountdown', { seconds: autoRefreshCountdown })
                        : t('admin.accounts.autoRefresh')
                    }}
                  </span>
                </button>
                <Teleport to="body">
                <div
                  v-if="showAutoRefreshDropdown"
                  ref="autoRefreshMenuRef"
                  class="admin-action-menu fixed z-[9999] origin-top-right overflow-y-auto"
                  :style="autoRefreshDropdownStyle"
                  data-test="auto-refresh-menu"
                >
                    <button
                      @click="setAutoRefreshEnabled(!autoRefreshEnabled)"
                      class="admin-action-menu-item justify-between"
                    >
                      <span>{{ t('admin.accounts.enableAutoRefresh') }}</span>
                      <Icon v-if="autoRefreshEnabled" name="check" size="sm" class="text-primary-500" />
                    </button>
                    <div class="admin-action-menu-divider"></div>
                    <button
                      v-for="sec in autoRefreshIntervals"
                      :key="sec"
                      @click="setAutoRefreshInterval(sec)"
                      class="admin-action-menu-item justify-between"
                    >
                      <span>{{ autoRefreshIntervalLabel(sec) }}</span>
                      <Icon v-if="autoRefreshIntervalSeconds === sec" name="check" size="sm" class="text-primary-500" />
                    </button>
                </div>
                </Teleport>
              </div>

              <!-- More Tools Dropdown -->
              <div class="relative" ref="accountToolsDropdownRef">
                <button
                  ref="accountToolsTriggerRef"
                  @click="toggleAccountToolsDropdown"
                  type="button" class="p-button p-icon-button account-toolbar-action" data-variant="secondary"
                  :title="t('admin.accounts.moreActions')"
                  :aria-label="t('admin.accounts.moreActions')"
                  :aria-expanded="showAccountToolsDropdown"
                >
                  <Icon name="more" size="sm" />
                  <span class="hidden xl:inline">{{ t('admin.accounts.moreActions') }}</span>
                  <Icon name="chevronDown" size="xs" class="hidden xl:inline" />
                </button>
                <Teleport to="body">
                  <div
                    v-if="showAccountToolsDropdown"
                    class="admin-action-menu fixed z-[9999] origin-top-right overflow-hidden"
                    :style="accountToolsDropdownStyle"
                    @click.stop
                  >
                    <div class="overflow-y-auto p-2" :style="{ maxHeight: `${accountToolsDropdownPosition.maxHeight}px` }">
                      <div class="px-2 py-2">
                        <div class="text-xs font-semibold uppercase tracking-wide text-slate-400 dark:text-slate-500">
                          {{ t('admin.accounts.dataActions') }}
                        </div>
                      </div>
                      <button class="account-tools-menu-item" @click="openSyncFromCrs">
                        <span class="account-tools-menu-icon bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-300">
                          <Icon name="sync" size="sm" />
                        </span>
                        <span class="flex-1 text-left">{{ t('admin.accounts.syncFromCrs') }}</span>
                      </button>
                      <button class="account-tools-menu-item" @click="openImportData">
                        <span class="account-tools-menu-icon bg-cyan-50 text-cyan-600 dark:bg-cyan-900/30 dark:text-cyan-300">
                          <Icon name="upload" size="sm" />
                        </span>
                        <span class="flex-1 text-left">{{ t('admin.accounts.dataImport') }}</span>
                      </button>
                      <button class="account-tools-menu-item" @click="openExportDataDialogFromMenu">
                        <span class="account-tools-menu-icon bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-200">
                          <Icon name="download" size="sm" />
                        </span>
                        <span class="flex-1 text-left">
                          {{ selIds.length ? t('admin.accounts.dataExportSelected') : t('admin.accounts.dataExport') }}
                        </span>
                        <span
                          v-if="selIds.length"
                          class="rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                        >
                          {{ t('admin.accounts.selectedCount', { count: selIds.length }) }}
                        </span>
                      </button>

                      <div class="admin-action-menu-divider"></div>
                      <div class="px-2 py-2">
                        <div class="text-xs font-semibold uppercase tracking-wide text-slate-400 dark:text-slate-500">
                          {{ t('admin.accounts.toolActions') }}
                        </div>
                      </div>
                      <button class="account-tools-menu-item" @click="openErrorPassthrough">
                        <span class="account-tools-menu-icon bg-amber-50 text-amber-600 dark:bg-amber-900/30 dark:text-amber-300">
                          <Icon name="shield" size="sm" />
                        </span>
                        <span class="flex-1 text-left">{{ t('admin.errorPassthrough.title') }}</span>
                      </button>
                      <button class="account-tools-menu-item" @click="openTLSFingerprintProfiles">
                        <span class="account-tools-menu-icon bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-200">
                          <Icon name="lock" size="sm" />
                        </span>
                        <span class="flex-1 text-left">{{ t('admin.tlsFingerprintProfiles.title') }}</span>
                      </button>

                      <div class="admin-action-menu-divider"></div>
                      <div class="px-2 py-2">
                        <div class="flex items-center justify-between gap-3">
                          <span class="text-xs font-semibold uppercase tracking-wide text-slate-400 dark:text-slate-500">
                            {{ t('admin.accounts.viewColumns') }}
                          </span>
                          <Icon name="grid" size="sm" class="text-slate-400" />
                        </div>
                      </div>
                      <div class="grid grid-cols-1 gap-1">
                        <button
                          v-for="col in toggleableColumns"
                          :key="col.key"
                          @click="toggleColumn(col.key)"
                          class="admin-action-menu-item justify-between"
                        >
                          <span class="truncate">{{ col.label }}</span>
                          <Icon v-if="isColumnVisible(col.key)" name="check" size="sm" class="text-primary-500" />
                        </button>
                      </div>
                    </div>
                  </div>
                </Teleport>
              </div>
              </template>
            </AccountTableActions>
          </template>
          <template #filters>
            <AccountTableFilters
              :filters="params"
              :groups="groups"
              @update:filters="(newFilters) => Object.assign(params, newFilters)"
              @change="debouncedReload"
            />
          </template>
          <template #secondary>
            <div class="account-mobile-sort">
              <span>{{ t('admin.users.sortBy') }}</span>
              <div class="account-mobile-sort-menu-wrap">
                <button
                  type="button"
                  class="account-mobile-sort-trigger"
                  :aria-label="t('admin.users.sortBy')"
                  :aria-expanded="showMobileSortMenu"
                  @click="showMobileSortMenu = !showMobileSortMenu"
                >
                  {{ mobileSortLabel }}
                  <Icon name="chevronDown" size="sm" />
                </button>
                <div v-if="showMobileSortMenu" class="dropdown account-mobile-sort-menu">
                  <button
                    v-for="column in mobileSortableColumns"
                    :key="column.key"
                    type="button"
                    class="dropdown-item justify-between"
                    :class="{ 'text-primary-600 dark:text-primary-300': column.key === sortState.sort_by }"
                    @click="handleMobileSortOption(column.key)"
                  >
                    <span>{{ column.label }}</span>
                    <span v-if="column.key === sortState.sort_by">{{ sortState.sort_order === 'asc' ? '↑' : '↓' }}</span>
                  </button>
                </div>
              </div>
            </div>
          </template>
        </PListToolbar>
        <AccountBulkActionsBar
          class="account-bulk-bar"
          :can-accept="authStore.isAdmin"
          @acceptance="openAcceptance(selIds)"
          :selected-ids="selIds"
          :total-results="pagination.total"
          :selecting-all="selectingAllResults"
          :all-results-selected="allResultsSelected"
          @delete="handleBulkDelete"
          @reset-status="handleBulkResetStatus"
          @refresh-token="handleBulkRefreshToken"
          @probe-upstream-billing="handleBulkProbeUpstreamBilling"
          @edit-selected="openBulkEditSelected"
          @edit-filtered="openBulkEditFiltered"
          @clear="clearSelection"
          @select-page="selectPage"
          @select-all-results="handleSelectAllResults"
          @toggle-schedulable="handleBulkToggleSchedulable"
        />
        <div
          v-if="hasPendingListSync"
          class="mt-2 flex items-center justify-between rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:border-amber-700/40 dark:bg-amber-900/20 dark:text-amber-200"
        >
          <span>{{ t('admin.accounts.listPendingSyncHint') }}</span>
          <button
            class="btn btn-secondary px-2 py-1 text-xs"
            @click="syncPendingListChanges"
          >
            {{ t('admin.accounts.listPendingSyncAction') }}
          </button>
        </div>
      </template>
      <template #table>
        <div ref="accountTableRef" class="flex min-h-0 w-full min-w-0 flex-1 flex-col overflow-hidden" :aria-busy="loading" :inert="loading && accounts.length > 0">
        <PDataTable
          ref="dataTableRef"
          :columns="passionColumns"
          :rows="accounts"
          :data="accounts"
          row-key="id"
          :caption="t('admin.accounts.title')"
          mobile-layout="records"
          :mobile-details-open="true"
          mobile-leading="platform_type"
          mobile-subtitle="id"
          mobile-selection="select"
          :desktop-breakpoint="1024"
          :loading="loading && accounts.length === 0"
          :sort="{ key: sortState.sort_by, direction: sortState.sort_order }"
          @update:sort="handleAccountSort"
          :estimate-row-height="156"
          :overscan="5"
          :virtualize-threshold="50"
        >
          <template #header-select>
            <label class="account-select-target"><input
              type="checkbox"
              class="h-4 w-4 cursor-pointer rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="allVisibleSelected"
              :aria-label="t('common.selectAll')"
              @click.stop
              @change="toggleSelectAllVisible($event)"
            /></label>
          </template>
          <template #cell-select="{ row }">
            <label class="account-select-target"><input
              type="checkbox"
              :checked="isSelected(row.id)"
              :aria-label="`${t('common.selectOption')} ${row.name}`"
              data-test="account-select-row"
              @click.stop
              @change="toggleSel(row.id)"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            /></label>
          </template>
          <template #cell-id="{ value }">
            <span class="font-mono text-xs text-gray-500 dark:text-gray-400">#{{ value }}</span>
          </template>
          <template #cell-name="{ row, value }">
            <div class="account-identity flex flex-col">
              <div class="flex items-center gap-1">
                <HelpTooltip
                  v-if="accountHomepageUrl(row)"
                  :content="accountHomepageUrl(row)"
                  width-class="w-max max-w-sm break-all"
                  class="account-name-tooltip"
                >
                  <template #trigger>
                    <a
                      :href="accountHomepageUrl(row)"
                      :title="value"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="account-name border-b border-dotted border-gray-300 font-medium text-gray-900 dark:border-gray-600 dark:text-white"
                    >
                      {{ value }}
                    </a>
                  </template>
                </HelpTooltip>
                <span v-else :title="value" class="account-name font-medium text-gray-900 dark:text-white">{{ value }}</span>
                <button
                  v-if="row.type === 'apikey' || (row.platform === 'antigravity' && row.type === 'upstream')"
                  type="button"
                  class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-blue-600 hover:bg-blue-50 disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
                  :title="t('admin.accounts.upstreamBilling.saveGroup')"
                  :aria-label="t('admin.accounts.upstreamBilling.saveGroup')"
                  :disabled="syncingUpstreamGroup.has(row.id)"
                  @click.stop="syncUpstreamGroup(row)"
                >
                  <Icon name="refresh" size="xs" :class="{ 'animate-spin': syncingUpstreamGroup.has(row.id) }" />
                </button>
              </div>
              <span
                v-if="accountDisplayEmail(row)"
                class="text-xs text-gray-500 dark:text-gray-400 truncate max-w-[200px]"
                :title="accountDisplayEmail(row) + (row.parent_chatgpt_account_id ? ' · ' + row.parent_chatgpt_account_id : '')"
              >
                {{ accountDisplayEmail(row) }}
              </span>
            </div>
          </template>
          <template #cell-notes="{ value }">
            <span v-if="value" :title="value" class="block max-w-xs truncate text-sm text-gray-600 dark:text-gray-300">{{ value }}</span>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-platform_type="{ row, mobile }">
            <div class="flex min-w-0 flex-col gap-1">
              <div class="flex flex-wrap items-center gap-1">
                <PlatformTypeBadge :platform="row.platform" :type="row.type"
                  :auth-mode="getOpenAIAuthMode(row)"
                  :plan-type="getAccountPlanType(row)"
                  :privacy-mode="row.extra?.privacy_mode || row.parent_privacy_mode"
                  :subscription-expires-at="row.credentials?.subscription_expires_at || row.parent_subscription_expires_at" />
                <span
                  v-if="getAntigravityTierLabel(row)"
                  :class="['inline-block rounded px-1.5 py-0.5 text-[10px] font-medium', getAntigravityTierClass(row)]"
                >
                  {{ getAntigravityTierLabel(row) }}
                </span>
                <span v-if="mobile" class="account-mobile-id">#{{ row.id }}</span>
              </div>
              <div
                v-if="getOpenAICompactMeta(row)"
                :class="[
                  'inline-flex items-center gap-1.5 pl-0.5 text-[11px] font-medium leading-4',
                  getOpenAICompactMeta(row)?.className
                ]"
                :title="getOpenAICompactTitle(row)"
              >
                <span :class="['h-1.5 w-1.5 rounded-full', getOpenAICompactMeta(row)?.dotClass]" />
                <span>{{ getOpenAICompactMeta(row)?.label }}</span>
              </div>
            </div>
          </template>
          <template #cell-capacity="{ row, mobile }">
            <AccountCapacityCell :account="row" :mobile="mobile" :class="{ 'account-mobile-capacity': mobile }" />
          </template>
          <template #cell-status="{ row }">
            <div class="flex items-center gap-1.5">
              <AccountStatusIndicator :account="row" @show-temp-unsched="handleShowTempUnsched" />
            </div>
          </template>
          <template #cell-schedulable="{ row }">
            <PSwitch :model-value="row.schedulable" :loading="togglingSchedulable === row.id"
              class="account-schedule-switch"
              :label="row.schedulable ? t('admin.accounts.schedulableEnabled') : t('admin.accounts.schedulableDisabled')"
              :title="row.schedulable ? t('admin.accounts.schedulableEnabled') : t('admin.accounts.schedulableDisabled')"
              @update:model-value="handleToggleSchedulable(row)" />
          </template>
          <template #cell-today_stats="{ row }">
            <AccountTodayStatsCell
              :stats="todayStatsByAccountId[String(row.id)] ?? null"
              :loading="todayStatsLoading"
              :error="todayStatsError"
            />
          </template>
          <template #cell-groups="{ row }">
            <AccountGroupsCell class="account-groups-cell" :groups="accountGroupsForRow(row)" :max-display="4" />
          </template>
          <template #header-usage="{ column }">
            <div class="flex items-center">
              <span>{{ column.label }}</span>
              <HelpTooltip :content="t('admin.accounts.usageWindowsHint')" width-class="w-72" />
            </div>
          </template>
          <template #cell-usage="{ row, mobile }">
            <AccountUsageCell
              :class="{ 'account-mobile-usage': mobile }"
              :account="row"
              :today-stats="todayStatsByAccountId[String(row.id)] ?? null"
              :today-stats-loading="todayStatsLoading"
              :manual-refresh-token="usageManualRefreshToken"
              :batched-usage="usageBatchByAccountId[String(row.id)] ?? null"
              :batched-usage-error="usageBatchErrorByAccountId[String(row.id)] ?? null"
              :batched-usage-loading="usageBatchLoadingByAccountId[String(row.id)] === true"
              :request-batched-usage="isDesktopViewport ? queueBatchedUsage : null"
              @account-updated="handleAccountUpdated"
              @account-error="handleAccountError"
              @usage-loaded="handleAccountUsageLoaded(row.id, $event)"
            />
          </template>
          <template #cell-proxy="{ row }">
            <div class="flex flex-col gap-1">
              <div v-if="row.proxy" class="flex items-center gap-2">
                <span class="text-sm text-gray-700 dark:text-gray-300">{{ row.proxy.name }}</span>
                <span v-if="row.proxy.country_code" class="text-xs text-gray-500 dark:text-gray-400">
                  ({{ row.proxy.country_code }})
                </span>
              </div>
              <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
              <div v-if="row.proxy && row.proxy.expires_at" class="flex items-center gap-2 text-xs">
                <span class="text-gray-600 dark:text-gray-300">{{ formatDateTime(row.proxy.expires_at) }}</span>
                <span :class="proxyExpiryBadge(row.proxy)">{{ proxyExpiryText(row.proxy) }}</span>
              </div>
              <div v-if="row.proxy_fallback_origin_id" class="flex items-center gap-1">
                <span class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200" :title="t('admin.accounts.fallbackActiveTip', { origin: row.proxy_fallback_origin_name })">
                  {{ t('admin.accounts.fallbackActive') }}
                </span>
              <button class="btn btn-secondary btn-xs" @click="onRevertFallback(row)">{{ t('admin.accounts.revertProxy') }}</button>
              </div>
            </div>
          </template>
          <template #cell-rate_multiplier="{ row }">
            <span class="inline-flex items-center gap-1 text-sm font-mono text-gray-700 dark:text-gray-300">
              <span>{{ formatMultiplier(row.rate_multiplier ?? 1) }}x</span>
              <span
                v-if="row.extra?.upstream_billing_rate_sync_enabled === true"
                class="inline-flex cursor-help text-emerald-600 dark:text-emerald-400"
                :aria-label="t('admin.accounts.upstreamBilling.syncedRateTooltip')"
                :title="t('admin.accounts.upstreamBilling.syncedRateTooltip')"
                data-testid="account-rate-sync-indicator"
              >
                <Icon name="sync" size="xs" />
              </span>
            </span>
          </template>
          <template #header-upstream_billing_rate="{ column }">
            <div class="flex items-center gap-1">
              <span>{{ column.label }}</span>
              <span @click.stop>
                <HelpTooltip :content="t('admin.accounts.upstreamBilling.trustWarning')" width-class="w-80" />
              </span>
            </div>
          </template>
          <template #header-upstream_balance="{ column }">
            <div class="flex min-w-max items-center gap-1.5">
              <span>{{ column.label }}</span>
              <button
                type="button"
                class="inline-flex h-6 w-6 items-center justify-center rounded text-gray-500 hover:bg-[var(--p-color-hover)] hover:text-primary-600 disabled:opacity-50 dark:text-gray-400 dark:hover:text-primary-300"
                :title="t('admin.accounts.upstreamBalance.refresh')"
                :aria-label="t('admin.accounts.upstreamBalance.refresh')"
                :disabled="upstreamBalanceRefreshing || accounts.length === 0"
                @click.stop="refreshUpstreamAccountBalances(true)"
              >
                <Icon name="refresh" size="xs" :class="{ 'animate-spin': upstreamBalanceRefreshing }" />
              </button>
            </div>
          </template>
          <template #cell-upstream_balance="{ row, mobile }">
            <div class="flex min-w-[6.5rem] flex-col gap-0.5" :title="upstreamBalanceTitle(row)">
              <div class="flex items-center gap-1.5">
                <span
                  :class="[
                    'text-sm font-medium tabular-nums',
                    row.extra?.upstream_account_balance?.status === 'ok'
                      ? 'text-gray-800 dark:text-gray-100'
                      : 'text-gray-500 dark:text-gray-400'
                  ]"
                >
                  {{ upstreamBalanceLabel(row) }}
                </span>
                <button
                  v-if="canRefreshUpstreamBalance(row)"
                  type="button"
                  class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded text-gray-500 hover:bg-[var(--p-color-hover)] hover:text-primary-600 focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500 disabled:opacity-50 dark:text-gray-400 dark:hover:text-primary-300 lg:h-6 lg:w-6"
                  :title="t('admin.accounts.upstreamBalance.refresh')"
                  :aria-label="t('admin.accounts.upstreamBalance.refreshAccount', { name: row.name })"
                  :aria-busy="upstreamBalanceRowRequests.has(row.id)"
                  :disabled="upstreamBalanceRowRequests.has(row.id)"
                  @click.stop="refreshUpstreamAccountBalance(row)"
                >
                  <Icon name="refresh" size="xs" :class="{ 'motion-safe:animate-spin': upstreamBalanceRowRequests.has(row.id) }" />
                </button>
              </div>
              <span v-if="!mobile" class="text-[11px] text-gray-400 dark:text-gray-500">
                {{ upstreamBalanceUpdatedAt(row) }}
              </span>
            </div>
          </template>
          <template #cell-upstream_billing_rate="{ row }">
            <UpstreamBillingRateCell
              :account="row"
              :global-probe-enabled="upstreamBillingProbeGloballyEnabled"
              :now="upstreamBillingNow"
              :probing="probingUpstreamBilling.has(row.id)"
              @probe="handleProbeUpstreamBilling(row)"
            />
          </template>
          <template #cell-priority="{ row }">
            <AccountPriorityCell
              :account="row"
              @updated="handleAccountUpdated"
              @error="(message: string) => appStore.showError(message)"
            />
          </template>
          <template #header-scheduler_score="{ column }">
            <div class="flex items-center">
              <span>{{ column.label }}</span>
              <HelpTooltip :content="t('admin.accounts.schedulerScore.hint')" width-class="w-80" />
            </div>
          </template>
          <template #cell-scheduler_score="{ row }">
            <div v-if="getSchedulerScoreRows(row).length" class="flex min-w-[7rem] flex-col gap-0.5 font-mono text-[11px] leading-4">
              <div
                v-for="score in getSchedulerScoreRows(row)"
                :key="String(score.group_id)"
                class="flex items-center gap-1 whitespace-nowrap text-gray-700 dark:text-gray-300"
                :title="`${formatSchedulerScoreGroup(score)} / ${formatSchedulerScore(score.base_score)} / ${formatStickySchedulerScore(score)}`"
              >
                <span class="max-w-[4.75rem] truncate text-gray-500 dark:text-dark-400">{{ formatSchedulerScoreGroup(score) }}</span>
                <span class="text-gray-300 dark:text-gray-600">/</span>
                <span>{{ formatSchedulerScore(score.base_score) }}</span>
                <span class="text-gray-300 dark:text-gray-600">/</span>
                <span class="text-primary-700 dark:text-primary-300">{{ formatStickySchedulerScore(score) }}</span>
              </div>
            </div>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-last_used_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">{{ formatRelativeTime(value) }}</span>
          </template>
          <template #cell-created_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
          </template>
          <template #cell-expires_at="{ row, value }">
            <div class="flex flex-col items-start gap-1">
              <span class="text-sm text-gray-500 dark:text-dark-400">{{ formatExpiresAt(value) }}</span>
              <div v-if="isExpired(value) || (row.auto_pause_on_expired && value)" class="flex items-center gap-1">
                <span
                  v-if="isExpired(value)"
                  class="inline-flex items-center rounded-md bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                >
                  {{ t('admin.accounts.expired') }}
                </span>
                <span
                  v-if="row.auto_pause_on_expired && value"
                  class="inline-flex items-center rounded-md bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                >
                  {{ t('admin.accounts.autoPauseOnExpired') }}
                </span>
              </div>
            </div>
          </template>
          <template #cell-actions="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <button @click="handleEdit(row)" class="admin-inline-action" :aria-label="t('common.edit')" :title="t('common.edit')">
                <Icon name="edit" size="sm" />
                <span class="text-xs">{{ t('common.edit') }}</span>
              </button>
              <button @click="handleDelete(row)" class="admin-inline-action admin-inline-action-danger" :aria-label="t('common.delete')" :title="t('common.delete')">
                <Icon name="trash" size="sm" />
                <span class="text-xs">{{ t('common.delete') }}</span>
              </button>
              <button @click="openMenu(row, $event)" @keydown.down.prevent="openMenu(row, $event)"
                @keydown.up.prevent="openMenu(row, $event)" aria-haspopup="menu"
                :aria-expanded="menu.show && menu.acc?.id === row.id" class="admin-inline-action" :aria-label="t('common.more')" :title="t('common.more')">
                <Icon name="more" size="sm" />
                <span class="text-xs">{{ t('common.more') }}</span>
              </button>
            </div>
          </template>
        </PDataTable>
        </div>
      </template>
      <template #pagination>
        <PPagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="[20, 50, 100]"
          :label="t('pagination.navigation')"
          :previous-label="t('pagination.previous')"
          :next-label="t('pagination.next')"
          :size-label="t('pagination.perPage')"
          :page-label="page => t('pagination.goToPage', { page })"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </template>
      </TablePageLayout>
    </div>
    <CreateAccountModal v-if="showCreate" :show="showCreate" :proxies="proxies" :groups="groups" @close="showCreate = false" @created="handleAccountsCreated" />
    <EditAccountModal v-if="showEdit" :show="showEdit" :account="edAcc" :proxies="proxies" :groups="groups" @close="showEdit = false" @updated="handleAccountUpdated" />
    <ReAuthAccountModal v-if="showReAuth" :show="showReAuth" :account="reAuthAcc" @close="closeReAuthModal" @reauthorized="handleAccountUpdated" />
    <AccountTestModal v-if="showTest" :show="showTest" :account="testingAcc" @close="closeTestModal" />
    <AccountStatsModal v-if="showStats" :show="showStats" :account="statsAcc" @close="closeStatsModal" />
    <ScheduledTestsPanel v-if="showSchedulePanel" :show="showSchedulePanel" :account-id="scheduleAcc?.id ?? null" :model-options="scheduleModelOptions" @close="closeSchedulePanel" />
    <AccountAcceptanceDialog v-if="acceptanceAccountIds.length && authStore.isAdmin" :show="showAcceptance" :account-ids="acceptanceAccountIds" @close="showAcceptance = false" />
    <AccountActionMenu :opener="rowMenuTrigger" :initial-focus="accountMenuFocus" :can-accept="authStore.isAdmin" :can-fill-wallet-token="authStore.isAdmin" :can-view-client-models="authStore.isAdmin" @client-models="openClientModels" @acceptance="openAccountAcceptance" @wallet-token-fill="openWalletTokenFill" :show="menu.show" :account="menu.acc" :anchor-rect="menu.anchorRect" @close="menu.show = false" @test="handleTest" @stats="handleViewStats" @schedule="handleSchedule" @duplicate="handleDuplicateAccount" @reauth="handleReAuth" @refresh-token="handleRefresh" @recover-state="handleRecoverState" @reset-quota="handleResetQuota" @set-privacy="handleSetPrivacy" @create-spark-shadow="handleCreateSparkShadow" />
    <GroupClientModelsDialog v-if="showClientModels && authStore.isAdmin" :show="showClientModels" :groups="groups" :initial-group-id="clientModelsInitialGroupId" :group-ids="clientModelsGroupIds" @close="showClientModels = false" />
    <SyncFromCrsModal v-if="showSync" :show="showSync" @close="showSync = false" @synced="reload" />
    <ImportDataModal v-if="showImportData" :show="showImportData" @close="showImportData = false" @imported="handleDataImported" />
    <WalletTokenFillDialog
      v-if="showWalletTokenFill && authStore.isAdmin"
      :show="showWalletTokenFill"
      :account-id="walletTokenFillAccountId"
      @close="showWalletTokenFill = false"
      @completed="reload"
    />
    <BulkEditAccountModal
      v-if="showBulkEdit"
      :show="showBulkEdit"
      :account-ids="selIds"
      :selected-platforms="selPlatforms"
      :selected-types="selTypes"
      :target="bulkEditTarget ?? undefined"
      :proxies="proxies"
      :groups="groups"
      @close="showBulkEdit = false"
      @updated="handleBulkUpdated"
    />
    <TempUnschedStatusModal v-if="showTempUnsched" :show="showTempUnsched" :account="tempUnschedAcc" @close="showTempUnsched = false" @reset="handleTempUnschedReset" />
    <ConfirmDialog :show="showDeleteDialog" :title="t('admin.accounts.deleteAccount')" :message="t('admin.accounts.deleteConfirm', { name: deletingAcc?.name })" :confirm-text="t('common.delete')" :cancel-text="t('common.cancel')" :danger="true" @confirm="confirmDelete" @cancel="showDeleteDialog = false" />
    <ConfirmDialog :show="showCreateShadowDialog" :title="t('admin.accounts.createSparkShadow')" :message="t('admin.accounts.createSparkShadowConfirm', { name: creatingShadowAcc?.name })" @confirm="confirmCreateSparkShadow" @cancel="showCreateShadowDialog = false" />
    <ConfirmDialog :show="showExportDataDialog" :title="t('admin.accounts.dataExport')" :message="t('admin.accounts.dataExportConfirmMessage')" :confirm-text="t('admin.accounts.dataExportConfirm')" :cancel-text="t('common.cancel')" @confirm="handleExportData" @cancel="showExportDataDialog = false">
      <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <input type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500" v-model="includeProxyOnExport" />
        <span>{{ t('admin.accounts.dataExportIncludeProxies') }}</span>
      </label>
    </ConfirmDialog>
    <ErrorPassthroughRulesModal v-if="showErrorPassthrough" :show="showErrorPassthrough" @close="showErrorPassthrough = false" />
    <TLSFingerprintProfilesModal v-if="showTLSFingerprintProfiles" :show="showTLSFingerprintProfiles" @close="showTLSFingerprintProfiles = false" />
    <TotpStepUpDialog :controller="accountExportStepUp" />
    <ActionConfirmation />
  </AppLayout>
</template>

<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import AccountModelPricingDialog from '@/components/admin/account/AccountModelPricingDialog.vue'
import { ref, reactive, computed, nextTick, onMounted, onUnmounted, toRaw, watch } from 'vue'
import { useIntervalFn, useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { adminAPI } from '@/api/admin'
import { useTableLoader } from '@/composables/useTableLoader'
import { useSwipeSelect, type SwipeSelectVirtualContext } from '@/composables/useSwipeSelect'
import { useTableSelection } from '@/composables/useTableSelection'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import { PDataTable, PListToolbar, PPageHeader, PPagination, PSearchInput, PSwitch } from '@/components/passion'
import type { PDataTableColumn, PDataTableSort } from '@/components/passion'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import AccountTableActions from '@/components/admin/account/AccountTableActions.vue'
import AccountTableFilters from '@/components/admin/account/AccountTableFilters.vue'
import AccountBulkActionsBar from '@/components/admin/account/AccountBulkActionsBar.vue'
import AccountActionMenu from '@/components/admin/account/AccountActionMenu.vue'
import type { SelectOption } from '@/components/common/Select.vue'
import AccountStatusIndicator from '@/components/account/AccountStatusIndicator.vue'
import AccountUsageCell from '@/components/account/AccountUsageCell.vue'
import AccountTodayStatsCell from '@/components/account/AccountTodayStatsCell.vue'
import AccountGroupsCell from '@/components/account/AccountGroupsCell.vue'
import AccountCapacityCell from '@/components/account/AccountCapacityCell.vue'
import UpstreamBillingRateCell from '@/components/account/UpstreamBillingRateCell.vue'
import AccountPriorityCell from '@/components/account/AccountPriorityCell.vue'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import { fetchAllAccountIds } from '@/utils/accountSelection'
import { buildGrokUsageRefreshKey, buildAccountUsageRefreshKey } from '@/utils/accountUsageRefresh'
import { formatDateTime, formatRelativeTime } from '@/utils/format'
import { formatUpstreamAccountBalance } from '@/utils/upstreamAccountBalance'
import { proxyExpiryBadgeClass, proxyExpiryLabelKey } from '@/utils/proxyExpiry'
import { extractApiErrorMessage } from '@/utils/apiError'
import { sanitizeUrl } from '@/utils/url'
import { getFloatingPanelPosition } from '@/utils/floatingPanel'
import { formatMultiplier } from '@/utils/formatters'
import { lazyAsyncComponent } from '@/utils/lazyAsyncComponent'
import type { Account, AccountListItem, AccountPlatform, AccountSchedulerGroupScore, AccountType, AccountUsageInfo, Proxy as AccountProxy, AdminGroup, WindowStats, ClaudeModel, UpstreamAccountBalanceItem, UpstreamBillingProbeSnapshot } from '@/types'

const CreateAccountModal = lazyAsyncComponent(() => import('@/components/account/CreateAccountModal.vue'))
const EditAccountModal = lazyAsyncComponent(() => import('@/components/account/EditAccountModal.vue'))
const BulkEditAccountModal = lazyAsyncComponent(() => import('@/components/account/BulkEditAccountModal.vue'))
const SyncFromCrsModal = lazyAsyncComponent(() => import('@/components/account/SyncFromCrsModal.vue'))
const TempUnschedStatusModal = lazyAsyncComponent(() => import('@/components/account/TempUnschedStatusModal.vue'))
const ImportDataModal = lazyAsyncComponent(() => import('@/components/admin/account/ImportDataModal.vue'))
const WalletTokenFillDialog = lazyAsyncComponent(() => import('@/components/admin/account/WalletTokenFillDialog.vue'))
const GroupClientModelsDialog = lazyAsyncComponent(() => import('@/components/admin/account/GroupClientModelsDialog.vue'))
const ReAuthAccountModal = lazyAsyncComponent(() => import('@/components/admin/account/ReAuthAccountModal.vue'))
const AccountAcceptanceDialog = lazyAsyncComponent(() => import('@/components/admin/account/AccountAcceptanceDialog.vue'))
const AccountTestModal = lazyAsyncComponent(() => import('@/components/admin/account/AccountTestModal.vue'))
const AccountStatsModal = lazyAsyncComponent(() => import('@/components/admin/account/AccountStatsModal.vue'))
const ScheduledTestsPanel = lazyAsyncComponent(() => import('@/components/admin/account/ScheduledTestsPanel.vue'))
const ErrorPassthroughRulesModal = lazyAsyncComponent(() => import('@/components/admin/ErrorPassthroughRulesModal.vue'))
const TLSFingerprintProfilesModal = lazyAsyncComponent(() => import('@/components/admin/TLSFingerprintProfilesModal.vue'))

const { t } = useI18n()
const { ask, ActionConfirmation } = useActionConfirmation()
const appStore = useAppStore()
const authStore = useAuthStore()

const proxies = ref<AccountProxy[]>([])
const groups = ref<AdminGroup[]>([])
const groupsByID = computed(() => new Map(groups.value.map(group => [group.id, group])))
const accountGroupsForRow = (account: Pick<AccountListItem, 'group_ids'>): AdminGroup[] => {
  const groupIDs = account.group_ids ?? []
  if (groupIDs.length === 0) return []
  return groupIDs.map(id => groupsByID.value.get(id)).filter((group): group is AdminGroup => Boolean(group))
}
const accountTableRef = ref<HTMLElement | null>(null)
const dataTableRef = ref<InstanceType<typeof PDataTable> | null>(null)
type AccountBulkEditTarget =
  | {
      mode: 'selected'
      accountIds: number[]
      selectedPlatforms: AccountPlatform[]
      selectedTypes: AccountType[]
    }
  | {
      mode: 'filtered'
      filters: {
        platform?: string
        type?: string
        status?: string
        group?: string
        search?: string
        privacy_mode?: string
        sort_by?: string
        sort_order?: AccountSortOrder
      }
      previewCount: number
      selectedPlatforms: AccountPlatform[]
      selectedTypes: AccountType[]
    }
const selPlatforms = computed<AccountPlatform[]>(() => {
  const platforms = new Set(
    accounts.value
      .filter(a => isSelected(a.id))
      .map(a => a.platform)
  )
  return [...platforms]
})
const selTypes = computed<AccountType[]>(() => {
  const types = new Set(
    accounts.value
      .filter(a => isSelected(a.id))
      .map(a => a.type)
  )
  return [...types]
})
const showCreate = ref(false)
const showEdit = ref(false)
const showSync = ref(false)
const showImportData = ref(false)
const showWalletTokenFill = ref(false)
const walletTokenFillAccountId = ref<number | null>(null)
const showExportDataDialog = ref(false)
const includeProxyOnExport = ref(true)
const showBulkEdit = ref(false)
const bulkEditTarget = ref<AccountBulkEditTarget | null>(null)
const showTempUnsched = ref(false)
const showDeleteDialog = ref(false)
const showCreateShadowDialog = ref(false)
const showReAuth = ref(false)
const showTest = ref(false)
const showStats = ref(false)
const rowMenuTrigger = ref<HTMLElement | null>(null)
const showErrorPassthrough = ref(false)
const showTLSFingerprintProfiles = ref(false)

// Proxy account counts change whenever accounts are created, deleted, imported
// or rebound, so reload them each time a proxy-picking dialog opens. Only a
// response newer than the last applied one is used, so a slow older response
// never overwrites fresher counts, while a failed newer request does not
// discard an older success; a failed refresh keeps the previous list.
let proxiesLoadSeq = 0
let proxiesAppliedSeq = 0
const loadProxies = async (): Promise<void> => {
  const seq = ++proxiesLoadSeq
  try {
    const list: AccountProxy[] = await adminAPI.proxies.getAllWithCount()
    if (seq > proxiesAppliedSeq) {
      proxiesAppliedSeq = seq
      proxies.value = list
    }
  } catch (error: unknown) {
    console.error('Failed to load proxies:', error)
  }
}
watch([showCreate, showEdit, showBulkEdit], (open: boolean[], wasOpen: boolean[] | undefined) => {
  if (open.some((isOpen: boolean, i: number) => isOpen && !wasOpen?.[i])) void loadProxies()
})
// Batch creation can partially succeed and keep the dialog open for the
// remaining items, so refresh counts on every successful creation too.
const handleAccountsCreated = (): void => {
  void reload()
  void loadProxies()
}

const edAcc = ref<Account | null>(null)
const tempUnschedAcc = ref<Account | null>(null)
const deletingAcc = ref<Account | null>(null)
const creatingShadowAcc = ref<Account | null>(null)
const reAuthAcc = ref<Account | null>(null)
const testingAcc = ref<Account | null>(null)
const statsAcc = ref<Account | null>(null)
const showSchedulePanel = ref(false)
const scheduleAcc = ref<Account | null>(null)
const scheduleModelOptions = ref<SelectOption[]>([])
const togglingSchedulable = ref<number | null>(null)
const menu = reactive<{show:boolean, acc:Account|null, anchorRect:DOMRect|null}>({ show: false, acc: null, anchorRect: null })
const showClientModels = ref(false)
const clientModelsInitialGroupId = ref<number>()
const clientModelsGroupIds = ref<number[]>()
const openClientModels = (account?: Account) => {
  if (!authStore.isAdmin) return
  clientModelsGroupIds.value = account ? account.group_ids ?? account.groups?.map(group => group.id) ?? [] : undefined
  const filteredGroupId = Number(params.group)
  clientModelsInitialGroupId.value = clientModelsGroupIds.value?.[0] || (filteredGroupId > 0 ? filteredGroupId : undefined)
  showClientModels.value = true
}
const exportingData = ref(false)
const probingUpstreamBilling = reactive(new Set<number>())
const syncingUpstreamGroup = reactive(new Set<number>())
const upstreamBillingProbeGloballyEnabled = ref<boolean | undefined>(undefined)
const upstreamBillingNow = ref(Date.now())
const upstreamBillingRateETag = ref<string | null>(null)
const upstreamBillingRateRefreshing = ref(false)
let upstreamBillingRateAbortController: AbortController | null = null
useIntervalFn(() => { upstreamBillingNow.value = Date.now() }, 60_000)
const upstreamBalanceRefreshing = ref(false)
const upstreamBalanceRowRequests = reactive(new Map<number, AbortController>())
let upstreamBalanceBatchSkipIDs = new Set<number>()
let upstreamBalanceAbortController: AbortController | null = null
let upstreamBalanceRequestVersion = 0

// Account tools dropdown
const showAccountToolsDropdown = ref(false)
const showMobileSortMenu = ref(false)
const accountToolsDropdownRef = ref<HTMLElement | null>(null)
const accountToolsTriggerRef = ref<HTMLElement | null>(null)
const accountToolsDropdownPosition = reactive({
  top: null as number | null,
  bottom: null as number | null,
  left: 16,
  width: 320,
  maxHeight: 0
})
const accountToolsDropdownStyle = computed(() => ({
  top: accountToolsDropdownPosition.top == null ? 'auto' : `${accountToolsDropdownPosition.top}px`,
  bottom: accountToolsDropdownPosition.bottom == null ? 'auto' : `${accountToolsDropdownPosition.bottom}px`,
  left: `${accountToolsDropdownPosition.left}px`,
  width: `${accountToolsDropdownPosition.width}px`
}))
const hiddenColumns = reactive<Set<string>>(new Set())
const DEFAULT_HIDDEN_COLUMNS = ['today_stats', 'proxy', 'notes', 'scheduler_score', 'rate_multiplier']
const HIDDEN_COLUMNS_KEY = 'account-hidden-columns'
// One-time migration: hide scheduler score for existing admins too, because showing it opt-ins to heavy backend scoring.
const HIDDEN_COLUMNS_VERSION_KEY = 'account-hidden-columns-version'
const HIDDEN_COLUMNS_CURRENT_VERSION = 'scheduler-score-hidden-by-default'

// Sorting settings
const ACCOUNT_SORT_STORAGE_KEY = 'account-table-sort'
const ACCOUNT_FILTERS_STORAGE_KEY = 'account-list-filters'
const desktopToolbar = useMediaQuery('(min-width: 1024px)')
const FILTERS_EXPANDED_KEY = 'admin-accounts-filters-expanded'
const filtersOpen = ref((() => {
  try {
    const saved = localStorage.getItem(FILTERS_EXPANDED_KEY)
    return saved === null ? desktopToolbar.value : saved === 'true'
  } catch { return desktopToolbar.value }
})())
watch(filtersOpen, value => {
  try { localStorage.setItem(FILTERS_EXPANDED_KEY, String(value)) }
  catch { /* Filtering remains available without browser storage. */ }
})
type AccountSortOrder = 'asc' | 'desc'
type AccountSortState = {
  sort_by: string
  sort_order: AccountSortOrder
}
type AccountFilterState = {
  platform: string
  type: string
  status: string
  privacy_mode: string
  group: string
  search: string
}
const ACCOUNT_FILTER_DEFAULTS: AccountFilterState = {
  platform: '',
  type: '',
  status: '',
  privacy_mode: '',
  group: '',
  search: ''
}
const normalizeAccountFilterValue = (value: unknown) => {
  if (typeof value === 'string') return value
  if (value == null) return ''
  return String(value)
}
const loadSavedAccountFilters = (): AccountFilterState => {
  try {
    const raw = localStorage.getItem(ACCOUNT_FILTERS_STORAGE_KEY)
    if (!raw) return { ...ACCOUNT_FILTER_DEFAULTS }
    const parsed = JSON.parse(raw) as Partial<AccountFilterState>
    return {
      platform: normalizeAccountFilterValue(parsed.platform),
      type: normalizeAccountFilterValue(parsed.type),
      status: normalizeAccountFilterValue(parsed.status),
      privacy_mode: normalizeAccountFilterValue(parsed.privacy_mode),
      group: normalizeAccountFilterValue(parsed.group),
      search: normalizeAccountFilterValue(parsed.search)
    }
  } catch (e) {
    console.error('Failed to load saved account filters:', e)
    return { ...ACCOUNT_FILTER_DEFAULTS }
  }
}
const ACCOUNT_SORTABLE_KEYS = new Set([
  'id',
  'name',
  'status',
  'schedulable',
  'priority',
  'rate_multiplier',
  'upstream_billing_rate',
  'last_used_at',
  'created_at',
  'expires_at'
])
const loadInitialAccountSortState = (): AccountSortState => {
  const fallback: AccountSortState = { sort_by: 'name', sort_order: 'asc' }
  try {
    const raw = localStorage.getItem(ACCOUNT_SORT_STORAGE_KEY)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as { key?: string; order?: string }
    const key = typeof parsed.key === 'string' ? parsed.key : ''
    if (!ACCOUNT_SORTABLE_KEYS.has(key)) return fallback
    return {
      sort_by: key,
      sort_order: parsed.order === 'desc' ? 'desc' : 'asc'
    }
  } catch {
    return fallback
  }
}
const sortState = reactive<AccountSortState>(loadInitialAccountSortState())
const savedAccountFilters = loadSavedAccountFilters()

// Auto refresh settings
const showAutoRefreshDropdown = ref(false)
const autoRefreshDropdownRef = ref<HTMLElement | null>(null)
const autoRefreshTriggerRef = ref<HTMLElement | null>(null)
const autoRefreshMenuRef = ref<HTMLElement | null>(null)
const autoRefreshDropdownPosition = ref<ReturnType<typeof getFloatingPanelPosition> | null>(null)
const autoRefreshDropdownStyle = computed(() => {
  const position = autoRefreshDropdownPosition.value
  return position ? {
    top: position.top == null ? 'auto' : `${position.top}px`,
    bottom: position.bottom == null ? 'auto' : `${position.bottom}px`,
    left: `${position.left}px`,
    width: `${position.width}px`,
    maxHeight: `${position.maxHeight}px`
  } : {}
})
const AUTO_REFRESH_STORAGE_KEY = 'account-auto-refresh'
const autoRefreshIntervals = [5, 10, 15, 30] as const
const autoRefreshEnabled = ref(false)
const autoRefreshIntervalSeconds = ref<(typeof autoRefreshIntervals)[number]>(30)
const autoRefreshCountdown = ref(0)
const autoRefreshETag = ref<string | null>(null)
const autoRefreshFetching = ref(false)
const AUTO_REFRESH_SILENT_WINDOW_MS = 15000
const autoRefreshSilentUntil = ref(0)
const hasPendingListSync = ref(false)
const todayStatsByAccountId = ref<Record<string, WindowStats>>({})
const todayStatsLoading = ref(false)
const todayStatsError = ref<string | null>(null)
const todayStatsReqSeq = ref(0)
let nextAutomaticTodayStatsAt = 0
const pendingTodayStatsRefresh = ref(false)
const usageManualRefreshToken = ref(0)

const desktopViewportQuery = '(min-width: 768px)'
const isDesktopViewport = ref(
  typeof window === 'undefined' ? true : window.matchMedia(desktopViewportQuery).matches
)
let desktopViewportMediaQuery: MediaQueryList | null = null
let desktopViewportListener: ((event: MediaQueryListEvent) => void) | null = null

const usageBatchByAccountId = ref<Record<string, AccountUsageInfo | null>>({})
const usageBatchErrorByAccountId = ref<Record<string, string | null>>({})
const usageBatchLoadingByAccountId = ref<Record<string, boolean>>({})
const usageBatchRequestTokenByAccountId = ref<Record<string, number>>({})
const usageBatchCache = new Map<number, { data: AccountUsageInfo; ts: number; refreshKey: string }>()
const USAGE_BATCH_CACHE_TTL = 5 * 60 * 1000
const pendingUsageBatchIds = new Set<number>()
const pendingForcedUsageBatchIds = new Set<number>()
let usageBatchFlushTimer: ReturnType<typeof setTimeout> | null = null
let usageBatchRequestToken = 0

const buildDefaultTodayStats = (): WindowStats => ({
  requests: 0,
  tokens: 0,
  cost: 0,
  standard_cost: 0,
  user_cost: 0
})

const accountSupportsBatchUsage = (account: Account) => {
  if (account.platform === 'anthropic') {
    return account.type === 'oauth' || account.type === 'setup-token'
  }
  if (account.platform === 'gemini') return true
  if (account.platform === 'antigravity') return account.type === 'oauth'
  if (account.platform === 'openai') return account.type === 'oauth'
  if (account.platform === 'grok') return account.type === 'oauth'
  return false
}

const setUsageBatchLoading = (accountID: number, loadingState: boolean) => {
  usageBatchLoadingByAccountId.value = {
    ...usageBatchLoadingByAccountId.value,
    [String(accountID)]: loadingState
  }
}

const setUsageBatchState = (accountID: number, usage: AccountUsageInfo | null, error: string | null) => {
  const key = String(accountID)
  usageBatchByAccountId.value = {
    ...usageBatchByAccountId.value,
    [key]: usage
  }
  usageBatchErrorByAccountId.value = {
    ...usageBatchErrorByAccountId.value,
    [key]: error
  }
}

const handleAccountUsageLoaded = (accountID: number, usage: AccountUsageInfo) => {
  if (usageBatchByAccountId.value[String(accountID)] === usage) return
  setUsageBatchState(accountID, usage, null)
}

const flushUsageBatchGroup = async (
  accountIDs: number[],
  force: boolean,
  refreshKeys: Map<number, string>
) => {
  if (accountIDs.length === 0) return

  const requestTokensByAccount = accountIDs.reduce<Record<string, number>>((acc, accountID) => {
    acc[String(accountID)] = usageBatchRequestTokenByAccountId.value[String(accountID)] ?? 0
    return acc
  }, {})

  try {
    const result = await adminAPI.accounts.getBatchUsage(accountIDs, force)

    const usageMap = result.usage ?? {}
    const errorMap = result.errors ?? {}
    const now = Date.now()
    const nextUsage = { ...usageBatchByAccountId.value }
    const nextErrors = { ...usageBatchErrorByAccountId.value }
    const nextLoading = { ...usageBatchLoadingByAccountId.value }

    for (const accountID of accountIDs) {
      const key = String(accountID)
      if ((usageBatchRequestTokenByAccountId.value[key] ?? 0) !== requestTokensByAccount[key]) {
        continue
      }
      const usage = usageMap[key] ?? null
      nextUsage[key] = usage
      nextErrors[key] = errorMap[key] ?? null
      nextLoading[key] = false
      if (usage) {
        usageBatchCache.set(accountID, { data: usage, ts: now, refreshKey: refreshKeys.get(accountID) ?? '' })
      } else {
        usageBatchCache.delete(accountID)
      }
    }

    usageBatchByAccountId.value = nextUsage
    usageBatchErrorByAccountId.value = nextErrors
    usageBatchLoadingByAccountId.value = nextLoading
  } catch (error) {
    const nextErrors = { ...usageBatchErrorByAccountId.value }
    const nextLoading = { ...usageBatchLoadingByAccountId.value }
    for (const accountID of accountIDs) {
      const key = String(accountID)
      if ((usageBatchRequestTokenByAccountId.value[key] ?? 0) !== requestTokensByAccount[key]) {
        continue
      }
      nextErrors[key] = 'Failed'
      nextLoading[key] = false
    }
    usageBatchErrorByAccountId.value = nextErrors
    usageBatchLoadingByAccountId.value = nextLoading
    console.error('Failed to load account usage batch:', error)
  }
}

const flushQueuedUsageBatch = async () => {
  usageBatchFlushTimer = null
  const normalIDs = Array.from(pendingUsageBatchIds)
  const forcedIDs = Array.from(pendingForcedUsageBatchIds)
  const refreshKeys = new Map(accounts.value.map(account => [account.id, buildAccountUsageRefreshKey(account)]))
  pendingUsageBatchIds.clear()
  pendingForcedUsageBatchIds.clear()

  const tasks: Promise<void>[] = []
  if (normalIDs.length > 0) {
    tasks.push(flushUsageBatchGroup(normalIDs, false, refreshKeys))
  }
  if (forcedIDs.length > 0) {
    tasks.push(flushUsageBatchGroup(forcedIDs, true, refreshKeys))
  }
  await Promise.all(tasks)
}

const queueBatchedUsage = (account: Account, options?: { force?: boolean }) => {
  if (!isDesktopViewport.value) return
  if (!accountSupportsBatchUsage(account)) return

  const force = options?.force === true
  const cacheKey = account.id
  const key = String(cacheKey)

  if (force) {
    usageBatchCache.delete(cacheKey)
  } else if (!pendingForcedUsageBatchIds.has(cacheKey)) {
    const cached = usageBatchCache.get(cacheKey)
    if (cached && cached.refreshKey === buildAccountUsageRefreshKey(account) && Date.now() - cached.ts < USAGE_BATCH_CACHE_TTL) {
      setUsageBatchState(cacheKey, cached.data, null)
      setUsageBatchLoading(cacheKey, false)
      return
    }
  }

  usageBatchErrorByAccountId.value = {
    ...usageBatchErrorByAccountId.value,
    [key]: null
  }
  usageBatchRequestTokenByAccountId.value = {
    ...usageBatchRequestTokenByAccountId.value,
    [key]: ++usageBatchRequestToken
  }
  setUsageBatchLoading(cacheKey, true)
  if (force) {
    pendingUsageBatchIds.delete(cacheKey)
    pendingForcedUsageBatchIds.add(cacheKey)
  } else if (!pendingForcedUsageBatchIds.has(cacheKey)) {
    pendingUsageBatchIds.add(cacheKey)
  }

  if (usageBatchFlushTimer !== null) return
  usageBatchFlushTimer = setTimeout(() => {
    void flushQueuedUsageBatch()
  }, 0)
}

const refreshTodayStatsBatch = async () => {
  // Why this checks both columns:
  // - today_stats column shows dedicated today's metrics.
  // - usage column also embeds today's stats for Key/Bedrock rows.
  // So we only skip fetching when BOTH columns are hidden.
  if (hiddenColumns.has('today_stats') && hiddenColumns.has('usage')) {
    todayStatsLoading.value = false
    todayStatsError.value = null
    return
  }

  const accountIDs = accounts.value.map(account => account.id)
  const reqSeq = ++todayStatsReqSeq.value
  if (accountIDs.length === 0) {
    todayStatsByAccountId.value = {}
    todayStatsError.value = null
    todayStatsLoading.value = false
    return
  }

  todayStatsLoading.value = true
  nextAutomaticTodayStatsAt = Date.now() + 30_000
  todayStatsError.value = null

  try {
    const result = await adminAPI.accounts.getBatchTodayStats(accountIDs)
    if (reqSeq !== todayStatsReqSeq.value) return
    const serverStats = result.stats ?? {}
    const nextStats: Record<string, WindowStats> = {}
    for (const accountID of accountIDs) {
      const key = String(accountID)
      nextStats[key] = serverStats[key] ?? buildDefaultTodayStats()
    }
    todayStatsByAccountId.value = nextStats
  } catch (error) {
    if (reqSeq !== todayStatsReqSeq.value) return
    nextAutomaticTodayStatsAt = Date.now() + 60_000
    todayStatsError.value = 'Failed'
    console.error('Failed to load account today stats:', error)
  } finally {
    if (reqSeq === todayStatsReqSeq.value) {
      todayStatsLoading.value = false
    }
  }
}

const autoRefreshIntervalLabel = (sec: number) => {
  if (sec === 5) return t('admin.accounts.refreshInterval5s')
  if (sec === 10) return t('admin.accounts.refreshInterval10s')
  if (sec === 15) return t('admin.accounts.refreshInterval15s')
  if (sec === 30) return t('admin.accounts.refreshInterval30s')
  return `${sec}s`
}

const formatSchedulerScore = (value: unknown): string => {
  const num = Number(value)
  if (!Number.isFinite(num)) return '-'
  return num.toFixed(6).replace(/\.?0+$/, '')
}

const formatStickySchedulerScore = (score: AccountSchedulerGroupScore): string => {
  if (!score) return '-'
  if (score.sticky_score_infinity) return '+∞'
  return formatSchedulerScore(score.sticky_score)
}

const getSchedulerScoreRows = (account: Account): AccountSchedulerGroupScore[] => {
  const groupRows = Array.isArray(account.scheduler_scores)
    ? account.scheduler_scores.filter(score => score.group_id != null)
    : []
  if (groupRows.length) return groupRows
  // 未分组账号没有分组维度分数，回退展示后端返回的基础分
  if (account.scheduler_score) {
    return [{ group_id: null, ...account.scheduler_score }]
  }
  return []
}

const formatSchedulerScoreGroup = (score: AccountSchedulerGroupScore): string => {
  if ('group_name' in score && score.group_name) return score.group_name
  if ('group_id' in score && score.group_id != null) return `#${score.group_id}`
  return t('admin.accounts.schedulerScore.ungrouped')
}

const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    if (saved) {
      const parsed = JSON.parse(saved) as string[]
      parsed.forEach(key => {
        hiddenColumns.add(key)
      })
      // Older saved column layouts may have scheduler_score visible; migrate them to the new safe default once.
      if (localStorage.getItem(HIDDEN_COLUMNS_VERSION_KEY) !== HIDDEN_COLUMNS_CURRENT_VERSION) {
        hiddenColumns.add('scheduler_score')
        localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
        localStorage.setItem(HIDDEN_COLUMNS_VERSION_KEY, HIDDEN_COLUMNS_CURRENT_VERSION)
      }
    } else {
      DEFAULT_HIDDEN_COLUMNS.forEach(key => {
        hiddenColumns.add(key)
      })
      localStorage.setItem(HIDDEN_COLUMNS_VERSION_KEY, HIDDEN_COLUMNS_CURRENT_VERSION)
    }
  } catch (e) {
    console.error('Failed to load saved columns:', e)
    DEFAULT_HIDDEN_COLUMNS.forEach(key => {
      hiddenColumns.add(key)
    })
  }
}

const saveColumnsToStorage = () => {
  try {
    localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
    localStorage.setItem(HIDDEN_COLUMNS_VERSION_KEY, HIDDEN_COLUMNS_CURRENT_VERSION)
  } catch (e) {
    console.error('Failed to save columns:', e)
  }
}

const loadSavedAutoRefresh = () => {
  try {
    const saved = localStorage.getItem(AUTO_REFRESH_STORAGE_KEY)
    if (!saved) return
    const parsed = JSON.parse(saved) as { enabled?: boolean; interval_seconds?: number }
    autoRefreshEnabled.value = parsed.enabled === true
    const interval = Number(parsed.interval_seconds)
    if (autoRefreshIntervals.includes(interval as any)) {
      autoRefreshIntervalSeconds.value = interval as any
    }
  } catch (e) {
    console.error('Failed to load saved auto refresh settings:', e)
  }
}

const saveAutoRefreshToStorage = () => {
  try {
    localStorage.setItem(
      AUTO_REFRESH_STORAGE_KEY,
      JSON.stringify({
        enabled: autoRefreshEnabled.value,
        interval_seconds: autoRefreshIntervalSeconds.value
      })
    )
  } catch (e) {
    console.error('Failed to save auto refresh settings:', e)
  }
}

if (typeof window !== 'undefined') {
  loadSavedColumns()
  loadSavedAutoRefresh()
}

const setAutoRefreshEnabled = (enabled: boolean) => {
  autoRefreshEnabled.value = enabled
  saveAutoRefreshToStorage()
  if (enabled) {
    autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
    resumeAutoRefresh()
  } else {
    pauseAutoRefresh()
    autoRefreshCountdown.value = 0
  }
}

const setAutoRefreshInterval = (seconds: (typeof autoRefreshIntervals)[number]) => {
  autoRefreshIntervalSeconds.value = seconds
  saveAutoRefreshToStorage()
  if (autoRefreshEnabled.value) {
    autoRefreshCountdown.value = seconds
  }
}

const toggleColumn = (key: string) => {
  const wasHidden = hiddenColumns.has(key)
  if (hiddenColumns.has(key)) {
    hiddenColumns.delete(key)
  } else {
    hiddenColumns.add(key)
  }
  saveColumnsToStorage()
  if ((key === 'today_stats' || key === 'usage') && wasHidden) {
    refreshTodayStatsBatch().catch((error) => {
      console.error('Failed to load account today stats after showing column:', error)
    })
  }
  if (key === 'scheduler_score') {
    // The server only returns scheduler scores when this column is visible, so reload the current page immediately.
    syncAccountListDerivedParams()
    load().catch((error) => {
      console.error('Failed to reload accounts after toggling scheduler score column:', error)
    })
  }
}

const isColumnVisible = (key: string) => !hiddenColumns.has(key)
const shouldIncludeSchedulerScore = () => isColumnVisible('scheduler_score')
const syncAccountListDerivedParams = () => {
  // Keep every load path, including auto-refresh and sorting, aligned with the current column visibility.
  const requestParams = params as any
  requestParams.include_scheduler_score = shouldIncludeSchedulerScore() ? '1' : '0'
}

const {
  items: accounts,
  loading,
  params,
  pagination,
  load: baseLoad,
  reload: baseReload,
  debouncedReload: baseDebouncedReload,
  handlePageChange: baseHandlePageChange,
  handlePageSizeChange: baseHandlePageSizeChange
} = useTableLoader<AccountListItem, any>({
  fetchFn: async (page, pageSize, filters, options): ReturnType<typeof adminAPI.accounts.list> => {
    const response = await adminAPI.accounts.list(page, pageSize, filters, options)
    const currentByID = new Map(accounts.value.map(account => [account.id, account]))
    return {
      ...response,
      items: (response.items ?? []).map(account => keepNewerUpstreamBalance(currentByID.get(account.id), account))
    }
  },
  initialParams: {
    ...savedAccountFilters,
    lite: '1',
    include_scheduler_score: shouldIncludeSchedulerScore() ? '1' : '0',
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order
  }
})

const activeFilterCount = computed(() =>
  [params.platform, params.type, params.status, params.privacy_mode, params.group]
    .filter(value => value !== '' && value != null).length
)

const buildAccountFiltersSnapshot = (): AccountFilterState => ({
  platform: normalizeAccountFilterValue(params.platform),
  type: normalizeAccountFilterValue(params.type),
  status: normalizeAccountFilterValue(params.status),
  privacy_mode: normalizeAccountFilterValue(params.privacy_mode),
  group: normalizeAccountFilterValue(params.group),
  search: normalizeAccountFilterValue(params.search)
})

const saveAccountFiltersToStorage = () => {
  try {
    localStorage.setItem(ACCOUNT_FILTERS_STORAGE_KEY, JSON.stringify(buildAccountFiltersSnapshot()))
  } catch (e) {
    console.error('Failed to save account filters:', e)
  }
}

watch(
  () => [
    params.platform,
    params.type,
    params.status,
    params.privacy_mode,
    params.group,
    params.search
  ],
  () => {
    saveAccountFiltersToStorage()
  },
  { flush: 'sync' }
)

const {
  selectedSet,
  selectedIds: selIds,
  allVisibleSelected,
  isSelected,
  setSelectedIds,
  select,
  deselect,
  toggle: toggleSel,
  clear: clearSelectedIds,
  removeMany: removeSelectedAccounts,
  toggleVisible,
  selectVisible: selectCurrentPage,
  batchUpdate
} = useTableSelection<AccountListItem>({
  rows: accounts,
  getId: (account) => account.id
})

const selectingAllResults = ref(false)
const selectedAllResultIDs = ref<Set<number> | null>(null)
const selectionRequestVersion = ref(0)
const allResultsSelected = computed(() => {
  const snapshot = selectedAllResultIDs.value
  if (!snapshot || snapshot.size === 0 || snapshot.size !== selectedSet.value.size) return false
  return Array.from(snapshot).every(id => selectedSet.value.has(id))
})

const clearSelection = () => {
  selectionRequestVersion.value++
  selectingAllResults.value = false
  selectedAllResultIDs.value = null
  clearSelectedIds()
}

const selectPage = () => {
  selectCurrentPage()
}

const swipeVirtualContext: SwipeSelectVirtualContext = {
  getVirtualizer: () => dataTableRef.value?.virtualizer ?? null,
  getSortedData: () => dataTableRef.value?.sortedData ?? accounts.value,
  getRowId: (row: any) => row.id,
}

useSwipeSelect(accountTableRef, {
  isSelected,
  select,
  deselect,
  batchUpdate
}, swipeVirtualContext)

const resetAutoRefreshCache = () => {
  autoRefreshETag.value = null
  upstreamBillingRateETag.value = null
}

type AccountLoadOptions = {
  refreshTodayStats?: boolean
}

const load = async (options: AccountLoadOptions = {}) => {
  const requestParams = params as any
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = false
  requestParams.lite = '1'
  await baseLoad()
  if (options.refreshTodayStats !== false) await refreshTodayStatsBatch()
}

const reload = async () => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = false
  await baseReload()
  await refreshTodayStatsBatch()
}

const buildUpstreamBillingRateFilters = () => {
  const rawParams = toRaw(params) as Record<string, unknown>
  return {
    platform: typeof rawParams.platform === 'string' ? rawParams.platform : '',
    type: typeof rawParams.type === 'string' ? rawParams.type : '',
    status: typeof rawParams.status === 'string' ? rawParams.status : '',
    group: typeof rawParams.group === 'string' ? rawParams.group : '',
    search: typeof rawParams.search === 'string' ? rawParams.search : '',
    privacy_mode: typeof rawParams.privacy_mode === 'string' ? rawParams.privacy_mode : '',
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order
  }
}

const sameAccountIDOrder = (left: number[], right: number[]) =>
  left.length === right.length && left.every((id, index) => id === right[index])

const upstreamBillingRateContextKey = () => JSON.stringify({
  page: pagination.page,
  pageSize: pagination.page_size,
  filters: buildUpstreamBillingRateFilters()
})

const applyUpstreamBillingRateSnapshots = async (
  result: NonNullable<Awaited<ReturnType<typeof adminAPI.accounts.getUpstreamBillingRatesWithEtag>>['data']>
) => {
  const nextIDs = result.items.map(item => item.account_id)
  const currentIDs = accounts.value.map(account => account.id)

  // The compact response cannot fill a row that crossed a page boundary.
  // Only that case needs the expensive, full account-list request.
  if (result.total !== pagination.total || !sameAccountIDOrder(nextIDs, currentIDs)) {
    try {
      await load({ refreshTodayStats: false })
    } catch (error) {
      console.error('Failed to reconcile upstream billing sort:', error)
    }
    return
  }

  const itemsByID = new Map(result.items.map(item => [item.account_id, item]))
  let changed = false
  const nextAccounts = accounts.value.map(account => {
    const item = itemsByID.get(account.id)
    if (!item) return account
    const nextSnapshot = item.snapshot ?? null
    const previousSnapshot = account.extra?.upstream_billing_probe ?? null
    if (JSON.stringify(previousSnapshot) === JSON.stringify(nextSnapshot)) return account

    const nextExtra = { ...(account.extra ?? {}) }
    if (nextSnapshot) nextExtra.upstream_billing_probe = nextSnapshot
    else delete nextExtra.upstream_billing_probe
    const nextAccount = {
      ...account,
      ...(typeof nextSnapshot?.synced_rate_multiplier === 'number'
        ? { rate_multiplier: nextSnapshot.synced_rate_multiplier }
        : {}),
      extra: nextExtra
    }
    syncAccountRefs(nextAccount)
    changed = true
    return nextAccount
  })

  if (changed) {
    accounts.value = nextAccounts
    upstreamBillingNow.value = Date.now()
  }
}

const refreshUpstreamBillingRates = async (force = false) => {
  if (upstreamBillingRateRefreshing.value || loading.value || accounts.value.length === 0) return
  if (!force && (
    probingUpstreamBilling.size > 0 ||
    isAnyModalOpen.value ||
    menu.show ||
    showAccountToolsDropdown.value ||
    showAutoRefreshDropdown.value ||
    (typeof document !== 'undefined' && document.hidden)
  )) return

  const controller = new AbortController()
  upstreamBillingRateAbortController = controller
  upstreamBillingRateRefreshing.value = true
  try {
    syncAccountListDerivedParams()
    const requestContextKey = upstreamBillingRateContextKey()
    const result = await adminAPI.accounts.getUpstreamBillingRatesWithEtag(
      pagination.page,
      pagination.page_size,
      buildUpstreamBillingRateFilters(),
      { etag: force ? null : upstreamBillingRateETag.value, signal: controller.signal }
    )
    if (loading.value || requestContextKey !== upstreamBillingRateContextKey()) return
    if (result.etag) upstreamBillingRateETag.value = result.etag
    if (!result.notModified && result.data) await applyUpstreamBillingRateSnapshots(result.data)
  } catch (error) {
    const refreshError = error as { name?: string; code?: string }
    if (refreshError.name !== 'AbortError' && refreshError.name !== 'CanceledError' && refreshError.code !== 'ERR_CANCELED') {
      console.error('Failed to refresh upstream billing rates:', error)
    }
  } finally {
    if (upstreamBillingRateAbortController === controller) upstreamBillingRateAbortController = null
    upstreamBillingRateRefreshing.value = false
  }
}

useIntervalFn(() => { void refreshUpstreamBillingRates() }, 5 * 60_000, { immediate: false })

let upstreamBalanceRefreshPending = false
const upstreamBalanceContextKey = () => JSON.stringify({
  page: pagination.page,
  pageSize: pagination.page_size,
  filters: buildUpstreamBillingRateFilters(),
  ids: accounts.value.map(account => account.id)
})

const upstreamBalanceLabel = (account: AccountListItem): string => {
  const snapshot = account.extra?.upstream_account_balance
  if (!snapshot && canRefreshUpstreamBalance(account) && (upstreamBalanceRefreshing.value || upstreamBalanceRowRequests.has(account.id))) {
    return t('admin.accounts.upstreamBalance.refreshing')
  }
  return formatUpstreamAccountBalance(snapshot, t)
}

const upstreamBalanceUpdatedAt = (account: AccountListItem): string => {
  const fetchedAt = account.extra?.upstream_account_balance?.fetched_at
  if (!fetchedAt) return ''
  const timestamp = Date.parse(fetchedAt)
  if (!Number.isFinite(timestamp)) return ''
  return t('admin.accounts.upstreamBalance.updatedAt', { value: formatDateTime(new Date(timestamp)) })
}

const upstreamBalanceTitle = (account: AccountListItem): string => {
  const snapshot = account.extra?.upstream_account_balance
  return [snapshot?.error || upstreamBalanceLabel(account), upstreamBalanceUpdatedAt(account)].filter(Boolean).join('\n')
}

const canRefreshUpstreamBalance = (account: AccountListItem): boolean =>
  account.type === 'apikey' || account.type === 'upstream'

function keepNewerUpstreamBalance<T extends Account>(current: Account | undefined, incoming: T): T {
  const balance = current?.extra?.upstream_account_balance
  if (!balance) return incoming

  const incomingBalance = incoming.extra?.upstream_account_balance
  // A newer account update may have deliberately cleared the snapshot after a credentials change.
  const incomingTimestamp = incomingBalance?.fetched_at ?? incoming.updated_at
  if (!(Date.parse(balance.fetched_at) > Date.parse(incomingTimestamp))) return incoming
  return { ...incoming, extra: { ...incoming.extra, upstream_account_balance: balance } }
}

const applyUpstreamBalanceItems = (items: UpstreamAccountBalanceItem[]) => {
  const snapshots = new Map(items.map(item => [item.account_id, item.snapshot]))
  let changed = false
  const nextAccounts = accounts.value.map(account => {
    const snapshot = snapshots.get(account.id)
    const current = account.extra?.upstream_account_balance
    if (!snapshot || (current && Date.parse(current.fetched_at) > Date.parse(snapshot.fetched_at)) ||
      JSON.stringify(current) === JSON.stringify(snapshot)) return account
    changed = true
    const next = {
      ...account,
      extra: { ...(account.extra ?? {}), upstream_account_balance: snapshot }
    }
    syncAccountRefs(next)
    return next
  })
  if (changed) {
    accounts.value = nextAccounts
    upstreamBillingNow.value = Date.now()
  }
}

const refreshUpstreamAccountBalance = async (account: AccountListItem) => {
  if (!canRefreshUpstreamBalance(account) || upstreamBalanceRowRequests.has(account.id)) return
  const controller = new AbortController()
  upstreamBalanceRowRequests.set(account.id, controller)
  // An in-flight batch can still return an earlier snapshot for this row.
  if (upstreamBalanceRefreshing.value) upstreamBalanceBatchSkipIDs.add(account.id)
  try {
    const { items } = await adminAPI.accounts.refreshUpstreamAccountBalances([account.id], true, { signal: controller.signal })
    if (controller.signal.aborted || !accounts.value.some(row => row.id === account.id)) return
    const item = items.find(entry => entry.account_id === account.id)
    if (item?.snapshot) applyUpstreamBalanceItems([item])
    if (item?.snapshot?.status !== 'ok') {
      appStore.showError(item?.error || item?.snapshot?.error || t('admin.accounts.upstreamBalance.failed'))
    }
  } catch (error) {
    if (!controller.signal.aborted) {
      appStore.showError(extractApiErrorMessage(error, t('admin.accounts.upstreamBalance.failed')))
    }
  } finally {
    upstreamBalanceRowRequests.delete(account.id)
  }
}

const refreshUpstreamAccountBalances = async (force = false) => {
  if (hiddenColumns.has('upstream_balance') || accounts.value.length === 0) return
  if (upstreamBalanceRefreshing.value) {
    upstreamBalanceRefreshPending = true
    return
  }
  const accountIDs = accounts.value
    .filter(account => canRefreshUpstreamBalance(account) && !upstreamBalanceRowRequests.has(account.id))
    .map(account => account.id)
  if (accountIDs.length === 0) return

  const requestVersion = ++upstreamBalanceRequestVersion
  const requestContextKey = upstreamBalanceContextKey()
  const controller = new AbortController()
  upstreamBalanceBatchSkipIDs = new Set()
  upstreamBalanceAbortController = controller
  upstreamBalanceRefreshing.value = true
  try {
    const refreshedItems: UpstreamAccountBalanceItem[] = []
    for (let index = 0; index < accountIDs.length; index += 50) {
      const chunk = accountIDs.slice(index, index + 50).filter(id => !upstreamBalanceBatchSkipIDs.has(id))
      if (chunk.length === 0) continue
      const result = await adminAPI.accounts.refreshUpstreamAccountBalances(chunk, force, { signal: controller.signal })
      refreshedItems.push(...result.items)
    }
    if (controller.signal.aborted) return
    if (requestVersion !== upstreamBalanceRequestVersion || requestContextKey !== upstreamBalanceContextKey()) {
      upstreamBalanceRefreshPending = true
      return
    }

    applyUpstreamBalanceItems(refreshedItems.filter(item => !upstreamBalanceBatchSkipIDs.has(item.account_id)))
  } catch (error) {
    const refreshError = error as { name?: string; code?: string }
    if (refreshError.name !== 'AbortError' && refreshError.name !== 'CanceledError' && refreshError.code !== 'ERR_CANCELED') {
      console.error('Failed to refresh upstream account balances:', error)
    }
  } finally {
    if (upstreamBalanceAbortController === controller) upstreamBalanceAbortController = null
    upstreamBalanceRefreshing.value = false
    if (upstreamBalanceRefreshPending && !controller.signal.aborted) {
      upstreamBalanceRefreshPending = false
      setTimeout(() => { void refreshUpstreamAccountBalances() }, 0)
    }
  }
}

useIntervalFn(() => { void refreshUpstreamAccountBalances() }, 10 * 60_000, { immediate: false })

const debouncedReload = () => {
  clearSelection()
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = true
  baseDebouncedReload()
}

const handlePageChange = (page: number) => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = true
  baseHandlePageChange(page)
}

const handlePageSizeChange = (size: number) => {
  syncAccountListDerivedParams()
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = true
  baseHandlePageSizeChange(size)
}

const handleSort = (key: string, order: AccountSortOrder) => {
  sortState.sort_by = key
  sortState.sort_order = order
  try {
    localStorage.setItem(ACCOUNT_SORT_STORAGE_KEY, JSON.stringify({ key, order }))
  } catch (error) {
    console.warn('Failed to persist account sort state:', error)
  }
  const requestParams = params as any
  requestParams.sort_by = key
  requestParams.sort_order = order
  syncAccountListDerivedParams()
  pagination.page = 1
  hasPendingListSync.value = false
  resetAutoRefreshCache()
  pendingTodayStatsRefresh.value = true
  load()
}

const handleAccountSort = (sort: PDataTableSort | null) => {
  if (!sort) return
  handleSort(sort.key, sort.direction)
}

const handleMobileSortOption = (key: string) => {
  if (!mobileSortableColumns.value.some((column) => column.key === key)) return
  const order: AccountSortOrder = key === sortState.sort_by && sortState.sort_order === 'desc' ? 'asc' : 'desc'
  showMobileSortMenu.value = false
  handleSort(key, order)
}

watch(loading, (isLoading, wasLoading) => {
  if (wasLoading && !isLoading) {
    upstreamBillingNow.value = Date.now()
  }
  if (wasLoading && !isLoading && pendingTodayStatsRefresh.value) {
    pendingTodayStatsRefresh.value = false
    refreshTodayStatsBatch().catch((error) => {
      console.error('Failed to refresh account today stats after table load:', error)
    })
  }
})

watch(() => accounts.value.map((row) => `${row.id}:${row.updated_at ?? ''}`).join('|'), () => {
  const rows = accounts.value
  const visibleIDs = new Set(rows.map((row) => String(row.id)))
  usageBatchByAccountId.value = Object.fromEntries(
    Object.entries(usageBatchByAccountId.value).filter(([key]) => visibleIDs.has(key))
  )
  usageBatchErrorByAccountId.value = Object.fromEntries(
    Object.entries(usageBatchErrorByAccountId.value).filter(([key]) => visibleIDs.has(key))
  )
  usageBatchLoadingByAccountId.value = Object.fromEntries(
    Object.entries(usageBatchLoadingByAccountId.value).filter(([key]) => visibleIDs.has(key))
  )
  usageBatchRequestTokenByAccountId.value = Object.fromEntries(
    Object.entries(usageBatchRequestTokenByAccountId.value).filter(([key]) => visibleIDs.has(key))
  )
  if (rows.length > 0 && !hiddenColumns.has('upstream_balance')) {
    void refreshUpstreamAccountBalances()
  }
})

const isAnyModalOpen = computed(() => {
  return (
    showCreate.value ||
    showEdit.value ||
    showSync.value ||
    showImportData.value ||
    showExportDataDialog.value ||
    showBulkEdit.value ||
    showTempUnsched.value ||
    showDeleteDialog.value ||
    showReAuth.value ||
    showTest.value ||
    showStats.value ||
    showSchedulePanel.value ||
    showErrorPassthrough.value ||
    showTLSFingerprintProfiles.value
  )
})

const enterAutoRefreshSilentWindow = () => {
  autoRefreshSilentUntil.value = Date.now() + AUTO_REFRESH_SILENT_WINDOW_MS
  autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
}

const inAutoRefreshSilentWindow = () => {
  return Date.now() < autoRefreshSilentUntil.value
}

const shouldReplaceAutoRefreshRow = (current: Account, next: Account) => {
  return (
    current.updated_at !== next.updated_at ||
    current.current_concurrency !== next.current_concurrency ||
    current.current_window_cost !== next.current_window_cost ||
    current.active_sessions !== next.active_sessions ||
    current.schedulable !== next.schedulable ||
    current.status !== next.status ||
    current.rate_limit_reset_at !== next.rate_limit_reset_at ||
    current.overload_until !== next.overload_until ||
    current.temp_unschedulable_until !== next.temp_unschedulable_until ||
    buildAccountUsageRefreshKey(current) !== buildAccountUsageRefreshKey(next) ||
    buildGrokUsageRefreshKey(current) !== buildGrokUsageRefreshKey(next)
  )
}

const syncAccountRefs = (nextAccount: Account) => {
  if (edAcc.value?.id === nextAccount.id) edAcc.value = nextAccount
  if (reAuthAcc.value?.id === nextAccount.id) reAuthAcc.value = nextAccount
  if (tempUnschedAcc.value?.id === nextAccount.id) tempUnschedAcc.value = nextAccount
  if (deletingAcc.value?.id === nextAccount.id) deletingAcc.value = nextAccount
  if (menu.acc?.id === nextAccount.id) menu.acc = nextAccount
}

const mergeAccountsIncrementally = (nextRows: Account[]) => {
  const currentRows = accounts.value
  const currentByID = new Map(currentRows.map(row => [row.id, row]))
  let changed = nextRows.length !== currentRows.length
  const mergedRows = nextRows.map((nextRow) => {
    const currentRow = currentByID.get(nextRow.id)
    if (!currentRow) {
      changed = true
      return nextRow
    }
    if (shouldReplaceAutoRefreshRow(currentRow, nextRow) ||
      currentRow.extra?.upstream_account_balance?.fetched_at !== nextRow.extra?.upstream_account_balance?.fetched_at) {
      const mergedRow = keepNewerUpstreamBalance(currentRow, nextRow)
      changed = true
      syncAccountRefs(mergedRow)
      return mergedRow
    }
    return currentRow
  })
  if (!changed) {
    for (let i = 0; i < mergedRows.length; i += 1) {
      if (mergedRows[i].id !== currentRows[i]?.id) {
        changed = true
        break
      }
    }
  }
  if (changed) {
    accounts.value = mergedRows
  }
}

const refreshAccountsIncrementally = async () => {
  if (autoRefreshFetching.value) return
  syncAccountListDerivedParams()
  autoRefreshFetching.value = true
  try {
    const result = await adminAPI.accounts.listWithEtag(
      pagination.page,
      pagination.page_size,
      toRaw(params) as {
        platform?: string
        type?: string
        status?: string
        privacy_mode?: string
        group?: string
        search?: string
        lite?: string
        sort_by?: string
        sort_order?: AccountSortOrder

      },
      { etag: autoRefreshETag.value }
    )

    if (result.etag) {
      autoRefreshETag.value = result.etag
    }
    if (!result.notModified && result.data) {
      pagination.total = result.data.total || 0
      pagination.pages = result.data.pages || 0
      mergeAccountsIncrementally(result.data.items || [])
      hasPendingListSync.value = false
    }
    upstreamBillingNow.value = Date.now()

    if (!todayStatsLoading.value && Date.now() >= nextAutomaticTodayStatsAt) {
      await refreshTodayStatsBatch()
    }
  } catch (error) {
    console.error('Auto refresh failed:', error)
  } finally {
    autoRefreshFetching.value = false
  }
}

const handleManualRefresh = async () => {
  await Promise.all([load(), loadUpstreamBillingProbeGlobalState()])
  // Force usage cells to refetch /usage on explicit user refresh.
  usageManualRefreshToken.value += 1
}

const loadUpstreamBillingProbeGlobalState = async () => {
  try {
    const settings = await adminAPI.accounts.getUpstreamBillingProbeSettings()
    upstreamBillingProbeGloballyEnabled.value = settings.enabled
  } catch (error) {
    console.error('Failed to load upstream billing probe settings:', error)
  }
}

const closeAccountToolsDropdown = () => {
  showAccountToolsDropdown.value = false
}

const updateAutoRefreshDropdownPosition = () => {
  if (!autoRefreshTriggerRef.value) return
  autoRefreshDropdownPosition.value = getFloatingPanelPosition(
    autoRefreshTriggerRef.value.getBoundingClientRect(),
    document.documentElement.clientWidth || window.innerWidth,
    window.innerHeight,
    { maxWidth: 224, minComfortableHeight: 220 }
  )
}

const toggleAutoRefreshDropdown = () => {
  const nextVisible = !showAutoRefreshDropdown.value
  showAccountToolsDropdown.value = false
  if (nextVisible) updateAutoRefreshDropdownPosition()
  showAutoRefreshDropdown.value = nextVisible
}

const updateAccountToolsDropdownPosition = () => {
  const trigger = accountToolsTriggerRef.value
  if (!trigger) return

  const position = getFloatingPanelPosition(
    trigger.getBoundingClientRect(),
    document.documentElement.clientWidth || window.innerWidth,
    window.innerHeight
  )
  Object.assign(accountToolsDropdownPosition, position)
}

const toggleAccountToolsDropdown = () => {
  const nextVisible = !showAccountToolsDropdown.value
  showAutoRefreshDropdown.value = false
  if (nextVisible) updateAccountToolsDropdownPosition()
  showAccountToolsDropdown.value = nextVisible
}

const openSyncFromCrs = () => {
  closeAccountToolsDropdown()
  showSync.value = true
}

const openImportData = () => {
  closeAccountToolsDropdown()
  accountToolsTriggerRef.value?.focus({ preventScroll: true })
  showImportData.value = true
}

const openExportDataDialogFromMenu = () => {
  closeAccountToolsDropdown()
  openExportDataDialog()
}

const openErrorPassthrough = () => {
  closeAccountToolsDropdown()
  accountToolsTriggerRef.value?.focus({ preventScroll: true })
  showErrorPassthrough.value = true
}

const openTLSFingerprintProfiles = () => {
  closeAccountToolsDropdown()
  showTLSFingerprintProfiles.value = true
}

const syncPendingListChanges = async () => {
  hasPendingListSync.value = false
  await load()
  // Keep behavior consistent with manual refresh.
  usageManualRefreshToken.value += 1
}

const { pause: pauseAutoRefresh, resume: resumeAutoRefresh } = useIntervalFn(
  async () => {
    if (!autoRefreshEnabled.value) return
    if (document.hidden) return
    if (loading.value || autoRefreshFetching.value) return
    if (isAnyModalOpen.value) return
    if (menu.show || showAccountToolsDropdown.value || showAutoRefreshDropdown.value) return
    if (inAutoRefreshSilentWindow()) {
      autoRefreshCountdown.value = Math.max(
        0,
        Math.ceil((autoRefreshSilentUntil.value - Date.now()) / 1000)
      )
      return
    }

    if (autoRefreshCountdown.value <= 0) {
      autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
      await refreshAccountsIncrementally()
      return
    }

    autoRefreshCountdown.value -= 1
  },
  1000,
  { immediate: false }
)

const GROK_QUOTA_SIGNAL_MAX_AGE_MS = 24 * 60 * 60 * 1000
const GROK_QUOTA_SIGNAL_MAX_FUTURE_SKEW_MS = 5 * 60 * 1000

function firstNonBlankString(...values: unknown[]): string | undefined {
  return values.find((value): value is string => (
    typeof value === 'string' && value.trim().length > 0
  ))
}

function normalizeGrokPlanKey(value: unknown): string {
  if (typeof value !== 'string') return ''
  return value
    .trim()
    .toLowerCase()
    .replace(/[\s_-]+/g, '')
}

function grokPersistedQuotaSnapshot(extra: Record<string, any>): Record<string, any> | undefined {
  const usage = extra.grok_usage_snapshot
  if (usage && typeof usage === 'object' && !Array.isArray(usage)) {
    return usage as Record<string, any>
  }
  const legacy = extra.grok_quota_snapshot
  if (legacy && typeof legacy === 'object' && !Array.isArray(legacy)) {
    return legacy as Record<string, any>
  }
  return undefined
}

function isGrokQuotaTimestampFresh(raw: unknown): boolean {
  const value = String(raw || '').trim()
  if (!value) return false
  const observedAt = Date.parse(value)
  if (!Number.isFinite(observedAt)) return false
  const age = Date.now() - observedAt
  return age <= GROK_QUOTA_SIGNAL_MAX_AGE_MS && age >= -GROK_QUOTA_SIGNAL_MAX_FUTURE_SKEW_MS
}

function isGrok45ResponsesQuotaModel(model: unknown): boolean {
  const value = String(model || '')
    .trim()
    .toLowerCase()
    .replace(/^(x-ai|xai)\//, '')
  return value === 'grok-4.5' || value.startsWith('grok-4.5-')
}

function grokQuotaLooksHeavy(snapshot: Record<string, any> | undefined): boolean {
  const req = Number(snapshot?.requests?.limit ?? 0)
  const tok = Number(snapshot?.tokens?.limit ?? 0)
  return req >= 8300 || tok >= 53_000_000
}

function grok45ResponsesPlanIsHeavy(snapshot: Record<string, any> | undefined): boolean {
  if (!snapshot) return false
  const hint = normalizeGrokPlanKey(snapshot.plan_from_45_responses)
  if (hint === 'supergrokheavy' && isGrokQuotaTimestampFresh(snapshot.plan_from_45_responses_at)) {
    return true
  }
  const observedAt = snapshot.last_headers_seen_at || snapshot.updated_at
  return (
    isGrok45ResponsesQuotaModel(snapshot.model) &&
    isGrokQuotaTimestampFresh(observedAt) &&
    grokQuotaLooksHeavy(snapshot)
  )
}

// JWT / unambiguous credentials outrank snapshots. SuperGrokPro is ambiguous
// (covers SuperGrok and Heavy). 8300/53M only upgrades when the window came
// from grok-4.5 Responses (or a carried 4.5 hint).
function getAccountPlanType(row: any): string | undefined {
  if (!row) return undefined
  if (row.platform === 'grok') {
    const extra = (row.extra || {}) as Record<string, any>
    const billing = extra.grok_billing_snapshot as Record<string, any> | undefined
    const usage = extra.grok_usage_snapshot as Record<string, any> | undefined
    const legacyQuota = extra.grok_quota_snapshot as Record<string, any> | undefined
    const quota = grokPersistedQuotaSnapshot(extra)
    const cred = firstNonBlankString(row.credentials?.subscription_tier)
    const credKey = normalizeGrokPlanKey(cred)
    if (credKey && credKey !== 'supergrokpro') {
      return cred
    }
    if (
      grok45ResponsesPlanIsHeavy(quota) &&
      (credKey === 'supergrokpro' ||
        normalizeGrokPlanKey(billing?.plan) === 'supergrok' ||
        normalizeGrokPlanKey(billing?.plan) === 'supergrokpro')
    ) {
      return 'SuperGrok Heavy'
    }
    if (credKey === 'supergrokpro') {
      return firstNonBlankString(billing?.plan) || 'SuperGrok'
    }
    return firstNonBlankString(
      billing?.plan,
      usage?.subscription_tier,
      legacyQuota?.subscription_tier,
      extra.subscription_tier,
      row.credentials?.plan_type,
      row.parent_plan_type
    )
  }
  return firstNonBlankString(row.credentials?.plan_type, row.parent_plan_type)
}

function getOpenAIAuthMode(row: any): string | undefined {
  if (!row || row.platform !== 'openai' || row.type !== 'oauth') return undefined
  const authMode = row.credentials?.auth_mode
  return typeof authMode === 'string' && authMode.trim() ? authMode : undefined
}

// Antigravity 订阅等级辅助函数
function getAntigravityTierFromRow(row: any): string | null {
  if (row.platform !== 'antigravity') return null
  const extra = row.extra as Record<string, unknown> | undefined
  if (!extra) return null
  const lca = extra.load_code_assist as Record<string, unknown> | undefined
  if (!lca) return null
  const paid = lca.paidTier as Record<string, unknown> | undefined
  if (paid && typeof paid.id === 'string') return paid.id
  const current = lca.currentTier as Record<string, unknown> | undefined
  if (current && typeof current.id === 'string') return current.id
  return null
}

function getAntigravityTierLabel(row: any): string | null {
  const tier = getAntigravityTierFromRow(row)
  switch (tier) {
    case 'free-tier': return t('admin.accounts.tier.free')
    case 'g1-pro-tier': return t('admin.accounts.tier.pro')
    case 'g1-ultra-tier': return t('admin.accounts.tier.ultra')
    default: return null
  }
}

// 账号显示邮箱:优先账号自身(extra/credentials),影子账号回退母账号 parent_email。
// 供名称单元格 v-if/标题/文本三处共用,避免同一回退链在模板里重复三次。
function accountDisplayEmail(row: any): string {
  return row.extra?.email_address || row.extra?.email || row.credentials?.email || row.parent_email || ''
}

function accountHomepageUrl(row: Account): string {
  if (row.type !== 'apikey' || typeof row.credentials?.base_url !== 'string') return ''
  const baseUrl = sanitizeUrl(row.credentials.base_url)
  return baseUrl ? new URL(baseUrl).origin : ''
}

type OpenAICompactBadgeState = 'active' | 'blocked' | 'auto'

function getOpenAICompactState(row: any): OpenAICompactBadgeState | null {
  if (row.platform !== 'openai' || (row.type !== 'oauth' && row.type !== 'apikey')) return null
  const extra = row.extra as Record<string, unknown> | undefined
  const mode = typeof extra?.openai_compact_mode === 'string' ? extra.openai_compact_mode : 'auto'
  if (mode === 'force_on') return 'active'
  if (mode === 'force_off') return 'blocked'
  if (typeof extra?.openai_compact_supported === 'boolean') {
    return extra.openai_compact_supported ? 'active' : 'blocked'
  }
  return 'auto'
}

function getOpenAICompactMeta(row: any): { label: string; className: string; dotClass: string } | null {
  const state = getOpenAICompactState(row)
  if (!state) return null
  switch (state) {
    case 'active':
      return {
        label: t('admin.accounts.openai.compactSupported'),
        className: 'text-emerald-600 dark:text-emerald-300',
        dotClass: 'bg-emerald-500'
      }
    case 'blocked':
      return {
        label: t('admin.accounts.openai.compactUnsupported'),
        className: 'text-rose-600 dark:text-rose-300',
        dotClass: 'bg-rose-500'
      }
    case 'auto':
      return {
        label: t('admin.accounts.openai.compactAuto'),
        className: 'text-slate-500 dark:text-slate-400',
        dotClass: 'bg-slate-300 dark:bg-slate-500'
      }
  }
}

function getOpenAICompactTitle(row: any): string {
  const extra = row.extra as Record<string, unknown> | undefined
  const checkedAt = typeof extra?.openai_compact_checked_at === 'string' ? extra.openai_compact_checked_at : ''
  const label = getOpenAICompactMeta(row)?.label || ''
  if (!checkedAt) return label
  return `${label} | ${t('admin.accounts.openai.compactLastChecked')}: ${formatDateTime(new Date(checkedAt))}`
}

function getAntigravityTierClass(row: any): string {
  const tier = getAntigravityTierFromRow(row)
  switch (tier) {
    case 'free-tier': return 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300'
    case 'g1-pro-tier': return 'bg-blue-100 text-blue-600 dark:bg-blue-900/40 dark:text-blue-300'
    case 'g1-ultra-tier': return 'bg-cyan-100 text-cyan-700 dark:bg-cyan-900/40 dark:text-cyan-300'
    default: return ''
  }
}

// All available columns
const allColumns = computed(() => {
  const c = [
    { key: 'select', label: '', sortable: false },
    { key: 'name', label: t('admin.accounts.columns.name'), sortable: true },
    { key: 'id', label: t('admin.accounts.columns.id'), sortable: true },
    { key: 'platform_type', label: t('admin.accounts.columns.platformType'), sortable: false },
    { key: 'capacity', label: t('admin.accounts.columns.capacity'), sortable: false },
    { key: 'status', label: t('admin.accounts.columns.status'), sortable: true },
    { key: 'schedulable', label: t('admin.accounts.columns.schedulable'), sortable: true },
    { key: 'today_stats', label: t('admin.accounts.columns.todayStats'), sortable: false }
  ]
  if (!authStore.isSimpleMode) {
    c.push({ key: 'groups', label: t('admin.accounts.columns.groups'), sortable: false })
  }
  c.push({ key: 'usage', label: t('admin.accounts.columns.usageWindows'), sortable: false })
  c.push(
    { key: 'proxy', label: t('admin.accounts.columns.proxy'), sortable: false },
    { key: 'priority', label: t('admin.accounts.columns.priority'), sortable: true },
    { key: 'scheduler_score', label: t('admin.accounts.columns.schedulerScore'), sortable: false },
    { key: 'rate_multiplier', label: t('admin.accounts.columns.billingRateMultiplier'), sortable: true },
    { key: 'upstream_billing_rate', label: t('admin.accounts.columns.upstreamBillingRate'), sortable: true },
    { key: 'upstream_balance', label: t('admin.accounts.columns.upstreamBalance'), sortable: false },
    { key: 'last_used_at', label: t('admin.accounts.columns.lastUsed'), sortable: true },
    { key: 'created_at', label: t('admin.accounts.columns.createdAt'), sortable: true },
    { key: 'expires_at', label: t('admin.accounts.columns.expiresAt'), sortable: true },
    { key: 'notes', label: t('admin.accounts.columns.notes'), sortable: false },
    { key: 'actions', label: t('admin.accounts.columns.actions'), sortable: false }
  )
  return c
})

const mobileSortableColumns = computed(() => allColumns.value.filter((column) => column.sortable))
const mobileSortLabel = computed(() => {
  const column = mobileSortableColumns.value.find((item) => item.key === sortState.sort_by)
  return `${column?.label ?? sortState.sort_by} ${sortState.sort_order === 'asc' ? '↑' : '↓'}`
})

// Columns that can be toggled (exclude select, name, and actions)
const toggleableColumns = computed(() =>
  allColumns.value.filter(col => col.key !== 'select' && col.key !== 'name' && col.key !== 'actions')
)

// Filtered columns based on visibility
const cols = computed(() =>
  allColumns.value.filter(col =>
    col.key === 'select' || col.key === 'name' || col.key === 'actions' || !hiddenColumns.has(col.key)
  )
)

const passionColumns = computed<PDataTableColumn<AccountListItem>[]>(() =>
  cols.value.map((column) => ({
    key: column.key,
    label: column.label,
    sortable: column.sortable,
    mobileRole: (
      column.key === 'name'
        ? 'identity'
        : column.key === 'status'
          ? 'status'
          : column.key === 'actions'
            ? 'actions'
            : column.key === 'select'
              ? 'hidden'
              : ['capacity', 'schedulable', 'last_used_at', 'upstream_balance'].includes(column.key)
                ? 'summary'
                : 'detail'
    ) as PDataTableColumn<AccountListItem>['mobileRole'],
  })),
)

const accountDetailLoading = new Set<number>()
const loadAccountDetails = async (account: Pick<AccountListItem, 'id'>): Promise<Account | null> => {
  if (accountDetailLoading.has(account.id)) return null
  accountDetailLoading.add(account.id)
  try {
    return await adminAPI.accounts.getById(account.id)
  } catch (error) {
    console.error('Failed to load account details:', error)
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
    return null
  } finally {
    accountDetailLoading.delete(account.id)
  }
}

const handleEdit = async (a: AccountListItem) => {
  const account = await loadAccountDetails(a)
  if (!account) return
  edAcc.value = account
  showEdit.value = true
}
const accountMenuFocus = ref<'first' | 'last' | 'pointer'>('first')
const openMenu = (a: Account, e: MouseEvent | KeyboardEvent) => {
  if (menu.show && rowMenuTrigger.value === e.currentTarget && e.type === 'click') {
    menu.show = false
    return
  }
  accountMenuFocus.value = e instanceof KeyboardEvent && e.key === 'ArrowUp' ? 'last' : e.detail ? 'pointer' : 'first'
  menu.acc = a
  const target = e.currentTarget as HTMLElement
  rowMenuTrigger.value = target
  menu.anchorRect = target.getBoundingClientRect()
  menu.show = true
}
const toggleSelectAllVisible = (event: Event) => {
  const target = event.target as HTMLInputElement
  toggleVisible(target.checked)
}
const handleBulkDelete = async () => {
  const accountIds = [...selIds.value]
  if (!accountIds.length || !await ask({
    action: t('admin.accounts.bulkActions.delete'),
    message: t('admin.accounts.bulkActions.confirmDelete', { count: accountIds.length })
  })) return
  try {
    const result = await adminAPI.accounts.batchDelete(accountIds)
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkActions.partialSuccess', {
        success: result.success,
        failed: result.failed
      }))
      setSelectedIds(result.failed_ids?.length ? result.failed_ids : accountIds)
    } else {
      appStore.showSuccess(t('admin.accounts.bulkActions.deleteSuccess', { count: result.success }))
      clearSelection()
    }
    await reload()
  } catch (error) {
    console.error('Failed to bulk delete accounts:', error)
    appStore.showError(String(error))
  }
}
const handleBulkResetStatus = async () => {
  const accountIds = [...selIds.value]
  if (!accountIds.length || !await ask({
    action: t('admin.accounts.bulkActions.resetStatus'),
    message: t('admin.accounts.bulkActions.selected', { count: accountIds.length }), tone: 'neutral'
  })) return
  try {
    const result = await adminAPI.accounts.batchClearError(accountIds)
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkActions.partialSuccess', { success: result.success, failed: result.failed }))
    } else {
      appStore.showSuccess(t('admin.accounts.bulkActions.resetStatusSuccess', { count: result.success }))
      clearSelection()
    }
    reload()
  } catch (error) {
    console.error('Failed to bulk reset status:', error)
    appStore.showError(String(error))
  }
}
const handleBulkRefreshToken = async () => {
  const accountIds = [...selIds.value]
  if (!accountIds.length || !await ask({
    action: t('admin.accounts.bulkActions.refreshToken'),
    message: t('admin.accounts.bulkActions.selected', { count: accountIds.length }), tone: 'neutral'
  })) return
  try {
    const result = await adminAPI.accounts.batchRefresh(accountIds)
    if (result.failed > 0) {
      appStore.showError(t('admin.accounts.bulkActions.partialSuccess', { success: result.success, failed: result.failed }))
      const failedIds = result.errors?.map(error => error.account_id) ?? []
      setSelectedIds(failedIds.length > 0 ? failedIds : accountIds)
    } else {
      appStore.showSuccess(t('admin.accounts.bulkActions.refreshTokenSuccess', { count: result.success }))
      clearSelection()
    }
    reload()
  } catch (error) {
    console.error('Failed to bulk refresh token:', error)
    appStore.showError(String(error))
  }
}
const handleBulkProbeUpstreamBilling = async () => {
  const accountIDs = [...selIds.value]
  if (accountIDs.length === 0) {
    appStore.showError(t('admin.accounts.upstreamBilling.noEligibleAccounts'))
    return
  }
  if (accountIDs.length > 20) {
    appStore.showError(t('admin.accounts.upstreamBilling.batchLimit'))
    return
  }
  accountIDs.forEach(id => probingUpstreamBilling.add(id))
  try {
    const results = await adminAPI.accounts.probeUpstreamBillingBatch(accountIDs)
    results.forEach(result => {
      if (result.snapshot) {
        patchUpstreamBillingSnapshot(result.account_id, result.snapshot)
      }
    })
    const failed = results.filter(result => result.error).length
    if (failed > 0) {
      appStore.showError(t('admin.accounts.upstreamBilling.batchPartial', { success: results.length - failed, failed }))
    } else {
      appStore.showSuccess(t('admin.accounts.upstreamBilling.batchCompleted', { count: results.length }))
    }
  } catch (error) {
    console.error('Failed to probe upstream billing in batch:', error)
    appStore.showError(extractApiErrorMessage(error, t('admin.accounts.upstreamBilling.probeFailed')))
  } finally {
    accountIDs.forEach(id => probingUpstreamBilling.delete(id))
  }
}
const updateSchedulableInList = (accountIds: number[], schedulable: boolean) => {
  if (accountIds.length === 0) return
  const idSet = new Set(accountIds)
  accounts.value = accounts.value.map((account) => (idSet.has(account.id) ? { ...account, schedulable } : account))
}
const normalizeBulkSchedulableResult = (
  result: {
    success?: number
    failed?: number
    success_ids?: number[]
    failed_ids?: number[]
    results?: Array<{ account_id: number; success: boolean }>
  },
  accountIds: number[]
) => {
  const responseSuccessIds = Array.isArray(result.success_ids) ? result.success_ids : []
  const responseFailedIds = Array.isArray(result.failed_ids) ? result.failed_ids : []
  if (responseSuccessIds.length > 0 || responseFailedIds.length > 0) {
    return {
      successIds: responseSuccessIds,
      failedIds: responseFailedIds,
      successCount: typeof result.success === 'number' ? result.success : responseSuccessIds.length,
      failedCount: typeof result.failed === 'number' ? result.failed : responseFailedIds.length,
      hasIds: true,
      hasCounts: true
    }
  }

  const results = Array.isArray(result.results) ? result.results : []
  if (results.length > 0) {
    const successIds = results.filter(item => item.success).map(item => item.account_id)
    const failedIds = results.filter(item => !item.success).map(item => item.account_id)
    return {
      successIds,
      failedIds,
      successCount: typeof result.success === 'number' ? result.success : successIds.length,
      failedCount: typeof result.failed === 'number' ? result.failed : failedIds.length,
      hasIds: true,
      hasCounts: true
    }
  }

  const hasExplicitCounts = typeof result.success === 'number' || typeof result.failed === 'number'
  const successCount = typeof result.success === 'number' ? result.success : 0
  const failedCount = typeof result.failed === 'number' ? result.failed : 0
  if (hasExplicitCounts && failedCount === 0 && successCount === accountIds.length && accountIds.length > 0) {
    return {
      successIds: accountIds,
      failedIds: [],
      successCount,
      failedCount,
      hasIds: true,
      hasCounts: true
    }
  }

  return {
    successIds: [],
    failedIds: [],
    successCount,
    failedCount,
    hasIds: false,
    hasCounts: hasExplicitCounts
  }
}
const handleBulkToggleSchedulable = async (schedulable: boolean) => {
  const accountIds = [...selIds.value]
  try {
    const result = await adminAPI.accounts.bulkUpdate(accountIds, { schedulable })
    const { successIds, failedIds, successCount, failedCount, hasIds, hasCounts } = normalizeBulkSchedulableResult(result, accountIds)
    if (!hasIds && !hasCounts) {
      appStore.showError(t('admin.accounts.bulkSchedulableResultUnknown'))
      setSelectedIds(accountIds)
      load().catch((error) => {
        console.error('Failed to refresh accounts:', error)
      })
      return
    }
    if (successIds.length > 0) {
      updateSchedulableInList(successIds, schedulable)
    }
    if (successCount > 0 && failedCount === 0) {
      const message = schedulable
        ? t('admin.accounts.bulkSchedulableEnabled', { count: successCount })
        : t('admin.accounts.bulkSchedulableDisabled', { count: successCount })
      appStore.showSuccess(message)
    }
    if (failedCount > 0) {
      const message = hasCounts || hasIds
        ? t('admin.accounts.bulkSchedulablePartial', { success: successCount, failed: failedCount })
        : t('admin.accounts.bulkSchedulableResultUnknown')
      appStore.showError(message)
      setSelectedIds(failedIds.length > 0 ? failedIds : accountIds)
    } else {
      if (hasIds) clearSelection()
      else setSelectedIds(accountIds)
    }
  } catch (error) {
    console.error('Failed to bulk toggle schedulable:', error)
    appStore.showError(t('common.error'))
  }
}
const buildBulkEditFilterSnapshot = () => {
  const rawParams = toRaw(params) as Record<string, unknown>
  const sortOrder: AccountSortOrder = rawParams.sort_order === 'desc' ? 'desc' : 'asc'
  return {
    platform: typeof rawParams.platform === 'string' ? rawParams.platform : '',
    type: typeof rawParams.type === 'string' ? rawParams.type : '',
    status: typeof rawParams.status === 'string' ? rawParams.status : '',
    group: typeof rawParams.group === 'string' ? rawParams.group : '',
    search: typeof rawParams.search === 'string' ? rawParams.search : '',
    privacy_mode: typeof rawParams.privacy_mode === 'string' ? rawParams.privacy_mode : '',
    sort_by: typeof rawParams.sort_by === 'string' ? rawParams.sort_by : '',
    sort_order: sortOrder
  }
}

const handleSelectAllResults = async () => {
  if (selectingAllResults.value || pagination.total === 0) return

  const requestVersion = ++selectionRequestVersion.value
  const filters = buildBulkEditFilterSnapshot()
  selectingAllResults.value = true
  try {
    const ids = await fetchAllAccountIds(
      (page, pageSize, requestFilters) => adminAPI.accounts.list(page, pageSize, requestFilters),
      filters
    )
    if (requestVersion !== selectionRequestVersion.value) return

    setSelectedIds(ids)
    selectedAllResultIDs.value = new Set(ids)
  } catch (error) {
    if (requestVersion !== selectionRequestVersion.value) return
    console.error('Failed to select all account results:', error)
    appStore.showError(t('admin.accounts.bulkActions.selectAllFailed'))
  } finally {
    if (requestVersion === selectionRequestVersion.value) {
      selectingAllResults.value = false
    }
  }
}

const collectSelectionMetadata = (rows: Account[]) => {
  const selectedPlatforms = Array.from(new Set(rows.map(account => account.platform)))
  const selectedTypes = Array.from(new Set(rows.map(account => account.type)))
  return { selectedPlatforms, selectedTypes }
}

const openBulkEditSelected = () => {
  bulkEditTarget.value = {
    mode: 'selected',
    accountIds: [...selIds.value],
    selectedPlatforms: [...selPlatforms.value],
    selectedTypes: [...selTypes.value]
  }
  showBulkEdit.value = true
}

const openBulkEditFiltered = async () => {
  const filters = buildBulkEditFilterSnapshot()
  const preview = await adminAPI.accounts.list(1, 100, filters)
  const { selectedPlatforms, selectedTypes } = collectSelectionMetadata(preview.items)
  bulkEditTarget.value = {
    mode: 'filtered',
    filters,
    previewCount: preview.total,
    selectedPlatforms,
    selectedTypes
  }
  showBulkEdit.value = true
}

const handleBulkUpdated = () => {
  showBulkEdit.value = false
  bulkEditTarget.value = null
  clearSelection()
  reload()
}
const handleDataImported = () => { showImportData.value = false; reload() }
const openWalletTokenFill = (account: Account) => {
  if (!authStore.isAdmin || !['apikey', 'upstream'].includes(account.type)) return
  walletTokenFillAccountId.value = account.id
  showWalletTokenFill.value = true
}
const ACCOUNT_UNGROUPED_GROUP_QUERY_VALUE = 'ungrouped'
const ACCOUNT_PRIVACY_MODE_UNSET_QUERY_VALUE = '__unset__'
const buildAccountQueryFilters = () => ({
  platform: params.platform || '',
  type: params.type || '',
  status: params.status || '',
  group: params.group || '',
  privacy_mode: params.privacy_mode || '',
  search: params.search || '',
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order
})
const accountMatchesCurrentFilters = (account: Account) => {
  const filters = buildAccountQueryFilters()
  if (filters.platform && account.platform !== filters.platform) return false
  if (filters.type && account.type !== filters.type) return false
  if (filters.status) {
    const now = Date.now()
    const rateLimitResetAt = account.rate_limit_reset_at ? new Date(account.rate_limit_reset_at).getTime() : Number.NaN
    const isRateLimited = Number.isFinite(rateLimitResetAt) && rateLimitResetAt > now
    const tempUnschedUntil = account.temp_unschedulable_until ? new Date(account.temp_unschedulable_until).getTime() : Number.NaN
    const isTempUnschedulable = Number.isFinite(tempUnschedUntil) && tempUnschedUntil > now

    if (filters.status === 'active') {
      if (account.status !== 'active' || isRateLimited || isTempUnschedulable || !account.schedulable) return false
    } else if (filters.status === 'rate_limited') {
      if (account.status !== 'active' || !isRateLimited || isTempUnschedulable) return false
    } else if (filters.status === 'temp_unschedulable') {
      if (account.status !== 'active' || !isTempUnschedulable) return false
    } else if (filters.status === 'unschedulable') {
      if (account.status !== 'active' || account.schedulable || isRateLimited || isTempUnschedulable) return false
    } else if (account.status !== filters.status) {
      return false
    }
  }
  if (filters.group) {
    const groupIds = account.group_ids ?? account.groups?.map((group) => group.id) ?? []
    if (filters.group === ACCOUNT_UNGROUPED_GROUP_QUERY_VALUE) {
      if (groupIds.length > 0) return false
    } else if (!groupIds.includes(Number(filters.group))) {
      return false
    }
  }
  const privacyMode = typeof account.extra?.privacy_mode === 'string' ? account.extra.privacy_mode : ''
  if (filters.privacy_mode) {
    if (filters.privacy_mode === ACCOUNT_PRIVACY_MODE_UNSET_QUERY_VALUE) {
      if (privacyMode.trim() !== '') return false
    } else if (privacyMode !== filters.privacy_mode) {
      return false
    }
  }
  const search = String(filters.search || '').trim().toLowerCase()
  if (search && !account.name.toLowerCase().includes(search)) return false
  return true
}
const mergeRuntimeFields = (oldAccount: Account, updatedAccount: Account): Account => ({
  ...updatedAccount,
  current_concurrency: updatedAccount.current_concurrency ?? oldAccount.current_concurrency,
  current_window_cost: updatedAccount.current_window_cost ?? oldAccount.current_window_cost,
  active_sessions: updatedAccount.active_sessions ?? oldAccount.active_sessions
})

const syncPaginationAfterLocalRemoval = () => {
  const nextTotal = Math.max(0, pagination.total - 1)
  pagination.total = nextTotal
  pagination.pages = nextTotal > 0 ? Math.ceil(nextTotal / pagination.page_size) : 0

  const maxPage = Math.max(1, pagination.pages || 1)

  if (pagination.page > maxPage) {
    pagination.page = maxPage
  }
  // 行被本地移除后不立刻全量补页，改为提示用户手动同步。
  hasPendingListSync.value = nextTotal > 0
}

const patchAccountInList = (updatedAccount: Account) => {
  const index = accounts.value.findIndex(account => account.id === updatedAccount.id)
  if (index === -1) return
  const mergedAccount = mergeRuntimeFields(accounts.value[index], updatedAccount)
  if (!accountMatchesCurrentFilters(mergedAccount)) {
    accounts.value = accounts.value.filter(account => account.id !== mergedAccount.id)
    syncPaginationAfterLocalRemoval()
    removeSelectedAccounts([mergedAccount.id])
    if (menu.acc?.id === mergedAccount.id) {
      menu.show = false
      menu.acc = null
    }
    return
  }
  const nextAccounts = [...accounts.value]
  nextAccounts[index] = mergedAccount
  accounts.value = nextAccounts
  syncAccountRefs(mergedAccount)
}
const patchUpstreamBillingSnapshot = (accountID: number, snapshot: UpstreamBillingProbeSnapshot) => {
  const account = accounts.value.find(item => item.id === accountID)
  if (!account) return
  upstreamBillingNow.value = Date.now()
  patchAccountInList({
    ...account,
    ...(typeof snapshot.synced_rate_multiplier === 'number'
      ? { rate_multiplier: snapshot.synced_rate_multiplier }
      : {}),
    extra: { ...account.extra, upstream_billing_probe: snapshot }
  })
}
const handleProbeUpstreamBilling = async (account: Account) => {
  if (probingUpstreamBilling.has(account.id)) return
  probingUpstreamBilling.add(account.id)
  try {
    const result = await adminAPI.accounts.probeUpstreamBilling(account.id)
    if (result.snapshot) {
      patchUpstreamBillingSnapshot(account.id, result.snapshot)
    }
  } catch (error) {
    console.error('Failed to probe upstream billing:', error)
    appStore.showError(extractApiErrorMessage(error, t('admin.accounts.upstreamBilling.probeFailed')))
  } finally {
    probingUpstreamBilling.delete(account.id)
  }
}
const handleAccountUpdated = (updatedAccount: Account) => {
  patchAccountInList(updatedAccount)
  enterAutoRefreshSilentWindow()
}
const handleAccountError = ({ id, message }: { id: number; message: string }) => {
  const account = accounts.value.find(item => item.id === id)
  if (account) handleAccountUpdated({ ...account, status: 'error', schedulable: false, error_message: message })
}
const syncUpstreamGroup = async (account: AccountListItem) => {
  if (syncingUpstreamGroup.has(account.id)) return
  syncingUpstreamGroup.add(account.id)
  try {
    const fields = await adminAPI.accounts.previewUpstreamGroup({ account_id: account.id })
    if (!fields.name && !fields.notes) {
      appStore.showInfo(t('admin.accounts.upstreamBilling.groupUnavailable'))
      return
    }
    if (fields.name === account.name) delete fields.name
    if (fields.notes === account.notes) delete fields.notes
    if (fields.name || fields.notes) {
      handleAccountUpdated(await adminAPI.accounts.update(account.id, fields))
    }
    appStore.showSuccess(t('admin.accounts.upstreamBilling.groupSynced'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.accounts.upstreamBilling.groupFailed')))
  } finally {
    syncingUpstreamGroup.delete(account.id)
  }
}
const formatExportTimestamp = () => {
  const now = new Date()
  const pad2 = (value: number) => String(value).padStart(2, '0')
  return `${now.getFullYear()}${pad2(now.getMonth() + 1)}${pad2(now.getDate())}${pad2(now.getHours())}${pad2(now.getMinutes())}${pad2(now.getSeconds())}`
}
const openExportDataDialog = () => {
  includeProxyOnExport.value = true
  showExportDataDialog.value = true
}
const handleExportData = async () => {
  if (exportingData.value) return
  exportingData.value = true
  try {
    const dataPayload = await accountExportStepUp.run(() => adminAPI.accounts.exportData(
      selIds.value.length > 0
        ? { ids: selIds.value, includeProxies: includeProxyOnExport.value }
        : {
            includeProxies: includeProxyOnExport.value,
            filters: buildAccountQueryFilters()
          }
    ))
    const timestamp = formatExportTimestamp()
    const filename = `sub2api-account-${timestamp}.json`
    const blob = new Blob([JSON.stringify(dataPayload, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
    // spark 影子账号被后端排除出备份(其凭据透传母账号、调度配置不可经凭据型导入重建);
    // 跳过非零时明确提示用户,避免「下载成功但少了账号」的静默丢失。
    if (dataPayload.skipped_shadows && dataPayload.skipped_shadows > 0) {
      appStore.showWarning(t('admin.accounts.dataExportedSkippedShadows', { count: dataPayload.skipped_shadows }))
    } else {
      appStore.showSuccess(t('admin.accounts.dataExported'))
    }
  } catch (error: any) {
    if (isStepUpCancelled(error)) {
      // 用户主动取消 step-up 验证，静默返回，不弹错误提示。
    } else if (isStepUpBlocked(error)) {
      appStore.showError(
        stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
          ? t('stepUp.adminApiKeyForbidden')
          : t('stepUp.notEnabled')
      )
    } else {
      appStore.showError(error?.message || t('admin.accounts.dataExportFailed'))
    }
  } finally {
    exportingData.value = false
    showExportDataDialog.value = false
  }
}
const accountExportStepUp = useStepUp()
const showAcceptance = ref(false)
const acceptanceAccountIds = ref<number[]>([])
const openAcceptance = (ids: number[]) => {
  if (!authStore.isAdmin || ids.length === 0) return
  acceptanceAccountIds.value = [...new Set(ids)]
  showAcceptance.value = true
}
const openAccountAcceptance = (account: AccountListItem) => openAcceptance([account.id])
const closeTestModal = () => { showTest.value = false; testingAcc.value = null }
const closeStatsModal = async () => {
  showStats.value = false
  statsAcc.value = null
  await nextTick()
  rowMenuTrigger.value?.focus({ preventScroll: true })
}
const closeReAuthModal = () => { showReAuth.value = false; reAuthAcc.value = null }
const handleTest = async (a: AccountListItem) => {
  const account = await loadAccountDetails(a)
  if (!account) return
  testingAcc.value = account
  showTest.value = true
}
const handleViewStats = async (a: AccountListItem) => {
  const account = await loadAccountDetails(a)
  if (!account) return
  statsAcc.value = account
  showStats.value = true
}
const handleSchedule = async (a: Account) => {
  scheduleAcc.value = a
  scheduleModelOptions.value = []
  showSchedulePanel.value = true
  try {
    const models = await adminAPI.accounts.getAvailableModels(a.id)
    scheduleModelOptions.value = models.map((m: ClaudeModel) => ({ value: m.id, label: m.display_name || m.id }))
  } catch {
    scheduleModelOptions.value = []
  }
}
const closeSchedulePanel = () => { showSchedulePanel.value = false; scheduleAcc.value = null; scheduleModelOptions.value = [] }
const handleReAuth = (a: Account) => { reAuthAcc.value = a; showReAuth.value = true }
const duplicatingAccountIDs = new Set<number>()
const handleDuplicateAccount = async (a: Account) => {
  if (duplicatingAccountIDs.has(a.id)) return
  duplicatingAccountIDs.add(a.id)
  try {
    const duplicate = await adminAPI.accounts.duplicate(a.id)
    appStore.showSuccess(t('admin.accounts.duplicateSuccess', { name: duplicate.name }))
    reload()
  } catch (error: any) {
    console.error('Failed to duplicate account:', error)
    appStore.showError(error?.message || t('admin.accounts.duplicateFailed'))
  } finally {
    duplicatingAccountIDs.delete(a.id)
  }
}
const lastManualRefreshAt = new Map<number, number>()
const MANUAL_REFRESH_WARN_INTERVAL_MS = 60_000

const handleRefresh = async (a: Account) => {
  // 只提醒不阻拦：短时间内反复手动刷新可能与后台自动刷新竞争同一份轮换令牌
  const lastAt = lastManualRefreshAt.get(a.id) ?? 0
  if (Date.now() - lastAt < MANUAL_REFRESH_WARN_INTERVAL_MS) {
    appStore.showWarning(t('admin.accounts.refreshTokenFrequentWarning'))
  }
  lastManualRefreshAt.set(a.id, Date.now())
  try {
    const result = await adminAPI.accounts.refreshCredentials(a.id)
    patchAccountInList(result.account)
    enterAutoRefreshSilentWindow()
    if (result.warning) appStore.showWarning(result.message)
  } catch (error) {
    console.error('Failed to refresh credentials:', error)
  }
}
const handleRecoverState = async (a: Account) => {
  try {
    const updated = await adminAPI.accounts.recoverState(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    appStore.showSuccess(t('admin.accounts.recoverStateSuccess'))
  } catch (error: any) {
    console.error('Failed to recover account state:', error)
    appStore.showError(error?.message || t('admin.accounts.recoverStateFailed'))
  }
}
const handleResetQuota = async (a: Account) => {
  try {
    const updated = await adminAPI.accounts.resetAccountQuota(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    appStore.showSuccess(t('common.success'))
  } catch (error) {
    console.error('Failed to reset quota:', error)
  }
}

const privacyResultMessageKey = (account: Account): { type: 'success' | 'error'; key: string } => {
  const mode = typeof account.extra?.privacy_mode === 'string' ? account.extra.privacy_mode : ''
  if (account.platform === 'openai') {
    switch (mode) {
      case 'training_off':
        return { type: 'success', key: 'admin.accounts.privacyTrainingOff' }
      case 'training_set_cf_blocked':
        return { type: 'error', key: 'admin.accounts.privacyCfBlocked' }
      default:
        return { type: 'error', key: 'admin.accounts.privacyFailed' }
    }
  }
  if (account.platform === 'antigravity') {
    if (mode === 'privacy_set') {
      return { type: 'success', key: 'admin.accounts.privacyAntigravitySet' }
    }
    return { type: 'error', key: 'admin.accounts.privacyAntigravityFailed' }
  }
  return { type: 'error', key: 'admin.accounts.privacyFailed' }
}

const handleSetPrivacy = async (a: Account) => {
  try {
    const updated = await adminAPI.accounts.setPrivacy(a.id)
    patchAccountInList(updated)
    enterAutoRefreshSilentWindow()
    const result = privacyResultMessageKey(updated)
    if (result.type === 'success') {
      appStore.showSuccess(t(result.key))
    } else {
      appStore.showError(t(result.key))
    }
  } catch (error: any) {
    console.error('Failed to set privacy:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.privacyFailed'))
  }
}
const onRevertFallback = async (a: Account) => {
  try {
    await adminAPI.accounts.revertProxyFallback(a.id)
    appStore.showSuccess(t('admin.accounts.revertProxySuccess'))
    reload()
  } catch (error: any) {
    console.error('Failed to revert proxy fallback:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.revertProxyFailed'))
  }
}
const handleCreateSparkShadow = (a: Account) => {
  creatingShadowAcc.value = a
  showCreateShadowDialog.value = true
}
const confirmCreateSparkShadow = async () => {
  const a = creatingShadowAcc.value
  if (!a) return
  try {
    await adminAPI.accounts.createSparkShadow(a.id, { name: `${a.name} (Spark)` })
    showCreateShadowDialog.value = false
    creatingShadowAcc.value = null
    appStore.showSuccess(t('admin.accounts.createSparkShadowSuccess'))
    reload()
  } catch (error: any) {
    console.error('Failed to create spark shadow:', error)
    appStore.showError(error?.response?.data?.message || t('admin.accounts.createSparkShadowFailed'))
  }
}
const handleDelete = (a: Account) => { deletingAcc.value = a; showDeleteDialog.value = true }
const confirmDelete = async () => { if(!deletingAcc.value) return; try { await adminAPI.accounts.delete(deletingAcc.value.id); showDeleteDialog.value = false; deletingAcc.value = null; reload() } catch (error) { console.error('Failed to delete account:', error) } }
const handleToggleSchedulable = async (a: Account) => {
  const nextSchedulable = !a.schedulable
  togglingSchedulable.value = a.id
  try {
    const updated = await adminAPI.accounts.setSchedulable(a.id, nextSchedulable)
    updateSchedulableInList([a.id], updated?.schedulable ?? nextSchedulable)
    enterAutoRefreshSilentWindow()
  } catch (error) {
    console.error('Failed to toggle schedulable:', error)
    appStore.showError(t('admin.accounts.failedToToggleSchedulable'))
  } finally {
    togglingSchedulable.value = null
  }
}
const handleShowTempUnsched = (a: Account) => { tempUnschedAcc.value = a; showTempUnsched.value = true }
const handleTempUnschedReset = async (updated: Account) => {
  showTempUnsched.value = false
  tempUnschedAcc.value = null
  patchAccountInList(updated)
  enterAutoRefreshSilentWindow()
}
const formatExpiresAt = (value: number | null) => {
  if (!value) return '-'
  return formatDateTime(
    new Date(value * 1000),
    {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false
    },
    'sv-SE'
  )
}
const isExpired = (value: number | null) => {
  if (!value) return false
  return value * 1000 <= Date.now()
}
// 所绑定代理的有效期(逻辑同 /admin/proxies,见 utils/proxyExpiry)
const proxyExpiryBadge = (p: AccountProxy): string => proxyExpiryBadgeClass(p.expires_at, p.status)
const proxyExpiryText = (p: AccountProxy): string => {
  const { key, params } = proxyExpiryLabelKey(p.expires_at, p.status)
  return params ? t(key, params) : t(key)
}

// 横向滚动时固定操作列可能仍在原位，只在触发按钮离开锚点时收起。
const closeMovedRowMenu = () => {
  if (!menu.show) return
  const trigger = rowMenuTrigger.value
  const anchor = menu.anchorRect
  const rect = trigger?.isConnected ? trigger.getBoundingClientRect() : null
  if (!rect || !anchor || rect.left !== anchor.left || rect.top !== anchor.top ||
      rect.width !== anchor.width || rect.height !== anchor.height) {
    menu.show = false
  }
}

const handleScroll = (event: Event) => {
  if (event.target instanceof Element && event.target.closest('.action-menu-content')) return
  closeMovedRowMenu()
  if (showAccountToolsDropdown.value) updateAccountToolsDropdownPosition()
  if (showAutoRefreshDropdown.value) updateAutoRefreshDropdownPosition()
}

const handleViewportResize = () => {
  closeMovedRowMenu()
  if (showAccountToolsDropdown.value) updateAccountToolsDropdownPosition()
  if (showAutoRefreshDropdown.value) updateAutoRefreshDropdownPosition()
}

// 点击外部关闭顶部下拉菜单
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (accountToolsDropdownRef.value && !accountToolsDropdownRef.value.contains(target)) {
    showAccountToolsDropdown.value = false
  }
  if (autoRefreshDropdownRef.value && !autoRefreshDropdownRef.value.contains(target) && !autoRefreshMenuRef.value?.contains(target)) {
    showAutoRefreshDropdown.value = false
  }
  if (!target.closest('.account-mobile-sort-menu-wrap')) {
    showMobileSortMenu.value = false
  }
}

onMounted(async () => {
  if (typeof window !== 'undefined') {
    desktopViewportMediaQuery = window.matchMedia(desktopViewportQuery)
    isDesktopViewport.value = desktopViewportMediaQuery.matches
    desktopViewportListener = (event: MediaQueryListEvent) => {
      isDesktopViewport.value = event.matches
    }
    if (typeof desktopViewportMediaQuery.addEventListener === 'function') {
      desktopViewportMediaQuery.addEventListener('change', desktopViewportListener)
    } else {
      desktopViewportMediaQuery.addListener(desktopViewportListener)
    }
  }

  load()
  loadUpstreamBillingProbeGlobalState()
  const [, groupsResult] = await Promise.allSettled([
    loadProxies(),
    adminAPI.groups.getAll()
  ])
  if (groupsResult.status === 'fulfilled') {
    groups.value = groupsResult.value
  } else {
    console.error('Failed to load groups:', groupsResult.reason)
  }
  window.addEventListener('scroll', handleScroll, true)
  window.addEventListener('resize', handleViewportResize)
  document.addEventListener('click', handleClickOutside)

  if (autoRefreshEnabled.value) {
    autoRefreshCountdown.value = autoRefreshIntervalSeconds.value
    resumeAutoRefresh()
  } else {
    pauseAutoRefresh()
  }
})

onUnmounted(() => {
  upstreamBillingRateAbortController?.abort()
  upstreamBalanceRequestVersion++
  upstreamBalanceAbortController?.abort()
  for (const controller of upstreamBalanceRowRequests.values()) controller.abort()
  if (usageBatchFlushTimer !== null) {
    clearTimeout(usageBatchFlushTimer)
    usageBatchFlushTimer = null
  }
  pendingUsageBatchIds.clear()
  pendingForcedUsageBatchIds.clear()
  window.removeEventListener('scroll', handleScroll, true)
  window.removeEventListener('resize', handleViewportResize)
  document.removeEventListener('click', handleClickOutside)
  if (desktopViewportMediaQuery && desktopViewportListener) {
    if (typeof desktopViewportMediaQuery.removeEventListener === 'function') {
      desktopViewportMediaQuery.removeEventListener('change', desktopViewportListener)
    } else {
      desktopViewportMediaQuery.removeListener(desktopViewportListener)
    }
  }
  desktopViewportListener = null
  desktopViewportMediaQuery = null
})
</script>

<style scoped>
.accounts-admin-page :deep(.accounts-toolbar) {
  gap: var(--p-space-12);
  padding-bottom: var(--p-space-12);
  border-bottom: 1px solid var(--p-color-border-subtle);
}
.accounts-admin-page :deep(.accounts-toolbar .p-controls) { gap: var(--p-space-8); }
.accounts-admin-page :deep(.accounts-toolbar .p-filters) { display: block; }
.accounts-admin-page :deep(.account-table-actions) { gap: var(--p-space-8); }
.accounts-admin-page :deep(.admin-table-stage) { box-shadow: none; }
.accounts-admin-page :deep(.admin-table-header-cell) { white-space: nowrap; }
.account-select-target { display: inline-grid; place-items: center; cursor: pointer; }
.account-schedule-switch { font-size: 0; gap: 0; }
.account-identity,
.account-identity > div { min-width: 0; max-width: 100%; }
.account-identity { width: 100%; }
.account-name-tooltip { min-width: 0; max-width: 100%; margin-inline-start: 0; }
.account-name {
  display: block;
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  overflow-wrap: normal;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (min-width: 1024px) {
  .account-identity { max-width: 16rem; }
}

.account-toolbar-action {
  width: 2.25rem;
  min-height: 2.25rem;
  gap: 0.375rem;
  border-radius: 6px;
}

.accounts-admin-page :deep(.account-bulk-bar) {
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
  margin: 0;
  padding: 0.5rem 0 0;
  border: 0;
  border-top: 1px solid var(--p-color-border-subtle);
  border-radius: 0;
  background: transparent;
}

.accounts-admin-page :deep(.account-bulk-bar > div) {
  flex-wrap: wrap;
  min-width: 0;
  gap: 0.375rem 0.5rem;
}

.accounts-admin-page :deep(.account-bulk-bar > div > span) {
  color: var(--p-color-text-secondary);
  font-size: 0.75rem;
}

.accounts-admin-page :deep(.account-bulk-bar .btn) {
  min-height: 1.875rem;
  padding: 0.25rem 0.5rem;
  border-radius: 6px;
  font-size: 0.75rem;
  white-space: normal;
}

.account-mobile-sort {
  display: none;
  align-items: center;
  min-width: 0;
  gap: 0.5rem;
  color: var(--p-color-text-secondary);
  font-size: 0.75rem;
}

.account-mobile-sort-menu-wrap {
  position: relative;
  min-width: 0;
  flex: 1;
}

.account-mobile-sort-trigger {
  display: flex;
  width: 100%;
  min-height: 2.25rem;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.375rem 0.625rem;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: 6px;
  color: var(--p-color-text);
  background: var(--p-color-surface);
  font-size: 0.75rem;
  text-align: left;
}

.account-mobile-sort-menu {
  z-index: 20;
  top: calc(100% + 0.375rem);
  right: 0;
  width: min(15rem, calc(100vw - 2rem));
  max-height: 16rem;
  overflow-y: auto;
}

.account-mobile-sort-menu .dropdown-item { width: 100%; }

.account-mobile-capacity,
.account-mobile-usage {
  min-width: 0;
  max-height: 8rem;
  overflow: auto;
  overflow-wrap: anywhere;
  scrollbar-width: thin;
}

@media (max-width: 1023px) {
  .accounts-admin-page :deep(.admin-record) {
    border-radius: 8px;
    background: var(--p-color-surface);
    box-shadow: none;
  }

  .accounts-admin-page :deep(.admin-record-header) {
    display: grid;
    grid-template-columns: var(--p-size-touch-target) minmax(0, 1fr) auto;
    align-items: start;
    gap: 0.375rem 0.75rem;
    padding: 1rem 1rem 0.875rem;
  }

  .accounts-admin-page :deep(.admin-record-identity),
  .accounts-admin-page :deep(.admin-record-status) {
    display: contents;
  }

  .accounts-admin-page :deep(.admin-record-status > div:has([data-test='account-select-row'])) {
    grid-area: 1 / 1 / 3 / 2;
    align-self: center;
  }

  .accounts-admin-page :deep(.admin-record-title) {
    grid-area: 1 / 2;
    font-size: 1rem;
    line-height: 1.35;
  }

  .accounts-admin-page :deep(.admin-record-provider) {
    grid-column: 2 / 4;
    grid-row: 2;
    flex-wrap: wrap;
  }

  .accounts-admin-page :deep(.admin-record-subtitle) {
    display: none;
  }

  .accounts-admin-page :deep(.admin-record-status > [data-field='status']) {
    grid-area: 1 / 3;
    align-self: center;
    justify-self: end;
  }

  .account-mobile-id {
    margin-left: 0.375rem;
    color: var(--p-color-text-secondary);
    font-size: 0.75rem;
    font-variant-numeric: tabular-nums;
  }

  .account-mobile-id::before {
    content: '·';
    margin-right: 0.5rem;
    color: var(--p-color-border-subtle);
  }

  .accounts-admin-page :deep(.admin-record-summary) {
    gap: 0;
    margin: 0 1rem;
    padding: 0;
    overflow: hidden;
    border: 0;
    border-block: 1px solid var(--p-color-border-subtle);
    border-radius: 0;
    background: transparent;
  }

  .accounts-admin-page :deep(.admin-record-metric) {
    min-height: 3.875rem;
    gap: 0.25rem;
    padding: 0.625rem 0.75rem;
    border: 0;
    border-radius: 0;
    background: transparent;
  }

  .accounts-admin-page :deep(.admin-record-metric[data-field='capacity']),
  .accounts-admin-page :deep(.admin-record-metric[data-field='last_used_at']) {
    border-right: 1px solid var(--p-color-border-subtle);
  }

  .accounts-admin-page :deep(.admin-record-metric[data-field='last_used_at']),
  .accounts-admin-page :deep(.admin-record-metric[data-field='upstream_balance']) {
    border-top: 1px solid var(--p-color-border-subtle);
  }

  .accounts-admin-page :deep(.admin-record-metric:last-child:nth-child(odd)) {
    grid-column: auto;
  }

  .accounts-admin-page :deep(.admin-record-label) {
    font-size: 0.75rem;
    letter-spacing: 0;
  }

  .accounts-admin-page :deep(.admin-record-value) {
    font-size: 0.875rem;
    line-height: 1.4;
  }

  .accounts-admin-page :deep(.admin-record-details) {
    margin: 1rem 1rem 0;
    border-top: 0;
  }

  .accounts-admin-page :deep(.admin-record-details summary) {
    min-height: 2.25rem;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .accounts-admin-page :deep(.admin-record-detail-grid) {
    gap: 0;
    padding: 0 0 0.5rem;
  }

  .accounts-admin-page :deep(.admin-record-detail) {
    grid-template-columns: 5.25rem minmax(0, 1fr);
    min-height: 2.5rem;
    align-items: center;
    gap: 0.625rem;
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--p-color-border-subtle);
    border-radius: 0;
  }

  .accounts-admin-page :deep(.admin-record-detail:nth-child(even)) {
    background: transparent;
  }

  .accounts-admin-page :deep(.admin-record-detail:last-child) {
    border-bottom: 0;
  }

  .accounts-admin-page :deep(.admin-record-detail .admin-record-value) {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    min-width: 0;
    overflow-wrap: anywhere;
    text-align: right;
  }

  .accounts-admin-page :deep(.admin-record-detail .admin-record-value > *) {
    max-width: 100%;
    overflow-wrap: anywhere;
    white-space: normal;
  }

  .accounts-admin-page :deep(.admin-record-detail .admin-record-value > .flex-col) {
    align-items: flex-end;
  }

  .accounts-admin-page :deep(.admin-record-detail .account-groups-cell > .flex) {
    justify-content: flex-end;
  }

  .accounts-admin-page :deep(.account-mobile-usage .account-key-today-stats) {
    justify-content: flex-end;
  }

  .accounts-admin-page :deep(.account-mobile-usage .account-key-today-stats > .flex) {
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .accounts-admin-page :deep(.admin-record-detail[data-field='upstream_billing_rate'] .admin-record-value > .flex) {
    height: auto;
    min-width: 0;
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .accounts-admin-page :deep(.admin-record-actions) {
    padding: 0;
    background: transparent;
  }

  .accounts-admin-page :deep(.admin-record-actions > div) {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0;
  }

  .accounts-admin-page :deep(.admin-record-actions button) {
    min-height: 2.75rem;
    justify-content: center;
    border-radius: 0;
    background: transparent;
  }

  .accounts-admin-page :deep(.admin-record-actions button + button) {
    border-left: 1px solid var(--p-color-border-subtle);
  }

  .accounts-admin-page :deep(.admin-record-actions .admin-inline-action-danger) {
    color: var(--p-color-danger);
  }
}

@media (max-width: 1023px) {
  .accounts-admin-page :deep(.admin-record-summary [data-field='upstream_balance']) {
    order: 1;
  }
}

@media (max-width: 1023px) {
  .accounts-admin-page :deep(.accounts-toolbar .p-controls) {
    display: grid;
    grid-template-columns: minmax(0, 1fr) var(--p-size-touch-target);
    gap: var(--p-space-8);
  }
  .accounts-admin-page :deep(.accounts-toolbar .p-search) {
    flex: 1 1 100%;
    max-width: none;
  }
  .accounts-admin-page :deep(.accounts-toolbar .p-actions) {
    grid-column: 1 / -1;
    min-width: 0;
    width: 100%;
  }
  .accounts-admin-page :deep(.account-table-actions) {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--p-space-8);
    width: 100%;
  }
  .accounts-admin-page :deep(.accounts-toolbar .p-controls > .p-button) {
    width: var(--p-size-touch-target);
    --p-mobile-inline-inset: var(--p-mobile-inset);
    padding-inline: var(--p-space-6);
  }
  .accounts-admin-page :deep(.accounts-toolbar .p-controls > .p-button .p-button-content) { font-size: 0; gap: 0; }
  .accounts-admin-page :deep(.accounts-toolbar .p-controls > .p-button .p-button-content > span) { font: var(--p-type-label); }
  .account-select-target { width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
  .accounts-admin-page :deep(.account-table-actions .p-button),
  .accounts-admin-page :deep(.accounts-toolbar .p-controls > .p-button),
  .accounts-admin-page :deep(.accounts-toolbar .p-input) {
    height: var(--p-size-touch-target);
    min-height: var(--p-size-touch-target);
  }
  .accounts-admin-page :deep(.account-table-actions .p-icon-button) {
    width: var(--p-size-touch-target);
    min-width: var(--p-size-touch-target);
  }
  .accounts-admin-page :deep(.accounts-toolbar .p-input input) {
    font-size: var(--p-type-mobile-input-font-size);
  }
  .accounts-admin-page :deep(.account-table-filters .select-trigger) {
    min-height: var(--p-size-touch-target);
  }
  .accounts-admin-page :deep(.account-bulk-bar .btn) {
    min-height: var(--p-size-touch-target);
  }

  .accounts-admin-page :deep(.admin-record-status) {
    min-width: 0;
    max-width: 44%;
  }

  .accounts-admin-page :deep(.admin-record-status > [data-field='status']) {
    min-width: 0;
    max-width: 100%;
  }

  .accounts-admin-page :deep(.admin-record-status > [data-field='status'] > *) {
    min-width: 0;
    max-width: 100%;
  }

  .accounts-admin-page :deep(.admin-record-status [class*='columns-']) {
    min-width: 0;
    max-width: 100%;
  }

  .accounts-admin-page :deep(.admin-record-status [class*='columns-'] > *) {
    min-width: 0;
    max-width: 100%;
  }

  .account-mobile-sort {
    display: flex;
    min-height: 2.75rem;
    margin: 0;
    padding-top: 0.75rem;
    border-top: 1px solid var(--p-color-border-subtle);
  }

  .account-mobile-sort-trigger {
    min-height: 2.75rem;
    border-radius: 7px;
  }
}

.account-tools-menu-item {
  @apply flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm font-medium;
  color: var(--p-color-text);
  transition: background-color 120ms ease;
}

.account-tools-menu-item:hover { background: var(--p-color-hover); }

.account-tools-menu-icon {
  @apply inline-flex h-7 w-7 flex-shrink-0 items-center justify-center rounded;
  background: var(--p-color-hover);
  color: var(--p-color-text-secondary);
}

@media (min-width: 1280px) {
  .account-toolbar-action {
    width: auto;
    padding-inline: 0.625rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .account-tools-menu-item { transition: none; }
}

</style>
