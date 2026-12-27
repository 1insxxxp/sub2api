<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace image-studio-shell">
      <PPageHeader :title="t('nav.imageStudio')">
        <template #actions><PIconButton icon="refresh" :label="t('common.refresh')" :loading="loadingHistory" @click="loadHistory" /></template>
      </PPageHeader>
      <PInlineAlert v-if="loadError" tone="danger" urgent>
        {{ loadError }} <PButton size="compact" @click="loadInitialData">{{ t('imageStudio.retry') }}</PButton>
      </PInlineAlert>
      <div class="image-studio-grid image-studio-workbench" data-testid="image-studio-workbench">
        <section class="image-studio-control-console" data-testid="image-studio-control-console">
          <form class="image-studio-workspace" data-testid="image-studio-submit" @submit.prevent="handleSubmit">
            <div class="image-studio-command-surface">
              <PSegmentedControl v-model="mode" class="image-studio-mode-switch" :label="t('imageStudio.mode')" :options="modeChoices" :disabled="submitting" />
              <PInlineAlert v-if="config && !config.enabled" tone="warning" class="image-studio-disabled">
                <strong>{{ t('imageStudio.disabledTitle') }}</strong><span>{{ t('imageStudio.disabledDescription') }}</span>
              </PInlineAlert>
              <PInlineAlert v-else-if="options && !groupOptions.length" tone="warning" class="image-studio-disabled">
                <strong>{{ t('imageStudio.noGroupsTitle') }}</strong><span>{{ t('imageStudio.noGroupsDescription') }}</span>
              </PInlineAlert>
              <PInlineAlert v-else-if="options && !availableAPIKeys.length" tone="warning" class="image-studio-disabled">
                <strong>{{ t('imageStudio.noApiKeysTitle') }}</strong><span>{{ t('imageStudio.noApiKeysDescription') }}</span>
              </PInlineAlert>
              <div class="image-studio-foundation-row">
                <PFormField v-slot="{ controlId, describedBy }" :label="t('imageStudio.apiKey')" :help="selectedAPIKeyMeta">
                  <PCombobox :id="controlId" v-model="selectedAPIKeyID" v-model:query="keyQuery" :options="keyChoices" :aria-describedby="describedBy"
                    data-testid="image-studio-api-key-select" :label="t('imageStudio.apiKey')" :disabled="submitting || !canUse" :loading="loadingConfig"
                    :loading-label="t('common.loading')" :empty-label="t('common.noData')" />
                </PFormField>
                <PFormField v-slot="{ controlId }" :label="t('imageStudio.model')">
                  <PCombobox :key="mode + selectedAPIKeyID" :id="controlId" :model-value="model" v-model:query="modelQuery" :options="modelChoices"
                    data-testid="image-studio-model-select" :label="t('imageStudio.model')" :disabled="submitting || !canUse" :loading-label="t('common.loading')"
                    :empty-label="t('common.noData')" @update:model-value="model = String($event || '')" />
                </PFormField>
              </div>
              <PFormField v-slot="{ controlId }" :label="t('imageStudio.promptLabel')" class="image-studio-prompt-section">
                <PTextarea :id="controlId" ref="promptTextarea" v-model="prompt" data-testid="image-studio-prompt" :rows="5"
                  :placeholder="t('imageStudio.promptPlaceholder')" :disabled="submitting || !canUse" @input="resizePromptTextarea" />
              </PFormField>
              <div v-if="mode === 'edit'" class="image-studio-upload-panel">
                <input ref="fileInput" class="sr-only" type="file" accept="image/*" multiple :disabled="submitting || !canUse" @change="handleFileInput" />
                <button type="button" class="image-studio-dropzone" :class="{ 'is-dragging': dragging }" :disabled="submitting || !canUse"
                  @click="fileInput?.click()" @dragenter.prevent="dragging = true" @dragover.prevent="dragging = true" @dragleave.prevent="dragging = false"
                  @drop.prevent="handleDrop" @paste="handlePaste">
                  <Icon name="upload" size="md" /><strong>{{ t('imageStudio.uploadTitle') }}</strong><small>{{ t('imageStudio.uploadHint', { mb: maxReferenceImageMB }) }}</small>
                </button>
                <div v-if="referenceFiles.length || referenceLoadingImage" class="image-studio-reference-list">
                  <div v-if="referenceLoadingImage" class="image-studio-reference-item is-pending" data-testid="image-studio-reference-pending">
                    <PSpinner :label="t('common.loading')" /><span>{{ t('common.loading') }}</span>
                  </div>
                  <div v-for="file in referenceFiles" :key="file.name + file.lastModified" class="image-studio-reference-item">
                    <img class="image-studio-reference-thumb" data-testid="image-studio-reference-preview" :src="referencePreviewURL(file)" :alt="file.name" />
                    <span :title="file.name">{{ file.name }}<small>{{ formatBytes(file.size) }}</small></span>
                    <PIconButton icon="x" :label="t('common.remove')" :disabled="submitting" @click="removeReference(file)" />
                  </div>
                </div>
              </div>
              <div class="image-studio-output-row">
                <PFormField :label="t('imageStudio.outputCount')">
                  <PSegmentedControl v-model="outputCount" class="image-studio-choice-picker image-studio-count-picker" :label="t('imageStudio.outputCount')" :options="countChoices" :disabled="submitting || !canUse" />
                </PFormField>
                <PFormField :label="t('imageStudio.outputFormat')">
                  <PSegmentedControl v-model="outputFormat" class="image-studio-choice-picker image-studio-format-picker" :label="t('imageStudio.outputFormat')" :options="formatChoices" :disabled="submitting || !canUse" />
                </PFormField>
                <PFormField v-if="showOutputBackgroundControls" :label="t('imageStudio.outputBackground')">
                  <PSegmentedControl :model-value="outputBackground" @update:model-value="chooseOutputBackground" class="image-studio-background-picker" :label="t('imageStudio.outputBackground')" :options="backgroundChoices" :disabled="submitting || !canUse" />
                </PFormField>
                <PFormField v-if="!isGIF" :label="t('imageStudio.quality')">
                  <PSegmentedControl v-model="quality" class="image-studio-choice-picker image-studio-quality-picker" :label="t('imageStudio.quality')" :options="qualityChoices" :disabled="submitting || !canUse" />
                </PFormField>
                <PFormField v-if="!isGIF" v-slot="{ controlId }" :label="t('imageStudio.aspectRatio')">
                  <PSelect :id="controlId" :model-value="aspectRatio" class="image-studio-choice-picker image-studio-ratio-picker" :label="t('imageStudio.aspectRatio')"
                    :options="ratioChoices" :disabled="submitting || !canUse" @update:model-value="aspectRatio = String($event || '1:1')" />
                </PFormField>
              </div>
            </div>
            <section class="image-studio-action-bar">
              <div class="image-studio-cost-preview"><span>{{ t('imageStudio.estimatedCost') }}</span><strong>{{ estimatedCostLabel }}</strong><small>{{ selectedPreviewMeta }}</small></div>
              <PButton data-testid="image-studio-generate-button" type="submit" variant="primary" :disabled="!canSubmit" :loading="submitting">
                <template #leading><Icon name="sparkles" size="sm" /></template>{{ submitting ? t('imageStudio.generating') : submitLabel }}
              </PButton>
            </section>
          </form>
        </section>
        <section class="image-studio-canvas-stage" data-testid="image-studio-canvas-stage">
          <header class="image-studio-panel-header"><h2>{{ t('imageStudio.latestResult') }}</h2><span class="image-studio-stage-meta">{{ currentImage?.model || model || '-' }}</span></header>
          <div class="image-studio-preview-frame" :class="{ 'is-generating': submitting, 'is-failure': !!generationFailure }" :aria-busy="submitting">
            <div v-if="submitting" class="image-studio-generating-overlay" data-testid="image-studio-generating-overlay" role="status">
              <PSpinner :size="24" :label="t('imageStudio.generating')" /><strong>{{ t('imageStudio.generatingTitle') }}</strong><span>{{ activeTaskHint }}</span>
            </div>
            <div v-if="generationFailure" class="image-studio-failure-state" data-testid="image-studio-failure-panel" role="alert">
              <Icon name="exclamationCircle" size="xl" /><strong>{{ t('imageStudio.failureTitle') }}</strong><span>{{ failureDescription }}</span>
              <small>{{ t('imageStudio.failureNotCharged') }}</small>
              <div class="image-studio-failure-actions">
                <PButton data-testid="image-studio-retry-button" :disabled="submitting || !canSubmit" @click="retryGeneration">{{ t('imageStudio.retry') }}</PButton>
                <PButton data-testid="image-studio-retry-1k-button" :disabled="submitting || !canUse || isGIF || !qualityOptions.some(item => item.quality === '1K')" @click="retryAtLowQuality">{{ t('imageStudio.retryAt1K') }}</PButton>
              </div>
            </div>
            <div v-else-if="currentResultImages.length > 1" class="image-studio-result-batch" data-testid="image-studio-current-result-grid">
              <div class="image-studio-result-batch-header"><span>{{ currentResultSummary }}</span><div>
                <PIconButton icon="copy" :label="t('imageStudio.copyAllLinks')" @click="copyCurrentBatchLinks" />
                <PIconButton icon="download" :label="t('imageStudio.downloadAll')" @click="downloadCurrentBatchImages" />
              </div></div>
              <div class="image-studio-result-grid" :class="'is-count-' + currentResultImages.length">
                <article v-for="(item, index) in currentResultImages" :key="item.id" class="image-studio-result-tile">
                  <button type="button" class="image-studio-result-tile-preview" :style="{ aspectRatio: cssAspectRatio(item.aspect_ratio) }" :aria-label="t('imageStudio.openPreview')" @click="openImagePreview(item, 'current')">
                    <img :src="item.image_url" :alt="item.prompt" loading="lazy" /><span class="image-studio-result-index">{{ index + 1 }}</span>
                  </button>
                  <div class="image-studio-result-tile-actions">
                    <PIconButton icon="copy" :label="t('imageStudio.copyLink')" @click="copyImageURL(item)" />
                    <PIconButton icon="download" :label="t('imageStudio.download')" @click="downloadImage(item)" />
                    <PIconButton icon="edit" :label="t('imageStudio.useAsReference')" :disabled="submitting || !canUse || referenceLoadingImage !== null" @click="useAsReference(item)" />
                    <PIconButton icon="trash" :label="t('imageStudio.deleteAction')" @click="requestDeleteImage(item)" />
                  </div>
                </article>
              </div>
            </div>
            <button v-else-if="currentImage" type="button" class="image-studio-preview-open" data-testid="image-studio-current-preview" :aria-label="t('imageStudio.openPreview')" @click="openImagePreview(currentImage, 'current')">
              <img :src="currentImage.image_url" :alt="currentImage.prompt" />
            </button>
            <div v-else class="image-studio-empty-preview"><PIllustration scene="empty" :label="t('imageStudio.emptyPreviewTitle')" /><strong>{{ t('imageStudio.emptyPreviewTitle') }}</strong><span>{{ t('imageStudio.emptyPreviewHint') }}</span></div>
          </div>
          <div v-if="currentImage && currentResultImages.length <= 1" class="image-studio-current-actions">
            <PButton @click="copyImageURL(currentImage)"><template #leading><Icon name="copy" size="sm" /></template>{{ t('imageStudio.copyLink') }}</PButton>
            <PButton @click="downloadImage(currentImage)"><template #leading><Icon name="download" size="sm" /></template>{{ t('imageStudio.download') }}</PButton>
            <PButton :disabled="submitting || !canUse || referenceLoadingImage !== null" @click="useAsReference(currentImage)"><template #leading><Icon name="edit" size="sm" /></template>{{ t('imageStudio.useAsReference') }}</PButton>
          </div>
        </section>
        <section class="image-studio-gallery image-studio-gallery-rail">
          <header class="image-studio-panel-header"><h2>{{ t('imageStudio.recentImages') }}</h2><PBadge>{{ images.length }}</PBadge></header>
          <p v-if="config" class="image-studio-gallery-retention" data-testid="image-studio-gallery-retention" :title="t('imageStudio.galleryRetentionPolicy', { count: config.max_images_per_user, days: config.retention_days })">
            <span class="image-studio-gallery-retention-token">{{ t('imageStudio.galleryRetentionMax', { count: config.max_images_per_user }) }}</span>
            <span class="image-studio-gallery-retention-token">{{ t('imageStudio.galleryRetentionDays', { days: config.retention_days }) }}</span>
          </p>
          <PInlineAlert v-if="historyError" tone="danger" urgent>{{ historyError }}<PButton size="compact" @click="loadHistory">{{ t('imageStudio.retry') }}</PButton></PInlineAlert>
          <div v-if="loadingHistory && !images.length" class="image-studio-gallery-grid"><PSkeleton v-for="n in 4" :key="n" height="140px" /></div>
          <div v-else-if="images.length" class="image-studio-gallery-grid">
            <article v-for="item in images" :key="item.id" class="image-studio-image-card">
              <button type="button" class="image-studio-image-thumb" :aria-label="t('imageStudio.openPreview')" @click="openImagePreview(item, 'history')"><img :src="item.image_url" :alt="item.prompt" loading="lazy" /></button>
              <div class="image-studio-image-card-body"><span>{{ item.aspect_ratio || item.size || item.model }}</span><small>{{ formatDateTime(item.created_at) || item.model }}</small>
                <div class="image-studio-image-card-actions">
                  <PIconButton icon="copy" :label="t('imageStudio.copyLink')" @click="copyImageURL(item)" />
                  <PIconButton icon="download" :label="t('imageStudio.download')" @click="downloadImage(item)" />
                  <PIconButton icon="edit" :label="t('imageStudio.useAsReference')" :disabled="submitting || !canUse || referenceLoadingImage !== null" @click="useAsReference(item)" />
                </div>
              </div>
            </article>
          </div>
          <PEmptyState v-else :title="t('imageStudio.emptyGalleryTitle')" :description="t('imageStudio.emptyGalleryHint')" />
        </section>
      </div>
      <PDialog v-if="previewImage" :open="true" :title="t('imageStudio.previewDialogTitle')" width="extra-wide" :close-label="t('common.close')" data-testid="image-studio-image-preview-dialog" class="image-studio-preview-dialog" @close="closeImagePreview">
        <div class="image-studio-preview-canvas" @touchstart.passive="handlePreviewTouchStart" @touchend.passive="handlePreviewTouchEnd">
          <img :src="previewImage.image_url" :alt="previewImage.prompt" />
          <div v-if="previewImages.length" class="image-studio-preview-navigation">
            <PIconButton icon="chevronLeft" data-testid="image-studio-preview-previous" :label="t('pagination.previous')" :disabled="!canPreviewPrevious" @click="showPreviousPreviewImage" />
            <span data-testid="image-studio-preview-position">{{ previewImageIndex + 1 }} / {{ previewImages.length }}</span>
            <PIconButton icon="chevronRight" data-testid="image-studio-preview-next" :label="t('pagination.next')" :disabled="!canPreviewNext" @click="showNextPreviewImage" />
          </div>
        </div>
        <details class="image-studio-preview-details"><summary>{{ t('imageStudio.promptLabel') }}</summary><p>{{ previewImage.prompt }}</p></details>
        <div class="image-studio-preview-meta-grid"><span>{{ previewImage.model }}</span><span>{{ previewImage.aspect_ratio }} / {{ previewImage.size }}</span><span>{{ formatCurrency(previewImage.cost || 0) }}</span><span>{{ formatDateTime(previewImage.created_at) || '-' }}</span></div>
        <template #footer>
          <div class="image-studio-preview-actions">
            <PIconButton icon="copy" data-testid="image-studio-preview-copy" :label="t('imageStudio.copyLink')" @click="copyImageURL(previewImage)" />
            <PIconButton icon="download" data-testid="image-studio-preview-download" :label="t('imageStudio.download')" @click="downloadImage(previewImage)" />
            <PButton data-testid="image-studio-preview-reference" :disabled="submitting || !canUse || referenceLoadingImage !== null" @click="usePreviewAsReference"><template #leading><Icon name="edit" size="sm" /></template>{{ t('imageStudio.useAsReference') }}</PButton>
            <PIconButton icon="trash" data-testid="image-studio-preview-delete" :label="t('imageStudio.deleteAction')" @click="requestDeletePreviewImage" />
          </div>
        </template>
      </PDialog>
      <PDialog v-if="pendingDeleteImage" :open="true" :title="t('imageStudio.deleteTitle')" :dismissible="!deletingImage" :close-label="t('common.close')" data-testid="image-studio-delete-dialog" @close="closeDeleteDialog">
        <p>{{ t('imageStudio.deleteDescription') }}</p>
        <div class="image-studio-delete-summary"><img :src="pendingDeleteImage.image_url" :alt="pendingDeleteImage.prompt" /><div><strong>{{ pendingDeleteImage.prompt }}</strong><small>{{ pendingDeleteImage.model }} / {{ pendingDeleteImage.aspect_ratio }} / {{ pendingDeleteImage.size }}</small></div></div>
        <template #footer><PButton :disabled="deletingImage" @click="closeDeleteDialog">{{ t('common.cancel') }}</PButton><PButton variant="danger" data-testid="image-studio-delete-confirm" :loading="deletingImage" @click="confirmDeleteImage">{{ t('imageStudio.deleteAction') }}</PButton></template>
      </PDialog>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { PBadge, PButton, PCombobox, PDialog, PEmptyState, PFormField, PIconButton, PIllustration, PInlineAlert, PPageHeader, PSegmentedControl, PSelect, PSkeleton, PSpinner, PTextarea } from '@/components/passion'
