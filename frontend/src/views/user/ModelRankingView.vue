<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace model-ranking-page">
      <PPageHeader class="model-ranking-header" :title="t('modelRanking.title')">
        <template #actions>
          <PIconButton v-if="authStore.isAdmin" icon="cog" :label="t('modelRanking.adminSettings')" @click="adminConfigOpen = true" />
          <PIconButton icon="refresh" :label="t('modelRanking.refresh')" :loading="loading" @click="loadRanking" />
        </template>
      </PPageHeader>

      <PDialog
        :open="adminConfigOpen"
        :title="t('modelRanking.adminSettings')"
        :description="t('modelRanking.adminSettingsDescription')"
        :close-label="t('common.close')"
        :dismissible="!adminConfigSaving"
        width="extra-wide"
        @close="adminConfigOpen = false"
      >
        <PErrorState v-if="adminConfigLoadFailed" role="alert" :title="t('common.error')"
          :message="t('modelRanking.adminLoadFailed')" retryable :retrying="adminConfigLoading"
          :retry-label="t('modelRanking.retry')" @retry="loadAdminConfig" />
        <PSkeleton v-else-if="adminConfigLoading" :lines="4" />
        <PSettingsSection v-else
          class="model-ranking-admin-settings"
          :title="t('modelRanking.adminSettings')"
          :description="t('modelRanking.adminSettingsDescription')"
          layout="panel"
          :saving="adminConfigSaving"
        >
          <div class="model-ranking-admin-grid">
            <AccessKeyChoices v-model="adminConfig.gemini_group_ids" :label="t('modelRanking.adminGeminiGroups')"
              :options="rankingGroupChoices" searchable>
              <p class="p-help">{{ t('modelRanking.adminGroupsHint') }}</p>
            </AccessKeyChoices>
            <AccessKeyChoices v-model="adminConfig.claude_group_ids" :label="t('modelRanking.adminClaudeGroups')"
              :options="rankingGroupChoices" searchable>
              <p class="p-help">{{ t('modelRanking.adminGroupsHint') }}</p>
            </AccessKeyChoices>
          </div>
          <div class="model-ranking-weight-editor">
            <div class="model-ranking-weight-heading">
              <div>
                <h3>{{ t('modelRanking.adminModelWeights') }}</h3>
                <p class="p-help">{{ t('modelRanking.adminModelWeightsHint') }}</p>
              </div>
              <PButton size="compact" :disabled="adminConfigLoading" @click="addModelWeight">
                <template #leading><PIcon name="plus" size="small" /></template>
                {{ t('modelRanking.adminAddModel') }}
              </PButton>
            </div>
            <div v-if="modelWeightRows.length" class="model-ranking-weight-rows">
              <div v-for="(row, index) in modelWeightRows" :key="row.id" class="model-ranking-weight-row">
                <label>
                  <span>{{ t('modelRanking.adminModelName') }}</span>
                  <PInput v-model="row.model" type="text" :placeholder="t('modelRanking.adminModelNamePlaceholder')" />
                </label>
                <label>
                  <span>{{ t('modelRanking.adminWeight') }}</span>
                  <PNumberInput v-model="row.weight" :min="0" :max="1000" :step="0.1" :precision="2" />
                </label>
                <PIconButton icon="trash" :label="t('modelRanking.adminRemoveModel')" @click="removeModelWeight(index)" />
              </div>
            </div>
            <p v-else class="p-help">{{ t('modelRanking.adminNoModelWeights') }}</p>
          </div>
        </PSettingsSection>
        <template #footer>
          <PButton variant="secondary" :disabled="adminConfigSaving" @click="adminConfigOpen = false">
            {{ t('common.cancel') }}
          </PButton>
          <PButton variant="primary" :loading="adminConfigSaving" :disabled="adminConfigLoading || adminConfigLoadFailed" @click="saveAdminConfig">
            {{ t('modelRanking.adminSaveSettings') }}
          </PButton>
        </template>
      </PDialog>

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
                  <th scope="col"><span class="p-visually-hidden">{{ t('modelRanking.createKey') }}</span></th>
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
                  <td>
                    <div class="model-ranking-group">
                      <RankingChannelMark :group="channels.get(item.group_id)" :family="selectedFamily" />
                      <span>{{ item.group_name || t('modelRanking.unknownGroup') }}</span>
                    </div>
                  </td>
                  <td data-align="end">
                    <PButton class="model-ranking-create" :variant="quickUseVariant" size="compact"
                      :loading="creatingItem === item" :disabled="creating" @click="createKey(item, $event)">
                      {{ t(creatingItem === item ? 'modelRanking.creating' : 'modelRanking.createKey') }}
                    </PButton>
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
                  <div class="model-ranking-group">
                    <RankingChannelMark :group="channels.get(item.group_id)" :family="selectedFamily" />
                    <span>{{ item.group_name || t('modelRanking.unknownGroup') }}</span>
                  </div>
                </template>
                <template #actions>
                  <PButton class="model-ranking-create" :variant="quickUseVariant" size="compact"
                    :loading="creatingItem === item" :disabled="creating" @click="createKey(item, $event)">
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
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { PBadge, PButton, PDialog, PEmptyState, PErrorState, PIcon, PIconButton, PInput, PListToolbar, PNumberInput, PPageHeader, PRecordCard, PSearchInput, PSegmentedControl, PSkeleton, PSettingsSection, PTable, PTabs } from '@/components/passion'
import AccessKeyChoices from '@/components/admin/settings/AccessKeyChoices.vue'
import { keysAPI } from '@/api/keys'
import { modelRankingAPI as adminModelRankingAPI, type AdminModelRankingSettings } from '@/api/admin/modelRanking'
import { groupsAPI } from '@/api/admin/groups'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import type { AdminGroup, Group } from '@/types'
import { userGroupsAPI } from '@/api/groups'
import RankingChannelMark from '@/components/user/RankingChannelMark.vue'
import { extractApiErrorCode } from '@/utils/apiError'
import { fetchModelRanking, type ModelRankingFamily, type ModelRankingItem, type ModelRankingRange } from '@/api/modelRanking'

