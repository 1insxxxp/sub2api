<template>
  <BaseDialog :show="show" :title="t('admin.accounts.clientModels.title')" width="wide" @close="$emit('close')">
    <div class="space-y-4">
      <Select
        :model-value="selectedGroupId"
        :options="groupOptions"
        :placeholder="t('admin.accounts.clientModels.selectGroup')"
        :aria-label="t('admin.accounts.clientModels.selectGroup')"
        @update:model-value="selectGroup"
      />
      <div class="flex min-w-0 items-center gap-2">
        <label class="relative min-w-0 flex-1">
          <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
          <input v-model="search" class="input pl-9" :aria-label="t('admin.accounts.clientModels.search')" :placeholder="t('admin.accounts.clientModels.search')" />
        </label>
        <button type="button" class="btn btn-secondary h-10 w-10 shrink-0 !p-0" :disabled="!selectedGroupId || loading" :title="t('common.refresh')" :aria-label="t('common.refresh')" @click="loadModels">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
        </button>
        <button type="button" class="btn btn-secondary h-10 w-10 shrink-0 !p-0" :disabled="!filteredModels.length || loading || !!error" :title="t('admin.accounts.clientModels.copyAll')" :aria-label="t('admin.accounts.clientModels.copyAll')" @click="copyToClipboard(filteredModels.join('\n'))">
          <Icon name="copy" size="sm" />
        </button>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-gray-500 dark:text-dark-400">
        <span>{{ t('admin.accounts.clientModels.count', { count: filteredModels.length, total: models.length }) }}</span>
        <code>/v1/models</code>
      </div>
      <div class="client-models-list" :aria-busy="loading">
        <div v-if="loading" class="client-models-state" role="status">{{ t('common.loading') }}</div>
        <div v-else-if="error" class="client-models-state text-red-600 dark:text-red-400" role="alert">{{ error }}</div>
        <div v-else-if="!availableGroups.length" class="client-models-state">{{ t('admin.accounts.clientModels.noGroups') }}</div>
        <div v-else-if="!selectedGroupId" class="client-models-state">{{ t('admin.accounts.clientModels.selectGroup') }}</div>
        <div v-else-if="!filteredModels.length" class="client-models-state">{{ t(search ? 'admin.accounts.clientModels.noMatches' : 'admin.accounts.clientModels.empty') }}</div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-dark-700" :aria-label="t('admin.accounts.clientModels.title')">
          <li v-for="model in filteredModels" :key="model" class="flex min-w-0 items-start gap-2 px-3 py-2">
            <code class="min-w-0 flex-1 whitespace-pre-wrap break-words text-sm leading-6 text-gray-800 [overflow-wrap:anywhere] dark:text-dark-100">{{ model }}</code>
            <button type="button" class="flex h-11 w-11 shrink-0 items-center justify-center rounded text-gray-400 hover:bg-gray-100 hover:text-primary-600 focus-visible:ring-2 focus-visible:ring-primary-500 dark:hover:bg-dark-700 dark:hover:text-primary-400 sm:h-8 sm:w-8" :title="t('common.copy')" :aria-label="`${t('common.copy')} ${model}`" @click="copyToClipboard(model)">
              <Icon name="copy" size="sm" />
            </button>
          </li>
        </ul>
      </div>
      <p class="text-xs leading-5 text-gray-500 dark:text-dark-400">{{ t('admin.accounts.clientModels.scope') }}</p>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { useClipboard } from '@/composables/useClipboard'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { AdminGroup } from '@/types'

const props = defineProps<{
  show: boolean
  groups: AdminGroup[]
  initialGroupId?: number
  groupIds?: number[]
}>()
defineEmits<{ (e: 'close'): void }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const selectedGroupId = ref<number | ''>('')
const models = ref<string[]>([])
const search = ref('')
const loading = ref(false)
const error = ref('')
let requestVersion = 0
let controller: AbortController | undefined

const availableGroups = computed(() => {
  const ids = props.groupIds
  return ids ? props.groups.filter(group => ids.includes(group.id)) : props.groups
})
const groupOptions = computed(() => availableGroups.value.map(group => ({ value: group.id, label: group.name })))
const filteredModels = computed(() => {
  const query = search.value.trim().toLowerCase()
  return query ? models.value.filter(model => model.toLowerCase().includes(query)) : models.value
})

function selectGroup(value: string | number | boolean | null) {
  const id = Number(value)
  selectedGroupId.value = availableGroups.value.some(group => group.id === id) ? id : ''
}

async function loadModels() {
  const version = ++requestVersion
  controller?.abort()
  models.value = []
  error.value = ''
  loading.value = false
  if (!props.show || !selectedGroupId.value) return
  controller = new AbortController()
  loading.value = true
  try {
    const result = await adminAPI.groups.getClientModels(selectedGroupId.value, controller.signal)
    if (version === requestVersion) models.value = result
  } catch (cause) {
    if (version === requestVersion) error.value = extractApiErrorMessage(cause, t('admin.accounts.clientModels.loadFailed'))
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

watch([() => props.show, () => props.initialGroupId, availableGroups], () => {
  if (!props.show) return
  if (!availableGroups.value.some(group => group.id === selectedGroupId.value)) {
    selectedGroupId.value = availableGroups.value.find(group => group.id === props.initialGroupId)?.id
      ?? availableGroups.value[0]?.id ?? ''
  }
}, { immediate: true })
watch(() => props.show, () => { search.value = '' })
watch([() => props.show, selectedGroupId], loadModels, { immediate: true })
onBeforeUnmount(() => { requestVersion++; controller?.abort() })
</script>

<style scoped>
.client-models-list {
  height: min(380px, 45dvh);
  min-height: 160px;
  overflow-y: auto;
  overscroll-behavior: contain;
  border-block: 1px solid rgb(148 163 184 / 18%);
}
.client-models-state {
  display: grid;
  min-height: 160px;
  place-items: center;
  padding: 1.5rem;
  text-align: center;
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}
</style>
