<template>
  <BaseDialog :show="show" :title="t('admin.accounts.testAccountConnection')" width="normal" @close="handleClose">
    <div class="account-test p-fields">
      <header v-if="account" class="account-test-identity">
        <PIcon name="play" />
        <div><strong>{{ account.name }}</strong><span>{{ account.platform }} · {{ account.type }}</span></div>
        <PStatusBadge :label="account.status || t('common.unknown')" :tone="account.status === 'active' ? 'success' : 'neutral'" />
      </header>

      <div class="p-form-pair">
        <PFormField v-if="isGrokAccount" v-slot="field" :label="t('admin.accounts.grok.testMode')" :help="t('admin.accounts.grok.testModeHint')">
          <PSelect v-model="grokTestMode" :id="field.controlId" :aria-describedby="field.describedBy"
            :label="t('admin.accounts.grok.testMode')" :options="grokTestModeOptions" :disabled="testBusy" />
        </PFormField>
        <PFormField v-if="showModelSelect" v-slot="field" :label="t('admin.accounts.selectTestModel')">
          <PSelect v-model="selectedModelId" :id="field.controlId" :label="t('admin.accounts.selectTestModel')"
            :options="testModelOptions" :disabled="loadingModels || testBusy"
            :placeholder="loadingModels ? t('common.loading') : t('admin.accounts.selectTestModel')" />
        </PFormField>
        <PFormField v-if="isOpenAIAccount" v-slot="field" :label="t('admin.accounts.openai.testMode')">
          <PSelect v-model="testMode" :id="field.controlId" :label="t('admin.accounts.openai.testMode')"
            :options="openAITestModeOptions" :disabled="testBusy" />
        </PFormField>
        <PFormField v-if="supportsTextPromptPreset" v-slot="field" :label="t('admin.accounts.textPromptPresetLabel')"
          :help="selectedTextPromptPreset === 'channel_identity' ? t('admin.accounts.channelIdentityHint') : undefined">
          <PSelect v-model="selectedTextPromptPreset" :id="field.controlId" :aria-describedby="field.describedBy"
            :label="t('admin.accounts.textPromptPresetLabel')" :options="textPromptPresetOptions" :disabled="testBusy" />
        </PFormField>
      </div>
      <PFormField v-if="supportsPromptInput" v-slot="field" :label="promptInputLabel" :help="promptInputHint">
        <PTextarea v-model="testPrompt" :id="field.controlId" :aria-describedby="field.describedBy"
          :placeholder="promptInputPlaceholder" :disabled="testBusy" :rows="3" />
      </PFormField>
      <p v-else-if="isGrokAccount && promptInputHint" class="p-help">{{ promptInputHint }}</p>

      <section v-if="supportsImageUpload" class="account-test-upload" :aria-label="imageUploadLabel">
        <strong>{{ imageUploadLabel }}</strong>
        <div class="account-test-file">
          <PButton variant="secondary" :disabled="testBusy" @click="imageFileInput?.click()">
            <template #leading><PIcon name="upload" /></template>{{ t('admin.accounts.grok.chooseImageFile') }}
          </PButton>
          <span>{{ uploadImageName ? t('common.selectedFile', { name: uploadImageName }) : t('common.noFileSelected') }}</span>
          <input ref="imageFileInput" type="file" accept="image/png,image/jpeg,image/webp,image/gif" hidden
            :aria-label="imageUploadLabel" :disabled="testBusy" @change="onImageFileChange" />
        </div>
        <p class="p-help">{{ imageUploadHint }}</p>
        <img v-if="uploadImagePreview" :src="uploadImagePreview" :alt="t('admin.accounts.grok.uploadPreviewAlt')" class="account-test-upload-preview" />
      </section>
      <section v-if="supportsAudioUpload" class="account-test-upload" :aria-label="t('admin.accounts.grok.audioUploadLabel')">
        <strong>{{ t('admin.accounts.grok.audioUploadLabel') }}</strong>
        <div class="account-test-file">
          <PButton variant="secondary" :disabled="testBusy" @click="audioFileInput?.click()">
            <template #leading><PIcon name="upload" /></template>{{ t('admin.accounts.grok.chooseAudioFile') }}
          </PButton>
          <span>{{ uploadAudioName ? t('common.selectedFile', { name: uploadAudioName }) : t('common.noFileSelected') }}</span>
          <input ref="audioFileInput" type="file" accept="audio/*,.wav,.mp3,.m4a,.ogg,.webm" hidden
            :aria-label="t('admin.accounts.grok.audioUploadLabel')" :disabled="testBusy" @change="onAudioFileChange" />
        </div>
        <p class="p-help">{{ t('admin.accounts.grok.audioUploadHint') }}</p>
      </section>

      <div v-if="batchResults.length === 0" class="account-test-output">
        <PCodeBlock ref="terminalRef" :code="testOutput" :label="t('admin.accounts.response')" :copyable="false" :max-height="240" wrap />
        <PIconButton v-if="outputLines.length > 0 || streamingContent" class="batch-test-copy" icon="copy"
          :label="t('admin.accounts.copyOutput')" @click="copyOutput" />
      </div>
      <div v-if="status === 'connecting'" class="account-test-connecting" role="status">
        <PSpinner :label="t('admin.accounts.connectingToApi')" :announce="false" />
        <span>{{ t('admin.accounts.connectingToApi') }}</span>
      </div>
      <PInlineAlert v-else-if="status === 'success'" tone="success">{{ t('admin.accounts.testCompleted') }}</PInlineAlert>
      <PInlineAlert v-else-if="status === 'error'" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>

      <section v-if="batchResults.length > 0" class="account-test-batch" :aria-label="t('admin.accounts.testAllModels')">
        <div class="batch-test-summary">
          <strong>{{ t('admin.accounts.batchTotalCount', { count: batchSummary.total }) }}</strong>
          <PStatusBadge :label="t('admin.accounts.batchSuccessCount', { count: batchSummary.success })" tone="success" />
          <PStatusBadge :label="t('admin.accounts.batchFailedCount', { count: batchSummary.failed })" tone="danger" />
          <span v-if="batchSummary.cancelled > 0">{{ t('admin.accounts.batchCancelledCount', { count: batchSummary.cancelled }) }}</span>
        </div>
        <PProgress tone="neutral" :value="batchSummary.success + batchSummary.failed + batchSummary.cancelled" :max="batchSummary.total" :label="t('admin.accounts.testAllModels')" />
        <div class="p-record-list">
          <article v-for="result in batchResults" :key="result.modelId" class="batch-test-result">
            <header>
              <strong>{{ result.displayName }}</strong>
              <PStatusBadge :label="batchStatusLabel(result.status)" :tone="result.status === 'success' ? 'success' : result.status === 'failed' ? 'danger' : result.status === 'testing' ? 'info' : 'neutral'" />
              <span v-if="result.durationMs !== undefined">{{ t('admin.accounts.batchLatency', { duration: formatBatchDuration(result.durationMs) }) }}</span>
            </header>
            <details v-if="result.reply">
              <summary>{{ t('admin.accounts.selfCheckReply') }}</summary>
              <div>{{ result.reply }}</div>
            </details>
            <PInlineAlert v-if="result.error" class="batch-test-error" tone="danger">{{ result.error }}</PInlineAlert>
          </article>
        </div>
      </section>

      <section v-if="generatedImages.length > 0" class="account-test-media" :aria-label="t('admin.accounts.imagePreview')">
        <strong>{{ t('admin.accounts.imagePreview') }}</strong>
        <div class="account-test-images">
          <button v-for="(image, index) in generatedImages" :key="image.url + '-' + index" type="button" class="account-test-image"
            :aria-label="t('admin.accounts.imagePreviewAlt', { index: index + 1 })" @click="previewImageUrl = image.url">
            <img :src="image.url" :alt="t('admin.accounts.imagePreviewAlt', { index: index + 1 })" />
            <span>{{ image.mimeType || 'image/*' }}<PIcon name="externalLink" size="small" /></span>
          </button>
        </div>
      </section>
      <section v-if="generatedAudios.length > 0" class="account-test-media" :aria-label="t('admin.accounts.audioPreview')">
        <strong>{{ t('admin.accounts.audioPreview') }}</strong>
        <div v-for="(audio, index) in generatedAudios" :key="'audio-' + index" class="account-test-audio">
          <audio :src="audio.url" controls :type="audio.mimeType" />
          <span>{{ audio.mimeType || 'audio/*' }}</span>
        </div>
      </section>
      <section v-if="generatedVideos.length > 0" class="account-test-media" :aria-label="t('admin.accounts.videoPreview')">
        <strong>{{ t('admin.accounts.videoPreview') }}</strong>
        <div v-for="(video, index) in generatedVideos" :key="'video-' + index" class="account-test-video">
          <video :src="video.url" controls :type="video.mimeType" />
          <span>{{ video.mimeType || 'video/*' }}</span>
        </div>
      </section>
      <PDialog :open="!!previewImageUrl" :title="t('admin.accounts.imagePreview')" :close-label="t('common.close')" width="wide"
        @update:open="value => { if (!value) previewImageUrl = '' }">
        <img :src="previewImageUrl || undefined" :alt="t('admin.accounts.imageLightboxAlt')" class="account-test-lightbox" />
      </PDialog>

      <footer class="account-test-context"><PIcon name="chat" size="small" /><span>{{ testModeSummary }}</span></footer>
    </div>
    <template #footer>
      <div class="batch-test-actions">
        <PButton variant="secondary" @click="handleClose">{{ t('common.close') }}</PButton>
        <PButton v-if="showModelSelect && modelOptionsForMode.length > 1" variant="secondary"
          :disabled="!batchRunning && !canBatchTest" @click="batchRunning ? stopBatchTest() : startBatchTest()">
          <template #leading><PIcon :name="batchRunning ? 'x' : 'grid'" /></template>
          {{ batchRunning ? t('admin.accounts.stopBatchTest') : t('admin.accounts.testAllModels') }}
        </PButton>
        <PButton variant="primary" :disabled="!canStartTest" :loading="status === 'connecting'" @click="startTest">
          <template #leading><PIcon :name="status === 'idle' ? 'play' : 'refresh'" /></template>
          {{ status === 'connecting' ? t('admin.accounts.testing') : status === 'idle' ? t('admin.accounts.startTest') : t('admin.accounts.retry') }}
        </PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  PButton, PCodeBlock, PDialog, PFormField, PIcon, PIconButton, PInlineAlert,
  PProgress, PSelect, PSpinner, PStatusBadge, PTextarea
} from '@/components/passion'
import { useClipboard } from '@/composables/useClipboard'
import { buildApiUrl } from '@/api/client'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import { adminAPI } from '@/api/admin'
import channelIdentityPrompt from './channel-identity-prompt.md?raw'
import type { Account, ClaudeModel } from '@/types'

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

