<template>
  <BaseDialog
    :show="show"
    :title="t('admin.errorPassthrough.title')"
    width="extra-wide"
    :close-on-escape="!publicSaving"
    :show-close-button="!publicSaving"
    @close="handleClose"
  >
    <PTabs v-model="activeTab" :items="tabs" :label="t('admin.errorPassthrough.title')" activation="automatic" :lazy="false">
      <template #panel="{ value }">
        <PublicGatewayErrorRules v-if="value === 'public' && show"
          @dirty-change="publicDirty = $event" @saving-change="publicSaving = $event" />
        <div v-else-if="value === 'upstream'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="p-help min-w-0 flex-[1_1_18rem]">{{ t('admin.errorPassthrough.description') }}</p>
            <PButton variant="primary" @click="showCreateModal = true">
              <PIcon name="plus" size="small" />{{ t('admin.errorPassthrough.createRule') }}
            </PButton>
          </div>
          <div v-if="loading" class="flex justify-center py-8"><PSpinner :label="t('common.loading')" /></div>
          <PEmptyState v-else-if="!rules.length" icon="shield" :title="t('admin.errorPassthrough.noRules')"
            :description="t('admin.errorPassthrough.createFirstRule')" />
          <PDataTable v-else class="passthrough-table" density="compact" row-key="id" :rows="rules"
            :columns="columns" :caption="t('admin.errorPassthrough.upstreamTab')">
            <template #cell-priority="{ row }"><span class="tabular-nums">{{ row.priority }}</span></template>
            <template #cell-name="{ row }">
              <strong class="font-medium">{{ row.name }}</strong>
              <p v-if="row.description" class="p-help">{{ row.description }}</p>
            </template>
            <template #cell-conditions="{ row }">
              <div class="flex flex-wrap items-center gap-1">
                <PBadge v-for="code in row.error_codes.slice(0, 3)" :key="code">{{ code }}</PBadge>
                <span v-if="row.error_codes.length > 3" class="p-help">+{{ row.error_codes.length - 3 }}</span>
                <PBadge v-if="row.keywords.length" :title="row.keywords[0]">{{ row.keywords[0].slice(0, 10) }}{{ row.keywords[0].length > 10 ? '...' : '' }}</PBadge>
                <span v-if="row.keywords.length > 1" class="p-help">+{{ row.keywords.length - 1 }}</span>
              </div>
              <p class="p-help">{{ t('admin.errorPassthrough.matchMode.' + row.match_mode) }}</p>
            </template>
            <template #cell-platforms="{ row }">
              <span v-if="!row.platforms.length" class="p-help">{{ t('admin.errorPassthrough.allPlatforms') }}</span>
              <div v-else class="flex flex-wrap items-center gap-1">
                <PBadge v-for="platform in row.platforms.slice(0, 2)" :key="platform">{{ platform }}</PBadge>
                <span v-if="row.platforms.length > 2" class="p-help">+{{ row.platforms.length - 2 }}</span>
              </div>
            </template>
            <template #cell-behavior="{ row }">
              <p>{{ t('admin.errorPassthrough.code') }}: {{ row.passthrough_code ? t('admin.errorPassthrough.passthrough') : (row.response_code || '-') }}</p>
              <p>{{ t('admin.errorPassthrough.body') }}: {{ t(row.passthrough_body ? 'admin.errorPassthrough.passthrough' : 'admin.errorPassthrough.custom') }}</p>
              <PBadge v-if="row.skip_monitoring" tone="warning">{{ t('admin.errorPassthrough.skipMonitoring') }}</PBadge>
            </template>
            <template #cell-status="{ row }">
              <PSwitch :model-value="row.enabled" hide-label :label="t('admin.publicGatewayErrors.toggleRule', { name: row.name })"
                @update:model-value="toggleEnabled(row)" />
            </template>
            <template #row-actions="{ row }">
              <div class="flex justify-end gap-1">
                <PIconButton icon="edit" size="compact" :label="t('admin.publicGatewayErrors.editRuleName', { name: row.name })" @click="handleEdit(row)" />
                <PIconButton icon="trash" size="compact" :label="t('admin.publicGatewayErrors.deleteRuleName', { name: row.name })" @click="handleDelete(row)" />
              </div>
            </template>
          </PDataTable>
        </div>
      </template>
    </PTabs>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-end gap-3">
        <PBadge v-if="activeTab === 'upstream' && publicDirty" class="mr-auto" role="status" tone="warning">{{ t('admin.publicGatewayErrors.unsavedMapping') }}</PBadge>
        <PButton :disabled="publicSaving" data-testid="error-rules-close" @click="handleClose">{{ t('common.close') }}</PButton>
      </div>
    </template>

    <BaseDialog :show="showCreateModal || showEditModal" :z-index="60"
      :title="showEditModal ? t('admin.errorPassthrough.editRule') : t('admin.errorPassthrough.createRule')"
      width="wide" @close="closeFormModal">
      <form class="rule-editor space-y-4" @submit.prevent="handleSubmit">
        <div class="grid gap-3 sm:grid-cols-[minmax(0,1fr)_9rem]">
          <label><span class="input-label">{{ t('admin.errorPassthrough.form.name') }}</span>
            <PInput v-model="form.name" required :placeholder="t('admin.errorPassthrough.form.namePlaceholder')" />
          </label>
          <label><span class="input-label">{{ t('admin.errorPassthrough.form.priority') }}</span>
            <input v-model.number="form.priority" type="number" min="0" class="input" />
            <span class="p-help">{{ t('admin.errorPassthrough.form.priorityHint') }}</span>
          </label>
        </div>
        <label class="block"><span class="input-label">{{ t('admin.errorPassthrough.form.description') }}</span>
          <PInput :model-value="form.description ?? ''" :placeholder="t('admin.errorPassthrough.form.descriptionPlaceholder')"
            @update:model-value="form.description = $event" />
        </label>
        <section class="admin-form-section space-y-3">
          <h4>{{ t('admin.errorPassthrough.form.matchConditions') }}</h4>
          <div class="grid gap-3 sm:grid-cols-2">
            <label><span class="input-label">{{ t('admin.errorPassthrough.form.errorCodes') }}</span>
              <PInput v-model="errorCodesInput" :placeholder="t('admin.errorPassthrough.form.errorCodesPlaceholder')" />
              <span class="p-help">{{ t('admin.errorPassthrough.form.errorCodesHint') }}</span>
            </label>
            <label><span class="input-label">{{ t('admin.errorPassthrough.form.keywords') }}</span>
              <PTextarea v-model="keywordsInput" :rows="2" :placeholder="t('admin.errorPassthrough.form.keywordsPlaceholder')" />
              <span class="p-help">{{ t('admin.errorPassthrough.form.keywordsHint') }}</span>
            </label>
          </div>
          <fieldset>
            <legend class="input-label">{{ t('admin.errorPassthrough.form.matchMode') }}</legend>
            <label v-for="option in matchModeOptions" :key="option.value" class="rule-choice">
              <input v-model="form.match_mode" name="match-mode" type="radio" :value="option.value" />
              <span>{{ option.label }} <span class="p-help">{{ option.description }}</span></span>
            </label>
          </fieldset>
          <fieldset>
            <legend class="input-label">{{ t('admin.errorPassthrough.form.platforms') }}</legend>
            <div class="flex flex-wrap gap-x-4">
              <label v-for="platform in platformOptions" :key="platform.value" class="p-check">
                <input v-model="form.platforms" type="checkbox" :value="platform.value" />{{ platform.label }}
              </label>
            </div>
            <p class="p-help">{{ t('admin.errorPassthrough.form.platformsHint') }}</p>
          </fieldset>
        </section>
        <section class="admin-form-section space-y-3">
          <h4>{{ t('admin.errorPassthrough.form.responseBehavior') }}</h4>
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <PCheckbox v-model="form.passthrough_code" :label="t('admin.errorPassthrough.form.passthroughCode')" />
              <label v-if="!form.passthrough_code" class="block">
                <span class="input-label">{{ t('admin.errorPassthrough.form.responseCode') }}</span>
                <input v-model.number="form.response_code" type="number" min="100" max="599" class="input" placeholder="422" />
              </label>
            </div>
            <div>
              <PCheckbox v-model="form.passthrough_body" :label="t('admin.errorPassthrough.form.passthroughBody')" />
              <label v-if="!form.passthrough_body" class="block">
                <span class="input-label">{{ t('admin.errorPassthrough.form.customMessage') }}</span>
                <PInput :model-value="form.custom_message ?? ''" :placeholder="t('admin.errorPassthrough.form.customMessagePlaceholder')"
                  @update:model-value="form.custom_message = $event" />
              </label>
            </div>
          </div>
          <PCheckbox v-model="form.skip_monitoring" :label="t('admin.errorPassthrough.form.skipMonitoring')" />
          <p class="p-help">{{ t('admin.errorPassthrough.form.skipMonitoringHint') }}</p>
        </section>
        <PSwitch v-model="form.enabled" :label="t('admin.errorPassthrough.form.enabled')" />
      </form>
      <template #footer>
        <div class="flex flex-wrap justify-end gap-2">
          <PButton @click="closeFormModal">{{ t('common.cancel') }}</PButton>
          <PButton variant="primary" :loading="submitting" @click="handleSubmit">
            {{ showEditModal ? t('common.update') : t('common.create') }}
          </PButton>
        </div>
      </template>
    </BaseDialog>

    <!-- Delete Confirmation -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.errorPassthrough.deleteRule')"
      :message="t('admin.errorPassthrough.deleteConfirm', { name: deletingRule?.name })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />
    <ConfirmDialog
      :show="showDiscardDialog"
      :title="t('admin.publicGatewayErrors.discardTitle')"
      :message="t('admin.publicGatewayErrors.discardMessage')"
      :confirm-text="t('admin.publicGatewayErrors.discard')"
      :cancel-text="t('admin.publicGatewayErrors.keepEditing')"
      :danger="true"
      @confirm="discardAndClose"
      @cancel="showDiscardDialog = false"
    />
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import { adminAPI } from '@/api/admin'
import type { ErrorPassthroughRule } from '@/api/admin/errorPassthrough'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import {
  PBadge, PButton, PCheckbox, PDataTable, PEmptyState, PIcon, PIconButton,
  PInput, PSpinner, PSwitch, PTabs, PTextarea, type PDataTableColumn
} from '@/components/passion'
import PublicGatewayErrorRules from './PublicGatewayErrorRules.vue'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<'public' | 'upstream'>('public')
const publicDirty = ref(false)
const publicSaving = ref(false)
const showDiscardDialog = ref(false)

