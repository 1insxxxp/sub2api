<template>
  <AppLayout>
    <section ref="workspace" v-bind="appearance" class="passion-ui user-workspace batch-workspace" :aria-label="t('nav.batchImage')">
      <PPageHeader :title="t('nav.batchImage')" />
      <PListToolbar :filter-label="t('common.filter')" :active-filters="activeFilters">
        <template #search>
          <PSearchInput v-model="filters.taskName" :label="t('batchImage.filters.searchTaskName')"
            :placeholder="t('batchImage.filters.searchTaskName')" :clear-label="t('common.clear')" @search="searchJobs" />
        </template>
        <template #actions>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loadingKeys || loadingJobs" @click="refreshPage" />
          <PIconButton icon="book" :label="t('batchImage.actions.usageGuide')" @click="showGuideModal = true" />
          <PButton variant="primary" @click="openCreateModal">
            <template #leading><PIcon name="plus" size="small" /></template>{{ t('batchImage.actions.createJob') }}
          </PButton>
        </template>
        <template #filters>
          <PSelect :model-value="filters.apiKeyId" :options="apiKeyFilterOptions" :label="t('batchImage.columns.apiKey')"
            @update:model-value="setFilter('apiKeyId', $event)" />
          <PSelect :model-value="filters.status" :options="statusFilterOptions" :label="t('common.status')"
            @update:model-value="setFilter('status', $event)" />
          <PSelect :model-value="filters.downloaded" :options="downloadFilterOptions" :label="t('batchImage.columns.downloadStatus')"
            @update:model-value="setFilter('downloaded', $event)" />
          <PButton :disabled="loadingJobs" @click="resetFilters">{{ t('common.reset') }}</PButton>
        </template>
      </PListToolbar>
      <div v-if="selectedJobIds.size" class="selection-bar">
        <span role="status">{{ t('batchImage.list.selectedJobs', { count: selectedJobIds.size }, selectedJobIds.size) }}</span>
        <PButton :loading="bulkDownloading" :disabled="!selectedDownloadableRows.length" @click="downloadSelectedJobs">
          <template #leading><PIcon name="download" size="small" /></template>{{ t('batchImage.actions.downloadSelected') }}
        </PButton>
        <PButton class="p-danger" :loading="bulkDeleting" :disabled="!selectedRows.some(canDeleteRecord)" @click="askDeleteSelected">
          <template #leading><PIcon name="trash" size="small" /></template>{{ t('batchImage.actions.deleteRecords') }}
        </PButton>
      </div>
      <PInlineAlert v-if="keysError || jobsError" tone="danger" urgent>
        {{ keysError || jobsError }}
        <template #actions><PButton size="compact" :loading="loadingKeys || loadingJobs" @click="refreshPage">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>

      <DefineIdentity v-slot="{ row }">
        <div class="job-identity" :data-child="row.is_child">
          <PIconButton v-if="row.child_count && !row.is_child" :icon="expandedParentIds.has(row.id) ? 'chevronDown' : 'chevronRight'"
            :aria-expanded="expandedParentIds.has(row.id)" :label="expandedParentIds.has(row.id) ? t('batchImage.list.collapseChildren') : t('batchImage.list.expandChildren', { n: row.child_count }, row.child_count)"
            size="compact" @click="toggleChildRows(row.id)" />
          <button type="button" class="job-title" @click="selectJob(row.id)">
            <strong :title="row.task_name">{{ row.task_name || defaultTaskName(row.created_at) }}</strong>
            <span v-if="row.child_count && !row.is_child">{{ t('batchImage.list.childCount', { n: row.child_count }, row.child_count) }} · </span>
            <span v-if="row.is_child">{{ t('batchImage.list.childBadge') }} · </span>{{ formatDate(row.created_at) }}
          </button>
        </div>
      </DefineIdentity>
      <DefineActions v-slot="{ row }">
        <div class="job-actions">
          <PIconButton icon="eye" :label="t('batchImage.actions.viewDetail')" @click="selectJob(row.id)" />
          <PIconButton icon="download" :label="t('batchImage.actions.downloadZip')" :disabled="!canDownload(row) || downloading"
            :loading="isDownloadingJob(row.id)" @click="downloadJob(row)" />
          <PIconButton v-if="canRetry(row) || canDeleteRecord(row)" icon="more" :label="t('batchImage.actions.moreActions')"
            :aria-expanded="openMoreJobId === row.id" aria-controls="batch-more" @click.stop="toggleMoreMenu(row, $event)" />
        </div>
      </DefineActions>
      <DefineCounts v-slot="{ job }">
        <span class="job-counts">
          <span class="success">{{ t('batchImage.itemStatus.succeeded') }} {{ job.success_count }}</span>
          <span :class="{ 'p-danger': job.fail_count }">{{ t('batchImage.itemStatus.failed') }} {{ job.fail_count }}</span>
          <span>{{ t('batchImage.list.totalCount', { n: job.item_count }) }}</span>
        </span>
      </DefineCounts>
      <PSkeleton v-if="!rows.length && (loadingKeys || loadingJobs)" :lines="4" height="56px" animated />
      <PEmptyState v-else-if="!rows.length && !keysError && !jobsError" :illustration="activeFilters || filters.taskName ? 'search' : 'empty'"
        :title="t('batchImage.list.empty')">
        <template v-if="activeFilters || filters.taskName" #action><PButton @click="resetFilters">{{ t('common.reset') }}</PButton></template>
      </PEmptyState>
      <template v-else-if="rows.length">
        <PTable v-if="wide" :caption="t('nav.batchImage')" :aria-busy="loadingJobs" class="jobs-table">
          <thead><tr>
            <th><PCheckbox :model-value="allVisibleSelected" :indeterminate="someVisibleSelected" :label="t('common.selectAll')" hide-label @update:model-value="toggleAllVisible" /></th>
            <th>{{ t('batchImage.columns.taskName') }}</th>
            <th>{{ t('batchImage.columns.model') }} / {{ t('batchImage.columns.apiKey') }}</th>
            <th>{{ t('common.status') }}</th><th>{{ t('batchImage.columns.result') }}</th>
            <th data-align="end">{{ t('batchImage.columns.cost') }}</th>
            <th>{{ t('batchImage.columns.downloadStatus') }}</th><th data-align="end">{{ t('common.actions') }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="{ row, job } in rows" :key="row.id" :aria-selected="selectedJobIds.has(row.id)">
              <td><PCheckbox :model-value="selectedJobIds.has(row.id)" :label="row.task_name || row.id" hide-label @update:model-value="toggleJobSelection(row.id, $event)" /></td>
              <td><JobIdentity :row="row" /></td>
              <td><div class="model-key"><span :title="row.model">{{ row.model }}</span><small :title="row.api_key_name">{{ row.api_key_name || t('batchImage.list.keyNotRecorded') }}</small></div></td>
              <td><PBadge :tone="statusTone(job)">{{ statusLabel(job) }}</PBadge></td>
              <td><JobCounts :job="job" /></td><td data-align="end">{{ costLabel(job) }}</td>
              <td><small>{{ row.downloaded_at ? formatDate(row.downloaded_at) : t('batchImage.list.notDownloaded') }}</small></td>
              <td><JobActions :row="row" /></td>
            </tr>
          </tbody>
        </PTable>
        <div v-else class="job-records" :aria-busy="loadingJobs">
          <PCheckbox :model-value="allVisibleSelected" :indeterminate="someVisibleSelected" :label="t('common.selectAll')" @update:model-value="toggleAllVisible" />
          <PRecordCard v-for="{ row, job } in rows" :key="row.id" :data-selected="selectedJobIds.has(row.id)" :data-child="row.is_child">
            <template #selection><PCheckbox :model-value="selectedJobIds.has(row.id)" :label="row.task_name || row.id" hide-label @update:model-value="toggleJobSelection(row.id, $event)" /></template>
            <template #identity><JobIdentity :row="row" /></template>
            <template #status><PBadge :tone="statusTone(job)">{{ statusLabel(job) }}</PBadge></template>
            <template #summary>
              <div><small>{{ t('batchImage.columns.model') }}</small>{{ row.model }}</div>
              <div><small>{{ t('batchImage.columns.apiKey') }}</small>{{ row.api_key_name || t('batchImage.list.keyNotRecorded') }}</div>
              <JobCounts :job="job" />
              <div><small>{{ t('batchImage.columns.cost') }}</small>{{ costLabel(job) }}</div>
            </template>
            <template #details><small>{{ row.downloaded_at ? t('batchImage.filters.downloaded') + ' ' + formatDate(row.downloaded_at) : t('batchImage.list.notDownloaded') }}</small></template>
            <template #actions><JobActions :row="row" /></template>
          </PRecordCard>
        </div>
      </template>
      <div v-if="batchJobs.length || pagination.page > 1" class="page-controls">
        <span>{{ t('batchImage.pagination.pageNumber', { page: pagination.page }) }} · {{ t('batchImage.pagination.pageItems', { count: rows.length }) }}</span>
        <PSelect :model-value="pagination.page_size" :label="t('pagination.perPage')" :options="batchPageSizeOptions" @update:model-value="handlePageSizeChange" />
        <div class="job-actions">
          <PIconButton icon="chevronLeft" :label="t('pagination.previous')" :disabled="pagination.page <= 1 || loadingJobs" @click="handlePageChange(pagination.page - 1)" />
          <PIconButton icon="chevronRight" :label="t('pagination.next')" :disabled="!pagination.has_more || loadingJobs" @click="handlePageChange(pagination.page + 1)" />
        </div>
      </div>
      <div v-if="menuJob" id="batch-more" ref="morePanel" class="batch-popup more-actions" :style="moreMenuStyle" role="group"
        :aria-label="t('batchImage.actions.moreActions')" @click.stop @keydown.esc.stop.prevent="dismissMore" @keydown.tab="onMoreTab">
        <PButton v-if="canRetry(menuJob)" variant="ghost" :loading="retryingBatchId === menuJob.id" @click="retryFailedJob(menuJob)">
          <template #leading><PIcon name="refresh" size="small" /></template>{{ t('batchImage.actions.retryFailedItems') }}
        </PButton>
        <PButton v-if="canDeleteRecord(menuJob)" variant="ghost" class="p-danger" :loading="deletingBatchId === menuJob.id" @click="askDelete(menuJob)">
          <template #leading><PIcon name="trash" size="small" /></template>{{ t('batchImage.actions.deleteRecords') }}
        </PButton>
      </div>
    </section>

    <PDialog :open="!!selectedBatchId" :title="t('batchImage.detail.title')" :close-label="t('common.close')" width="extra-wide" @close="closeDetail">
      <div class="batch-detail">
        <PInlineAlert v-if="detailError || itemsError" tone="danger" urgent>
          {{ detailError || itemsError }}
          <template #actions><PButton :loading="refreshing || loadingItems" @click="refreshDetail">{{ t('common.retry') }}</PButton></template>
        </PInlineAlert>
        <div v-if="currentDisplayJob && currentJob" class="job-details">
          <div class="item-heading"><h3>{{ currentJob.task_name || currentJob.id }}</h3><PBadge :tone="statusTone(currentDisplayJob)">{{ statusLabel(currentDisplayJob) }}</PBadge></div>
          <dl>
            <div><dt>{{ hasChildJobs(currentJob.id) ? t('batchImage.detail.aggregatedResult') : t('batchImage.detail.result') }}</dt><dd><JobCounts :job="currentDisplayJob" /></dd></div>
            <div><dt>{{ t('batchImage.detail.cost') }}</dt><dd>{{ costLabel(currentDisplayJob) }}</dd></div>
            <div><dt>{{ t('batchImage.detail.downloadStatus') }}</dt><dd>{{ currentJob.downloaded_at ? formatDate(currentJob.downloaded_at) : t('batchImage.list.notDownloaded') }}</dd></div>
          </dl>
        </div>
        <PSkeleton v-else-if="refreshing" height="72px" animated />
        <div class="item-heading">
          <h3>{{ t('batchImage.detail.items') }} · {{ items.length }}</h3>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="refreshing || loadingItems" @click="refreshDetail" />
        </div>
        <ul v-if="items.length" class="item-list">
          <li v-for="item in items" :key="itemPreviewKey(item)" :data-recovered="isRecoveredOriginalFailure(item)">
            <div class="thumbnail">
              <button v-if="itemPreviewUrls[itemPreviewKey(item)] && !previewErrorIds.has(itemPreviewKey(item))" type="button"
                :aria-label="t('batchImage.detail.previewZoom', { id: item.custom_id })" @click="openImagePreview(item)">
                <img :src="itemPreviewUrls[itemPreviewKey(item)]" :alt="item.custom_id" @error="handlePreviewError(itemPreviewKey(item))" />
              </button>
              <PIconButton v-else-if="canLoadItemPreview(item)" icon="eye" :loading="previewLoadingIds.has(itemPreviewKey(item))"
                :label="previewErrorIds.has(itemPreviewKey(item)) ? t('batchImage.detail.previewReload') : t('batchImage.detail.previewLoad')" @click="loadItemPreview(item)" />
              <span v-else role="img" :aria-label="item.image_count > 0 ? t('batchImage.detail.previewUnavailable') : t('batchImage.detail.noImage')"><PIcon name="document" /></span>
            </div>
            <div class="item-copy">
              <code>{{ item.custom_id }}</code>
              <small v-if="hasChildJobs(selectedBatchId)">{{ item.source_task_name }}</small>
              <button v-if="item.prompt_preview" type="button" class="prompt-trigger" :aria-label="t('batchImage.promptPopover.title')"
                @mouseenter="schedulePromptPopoverOpen($event, item.prompt_preview)" @mouseleave="schedulePromptPopoverClose"
                @focus="showPromptPopover($event, item.prompt_preview)" @blur="schedulePromptPopoverClose"
                @keydown.esc.stop.prevent="closePromptPopover" @click="showPromptPopover($event, item.prompt_preview)">{{ item.prompt_preview }}</button>
            </div>
            <PBadge :tone="itemTone(item)">{{ itemDisplayStatusLabel(item) }}</PBadge>
            <span class="item-result" :class="{ 'p-danger': itemTone(item) === 'danger' }">{{ itemResultLabel(item) }}</span>
          </li>
        </ul>
        <PSpinner v-else-if="loadingItems" :label="t('batchImage.detail.loadingItems')" />
        <PEmptyState v-else-if="!itemsError && !detailError" compact :title="t('batchImage.detail.noItems')" :description="t('batchImage.detail.noItemsHint')" />
        <div v-if="promptPopover.visible" class="batch-popup prompt-popup" :style="promptPopover.style"
          @mouseenter="cancelPromptPopoverClose" @mouseleave="schedulePromptPopoverClose" @focusin="cancelPromptPopoverClose"
          @focusout="schedulePromptPopoverClose" @keydown.esc.stop.prevent="closePromptPopover" @scroll.stop>
          <div class="item-heading"><strong>{{ t('batchImage.promptPopover.title') }}</strong>
            <PIconButton icon="copy" :label="t('common.copy')" @click="copyPromptPopover" />
          </div>
          <p>{{ promptPopover.text }}</p>
        </div>
      </div>
      <template #footer>
        <PButton v-if="currentJob && canCancel(currentJob)" :loading="cancelling" @click="askCancel(currentJob)">{{ t('batchImage.actions.cancelJob') }}</PButton>
        <PButton v-if="currentJob && canRetry(currentJob)" :loading="retryingBatchId === currentJob.id" @click="retrySelected">{{ t('batchImage.actions.retryFailedItems') }}</PButton>
        <PButton variant="primary" :disabled="!currentJob || !canDownload(currentJob) || downloading" :loading="!!currentJob && isDownloadingJob(currentJob.id)" @click="downloadSelected">
          <template #leading><PIcon name="download" size="small" /></template>{{ t('batchImage.actions.downloadZip') }}
        </PButton>
      </template>
    </PDialog>
    <PDialog :open="!!confirmation" :title="confirmation?.title || ''" :close-label="t('common.close')" @close="confirmation = null">
      <p>{{ confirmation?.message }}</p>
      <template #footer>
        <PButton @click="confirmation = null">{{ t('common.cancel') }}</PButton>
        <PButton variant="danger" @click="confirmAction">{{ t('common.confirm') }}</PButton>
      </template>
    </PDialog>
    <PDialog :open="!!previewImageItem || !!referencePreview" :title="previewImageItem?.custom_id || t('batchImage.imagePreview.title')"
      width="extra-wide" :close-label="t('common.close')" @close="closeImagePreview">
      <PInlineAlert v-if="previewImageItem" tone="warning">{{ t('batchImage.imagePreview.notice') }}</PInlineAlert>
      <img v-if="referencePreview || previewImageUrl" class="preview-image" :src="referencePreview || previewImageUrl" :alt="previewImageItem?.custom_id || t('batchImage.create.referenceImage')" />
    </PDialog>

    <PDialog :open="showCreateModal" :title="t('batchImage.create.title')" :dismissible="!submitting" :close-label="t('common.close')" width="wide" @close="closeCreateModal">
      <form id="batch-create" class="batch-form" @submit.prevent="submitJob">
        <div class="job-fields">
          <PFormField v-slot="{ controlId }" :label="t('batchImage.create.taskName')">
            <PInput :id="controlId" v-model="form.taskName" maxlength="255" :placeholder="t('batchImage.create.taskNamePlaceholder')" />
          </PFormField>
          <PFormField v-slot="{ controlId, describedBy }" label="API Key" :help="!loadingKeys && !geminiApiKeys.length ? t('batchImage.create.noKeysHint') : ''">
            <PCombobox :id="controlId" v-model:query="keyQuery" :model-value="form.apiKeyId" :options="createApiKeyOptions" :aria-describedby="describedBy"
              label="API Key" :disabled="loadingKeys" :loading-label="t('common.loading')" :empty-label="t('common.noData')" @update:model-value="form.apiKeyId = Number($event || 0)" />
          </PFormField>
          <PFormField v-slot="{ controlId, describedBy }" :label="t('batchImage.create.model')" :error="modelLoadError"
            :help="selectedApiKey && !loadingModels && !availableBatchImageModels.length ? batchImageText('noModelsHint') : ''">
            <PCombobox :id="controlId" v-model:query="modelQuery" :model-value="form.model" :options="createModelOptions" :aria-describedby="describedBy"
              :label="t('batchImage.create.model')" :disabled="loadingModels || !availableBatchImageModels.length" :loading-label="t('common.loading')"
              :empty-label="t('common.noData')" :placeholder="createModelOptions[0]?.label" @update:model-value="form.model = String($event || '')" />
            <PButton v-if="modelLoadError" size="compact" @click="loadAvailableModels">{{ t('common.retry') }}</PButton>
          </PFormField>
          <PFormField v-slot="{ controlId }" :label="t('batchImage.create.outputFormat')">
            <PSelect :id="controlId" v-model="form.responseMimeType" :options="responseMimeTypeOptions" :label="t('batchImage.create.outputFormat')" />
          </PFormField>
        </div>
        <div class="prompt-editor">
          <PFormField v-slot="{ controlId }" label="Prompt">
            <PTextarea :id="controlId" v-model="promptDraft" :rows="3" :placeholder="t('batchImage.create.promptPlaceholder')" />
          </PFormField>
          <div class="draft-tools">
            <PInput v-model="customIdDraft" maxlength="255" :aria-label="t('batchImage.create.customIdPlaceholder')" :placeholder="t('batchImage.create.customIdPlaceholder')" />
            <PSelect v-model="outputCountDraft" :options="outputCountSelectOptions" :label="t('batchImage.create.outputCountPerPrompt')" />
            <input ref="fileInput" type="file" accept="image/png,image/jpeg,image/webp" multiple hidden :disabled="referenceImageDrafts.length >= selectedModelReferenceLimit" @change="handleReferenceImageFiles" />
            <PButton :disabled="referenceImageDrafts.length >= selectedModelReferenceLimit" :loading="readingFiles" @click="fileInput?.click()">
              <template #leading><PIcon name="upload" size="small" /></template>{{ t('batchImage.create.referenceImage') }}
            </PButton>
            <PButton :disabled="!promptDraft.trim() || readingFiles" @click="addPromptRow">
              <template #leading><PIcon name="plus" size="small" /></template>{{ t('common.add') }}
            </PButton>
          </div>
          <div v-if="referenceImageDrafts.length" class="references">
            <div v-for="(image, index) in referenceImageDrafts" :key="index">
              <button type="button" class="reference" @click="referencePreview = referenceSource(image)">
                <img :src="referenceSource(image)" alt="" /><span>{{ image.name }}</span>
              </button>
              <PIconButton icon="x" :label="t('batchImage.create.removeReferenceImage')" @click="removeReferenceImageDraft(index)" />
            </div>
          </div>
          <small>{{ t('batchImage.create.imageSizeHint') }} {{ t('batchImage.create.limitsHint', { maxPerItem: BATCH_IMAGE_MAX_OUTPUTS_PER_ITEM, maxPerJob: BATCH_IMAGE_MAX_OUTPUTS_PER_JOB, refLimit: selectedModelReferenceLimit }) }}</small>
        </div>
        <div v-if="promptRows.length" class="queued-prompts">
          <h3>{{ t('batchImage.create.promptAdded', { count: promptRows.length }) }}</h3>
          <div v-for="(row, index) in promptRows" :key="row.localId">
            <div><code>{{ row.custom_id }}</code><p>{{ row.prompt }}</p></div>
            <span v-if="row.reference_images.length">{{ t('batchImage.create.referenceCount', { n: row.reference_images.length }, row.reference_images.length) }}</span>
            <strong>×{{ row.output_count }}</strong>
            <PIconButton icon="trash" :label="t('common.delete')" @click="removePromptRow(index)" />
          </div>
        </div>
        <PInlineAlert v-if="formError" tone="danger" urgent>{{ formError }}</PInlineAlert>
        <PInlineAlert v-if="submitting">{{ t('batchImage.create.submittingNotice') }}</PInlineAlert>
        <PInlineAlert v-else tone="warning">{{ t('batchImage.create.cancelNotice') }}</PInlineAlert>
      </form>
      <template #footer>
        <output class="estimated-count" form="batch-create">{{ t('batchImage.create.estimatedOutput') }} {{ t('batchImage.create.estimatedOutputValue', { images: estimatedOutputCount, prompts: promptRows.length + Number(!!promptDraft.trim()) }) }}</output>
        <PButton :disabled="submitting" @click="closeCreateModal">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="batch-create" variant="primary" :loading="submitting" :disabled="readingFiles || loadingModels || (!parsedItems.length && !promptDraft.trim()) || !selectedApiKey || !form.model">
          {{ submitting ? t('common.submitting') : t('batchImage.actions.submitJob') }}
        </PButton>
      </template>
    </PDialog>
    <PDialog v-model:open="showGuideModal" :title="t('batchImage.guide.title')" :close-label="t('common.close')" width="wide">
      <div class="batch-guide">
        <h3>{{ t('batchImage.guide.uiTitle') }}</h3>
        <div>
          <p>{{ t('batchImage.guide.step1') }}</p>
          <p>{{ t('batchImage.guide.step2') }}</p>
          <p>{{ t('batchImage.guide.step3') }}</p>
          <p>{{ t('batchImage.guide.step4') }}</p>
        </div>
        <h3>{{ t('batchImage.guide.skillTitle') }}</h3>
        <small>{{ t('batchImage.guide.skillDesc') }}</small>
        <PTextarea :model-value="agentInstruction" readonly :rows="12" :aria-label="t('batchImage.guide.skillTitle')" />
      </div>
      <template #footer>
        <PButton @click="showGuideModal = false">{{ t('common.close') }}</PButton>
        <PButton variant="primary" @click="copyInstruction"><template #leading><PIcon name="copy" size="small" /></template>{{ t('batchImage.actions.copyInstruction') }}</PButton>
      </template>
    </PDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { createReusableTemplate, useElementSize } from '@vueuse/core'
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import AppLayout from '@/components/layout/AppLayout.vue'
import {
  PBadge, PButton, PCheckbox, PCombobox, PDialog, PEmptyState, PFormField, PIcon, PIconButton,
  PInlineAlert, PInput, PListToolbar, PPageHeader, PRecordCard, PSearchInput, PSelect, PSkeleton, PSpinner,
  PTable, PTextarea, type Option, type Tone,
} from '@/components/passion'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize, setPersistedPageSize } from '@/composables/usePersistedPageSize'
import { useAppStore } from '@/stores/app'
import { keysAPI } from '@/api'
import {
  cancelBatchImageJob,
  deleteBatchImageJobRecord,
  downloadBatchImageZip,
  getBatchImageItemContent,
  getBatchImageJob,
  listBatchImageJobs,
  listBatchImageItems,
  listBatchImageModels,
  saveBlob,
  submitBatchImageJob,
  type BatchImageItem,
  type BatchImageJob,
  type BatchImageJobsListOptions,
  type BatchImageReferenceImage,
  type BatchImageStatus,
  type BatchImageSubmitItem,
} from '@/api/batchImage'
import type { ApiKey } from '@/types'