interface OutputLine {
  text: string
  class: string
}

type BatchModelStatus = 'pending' | 'testing' | 'success' | 'failed' | 'cancelled'

interface BatchModelResult {
  modelId: string
  displayName: string
  status: BatchModelStatus
  error?: string
  reply?: string
  durationMs?: number
}

interface PreviewMedia {
  url: string
  mimeType?: string
}

const props = defineProps<{
  show: boolean
  account: Account | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const terminalRef = ref<InstanceType<typeof PCodeBlock> | null>(null)
const status = ref<'idle' | 'connecting' | 'success' | 'error'>('idle')
const outputLines = ref<OutputLine[]>([])
const streamingContent = ref('')
const errorMessage = ref('')
const availableModels = ref<ClaudeModel[]>([])
const selectedModelId = ref('')
const testPrompt = ref('')
const selectedTextPromptPreset = ref<'basic' | 'channel_identity'>('basic')
const loadingModels = ref(false)
let abortController: AbortController | null = null
const generatedImages = ref<PreviewMedia[]>([])
const generatedAudios = ref<PreviewMedia[]>([])
const generatedVideos = ref<PreviewMedia[]>([])
const previewImageUrl = ref('')
const testMode = ref<'default' | 'compact'>('default')
const grokTestMode = ref<'text' | 'image' | 'video' | 'search' | 'tts' | 'stt' | 'realtime'>('text')
const uploadImageDataURL = ref('')
const uploadImagePreview = ref('')
const uploadImageName = ref('')
const uploadAudioDataURL = ref('')
const uploadAudioName = ref('')
const imageFileInput = ref<HTMLInputElement | null>(null)
const audioFileInput = ref<HTMLInputElement | null>(null)
const batchResults = ref<BatchModelResult[]>([])
const batchRunning = ref(false)
const testBusy = computed(() => status.value === 'connecting' || batchRunning.value)
const testOutput = computed(() => {
  const parts = outputLines.value.map(line => line.text)
  if (streamingContent.value) parts.push(streamingContent.value)
  return parts.length ? parts.join('\n') : t(status.value === 'connecting'
    ? 'admin.accounts.connectingToApi' : 'admin.accounts.readyToTest')
})
let batchAbortController: AbortController | null = null
let batchRunToken = 0
const isOpenAIAccount = computed(() => props.account?.platform === 'openai')
const isGrokAccount = computed(() => props.account?.platform === 'grok')
const openAITestModeOptions = computed(() => [
  { value: 'default', label: t('admin.accounts.openai.testModeDefault') },
  { value: 'compact', label: t('admin.accounts.openai.testModeCompact') }
])
const textPromptPresetOptions = computed(() => [
  { value: 'basic', label: t('admin.accounts.textPromptPresetBasic') },
  { value: 'channel_identity', label: t('admin.accounts.textPromptPresetChannelIdentity') }
])
const selectedTextPrompt = computed(() =>
  selectedTextPromptPreset.value === 'channel_identity' ? channelIdentityPrompt.trimEnd() : 'hi'
)
const selectedTextPromptLabel = computed(() =>
  textPromptPresetOptions.value.find((option) => option.value === selectedTextPromptPreset.value)?.label ||
  textPromptPresetOptions.value[0].label
)
const grokTestModeOptions = computed(() => [
  { value: 'text', label: t('admin.accounts.grok.testModeText') },
  { value: 'image', label: t('admin.accounts.grok.testModeImage') },
  { value: 'video', label: t('admin.accounts.grok.testModeVideo') },
  { value: 'search', label: t('admin.accounts.grok.testModeSearch') },
  { value: 'tts', label: t('admin.accounts.grok.testModeTTS') },
  { value: 'stt', label: t('admin.accounts.grok.testModeSTT') },
  { value: 'realtime', label: t('admin.accounts.grok.testModeRealtime') }
])
const prioritizedGeminiModels = ['gemini-3.1-flash-image', 'gemini-2.5-flash-image', 'gemini-3.5-flash', 'gemini-2.5-flash', 'gemini-2.5-pro', 'gemini-3-flash-preview', 'gemini-3-pro-preview', 'gemini-2.0-flash']
const isGrokImageModel = (id: string) => {
  const modelID = id.toLowerCase()
  return (
    modelID === 'grok-imagine' ||
    modelID === 'grok-imagine-edit' ||
    modelID.startsWith('grok-imagine-image')
  )
}
const isGrokVideoModel = (id: string) => {
  const modelID = id.toLowerCase()
  return modelID.startsWith('grok-imagine-video') || modelID.startsWith('grok-video')
}
const isGrokTextModel = (id: string) => !isGrokImageModel(id) && !isGrokVideoModel(id)

function testTargetModel(account: Account, modelId: string) {
  const mapping = account.credentials?.model_mapping as Record<string, unknown> | undefined
  if (!mapping) return modelId
  // Native Gemini tests use exact aliases only for API keys and service accounts.
  if (account.platform === 'gemini' && account.type !== 'apikey' && account.type !== 'service_account') return modelId
  const exact = mapping[modelId]
  if (typeof exact === 'string') return exact
  if (account.platform === 'gemini') return modelId
  const pattern = Object.keys(mapping)
    .filter(key => key.endsWith('*') && modelId.startsWith(key.slice(0, -1)))
    .sort((left, right) => right.length - left.length)[0]
  const target = mapping[pattern]
  return typeof target === 'string' ? target : modelId
}

function testKindForModel(modelId: string) {
  const account = props.account
  if (!account || account.platform === 'typesafe' || account.extra?.synthetic_ui_test === true) return 'probe'
  if (!modelId && showModelSelect.value) return 'probe'
  if (isGrokAccount.value) return grokTestMode.value
  if (isOpenAIAccount.value && testMode.value === 'compact') return 'compact'
  const target = testTargetModel(account, modelId).toLowerCase().replace(/^models\//, '')
  if (account.platform === 'openai' && target.startsWith('gpt-image-')) return 'image'
  if ((account.platform === 'gemini' || account.platform === 'antigravity') &&
      target.startsWith('gemini-') && target.includes('-image')) return 'image'
  return 'text'
}

const selectedTestKind = computed(() => testKindForModel(selectedModelId.value))
const supportsTextPromptPreset = computed(() => selectedTestKind.value === 'text')
const supportsImageTest = computed(() => selectedTestKind.value === 'image')
const supportsGrokVideoTest = computed(() => selectedTestKind.value === 'video')

// Model select only when the mode needs a model.
const showModelSelect = computed(() => {
  if (!isGrokAccount.value) return true
  return grokTestMode.value === 'text' || grokTestMode.value === 'image' || grokTestMode.value === 'video'
})

const modelOptionsForMode = computed(() => {
  if (!isGrokAccount.value) return availableModels.value
  if (grokTestMode.value === 'image') {
    return availableModels.value.filter((m) => isGrokImageModel(m.id))
  }
  if (grokTestMode.value === 'video') {
    return availableModels.value.filter((m) => isGrokVideoModel(m.id))
  }
  if (grokTestMode.value === 'text') {
    return availableModels.value.filter((m) => isGrokTextModel(m.id))
  }
  return []
})
const testModelOptions = computed(() => modelOptionsForMode.value.map(model => ({
  value: model.id,
  label: model.display_name || model.id
})))

const acceptsCustomPrompt = (kind: ReturnType<typeof testKindForModel>) =>
  kind === 'image' || kind === 'video' || kind === 'search' || kind === 'tts'

const supportsPromptInput = computed(() => acceptsCustomPrompt(selectedTestKind.value))

const supportsImageUpload = computed(
  () => isGrokAccount.value && (grokTestMode.value === 'image' || grokTestMode.value === 'video')
)
const supportsAudioUpload = computed(() => isGrokAccount.value && grokTestMode.value === 'stt')
const imageUploadLabel = computed(() =>
  grokTestMode.value === 'video'
    ? t('admin.accounts.grok.videoFirstFrameLabel')
    : t('admin.accounts.grok.imageUploadLabel')
)

const imageUploadHint = computed(() =>
  grokTestMode.value === 'video'
    ? t('admin.accounts.grok.videoFirstFrameHint')
    : t('admin.accounts.grok.imageUploadHint')
)

const readFileAsDataURL = (file: File): Promise<string> =>
  new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(new Error(t('admin.accounts.grok.fileReadFailed')))
    reader.readAsDataURL(file)
  })

