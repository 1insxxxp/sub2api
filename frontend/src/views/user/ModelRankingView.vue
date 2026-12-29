<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace model-ranking-page">
      <PPageHeader class="model-ranking-header" :title="t('modelRanking.title')" :description="t('modelRanking.description')">
        <template #actions>
          <PIconButton icon="refresh" :label="t('modelRanking.refresh')" :loading="loading" @click="loadRanking" />
        </template>
      </PPageHeader>

      <PTabs v-model="selectedFamily" class="model-ranking-tabs" :items="familyOptions" :label="t('modelRanking.title')" activation="automatic">
        <template #toolbar>
          <PListToolbar :filter-label="t('common.filter')">
            <template #search>
              <PSearchInput ref="searchInput" v-model="searchQuery" :label="t('modelRanking.searchPlaceholder')"
                :placeholder="t('modelRanking.searchPlaceholder')" :clear-label="t('common.clear')" />
            </template>
            <template #actions>
              <PSegmentedControl v-model="selectedRange" :label="t('modelRanking.rangeLabel')" :options="rangeOptions" option-class="model-ranking-range-button" />
            </template>
          </PListToolbar>
        </template>
        <template #panel>
          <PErrorState v-if="errorMessage" role="alert" :title="t('common.error')"
            :message="errorMessage" retryable :retry-label="t('modelRanking.retry')" @retry="loadRanking" />
          <div v-else-if="loading" class="model-ranking-loading" role="status" :aria-label="t('common.loading')">
            <PSkeleton v-for="row in 5" :key="row" :lines="2" />
          </div>
          <PEmptyState v-else-if="!filteredItems.length" class="model-ranking-empty"
            :title="t(searchQuery ? 'modelRanking.noMatch' : hasRankingGroups ? 'modelRanking.empty' : 'modelRanking.noGroups')"
            :icon="searchQuery ? 'search' : 'chart'" />
          <template v-else>
            <PTable class="model-ranking-desktop" :caption="t('modelRanking.title')">
              <thead>
                <tr>
                  <th scope="col">{{ t('modelRanking.model') }}</th>
                  <th scope="col">{{ t('modelRanking.group') }}</th>
                  <th scope="col">{{ t('modelRanking.heat') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in filteredItems" :key="`${item.group_id}:${item.model}`">
                  <th scope="row">
                    <div class="model-ranking-identity">
                      <PBadge class="model-ranking-model-cell" :tone="rankTone(item.rank)">{{ item.rank }}</PBadge>
                      <span class="model-ranking-model">{{ item.model }}</span>
                    </div>
                  </th>
                  <td class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</td>
                  <td class="model-ranking-heat">
                    <div class="model-ranking-heat-content">
                      <div>
                        <PProgress :label="`${t('modelRanking.heat')} ${item.model}`" :value="heatValue(item.heat_ratio)"
                          :value-text="`${item.heat_ratio}%`" />
                      </div>
                      <PButton class="model-ranking-create" :loading="creatingItem === item" :disabled="creating" @click="createKey(item, $event)">
                        <template #leading><PIcon name="plus" size="small" /></template>
                        {{ t(creatingItem === item ? 'modelRanking.creating' : 'modelRanking.createKey') }}
                      </PButton>
                    </div>
                  </td>
                </tr>
              </tbody>
            </PTable>

            <div class="model-ranking-mobile">
              <PRecordCard v-for="item in filteredItems" :key="`${item.group_id}:${item.model}`">
                <template #identity>
                  <div class="model-ranking-identity">
                    <PBadge :tone="rankTone(item.rank)">{{ item.rank }}</PBadge>
                    <h2 class="model-ranking-model">{{ item.model }}</h2>
                  </div>
                </template>
                <template #summary>
                  <p class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</p>
                </template>
                <template #details>
                  <div class="model-ranking-heat">
                    <PProgress :label="`${t('modelRanking.heat')} ${item.model}`" :value="heatValue(item.heat_ratio)"
                      :value-text="`${item.heat_ratio}%`" />
                  </div>
                </template>
                <template #actions>
                  <PButton class="model-ranking-create" :loading="creatingItem === item" :disabled="creating" @click="createKey(item, $event)">
                    <template #leading><PIcon name="plus" size="small" /></template>
                    {{ t(creatingItem === item ? 'modelRanking.creating' : 'modelRanking.createKey') }}
                  </PButton>
                </template>
              </PRecordCard>
            </div>
          </template>
        </template>
      </PTabs>

      <PDialog :open="!!createdKey" :title="t('modelRanking.createdTitle')" :close-label="t('common.close')" @close="closeKey">
        <div v-if="createdKey" class="model-ranking-created">
          <p>{{ t('modelRanking.createdDescription') }}</p>
          <dl class="model-ranking-created-details">
            <div class="model-ranking-created-row"><dt>{{ t('modelRanking.model') }}</dt><dd>{{ createdKey.model }}</dd></div>
            <div class="model-ranking-created-row"><dt>{{ t('modelRanking.group') }}</dt><dd>{{ createdKey.group }}</dd></div>
          </dl>
          <div class="model-ranking-copy model-ranking-created-row">
            <div><span>{{ t('modelRanking.apiUrl') }}</span><code>{{ apiEndpoint }}</code></div>
            <PIconButton icon="copy" :label="`${t('modelRanking.copy')} ${t('modelRanking.apiUrl')}`" @click="copyToClipboard(apiEndpoint)" />
          </div>
          <p class="model-ranking-hint">{{ t('modelRanking.apiUrlHint') }}</p>
          <div class="model-ranking-copy model-ranking-created-row">
            <div><span>{{ t('modelRanking.key') }}</span><code aria-hidden="true">****************</code></div>
            <PIconButton icon="copy" :label="`${t('modelRanking.copy')} ${t('modelRanking.key')}`" @click="copyToClipboard(createdKey.key)" />
          </div>
          <p class="model-ranking-hint">{{ t('modelRanking.keyScope') }}</p>
        </div>
        <template #footer>
          <RouterLink :to="{ name: 'Keys' }" class="p-button" data-variant="primary">{{ t('modelRanking.manageKeys') }}</RouterLink>
        </template>
      </PDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { PBadge, PButton, PDialog, PEmptyState, PErrorState, PIcon, PIconButton, PListToolbar, PPageHeader, PProgress, PRecordCard, PSearchInput, PSegmentedControl, PSkeleton, PTable, PTabs } from '@/components/passion'
import { keysAPI } from '@/api/keys'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { extractApiErrorCode } from '@/utils/apiError'
import { fetchModelRanking, type ModelRankingFamily, type ModelRankingItem, type ModelRankingRange } from '@/api/modelRanking'

const { t } = useI18n()
const appearance = usePassionAppearance()
const selectedRange = ref<ModelRankingRange>('7d')
const selectedFamily = ref<ModelRankingFamily>('gemini')
const hasRankingGroups = ref(true)
const searchQuery = ref('')
const searchInput = ref<InstanceType<typeof PSearchInput>>()
let keyTrigger: HTMLElement | null = null
let requestSequence = 0
const items = ref<ModelRankingItem[]>([])
const loading = ref(false)
const errorMessage = ref('')
const creatingItem = ref<ModelRankingItem | null>(null)
const creating = computed(() => creatingItem.value !== null)
const createdKey = ref<{ key: string; model: string; group: string } | null>(null)
const { copyToClipboard } = useClipboard()
const appStore = useAppStore()
const apiEndpoint = computed(() => appStore.apiBaseUrl?.trim().replace(/\/+$/, '') || window.location.origin)

async function closeKey() {
  createdKey.value = null
  await nextTick()
  if (keyTrigger?.getClientRects().length) keyTrigger.focus({ preventScroll: true })
  else searchInput.value?.focus()
  keyTrigger = null
}

async function createKey(item: ModelRankingItem, event: MouseEvent): Promise<void> {
  if (creating.value) return
  keyTrigger = event.currentTarget as HTMLElement
  creatingItem.value = item
  try {
    // The server limits key names to 100 UTF-8 bytes.
    const key = await keysAPI.create(Array.from(item.model).slice(0, 25).join(''), item.group_id)
    createdKey.value = { key: key.key, model: item.model, group: item.group_name || t('modelRanking.unknownGroup') }
  } catch (error: unknown) {
    const message = extractApiErrorCode(error) === 'API_KEY_EXISTS'
      ? t('modelRanking.keyCreateConflict')
      : t('modelRanking.createFailed')
    appStore.showError(message)
    keyTrigger = null
  } finally {
    creatingItem.value = null
  }
}

const rangeOptions = computed(() => [
  { value: '24h' as const, label: t('modelRanking.range24h') },
  { value: '7d' as const, label: t('modelRanking.range7d') },
  { value: '30d' as const, label: t('modelRanking.range30d') },
])
const familyOptions = computed(() => [
  { value: 'gemini' as const, label: t('modelRanking.familyGemini') },
  { value: 'claude' as const, label: t('modelRanking.familyClaude') },
])
const filteredItems = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase()
  return query ? items.value.filter(item => `${item.model} ${item.group_name}`.toLocaleLowerCase().includes(query)) : items.value
})