type BatchImageJobRow = Pick<BatchImageJob, 'id' | 'task_name' | 'parent_batch_id' | 'status' | 'model' | 'provider' | 'item_count' | 'success_count' | 'fail_count' | 'estimated_cost' | 'hold_amount' | 'actual_cost' | 'created_at' | 'downloaded_at'> & {
  api_key_id: number
  api_key_name: string
  child_count: number
  is_child?: boolean
}

type BatchImageDetailItem = BatchImageItem & {
  batch_id: string
  source_task_name: string
}

type PromptRow = {
  localId: string
  custom_id: string
  prompt: string
  output_count: number
  reference_images: BatchImageReferenceImage[]
}

type ReferenceImageDraft = BatchImageReferenceImage & {
  name: string
  size: number
}

type PreviewCacheRecord = {
  key: string
  blob: Blob
  size: number
  createdAt: number
  lastAccessedAt: number
}

type PreviewImageSource = ImageBitmap | HTMLImageElement

const TERMINAL_STATUSES = new Set(['completed', 'failed', 'cancelled', 'output_deleted'])
const PREVIEW_CACHE_DB_NAME = 'sub2api-batch-image-preview-cache'
const PREVIEW_CACHE_STORE_NAME = 'thumbnails'
const PREVIEW_THUMBNAIL_MAX_EDGE = 360
const PREVIEW_THUMBNAIL_QUALITY = 0.72
const PREVIEW_CACHE_MAX_AGE_MS = 3 * 24 * 60 * 60 * 1000
const PREVIEW_CACHE_MAX_ENTRIES = 120
const PREVIEW_CACHE_MAX_BYTES = 48 * 1024 * 1024
const BATCH_IMAGE_MAX_OUTPUTS_PER_ITEM = 4
const BATCH_IMAGE_MAX_OUTPUTS_PER_JOB = 200
const outputCountOptions = Array.from({ length: BATCH_IMAGE_MAX_OUTPUTS_PER_ITEM }, (_, index) => index + 1)
const batchPageSizeOptions: Option<number>[] = [20, 50, 100].map(size => ({ value: size, label: String(size) }))

const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const { t, locale } = useI18n()
const appearance = usePassionAppearance()