const { t } = useI18n()
const appearance = usePassionAppearance()
const quickUseVariant = computed(() => appearance.value['data-theme'] === 'light' ? 'secondary' : 'primary')
const authStore = useAuthStore()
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
const adminConfigOpen = ref(false)
const adminConfigLoading = ref(false)
const adminConfigLoadFailed = ref(false)
const adminConfigSaving = ref(false)
const rankingGroups = ref<AdminGroup[]>([])
const availableGroups = ref<Group[]>([])
const channels = computed(() => new Map((authStore.isAdmin ? rankingGroups.value : availableGroups.value).map(group => [group.id, group])))

async function loadChannels() {
  if (authStore.isAdmin) return loadAdminConfig()
  try {
    availableGroups.value = await userGroupsAPI.getAvailable()
  } catch {
    // The ranking remains usable with its family mark when group metadata is unavailable.
    availableGroups.value = []
  }
}
const adminConfig = reactive<AdminModelRankingSettings>({
  gemini_group_ids: [],
  claude_group_ids: [],
  model_weights: {},
})
const modelWeightRows = ref<Array<{ id: number; model: string; weight: number }>>([])
let nextWeightRowID = 1
const rankingGroupChoices = computed(() => rankingGroups.value.map(group => ({
  value: group.id,
  label: group.name,
  description: group.platform,
})))

function normalizedModelName(value: string): string {
  return value.trim().toLowerCase()
}

function syncModelWeightRows(): void {
  const existing = new Map(modelWeightRows.value.map(row => [normalizedModelName(row.model), row]))
  const names = new Set<string>([
    ...Object.keys(adminConfig.model_weights),
    ...items.value.map(item => normalizedModelName(item.model)).filter(Boolean),
  ])
  const rows: Array<{ id: number; model: string; weight: number }> = []
  for (const name of names) {
    const current = existing.get(name)
    const configuredWeight = adminConfig.model_weights[name]
    rows.push(current
      ? { ...current, weight: configuredWeight ?? current.weight }
      : { id: nextWeightRowID++, model: name, weight: configuredWeight ?? 1 })
  }
  modelWeightRows.value = rows
}

function addModelWeight(): void {
  modelWeightRows.value.push({ id: nextWeightRowID++, model: '', weight: 1 })
}

function removeModelWeight(index: number): void {
  modelWeightRows.value.splice(index, 1)
}

