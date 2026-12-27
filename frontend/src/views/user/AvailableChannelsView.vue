<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace channel-workspace">
      <PPageHeader :title="t('availableChannels.title')" :description="t('availableChannels.description')" />
      <PEmptyState v-if="failed && !channels.length" :title="t('common.error')" compact>
        <template #action><PButton @click="loadChannels">{{ t('common.retry') }}</PButton></template>
      </PEmptyState>
      <AvailableChannelCatalog v-else
        :channels="filteredCatalog"
        :model-entries="modelEntries"
        :loading="loading"
        :refreshing="loading && channels.length > 0"
        :rate-fallback="rateFallback"
        :empty-kind="channels.length > 0 && filteredCatalog.length === 0 ? 'no-results' : 'no-data'"
      >
        <template #toolbar="{ selectedChannel, headingId }">
          <AvailableChannelsToolbar
            v-model:search="searchQuery"
            v-model:platform="platformFilter"
            :platforms="availablePlatforms"
            :loading="loading"
            :channel-name="selectedChannel?.name"
            :channel-description="selectedChannel?.description"
            :channel-platforms="selectedChannel?.platforms"
            :group-count="selectedChannel?.groupCount"
            :model-count="selectedChannel?.modelCount"
            :heading-id="headingId"
            @refresh="loadChannels"
          />
        </template>
      </AvailableChannelCatalog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PEmptyState, PPageHeader } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import AvailableChannelCatalog from '@/components/channels/AvailableChannelCatalog.vue'
import AvailableChannelsToolbar from '@/components/channels/AvailableChannelsToolbar.vue'
import { buildAvailableChannelCatalog, buildAvailableChannelModelList, filterAvailableChannelCatalog } from '@/components/channels/availableChannelCatalog'
import userChannelsAPI, { type UserAvailableChannel } from '@/api/channels'
import userGroupsAPI from '@/api/groups'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()
const appearance = usePassionAppearance()
const failed = ref(false)

const channels = ref<UserAvailableChannel[]>([])
const userGroupRates = ref<Record<number, number>>({})
const loading = ref(false)
const searchQuery = ref('')
const platformFilter = ref('')

const priceCnyMultiplier = computed(() => {
  const value = Number(appStore.cachedPublicSettings?.available_channels_price_cny_multiplier)
  return Number.isFinite(value) && value > 0 ? value : 0
})

const priceCnyMultiplierMax = computed(() => {
  const minimum = priceCnyMultiplier.value
  const raw = appStore.cachedPublicSettings?.available_channels_price_cny_multiplier_max
  if (raw == null) return minimum
  const value = Number(raw)
  return Number.isFinite(value) && value >= minimum ? value : minimum
})

const officialUsdToCnyRate = computed(() => {
  const raw = appStore.cachedPublicSettings?.available_channels_official_usd_to_cny_rate
  if (raw == null) return 7
  const value = Number(raw)
  return Number.isFinite(value) && value >= 0 ? value : 7
})

const rateFallback = ref(false)

/**
 * 搜索过滤：
 * - 命中渠道名/描述 → 整个渠道（所有 platforms）都保留
 * - 否则按 platform/group/model 维度在 sections 里过滤，保留有匹配的 section
 * - 所有 sections 都不匹配时，渠道本身被过滤掉
 */
const catalog = computed(() => buildAvailableChannelCatalog(
  channels.value,
  userGroupRates.value,
  priceCnyMultiplier.value,
  officialUsdToCnyRate.value,
  priceCnyMultiplierMax.value,
))
const filteredCatalog = computed(() => filterAvailableChannelCatalog(catalog.value, {
  search: searchQuery.value,
  platform: platformFilter.value,
  pricedOnly: false,
}))
const modelEntries = computed(() => buildAvailableChannelModelList(filteredCatalog.value))
const availablePlatforms = computed(() => [...new Set(catalog.value.flatMap(channel => channel.platforms))].sort())

async function loadChannels() {
  if (loading.value) return
  failed.value = false
  loading.value = true
  try {
    // 渠道列表和用户专属倍率并发拉取。专属倍率失败不阻塞渠道展示——
    // 失败时只是无法渲染专属倍率角标，降级为仅显示默认倍率。
    rateFallback.value = false
    const [list, rates] = await Promise.all([
      userChannelsAPI.getAvailable(),
      userGroupsAPI.getUserGroupRates().catch((err: unknown) => {
        console.error('Failed to load user group rates:', err)
        rateFallback.value = true
        return {} as Record<number, number>
      }),
    ])
    channels.value = list
    userGroupRates.value = rates
  } catch (err: unknown) {
    failed.value = true
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loading.value = false
  }
}

onMounted(loadChannels)
</script>

<style scoped>
.channel-workspace { min-width: 0; background: transparent; color: var(--p-color-text); }
</style>