const workspace = ref<HTMLElement>()
const { width } = useElementSize(workspace)
const wide = computed(() => width.value >= 960)
const [DefineIdentity, JobIdentity] = createReusableTemplate<{ row: BatchImageJobRow }>()
const [DefineActions, JobActions] = createReusableTemplate<{ row: BatchImageJobRow }>()
const [DefineCounts, JobCounts] = createReusableTemplate<{ job: Pick<BatchImageJob, 'success_count' | 'fail_count' | 'item_count'> }>()
const keysError = ref('')
const jobsError = ref('')
const itemsError = ref('')
const detailError = ref('')
const formError = ref('')
const confirmation = ref<{ title: string; message: string; run: () => Promise<void> } | null>(null)
const keyQuery = ref('')
const modelQuery = ref('')
const fileInput = ref<HTMLInputElement>()
const referencePreview = ref('')
const readingFiles = ref(false)
const morePanel = ref<HTMLElement>()
let moreTrigger: HTMLElement | null = null
let searchTimer: ReturnType<typeof setTimeout> | undefined
let listRequest = 0
let detailRequest = 0
let itemsRequest = 0
let fileRequest = 0

const statusFilterOptions = computed<Option<string>[]>(() => [
  { value: '', label: t('batchImage.filters.allStatuses') },
  { value: 'queued', label: t('batchImage.status.queued') },
  { value: 'running', label: t('batchImage.status.running') },
  { value: 'processing_results', label: t('batchImage.status.processingResults') },
  { value: 'settling', label: t('batchImage.status.settling') },
  { value: 'completed', label: t('batchImage.status.completed') },
  { value: 'failed', label: t('batchImage.status.failed') },
  { value: 'cancelled', label: t('batchImage.status.cancelled') },
  { value: 'output_deleted', label: t('batchImage.status.outputDeleted') },
])

const downloadFilterOptions = computed<Option<string>[]>(() => [
  { value: '', label: t('batchImage.filters.allDownloadStates') },
  { value: 'true', label: t('batchImage.filters.downloaded') },
  { value: 'false', label: t('batchImage.filters.notDownloaded') },
])

const form = reactive({
  apiKeyId: 0,
  taskName: '',
  model: '',
  responseMimeType: 'image/png',
})

const filters = reactive({
  taskName: '',
  apiKeyId: '',
  status: '',
  downloaded: '',
})

const pagination = reactive({
  page: 1,
  page_size: Math.min(getPersistedPageSize(20), 100),
  has_more: false,
})

const apiKeys = ref<ApiKey[]>([])
const loadingKeys = ref(false)
const loadingJobs = ref(false)
const submitting = ref(false)
const refreshing = ref(false)
const cancelling = ref(false)
const downloading = ref(false)
const downloadingBatchId = ref('')
const retryingBatchId = ref('')
const bulkDownloading = ref(false)
const bulkDeleting = ref(false)
const deletingBatchId = ref('')
const loadingItems = ref(false)
const loadingModels = ref(false)
const showCreateModal = ref(false)
const showGuideModal = ref(false)
const currentJob = ref<BatchImageJob | null>(null)
const selectedBatchId = ref('')
const selectedBatchApiKeyId = ref(0)
const items = ref<BatchImageDetailItem[]>([])
const batchJobs = ref<BatchImageJobRow[]>([])
const selectedJobIds = ref(new Set<string>())
const expandedParentIds = ref(new Set<string>())
const promptRows = ref<PromptRow[]>([])
const promptDraft = ref('')
const customIdDraft = ref('')
const outputCountDraft = ref(1)
const referenceImageDrafts = ref<ReferenceImageDraft[]>([])
const itemPreviewUrls = reactive<Record<string, string>>({})
const previewLoadingIds = ref(new Set<string>())
const previewErrorIds = ref(new Set<string>())
const previewImageItem = ref<BatchImageItem | null>(null)
const availableBatchImageModels = ref<Array<{ value: string; label: string }>>([])
const modelLoadError = ref('')
const openMoreJobId = ref('')
const moreMenuStyle = ref<Record<string, string>>({})
const promptPopover = reactive({
  visible: false,
  text: '',
  style: {} as Record<string, string>,
})
let modelRequestSeq = 0
let pollTimer: ReturnType<typeof setInterval> | null = null
let previewCacheDBPromise: Promise<IDBDatabase | null> | null = null
let previewCacheCleanupTimer: ReturnType<typeof setInterval> | null = null
let promptPopoverCloseTimer: ReturnType<typeof setTimeout> | null = null
let promptPopoverOpenTimer: ReturnType<typeof setTimeout> | null = null
let activePromptPopoverTarget: HTMLElement | null = null

const geminiApiKeys = computed(() =>
  apiKeys.value.filter((key) =>
    key.status === 'active' &&
    key.group?.platform === 'gemini' &&
    key.group?.allow_batch_image_generation === true,
  ),
)

const selectedApiKey = computed(() =>
  geminiApiKeys.value.find((key) => key.id === Number(form.apiKeyId)) || null,
)

const filteredApiKeys = computed(() => {
  const selectedFilterID = Number(filters.apiKeyId || 0)
  if (!selectedFilterID) return geminiApiKeys.value
  return geminiApiKeys.value.filter(key => key.id === selectedFilterID)
})

const apiKeyFilterOptions = computed<Option<string>[]>(() => [
  { value: '', label: t('batchImage.filters.allApiKeys') },
  ...geminiApiKeys.value.map(key => ({
    value: String(key.id),
    label: key.name || `API Key #${key.id}`,
  })),
])

const createApiKeyOptions = computed<Option<number>[]>(() => [
  {
    value: 0,
    label: loadingKeys.value ? t('batchImage.create.loadingKeys') : t('batchImage.create.selectKeyPlaceholder'),
  },
  ...geminiApiKeys.value.map(key => ({
    value: key.id,
    label: `${key.name} · ${key.group?.name || 'Gemini'}`,
  })),
])

const createModelOptions = computed<Option<string>[]>(() => {
  if (loadingModels.value) return [{ value: '', label: batchImageText('loadingModels'), disabled: true }]
  if (availableBatchImageModels.value.length === 0) return [{ value: '', label: batchImageText('noModels'), disabled: true }]
  return availableBatchImageModels.value
})

const responseMimeTypeOptions: Option<string>[] = [
  { value: 'image/png', label: 'PNG' },
  { value: 'image/jpeg', label: 'JPEG' },
  { value: 'image/webp', label: 'WebP' },
]

const outputCountSelectOptions = computed<Option<number>[]>(() =>
  outputCountOptions.map(count => ({
    value: count,
    label: t('batchImage.create.outputCountOption', { n: count }, count),
  })),
)

const selectedRows = computed(() =>
  batchJobs.value.filter(job => selectedJobIds.value.has(job.id)),
)

const childrenByParent = computed(() => {
  const groups = new Map<string, BatchImageJobRow[]>()
  for (const job of batchJobs.value) {
    if (!job.parent_batch_id) continue
    const rows = groups.get(job.parent_batch_id) || []
    rows.push(job)
    groups.set(job.parent_batch_id, rows)
  }
  for (const rows of groups.values()) {
    rows.sort((a, b) => a.created_at - b.created_at)
  }
  return groups
})

const visibleBatchJobs = computed(() => {
  const rows: BatchImageJobRow[] = []
  for (const job of batchJobs.value.filter(item => !item.parent_batch_id)) {
    rows.push(job)
    if (expandedParentIds.value.has(job.id)) {
      rows.push(...(childrenByParent.value.get(job.id) || []).map(child => ({ ...child, is_child: true })))
    }
  }
  return rows
})

const activeFilters = computed(() => [filters.apiKeyId, filters.status, filters.downloaded].filter(Boolean).length)
const rows = computed(() => visibleBatchJobs.value.map(row => ({ row, job: displayJob(row) })))
const menuJob = computed(() => batchJobs.value.find(job => job.id === openMoreJobId.value))

const selectedDownloadableRows = computed(() =>
  selectedRows.value.filter(job => canDownload(job)),
)

const allVisibleSelected = computed(() =>
  visibleBatchJobs.value.length > 0 && visibleBatchJobs.value.every(job => selectedJobIds.value.has(job.id)),
)

const someVisibleSelected = computed(() =>
  visibleBatchJobs.value.some(job => selectedJobIds.value.has(job.id)) && !allVisibleSelected.value,
)

const previewImageUrl = computed(() => {
  const item = previewImageItem.value
  if (!item) return ''
  return itemPreviewUrls[itemPreviewKey(item)] || ''
})

const recoveredOriginalCustomIds = computed(() => {
  const rootBatchId = detailRootBatchId()
  if (!rootBatchId) return new Set<string>()
  const ids = new Set<string>()
  for (const item of items.value) {
    if (!isChildDetailItem(item) || !isSuccessfulImageItem(item)) continue
    const sourceCustomID = retrySourceCustomID(item.custom_id)
    if (sourceCustomID) ids.add(sourceCustomID)
  }
  return ids
})

const currentDisplayJob = computed(() => {
  if (!currentJob.value) return null
  return displayJob(currentJob.value)
})

const endpointBase = computed(() => {
  const configured = appStore.apiBaseUrl?.trim()
  if (configured) return configured.replace(/\/+$/, '')
  if (typeof window !== 'undefined') return window.location.origin.replace(/\/+$/, '')
  return '<你的 Sub2API API 端点>'
})

const selectedModelReferenceLimit = computed(() => referenceImageLimitForModel(form.model))

const estimatedOutputCount = computed(() =>
  promptRows.value.reduce((sum, row) => sum + normalizeOutputCount(row.output_count), promptDraft.value.trim() ? outputCountDraft.value : 0),
)

const parsedItems = computed<BatchImageSubmitItem[]>(() => {
  const used = new Set<string>()
  return promptRows.value
    .map((row, index) => {
      const customID = uniqueCustomID(row.custom_id || `img_${String(index + 1).padStart(3, '0')}`, used, index)
      const item: BatchImageSubmitItem = { custom_id: customID, prompt: row.prompt.trim() }
      const outputCount = normalizeOutputCount(row.output_count)
      if (outputCount > 1) {
        item.output_count = outputCount
      }
      if (row.reference_images.length) {
        item.reference_images = row.reference_images
      }
      return item
    })
    .filter(item => item.prompt)
})

function referenceImageLimitForModel(model: string) {
  const normalized = String(model || '').toLowerCase()
  if (normalized.includes('pro-image')) return 14
  if (normalized.includes('flash-image')) return 3
  return 0
}

const agentInstruction = computed(() => `---
name: sub2api-batch-image
description: 当用户希望用 Gemini/Vertex 批量生成图片、批量跑提示词、下载批量生图结果、重试失败图片时使用。
---

你是 Codex 中的批量生图执行 Agent。用户不需要手动填写页面表单；你应从当前聊天、用户给的文件、目录或上下文中整理任务名称、prompt 列表和输出目录，只有缺少关键决策时才向用户提问。

默认端点：
${endpointBase.value}

你需要自己完成：
1. 从用户聊天或附件中提取 prompt。每条 prompt 保留完整文本，按顺序生成稳定 custom_id，例如 img_001、img_002。
2. 从用户要求或上下文推断任务名称；没有明确名称时用当前时间生成任务名。
3. 从用户要求或上下文推断输出目录；如果用户没有说保存到哪里，才询问用户。
4. 提交前必须先计算 expected_output_count = 所有 item 的 output_count 之和。单个批量任务硬性最多 200 张输出图；超过 200 张必须拆成多组任务，不能提交一个超大任务，也不能把参考图附件上限当成生成张数上限。
5. 如果用户提供参考图，把参考图按用途绑定到具体 item。参考图只是输入附件，不是输出图数量。模型单条限制必须按模型执行：Gemini 2.5 Flash Image 每条最多 3 张参考图；Gemini 3 Pro Image 每条最多 14 张参考图。不要把后端附件风控理解成 Pro 单条能力：按 output_count 展开后，所有 item 的参考图附件总数还有内部保护阈值 1000 个，inline base64 参考图解码后总量最多 128MB。这个 1000 只是服务器拒绝异常请求的保护阈值，不是推荐规模；参考图很多或总请求体较大时应主动拆分任务。
6. 参考图会按 output_count 重复消耗输入 token；大量任务、重复复用同一张参考图或参考图总体积较大时，优先使用 gs:// file_uri 或拆分成多组任务。
7. 选择 API Key 和模型：先获取当前可用的批量生图 Key/模型；如果用户指定模型且该 Key 支持，则使用用户指定模型；否则使用该 Key 可用模型中的默认/第一个。不要展示或询问内部 provider 名称。
8. 调用批量生图 API 提交、轮询、下载，不要求用户去页面里手填。

API 调用规范：
- 模型：GET ${joinEndpointPath(endpointBase.value, '/v1/images/batches/models')}
- 提交：POST ${joinEndpointPath(endpointBase.value, '/v1/images/batches')}
- 查询：GET ${joinEndpointPath(endpointBase.value, '/v1/images/batches/{id}')}
- 明细：GET ${joinEndpointPath(endpointBase.value, '/v1/images/batches/{id}/items')}
- 下载：GET ${joinEndpointPath(endpointBase.value, '/v1/images/batches/{id}/download')}
- 取消：POST ${joinEndpointPath(endpointBase.value, '/v1/images/batches/{id}/cancel')}

提交请求体：
{
  "model": "<按所选 Key 可用模型填写>",
  "task_name": "<从聊天推断；为空则用当前时间>",
  "image_size": "1K",
  "response_mime_type": "image/png",
  "items": [
    {
      "custom_id": "img_001",
      "prompt": "<第一条完整 prompt>",
      "output_count": 1,
      "reference_images": [
        {
          "id": "face",
          "type": "subject",
          "mime_type": "image/png",
          "data": "<base64，不含 data:image/png;base64, 前缀>"
        }
      ]
    }
  ]
}

必须遵守：
- 不要把 API Key 写入仓库、日志、提交记录或最终回复。
- 不要把参考图 base64 写入最终回复、日志或公开文件。恢复记录中只保存参考图文件名、用途、数量和请求 JSON 文件路径；若请求 JSON 文件包含 base64，应保存在用户指定输出目录且不要提交到仓库。
- output_count 表示同一 prompt 和参考图重复生成几张，默认 1，每条最多 4；这不是依赖 Gemini 单次请求返回多图，而是系统展开成多个真实任务项。提交前必须确认预计输出图总数不超过 200，超过就拆分成多组任务。绝不能因为参考图附件有更高的内部保护阈值，就提交会生成超过 200 张图的任务。
- 当前对用户的批量生图计费仍按成功输出图片数量结算，不单独对参考图加价。可以向用户说明：参考图会产生少量上游输入 token 和临时存储成本，且会随 output_count 重复计算；页面显示的冻结/结算金额按输出图片数量计算。
- 提交成功后，必须立刻在输出目录写入本地恢复记录，例如 batch-image-resume.json。不要在恢复记录里保存 API Key。
- 恢复记录至少包含：endpoint、task_name、batch_id、model、output_dir、request_file、submitted_at、last_status、status_url、items_url、download_url、prompt_count、expected_output_count，以及可用于失败重试的 custom_id 到 prompt 映射或请求 JSON 文件路径。
- 每次查询状态后更新恢复记录，写入 last_checked_at、last_status、成功数、失败数、实际扣费和失败摘要。会话中断或暂停后，下次必须能凭该文件继续查询、下载或重试。
- 不要高频轮询。首次查询等待约 20 到 30 秒；queued 状态每 60 到 120 秒查询一次；如果连续 3 次仍是 queued，就先停止主动查询，告诉用户任务仍在排队，并保留恢复记录，之后可继续其他任务或等待用户稍后让你恢复。
- running 状态每约 60 秒查询一次，服务器压力大或大批量任务时可以更久；processing_results 等接近完成的状态可每 20 到 45 秒查询一次。
- 任务完成后报告任务名、任务 id、成功数、失败数、实际扣费和保存路径。
- 只下载成功图片。部分失败时，先展示失败 custom_id、错误码、错误来源和简要原因。
- 重试只能重试失败项，不能重复提交已成功项。若历史任务没有保存失败项 prompt，必须告诉用户无法自动重试，并询问用户是否提供原 prompt。
- 取消任务前必须提醒：已被系统索引为成功的图片仍会按成功项结算扣费，其余冻结金额会释放。
- 图片预览按需加载；不要为了查看列表自动批量加载图片内容。`)