watch(() => props.show, show => {
  if (show) activeTab.value = 'public'
  else {
    publicDirty.value = false
    publicSaving.value = false
    showDiscardDialog.value = false
  }
})

const tabs = computed(() => [
  { value: 'public', label: t('admin.errorPassthrough.clientMappingTab') },
  { value: 'upstream', label: t('admin.errorPassthrough.upstreamTab') }
] as const)
const columns = computed<PDataTableColumn<ErrorPassthroughRule>[]>(() => [
  { key: 'priority', label: t('admin.errorPassthrough.columns.priority'), width: 80, mobileRole: 'summary' },
  { key: 'name', label: t('admin.errorPassthrough.columns.name'), mobileRole: 'identity' },
  { key: 'conditions', label: t('admin.errorPassthrough.columns.conditions'), mobileRole: 'summary' },
  { key: 'platforms', label: t('admin.errorPassthrough.columns.platforms'), mobileRole: 'summary' },
  { key: 'behavior', label: t('admin.errorPassthrough.columns.behavior'), mobileRole: 'summary' },
  { key: 'status', label: t('admin.errorPassthrough.columns.status'), width: 72, mobileRole: 'status' },
  { key: 'actions', label: t('admin.errorPassthrough.columns.actions'), width: 100, align: 'end', mobileRole: 'actions' }
])