function heatValue(value: number): number | undefined {
  return Number.isFinite(value) ? Math.min(Math.max(value, 0), 100) : undefined
}
function rankTone(rank: number): 'warning' | 'neutral' | 'info' {
  if (rank === 1) return 'warning'
  if (rank === 3) return 'info'
  return 'neutral'
}

async function loadRanking(): Promise<void> {
  const request = ++requestSequence
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await fetchModelRanking(selectedRange.value, selectedFamily.value)
    if (request === requestSequence) {
      items.value = response.items
      hasRankingGroups.value = response.group_count !== 0
    }
  } catch {
    if (request === requestSequence) errorMessage.value = t('modelRanking.loadFailed')
  } finally {
    if (request === requestSequence) loading.value = false
  }
}
watch([selectedRange, selectedFamily], loadRanking)
onMounted(loadRanking)
</script>

<style scoped>
.model-ranking-page { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); min-width: 0; }
.model-ranking-page :deep(.model-ranking-header > .p-actions) { width: auto; margin-inline-start: auto; justify-content: flex-end; }
.model-ranking-tabs { display: grid; gap: var(--p-space-12); }
.model-ranking-tabs :deep(.p-tab-list) { gap: var(--p-space-24); }
.model-ranking-tabs :deep(.p-tab) { font: var(--p-type-label); font-weight: 500; }
.model-ranking-loading { display: grid; gap: var(--p-space-24); padding-block: var(--p-space-16); }
.model-ranking-empty {
  min-height: 224px;
  align-content: center;
  padding: var(--p-space-32) var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  color: var(--p-color-text);
}
.model-ranking-empty :deep(.p-icon) { color: var(--p-color-text-secondary); }
.model-ranking-identity { display: flex; align-items: start; gap: var(--p-space-12); min-width: 0; }
.model-ranking-identity .p-badge { flex: none; min-width: 28px; text-align: center; }
.model-ranking-model { font: var(--p-type-label); overflow-wrap: anywhere; }
.model-ranking-desktop :deep(table) { table-layout: fixed; }
.model-ranking-desktop :deep(th:first-child) { width: 35%; }
.model-ranking-desktop :deep(th:nth-child(2)) { width: 25%; }
.model-ranking-desktop :deep(th:nth-child(3)) { width: 20%; }
.model-ranking-desktop :deep(td:last-child) { width: 140px; }
.model-ranking-desktop :deep(tbody th) { background: transparent; color: var(--p-color-text); }
.model-ranking-desktop :deep(td), .model-ranking-desktop :deep(th) { white-space: normal; }
.model-ranking-group { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.model-ranking-heat { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.model-ranking-heat-content { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); }
.model-ranking-heat-content > div:first-child { min-width: 0; flex: 1; }
.model-ranking-heat .p-progress { display: block; margin-top: var(--p-space-4); }
.model-ranking-create { min-height: var(--p-size-touch-target); }
.model-ranking-mobile { display: none; }
.model-ranking-created { display: grid; gap: var(--p-space-16); }
.model-ranking-created-details { display: grid; gap: var(--p-space-8); }
.model-ranking-created-details > div { display: grid; grid-template-columns: minmax(72px, 25%) minmax(0, 1fr); gap: var(--p-space-12); }
.model-ranking-created-details dt, .model-ranking-copy span, .model-ranking-hint { color: var(--p-color-text-secondary); }
.model-ranking-created-details dd { overflow-wrap: anywhere; font-weight: 500; }
.model-ranking-copy { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
.model-ranking-copy > div { display: grid; gap: var(--p-space-4); min-width: 0; }
.model-ranking-copy span, .model-ranking-hint { font: var(--p-type-label); }
.model-ranking-copy code { font: var(--p-type-code); overflow-wrap: anywhere; }
.model-ranking-page .p-icon-button, .model-ranking-page .p-dialog .p-button { min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
@media (max-width: 767px) {
  .model-ranking-desktop { display: none; }
  .model-ranking-mobile { display: grid; gap: var(--p-space-12); }
  .model-ranking-mobile :deep(.p-record) { background: var(--p-color-surface); gap: var(--p-space-8); }
  .model-ranking-mobile :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); }
  .model-ranking-mobile .model-ranking-heat { flex: 1; max-width: 50%; }
  .model-ranking-page :deep(.p-toolbar .p-controls) { display: grid; grid-template-columns: minmax(0, 1fr) auto; }
  .model-ranking-page :deep(.p-toolbar .p-search) { max-width: none; min-width: 0; }
  .model-ranking-page :deep(.p-toolbar .p-actions) { display: contents; }
  .model-ranking-page :deep(.p-toolbar .p-actions > button) { grid-area: 1 / 2; }
  .model-ranking-page :deep(.p-segment) { grid-column: 1 / -1; }
  .model-ranking-page :deep(.p-segment span) { padding-inline: var(--p-space-4); text-align: center; }
}
</style>