function joinEndpointPath(base: string, path: string): string {
  return `${base.replace(/\/+$/, '')}/${path.replace(/^\/+/, '')}`
}

function uniqueCustomID(raw: string, used: Set<string>, index: number): string {
  const base = raw.replace(/[^\w.-]+/g, '_').replace(/^_+|_+$/g, '') || `img_${String(index + 1).padStart(3, '0')}`
  let candidate = base
  let suffix = 2
  while (used.has(candidate)) {
    candidate = `${base}_${suffix}`
    suffix += 1
  }
  used.add(candidate)
  return candidate
}

function normalizeOutputCount(value: unknown): number {
  const parsed = Math.floor(Number(value || 1))
  if (!Number.isFinite(parsed)) return 1
  return Math.min(BATCH_IMAGE_MAX_OUTPUTS_PER_ITEM, Math.max(1, parsed))
}

function addPromptRow() {
  const prompt = promptDraft.value.trim()
  if (!prompt) return
  const outputCount = normalizeOutputCount(outputCountDraft.value)
  const used = new Set(promptRows.value.map(row => row.custom_id))
  const customID = uniqueCustomID(customIdDraft.value || `img_${String(promptRows.value.length + 1).padStart(3, '0')}`, used, promptRows.value.length)
  promptRows.value = [
    ...promptRows.value,
    {
      localId: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      custom_id: customID,
      prompt,
      output_count: outputCount,
      reference_images: referenceImageDrafts.value.map(({ name: _name, size: _size, ...ref }) => ref),
    },
  ]
  promptDraft.value = ''
  customIdDraft.value = ''
  outputCountDraft.value = 1
  referenceImageDrafts.value = []
}

function removePromptRow(index: number) {
  promptRows.value = promptRows.value.filter((_, currentIndex) => currentIndex !== index)
}

function removeReferenceImageDraft(index: number) {
  referenceImageDrafts.value = referenceImageDrafts.value.filter((_, currentIndex) => currentIndex !== index)
}

function referenceSource(image: ReferenceImageDraft) {
  return 'data:' + image.mime_type + ';base64,' + image.data
}

async function handleReferenceImageFiles(event: Event) {
  const request = ++fileRequest
  readingFiles.value = true
  formError.value = ''
  try {
    await readReferenceImages(event, request)
  } catch {
    if (request === fileRequest) formError.value = batchImageText('invalidReferenceImage')
  } finally {
    if (request === fileRequest) readingFiles.value = false
  }
}

async function readReferenceImages(event: Event, request: number) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (files.length === 0) return
  const limit = selectedModelReferenceLimit.value
  if (limit <= 0) {
    formError.value = t('batchImage.create.modelNoReferenceImages')
    return
  }
  const slots = Math.max(0, limit - referenceImageDrafts.value.length)
  if (slots <= 0) {
    formError.value = t('batchImage.create.refLimitReached', { limit })
    return
  }
  const accepted = files.slice(0, slots)
  if (accepted.length < files.length) {
    formError.value = t('batchImage.create.refLimitExceededIgnored', { limit })
  }
  const next: ReferenceImageDraft[] = []
  for (const file of accepted) {
    if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) {
      formError.value = t('batchImage.create.refFormatUnsupported')
      continue
    }
    if (file.size > 10 * 1024 * 1024) {
      formError.value = t('batchImage.create.refFileTooLarge', { name: file.name })
      continue
    }
    const data = await readFileAsBase64(file)
    if (request !== fileRequest) return
    next.push({
      id: file.name,
      type: 'reference',
      mime_type: file.type,
      data,
      name: file.name,
      size: file.size,
    })
  }
  referenceImageDrafts.value = [...referenceImageDrafts.value, ...next].slice(0, selectedModelReferenceLimit.value)
}

function readFileAsBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(reader.error || new Error('Failed to read file'))
    reader.onload = () => {
      const result = String(reader.result || '')
      resolve(result.includes(',') ? result.slice(result.indexOf(',') + 1) : result)
    }
    reader.readAsDataURL(file)
  })
}

async function loadApiKeys() {
  keysError.value = ''
  loadingKeys.value = true
  try {
    const response = await keysAPI.list(1, 100, { status: 'active', sort_by: 'created_at', sort_order: 'desc' })
    apiKeys.value = response.items || []
    if (!selectedApiKey.value && geminiApiKeys.value.length > 0) {
      form.apiKeyId = geminiApiKeys.value[0].id
    }
    if (filters.apiKeyId && !geminiApiKeys.value.some(key => String(key.id) === filters.apiKeyId)) {
      filters.apiKeyId = ''
    }
    if (!selectedApiKey.value) {
      availableBatchImageModels.value = []
      form.model = ''
    }
  } catch (error: any) {
    keysError.value = batchImageErrorMessage(error, batchImageText('loadKeysFailed'))
  } finally {
    loadingKeys.value = false
  }
}

async function loadAvailableModels() {
  const key = selectedApiKey.value
  const requestID = ++modelRequestSeq
  modelLoadError.value = ''
  availableBatchImageModels.value = []
  form.model = ''
  if (!key) {
    loadingModels.value = false
    return
  }
  loadingModels.value = true
  try {
    const result = await listBatchImageModels(key.key)
    if (requestID !== modelRequestSeq) return
    const seen = new Set<string>()
    availableBatchImageModels.value = (result.data || [])
      .map(model => String(model.id || '').trim())
      .filter((model) => {
        if (!model || seen.has(model)) return false
        seen.add(model)
        return true
      })
      .map(model => ({ value: model, label: model }))
    form.model = availableBatchImageModels.value[0]?.value || ''
  } catch (error: any) {
    if (requestID !== modelRequestSeq) return
    modelLoadError.value = batchImageErrorMessage(error, batchImageText('loadModelsFailed'))
  } finally {
    if (requestID === modelRequestSeq) {
      loadingModels.value = false
    }
  }
}

async function refreshPage() {
  clearTimeout(searchTimer)
  await loadApiKeys()
  if (!keysError.value) await loadBatchJobs()
}

function searchJobs({ reason }: { reason: string }) {
  clearTimeout(searchTimer)
  if (reason === 'input') searchTimer = setTimeout(applyFilters, 300)
  else applyFilters()
}

function setFilter(filter: 'apiKeyId' | 'status' | 'downloaded', value: string | null) {
  filters[filter] = value ?? ''
  applyFilters()
}

function applyFilters() {
  clearTimeout(searchTimer)
  pagination.page = 1
  selectedJobIds.value = new Set()
  void loadBatchJobs()
}

function resetFilters() {
  filters.taskName = ''
  filters.apiKeyId = ''
  filters.status = ''
  filters.downloaded = ''
  applyFilters()
}

function listOptions(): BatchImageJobsListOptions {
  const options: BatchImageJobsListOptions = {
    limit: pagination.page_size,
    cursor: String((pagination.page - 1) * pagination.page_size),
  }
  if (filters.taskName.trim()) options.taskName = filters.taskName.trim()
  if (filters.status) options.status = filters.status
  if (filters.downloaded) options.downloaded = filters.downloaded
  return options
}

function toJobRow(job: BatchImageJob, key = selectedApiKey.value): BatchImageJobRow {
  return {
    id: job.id,
    task_name: job.task_name || defaultTaskName(job.created_at),
    parent_batch_id: job.parent_batch_id || null,
    status: job.status,
    model: job.model,
    provider: job.provider,
    item_count: job.item_count,
    success_count: job.success_count,
    fail_count: job.fail_count,
    estimated_cost: job.estimated_cost,
    hold_amount: job.hold_amount,
    actual_cost: job.actual_cost,
    created_at: job.created_at,
    downloaded_at: job.downloaded_at,
    api_key_id: key?.id || 0,
    api_key_name: key?.name || '',
    child_count: 0,
  }
}

function applyChildCounts(rows: BatchImageJobRow[]) {
  const counts = new Map<string, number>()
  for (const row of rows) {
    if (!row.parent_batch_id) continue
    counts.set(row.parent_batch_id, (counts.get(row.parent_batch_id) || 0) + 1)
  }
  return rows.map(row => ({ ...row, child_count: counts.get(row.id) || 0 }))
}

function displayJob<T extends Pick<BatchImageJob, 'id' | 'parent_batch_id' | 'status' | 'item_count' | 'success_count' | 'fail_count' | 'estimated_cost' | 'hold_amount' | 'actual_cost'>>(job: T): T {
  if (job.parent_batch_id) return job
  const children = childrenByParent.value.get(job.id) || []
  if (!children.length) return job

  const childSuccess = children.reduce((sum, child) => sum + child.success_count, 0)
  const childEstimated = children.reduce((sum, child) => sum + child.estimated_cost, 0)
  const childHold = children.reduce((sum, child) => sum + child.hold_amount, 0)
  const childActual = children.reduce((sum, child) => sum + (child.actual_cost || 0), 0)
  const childActualReady = children.every(child => child.actual_cost !== null)
  const successCount = Math.min(job.item_count, job.success_count + childSuccess)
  const failCount = Math.max(0, job.item_count - successCount)
  const actualCost = job.actual_cost === null
    ? (childActualReady ? childActual : null)
    : job.actual_cost + childActual

  return {
    ...job,
    success_count: successCount,
    fail_count: failCount,
    status: failCount === 0 && TERMINAL_STATUSES.has(job.status) ? 'completed' : job.status,
    estimated_cost: job.estimated_cost + childEstimated,
    hold_amount: job.hold_amount + childHold,
    actual_cost: actualCost,
  }
}

function hasChildJobs(batchId: string) {
  return (childrenByParent.value.get(batchId) || []).length > 0
}

function toggleChildRows(batchId: string) {
  const next = new Set(expandedParentIds.value)
  if (next.has(batchId)) next.delete(batchId)
  else next.add(batchId)
  expandedParentIds.value = next
}

function closeMoreMenu() {
  openMoreJobId.value = ''
}

function dismissMore() {
  closeMoreMenu()
  moreTrigger?.focus({ preventScroll: true })
}

function onMoreTab(event: KeyboardEvent) {
  const buttons = morePanel.value?.querySelectorAll('button:enabled')
  if (buttons && event.target === buttons[event.shiftKey ? 0 : buttons.length - 1]) dismissMore()
}

function toggleMoreMenu(job: BatchImageJobRow, event: MouseEvent) {
  if (openMoreJobId.value === job.id) {
    closeMoreMenu()
    return
  }
  const trigger = event.currentTarget as HTMLElement | null
  const rect = trigger?.getBoundingClientRect()
  if (!rect) return
  moreTrigger = trigger
  const menuWidth = 188
  const margin = 8
  const left = Math.max(margin, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - margin))
  const menuHeight = (canRetry(job) && canDeleteRecord(job) ? 2 : 1) * 44 + 12
  const top = rect.bottom + menuHeight + margin > window.innerHeight ? rect.top - menuHeight - margin : rect.bottom + margin
  moreMenuStyle.value = {
    left: `${left}px`,
    top: `${Math.max(margin, top)}px`,
  }
  openMoreJobId.value = job.id
  nextTick(() => morePanel.value?.querySelector<HTMLButtonElement>('button:enabled')?.focus({ preventScroll: true }))
}

function cancelPromptPopoverClose() {
  if (!promptPopoverCloseTimer) return
  clearTimeout(promptPopoverCloseTimer)
  promptPopoverCloseTimer = null
}

