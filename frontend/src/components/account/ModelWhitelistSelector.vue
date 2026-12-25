<template>
  <section ref="root" class="account-model-selection" :aria-label="t('admin.accounts.modelWhitelist')">
    <div ref="trigger">
      <PButton class="model-picker-trigger" data-testid="model-picker-trigger"
        :aria-label="t('admin.accounts.modelWhitelist')" aria-haspopup="dialog"
        :aria-expanded="showDropdown" :aria-controls="showDropdown ? pickerId : undefined"
        @click="showDropdown ? dismissPicker() : show()" @keydown="openPicker">
        <span>{{ t('admin.accounts.modelCount', { count: modelValue.length }) }}</span>
        <PIcon :name="showDropdown ? 'chevronUp' : 'chevronDown'" />
      </PButton>
    </div>
    <div :id="pickerId" ref="panel" class="p-options model-picker-panel" popover="manual"
      role="dialog" :aria-label="t('admin.accounts.modelWhitelist')" :data-open="showDropdown" @keydown="onPickerKey">
      <div class="model-picker-search">
        <PSearchInput ref="search" v-model="searchQuery" :label="t('admin.accounts.searchModels')"
          :placeholder="t('admin.accounts.searchModels')" :clear-label="t('common.clear')" />
        <PIconButton icon="x" :label="t('common.close')" @click="dismissPicker" />
      </div>
      <div class="model-picker-results" role="group" :aria-label="t('admin.accounts.modelWhitelist')">
        <div v-for="model in filteredModels" :key="model.value" data-testid="model-option" class="model-picker-option">
          <ModelIcon :model="model.value" size="18px" />
          <PCheckbox :model-value="modelValue.includes(model.value)" :label="model.value"
            data-testid="select-model" @update:model-value="toggleModel(model.value)" />
          <PIconButton data-testid="copy-model-id" icon="copy" :label="`${t('common.copy')} ${model.value}`"
            @click="copyModelId(model.value)" />
        </div>
        <p v-if="filteredModels.length === 0" role="status" class="model-picker-empty p-help">
          {{ t('admin.accounts.noMatchingModels') }}
        </p>
      </div>
    </div>
    <ul v-if="modelValue.length" class="model-selected-list" :aria-label="t('admin.accounts.selectedModels', { count: modelValue.length })">
      <li v-for="(model, index) in modelValue" :key="model">
        <ModelIcon :model="model" size="16px" />
        <code>{{ model }}</code>
        <PIconButton icon="x" :label="`${t('common.remove')} ${model}`" data-selected-remove @click="removeSelected(model, index)" />
      </li>
    </ul>
    <div class="model-selection-actions">
      <PButton @click="fillRelated">{{ t('admin.accounts.fillRelatedModels') }}</PButton>
      <PButton v-if="canSyncUpstream && showSyncButton" data-testid="sync-upstream-models"
        :loading="isSyncingUpstream" @click="syncUpstreamModels">
        {{ isSyncingUpstream ? t('admin.accounts.syncUpstreamModelsLoading') : t('admin.accounts.syncUpstreamModels') }}
      </PButton>
      <PButton variant="ghost" @click="clearAll">{{ t('admin.accounts.clearAllModels') }}</PButton>
    </div>
    <PFormField :label="t('admin.accounts.customModelName')" v-slot="field">
      <div class="model-custom-field">
        <PInput :id="field.controlId" v-model="customModel" class="model-custom-input" type="text"
          :placeholder="t('admin.accounts.enterCustomModelName')" @keydown.enter.prevent="handleEnter"
          @compositionstart="isComposing = true" @compositionend="isComposing = false" />
        <PButton @click="addCustom">{{ t('admin.accounts.addModel') }}</PButton>
      </div>
    </PFormField>
  </section>
</template>