import {
  imageStudioAPI,
  type ImageStudioAspectRatio,
  type ImageStudioConfig,
  type ImageStudioGroupOption,
  type ImageStudioGeneratePayload,
  type ImageStudioImage,
  type ImageStudioMode,
  type ImageStudioModelOption,
  type ImageStudioOptions,
  type ImageStudioOutputFormat,
  type ImageStudioQualityOption,
  type ImageStudioTask,
} from '@/api/images'
import { keysAPI } from '@/api/keys'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import type { ApiKey } from '@/types'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import { formatBytes, formatCurrency, formatDateTime } from '@/utils/format'

const { t } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()

const config = ref<ImageStudioConfig | null>(null)
const options = ref<ImageStudioOptions | null>(null)
const apiKeys = ref<ApiKey[]>([])
const images = ref<ImageStudioImage[]>([])
const currentImage = ref<ImageStudioImage | null>(null)
const currentResultImages = ref<ImageStudioImage[]>([])
const currentResultRequestedCount = ref(0)
const currentResultErrorCount = ref(0)
const mode = ref<ImageStudioMode>('generation')
const prompt = ref('')
const selectedAPIKeyID = ref<number | null>(null)
const model = ref('')
const aspectRatio = ref('1:1')
const quality = ref('1K')
type ImageStudioOutputCount = 1 | 2 | 3 | 4
type ImageStudioBackground = 'auto' | 'opaque' | 'transparent'
const outputCount = ref<ImageStudioOutputCount>(1)
const outputFormat = ref<ImageStudioOutputFormat>('png')
const outputBackground = ref<ImageStudioBackground>('auto')
const showOutputBackgroundControls = false
const referenceFiles = ref<File[]>([])
const referencePreviewUrls = new Map<File, string>()
const referenceLoadingImage = ref<ImageStudioImage | null>(null)
const loadingConfig = ref(false)
const loadingHistory = ref(false)
const submitting = ref(false)
const dragging = ref(false)
const loadError = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
const promptTextarea = ref<InstanceType<typeof PTextarea> | null>(null)
const totalImages = ref(0)
const keyQuery = ref('')
const modelQuery = ref('')
const historyError = ref('')
let historySequence = 0
const activeTask = ref<ImageStudioTask | null>(null)
const activeTasks = ref<ImageStudioTask[]>([])
const taskPollTimers = new Set<number>()
const activeGenerationTaskStorageKey = 'image-studio-active-generation-task-id'
const previewImage = ref<ImageStudioImage | null>(null)
const previewCollection = ref<'current' | 'history' | null>(null)
const previewTouchStartX = ref<number | null>(null)
const pendingDeleteImage = ref<ImageStudioImage | null>(null)
const deletingImage = ref(false)
const generationFailure = ref<{
  message: string
  reason?: string
} | null>(null)
const modeChoices = computed(() => [{ value: 'generation' as const, label: t('imageStudio.textToImage') }, { value: 'edit' as const, label: t('imageStudio.imageEdit') }])
const countChoices = [1, 2, 3, 4].map(value => ({ value: value as ImageStudioOutputCount, label: String(value) }))
const staticOutputFormatOptions: Array<{ value: ImageStudioOutputFormat; label: string }> = [
  { value: 'png', label: 'PNG' },
  { value: 'jpeg', label: 'JPEG' },
  { value: 'webp', label: 'WebP' },
]
const outputBackgroundOptions: Array<{ value: ImageStudioBackground; labelKey: string }> = [
  { value: 'auto', labelKey: 'imageStudio.backgroundAuto' },
  { value: 'opaque', labelKey: 'imageStudio.backgroundOpaque' },
  { value: 'transparent', labelKey: 'imageStudio.backgroundTransparent' },
]