function handleClose() {
  if (publicSaving.value) return
  if (publicDirty.value) showDiscardDialog.value = true
  else emit('close')
}

function discardAndClose() {
  showDiscardDialog.value = false
  emit('close')
}

const rules = ref<ErrorPassthroughRule[]>([])
const loading = ref(false)
const submitting = ref(false)
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteDialog = ref(false)
const editingRule = ref<ErrorPassthroughRule | null>(null)
const deletingRule = ref<ErrorPassthroughRule | null>(null)

// Form inputs for arrays
const errorCodesInput = ref('')
const keywordsInput = ref('')

const form = reactive({
  name: '',
  enabled: true,
  priority: 0,
  match_mode: 'any' as 'any' | 'all',
  platforms: [] as string[],
  passthrough_code: true,
  response_code: null as number | null,
  passthrough_body: true,
  custom_message: null as string | null,
  skip_monitoring: false,
  description: null as string | null
})

const matchModeOptions = computed(() => [
  { value: 'any', label: t('admin.errorPassthrough.matchMode.any'), description: t('admin.errorPassthrough.matchMode.anyHint') },
  { value: 'all', label: t('admin.errorPassthrough.matchMode.all'), description: t('admin.errorPassthrough.matchMode.allHint') }
])

const platformOptions = CONCRETE_PLATFORM_OPTIONS

// Load rules when dialog opens
watch(() => props.show, (newVal) => {
  if (newVal) {
    loadRules()
  }
}, { immediate: true })

async function loadRules() {
  loading.value = true
  try {
    rules.value = await adminAPI.errorPassthrough.list()
  } catch (error) {
    appStore.showError(t('admin.errorPassthrough.failedToLoad'))
    console.error('Error loading rules:', error)
  } finally {
    loading.value = false
  }
}