const onImageFileChange = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    uploadImageDataURL.value = ''
    uploadImagePreview.value = ''
    uploadImageName.value = ''
    return
  }
  if (file.size > 6 * 1024 * 1024) {
    errorMessage.value = t('admin.accounts.grok.mediaTooLarge')
    status.value = 'error'
    input.value = ''
    return
  }
  try {
    const dataURL = await readFileAsDataURL(file)
    uploadImageDataURL.value = dataURL
    uploadImagePreview.value = dataURL
    uploadImageName.value = file.name
  } catch {
    uploadImageDataURL.value = ''
    uploadImagePreview.value = ''
    uploadImageName.value = ''
    errorMessage.value = t('admin.accounts.grok.fileReadFailed')
    status.value = 'error'
  }
}

const onAudioFileChange = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    uploadAudioDataURL.value = ''
    uploadAudioName.value = ''
    return
  }
  if (file.size > 6 * 1024 * 1024) {
    errorMessage.value = t('admin.accounts.grok.mediaTooLarge')
    status.value = 'error'
    input.value = ''
    return
  }
  try {
    uploadAudioDataURL.value = await readFileAsDataURL(file)
    uploadAudioName.value = file.name
  } catch {
    uploadAudioDataURL.value = ''
    uploadAudioName.value = ''
    errorMessage.value = t('admin.accounts.grok.fileReadFailed')
    status.value = 'error'
  }
}