function cancelPromptPopoverOpen() {
  if (!promptPopoverOpenTimer) return
  clearTimeout(promptPopoverOpenTimer)
  promptPopoverOpenTimer = null
}

function closePromptPopover(event?: Event) {
  if (event?.type === 'scroll' && event.target instanceof Element && event.target.closest('.prompt-popup')) return
  cancelPromptPopoverOpen()
  cancelPromptPopoverClose()
  promptPopover.visible = false
  promptPopover.text = ''
  promptPopover.style = {}
  activePromptPopoverTarget = null
}

function schedulePromptPopoverClose() {
  cancelPromptPopoverOpen()
  cancelPromptPopoverClose()
  promptPopoverCloseTimer = setTimeout(() => {
    closePromptPopover()
  }, 180)
}

function schedulePromptPopoverOpen(event: MouseEvent | PointerEvent, text: string) {
  const target = event.currentTarget as HTMLElement | null
  if (!target) return
  const value = String(text || '').trim()
  if (!value || value === '-') return
  activePromptPopoverTarget = target
  cancelPromptPopoverOpen()
  cancelPromptPopoverClose()
  promptPopoverOpenTimer = setTimeout(() => {
    if (activePromptPopoverTarget !== target || !document.body.contains(target)) return
    openPromptPopover(target, value)
  }, 520)
}

function showPromptPopover(event: MouseEvent | FocusEvent, text: string) {
  const value = String(text || '').trim()
  if (!value || value === '-') return
  const target = event.currentTarget as HTMLElement | null
  cancelPromptPopoverClose()
  cancelPromptPopoverOpen()
  if (!target) return
  activePromptPopoverTarget = target
  openPromptPopover(target, value)
}

function openPromptPopover(target: HTMLElement, value: string) {
  const rect = target.getBoundingClientRect()
  if (!rect) return
  const viewportWidth = window.innerWidth || 1280
  const viewportHeight = window.innerHeight || 720
  const width = Math.min(440, viewportWidth - 32)
  const left = Math.max(16, Math.min(rect.left, viewportWidth - width - 16))
  const estimatedHeight = Math.min(232, viewportHeight - 32)
  const preferredTop = rect.bottom + 8
  const top = preferredTop + estimatedHeight > viewportHeight
    ? Math.max(16, rect.top - estimatedHeight - 8)
    : preferredTop
  promptPopover.text = value
  promptPopover.style = {
    left: `${left}px`,
    top: `${top}px`,
    width: `${width}px`,
  }
  promptPopover.visible = true
}

function copyPromptPopover() {
  if (!promptPopover.text) return
  void copyToClipboard(promptPopover.text, t('batchImage.promptPopover.copied'))
}

async function loadBatchJobs() {
  const request = ++listRequest
  jobsError.value = ''
  const keys = filteredApiKeys.value
  if (!keys.length) {
    loadingJobs.value = false
    batchJobs.value = []
    pagination.has_more = false
    return
  }
  loadingJobs.value = true
  closeMoreMenu()
  try {
    const options = listOptions()
    const results = await Promise.all(keys.map(async (key) => {
      const result = await listBatchImageJobs(key.key, options)
      return {
        hasMore: Boolean(result.has_more),
        rows: (result.data || []).map(job => toJobRow(job, key)),
      }
    }))
    if (request !== listRequest) return
    batchJobs.value = applyChildCounts(results
      .flatMap(result => result.rows)
      .sort((a, b) => b.created_at - a.created_at)
      .slice(0, pagination.page_size))
    pagination.has_more = results.some(result => result.hasMore)
    selectedJobIds.value = new Set([...selectedJobIds.value].filter(id => visibleBatchJobs.value.some(job => job.id === id)))
  } catch (error: any) {
    if (request === listRequest) jobsError.value = batchImageErrorMessage(error, batchImageText('loadJobsFailed'))
  } finally {
    if (request === listRequest) loadingJobs.value = false
  }
}

function upsertJob(job: BatchImageJob) {
  const next = toJobRow(job)
  const index = batchJobs.value.findIndex(item => item.id === job.id)
  if (index >= 0) {
    const rows = [...batchJobs.value]
    rows[index] = { ...next, is_child: rows[index].is_child }
    batchJobs.value = applyChildCounts(rows)
    return
  }
  batchJobs.value = applyChildCounts([next, ...batchJobs.value].slice(0, pagination.page_size))
}

function handlePageChange(page: number) {
  if (page < 1 || page === pagination.page) return
  pagination.page = page
  selectedJobIds.value = new Set()
  void loadBatchJobs()
}

function handlePageSizeChange(value: string | number | boolean | null) {
  if (value === null || typeof value === 'boolean') return
  const nextSize = Math.min(Math.max(Number(value) || 20, 1), 100)
  pagination.page_size = nextSize
  pagination.page = 1
  setPersistedPageSize(nextSize)
  selectedJobIds.value = new Set()
  void loadBatchJobs()
}

function openCreateModal() {
  showCreateModal.value = true
  if (!apiKeys.value.length) {
    void loadApiKeys()
  }
}

function closeCreateModal() {
  if (submitting.value) return
  showCreateModal.value = false
  resetCreateDraft()
}

function resetCreateDraft() {
  fileRequest++
  readingFiles.value = false
  formError.value = ''
  referencePreview.value = ''
  modelQuery.value = ''
  keyQuery.value = ''
  form.taskName = ''
  form.responseMimeType = 'image/png'
  promptRows.value = []
  promptDraft.value = ''
  customIdDraft.value = ''
  outputCountDraft.value = 1
  referenceImageDrafts.value = []
}

function closeDetail() {
  stopPolling()
  confirmation.value = null
  detailRequest++
  refreshing.value = false
  detailError.value = ''
  itemsError.value = ''
  currentJob.value = null
  selectedBatchId.value = ''
  selectedBatchApiKeyId.value = 0
  items.value = []
  clearItemPreviews()
}

function keyForSelectedBatch(): ApiKey | null {
  if (selectedBatchApiKeyId.value) {
    const key = geminiApiKeys.value.find(item => item.id === selectedBatchApiKeyId.value)
    if (key) return key
  }
  return selectedApiKey.value
}

function requireApiKey(): ApiKey | null {
  if (!selectedApiKey.value) {
    appStore.showError(batchImageText('selectApiKey'))
    return null
  }
  return selectedApiKey.value
}

function validateForm(): boolean {
  if (!requireApiKey()) return false
  if (!form.model) {
    formError.value = availableBatchImageModels.value.length === 0 ? batchImageText('noModelsForKey') : batchImageText('selectModel')
    return false
  }
  if (parsedItems.value.length === 0) {
    formError.value = batchImageText('promptRequired')
    return false
  }
  if (estimatedOutputCount.value > BATCH_IMAGE_MAX_OUTPUTS_PER_JOB) {
    formError.value = batchImageText('tooManyOutputImages')
    return false
  }
  const refLimit = selectedModelReferenceLimit.value
  if (promptRows.value.some(row => row.reference_images.length > refLimit)) {
    formError.value = batchImageText('tooManyReferenceImages')
    return false
  }
  return true
}

async function submitJob() {
  if (submitting.value || readingFiles.value || loadingModels.value) return
  formError.value = ''
  if (promptDraft.value.trim()) addPromptRow()
  if (!validateForm()) return
  const key = requireApiKey()
  if (!key) return
	  submitting.value = true
	  try {
	    const job = await submitBatchImageJob(
	      key.key,
	      {
	        model: form.model,
        task_name: form.taskName.trim() || defaultTaskName(),
        image_size: '1K',
        response_mime_type: form.responseMimeType,
        items: parsedItems.value,
	      },
	      `sub2api-ui-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`,
	    )
	    currentJob.value = job
	    selectedBatchId.value = job.id
	    selectedBatchApiKeyId.value = key.id
	    items.value = []
	    upsertJob(job)
	    showCreateModal.value = false
	    resetCreateDraft()
	    appStore.showSuccess(batchImageText('submitted'))
	    void loadItems()
	    startPolling()
  } catch (error: any) {
    formError.value = batchImageErrorMessage(error, batchImageText('submitFailed'))
  } finally {
    submitting.value = false
  }
}

async function refreshSelected() {
  if (!selectedBatchId.value) return
  const key = keyForSelectedBatch() || requireApiKey()
  if (!key) return
  const request = ++detailRequest
  detailError.value = ''
  refreshing.value = true
  try {
    const job = await getBatchImageJob(key.key, selectedBatchId.value)
    if (request !== detailRequest || job.id !== selectedBatchId.value) return
    currentJob.value = job
    upsertJob(job)
    if (TERMINAL_STATUSES.has(job.status)) stopPolling()
  } catch (error: any) {
    if (request === detailRequest) detailError.value = batchImageErrorMessage(error, batchImageText('refreshFailed'))
  } finally {
    if (request === detailRequest) refreshing.value = false
  }
}

async function refreshDetail() {
  await Promise.all([
    refreshSelected(),
    loadItems(),
  ])
}

function selectJob(batchId: string) {
  closeMoreMenu()
  detailError.value = ''
  const row = batchJobs.value.find(job => job.id === batchId)
  if (row?.api_key_id && geminiApiKeys.value.some(key => key.id === row.api_key_id)) {
    form.apiKeyId = row.api_key_id
    selectedBatchApiKeyId.value = row.api_key_id
  } else {
    selectedBatchApiKeyId.value = 0
  }
  selectedBatchId.value = batchId
  currentJob.value = null
  items.value = []
  void refreshSelected()
  void loadItems()
}

function startPolling() {
  stopPolling()
  pollTimer = setInterval(() => {
    if (!currentJob.value || TERMINAL_STATUSES.has(currentJob.value.status)) {
      stopPolling()
      return
    }
    void refreshSelected()
  }, 8000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function canCancel(job: Pick<BatchImageJob, 'status'>) {
  return !TERMINAL_STATUSES.has(job.status)
}

function canDownload(job: Pick<BatchImageJob, 'status' | 'success_count'>) {
  return job.status === 'completed' && job.success_count > 0
}

function canRetry(job: Pick<BatchImageJob, 'status' | 'fail_count'>) {
  const display = 'id' in job ? displayJob(job as BatchImageJob) : job
  return TERMINAL_STATUSES.has(display.status) && display.fail_count > 0
}

function isDownloadingJob(batchId: string) {
  return downloading.value && downloadingBatchId.value === batchId
}

function applyJobApiKey(job: BatchImageJobRow | Pick<BatchImageJob, 'id'>) {
  if ('api_key_id' in job && job.api_key_id && geminiApiKeys.value.some(key => key.id === job.api_key_id)) {
    form.apiKeyId = job.api_key_id
  }
}

function apiKeyForJob(job: BatchImageJobRow | Pick<BatchImageJob, 'id'>): ApiKey | null {
  if ('api_key_id' in job && job.api_key_id) {
    return geminiApiKeys.value.find(key => key.id === job.api_key_id) || null
  }
  return selectedApiKey.value
}

function toggleJobSelection(batchId: string, checked: boolean) {
  const next = new Set(selectedJobIds.value)
  if (checked) next.add(batchId)
  else next.delete(batchId)
  selectedJobIds.value = next
}

function toggleAllVisible(checked: boolean) {
  const next = new Set(selectedJobIds.value)
  for (const job of visibleBatchJobs.value) {
    if (checked) next.add(job.id)
    else next.delete(job.id)
  }
  selectedJobIds.value = next
}

function canDeleteRecord(job: Pick<BatchImageJob, 'status'>) {
  return TERMINAL_STATUSES.has(job.status)
}

function askCancel(job: BatchImageJob) {
  confirmation.value = {
    title: t('batchImage.actions.cancelJob'), message: batchImageText('cancelConfirm'),
    run: () => cancelSelected(job.id),
  }
}

function askDelete(job: BatchImageJobRow) {
  dismissMore()
  confirmation.value = {
    title: t('batchImage.actions.deleteRecords'), message: batchImageText('deleteConfirm'),
    run: () => deleteJob(job),
  }
}

function askDeleteSelected() {
  const targets = selectedRows.value.filter(canDeleteRecord)
  if (!targets.length) return
  confirmation.value = {
    title: t('batchImage.actions.deleteRecords'), message: batchImageText('deleteSelectedConfirm'),
    run: () => deleteSelectedJobs(targets),
  }
}

function confirmAction() {
  const action = confirmation.value
  confirmation.value = null
  void action?.run()
}

async function cancelSelected(batchId: string) {
  if (!currentJob.value || currentJob.value.id !== batchId || !canCancel(currentJob.value) || cancelling.value) return
  const key = keyForSelectedBatch() || requireApiKey()
  if (!key) return
  cancelling.value = true
  try {
    const job = await cancelBatchImageJob(key.key, batchId)
    if (selectedBatchId.value === batchId) {
      detailRequest++
      refreshing.value = false
      currentJob.value = job
      upsertJob(job)
    } else {
      void loadBatchJobs()
    }
    appStore.showSuccess(batchImageText('cancelled'))
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('cancelFailed')))
  } finally {
    cancelling.value = false
  }
}

async function downloadSelected() {
  if (!currentJob.value) return
  await downloadJob(currentJob.value)
}

async function retrySelected() {
  if (!currentJob.value) return
  await retryFailedJob(currentJob.value)
}