function applyAdminConfig(settings: AdminModelRankingSettings): void {
  // Older servers serialize unconfigured families as null on both GET and PUT.
  adminConfig.gemini_group_ids = [...(settings.gemini_group_ids ?? [])]
  adminConfig.claude_group_ids = [...(settings.claude_group_ids ?? [])]
  adminConfig.model_weights = { ...settings.model_weights }
  syncModelWeightRows()
}

async function loadAdminConfig(): Promise<void> {
  if (!authStore.isAdmin || adminConfigLoading.value) return
  adminConfigLoading.value = true
  try {
    const [settings, groups] = await Promise.all([
      adminModelRankingAPI.getSettings(),
      groupsAPI.getAllIncludingInactive(),
    ])
    rankingGroups.value = groups.filter(group => group.status === 'active')
    applyAdminConfig(settings)
    adminConfigLoadFailed.value = false
  } catch {
    adminConfigLoadFailed.value = true
  } finally {
    adminConfigLoading.value = false
  }
}

async function saveAdminConfig(): Promise<void> {
  if (!authStore.isAdmin || adminConfigLoading.value || adminConfigLoadFailed.value || adminConfigSaving.value) return
  adminConfigSaving.value = true
  try {
    const modelWeights: Record<string, number> = {}
    for (const row of modelWeightRows.value) {
      const model = normalizedModelName(row.model)
      const weight = Number(row.weight)
      if (model && Number.isFinite(weight)) modelWeights[model] = Math.min(1000, Math.max(0, weight))
    }
    const saved = await adminModelRankingAPI.updateSettings({
      gemini_group_ids: [...adminConfig.gemini_group_ids],
      claude_group_ids: [...adminConfig.claude_group_ids],
      model_weights: modelWeights,
    })
    applyAdminConfig(saved)
    await loadRanking()
    adminConfigOpen.value = false
  } catch {
    appStore.showError(t('modelRanking.adminSaveFailed'))
  } finally {
    adminConfigSaving.value = false
  }
}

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
      if (authStore.isAdmin) syncModelWeightRows()
    }
  } catch {
    if (request === requestSequence) errorMessage.value = t('modelRanking.loadFailed')
  } finally {
    if (request === requestSequence) loading.value = false
  }
}
watch([selectedRange, selectedFamily], loadRanking)
onMounted(() => {
  void loadRanking()
  void loadChannels()
})
</script>