<script setup lang="ts">
import { ref, computed, watch, onUnmounted, nextTick, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { accountsAPI } from '@/api/admin/accounts'
import type { SyncUpstreamPreviewParams } from '@/api/admin/accounts'
import { useClipboard } from '@/composables/useClipboard'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { PButton, PCheckbox, PFormField, PIcon, PIconButton, PInput, PSearchInput } from '@/components/passion'
import { useOptionPopup } from '@/components/passion/controls/useOptionPopup'
import { allModels, getModelsByPlatform } from '@/composables/useModelWhitelist'
import { supportsUpstreamModelSync } from '@/constants/platformCatalog'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  modelValue: string[]
  modelMappings?: { from: string; to: string }[]
  platform?: string
  platforms?: string[]
  accountId?: number
  syncCredentials?: {
    platform: string
    type: string
    base_url?: string
    api_key: string
  }
  showSyncButton?: boolean
}>(), { showSyncButton: true })

const emit = defineEmits<{
  'update:modelValue': [value: string[]]
  'upstream-synced': []
  'upstream-sync-finished': []
}>()

const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const root = ref<HTMLElement>()
const search = ref<InstanceType<typeof PSearchInput>>()
const pickerId = useId()
const { trigger, panel, open: showDropdown, show, close, position } = useOptionPopup({ closeOnWidthChange: true })
const searchQuery = ref('')
const customModel = ref('')
const isComposing = ref(false)
const isSyncingUpstream = ref(false)
let upstreamSyncVersion = 0

watch(
  () => props.accountId,
  () => {
    upstreamSyncVersion += 1
    isSyncingUpstream.value = false
    close()
  }
)

onUnmounted(() => {
  upstreamSyncVersion += 1
})

const normalizedPlatforms = computed(() => {
  const rawPlatforms =
    props.platforms && props.platforms.length > 0
      ? props.platforms
      : props.platform
        ? [props.platform]
        : []

  return Array.from(
    new Set(
      rawPlatforms
        .map(platform => platform?.trim())
        .filter((platform): platform is string => Boolean(platform))
    )
  )
})

const canSyncUpstream = computed(() => {
  if (props.accountId) {
    if (normalizedPlatforms.value.length === 0) return true
    return normalizedPlatforms.value.some(supportsUpstreamModelSync)
  }
  if (props.syncCredentials) {
    return supportsUpstreamModelSync(props.syncCredentials.platform)
  }
  return false
})

const availableOptions = computed(() => {
  if (normalizedPlatforms.value.length === 0) {
    return allModels
  }

  const allowedModels = new Set<string>()
  for (const platform of normalizedPlatforms.value) {
    for (const model of getModelsByPlatform(platform)) {
      allowedModels.add(model)
    }
  }

  return allModels.filter(model => allowedModels.has(model.value))
})

const filteredModels = computed(() => {
  const query = searchQuery.value.toLowerCase().trim()
  if (!query) return availableOptions.value
  return availableOptions.value.filter(
    m => m.value.toLowerCase().includes(query) || m.label.toLowerCase().includes(query)
  )
})

function focusTrigger() { trigger.value?.querySelector<HTMLButtonElement>('button')?.focus({ preventScroll: true }) }
function dismissPicker() { close(); focusTrigger() }
function openPicker(event: KeyboardEvent) {
  if (event.key !== 'ArrowDown' || event.isComposing || event.keyCode === 229 || event.altKey || event.ctrlKey || event.metaKey) return
  event.preventDefault()
  show()
  void nextTick(() => search.value?.focus())
}
watch(showDropdown, async shown => {
  if (!shown) { searchQuery.value = ''; return }
  await nextTick()
  if (showDropdown.value) search.value?.focus()
})
watch(filteredModels, position, { flush: 'post' })

function onPickerKey(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229 || event.altKey || event.ctrlKey || event.metaKey) return
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    return dismissPicker()
  }
  const target = event.target as HTMLElement
  const rows = Array.from(panel.value?.querySelectorAll<HTMLElement>('[data-testid="model-option"]') ?? [])
  if (!rows.length) return
  const current = rows.findIndex(row => row.contains(target))
  if (current < 0 && event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  const isCopy = target.tagName === 'BUTTON'
  let index = current
  let copy = isCopy
  if (event.key === 'ArrowDown') index = (current + 1) % rows.length
  else if (event.key === 'ArrowUp') index = (current <= 0 ? rows.length : current) - 1
  else if (event.key === 'Home') index = 0
  else if (event.key === 'End') index = rows.length - 1
  else if (event.key === 'ArrowLeft') copy = false
  else if (event.key === 'ArrowRight') copy = true
  else if (event.key === 'Enter' && target instanceof HTMLInputElement && target.type === 'checkbox') {
    event.preventDefault()
    if (!event.repeat) target.click()
    return
  } else return
  event.preventDefault()
  const control = rows[index]?.querySelector<HTMLElement>(copy && current >= 0 ? 'button' : 'input')
  control?.focus({ preventScroll: true })
  control?.scrollIntoView?.({ block: 'nearest' })
}