const clearMediaUploads = () => {
  uploadImageDataURL.value = ''
  uploadImagePreview.value = ''
  uploadImageName.value = ''
  uploadAudioDataURL.value = ''
  uploadAudioName.value = ''
  if (imageFileInput.value) imageFileInput.value.value = ''
  if (audioFileInput.value) audioFileInput.value.value = ''
}

const promptInputLabel = computed(() => {
  if (supportsGrokVideoTest.value || grokTestMode.value === 'video') {
    return t('admin.accounts.videoPromptLabel')
  }
  if (supportsImageTest.value || grokTestMode.value === 'image') {
    return t('admin.accounts.imagePromptLabel')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchQueryLabel')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTextLabel')
  }
  return t('admin.accounts.imagePromptLabel')
})

const promptInputPlaceholder = computed(() => {
  if (grokTestMode.value === 'video') {
    return t('admin.accounts.videoPromptPlaceholder')
  }
  if (grokTestMode.value === 'image' || supportsImageTest.value) {
    return t('admin.accounts.imagePromptPlaceholder')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchQueryPlaceholder')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTextPlaceholder')
  }
  return ''
})

const promptInputHint = computed(() => {
  if (grokTestMode.value === 'video') {
    return t('admin.accounts.videoTestHint')
  }
  if (grokTestMode.value === 'image' || supportsImageTest.value) {
    return t('admin.accounts.imageTestHint')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchTestHint')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTestHint')
  }
  if (grokTestMode.value === 'stt') {
    return t('admin.accounts.grok.sttTestHint')
  }
  if (grokTestMode.value === 'realtime') {
    return t('admin.accounts.grok.realtimeTestHint')
  }
  return ''
})

