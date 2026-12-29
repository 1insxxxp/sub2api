<template>
  <section class="plaza-group" :aria-labelledby="`plaza-group-${group.id}`">
    <header>
      <h2 :id="`plaza-group-${group.id}`" class="plaza-group-heading">
        <GroupBadge
          class="plaza-group-name"
          :name="group.name"
          :platform="group.platform as GroupPlatform"
          :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
          :rate-multiplier="group.rate_multiplier"
          :user-rate-multiplier="group.user_rate_multiplier ?? null"
          :peak-rate-enabled="group.peak_rate_enabled"
          :peak-start="group.peak_start"
          :peak-end="group.peak_end"
          :peak-rate-multiplier="group.peak_rate_multiplier"
          always-show-rate
          wrap-name
        />
        <PBadge v-if="group.is_exclusive" class="plaza-group-pill" tone="neutral">{{ t('modelPlaza.badges.exclusive') }}</PBadge>
        <PBadge v-if="group.subscription_type === 'subscription'" class="plaza-group-pill" tone="neutral">{{ t('modelPlaza.badges.subscription') }}</PBadge>
        <GroupTagBadge class="plaza-group-tag" :tag="group.tag" :color="group.tag_color" variant="soft" />
      </h2>
      <p v-if="group.description">{{ group.description }}</p>
      <p v-if="peakNote" class="peak"><PIcon name="clock" size="small" />{{ peakNote }}</p>
      <p v-if="longContextNote"><PIcon name="infoCircle" size="small" />{{ longContextNote }}</p>
    </header>
      <PlazaModelPricingTable
        v-if="group.models.length > 0"
        :caption="group.name"
        :models="group.models"
        :platform="group.platform"
        :rate-multiplier="group.rate_multiplier"
        :user-rate-multiplier="group.user_rate_multiplier ?? null"
        :image-rate-independent="group.image_rate_independent"
        :image-rate-multiplier="group.image_rate_multiplier"
        :video-rate-independent="group.video_rate_independent"
        :video-rate-multiplier="group.video_rate_multiplier"
        :peak-window="peakWindow"
        :peak-rate-multiplier="group.peak_rate_multiplier"
      />
      <PEmptyState v-else compact :title="t('modelPlaza.detail.noModels')" />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PEmptyState, PIcon } from '@/components/passion'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupTagBadge from '@/components/common/GroupTagBadge.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  group: ModelPlazaGroup
}>()

const { t } = useI18n()
const appStore = useAppStore()

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder ? t('modelPlaza.detail.longContextDisabledNote') : ''
})
</script>

<style scoped>
.plaza-group { min-width: 0; padding-block-start: var(--p-space-20); border-block-start: 1px solid var(--p-color-border-subtle); }
.plaza-group:first-child { padding-block-start: 0; border-block-start: 0; }
header { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-6); margin-bottom: var(--p-space-12); }
.plaza-group-heading, p { display: flex; align-items: center; gap: var(--p-space-8); }
.plaza-group-heading { flex-wrap: wrap; }
.plaza-group-heading :deep(.group-badge-wrap) {
  min-width: 0;
  max-width: 100%;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--p-color-text);
  font: var(--p-type-section);
}
.plaza-group-heading :deep(.group-badge-wrap > [data-test="group-badge-name"]) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.plaza-group-heading :deep(.group-badge-wrap > :is(.group-badge-peak, [class*='rounded'])) {
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-small);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}
.plaza-group-pill {
  flex: 0 0 auto;
  border: 1px solid var(--p-color-border-subtle);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}
.plaza-group-heading :deep(.plaza-group-tag) {
  animation: none;
  border-radius: var(--p-radius-small);
  box-shadow: none;
}
p { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.peak { color: var(--p-color-warning); }
@media (max-width: 639px) {
  .plaza-group { padding-block-start: var(--p-space-16); }
  header { margin-bottom: var(--p-space-8); }
}
</style>