const groupOptions = computed<ImageStudioGroupOption[]>(() => options.value?.groups ?? [])
const imageGroupIDs = computed(() => new Set(groupOptions.value.map((item) => item.id)))
const availableAPIKeys = computed<ApiKey[]>(() =>
  apiKeys.value.filter((item) => {
    if (item.status !== 'active' || item.group_id == null || !imageGroupIDs.value.has(item.group_id)) {
      return false
    }
    if (item.expires_at && new Date(item.expires_at).getTime() <= Date.now()) {
      return false
    }
    return true
  }),
)
const selectedAPIKey = computed(() =>
  availableAPIKeys.value.find((item) => item.id === selectedAPIKeyID.value) ?? availableAPIKeys.value[0] ?? null,
)
const selectedGroup = computed(() =>
  groupOptions.value.find((item) => item.id === selectedAPIKey.value?.group_id) ?? null,
)
const modelOptions = computed<ImageStudioModelOption[]>(() =>
  (selectedGroup.value?.models ?? []).filter((item) => item.capabilities.includes(mode.value)),
)
const keyChoices = computed(() => availableAPIKeys.value.map(item => ({ value: item.id, label: apiKeyOptionLabel(item) })))
const modelChoices = computed(() => modelOptions.value.map(item => ({ value: item.model, label: item.label || item.model })))
const formatChoices = computed(() => outputFormatOptions.value.map(item => ({ ...item, disabled: item.value === 'gif' && !gifAvailable.value })))
const backgroundChoices = computed(() => outputBackgroundOptions.map(item => ({ value: item.value, label: t(item.labelKey), disabled: isOutputBackgroundDisabled(item.value) })))
const qualityChoices = computed(() => qualityOptions.value.map(item => ({ value: item.quality, label: (item.label || item.quality) + ' · ' + qualityCostLabel(item.quality) + (item.quality === '4K' ? ' · ' + t('imageStudio.quality4KRisk') : '') })))
const ratioChoices = computed(() => aspectRatioOptions.value.map(item => ({ value: item.ratio, label: item.ratio + ' · ' + ratioPreviewLabel(item) })))
const selectedModelOption = computed(() => modelOptions.value.find((item) => item.model === model.value))
const gifGenerationSupported = computed(() => selectedModelOption.value?.output_formats?.includes('gif') === true)
const gifEditSupported = computed(() => selectedModelOption.value?.edit_output_formats?.includes('gif') === true)
const gifSupported = computed(() => gifGenerationSupported.value || gifEditSupported.value)
const gifAvailable = computed(() => mode.value === 'edit'
  ? gifEditSupported.value
  : gifGenerationSupported.value && referenceFiles.value.length === 0 && !referenceLoadingImage.value)
const isGIF = computed(() => outputFormat.value === 'gif')
const outputFormatOptions = computed(() => gifSupported.value
  ? [...staticOutputFormatOptions, { value: 'gif' as const, label: 'GIF' }]
  : staticOutputFormatOptions)