const testModeSummary = computed(() => {
  const kind = selectedTestKind.value
  if (kind === 'text') {
    return t('admin.accounts.selectedTestPromptSummary', { prompt: selectedTextPromptLabel.value })
  }
  const summaryKeys = {
    video: 'admin.accounts.videoTestMode',
    image: 'admin.accounts.imageTestMode',
    search: 'admin.accounts.grok.searchTestMode',
    tts: 'admin.accounts.grok.ttsTestMode',
    stt: 'admin.accounts.grok.sttTestMode',
    realtime: 'admin.accounts.grok.realtimeTestMode',
    compact: 'admin.accounts.openai.testModeCompact',
    probe: 'admin.accounts.connectionProbe'
  } as const
  return t(summaryKeys[kind])
})

const canStartTest = computed(() => {
  if (status.value === 'connecting' || batchRunning.value) return false
  if (isGrokAccount.value) {
    if (
      grokTestMode.value === 'search' ||
      grokTestMode.value === 'tts' ||
      grokTestMode.value === 'stt' ||
      grokTestMode.value === 'realtime'
    ) {
      return true // standalone modes (prompt/model optional)
    }
    return Boolean(selectedModelId.value)
  }
  return Boolean(selectedModelId.value)
})

const canBatchTest = computed(
  () => showModelSelect.value && modelOptionsForMode.value.length > 1 && !testBusy.value
)

const batchSummary = computed(() => {
  const summary = {
    total: batchResults.value.length,
    success: 0,
    failed: 0,
    cancelled: 0
  }
  for (const result of batchResults.value) {
    if (result.status === 'success') summary.success += 1
    if (result.status === 'failed') summary.failed += 1
    if (result.status === 'cancelled') summary.cancelled += 1
  }
  return summary
})

const batchStatusLabel = (statusValue: BatchModelStatus) => {
  switch (statusValue) {
    case 'testing':
      return t('admin.accounts.batchTesting')
    case 'success':
      return t('admin.accounts.batchSuccess')
    case 'failed':
      return t('admin.accounts.batchFailed')
    case 'cancelled':
      return t('admin.accounts.batchCancelled')
    default:
      return t('admin.accounts.batchPending')
  }
}

const formatBatchDuration = (durationMs?: number) => {
  if (durationMs === undefined) return ''
  if (durationMs < 1000) return `${Math.max(0, Math.round(durationMs))} ms`
  return `${(durationMs / 1000).toFixed(2)} s`
}

const sortTestModels = (models: ClaudeModel[]) => {
  const priorityMap = new Map(prioritizedGeminiModels.map((id, index) => [id, index]))

  return [...models].sort((a, b) => {
    const aPriority = priorityMap.get(a.id) ?? Number.MAX_SAFE_INTEGER
    const bPriority = priorityMap.get(b.id) ?? Number.MAX_SAFE_INTEGER
    if (aPriority !== bPriority) return aPriority - bPriority
    return 0
  })
}

// Load available models when modal opens
const applyDefaultPromptForMode = () => {
  if (!supportsPromptInput.value) return
  if (testPrompt.value.trim()) return
  if (grokTestMode.value === 'video') {
    testPrompt.value = t('admin.accounts.videoPromptDefault')
  } else if (grokTestMode.value === 'image' || supportsImageTest.value) {
    testPrompt.value = t('admin.accounts.imagePromptDefault')
  } else if (grokTestMode.value === 'search') {
    testPrompt.value = t('admin.accounts.grok.searchQueryDefault')
  } else if (grokTestMode.value === 'tts') {
    testPrompt.value = t('admin.accounts.grok.ttsTextDefault')
  }
}

const pickDefaultModelForMode = () => {
  const opts = modelOptionsForMode.value
  if (!opts.length) {
    selectedModelId.value = ''
    return
  }
  if (opts.some((m) => m.id === selectedModelId.value)) return
  if (grokTestMode.value === 'text') {
    const preferred =
      opts.find((m) => m.id.includes('grok-4.5')) ||
      opts.find((m) => m.id === 'grok') ||
      opts[0]
    selectedModelId.value = preferred.id
    return
  }
  selectedModelId.value = opts[0].id
}

watch(
  () => props.show,
  async (newVal) => {
    if (newVal && props.account) {
      testPrompt.value = ''
      selectedTextPromptPreset.value = 'basic'
      testMode.value = 'default'
      grokTestMode.value = 'text'
      resetState()
      await loadAvailableModels()
      if (isGrokAccount.value) {
        pickDefaultModelForMode()
        applyDefaultPromptForMode()
      }
    } else {
      abortStream()
    }
  },
  { immediate: true }
)

