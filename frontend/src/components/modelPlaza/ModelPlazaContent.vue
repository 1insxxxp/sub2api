<template>
  <div v-bind="appearance" class="passion-ui plaza-content" :aria-busy="loading">
    <PPageHeader :title="t('modelPlaza.title')" :description="embedded ? undefined : t('modelPlaza.description')">
      <template v-if="!isAuthenticated" #actions>
        <p class="anonymous"><PIcon name="infoCircle" size="small" />{{ t('modelPlaza.anonymousHint') }}</p>
      </template>
    </PPageHeader>

    <!-- 全局价格说明(管理员配置,Markdown) -->
    <div
      v-if="descriptionHtml"
      class="plaza-description p-prose"
      v-html="descriptionHtml"
    ></div>

    <div v-if="loading" role="status" class="plaza-loading">
      <PSpinner label="" />{{ t('modelPlaza.loading') }}
    </div>
    <PErrorState v-else-if="error" role="alert" :title="t('modelPlaza.loadFailed')"
      :message="t('common.tryAgain')" retryable :retry-label="t('common.retry')" @retry="$emit('retry')" />
    <PEmptyState v-else-if="!response?.groups.length" illustration="empty" :title="t('modelPlaza.empty')" />
    <template v-else>
      <!-- 筛选区:平台 → 分组 → 倍率 -->
      <PlazaFilterBar
        :platforms="platforms"
        :groups="groupOptions"
        :rates="rates"
        :platform="selectedPlatform"
        :group-id="selectedGroupId"
        :rate="selectedRate"
        :search="searchQuery"
        @update:platform="selectedPlatform = $event"
        @update:group-id="selectedGroupId = $event"
        @update:rate="selectedRate = $event"
        @update:search="searchQuery = $event"
        @reset="resetFilters"
      />

      <!-- 分组分节的模型清单(默认按生效倍率升序) -->
      <div v-if="filteredGroups.length > 0" class="plaza-groups">
        <PlazaGroupSection v-for="g in filteredGroups" :key="g.id" :group="g" />
      </div>
      <PEmptyState v-else illustration="search" :title="t('modelPlaza.noSearchResult')">
        <template #action><PButton @click="resetFilters">{{ t('common.reset') }}</PButton></template>
      </PEmptyState>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { PButton, PEmptyState, PErrorState, PIcon, PPageHeader, PSpinner } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaGroupSection from './PlazaGroupSection.vue'
import type { ModelPlazaGroup, ModelPlazaResponse } from '@/api/modelPlaza'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  /** 后台内嵌形态(AppLayout 内):隐藏页头。 */
  embedded?: boolean
}>()

defineEmits<{ retry: [] }>()
const appearance = usePassionAppearance()
const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const selectedPlatform = ref<string>('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref('')

function resetFilters() {
  selectedPlatform.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  searchQuery.value = ''
}

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

/** 生效倍率 = 用户专属倍率 ?? 分组默认倍率。 */
function effectiveRate(g: ModelPlazaGroup): number {
  return g.user_rate_multiplier ?? g.rate_multiplier
}

const platforms = computed(() =>
  [...new Set((props.response?.groups ?? []).map((g) => g.platform).filter(Boolean))].sort()
)

const groupOptions = computed(() =>
  (props.response?.groups ?? []).map((g) => ({
    id: g.id,
    name: g.name,
    platform: g.platform,
    rate: effectiveRate(g)
  }))
)

/** 全量生效倍率;当前组合下不可用的项由 FilterBar 置灰而非隐藏。 */
const rates = computed(() =>
  [...new Set((props.response?.groups ?? []).map(effectiveRate))].sort((a, b) => a - b)
)

/** 数据刷新后选中的倍率可能不复存在,重置为全部。 */
watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const filteredGroups = computed(() => {
  let groups = props.response?.groups ?? []
  if (selectedPlatform.value !== 'all') {
    groups = groups.filter((g) => g.platform === selectedPlatform.value)
  }
  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }
  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => effectiveRate(g) === selectedRate.value)
  }
  // 模型名搜索:分组内只留命中的模型,整组无命中则隐藏该分组。
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    groups = groups
      .map((g) => ({ ...g, models: g.models.filter((m) => m.name.toLowerCase().includes(q)) }))
      .filter((g) => g.models.length > 0)
  }
  // 专属倍率会改变生效值,不能只依赖后端按默认倍率的排序。
  return [...groups].sort(
    (a, b) => effectiveRate(a) - effectiveRate(b) || a.name.localeCompare(b.name)
  )
})
</script>

<style scoped>
.plaza-content {
  display: grid;
  gap: var(--p-space-24);
  min-width: 0;
  background: transparent;
}
.anonymous, .plaza-loading { display: flex; align-items: center; gap: var(--p-space-6); color: var(--p-color-text-secondary); }
.plaza-loading { justify-content: center; min-height: 240px; }
.plaza-content .plaza-description {
  margin: 0;
  padding: var(--p-space-12) var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  font: var(--p-type-body);
}
.plaza-groups { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); }
@media (max-width: 639px) {
  .plaza-content { gap: var(--p-space-16); }
  .plaza-content .plaza-description { padding: var(--p-space-12); }
}
</style>