const hasModelPricing = computed(() =>
  selectedModelOption.value?.qualities !== undefined || selectedModelOption.value?.prices !== undefined,
)
// A partial or empty model quote must never borrow another model's group estimate.
const quotedQualities = computed(() => hasModelPricing.value
  ? selectedModelOption.value?.qualities ?? []
  : selectedGroup.value?.qualities ?? [],
)
const pricePreviews = computed(() => hasModelPricing.value
  ? selectedModelOption.value?.prices ?? []
  : selectedGroup.value?.prices ?? [],
)
const qualityOptions = computed<ImageStudioQualityOption[]>(() => {
  if (quotedQualities.value.length) {
    return quotedQualities.value
  }
  if (selectedGroup.value?.qualities?.length) {
    return selectedGroup.value.qualities
  }
  return ['1K', '2K', '4K'].map((item) => ({
    quality: item,
    label: item,
    billing_tier: item,
    estimated_cost: 0,
  }))
})
const aspectRatioOptions = computed<ImageStudioAspectRatio[]>(() => config.value?.aspect_ratios ?? [])
const selectedRatio = computed(() => aspectRatioOptions.value.find((item) => item.ratio === aspectRatio.value))
const selectedQuality = computed(() => qualityOptions.value.find((item) => item.quality === quality.value))
const selectedAPIKeyMeta = computed(() =>
  selectedAPIKey.value ? apiKeyOptionMeta(selectedAPIKey.value) : t('imageStudio.noApiKeysDescription'),
)
const selectedPricePreview = computed(() =>
  pricePreviews.value.find((item) => item.ratio === aspectRatio.value && item.quality === quality.value),
)
const maxReferenceImageMB = computed(() => config.value?.max_reference_image_mb ?? 20)
const canUse = computed(() =>
  Boolean(
    config.value?.enabled &&
      options.value?.enabled &&
      groupOptions.value.length > 0 &&
      availableAPIKeys.value.length > 0 &&
      selectedAPIKey.value &&
      selectedGroup.value &&
      modelOptions.value.length > 0,
  ),
)
const canSubmit = computed(() => {
  if (submitting.value || loadingConfig.value || !canUse.value) return false
  if (!selectedAPIKeyID.value || !selectedGroup.value?.id || !prompt.value.trim() || !model.value || !aspectRatio.value || !quality.value) return false
  if (isGIF.value && !gifAvailable.value) return false
  if (mode.value === 'edit' && referenceFiles.value.length === 0) return false
  return true
})
const submitLabel = computed(() =>
  mode.value === 'edit' ? t('imageStudio.editButton') : t('imageStudio.generateButton'),
)
const selectedUnitCost = computed(() => isGIF.value ? undefined : unitCostForQuality(quality.value))
const estimatedCostLabel = computed(() => {
  const cost = selectedUnitCost.value
  return typeof cost === 'number' && Number.isFinite(cost) ? formatCurrency(cost * outputCount.value) : '-'
})
const selectedPreviewMeta = computed(() => {
  if (isGIF.value) return t('imageStudio.gifHint')
  const size = selectedPricePreview.value?.size ?? selectedRatio.value?.size ?? '-'
  const tier =
    selectedPricePreview.value?.billing_tier ??
    selectedQuality.value?.billing_tier ??
    selectedRatio.value?.billing_tier ??
    '-'
  if (tier === '4K') {
    return `${size} / ${tier} ×${outputCount.value} · ${t('imageStudio.quality4KInlineHint')}`
  }
  return `${size} / ${tier} ×${outputCount.value}`
})
const previewImages = computed(() => {
  if (!previewImage.value) return []
  if (previewCollection.value === 'current' && currentResultImages.value.length) {
    return currentResultImages.value
  }
  if (previewCollection.value === 'history' && images.value.length) return images.value
  return [previewImage.value]
})
const previewImageIndex = computed(() => {
  if (!previewImage.value) return 0
  return Math.max(
    0,
    previewImages.value.findIndex((item) => item.id === previewImage.value?.id),
  )
})
const canPreviewPrevious = computed(() => previewImageIndex.value > 0)
const canPreviewNext = computed(() => previewImageIndex.value < previewImages.value.length - 1)
const failureDescription = computed(() => {
  if (!generationFailure.value) return ''
  return imageFailureMessage(generationFailure.value.reason, generationFailure.value.message)
})

function imageFailureMessage(reason?: string, message?: string): string {
  switch (reason) {
    case 'IMAGE_PROVIDER_TIMEOUT_OR_DISCONNECT':
      return t('imageStudio.failureTimeoutDescription')
    case 'IMAGE_PROVIDER_UNAVAILABLE':
      return t('imageStudio.failureProviderUnavailable')
    case 'IMAGE_PROVIDER_RATE_LIMITED':
      return t('imageStudio.failureProviderRateLimited')
    case 'IMAGE_STUDIO_NO_AVAILABLE_ACCOUNTS':
      return t('imageStudio.failureNoAvailableAccounts')
    case 'IMAGE_PROVIDER_REJECTED':
      return t('imageStudio.failureProviderRejected')
    case 'IMAGE_PROVIDER_REQUEST_TOO_LARGE':
      return t('imageStudio.failureRequestTooLarge')
    default:
      return message || t('imageStudio.failureGenericDescription')
  }
}
const activeTaskHint = computed(() => {
  const unfinishedTasks = activeTasks.value.filter(isUnfinishedGenerationTask)
  if (unfinishedTasks.length > 1) {
    return t('imageStudio.taskBatchRunningHint', { count: unfinishedTasks.length })
  }
  const task = unfinishedTasks[0] ?? activeTask.value
  if (!task) return t('imageStudio.generatingHint')
  if (task.status === 'queued') return t('imageStudio.taskQueuedHint')
  if (task.status === 'running') {
    if (task.quality === '4K') {
      return t('imageStudio.taskRunningHighQualityHint')
    }
    return t('imageStudio.taskRunningHint')
  }
  return t('imageStudio.generatingHint')
})
const currentResultSummary = computed(() =>
  currentResultErrorCount.value > 0
    ? t('imageStudio.batchSummary', {
        count: currentResultImages.value.length,
        total: currentResultRequestedCount.value || currentResultImages.value.length,
        failed: currentResultErrorCount.value,
      })
    : t('imageStudio.batchSummaryComplete', {
        count: currentResultImages.value.length,
        total: currentResultRequestedCount.value || currentResultImages.value.length,
      }),
)

watch(modelOptions, (items) => {
  if (!items.some((item) => item.model === model.value)) {
    model.value = chooseModel(items)
  }
})

watch(qualityOptions, (items) => {
  if (!items.some((item) => item.quality === quality.value)) {
    quality.value = items[0]?.quality ?? '1K'
  }
})

watch(aspectRatioOptions, (items) => {
  if (!items.some((item) => item.ratio === aspectRatio.value)) {
    aspectRatio.value = items[0]?.ratio ?? '1:1'
  }
})

watch(availableAPIKeys, (items) => {
  if (!items.some((item) => item.id === selectedAPIKeyID.value)) {
    selectedAPIKeyID.value = items[0]?.id ?? null
  }
})

watch(selectedAPIKeyID, () => {
  if (!modelOptions.value.some((item) => item.model === model.value)) {
    model.value = chooseModel(modelOptions.value)
  }
  quality.value = qualityOptions.value[0]?.quality ?? '1K'
})

watch([gifAvailable, outputFormat], () => {
  if (isGIF.value && !gifAvailable.value) outputFormat.value = 'png'
})

watch([outputFormat, model], () => {
  if (isOutputBackgroundDisabled('transparent') && outputBackground.value === 'transparent') {
    outputBackground.value = 'auto'
  }
}, { immediate: true })

watch(prompt, () => {
  requestAnimationFrame(resizePromptTextarea)
})

function resizePromptTextarea() {
  const textarea = promptTextarea.value?.$el as HTMLTextAreaElement | undefined
  if (!textarea) return
  textarea.style.height = 'auto'
  textarea.style.height = `${textarea.scrollHeight}px`
}

async function loadInitialData() {
  loadError.value = ''
  generationFailure.value = null
  loadingConfig.value = true
  try {
    const [cfg, selectableOptions, keyResponse] = await Promise.all([
      imageStudioAPI.getConfig(),
      imageStudioAPI.getOptions(),
      keysAPI.list(1, 100, { status: 'active' }),
    ])
    config.value = cfg
    options.value = selectableOptions
    apiKeys.value = keyResponse.items ?? []
    selectedAPIKeyID.value = defaultAPIKeyID(selectableOptions, apiKeys.value)
    model.value = chooseModel(modelOptions.value)
    quality.value = qualityOptions.value[0]?.quality ?? '1K'
    aspectRatio.value = cfg.aspect_ratios[0]?.ratio || '1:1'
    await loadHistory()
    await resumeUnfinishedGenerationTasks()
  } catch (error) {
    loadError.value = extractApiErrorMessage(error, t('imageStudio.loadFailed'))
  } finally {
    loadingConfig.value = false
  }
}

async function loadHistory() {
  const sequence = ++historySequence
  historyError.value = ''
  loadingHistory.value = true
  try {
    const response = await imageStudioAPI.list({ page: 1, page_size: 12 })
    if (sequence !== historySequence) return
    images.value = response.items ?? []
    totalImages.value = response.total ?? images.value.length
    if (!currentImage.value && images.value.length > 0) {
      setCurrentResult([images.value[0]])
    }
  } catch (error) {
    if (sequence !== historySequence) return
    historyError.value = extractApiErrorMessage(error, t('imageStudio.historyLoadFailed'))
    appStore.showError(historyError.value)
  } finally {
    if (sequence === historySequence) loadingHistory.value = false
  }
}