watch(grokTestMode, () => {
  if (!isGrokAccount.value) return
  testPrompt.value = ''
  clearMediaUploads()
  pickDefaultModelForMode()
  applyDefaultPromptForMode()
})

async function loadAvailableModels() {
  if (!props.account) return

  loadingModels.value = true
  selectedModelId.value = '' // Reset selection before loading
  try {
    const models = await adminAPI.accounts.getAvailableModels(props.account.id)
    availableModels.value = props.account.platform === 'gemini' || props.account.platform === 'antigravity'
      ? sortTestModels(models)
      : models
    // Default selection by platform
    if (availableModels.value.length > 0) {
      if (props.account.platform === 'gemini') {
        selectedModelId.value = availableModels.value[0].id
      } else {
        // Try to select Sonnet as default, otherwise use first model
        const sonnetModel = availableModels.value.find((m) => m.id.includes('sonnet'))
        selectedModelId.value = sonnetModel?.id || availableModels.value[0].id
      }
    }
  } catch (error) {
    console.error('Failed to load available models:', error)
    // Fallback to empty list
    availableModels.value = []
    selectedModelId.value = ''
  } finally {
    loadingModels.value = false
  }
}

function resetState() {
  cancelBatchTest(false)
  status.value = 'idle'
  outputLines.value = []
  streamingContent.value = ''
  errorMessage.value = ''
  generatedImages.value = []
  generatedAudios.value = []
  generatedVideos.value = []
  previewImageUrl.value = ''
  batchResults.value = []
}

const handleClose = () => {
  abortStream()
  emit('close')
}

function abortStream() {
  if (abortController) {
    abortController.abort()
    abortController = null
  }
  cancelBatchTest(true)
}

function cancelBatchTest(markCancelled: boolean) {
  batchRunToken += 1
  if (batchAbortController) {
    batchAbortController.abort()
    batchAbortController = null
  }
  if (markCancelled) {
    for (const result of batchResults.value) {
      if (result.status === 'pending' || result.status === 'testing') {
        result.status = 'cancelled'
      }
    }
  }
  batchRunning.value = false
}

function stopBatchTest() {
  cancelBatchTest(true)
}

const addLine = (text: string, className: string = 'text-gray-300') => {
  outputLines.value.push({ text, class: className })
  scrollToBottom()
}

const scrollToBottom = async () => {
  await nextTick()
  terminalRef.value?.scrollToEnd()
}

interface AccountTestRequestBody {
  model_id: string
  prompt: string
  mode?: string
  image_data_url?: string
  audio_data_url?: string
}

interface BatchRunOutcome {
  success: boolean
  reply?: string
  error?: string
}

const buildTestRequestBody = (modelId: string): AccountTestRequestBody => {
  const kind = testKindForModel(modelId)
  let prompt = ''
  if (kind === 'text') prompt = selectedTextPrompt.value
  if (acceptsCustomPrompt(kind)) prompt = testPrompt.value.trim()
  const requestBody: AccountTestRequestBody = {
    model_id: showModelSelect.value ? modelId : '',
    prompt
  }
  if (isOpenAIAccount.value) {
    requestBody.mode = testMode.value
  }
  if (isGrokAccount.value) {
    requestBody.mode = grokTestMode.value
    if (
      grokTestMode.value === 'search' ||
      grokTestMode.value === 'tts' ||
      grokTestMode.value === 'stt' ||
      grokTestMode.value === 'realtime'
    ) {
      requestBody.model_id = ''
    }
    if (uploadImageDataURL.value && (grokTestMode.value === 'image' || grokTestMode.value === 'video')) {
      requestBody.image_data_url = uploadImageDataURL.value
    }
    if (uploadAudioDataURL.value && grokTestMode.value === 'stt') {
      requestBody.audio_data_url = uploadAudioDataURL.value
    }
  }
  return requestBody
}

const readSSEEvents = async (
  response: Response,
  onEvent: (event: { type: string; text?: string; success?: boolean; error?: string }) => void
) => {
  const reader = response.body?.getReader()
  if (!reader) {
    throw new Error(t('admin.accounts.batchNoResponseBody'))
  }

  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { done, value } = await reader.read()
    if (done) break

    buffer += decoder.decode(value, { stream: true })
    const lines = buffer.split('\n')
    buffer = lines.pop() || ''
    for (const line of lines) {
      if (!line.startsWith('data: ')) continue
      const jsonStr = line.slice(6).trim()
      if (!jsonStr) continue
      try {
        onEvent(JSON.parse(jsonStr))
      } catch {
        throw new Error(t('admin.accounts.batchInvalidResponse'))
      }
    }
  }
}

const runBatchModel = async (modelId: string, signal: AbortSignal): Promise<BatchRunOutcome> => {
  if (!props.account) return { success: false, error: t('common.unknownError') }

  const response = await fetch(buildApiUrl(`/admin/accounts/${props.account.id}/test`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
      'Content-Type': 'application/json',
      [ADMIN_UI_REQUEST_HEADER]: '1'
    },
    body: JSON.stringify(buildTestRequestBody(modelId)),
    signal
  })

  if (!response.ok) {
    return { success: false, error: `HTTP error! status: ${response.status}` }
  }

  const collectReply = selectedTextPromptPreset.value === 'channel_identity' && testKindForModel(modelId) === 'text'
  let reply = ''
  let outcome: BatchRunOutcome = { success: false, error: t('admin.accounts.batchNoCompletion') }
  await readSSEEvents(response, (event) => {
    if (collectReply && event.type === 'content' && typeof event.text === 'string') {
      reply += event.text
    } else if (collectReply && event.type === 'status' && typeof event.text === 'string' && event.text) {
      reply = `${reply.trimEnd()}${reply ? '\n\n' : ''}[${event.text}]\n`
    } else if (event.type === 'error') {
      outcome = { success: false, error: event.error || t('admin.accounts.testFailed') }
    } else if (event.type === 'test_complete') {
      outcome = event.success
        ? { success: true }
        : { success: false, error: event.error || t('admin.accounts.testFailed') }
    }
  })
  return { ...outcome, reply }
}