async function retryFailedJob(job: BatchImageJobRow | BatchImageJob) {
  if (!canRetry(job) || retryingBatchId.value) return
  closeMoreMenu()
  const key = apiKeyForJob(job) || keyForSelectedBatch() || requireApiKey()
  if (!key) return
  retryingBatchId.value = job.id
  try {
    const sourceItems = await ensureItemsForRetry(key.key, job.id)
    const failedItems = sourceItems
      .filter(item => item.status === 'failed')
      .map(item => ({ custom_id: retryCustomID(item.custom_id), prompt: String(item.prompt_preview || '').trim() }))
      .filter(item => item.prompt)
    if (failedItems.length === 0) {
      appStore.showError(batchImageText('retryMissingPrompts'))
      return
    }
    const retryJob = await submitBatchImageJob(
      key.key,
      {
        model: job.model,
        task_name: `${job.task_name || defaultTaskName()} ${t('batchImage.messages.retryTaskNameSuffix')}`,
        parent_batch_id: rootBatchIdForRetry(job),
        provider: job.provider,
        image_size: '1K',
        response_mime_type: form.responseMimeType,
        items: failedItems,
      },
      `sub2api-ui-retry-${job.id}-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`,
    )
    detailRequest++
    refreshing.value = false
    detailError.value = ''
    currentJob.value = retryJob
    selectedBatchId.value = retryJob.id
    selectedBatchApiKeyId.value = key.id
    items.value = []
    upsertJob(retryJob)
    if (retryJob.parent_batch_id) {
      expandedParentIds.value = new Set([...expandedParentIds.value, retryJob.parent_batch_id])
    }
    appStore.showSuccess(batchImageText('retrySubmitted'))
    void loadItems()
    startPolling()
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('retryFailed')))
  } finally {
    retryingBatchId.value = ''
  }
}

async function ensureItemsForRetry(apiKey: string, batchId: string) {
  if (selectedBatchId.value === batchId && items.value.length > 0) {
    return items.value
  }
  const result = await listBatchImageItems(apiKey, batchId)
  return result.data || []
}

function retryCustomID(customID: string) {
  const base = String(customID || 'item').replace(/[^\w.-]+/g, '_').replace(/^_+|_+$/g, '') || 'item'
  return `${base}_retry_${Date.now().toString(36)}`
}

function rootBatchIdForRetry(job: BatchImageJobRow | BatchImageJob) {
  return job.parent_batch_id || job.id
}

async function downloadJob(job: (BatchImageJobRow | Pick<BatchImageJob, 'id'>)) {
  if (downloading.value) return
  closeMoreMenu()
  applyJobApiKey(job)
  const key = apiKeyForJob(job) || requireApiKey()
  if (!key) return
  downloading.value = true
  downloadingBatchId.value = job.id
  try {
    const blob = await downloadBatchImageZip(key.key, job.id)
    saveBlob(blob, `${job.id}.zip`)
    markJobDownloaded(job.id)
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('downloadFailed')))
  } finally {
    downloading.value = false
    downloadingBatchId.value = ''
  }
}

async function downloadSelectedJobs() {
  if (bulkDownloading.value || selectedDownloadableRows.value.length === 0) return
  bulkDownloading.value = true
  try {
    for (const row of selectedDownloadableRows.value) {
      const key = apiKeyForJob(row)
      if (!key) continue
      downloading.value = true
      downloadingBatchId.value = row.id
      const blob = await downloadBatchImageZip(key.key, row.id)
      saveBlob(blob, `${row.id}.zip`)
      markJobDownloaded(row.id)
    }
    appStore.showSuccess(batchImageText('batchDownloadStarted'))
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('downloadFailed')))
  } finally {
    bulkDownloading.value = false
    downloading.value = false
    downloadingBatchId.value = ''
  }
}

async function deleteJob(job: BatchImageJobRow) {
  if (!canDeleteRecord(job) || deletingBatchId.value) return
  closeMoreMenu()
  const key = apiKeyForJob(job)
  if (!key) return
  deletingBatchId.value = job.id
  try {
    await deleteBatchImageJobRecord(key.key, job.id)
    removeJobFromList(job.id)
    appStore.showSuccess(batchImageText('deleted'))
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('deleteFailed')))
  } finally {
    deletingBatchId.value = ''
  }
}

async function deleteSelectedJobs(rows: BatchImageJobRow[]) {
  if (bulkDeleting.value || rows.length === 0) return
  bulkDeleting.value = true
  try {
    for (const row of rows) {
      const key = apiKeyForJob(row)
      if (!key) continue
      deletingBatchId.value = row.id
      await deleteBatchImageJobRecord(key.key, row.id)
      removeJobFromList(row.id)
    }
    appStore.showSuccess(batchImageText('deleted'))
  } catch (error: any) {
    appStore.showError(batchImageErrorMessage(error, batchImageText('deleteFailed')))
  } finally {
    bulkDeleting.value = false
    deletingBatchId.value = ''
  }
}

function markJobDownloaded(batchId: string) {
  const downloadedAt = Math.floor(Date.now() / 1000)
  batchJobs.value = batchJobs.value.map(job => job.id === batchId ? { ...job, downloaded_at: job.downloaded_at || downloadedAt } : job)
  if (currentJob.value?.id === batchId && !currentJob.value.downloaded_at) {
    currentJob.value = { ...currentJob.value, downloaded_at: downloadedAt }
  }
}

function removeJobFromList(batchId: string) {
  batchJobs.value = batchJobs.value.filter(job => job.id !== batchId)
  toggleJobSelection(batchId, false)
  if (currentJob.value?.id === batchId) closeDetail()
}

function canLoadItemPreview(item: BatchImageItem) {
  return (item.status === 'succeeded' || item.status === 'success') && item.image_count > 0
}

function isSuccessfulImageItem(item: Pick<BatchImageItem, 'status' | 'image_count'>) {
  return (item.status === 'succeeded' || item.status === 'success') && item.image_count > 0
}

function detailRootBatchId() {
  return currentJob.value?.parent_batch_id || selectedBatchId.value || currentJob.value?.id || ''
}

function isChildDetailItem(item: Pick<BatchImageDetailItem, 'batch_id'>) {
  const rootBatchId = detailRootBatchId()
  return Boolean(rootBatchId && item.batch_id && item.batch_id !== rootBatchId)
}

function retrySourceCustomID(customID: string) {
  return String(customID || '').replace(/(?:_retry_[a-z0-9]+)+$/i, '')
}

function isRecoveredOriginalFailure(item: BatchImageDetailItem) {
  const rootBatchId = detailRootBatchId()
  return Boolean(
    rootBatchId
    && item.batch_id === rootBatchId
    && item.status === 'failed'
    && recoveredOriginalCustomIds.value.has(item.custom_id),
  )
}

function previewCacheSupported() {
  return typeof window !== 'undefined' && 'indexedDB' in window
}

function previewCacheKey(batchId: string, customID: string, imageIndex = 0) {
  return [batchId, customID, imageIndex].map(part => encodeURIComponent(String(part))).join(':')
}

function itemPreviewKey(item: Pick<BatchImageItem, 'batch_id' | 'custom_id'>) {
  return previewCacheKey(item.batch_id || selectedBatchId.value || currentJob.value?.id || '', item.custom_id, 0)
}

function idbRequest<T>(request: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error)
  })
}

function openPreviewCacheDB(): Promise<IDBDatabase | null> {
  if (!previewCacheSupported()) return Promise.resolve(null)
  if (previewCacheDBPromise) return previewCacheDBPromise

  previewCacheDBPromise = new Promise((resolve) => {
    const request = window.indexedDB.open(PREVIEW_CACHE_DB_NAME, 1)
    request.onupgradeneeded = () => {
      const db = request.result
      if (!db.objectStoreNames.contains(PREVIEW_CACHE_STORE_NAME)) {
        const store = db.createObjectStore(PREVIEW_CACHE_STORE_NAME, { keyPath: 'key' })
        store.createIndex('lastAccessedAt', 'lastAccessedAt', { unique: false })
      }
    }
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => resolve(null)
    request.onblocked = () => resolve(null)
  })
  return previewCacheDBPromise
}

async function getCachedPreviewBlob(cacheKey: string): Promise<Blob | null> {
  const db = await openPreviewCacheDB()
  if (!db) return null
  const record = await idbRequest<PreviewCacheRecord | undefined>(
    db.transaction(PREVIEW_CACHE_STORE_NAME, 'readonly').objectStore(PREVIEW_CACHE_STORE_NAME).get(cacheKey),
  ).catch(() => undefined)
  if (!record?.blob) return null

  const now = Date.now()
  if (now - record.createdAt > PREVIEW_CACHE_MAX_AGE_MS) {
    void deleteCachedPreview(cacheKey)
    return null
  }
  void touchCachedPreview(cacheKey, now)
  return record.blob
}

async function hydrateCachedItemPreviews(detailItems: BatchImageDetailItem[], request: number) {
  const previewableItems = detailItems.filter(item => canLoadItemPreview(item))
  if (!previewableItems.length || !previewCacheSupported()) return

  await Promise.all(previewableItems.map(async (item) => {
    const batchId = item.batch_id || selectedBatchId.value || currentJob.value?.id || ''
    const previewKey = itemPreviewKey(item)
    if (!batchId || itemPreviewUrls[previewKey] || previewErrorIds.value.has(previewKey)) return
    const cached = await getCachedPreviewBlob(previewCacheKey(batchId, item.custom_id, 0)).catch(() => null)
    if (request !== itemsRequest || !cached || itemPreviewUrls[previewKey] || previewLoadingIds.value.has(previewKey)) return
    itemPreviewUrls[previewKey] = URL.createObjectURL(cached)
  }))
}

async function putCachedPreviewBlob(cacheKey: string, blob: Blob) {
  const db = await openPreviewCacheDB()
  if (!db) return
  const now = Date.now()
  const record: PreviewCacheRecord = {
    key: cacheKey,
    blob,
    size: blob.size,
    createdAt: now,
    lastAccessedAt: now,
  }
  await idbRequest(db.transaction(PREVIEW_CACHE_STORE_NAME, 'readwrite').objectStore(PREVIEW_CACHE_STORE_NAME).put(record)).catch(() => null)
  void cleanupPreviewCache()
}

async function touchCachedPreview(cacheKey: string, lastAccessedAt: number) {
  const db = await openPreviewCacheDB()
  if (!db) return
  const record = await idbRequest<PreviewCacheRecord | undefined>(
    db.transaction(PREVIEW_CACHE_STORE_NAME, 'readonly').objectStore(PREVIEW_CACHE_STORE_NAME).get(cacheKey),
  ).catch(() => undefined)
  if (!record) return
  record.lastAccessedAt = lastAccessedAt
  await idbRequest(db.transaction(PREVIEW_CACHE_STORE_NAME, 'readwrite').objectStore(PREVIEW_CACHE_STORE_NAME).put(record)).catch(() => null)
}

async function deleteCachedPreview(cacheKey: string) {
  const db = await openPreviewCacheDB()
  if (!db) return
  await idbRequest(db.transaction(PREVIEW_CACHE_STORE_NAME, 'readwrite').objectStore(PREVIEW_CACHE_STORE_NAME).delete(cacheKey)).catch(() => null)
}

async function cleanupPreviewCache() {
  const db = await openPreviewCacheDB()
  if (!db) return
  const records = await idbRequest<PreviewCacheRecord[]>(
    db.transaction(PREVIEW_CACHE_STORE_NAME, 'readonly').objectStore(PREVIEW_CACHE_STORE_NAME).getAll(),
  ).catch(() => [])
  if (!records.length) return

  const now = Date.now()
  const sorted = [...records].sort((a, b) => a.lastAccessedAt - b.lastAccessedAt)
  const deleteKeys = new Set<string>()
  let totalBytes = 0
  let keptCount = 0

  for (const record of sorted) {
    if (now - record.createdAt > PREVIEW_CACHE_MAX_AGE_MS) {
      deleteKeys.add(record.key)
      continue
    }
    totalBytes += record.size || record.blob?.size || 0
    keptCount += 1
  }

  for (const record of sorted) {
    if (deleteKeys.has(record.key)) continue
    if (keptCount <= PREVIEW_CACHE_MAX_ENTRIES && totalBytes <= PREVIEW_CACHE_MAX_BYTES) break
    deleteKeys.add(record.key)
    totalBytes -= record.size || record.blob?.size || 0
    keptCount -= 1
  }

  if (!deleteKeys.size) return
  const store = db.transaction(PREVIEW_CACHE_STORE_NAME, 'readwrite').objectStore(PREVIEW_CACHE_STORE_NAME)
  for (const key of deleteKeys) {
    store.delete(key)
  }
}

async function createThumbnailBlob(blob: Blob): Promise<Blob> {
  const source = await loadPreviewImageSource(blob)
  const width = source.width
  const height = source.height
  const scale = Math.min(1, PREVIEW_THUMBNAIL_MAX_EDGE / Math.max(width, height))
  const targetWidth = Math.max(1, Math.round(width * scale))
  const targetHeight = Math.max(1, Math.round(height * scale))
  const canvas = document.createElement('canvas')
  canvas.width = targetWidth
  canvas.height = targetHeight
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('canvas unavailable')
  ctx.drawImage(source.image, 0, 0, targetWidth, targetHeight)
  source.close()
  return await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((thumbnail) => {
      if (thumbnail) resolve(thumbnail)
      else reject(new Error('thumbnail unavailable'))
    }, 'image/webp', PREVIEW_THUMBNAIL_QUALITY)
  })
}

async function loadPreviewImageSource(blob: Blob): Promise<{ image: PreviewImageSource, width: number, height: number, close: () => void }> {
  if ('createImageBitmap' in window) {
    const bitmap = await window.createImageBitmap(blob)
    return {
      image: bitmap,
      width: bitmap.width,
      height: bitmap.height,
      close: () => bitmap.close(),
    }
  }

  const url = URL.createObjectURL(blob)
  try {
    const image = await new Promise<HTMLImageElement>((resolve, reject) => {
      const img = new Image()
      img.onload = () => resolve(img)
      img.onerror = () => reject(new Error('image unavailable'))
      img.src = url
    })
    return {
      image,
      width: image.naturalWidth || image.width,
      height: image.naturalHeight || image.height,
      close: () => URL.revokeObjectURL(url),
    }
  } catch (error) {
    URL.revokeObjectURL(url)
    throw error
  }
}