<style scoped>
.model-ranking-page { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); min-width: 0; }
.model-ranking-admin-settings { margin: 0; border-block-start: 0; }
.model-ranking-admin-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-20); }
.model-ranking-weight-editor { display: grid; gap: var(--p-space-12); margin-block-start: var(--p-space-20); }
.model-ranking-weight-heading { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--p-space-12); }
.model-ranking-weight-heading h3 { margin: 0; font: var(--p-type-label); }
.model-ranking-weight-rows { display: grid; gap: var(--p-space-8); }
.model-ranking-weight-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(120px, 180px) var(--p-size-touch-target); align-items: end; gap: var(--p-space-12); }
.model-ranking-weight-row label { display: grid; gap: var(--p-space-4); min-width: 0; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.model-ranking-weight-row .p-icon-button { min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
.model-ranking-page :deep(.model-ranking-header > .p-actions) { width: auto; margin-inline-start: auto; justify-content: flex-end; }
.model-ranking-tabs { display: grid; gap: var(--p-space-12); }
.model-ranking-tabs :deep(.p-tab-panel) { padding-top: 0; }
.model-ranking-tabs :deep(.p-tab-list) { gap: var(--p-space-24); border-block-end-color: var(--p-color-border-subtle); }
.model-ranking-tabs :deep(.p-tab[aria-selected="false"]) { border-block-end-color: transparent; }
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
.model-ranking-identity, .model-ranking-group { display: flex; align-items: center; min-width: 0; gap: var(--p-space-12); }
.model-ranking-identity .p-badge { flex: none; min-width: 28px; justify-content: center; text-align: center; font-variant-numeric: tabular-nums; }
.model-ranking-page[data-theme="light"] {
  --rank-tint: color-mix(in srgb, var(--p-color-info) 8%, var(--p-color-surface));
  --rank-ink: color-mix(in srgb, var(--p-color-info) 60%, var(--p-color-primary));
}
.model-ranking-page[data-theme="light"] .model-ranking-identity .p-badge {
  --tint: var(--rank-tint);
  --ink: var(--rank-ink);
  font-weight: 600;
}
.model-ranking-model { font: var(--p-type-body); font-weight: 600; overflow-wrap: anywhere; }
.model-ranking-desktop, .model-ranking-mobile { border: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); border-radius: var(--p-radius-surface); }
.model-ranking-desktop :deep(table) { table-layout: fixed; }
.model-ranking-desktop :deep(thead th:first-child) { width: 50%; }
.model-ranking-desktop :deep(thead th:last-child) { width: 132px; }
.model-ranking-desktop :deep(td:last-child) { padding-inline-end: var(--p-space-32); }
.model-ranking-desktop :deep(tbody th) { background: transparent; color: var(--p-color-text); }
.model-ranking-desktop :deep(tbody :is(th,td)) { padding-block: var(--p-space-8); white-space: normal; }
.model-ranking-desktop :deep(tbody tr:last-child :is(th,td)) { border-bottom: 0; }
.model-ranking-group { gap: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); overflow-wrap: anywhere; }
.model-ranking-create { min-width: 76px; white-space: nowrap; }
.model-ranking-page[data-theme="light"] .model-ranking-create {
  color: var(--rank-ink);
  --p-color-hover: var(--rank-tint);
}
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
  .model-ranking-admin-grid { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
  .model-ranking-weight-heading { align-items: stretch; flex-direction: column; }
  .model-ranking-weight-heading .p-button { align-self: flex-start; }
  .model-ranking-weight-row { grid-template-columns: minmax(0, 1fr) var(--p-size-touch-target); }
  .model-ranking-weight-row label:nth-child(2) { grid-column: 1 / 2; }
  .model-ranking-weight-row .p-icon-button { grid-column: 2; grid-row: 1 / span 2; }
  .model-ranking-desktop { display: none; }
  .model-ranking-mobile {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    padding-inline: var(--p-space-12);
  }
  .model-ranking-mobile :deep(.p-record) {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    padding: var(--p-space-12) 0;
    gap: var(--p-space-4) var(--p-space-12);
    background: transparent;
    border: 0;
    border-radius: 0;
  }
  .model-ranking-mobile :deep(.p-record + .p-record) { border-top: 1px solid var(--p-color-border-subtle); }
  .model-ranking-mobile :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); }
  .model-ranking-mobile :deep(.p-record-footer) { grid-column: 2; grid-row: 1 / 3; }
  .model-ranking-mobile .model-ranking-identity, .model-ranking-mobile .model-ranking-group { gap: var(--p-space-6); }
  .model-ranking-page[data-theme="light"] .model-ranking-mobile .model-ranking-identity { align-items: flex-start; }
  .model-ranking-mobile .model-ranking-identity .p-badge { min-width: var(--p-space-24); padding-inline: var(--p-space-4); }
  .model-ranking-mobile .model-ranking-group { font: var(--p-type-caption); }
  .model-ranking-mobile .model-ranking-group > span:last-child {
    min-width: 0;
    white-space: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .model-ranking-mobile .model-ranking-create { min-height: var(--p-size-touch-target); }
  .model-ranking-page .p-page-header.model-ranking-header { margin-block-end: 0; border-block-end: 0; padding-block-end: 0; }
  .model-ranking-page { gap: var(--p-space-8); }
  .model-ranking-page :deep(.p-toolbar .p-controls) { display: grid; grid-template-columns: minmax(0, 1fr) auto; }
  .model-ranking-page :deep(.p-toolbar .p-search) { max-width: none; min-width: 0; }
  .model-ranking-page :deep(.p-toolbar .p-actions) { display: contents; }
  .model-ranking-page :deep(.p-toolbar .p-actions > button) { grid-area: 1 / 2; }
  .model-ranking-page :deep(.p-segment) { grid-column: 1 / -1; }
  .model-ranking-page :deep(.p-segment span) { padding-inline: var(--p-space-4); text-align: center; }
}
@media (max-width: 359px) {
  .model-ranking-mobile { padding-inline: var(--p-space-8); }
  .model-ranking-mobile :deep(.p-record) { column-gap: var(--p-space-8); }
  .model-ranking-mobile .model-ranking-model { font: var(--p-type-label); font-weight: 600; }
  .model-ranking-mobile .model-ranking-create { min-width: 0; }
}
</style>