async function removeSelected(model: string, index: number) {
  removeModel(model)
  await nextTick()
  const buttons = root.value?.querySelectorAll<HTMLButtonElement>('[data-selected-remove]')
  const next = buttons?.[Math.min(index, buttons.length - 1)]
  if (next) next.focus({ preventScroll: true })
  else focusTrigger()
}

const removeModel = (model: string) => {
  emit('update:modelValue', props.modelValue.filter(m => m !== model))
}

const toggleModel = (model: string) => {
  if (props.modelValue.includes(model)) {
    removeModel(model)
  } else {
    emit('update:modelValue', [...props.modelValue, model])
  }
}

const copyModelId = async (model: string) => {
  await copyToClipboard(model)
}

const addCustom = () => {
  const model = customModel.value.trim()
  if (!model) return
  if (model.includes('*')) {
    appStore.showInfo(t('admin.accounts.modelWildcardNotSupported'))
    return
  }
  if (props.modelValue.includes(model)) {
    appStore.showInfo(t('admin.accounts.modelExists'))
    return
  }
  const conflict = props.modelMappings?.find(mapping => mapping.from.trim() === model && mapping.to.trim() && mapping.to.trim() !== model)
  if (conflict) {
    appStore.showInfo(t('admin.accounts.modelMappingConflict', { from: model, to: conflict.to.trim() }))
    return
  }
  emit('update:modelValue', [...props.modelValue, model])
  customModel.value = ''
}

const handleEnter = () => {
  if (!isComposing.value) addCustom()
}

const fillRelated = () => {
  const newModels = [...props.modelValue]
  for (const platform of normalizedPlatforms.value) {
    for (const model of getModelsByPlatform(platform)) {
      if (!newModels.includes(model)) {
        newModels.push(model)
      }
    }
  }
  emit('update:modelValue', newModels)
}

const syncUpstreamModels = async () => {
  if (isSyncingUpstream.value || !canSyncUpstream.value) return

  const syncVersion = upstreamSyncVersion
  const accountId = props.accountId
  const previewCredentials = props.syncCredentials
  const isCurrentSync = () => syncVersion === upstreamSyncVersion
  isSyncingUpstream.value = true
  try {
    let result
    if (accountId) {
      result = await accountsAPI.syncUpstreamModels(accountId)
    } else if (previewCredentials) {
      result = await accountsAPI.syncUpstreamModelsPreview(previewCredentials as SyncUpstreamPreviewParams)
    } else {
      return
    }
    if (!isCurrentSync()) return

    if (result.discovery_source === 'configured_fallback') {
      appStore.showWarning(t('admin.accounts.grokModelDiagnostics.configuredFallback'))
      return
    }

    const upstreamModels = result.models.map(model => model.trim()).filter(Boolean)
    if (upstreamModels.length === 0) {
      appStore.showInfo(t('admin.accounts.syncUpstreamModelsEmpty'))
      return
    }

    if (!accountId) {
      emit('upstream-synced')
    }

    const newModels = [...props.modelValue]
    let addedCount = 0
    for (const model of upstreamModels) {
      if (!newModels.includes(model)) {
        newModels.push(model)
        addedCount += 1
      }
    }

    emit('update:modelValue', newModels)
    const warnings = result.warnings ?? []
    const hasPartialMetadata = warnings.some(
      warning => warning.code === 'upstream_model_metadata_partial'
    )
    const hasIncompleteMetadata = warnings.some(
      warning => warning.code === 'upstream_model_metadata_incomplete'
    )
    if (hasIncompleteMetadata) {
      appStore.showWarning(t('admin.accounts.syncUpstreamModelsMetadataIncomplete'))
      return
    }
    if (addedCount > 0) {
      appStore.showSuccess(t('admin.accounts.syncUpstreamModelsSuccess', { count: addedCount, total: upstreamModels.length }))
    } else {
      appStore.showInfo(t('admin.accounts.syncUpstreamModelsNoChanges', { count: upstreamModels.length }))
    }
    if (hasPartialMetadata) {
      appStore.showWarning(t('admin.accounts.syncUpstreamModelsMetadataPartial'))
    }
  } catch (error) {
    if (!isCurrentSync()) return
    const message = extractApiErrorMessage(error, t('admin.accounts.syncUpstreamModelsFailed'))
    appStore.showError(t('admin.accounts.syncUpstreamModelsError', { message }))
  } finally {
    if (isCurrentSync()) {
      isSyncingUpstream.value = false
      if (accountId) {
        emit('upstream-sync-finished')
      }
    }
  }
}

