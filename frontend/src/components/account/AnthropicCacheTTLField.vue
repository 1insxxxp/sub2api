<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PRadioGroup } from '@/components/passion'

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
  <PRadioGroup v-if="platform === 'anthropic'" :model-value="model" :options="options"
    :label="t('admin.accounts.defaultCacheTTL.label')" :help="t('admin.accounts.defaultCacheTTL.hint')"
    orientation="horizontal" @update:model-value="model = $event" />
</template>
