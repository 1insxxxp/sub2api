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
      <div v-else-if="loading && !items.length" class="model-ranking-state" role="status">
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
                <th>{{ t('modelRanking.rank') }}</th>
                <th>{{ t('modelRanking.model') }}</th>
                <th>{{ t('modelRanking.group') }}</th>
                <th>{{ t('modelRanking.heat') }}</th>
                <th class="model-ranking-heat-column">{{ t('modelRanking.level') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in filteredItems" :key="`${item.group_id}:${item.model}`">
                <td><span class="model-ranking-rank" :class="rankClass(item.rank)">{{ item.rank }}</span></td>
                <td><strong class="model-ranking-model">{{ item.model }}</strong></td>
                <td><span class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</span></td>
                <td>
                  <div class="model-ranking-heatbar" :aria-label="`${item.heat_ratio}%`">
                    <span :style="{ width: `${item.heat_ratio}%` }" :class="heatClass(item.heat_level)"></span>
                  </div>
                </td>
                <td class="model-ranking-heat-column"><span class="model-ranking-level" :class="heatClass(item.heat_level)">{{ heatLabel(item.heat_level) }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="model-ranking-cards">
          <article v-for="item in filteredItems" :key="`${item.group_id}:${item.model}`" class="model-ranking-card">
            <div class="model-ranking-card-top">
              <span class="model-ranking-rank" :class="rankClass(item.rank)">{{ item.rank }}</span>
              <span class="model-ranking-level" :class="heatClass(item.heat_level)">{{ heatLabel(item.heat_level) }}</span>
            </div>
            <strong class="model-ranking-model">{{ item.model }}</strong>
            <span class="model-ranking-group">{{ item.group_name || t('modelRanking.unknownGroup') }}</span>
            <div class="model-ranking-heatbar" :aria-label="`${item.heat_ratio}%`">
              <span :style="{ width: `${item.heat_ratio}%` }" :class="heatClass(item.heat_level)"></span>
            </div>
          </article>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { fetchModelRanking, type ModelRankingItem, type ModelRankingRange } from '@/api/modelRanking'
import '@/styles/user-workspace.css'

const { t } = useI18n()
const selectedRange = ref<ModelRankingRange>('7d')
const searchQuery = ref('')
const items = ref<ModelRankingItem[]>([])
const loading = ref(false)
const errorMessage = ref('')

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

function heatClass(level: number): string {
  return `heat-level-${Math.min(Math.max(level, 1), 5)}`
}

function heatLabel(level: number): string {
  return t(`modelRanking.heatLevel${Math.min(Math.max(level, 1), 5)}`)
}

function rankClass(rank: number): string {
  if (rank === 1) return 'rank-gold'
  if (rank === 2) return 'rank-silver'
  if (rank === 3) return 'rank-bronze'
  return ''
}

async function loadRanking(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await fetchModelRanking(selectedRange.value)
    items.value = response.items
  } catch {
    errorMessage.value = t('modelRanking.loadFailed')
  } finally {
    loading.value = false
  }
}

watch(selectedRange, loadRanking)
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
.model-ranking-rank { display: inline-flex; min-width: 1.7rem; height: 1.7rem; align-items: center; justify-content: center; border-radius: .5rem; background: rgb(241 245 249); color: rgb(71 85 105); font-size: .72rem; font-weight: 750; }
.dark .model-ranking-rank { background: rgb(30 41 59); color: rgb(203 213 225); }
.rank-gold { background: rgb(254 243 199); color: rgb(161 98 7); }
.rank-silver { background: rgb(226 232 240); color: rgb(71 85 105); }
.rank-bronze { background: rgb(254 215 170); color: rgb(154 52 18); }
.model-ranking-model { display: block; overflow: hidden; max-width: 28rem; color: rgb(15 23 42); text-overflow: ellipsis; white-space: nowrap; }
.dark .model-ranking-model { color: rgb(241 245 249); }
.model-ranking-group { color: rgb(100 116 139); font-size: .78rem; }
.dark .model-ranking-group { color: rgb(148 163 184); }
.model-ranking-heatbar { width: min(16rem, 24vw); height: .42rem; overflow: hidden; border-radius: 999px; background: rgb(226 232 240); }
.dark .model-ranking-heatbar { background: rgb(51 65 85); }
.model-ranking-heatbar > span { display: block; height: 100%; min-width: .35rem; border-radius: inherit; transition: width .35s ease; }
.model-ranking-level { display: inline-flex; border-radius: .4rem; padding: .23rem .45rem; font-size: .68rem; font-weight: 700; }
.heat-level-5 { background: rgb(254 226 226); color: rgb(185 28 28); }
.heat-level-4 { background: rgb(255 237 213); color: rgb(194 65 12); }
.heat-level-3 { background: rgb(254 249 195); color: rgb(161 98 7); }
.heat-level-2 { background: rgb(220 252 231); color: rgb(22 101 52); }
.heat-level-1 { background: rgb(219 234 254); color: rgb(30 64 175); }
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