async function handleSubmit() {
  if (!canSubmit.value) return
  submitting.value = true
  stopTaskPolling()
  resetActiveTasks()
  generationFailure.value = null
  try {
    const normalizedPrompt = prompt.value.trim()
    const payload = {
      api_key_id: selectedAPIKeyID.value,
      group_id: selectedGroup.value?.id ?? null,
      model: model.value,
      prompt: normalizedPrompt,
      aspect_ratio: isGIF.value ? 'auto' : aspectRatio.value,
      ...(isGIF.value ? {} : { quality: quality.value }),
      ...selectedOutputPayload(),
    }
    const batch = await runImageBatch(outputCount.value, async () => {
      const created =
        mode.value === 'edit'
          ? await imageStudioAPI.edit({
              ...payload,
              images: referenceFiles.value,
            })
          : await createAndPollGenerationTask(payload)
      applyGeneratedImage(created)
      return created
    }, (created, failed) => {
      if (created.length > 0) {
        setCurrentResult(created, {
          requested: outputCount.value,
          failed,
        })
      }
    })

    if (batch.created.length > 0) {
      setCurrentResult(batch.created, {
        requested: outputCount.value,
        failed: batch.errors.length,
      })
      await Promise.resolve(authStore.refreshUser()).catch(() => undefined)
      appStore.showSuccess(t('imageStudio.generateSuccess'))
    }
    if (batch.errors.length > 0) {
      const error = batch.errors[0]
      const message = extractApiErrorMessage(error, t('imageStudio.generateFailed'))
      if (batch.created.length === 0) {
        generationFailure.value = {
          message,
          reason: extractApiErrorCode(error),
        }
      } else {
        appStore.showError(message)
      }
    }
  } catch (error) {
    const message = extractApiErrorMessage(error, t('imageStudio.generateFailed'))
    generationFailure.value = {
      message,
      reason: extractApiErrorCode(error),
    }
  } finally {
    submitting.value = false
  }
}

async function runImageBatch(
  count: ImageStudioOutputCount,
  worker: () => Promise<ImageStudioImage>,
  onProgress?: (created: ImageStudioImage[], failed: number) => void,
): Promise<{ created: ImageStudioImage[]; errors: unknown[] }> {
  const createdByIndex: Array<ImageStudioImage | null> = Array.from({ length: count }, () => null)
  const errors: unknown[] = []
  let next = 0
  const concurrency = Math.min(2, count)
  const compactCreated = () => createdByIndex.filter((item): item is ImageStudioImage => item != null)
  const publishProgress = () => onProgress?.(compactCreated(), errors.length)
  async function runWorker() {
    while (next < count) {
      const index = next
      next += 1
      try {
        createdByIndex[index] = await worker()
        publishProgress()
      } catch (error) {
        errors.push(error)
        publishProgress()
      }
    }
  }
  await Promise.all(Array.from({ length: concurrency }, runWorker))
  return { created: compactCreated(), errors }
}

async function resumeUnfinishedGenerationTasks() {
  if (submitting.value || !canUse.value) return
  const persistedTaskID = readPersistedGenerationTaskID()
  if (persistedTaskID != null) {
    try {
      await resumePersistedGenerationTask(persistedTaskID)
      return
    } catch {
      // Fall through to the list-based recovery below.
    }
  }
  try {
    const response = await imageStudioAPI.listTasks({ page: 1, page_size: 5 })
    const tasks = (response.items ?? []).filter(isUnfinishedGenerationTask).slice(0, 4)
    const task = tasks[0]
    if (!task || tasks.length === 0) return

    restoreTaskFormState(task)
    outputCount.value = normalizeOutputCount(tasks.length)
    generationFailure.value = null
    activeTasks.value = tasks
    activeTask.value = task
    submitting.value = true
    void finishRecoveredGenerationTasks(tasks)
  } catch {
    // Task recovery is opportunistic; config/history load should stay usable if it fails.
  }
}

function persistGenerationTaskID(taskID: number) {
  if (typeof window === 'undefined') return
  window.sessionStorage.setItem(activeGenerationTaskStorageKey, String(taskID))
}

function readPersistedGenerationTaskID(): number | null {
  if (typeof window === 'undefined') return null
  const value = window.sessionStorage.getItem(activeGenerationTaskStorageKey)
  if (!value) return null
  const taskID = Number(value)
  return Number.isFinite(taskID) && taskID > 0 ? taskID : null
}

function clearPersistedGenerationTaskID() {
  if (typeof window === 'undefined') return
  window.sessionStorage.removeItem(activeGenerationTaskStorageKey)
}

async function resumePersistedGenerationTask(taskID: number) {
  const task = await imageStudioAPI.getTask(taskID)
  if (task.mode !== 'generation') {
    clearPersistedGenerationTaskID()
    return
  }

  if (task.status === 'succeeded') {
    clearPersistedGenerationTaskID()
    if (task.image) {
      applyGeneratedImage(task.image)
      setCurrentResult([task.image], {
        requested: 1,
        failed: 0,
      })
      await Promise.resolve(authStore.refreshUser()).catch(() => undefined)
      appStore.showSuccess(t('imageStudio.generateSuccess'))
    }
    return
  }

  if (task.status === 'failed') {
    clearPersistedGenerationTaskID()
    const message = imageFailureMessage(task.error_reason, task.error_message)
    generationFailure.value = {
      message,
      reason: task.error_reason,
    }
    return
  }

  if (!['queued', 'running'].includes(task.status)) {
    clearPersistedGenerationTaskID()
    return
  }

  restoreTaskFormState(task)
  generationFailure.value = null
  activeTask.value = task
  activeTasks.value = [task]
  submitting.value = true

  try {
    const created = await waitForImageTask(taskID)
    applyGeneratedImage(created)
    setCurrentResult([created], {
      requested: 1,
      failed: 0,
    })
    await Promise.resolve(authStore.refreshUser()).catch(() => undefined)
    appStore.showSuccess(t('imageStudio.generateSuccess'))
  } catch (error) {
    const message = extractApiErrorMessage(error, t('imageStudio.generateFailed'))
    generationFailure.value = {
      message,
      reason: extractApiErrorCode(error),
    }
    throw error
  } finally {
    submitting.value = false
    resetActiveTasks()
    clearPersistedGenerationTaskID()
  }
}

function isUnfinishedGenerationTask(task: ImageStudioTask) {
  return task.mode === 'generation' && (task.status === 'queued' || task.status === 'running')
}

function restoreTaskFormState(task: ImageStudioTask) {
  mode.value = 'generation'
  prompt.value = task.prompt || prompt.value
  if (task.api_key_id && availableAPIKeys.value.some((item) => item.id === task.api_key_id)) {
    selectedAPIKeyID.value = task.api_key_id
  }
  if (modelOptions.value.some((item) => item.model === task.model)) {
    model.value = task.model
  }
  if (aspectRatioOptions.value.some((item) => item.ratio === task.aspect_ratio)) {
    aspectRatio.value = task.aspect_ratio
  }
  if (qualityOptions.value.some((item) => item.quality === task.quality)) {
    quality.value = task.quality
  }
  if (isImageStudioOutputFormat(task.output_format)) {
    outputFormat.value = task.output_format
  }
  if (showOutputBackgroundControls && isImageStudioBackground(task.background)) {
    outputBackground.value = task.background
  }
}

async function finishRecoveredGenerationTasks(tasks: ImageStudioTask[]) {
  const createdByIndex: Array<ImageStudioImage | null> = Array.from({ length: tasks.length }, () => null)
  const errors: unknown[] = []
  const compactCreated = () => createdByIndex.filter((item): item is ImageStudioImage => item != null)
  const publishProgress = () => {
    const created = compactCreated()
    if (created.length > 0) {
      setCurrentResult(created, {
        requested: tasks.length,
        failed: errors.length,
      })
    }
  }
  try {
    await Promise.all(tasks.map(async (task, index) => {
      try {
        const created = await waitForImageTask(task.id)
        createdByIndex[index] = created
        applyGeneratedImage(created)
        publishProgress()
      } catch (error) {
        errors.push(error)
        publishProgress()
      }
    }))

    const created = compactCreated()
    if (created.length > 0) {
      setCurrentResult(created, {
        requested: tasks.length,
        failed: errors.length,
      })
      await Promise.resolve(authStore.refreshUser()).catch(() => undefined)
      appStore.showSuccess(t('imageStudio.generateSuccess'))
    }
    if (errors.length > 0) {
      const error = errors[0]
      const message = extractApiErrorMessage(error, t('imageStudio.generateFailed'))
      if (created.length === 0) {
        generationFailure.value = {
          message,
          reason: extractApiErrorCode(error),
        }
      }
      appStore.showError(message)
    }
  } finally {
    submitting.value = false
    resetActiveTasks()
  }
}

