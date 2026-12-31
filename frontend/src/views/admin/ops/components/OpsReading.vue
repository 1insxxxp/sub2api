<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PIcon, type Tone } from '@/components/passion'

defineProps<{ tone: Tone }>()
const { t } = useI18n()
</script>

<template>
  <strong :data-tone="tone">
    <slot />
    <PIcon v-if="tone === 'warning' || tone === 'danger'" size="small"
      :name="tone === 'danger' ? 'exclamationCircle' : 'exclamationTriangle'"
      :label="t(tone === 'danger' ? 'common.critical' : 'common.warning')" />
    <slot name="unit" />
  </strong>
</template>

<style scoped>
.p-icon { display: inline-block; margin-inline-start: 4px; vertical-align: middle; }
</style>