defineExpose({ syncUpstreamModels, isSyncingUpstream })

const clearAll = () => {
  emit('update:modelValue', [])
}

</script>

<style scoped>
.account-model-selection { display: grid; min-width: 0; gap: var(--p-space-12); margin-block-end: var(--p-space-12); color: var(--p-color-text); font: var(--p-type-body); }
.model-picker-trigger { width: 100%; color: var(--p-color-text); }
.model-picker-trigger[aria-expanded='true'] { color: var(--p-color-text); border-color: var(--p-color-input-focus); }
.model-picker-trigger :deep(.p-button-content) { width: 100%; justify-content: space-between; }
.model-picker-panel { flex-direction: column; overflow: hidden; }
.model-picker-panel[data-open='true'] { display: flex; }
.model-picker-search { display: flex; flex: none; align-items: center; gap: var(--p-space-4); padding-block-end: var(--p-space-4); }
.model-picker-search > :first-child { flex: 1; min-width: 0; }
.model-picker-results { min-height: 0; overflow-y: auto; overscroll-behavior: contain; }
.model-picker-option { display: flex; align-items: center; gap: var(--p-space-8); min-width: 0; padding-inline: var(--p-space-8) 0; border-radius: var(--p-radius-small); }
.model-picker-option:hover, .model-picker-option:focus-within { background: var(--p-color-hover); }
.model-picker-option > :first-child { flex: none; }
.model-picker-option :deep(.p-check) { flex: 1; min-width: 0; min-height: 44px; justify-content: start; padding-block: var(--p-space-8); font-family: var(--p-font-mono); }
.model-picker-option :deep(.p-check input) { flex: none; }
.model-picker-option :deep(.p-check span) { min-width: 0; overflow-wrap: anywhere; }
.model-picker-option :deep(.p-icon-button), .model-picker-search :deep(.p-icon-button) { width: 44px; height: 44px; flex: none; }
.model-picker-empty { padding: var(--p-space-12); overflow-wrap: anywhere; }
.model-selected-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: var(--p-space-16); max-height: 208px; overflow: auto; overscroll-behavior: contain; }
.model-selected-list li { display: flex; align-items: center; gap: var(--p-space-8); min-width: 0; border-block-end: 1px solid var(--p-color-border-subtle); }
.model-selected-list li > :first-child { flex: none; }
.model-selected-list code { flex: 1; min-width: 0; padding-block: var(--p-space-8); font-family: var(--p-font-mono); overflow-wrap: anywhere; }
.model-selected-list :deep(.p-icon-button) { flex: none; width: 44px; height: 44px; }
.model-selection-actions { display: flex; flex-wrap: wrap; gap: var(--p-space-8); }
.model-custom-field { display: flex; align-items: start; gap: var(--p-space-8); min-width: 0; }
.model-custom-field > :first-child { min-width: 0; flex: 1; }
.model-custom-field > :last-child { flex: none; }
.model-custom-field :deep(input) { font-family: var(--p-font-mono); }
@media (max-width: 639px) {
  .model-selected-list { grid-template-columns: minmax(0, 1fr); }
  .model-custom-field { flex-wrap: wrap; }
  .model-custom-field > :first-child { flex-basis: 160px; }
}
</style>