async function loadItems() {
  const batchId = selectedBatchId.value || currentJob.value?.id || ''
  if (!batchId) return
  const key = keyForSelectedBatch() || requireApiKey()
  if (!key) return
  clearItemPreviews()
  const request = itemsRequest
  itemsError.value = ''
  loadingItems.value = true
  try {
    const jobs = detailJobsForBatch(batchId)
    const results = await Promise.all(jobs.map(async (job) => {
      const result = await listBatchImageItems(key.key, job.id)
      return (result.data || []).map(item => ({
        ...item,
        batch_id: job.id,
        source_task_name: detailSourceName(job, batchId),
      }))
    }))
    if (request !== itemsRequest) return
    const detailItems = results.flat()
    items.value = detailItems
    void hydrateCachedItemPreviews(detailItems, request)
  } catch (error: any) {
    if (request === itemsRequest) itemsError.value = batchImageErrorMessage(error, batchImageText('loadItemsFailed'))
  } finally {
    if (request === itemsRequest) loadingItems.value = false
  }
}

function detailJobsForBatch(batchId: string): BatchImageJobRow[] {
  const row = batchJobs.value.find(job => job.id === batchId)
  const base = row || (currentJob.value && currentJob.value.id === batchId ? toJobRow(currentJob.value, keyForSelectedBatch() || selectedApiKey.value) : null)
  if (!base) return []
  if (base.parent_batch_id) return [base]
  return [base, ...(childrenByParent.value.get(base.id) || [])]
}

function detailSourceName(job: Pick<BatchImageJobRow, 'id' | 'task_name' | 'parent_batch_id'>, rootBatchId: string) {
  const name = job.task_name || job.id
  if (job.id === rootBatchId) return t('batchImage.detail.mainTask', { name })
  return t('batchImage.detail.childTask', { name })
}

async function loadItemPreview(item: BatchImageItem) {
  const batchId = item.batch_id || selectedBatchId.value || currentJob.value?.id || ''
  const previewKey = itemPreviewKey(item)
  if (!batchId || !canLoadItemPreview(item) || (itemPreviewUrls[previewKey] && !previewErrorIds.value.has(previewKey))) return
  const key = keyForSelectedBatch() || requireApiKey()
  if (!key) return
  const request = itemsRequest
  const cacheKey = previewCacheKey(batchId, item.custom_id, 0)
  previewLoadingIds.value = new Set([...previewLoadingIds.value, previewKey])
  try {
    previewErrorIds.value = new Set([...previewErrorIds.value].filter(id => id !== previewKey))
    if (itemPreviewUrls[previewKey]) {
      URL.revokeObjectURL(itemPreviewUrls[previewKey])
      delete itemPreviewUrls[previewKey]
    }
    const cached = await getCachedPreviewBlob(cacheKey)
    if (request !== itemsRequest) return
    if (cached) {
      itemPreviewUrls[previewKey] = URL.createObjectURL(cached)
      return
    }
    const blob = await getBatchImageItemContent(key.key, batchId, item.custom_id, 0)
    const thumbnail = await createThumbnailBlob(blob).catch(() => blob)
    if (request !== itemsRequest) return
    itemPreviewUrls[previewKey] = URL.createObjectURL(thumbnail)
    if (thumbnail !== blob || thumbnail.size <= 1024 * 1024) {
      void putCachedPreviewBlob(cacheKey, thumbnail)
    }
  } catch (error: any) {
    if (request !== itemsRequest) return
    previewErrorIds.value = new Set([...previewErrorIds.value, previewKey])
    appStore.showError(batchImageErrorMessage(error, batchImageText('loadPreviewFailed')))
  } finally {
    if (request === itemsRequest) previewLoadingIds.value.delete(previewKey)
  }
}

function openImagePreview(item: BatchImageItem) {
  const previewKey = itemPreviewKey(item)
  if (!itemPreviewUrls[previewKey] || previewErrorIds.value.has(previewKey)) return
  previewImageItem.value = item
}

function closeImagePreview() {
  referencePreview.value = ''
  previewImageItem.value = null
}

function handlePreviewError(customID: string) {
  if (itemPreviewUrls[customID]) {
    URL.revokeObjectURL(itemPreviewUrls[customID])
    delete itemPreviewUrls[customID]
  }
  previewErrorIds.value = new Set([...previewErrorIds.value, customID])
}

function clearItemPreviews() {
  itemsRequest++
  loadingItems.value = false
  closePromptPopover()
  for (const url of Object.values(itemPreviewUrls)) {
    if (url) URL.revokeObjectURL(url)
  }
  for (const key of Object.keys(itemPreviewUrls)) {
    delete itemPreviewUrls[key]
  }
  previewLoadingIds.value = new Set()
  previewErrorIds.value = new Set()
  previewImageItem.value = null
}

function copyInstruction() {
  void copyToClipboard(agentInstruction.value, batchImageText('copiedInstruction'))
}

function statusLabel(jobOrStatus: BatchImageStatus | Pick<BatchImageJob, 'status' | 'success_count' | 'fail_count'>) {
  const status = typeof jobOrStatus === 'string' ? jobOrStatus : jobOrStatus.status
  if (typeof jobOrStatus !== 'string' && status === 'completed' && jobOrStatus.fail_count > 0) {
    if (jobOrStatus.success_count > 0) return t('batchImage.status.partialSuccess')
    return t('batchImage.status.allFailed')
  }
  const statusKeys: Record<string, string> = {
    queued: 'queued',
    running: 'running',
    indexing: 'processingResults',
    processing_results: 'processingResults',
    settling: 'settling',
    completed: 'completed',
    failed: 'failed',
    cancelled: 'cancelled',
    output_deleted: 'outputDeleted',
  }
  const key = statusKeys[status]
  return key ? t(`batchImage.status.${key}`) : status
}

function statusTone(jobOrStatus: BatchImageStatus | Pick<BatchImageJob, 'status' | 'success_count' | 'fail_count'>): Tone {
  const status = typeof jobOrStatus === 'string' ? jobOrStatus : jobOrStatus.status
  if (typeof jobOrStatus !== 'string' && status === 'completed' && jobOrStatus.fail_count > 0) {
    if (jobOrStatus.success_count > 0) return 'warning'
    return 'danger'
  }
  if (status === 'completed') return 'success'
  if (status === 'failed' || status === 'cancelled') return 'danger'
  if (status === 'output_deleted') return 'neutral'
  return 'info'
}

function itemStatusLabel(status: string) {
  const statusKeys: Record<string, string> = {
    pending: 'pending',
    succeeded: 'succeeded',
    success: 'succeeded',
    failed: 'failed',
    cancelled: 'cancelled',
  }
  const key = statusKeys[status]
  return key ? t(`batchImage.itemStatus.${key}`) : status
}

function itemDisplayStatusLabel(item: BatchImageDetailItem) {
  if (isRecoveredOriginalFailure(item)) return t('batchImage.itemStatus.recovered')
  return itemStatusLabel(item.status)
}

function itemTone(item: BatchImageDetailItem): Tone {
  if (isRecoveredOriginalFailure(item)) return 'neutral'
  if (item.error || item.status === 'failed' || item.status === 'cancelled') return 'danger'
  return item.status === 'succeeded' || item.status === 'success' ? 'success' : 'info'
}

function itemResultLabel(item: BatchImageDetailItem) {
  if (isRecoveredOriginalFailure(item)) return t('batchImage.itemResult.recoveredByRetry')
  if (item.error) return friendlyItemError(item.error)
  if (item.status === 'succeeded' || item.status === 'success') {
    return itemPreviewUrls[itemPreviewKey(item)] ? t('batchImage.itemResult.readyPreview') : t('batchImage.itemResult.readyDownload')
  }
  if (item.status === 'failed') return t('batchImage.itemResult.noUsableImage')
  if (item.status === 'cancelled') return t('batchImage.itemResult.cancelled')
  return t('batchImage.itemResult.waiting')
}

function friendlyItemError(error: BatchImageItem['error']) {
  if (!error) return '-'
  if (error.code === 'EMPTY_IMAGE_OUTPUT') return t('batchImage.itemResult.emptyImageOutput')
  if (error.code === 'PROVIDER_ITEM_FAILED') return t('batchImage.itemResult.providerItemFailed')
  return error.message || error.code || '-'
}

function formatMoney(value: number | null | undefined) {
  if (value === null || value === undefined || Number.isNaN(Number(value))) return '$0.00'
  return `$${Number(value).toFixed(2)}`
}

function terminalZeroCost(job: Pick<BatchImageJob, 'status' | 'actual_cost'>) {
  return job.actual_cost === null && (job.status === 'failed' || job.status === 'cancelled')
}

function costLabel(job: Pick<BatchImageJob, 'status' | 'hold_amount' | 'actual_cost'>) {
  if (job.actual_cost !== null) return formatMoney(job.actual_cost)
  if (terminalZeroCost(job)) return formatMoney(0)
  return t('batchImage.detail.holdCost', { amount: formatMoney(job.hold_amount) })
}

type BatchImageTextKey =
  | 'loadKeysFailed'
  | 'loadModelsFailed'
  | 'loadJobsFailed'
  | 'selectApiKey'
  | 'noModelsForKey'
  | 'selectModel'
  | 'promptRequired'
  | 'submitted'
  | 'submitFailed'
  | 'refreshFailed'
  | 'cancelConfirm'
  | 'cancelled'
  | 'cancelFailed'
  | 'batchDownloadStarted'
	  | 'downloadFailed'
	  | 'retrySubmitted'
	  | 'retryFailed'
	  | 'retryMissingPrompts'
  | 'deleteConfirm'
  | 'deleteSelectedConfirm'
  | 'deleted'
  | 'deleteFailed'
	  | 'loadItemsFailed'
	  | 'loadPreviewFailed'
  | 'copiedInstruction'
  | 'loadingModels'
  | 'noModels'
  | 'noModelsHint'
  | 'noCompatibleAccount'
  | 'unsupportedProvider'
  | 'providerSubmitFailed'
  | 'vertexGcsBucketMissing'
  | 'queueFailed'
  | 'billingHoldFailed'
  | 'groupDisabled'
  | 'pricingMissing'
  | 'insufficientBalance'
  | 'invalidModel'
  | 'invalidItems'
  | 'duplicateCustomId'
  | 'promptTooLong'
  | 'invalidReferenceImage'
  | 'tooManyReferenceImages'
  | 'referenceImagesTooLarge'
  | 'tooManyOutputImages'
  | 'idempotencyConflict'
  | 'notReady'
  | 'outputDeleted'
  | 'resultMissing'
  | 'itemFailed'
  | 'itemImageIndexOutOfRange'
  | 'downloadLimited'
  | 'downloadTooLarge'
  | 'deleteNotReady'
  | 'disabled'
  | 'authRequired'
  | 'adminReference'
  | 'errorReference'

function isZhLocale() {
  return String(locale.value || '').toLowerCase().startsWith('zh')
}

function batchImageText(key: BatchImageTextKey) {
  return t(`batchImage.messages.${key}`)
}

function batchImageErrorReference(error: any) {
  const parts: string[] = []
  const code = String(error?.code || '').trim()
  const requestId = String(error?.requestId || '').trim()
  const status = String(error?.status || '').trim()
  if (code) parts.push(t('batchImage.messages.errorCodeRef', { code }))
  if (requestId) parts.push(t('batchImage.messages.requestIdRef', { id: requestId }))
  if (!code && status) parts.push(t('batchImage.messages.httpStatusRef', { status }))
  return parts.length ? `（${parts.join(isZhLocale() ? '，' : ', ')}）` : ''
}

function batchImageAdminError(base: string, error: any) {
  const reference = batchImageErrorReference(error)
  return `${base}${reference ? ` ${reference}` : ''} ${batchImageText('adminReference')}`
}

function batchImagePlainError(base: string) {
  return base
}