function applyGeneratedImage(created: ImageStudioImage) {
  const alreadyListed = images.value.some((item) => item.id === created.id)
  currentImage.value = created
  images.value = [created, ...images.value.filter((item) => item.id !== created.id)].slice(0, 12)
  if (!alreadyListed) {
    totalImages.value += 1
  }
}

function setCurrentResult(
  created: ImageStudioImage[],
  options: { requested?: number; failed?: number } = {},
) {
  currentResultImages.value = uniqueImages(created)
  currentResultRequestedCount.value = options.requested ?? currentResultImages.value.length
  currentResultErrorCount.value = options.failed ?? 0
  currentImage.value = currentResultImages.value[0] ?? null
}

function uniqueImages(items: ImageStudioImage[]) {
  const seen = new Set<number>()
  return items.filter((item) => {
    if (seen.has(item.id)) return false
    seen.add(item.id)
    return true
  })
}

async function createAndPollGenerationTask(payload: {
  api_key_id: number | null
  group_id: number | null
  model: string
  prompt: string
  aspect_ratio: string
  quality?: string
  output_format?: string
  background?: string
}): Promise<ImageStudioImage> {
  const task = await imageStudioAPI.createTask({
    mode: 'generation',
    ...payload,
  })
  persistGenerationTaskID(task.id)
  updateActiveTask(task)
  return await waitForImageTask(task.id)
}

async function waitForImageTask(taskID: number): Promise<ImageStudioImage> {
  const deadline = Date.now() + 10 * 60 * 1000
  let delay = 1200
  while (Date.now() < deadline) {
    await sleep(delay)
    const task = await imageStudioAPI.getTask(taskID)
    updateActiveTask(task)
    if (task.status === 'succeeded') {
      removeActiveTask(taskID)
      clearPersistedGenerationTaskID()
      if (task.image) {
        return task.image
      }
      throw new Error(t('imageStudio.taskMissingImage'))
    }
    if (task.status === 'failed') {
      removeActiveTask(taskID)
      clearPersistedGenerationTaskID()
      throw {
        reason: task.error_reason,
        message: imageFailureMessage(task.error_reason, task.error_message),
      }
    }
    delay = Math.min(3000, delay + 400)
  }
  throw {
    reason: 'IMAGE_TASK_POLL_TIMEOUT',
    message: t('imageStudio.taskPollTimeout'),
  }
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => {
    const timer = window.setTimeout(() => {
      taskPollTimers.delete(timer)
      resolve()
    }, ms)
    taskPollTimers.add(timer)
  })
}

function stopTaskPolling() {
  for (const timer of taskPollTimers) {
    window.clearTimeout(timer)
  }
  taskPollTimers.clear()
}

function resetActiveTasks() {
  activeTask.value = null
  activeTasks.value = []
}

function updateActiveTask(task: ImageStudioTask) {
  activeTask.value = task
  if (!isUnfinishedGenerationTask(task)) {
    removeActiveTask(task.id)
    return
  }
  const index = activeTasks.value.findIndex((item) => item.id === task.id)
  if (index >= 0) {
    activeTasks.value = activeTasks.value.map((item) => (item.id === task.id ? task : item))
    return
  }
  activeTasks.value = [...activeTasks.value, task]
}

function removeActiveTask(taskID: number) {
  activeTasks.value = activeTasks.value.filter((item) => item.id !== taskID)
  if (activeTask.value?.id === taskID) {
    activeTask.value = activeTasks.value[0] ?? null
  }
}

function normalizeOutputCount(count: number): ImageStudioOutputCount {
  if (count >= 4) return 4
  if (count >= 3) return 3
  if (count >= 2) return 2
  return 1
}

async function retryGeneration() {
  await handleSubmit()
}

async function retryAtLowQuality() {
  if (isGIF.value) return
  if (!qualityOptions.value.some((item) => item.quality === '1K')) return
  quality.value = '1K'
  await handleSubmit()
}

function addReferenceFiles(files: File[]) {
  const maxBytes = maxReferenceImageMB.value * 1024 * 1024
  const accepted = files.filter((file) => file.type.startsWith('image/') && file.size <= maxBytes)
  const rejected = files.length - accepted.length
  if (rejected > 0) {
    appStore.showError(t('imageStudio.referenceRejected', { count: rejected, mb: maxReferenceImageMB.value }))
  }
  const nextFiles = [...referenceFiles.value, ...accepted].slice(0, 4)
  pruneReferencePreviewURLs(nextFiles)
  referenceFiles.value = nextFiles
}

function handleFileInput(event: Event) {
  const input = event.target as HTMLInputElement
  addReferenceFiles(Array.from(input.files ?? []))
  input.value = ''
}

function handleDrop(event: DragEvent) {
  dragging.value = false
  addReferenceFiles(Array.from(event.dataTransfer?.files ?? []))
}

function handlePaste(event: ClipboardEvent) {
  const files = Array.from(event.clipboardData?.files ?? [])
  if (files.length > 0) {
    addReferenceFiles(files)
  }
}

function removeReference(file: File) {
  referenceFiles.value = referenceFiles.value.filter((item) => item !== file)
  revokeReferencePreviewURL(file)
}

function referencePreviewURL(file: File): string {
  const existing = referencePreviewUrls.get(file)
  if (existing) return existing
  if (typeof URL.createObjectURL !== 'function') return ''
  const url = URL.createObjectURL(file)
  referencePreviewUrls.set(file, url)
  return url
}

function revokeReferencePreviewURL(file: File) {
  const url = referencePreviewUrls.get(file)
  if (!url) return
  URL.revokeObjectURL(url)
  referencePreviewUrls.delete(file)
}

function pruneReferencePreviewURLs(nextFiles: File[]) {
  const nextSet = new Set(nextFiles)
  for (const file of Array.from(referencePreviewUrls.keys())) {
    if (!nextSet.has(file)) {
      revokeReferencePreviewURL(file)
    }
  }
}

function defaultAPIKeyID(selectableOptions: ImageStudioOptions, keys: ApiKey[]): number | null {
  const groups = selectableOptions.groups ?? []
  const groupIDs = new Set(groups.map((item) => item.id))
  const defaultGroupID = selectableOptions.default_group_id
  const usableKeys = keys.filter((item) => item.status === 'active' && item.group_id != null && groupIDs.has(item.group_id))
  if (defaultGroupID != null) {
    const defaultKey = usableKeys.find((item) => item.group_id === defaultGroupID)
    if (defaultKey) {
      return defaultKey.id
    }
  }
  return usableKeys[0]?.id ?? null
}

function chooseModel(models: ImageStudioModelOption[]): string {
  if (!models.length) {
    return ''
  }
  return models[0]?.model ?? ''
}

function ratioPreviewLabel(item: ImageStudioAspectRatio): string {
  const preview = pricePreviews.value.find(
    (price) => price.ratio === item.ratio && price.quality === quality.value,
  )
  const size = preview?.size ?? item.size
  const tier = preview?.billing_tier ?? quality.value ?? item.billing_tier
  return `${size} / ${tier}`
}

function unitCostForQuality(qualityValue: string): number | undefined {
  return pricePreviews.value.find((item) => item.ratio === aspectRatio.value && item.quality === qualityValue)?.estimated_cost
    ?? quotedQualities.value.find((item) => item.quality === qualityValue)?.estimated_cost
}

function qualityCostLabel(qualityValue: string): string {
  const cost = unitCostForQuality(qualityValue)
  return typeof cost === 'number' && Number.isFinite(cost) ? formatCurrency(cost) : '-'
}

function cssAspectRatio(ratio: string): string {
  const [width, height] = String(ratio || '')
    .split(':')
    .map((item) => Number.parseFloat(item.trim()))
  if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) {
    return '1 / 1'
  }
  return `${width} / ${height}`
}

function chooseOutputBackground(background: ImageStudioBackground) {
  if (!isOutputBackgroundDisabled(background)) outputBackground.value = background
}

function isOutputBackgroundDisabled(background: ImageStudioBackground) {
  return background === 'transparent' && (outputFormat.value === 'jpeg' || isGIF.value || !supportsTransparentBackground(model.value))
}

