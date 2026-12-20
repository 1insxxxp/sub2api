<template>
  <AppLayout>
    <div class="user-workspace model-ranking-page">
      <header class="model-ranking-header">
        <div>
          <p class="model-ranking-eyebrow">{{ t('modelRanking.eyebrow') }}</p>
          <h1 class="model-ranking-title">{{ t('modelRanking.title') }}</h1>
          <p class="model-ranking-description">{{ t('modelRanking.description') }}</p>
        </div>
        <button type="button" class="model-ranking-refresh" :disabled="loading" @click="loadRanking">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
          <span>{{ t('modelRanking.refresh') }}</span>
        </button>
      </header>

      <section class="workspace-toolbar model-ranking-toolbar" aria-label="model ranking filters">
        <div class="model-ranking-range" role="group" :aria-label="t('modelRanking.rangeLabel')">
          <button
            v-for="option in rangeOptions"
            :key="option.value"
            type="button"
            class="model-ranking-range-button"
            :class="{ 'is-active': selectedRange === option.value }"
            :aria-pressed="selectedRange === option.value"
            @click="selectedRange = option.value"
          >
            {{ option.label }}
          </button>
        </div>
        <label class="model-ranking-search">
          <span class="sr-only">{{ t('modelRanking.searchPlaceholder') }}</span>
          <Icon name="search" size="sm" class="model-ranking-search-icon" />
          <input v-model="searchQuery" type="search" :placeholder="t('modelRanking.searchPlaceholder')" />
        </label>
      </section>

      <p v-if="errorMessage" class="model-ranking-state model-ranking-error" role="alert">
        <span>{{ errorMessage }}</span>
        <button type="button" @click="loadRanking">{{ t('modelRanking.retry') }}</button>
      </p>
      <div v-else-if="loading" class="model-ranking-state" role="status">
        {{ t('common.loading') }}
      </div>
      <div v-else-if="!filteredItems.length" class="model-ranking-state" role="status">
        {{ searchQuery ? t('modelRanking.noMatch') : t('modelRanking.empty') }}
      </div>
      <template v-else>
        <div class="model-ranking-table-wrap">
          <table class="model-ranking-table">
            <thead>
              <tr>
                <th>{{ t('modelRanking.model') }}</th>
                <th>{{ t('modelRanking.group') }}</th>
                <th>{{ t('modelRanking.heat') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in visibleItems" :key="`${item.group_id}:${item.model}`">
                <td><div class="model-ranking-model-cell"><span class="model-ranking-rank" :class="rankClass(item.rank)">{{ item.rank }}</span><strong class="model-ranking-model">{{ item.model }}</strong></div></td>
                <td><span class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</span></td>
                <td>
                  <div class="model-ranking-heat-actions">
                    <div class="model-ranking-heatbar" :aria-label="`${item.heat_ratio}%`">
                      <span :style="{ width: `${item.heat_ratio}%` }" :class="heatClass(item.heat_level)"></span>
                    </div>
                    <button type="button" class="model-ranking-create" :disabled="creating" @click="createKey(item)">
                      {{ creatingItem === item ? t('modelRanking.creating') : t('modelRanking.createKey') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="model-ranking-cards">
          <article v-for="item in visibleItems" :key="`${item.group_id}:${item.model}`" class="model-ranking-card">
            <div class="model-ranking-card-top">
              <span class="model-ranking-rank" :class="rankClass(item.rank)">{{ item.rank }}</span>
              <button type="button" class="model-ranking-create" :disabled="creating" @click="createKey(item)">
                {{ creatingItem === item ? t('modelRanking.creating') : t('modelRanking.createKey') }}
              </button>
            </div>
            <strong class="model-ranking-model">{{ item.model }}</strong>
            <span class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</span>
            <div class="model-ranking-heatbar" :aria-label="`${item.heat_ratio}%`">
              <span :style="{ width: `${item.heat_ratio}%` }" :class="heatClass(item.heat_level)"></span>
            </div>
          </article>
        </div>
        <button v-if="visibleItems.length < filteredItems.length" type="button" class="model-ranking-more" @click="visibleCount += 30">
          {{ t('modelRanking.loadMore') }}
        </button>
      </template>
    </div>
    <BaseDialog :show="!!createdKey" :title="t('modelRanking.createdTitle')" appearance="neutral" @close="createdKey = null">
      <div v-if="createdKey" class="model-ranking-created">
        <p>{{ t('modelRanking.createdDescription') }}</p>
        <div class="model-ranking-created-row">
          <span>{{ t('modelRanking.model') }}</span>
          <strong>{{ createdKey.model }}</strong>
          <button type="button" @click="copyToClipboard(createdKey.model)">{{ t('modelRanking.copy') }}</button>
        </div>
        <div class="model-ranking-created-row">
          <span>{{ t('modelRanking.group') }}</span>
          <strong>{{ createdKey.group }}</strong>
        </div>
        <div class="model-ranking-created-row">
          <span>{{ t('modelRanking.apiUrl') }}</span>
          <code>{{ apiEndpoint }}</code>
          <button type="button" @click="copyToClipboard(apiEndpoint)">{{ t('modelRanking.copy') }}</button>
        </div>
        <p>{{ t('modelRanking.apiUrlHint') }}</p>
        <div class="model-ranking-created-row">
          <span>{{ t('modelRanking.key') }}</span>
          <code aria-hidden="true">••••••••••••••••</code>
          <button type="button" @click="copyToClipboard(createdKey.key)">{{ t('modelRanking.copy') }}</button>
        </div>
        <p>{{ t('modelRanking.keyScope') }}</p>
        <RouterLink :to="{ name: 'Keys' }" class="model-ranking-manage">{{ t('modelRanking.manageKeys') }}</RouterLink>
      </div>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { keysAPI } from '@/api/keys'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { fetchModelRanking, type ModelRankingItem, type ModelRankingRange } from '@/api/modelRanking'
import '@/styles/user-workspace.css'

const { t } = useI18n()
const selectedRange = ref<ModelRankingRange>('7d')
const searchQuery = ref('')
const visibleCount = ref(30)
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

async function createKey(item: ModelRankingItem): Promise<void> {
  if (creating.value) return
  creatingItem.value = item
  try {
    // The server limits key names to 100 UTF-8 bytes.
    const key = await keysAPI.create(Array.from(item.model).slice(0, 25).join(''), item.group_id)
    createdKey.value = { key: key.key, model: item.model, group: item.group_name || t('modelRanking.unknownGroup') }
  } catch (error: any) {
    appStore.showError(error?.response?.data?.detail || error?.message || t('modelRanking.createFailed'))
  } finally {
    creatingItem.value = null
  }
}

const rangeOptions = computed(() => [
  { value: '24h' as const, label: t('modelRanking.range24h') },
  { value: '7d' as const, label: t('modelRanking.range7d') },
  { value: '30d' as const, label: t('modelRanking.range30d') }
])

const filteredItems = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase()
  if (!query) return items.value
  return items.value.filter(item => `${item.model} ${item.group_name}`.toLocaleLowerCase().includes(query))
})

const visibleItems = computed(() => filteredItems.value.slice(0, visibleCount.value))

function heatClass(level: number): string {
  return `heat-level-${Math.min(Math.max(level, 1), 5)}`
}

function rankClass(rank: number): string {
  if (rank === 1) return 'rank-gold'
  if (rank === 2) return 'rank-silver'
  if (rank === 3) return 'rank-bronze'
  return ''
}

async function loadRanking(): Promise<void> {
  const request = ++requestSequence
  loading.value = true
  errorMessage.value = ''
  visibleCount.value = 30
  try {
    const response = await fetchModelRanking(selectedRange.value)
    if (request === requestSequence) items.value = response.items
  } catch {
    if (request === requestSequence) errorMessage.value = t('modelRanking.loadFailed')
  } finally {
    if (request === requestSequence) loading.value = false
  }
}

watch(selectedRange, loadRanking)
watch(searchQuery, () => { visibleCount.value = 30 })
onMounted(loadRanking)
</script>

<style scoped>
.model-ranking-page { display: flex; flex-direction: column; gap: 1rem; padding: 1.25rem; }
.model-ranking-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 1rem; }
.model-ranking-eyebrow { margin: 0 0 .25rem; color: rgb(37 99 235); font-size: .72rem; font-weight: 700; letter-spacing: .12em; text-transform: uppercase; }
.model-ranking-title { margin: 0; color: rgb(15 23 42); font-size: clamp(1.35rem, 2vw, 1.75rem); font-weight: 750; letter-spacing: -.02em; }
.dark .model-ranking-title { color: rgb(248 250 252); }
.model-ranking-description { margin: .35rem 0 0; color: rgb(100 116 139); font-size: .86rem; }
.dark .model-ranking-description { color: rgb(148 163 184); }
.model-ranking-refresh { display: inline-flex; align-items: center; gap: .45rem; border: 1px solid rgb(203 213 225 / .75); border-radius: .65rem; background: rgb(255 255 255 / .72); padding: .55rem .8rem; color: rgb(51 65 85); font-size: .8rem; transition: opacity .2s, background .2s; }
.model-ranking-refresh:hover { background: white; }
.model-ranking-refresh:disabled { cursor: wait; opacity: .55; }
.dark .model-ranking-refresh { border-color: rgb(71 85 105 / .8); background: rgb(15 23 42 / .64); color: rgb(203 213 225); }
.model-ranking-toolbar { display: flex; align-items: center; justify-content: space-between; gap: .75rem; padding: .65rem .75rem; }
.model-ranking-range { display: inline-flex; gap: .25rem; }
.model-ranking-range-button { border-radius: .5rem; padding: .45rem .75rem; color: rgb(100 116 139); font-size: .78rem; font-weight: 650; transition: background .2s, color .2s; }
.model-ranking-range-button:hover { background: rgb(241 245 249); color: rgb(30 41 59); }
.model-ranking-range-button.is-active { background: rgb(37 99 235); color: white; box-shadow: 0 4px 12px rgb(37 99 235 / .2); }
.dark .model-ranking-range-button:hover { background: rgb(30 41 59); color: rgb(226 232 240); }
.model-ranking-search { position: relative; width: min(100%, 18rem); }
.model-ranking-search input { width: 100%; border: 1px solid rgb(226 232 240); border-radius: .55rem; background: transparent; padding: .5rem .65rem .5rem 2rem; color: inherit; font-size: .8rem; outline: none; }
.model-ranking-search input:focus { border-color: rgb(96 165 250); box-shadow: 0 0 0 3px rgb(59 130 246 / .12); }
.dark .model-ranking-search input { border-color: rgb(51 65 85); }
.model-ranking-search-icon { position: absolute; left: .65rem; top: 50%; transform: translateY(-50%); color: rgb(148 163 184); }
.model-ranking-table-wrap { overflow: hidden; border: 1px solid rgb(226 232 240 / .8); border-radius: .8rem; background: rgb(255 255 255 / .68); box-shadow: 0 14px 36px rgb(15 23 42 / .05); }
.dark .model-ranking-table-wrap { border-color: rgb(51 65 85 / .85); background: rgb(15 23 42 / .55); }
.model-ranking-table { width: 100%; border-collapse: collapse; text-align: left; }
.model-ranking-table th { border-bottom: 1px solid rgb(226 232 240 / .8); padding: .65rem .85rem; color: rgb(100 116 139); font-size: .68rem; font-weight: 700; letter-spacing: .06em; text-transform: uppercase; }
.model-ranking-table td { border-bottom: 1px solid rgb(241 245 249 / .85); padding: .72rem .85rem; font-size: .84rem; }
.dark .model-ranking-table th { border-color: rgb(51 65 85 / .7); color: rgb(148 163 184); }
.dark .model-ranking-table td { border-color: rgb(30 41 59 / .9); }
.model-ranking-table tr:last-child td { border-bottom: 0; }
.model-ranking-rank { display: inline-flex; flex-shrink: 0; min-width: 1.7rem; height: 1.7rem; align-items: center; justify-content: center; border-radius: .5rem; background: rgb(241 245 249); color: rgb(71 85 105); font-size: .72rem; font-weight: 750; }
.dark .model-ranking-rank { background: rgb(30 41 59); color: rgb(203 213 225); }
.rank-gold { background: rgb(254 243 199); color: rgb(161 98 7); }
.rank-silver { background: rgb(226 232 240); color: rgb(71 85 105); }
.rank-bronze { background: rgb(254 215 170); color: rgb(154 52 18); }
.model-ranking-model-cell { display: flex; min-width: 0; align-items: center; gap: .65rem; }
.model-ranking-model { display: block; overflow: hidden; max-width: 28rem; color: rgb(15 23 42); text-overflow: ellipsis; white-space: nowrap; }
.dark .model-ranking-model { color: rgb(241 245 249); }
.model-ranking-group { color: rgb(100 116 139); font-size: .78rem; }
.dark .model-ranking-group { color: rgb(148 163 184); }
.model-ranking-heatbar { width: min(16rem, 24vw); height: .42rem; overflow: hidden; border-radius: 999px; background: rgb(226 232 240); }
.dark .model-ranking-heatbar { background: rgb(51 65 85); }
.model-ranking-heatbar > span { display: block; height: 100%; min-width: .35rem; border-radius: inherit; transition: width .35s ease; }
.heat-level-5 { background: rgb(254 226 226); color: rgb(185 28 28); }
.heat-level-4 { background: rgb(255 237 213); color: rgb(194 65 12); }
.heat-level-3 { background: rgb(254 249 195); color: rgb(161 98 7); }
.heat-level-2 { background: rgb(220 252 231); color: rgb(22 101 52); }
.heat-level-1 { background: rgb(219 234 254); color: rgb(30 64 175); }
.model-ranking-heat-actions { display: flex; align-items: center; justify-content: space-between; gap: 1rem; }
.model-ranking-create, .model-ranking-created-row button, .model-ranking-manage, .model-ranking-more { flex: none; border: 1px solid rgb(147 197 253 / .6); border-radius: .5rem; padding: .42rem .65rem; color: rgb(37 99 235); background: rgb(239 246 255 / .7); font-size: .75rem; font-weight: 650; }
.model-ranking-create:disabled { opacity: .55; cursor: wait; }
.dark .model-ranking-create, .dark .model-ranking-created-row button, .dark .model-ranking-manage, .dark .model-ranking-more { border-color: rgb(59 130 246 / .35); color: rgb(147 197 253); background: rgb(30 58 138 / .2); }
.model-ranking-created { display: grid; gap: .85rem; font-size: .85rem; }
.model-ranking-created p { margin: 0; color: rgb(100 116 139); }
.model-ranking-created-row { display: flex; align-items: center; gap: .7rem; min-width: 0; }
.model-ranking-created-row > span { flex: none; color: rgb(100 116 139); }
.model-ranking-created-row strong, .model-ranking-created-row code { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.model-ranking-manage { justify-self: start; text-decoration: none; }
.model-ranking-more { align-self: center; cursor: pointer; }
.model-ranking-state { border: 1px dashed rgb(203 213 225); border-radius: .8rem; padding: 2.5rem 1rem; color: rgb(100 116 139); text-align: center; font-size: .86rem; }
.dark .model-ranking-state { border-color: rgb(71 85 105); color: rgb(148 163 184); }
.model-ranking-error { display: flex; align-items: center; justify-content: center; gap: .75rem; }
.model-ranking-error button { color: rgb(37 99 235); font-weight: 700; }
.model-ranking-cards { display: none; }
@media (max-width: 767px) {
  .model-ranking-page { gap: .75rem; padding: .75rem; }
  .model-ranking-header { align-items: flex-start; }
  .model-ranking-description { font-size: .78rem; }
  .model-ranking-refresh span { display: none; }
  .model-ranking-refresh { padding: .55rem; }
  .model-ranking-toolbar { align-items: stretch; flex-direction: column; }
  .model-ranking-range { display: grid; grid-template-columns: repeat(3, 1fr); }
  .model-ranking-range-button { padding-inline: .4rem; }
  .model-ranking-search { width: 100%; }
  .model-ranking-table-wrap { display: none; }
  .model-ranking-cards { display: grid; gap: .6rem; }
  .model-ranking-card { display: grid; gap: .38rem; border: 1px solid rgb(226 232 240 / .8); border-radius: .75rem; background: rgb(255 255 255 / .68); padding: .72rem; }
  .dark .model-ranking-card { border-color: rgb(51 65 85 / .85); background: rgb(15 23 42 / .55); }
  .model-ranking-card-top { display: flex; align-items: center; justify-content: space-between; }
  .model-ranking-card .model-ranking-heatbar { width: 100%; }
  .model-ranking-error { align-items: flex-start; flex-direction: column; }
}
@media (prefers-reduced-motion: reduce) { .model-ranking-heatbar > span, .model-ranking-refresh, .model-ranking-range-button { transition: none; } }
</style>