function batchImageErrorMessage(error: any, fallback: string) {
  const code = String(error?.code || '').trim()
  const message = String(error?.message || '').trim()
  if (code === 'API_KEY_REQUIRED' || code === '401') {
    return batchImagePlainError(batchImageText('authRequired'))
  }
  if (code === 'BATCH_IMAGE_NO_ACCOUNT_AVAILABLE' || /no compatible batch image account/i.test(message)) {
    return batchImageAdminError(batchImageText('noCompatibleAccount'), error)
  }
  if (code === 'BATCH_IMAGE_UNSUPPORTED_PROVIDER' || /unsupported batch image provider/i.test(message)) {
    return batchImageAdminError(batchImageText('unsupportedProvider'), error)
  }
  if (code === 'BATCH_IMAGE_VERTEX_GCS_BUCKET_MISSING' || code === 'VERTEX_MANAGED_GCS_BUCKET_MISSING') {
    return batchImageAdminError(batchImageText('vertexGcsBucketMissing'), error)
  }
  if (
    code === 'BATCH_IMAGE_PROVIDER_SUBMIT_FAILED' ||
    code === 'BATCH_IMAGE_PROVIDER_MISSING_API_KEY' ||
    code === 'BATCH_IMAGE_PROVIDER_MISSING_SERVICE_ACCOUNT' ||
    code === 'BATCH_IMAGE_PROVIDER_UNSUPPORTED_ACCOUNT'
  ) {
    return batchImageAdminError(batchImageText('providerSubmitFailed'), error)
  }
  if (code === 'BATCH_IMAGE_QUEUE_FAILED' || code === 'BATCH_IMAGE_QUEUE_NOT_CONFIGURED') {
    return batchImageAdminError(batchImageText('queueFailed'), error)
  }
  if (code === 'BATCH_IMAGE_BILLING_HOLD_FAILED') {
    return batchImageAdminError(batchImageText('billingHoldFailed'), error)
  }
  if (code === 'BATCH_IMAGE_GROUP_DISABLED') {
    return batchImagePlainError(batchImageText('groupDisabled'))
  }
  if (code === 'BATCH_IMAGE_SETTLEMENT_PRICING_MISSING') {
    return batchImageAdminError(batchImageText('pricingMissing'), error)
  }
  if (code === 'BATCH_IMAGE_INSUFFICIENT_BALANCE') {
    return batchImagePlainError(batchImageText('insufficientBalance'))
  }
  if (code === 'BATCH_IMAGE_INVALID_MODEL') {
    return batchImageText('invalidModel')
  }
  if (code === 'BATCH_IMAGE_INVALID_ITEMS') {
    return batchImageText('invalidItems')
  }
  if (code === 'BATCH_IMAGE_DUPLICATE_CUSTOM_ID') {
    return batchImageText('duplicateCustomId')
  }
  if (code === 'BATCH_IMAGE_PROMPT_TOO_LONG') {
    return batchImageText('promptTooLong')
  }
  if (code === 'BATCH_IMAGE_INVALID_REFERENCE_IMAGE') {
    return batchImageText('invalidReferenceImage')
  }
  if (code === 'BATCH_IMAGE_TOO_MANY_REFERENCE_IMAGES') {
    return batchImageText('tooManyReferenceImages')
  }
  if (code === 'BATCH_IMAGE_REFERENCE_IMAGES_TOO_LARGE') {
    return batchImageText('referenceImagesTooLarge')
  }
  if (code === 'BATCH_IMAGE_TOO_MANY_OUTPUT_IMAGES') {
    return batchImageText('tooManyOutputImages')
  }
  if (code === 'BATCH_IMAGE_IDEMPOTENCY_CONFLICT') {
    return batchImagePlainError(batchImageText('idempotencyConflict'))
  }
  if (code === 'BATCH_IMAGE_NOT_READY') {
    return batchImageText('notReady')
  }
  if (code === 'BATCH_IMAGE_OUTPUT_DELETED') {
    return batchImageText('outputDeleted')
  }
  if (code === 'BATCH_IMAGE_RESULT_MISSING') {
    return batchImageAdminError(batchImageText('resultMissing'), error)
  }
  if (code === 'BATCH_IMAGE_ITEM_FAILED') {
    return batchImagePlainError(batchImageText('itemFailed'))
  }
  if (code === 'BATCH_IMAGE_ITEM_IMAGE_INDEX_OUT_OF_RANGE') {
    return batchImagePlainError(batchImageText('itemImageIndexOutOfRange'))
  }
  if (code === 'BATCH_IMAGE_DOWNLOAD_LIMITED') {
    return batchImageText('downloadLimited')
  }
  if (code === 'BATCH_IMAGE_DOWNLOAD_TOO_LARGE') {
    return batchImageText('downloadTooLarge')
  }
  if (code === 'BATCH_IMAGE_RECORD_DELETE_NOT_READY') {
    return batchImagePlainError(batchImageText('deleteNotReady'))
  }
  if (code === 'BATCH_IMAGE_DISABLED') {
    return batchImageAdminError(batchImageText('disabled'), error)
  }
  if (code === 'INTERNAL_ERROR' || code === '500') {
    return batchImageAdminError(fallback, error)
  }
  if (isZhLocale()) {
    const detail = message ? `${batchImageText('errorReference')}：${message}` : batchImageText('adminReference')
    return `${fallback}。${detail} ${batchImageErrorReference(error)}`
  }
  return message || fallback
}

function formatDate(timestamp: number) {
  if (!timestamp) return ''
  return new Date(timestamp * 1000).toLocaleString()
}

function defaultTaskName(timestamp?: number) {
  const date = timestamp ? new Date(timestamp * 1000) : new Date()
  return date.toLocaleString()
}

onMounted(() => {
  void appStore.fetchPublicSettings()
  void refreshPage()
  void cleanupPreviewCache()
  previewCacheCleanupTimer = setInterval(() => {
    void cleanupPreviewCache()
  }, 60 * 60 * 1000)
  document.addEventListener('click', closeMoreMenu)
  window.addEventListener('resize', closeMoreMenu)
  window.addEventListener('scroll', closeMoreMenu, true)
  window.addEventListener('resize', closePromptPopover)
  window.addEventListener('scroll', closePromptPopover, true)
})

watch(
  () => form.apiKeyId,
  () => {
    void loadAvailableModels()
  },
)

watch(
  () => form.model,
  () => {
    fileRequest++
    readingFiles.value = false
    const limit = selectedModelReferenceLimit.value
    if (limit <= 0) {
      referenceImageDrafts.value = []
      return
    }
    if (referenceImageDrafts.value.length > limit) {
      referenceImageDrafts.value = referenceImageDrafts.value.slice(0, limit)
    }
  },
)

onBeforeUnmount(() => {
  clearTimeout(searchTimer)
  listRequest++
  fileRequest++
  detailRequest++
  stopPolling()
  if (previewCacheCleanupTimer) {
    clearInterval(previewCacheCleanupTimer)
    previewCacheCleanupTimer = null
  }
  clearItemPreviews()
  document.removeEventListener('click', closeMoreMenu)
  window.removeEventListener('resize', closeMoreMenu)
  window.removeEventListener('scroll', closeMoreMenu, true)
  window.removeEventListener('resize', closePromptPopover)
  window.removeEventListener('scroll', closePromptPopover, true)
})
</script>

<style scoped>
.batch-workspace, .batch-form, .batch-detail, .batch-guide, .prompt-editor, .queued-prompts {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-16);
  min-width: 0;
  color: var(--p-color-text);
  font: var(--p-type-body);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.batch-workspace { padding-block-end: var(--p-space-64); }
.batch-workspace :deep(.p-toolbar) { min-width: 0; gap: var(--p-space-12); }
.batch-workspace :deep(.p-controls), .batch-workspace :deep(.p-actions) { flex-wrap: wrap; min-width: 0; }
.batch-workspace :deep(.p-controls) { align-items: center; }
.batch-workspace :deep(.p-filters) { grid-template-columns: repeat(3, minmax(0, 1fr)) auto; }
.batch-workspace :deep(.p-search) { min-width: 180px; max-width: 380px; }
.selection-bar, .job-actions, .job-identity, .page-controls, .item-heading, .references, .references > div, .reference, .queued-prompts > div {
  display: flex;
  align-items: center;
  gap: var(--p-space-8);
  min-width: 0;
}
.selection-bar { flex-wrap: wrap; padding-block: var(--p-space-8); border-block: 1px solid var(--p-color-border-subtle); }
.selection-bar span, .estimated-count { margin-inline-end: auto; font: var(--p-type-label); }
.job-actions { justify-content: end; gap: var(--p-space-2); }
.job-identity { gap: var(--p-space-4); }
.job-title { min-width: 0; min-height: var(--p-size-touch-target); padding-block: var(--p-space-6); color: var(--p-color-text-secondary); font: var(--p-type-caption); text-align: start; }
.job-title strong { display: block; font: var(--p-type-label); color: var(--p-color-text); }
.job-title:hover strong, .prompt-trigger:hover { color: var(--p-color-brand); text-decoration: underline; }
.job-counts { display: flex; flex-wrap: wrap; column-gap: var(--p-space-8); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.job-counts > span { white-space: nowrap; }
.success { color: var(--p-color-success); }
.jobs-table { background: var(--p-color-surface); }
.jobs-table :deep(table) { min-width: 980px; table-layout: fixed; }
.jobs-table :is(td,th) { padding: var(--p-space-8); }
.jobs-table th:first-child { width: 60px; }
.jobs-table th:nth-child(4) { width: 108px; }
.jobs-table th:nth-child(5) { width: 148px; }
.jobs-table th:nth-child(6) { width: 11%; }
.jobs-table th:nth-child(7) { width: 124px; }
.jobs-table th:last-child { width: 154px; }
.jobs-table .job-identity[data-child] { padding-inline-start: 20px; border-inline-start: 1px solid var(--p-color-border-subtle); }
.model-key, .item-copy { display: grid; gap: 2px; min-width: 0; font: var(--p-type-label); }
.model-key > *, .jobs-table .job-title strong, .reference span, .prompt-trigger, .queued-prompts p { white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
small, dt, .item-result { display: block; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.job-records { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
.job-records > :deep(.p-check) { justify-self: start; }
.job-records article { min-width: 0; background: var(--p-color-surface); }
.job-records .job-title strong { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.job-records [data-selected=true] { border-color: var(--p-color-border-control); background: var(--p-color-active); }
.job-records article[data-child=true] { margin-inline-start: var(--p-space-12); }
.job-records :deep(.p-record-summary) { font: var(--p-type-label); align-items: center; }
.job-records :deep(.p-record-footer) { padding-top: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); }
.page-controls { flex-wrap: wrap; justify-content: end; padding-block-start: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.page-controls > span { margin-inline-end: auto; }
.page-controls :deep(.p-select) { width: 88px; }
.batch-popup { position: fixed; z-index: 80; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface-raised); border-radius: var(--p-radius-surface); box-shadow: var(--p-color-shadow-popover); }
.more-actions { width: 188px; display: grid; padding: var(--p-space-4); }
.more-actions .p-button { justify-content: start; min-height: 44px; }
.prompt-popup { display: grid; grid-template-rows: auto minmax(0, 1fr); max-height: min(232px, calc(100dvh - var(--p-space-32))); }
.prompt-popup p { overflow: auto; overscroll-behavior: contain; white-space: pre-wrap; }
.batch-detail, .batch-guide, .prompt-editor { gap: var(--p-space-12); }
h3 { font: var(--p-type-section); }
.item-heading { justify-content: space-between; }
.job-details dl { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 150px), 1fr)); gap: var(--p-space-12); padding-block: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.job-details dd { margin-top: var(--p-space-4); font: var(--p-type-label); }
.item-list { margin: 0; padding: 0; list-style: none; }
.item-list li { display: grid; grid-template-columns: 52px minmax(0, 1fr) auto minmax(110px, 24%); align-items: center; gap: var(--p-space-12); padding-block: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); }
.item-list [data-recovered=true] { color: var(--p-color-text-secondary); }
.item-result.p-danger { color: var(--p-color-danger); }
.item-copy code, .queued-prompts code, .batch-guide textarea { font: var(--p-type-code); }
.thumbnail, .thumbnail button { display: grid; width: 52px; height: 52px; place-items: center; border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); }
.thumbnail img, .reference img { width: 44px; height: 44px; object-fit: contain; }
.prompt-trigger { min-width: 0; text-align: start; color: var(--p-color-text-secondary); }
.preview-image { display: block; max-width: 100%; max-height: 68dvh; margin: var(--p-space-12) auto 0; object-fit: contain; }
.job-fields, .draft-tools { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: var(--p-space-16); }
.draft-tools { grid-template-columns: minmax(0, 1fr) 116px auto auto; gap: var(--p-space-8); }
.references { flex-wrap: wrap; }
.references > div { max-width: 100%; background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); }
.reference span { max-width: 150px; }
.queued-prompts { gap: 4px; }
.queued-prompts > div { border-top: 1px solid var(--p-color-border-subtle); padding-block: 8px; }
.queued-prompts > div > div { flex: 1; min-width: 0; }
.queued-prompts > div > span { max-width: 30%; font: var(--p-type-caption); }
@media (min-width: 740px) {
  .job-records :deep(.p-record-summary) { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
@media (max-width: 820px) {
  .batch-workspace :deep(.p-filters), .draft-tools { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .batch-workspace :deep(.p-search) { flex-basis: 100%; max-width: none; }
  .prompt-trigger { min-height: 44px; }
}
@media (max-width: 640px) {
  .batch-workspace :deep(.p-filters), .job-fields { grid-template-columns: minmax(0, 1fr); }
  .batch-workspace :deep(.p-controls) { align-items: stretch; }
  .batch-workspace :deep(.p-search) { flex-basis: 100%; }
  .batch-workspace :deep(.p-actions) { display: flex; justify-content: flex-end; width: 100%; gap: var(--p-space-8); }
  .batch-workspace :deep(.p-actions) > * { min-width: 0; }
  .selection-bar { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: stretch; gap: var(--p-space-8); }
  .selection-bar > span[role="status"] { grid-column: 1 / -1; width: auto; margin-inline-end: 0; }
  .selection-bar > .p-button { width: 100%; }
  .job-records article { gap: var(--p-space-8); padding: var(--p-space-12); }
  .job-records :deep(header) { align-items: start; gap: 4px; }
  .job-records :deep(header > .p-check) { margin-inline-start: -8px; }
  .job-records :deep(header > .p-badge) { margin-top: 8px; }
  .page-controls { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; }
  .page-controls > span { grid-column: 1 / -1; width: auto; margin-inline-end: 0; }
  .page-controls > .job-actions { justify-self: end; }
  .estimated-count { width: 100%; }
  .item-list li { grid-template-columns: 52px minmax(0, 1fr) auto; gap: var(--p-space-6) var(--p-space-12); }
  .item-result { grid-column: 2 / -1; }
  .job-details dl { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-8); }
  .job-details dl > div:first-child { grid-column: 1 / -1; }
}
@media (max-width: 350px) {
  .batch-workspace :deep(.p-actions .p-button[data-variant=primary]) { padding-inline: 8px; }
  .batch-workspace :deep(.p-actions .p-button[data-variant=primary] .p-icon) { display: none; }
  .batch-workspace :deep(.p-controls) { gap: 4px; }
  .job-records :deep(header) { display: grid; grid-template-columns: auto minmax(0, 1fr); }
  .job-records :deep(header > :last-child) { grid-column: 2; justify-self: start; margin-top: 0; }
  .batch-workspace :deep(.p-actions) { margin-inline-start: 0; flex: 1; justify-content: end; }
  .item-list li { grid-template-columns: 52px minmax(0, 1fr); }
  .item-list li > :nth-child(3) { grid-column: 2; justify-self: start; }
}
</style>