const resetForm = () => {
  form.name = ''
  form.enabled = true
  form.priority = 0
  form.match_mode = 'any'
  form.platforms = []
  form.passthrough_code = true
  form.response_code = null
  form.passthrough_body = true
  form.custom_message = null
  form.skip_monitoring = false
  form.description = null
  errorCodesInput.value = ''
  keywordsInput.value = ''
}

const closeFormModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingRule.value = null
  resetForm()
}

const handleEdit = (rule: ErrorPassthroughRule) => {
  editingRule.value = rule
  form.name = rule.name
  form.enabled = rule.enabled
  form.priority = rule.priority
  form.match_mode = rule.match_mode
  form.platforms = [...rule.platforms]
  form.passthrough_code = rule.passthrough_code
  form.response_code = rule.response_code
  form.passthrough_body = rule.passthrough_body
  form.custom_message = rule.custom_message
  form.skip_monitoring = rule.skip_monitoring
  form.description = rule.description
  errorCodesInput.value = rule.error_codes.join(', ')
  keywordsInput.value = rule.keywords.join('\n')
  showEditModal.value = true
}

const handleDelete = (rule: ErrorPassthroughRule) => {
  deletingRule.value = rule
  showDeleteDialog.value = true
}

const parseErrorCodes = (): number[] => {
  if (!errorCodesInput.value.trim()) return []
  return errorCodesInput.value
    .split(/[,\s]+/)
    .map(s => parseInt(s.trim(), 10))
    .filter(n => !isNaN(n) && n > 0)
}

const parseKeywords = (): string[] => {
  if (!keywordsInput.value.trim()) return []
  return keywordsInput.value
    .split('\n')
    .map(s => s.trim())
    .filter(s => s.length > 0)
}

const handleSubmit = async () => {
  if (!form.name.trim()) {
    appStore.showError(t('admin.errorPassthrough.nameRequired'))
    return
  }

  const errorCodes = parseErrorCodes()
  const keywords = parseKeywords()

  if (errorCodes.length === 0 && keywords.length === 0) {
    appStore.showError(t('admin.errorPassthrough.conditionsRequired'))
    return
  }

  submitting.value = true
  try {
    const data = {
      name: form.name.trim(),
      enabled: form.enabled,
      priority: form.priority,
      error_codes: errorCodes,
      keywords: keywords,
      match_mode: form.match_mode,
      platforms: form.platforms,
      passthrough_code: form.passthrough_code,
      response_code: form.passthrough_code ? null : form.response_code,
      passthrough_body: form.passthrough_body,
      custom_message: form.passthrough_body ? null : form.custom_message,
      skip_monitoring: form.skip_monitoring,
      // On edit, '' clears the description; null would keep the old value.
      description: form.description?.trim() || (editingRule.value ? '' : null)
    }

    if (showEditModal.value && editingRule.value) {
      await adminAPI.errorPassthrough.update(editingRule.value.id, data)
      appStore.showSuccess(t('admin.errorPassthrough.ruleUpdated'))
    } else {
      await adminAPI.errorPassthrough.create(data)
      appStore.showSuccess(t('admin.errorPassthrough.ruleCreated'))
    }

    closeFormModal()
    loadRules()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.errorPassthrough.failedToSave'))
    console.error('Error saving rule:', error)
  } finally {
    submitting.value = false
  }
}

const toggleEnabled = async (rule: ErrorPassthroughRule) => {
  try {
    const updated = await adminAPI.errorPassthrough.toggleEnabled(rule.id, !rule.enabled)
    rule.enabled = updated.enabled
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.errorPassthrough.failedToToggle'))
    console.error('Error toggling rule:', error)
  }
}

const confirmDelete = async () => {
  if (!deletingRule.value) return

  try {
    await adminAPI.errorPassthrough.delete(deletingRule.value.id)
    appStore.showSuccess(t('admin.errorPassthrough.ruleDeleted'))
    showDeleteDialog.value = false
    deletingRule.value = null
    loadRules()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.errorPassthrough.failedToDelete'))
    console.error('Error deleting rule:', error)
  }
}
</script>

<style scoped>
:deep(.passthrough-table) { max-height: 24rem; overflow: auto; }
:deep(.passthrough-table table) { width: 100%; min-width: 0; table-layout: fixed; }
:deep(.passthrough-table td), :deep(.passthrough-table .admin-record) { white-space: normal; overflow-wrap: anywhere; }
.rule-editor :is(label, fieldset, .grid > *) { min-width: 0; }
.rule-editor h4 { font: var(--p-type-section); }
.rule-choice { display: flex; align-items: center; min-height: var(--p-target); gap: var(--p-space-8); cursor: pointer; }
.rule-choice input { flex: none; }
</style>