function selectedOutputPayload(): Pick<ImageStudioGeneratePayload, 'output_format' | 'background'> {
  const payload: Pick<ImageStudioGeneratePayload, 'output_format' | 'background'> = {}
  if (outputFormat.value !== 'png') {
    payload.output_format = outputFormat.value
  }
  if (showOutputBackgroundControls && outputBackground.value !== 'auto') {
    payload.background = outputBackground.value
  }
  return payload
}

function isImageStudioOutputFormat(value: unknown): value is ImageStudioOutputFormat {
  return value === 'png' || value === 'jpeg' || value === 'webp' || value === 'gif'
}

function isImageStudioBackground(value: unknown): value is ImageStudioBackground {
  return value === 'auto' || value === 'opaque' || value === 'transparent'
}

function supportsTransparentBackground(candidateModel: string) {
  return candidateModel.trim().toLowerCase() !== 'gpt-image-2'
}

function apiKeyOptionLabel(key: ApiKey): string {
  return key.name?.trim() || `#${key.id}`
}

function apiKeyOptionMeta(key: ApiKey): string {
  const group = groupOptions.value.find((item) => item.id === key.group_id)
  const groupName = group?.name || key.group?.name || t('imageStudio.group')
  return `${groupName} / #${key.id}`
}

async function copyImageURL(image: ImageStudioImage) {
  try {
    await navigator.clipboard.writeText(image.image_url)
    appStore.showSuccess(t('imageStudio.linkCopied'))
  } catch {
    appStore.showError(t('imageStudio.copyFailed'))
  }
}

async function copyCurrentBatchLinks() {
  const links = currentResultImages.value.map((item) => item.image_url).join('\n')
  if (!links) return
  try {
    await navigator.clipboard.writeText(links)
    appStore.showSuccess(t('imageStudio.linksCopied'))
  } catch {
    appStore.showError(t('imageStudio.copyFailed'))
  }
}

async function downloadCurrentBatchImages() {
  for (const image of currentResultImages.value) {
    await downloadImage(image)
  }
}

async function downloadImage(image: ImageStudioImage) {
  let objectURL = ''
  try {
    const result = await imageStudioAPI.download(image.id)
    objectURL = URL.createObjectURL(result.blob)
    const anchor = document.createElement('a')
    anchor.href = objectURL
    anchor.download = result.filename || `passion-api-image-${image.id}${imageFileExtension(image, image.mime_type || '')}`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
  } catch {
    appStore.showError(t('imageStudio.downloadFailed'))
  } finally {
    if (objectURL) {
      URL.revokeObjectURL(objectURL)
    }
  }
}

async function useAsReference(image: ImageStudioImage) {
  mode.value = 'edit'
  prompt.value = image.prompt
  referenceLoadingImage.value = image
  try {
    const file = await imageToReferenceFile(image)
    const nextFiles = [file, ...referenceFiles.value.filter((item) => item.name !== file.name)].slice(0, 4)
    pruneReferencePreviewURLs(nextFiles)
    referenceFiles.value = nextFiles
    appStore.showSuccess(t('imageStudio.referenceModeHint'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('imageStudio.referenceLoadFailed')))
  } finally {
    if (referenceLoadingImage.value?.id === image.id) {
      referenceLoadingImage.value = null
    }
  }
}

async function usePreviewAsReference() {
  if (!previewImage.value) return
  const image = previewImage.value
  closeImagePreview()
  await useAsReference(image)
}

function requestDeletePreviewImage() {
  if (!previewImage.value) return
  requestDeleteImage(previewImage.value)
}

function openImagePreview(image: ImageStudioImage, collection: 'current' | 'history' = 'history') {
  previewImage.value = image
  previewCollection.value = collection
}

function showPreviousPreviewImage() {
  if (!canPreviewPrevious.value) return
  previewImage.value = previewImages.value[previewImageIndex.value - 1] ?? previewImage.value
}

function showNextPreviewImage() {
  if (!canPreviewNext.value) return
  previewImage.value = previewImages.value[previewImageIndex.value + 1] ?? previewImage.value
}

function handlePreviewTouchStart(event: TouchEvent) {
  previewTouchStartX.value = event.changedTouches[0]?.clientX ?? null
}

function handlePreviewTouchEnd(event: TouchEvent) {
  const startX = previewTouchStartX.value
  previewTouchStartX.value = null
  const endX = event.changedTouches[0]?.clientX
  if (startX == null || endX == null || Math.abs(endX - startX) < 48) return
  if (endX < startX) {
    showNextPreviewImage()
  } else {
    showPreviousPreviewImage()
  }
}

function closeImagePreview() {
  previewImage.value = null
  previewCollection.value = null
}

function handlePreviewKeydown(event: KeyboardEvent) {
  if (event.defaultPrevented || pendingDeleteImage.value || !previewImage.value) return
  if (event.target instanceof Element && event.target.closest('input, textarea, select, [contenteditable=true]')) return
  if (event.key === 'ArrowLeft') {
    event.preventDefault()
    showPreviousPreviewImage()
  } else if (event.key === 'ArrowRight') {
    event.preventDefault()
    showNextPreviewImage()
  }
}

async function imageToReferenceFile(image: ImageStudioImage): Promise<File> {
  const response = await imageStudioAPI.download(image.id)
  const blob = response.blob
  const type = blob.type || image.mime_type || 'image/png'
  return new File([blob], imageReferenceFileName(image, type), { type })
}

function imageReferenceFileName(image: ImageStudioImage, mimeType: string): string {
  return `passion-api-image-${image.id}${imageFileExtension(image, mimeType)}`
}

