<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'

defineProps<{ platform: string }>()
const model = defineModel<string>({ default: '' })
const { t } = useI18n()
const options = computed(() => [
  { value: '', label: t('admin.accounts.defaultCacheTTL.upstream') },
  { value: '5m', label: t('admin.accounts.defaultCacheTTL.fiveMinutes') },
  { value: '1h', label: t('admin.accounts.defaultCacheTTL.oneHour') }
])
</script>

<template>
  <div v-if="platform === 'anthropic'">
    <label class="input-label">{{ t('admin.accounts.defaultCacheTTL.label') }}</label>
    <Select v-model="model" :options="options" :aria-label="t('admin.accounts.defaultCacheTTL.label')" />
    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.defaultCacheTTL.hint') }}</p>
  </div>
</template>
