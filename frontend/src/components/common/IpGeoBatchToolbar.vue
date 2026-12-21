<template>
  <div v-if="passion && uniqueIps.length" class="ip-geo-toolbar" :aria-busy="loading">
    <span v-if="pendingCount">{{ t('usage.ipGeo.pending', { count: pendingCount }) }}</span>
    <PButton :loading="loading" :disabled="!pendingCount" @click="run">{{ t(loading ? 'usage.ipGeo.batchFetching' : 'usage.ipGeo.batchFetch') }}</PButton>
  </div>
  <div
    v-else-if="uniqueIps.length > 0"
    class="flex flex-shrink-0 items-center justify-end gap-2 border-b border-gray-200 px-4 py-2 dark:border-dark-700"
  >
    <span v-if="pendingCount > 0" class="text-xs text-gray-500 dark:text-gray-400">
      {{ t('usage.ipGeo.pending', { count: pendingCount }) }}
    </span>
    <button
      type="button"
      class="inline-flex items-center gap-1 rounded px-2 py-1 text-xs font-medium text-primary-600 transition-colors hover:bg-primary-50 disabled:cursor-not-allowed disabled:opacity-50 dark:text-primary-400 dark:hover:bg-primary-900/30"
      :disabled="loading || pendingCount === 0"
      @click="run"
    >
      {{ loading ? t('usage.ipGeo.batchFetching') : t('usage.ipGeo.batchFetch') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { PButton } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import { fetchBatch, getEntry } from '@/utils/ipGeoLookup'

// 当前页 IP 批量地理查询工具条:传入原始 IP 列表(可含空值),内部去重;
// 无 IP 时自身不渲染。批量失败 emit failed,由使用方弹提示。
const props = defineProps<{
  ips: Array<string | null | undefined>
  passion?: boolean
}>()

const emit = defineEmits<{
  (e: 'failed'): void
}>()

const { t } = useI18n()

const uniqueIps = computed(() =>
  Array.from(new Set(props.ips.filter((ip): ip is string => Boolean(ip))))
)

const pendingCount = computed(() =>
  uniqueIps.value.filter((ip) => {
    const status = getEntry(ip).status
    return status === 'idle' || status === 'error'
  }).length
)

const loading = ref(false)
let active = true
onBeforeUnmount(() => { active = false })

const run = async () => {
  if (loading.value || !pendingCount.value) return
  loading.value = true
  try {
    const ok = await fetchBatch(uniqueIps.value)
    if (!ok && active) emit('failed')
  } catch {
    if (active) emit('failed')
  } finally {
    if (active) loading.value = false
  }
}
</script>

<style scoped>
.ip-geo-toolbar { display: flex; min-inline-size: 0; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--p-space-12); padding-block: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.ip-geo-toolbar > span { overflow-wrap: anywhere; }
</style>