function imageFileExtension(image: ImageStudioImage, mimeType: string): string {
  const normalized = mimeType.toLowerCase()
  if (normalized.includes('jpeg') || normalized.includes('jpg')) return '.jpg'
  if (normalized.includes('webp')) return '.webp'
  if (normalized.includes('gif')) return '.gif'
  const match = image.image_url.match(/\.(png|jpe?g|webp|gif)(?:[?#]|$)/i)
  if (match?.[1]) {
    const ext = match[1].toLowerCase()
    return ext === 'jpeg' ? '.jpg' : `.${ext}`
  }
  return '.png'
}

function requestDeleteImage(image: ImageStudioImage) {
  pendingDeleteImage.value = image
}

function closeDeleteDialog() {
  if (deletingImage.value) return
  pendingDeleteImage.value = null
}

async function confirmDeleteImage() {
  if (!pendingDeleteImage.value) return
  const image = pendingDeleteImage.value

  deletingImage.value = true
  try {
    await imageStudioAPI.delete(image.id)
    images.value = images.value.filter((item) => item.id !== image.id)
    currentResultImages.value = currentResultImages.value.filter((item) => item.id !== image.id)
    if (currentImage.value?.id === image.id) {
      currentImage.value = currentResultImages.value[0] ?? images.value[0] ?? null
    }
    if (previewImage.value?.id === image.id) {
      previewImage.value = null
    }
    totalImages.value = Math.max(0, totalImages.value - 1)
    pendingDeleteImage.value = null
    appStore.showSuccess(t('imageStudio.deleteSuccess'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('imageStudio.deleteFailed')))
  } finally {
    deletingImage.value = false
  }
}

onMounted(() => {
  void loadInitialData()
  requestAnimationFrame(resizePromptTextarea)
  document.addEventListener('keydown', handlePreviewKeydown)
})

onBeforeUnmount(() => {
  historySequence++
  document.removeEventListener('keydown', handlePreviewKeydown)
  stopTaskPolling()
  pruneReferencePreviewURLs([])
})
</script>

<style scoped>
.image-studio-shell { display: grid; gap: 20px; min-width: 0; }
.image-studio-grid { display: grid; grid-template-columns: minmax(290px, 340px) minmax(0, 1fr); grid-template-areas: "controls canvas" "gallery gallery"; align-items: start; gap: 24px; min-width: 0; }
.image-studio-control-console { grid-area: controls; min-width: 0; }
.image-studio-workspace, .image-studio-command-surface, .image-studio-upload-panel { display: grid; gap: 16px; min-width: 0; }
.image-studio-command-surface { padding-bottom: 16px; }
.image-studio-foundation-row, .image-studio-output-row { display: grid; gap: 12px; min-width: 0; }
.image-studio-mode-switch { width: 100%; }
.image-studio-mode-switch :deep(label) { flex: 1; text-align: center; }
.image-studio-prompt-section :deep(textarea) { min-height: 132px; max-height: 340px; resize: vertical; overflow-y: auto; }
.image-studio-output-row { padding-top: 16px; border-top: 1px solid var(--p-color-border-subtle); }
.image-studio-choice-picker { width: 100%; }
.image-studio-choice-picker :deep(label) { flex: 1; text-align: center; }
.image-studio-quality-picker :deep(span) { white-space: normal; font: var(--p-type-caption); }
.image-studio-action-bar { display: grid; gap: 12px; padding: 16px 0 0; border-top: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); }
.image-studio-cost-preview { display: grid; grid-template-columns: 1fr auto; align-items: baseline; gap: 4px 12px; font: var(--p-type-label); }
.image-studio-cost-preview strong { font: var(--p-type-section); font-variant-numeric: tabular-nums; }
.image-studio-cost-preview small { grid-column: 1 / -1; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.image-studio-disabled :deep(.p-message) { display: grid; gap: 4px; }
.image-studio-dropzone { display: grid; justify-items: center; gap: 6px; padding: 16px; border: 1px dashed var(--p-color-border-control); border-radius: var(--p-radius-surface); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); text-align: center; cursor: pointer; }
.image-studio-dropzone:not(:disabled):hover, .image-studio-dropzone.is-dragging { border-color: var(--p-color-primary); color: var(--p-color-primary); }
.image-studio-dropzone strong { color: var(--p-color-text); font: var(--p-type-label); }
.image-studio-dropzone small { font: var(--p-type-caption); }
.image-studio-dropzone:disabled { opacity: .5; cursor: not-allowed; }
.image-studio-reference-list { display: grid; gap: 8px; }
.image-studio-reference-item { display: flex; align-items: center; gap: 8px; min-width: 0; padding: 8px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
.image-studio-reference-item > span { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font: var(--p-type-caption); }
.image-studio-reference-item small { display: block; color: var(--p-color-text-secondary); }
.image-studio-reference-thumb { width: 44px; height: 44px; object-fit: contain; border-radius: var(--p-radius-small); background: var(--p-color-surface-muted); }
.image-studio-canvas-stage { grid-area: canvas; display: grid; gap: 12px; min-width: 0; }
.image-studio-panel-header { display: flex; justify-content: space-between; align-items: center; gap: 12px; min-width: 0; }
.image-studio-panel-header h2 { flex-shrink: 0; margin: 0; font: var(--p-type-section); }
.image-studio-stage-meta { color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.image-studio-preview-frame { position: relative; display: grid; min-width: 0; min-height: 380px; overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface-muted); }
.image-studio-preview-open { display: grid; place-items: center; width: 100%; min-height: 380px; padding: 12px; border: 0; background: transparent; cursor: zoom-in; }
.image-studio-preview-open img { width: 100%; height: 100%; max-height: 620px; object-fit: contain; }
.image-studio-empty-preview, .image-studio-failure-state { display: grid; justify-items: center; align-content: center; gap: 12px; min-width: 0; padding: 32px 20px; text-align: center; }
.image-studio-empty-preview :deep(.p-illustration) { width: 116px; height: 100px; }
.image-studio-empty-preview strong, .image-studio-failure-state strong { font: var(--p-type-section); }
.image-studio-empty-preview span, .image-studio-failure-state span, .image-studio-failure-state small { max-width: 440px; color: var(--p-color-text-secondary); font: var(--p-type-body); overflow-wrap: anywhere; }
.image-studio-failure-state > svg { color: var(--p-color-danger); }
.image-studio-failure-actions, .image-studio-current-actions, .image-studio-preview-actions { display: flex; justify-content: center; flex-wrap: wrap; align-items: center; gap: 8px; }
.image-studio-generating-overlay { position: absolute; z-index: 1; inset: 0; display: grid; align-content: center; justify-items: center; gap: 12px; padding: 24px; background: color-mix(in srgb, var(--p-color-surface) 94%, transparent); text-align: center; }
.image-studio-generating-overlay span { color: var(--p-color-text-secondary); }
.image-studio-result-batch { min-width: 0; padding: 12px; }
.image-studio-result-batch-header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 8px; padding-bottom: 12px; font: var(--p-type-caption); }
.image-studio-result-batch-header > div { display: flex; }
.image-studio-result-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: 12px; }
.image-studio-result-tile { min-width: 0; }
.image-studio-result-tile-preview { position: relative; display: block; width: 100%; overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); cursor: zoom-in; }
.image-studio-result-tile-preview img { display: block; width: 100%; height: 100%; object-fit: contain; }
.image-studio-result-index { position: absolute; top: 8px; left: 8px; display: grid; place-items: center; min-width: 24px; height: 24px; border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-small); background: var(--p-color-surface); color: var(--p-color-text); font: var(--p-type-caption); }
.image-studio-result-tile-actions { display: flex; justify-content: center; flex-wrap: wrap; margin-top: 4px; }
.image-studio-gallery { grid-area: gallery; display: grid; gap: 12px; min-width: 0; border-top: 1px solid var(--p-color-border-subtle); padding-top: 20px; }
.image-studio-gallery-retention { display: flex; flex-wrap: wrap; gap: 4px 12px; margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.image-studio-gallery-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); grid-auto-rows: max-content; align-items: start; gap: 12px; min-width: 0; align-content: start; }
.image-studio-image-card { min-width: 0; overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.image-studio-image-thumb { display: block; width: 100%; aspect-ratio: 4 / 3; border: 0; background: var(--p-color-surface-muted); cursor: zoom-in; }
.image-studio-image-thumb img { display: block; width: 100%; height: 100%; object-fit: contain; }
.image-studio-image-card-body { display: grid; gap: 4px; padding: 8px; font: var(--p-type-caption); }
.image-studio-image-card-body > small { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.image-studio-image-card-actions { display: flex; justify-content: flex-end; }
.image-studio-preview-canvas { display: grid; justify-items: center; gap: 8px; min-width: 0; padding: 12px; border-radius: var(--p-radius-surface); background: var(--p-color-surface-muted); }
.image-studio-preview-canvas img { display: block; width: 100%; height: min(52dvh, 560px); object-fit: contain; }
.image-studio-preview-navigation { display: flex; align-items: center; justify-content: center; gap: 12px; font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.image-studio-preview-details { margin-top: 12px; font: var(--p-type-body); }
.image-studio-preview-details summary { cursor: pointer; font: var(--p-type-label); }
.image-studio-preview-details p { max-height: 160px; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; padding-top: 8px; }
.image-studio-preview-meta-grid { display: flex; flex-wrap: wrap; gap: 8px 16px; margin-top: 12px; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.image-studio-delete-summary { display: flex; gap: 12px; margin-top: 16px; min-width: 0; }
.image-studio-delete-summary img { flex-shrink: 0; width: 72px; height: 72px; object-fit: contain; border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.image-studio-delete-summary > div { display: grid; min-width: 0; gap: 6px; }
.image-studio-delete-summary strong { max-height: 100px; overflow: auto; overflow-wrap: anywhere; font: var(--p-type-body); }
.image-studio-delete-summary small { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
@container image-studio-workspace (min-width: 1120px) {
  .image-studio-grid { grid-template-columns: minmax(290px, 340px) minmax(0, 1fr) 204px; grid-template-areas: "controls canvas gallery"; gap: 24px; }
  .image-studio-gallery { padding-top: 0; border-top: 0; }
  .image-studio-gallery-grid { grid-template-columns: 1fr; max-height: calc(100dvh - 240px); overflow-y: auto; padding-right: 4px; scrollbar-gutter: stable; }
}
@container image-studio-workspace (max-width: 760px) {
  .image-studio-grid { grid-template-columns: minmax(0, 1fr); grid-template-areas: "controls" "canvas" "gallery"; }
  .image-studio-canvas-stage { border-top: 1px solid var(--p-color-border-subtle); padding-top: 20px; }
  .image-studio-gallery-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .image-studio-preview-frame, .image-studio-preview-open { min-height: 300px; }
}
@media (max-width: 639px) {
  .image-studio-shell { gap: 16px; }
  .image-studio-shell :deep(.p-page-header) { align-items: center; }
  .image-studio-shell :deep(.p-page-header > .p-actions) { width: auto; flex: none; justify-content: flex-end; }
  .image-studio-preview-dialog :deep(.p-dialog-body) { padding: 12px; }
  .image-studio-preview-canvas { padding: 8px; }
  .image-studio-preview-canvas img { height: min(42dvh, 400px); }
  .image-studio-quality-picker :deep(span) { min-height: 44px; }
}
</style>