const runBatchResult = async (
  result: BatchModelResult,
  signal: AbortSignal,
  runToken: number
) => {
  if (runToken !== batchRunToken || signal.aborted) return

  result.status = 'testing'
  const startedAt = Date.now()
  try {
    const outcome = await runBatchModel(result.modelId, signal)
    if (runToken !== batchRunToken || signal.aborted) return
    result.status = outcome.success ? 'success' : 'failed'
    result.error = outcome.error
    result.reply = outcome.reply
  } catch (error: unknown) {
    if (runToken !== batchRunToken || signal.aborted) return
    result.status = 'failed'
    result.error = error instanceof Error ? error.message : t('common.unknownError')
  } finally {
    if (result.status === 'success' || result.status === 'failed') {
      result.durationMs = Date.now() - startedAt
    }
  }
}

const startBatchTest = async () => {
  if (!props.account || !canBatchTest.value) return

  resetState()
  const models = modelOptionsForMode.value.map((model) => ({
    modelId: model.id,
    displayName: model.display_name || model.id,
    status: 'pending' as const
  }))
  if (models.length < 2) return

  batchResults.value = models
  batchRunning.value = true
  const runToken = ++batchRunToken
  const controller = new AbortController()
  batchAbortController = controller

  try {
    await Promise.all(
      batchResults.value.map((result) => runBatchResult(result, controller.signal, runToken))
    )
  } finally {
    if (runToken === batchRunToken) {
      batchRunning.value = false
      batchAbortController = null
    }
  }
}

const startTest = async () => {
  if (!props.account || !canStartTest.value) return

  resetState()
  status.value = 'connecting'
  addLine(t('admin.accounts.startingTestForAccount', { name: props.account.name }), 'text-blue-400')
  addLine(t('admin.accounts.testAccountTypeLabel', { type: props.account.type }), 'text-gray-400')
  if (isGrokAccount.value) {
    const modeLabel =
      grokTestModeOptions.value.find((o) => o.value === grokTestMode.value)?.label || grokTestMode.value
    addLine(t('admin.accounts.grok.selectedTestMode', { mode: modeLabel }), 'text-gray-400')
  }
  addLine('', 'text-gray-300')

  abortStream()

  abortController = new AbortController()

  try {
    const requestBody = buildTestRequestBody(selectedModelId.value)

    // Use the configured API base; EventSource does not support POST.
    const url = buildApiUrl(`/admin/accounts/${props.account.id}/test`)

    // Use fetch with streaming for SSE since EventSource doesn't support POST
    const response = await fetch(url, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
        'Content-Type': 'application/json',
        [ADMIN_UI_REQUEST_HEADER]: '1'
      },
      body: JSON.stringify(requestBody),
      signal: abortController.signal
    })

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }

    const reader = response.body?.getReader()
    if (!reader) {
      throw new Error(t('admin.accounts.grok.noResponseBody'))
    }

    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (done) break

      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const jsonStr = line.slice(6).trim()
          if (jsonStr) {
            try {
              const event = JSON.parse(jsonStr)
              handleEvent(event)
            } catch (e) {
              console.error('Failed to parse SSE event:', e)
            }
          }
        }
      }
    }
  } catch (error: unknown) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      status.value = 'idle'
      return
    }
    status.value = 'error'
    const msg = error instanceof Error ? error.message : t('common.unknownError')
    errorMessage.value = msg
    addLine(t('admin.accounts.errorPrefix', { message: msg }), 'text-red-400')
  }
}

const sendingTestMessage = computed(() => {
  const kind = selectedTestKind.value
  if (kind === 'text') {
    return t('admin.accounts.sendingSelectedTestMessage', { prompt: selectedTextPromptLabel.value })
  }
  const messages = {
    video: 'admin.accounts.sendingVideoRequest',
    image: 'admin.accounts.sendingImageRequest',
    search: 'admin.accounts.grok.sendingSearchRequest',
    tts: 'admin.accounts.grok.sendingTTSRequest',
    stt: 'admin.accounts.grok.sendingSTTRequest',
    realtime: 'admin.accounts.grok.sendingRealtimeRequest',
    compact: 'admin.accounts.openai.testModeCompact',
    probe: 'admin.accounts.connectionProbe'
  } as const
  return t(messages[kind])
})

const handleEvent = (event: {
  type: string
  text?: string
  model?: string
  success?: boolean
  error?: string
  image_url?: string
  audio_url?: string
  video_url?: string
  mime_type?: string
}) => {
  switch (event.type) {
    case 'test_start':
      addLine(t('admin.accounts.connectedToApi'), 'text-green-400')
      if (event.model) {
        addLine(t('admin.accounts.usingModel', { model: event.model }), 'text-cyan-400')
      }
      addLine(sendingTestMessage.value, 'text-gray-400')
      addLine('', 'text-gray-300')
      addLine(t('admin.accounts.response'), 'text-yellow-400')
      break

    case 'content':
      if (event.text) {
        streamingContent.value += event.text
        scrollToBottom()
      }
      break

    case 'image':
      if (event.image_url) {
        generatedImages.value.push({
          url: event.image_url,
          mimeType: event.mime_type
        })
        addLine(t('admin.accounts.imageReceived', { count: generatedImages.value.length }), 'text-purple-300')
      }
      break

    case 'audio':
      if (event.audio_url) {
        generatedAudios.value.push({
          url: event.audio_url,
          mimeType: event.mime_type
        })
        addLine(t('admin.accounts.audioReceived', { count: generatedAudios.value.length }), 'text-purple-300')
      }
      break

    case 'video':
      if (event.video_url) {
        generatedVideos.value.push({
          url: event.video_url,
          mimeType: event.mime_type
        })
        addLine(t('admin.accounts.videoReceived', { count: generatedVideos.value.length }), 'text-purple-300')
      }
      break

    case 'status':
      if (event.text) {
        addLine(event.text, 'text-cyan-300')
      }
      break

    case 'test_complete':
      // Move streaming content to output lines
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      if (event.success) {
        status.value = 'success'
      } else {
        status.value = 'error'
        errorMessage.value = event.error || t('admin.accounts.testFailed')
      }
      break

    case 'error':
      status.value = 'error'
      errorMessage.value = event.error || t('common.unknownError')
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      break
  }
}

const copyOutput = () => {
  copyToClipboard(testOutput.value, t('admin.accounts.outputCopied'))
}
</script>

<style scoped>
.account-test { min-inline-size: 0; color: var(--p-color-text); }
.account-test-identity { display: flex; align-items: center; gap: var(--p-space-12); padding-block-end: var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); }
.account-test-identity > .p-icon { flex: none; color: var(--p-color-text-secondary); }
.account-test-identity > div { display: grid; flex: 1; min-inline-size: 0; gap: var(--p-space-4); }
.account-test-identity strong { font: var(--p-type-label); overflow-wrap: anywhere; }
.account-test-identity span { font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.account-test-upload, .account-test-media, .account-test-batch { display: grid; min-inline-size: 0; gap: var(--p-space-12); }
.account-test-upload > strong, .account-test-media > strong { font: var(--p-type-label); }
.account-test-file { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.account-test-file > span { min-inline-size: 0; font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.account-test-upload-preview { display: block; inline-size: min(100%, 160px); aspect-ratio: 1; object-fit: contain; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
.account-test-output { position: relative; min-inline-size: 0; }
.account-test-output :deep(.p-code-block > header) { padding-inline-end: var(--p-space-48); }
.batch-test-copy { position: absolute; inset-block-start: 0; inset-inline-end: var(--p-space-4); }
.account-test-connecting, .batch-test-summary { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.batch-test-summary strong { margin-inline-end: auto; font: var(--p-type-label); color: var(--p-color-text); }
.batch-test-result { display: grid; min-inline-size: 0; gap: var(--p-space-8); padding-block: var(--p-space-12); }
.batch-test-result + .batch-test-result { border-block-start: 1px solid var(--p-color-border-subtle); }
.batch-test-result > header { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.batch-test-result > header strong { flex: 1 1 160px; min-inline-size: 0; font: var(--p-type-label); overflow-wrap: anywhere; }
.batch-test-result > header > span:last-child { font: var(--p-type-caption); color: var(--p-color-text-secondary); font-variant-numeric: tabular-nums; }
.batch-test-result details { min-inline-size: 0; font: var(--p-type-caption); }
.batch-test-result summary { display: list-item; align-content: center; min-block-size: var(--p-size-touch-target); cursor: pointer; color: var(--p-color-text-secondary); }
.batch-test-result summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.batch-test-result details > div { max-block-size: 200px; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; padding: var(--p-space-12); background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); }
.batch-test-error { min-inline-size: 0; max-block-size: 160px; overflow: auto; overflow-wrap: anywhere; }
.account-test-images { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
.account-test-image { display: grid; min-inline-size: 0; padding: 0; overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); text-align: start; cursor: pointer; }
.account-test-image:hover { border-color: var(--p-color-border-control); }
.account-test-image:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.account-test-image img { inline-size: 100%; aspect-ratio: 1; object-fit: contain; }
.account-test-image > span { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); min-block-size: var(--p-size-touch-target); padding-inline: var(--p-space-12); font: var(--p-type-caption); }
.account-test-audio, .account-test-video { display: grid; min-inline-size: 0; gap: var(--p-space-8); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.account-test-audio audio, .account-test-video video { display: block; inline-size: 100%; max-inline-size: 100%; }
.account-test-video video { aspect-ratio: 16 / 9; object-fit: contain; background: var(--p-color-surface-muted); }
.account-test-lightbox { display: block; max-inline-size: 100%; max-block-size: 65dvh; margin-inline: auto; object-fit: contain; }
.account-test-context { display: flex; align-items: flex-start; gap: var(--p-space-8); padding-block-start: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.account-test-context > .p-icon { flex: none; }
.account-test-context span { min-inline-size: 0; overflow-wrap: anywhere; }
.batch-test-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: var(--p-space-8); inline-size: 100%; }
.batch-test-actions > :first-child { margin-inline-end: auto; }
@media (max-width: 479px) {
  .account-test-images { grid-template-columns: minmax(0, 1fr); }
  .batch-test-actions > .p-button { flex: 1 1 auto; }
}
</style>
