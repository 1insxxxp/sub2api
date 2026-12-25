<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PButton, PIcon } from '@/components/passion'

defineProps<{ secret: string; warning: string; copyLabel: string }>()
defineEmits<{ copy: []; dismiss: [] }>()
const { t } = useI18n()
</script>

<template>
  <div class="key-secret">
    <p>{{ warning }}</p>
    <code>{{ secret }}</code>
    <div class="p-controls">
      <PButton size="compact" @click="$emit('copy')">
        <template #leading><PIcon name="copy" size="small" /></template>{{ copyLabel }}
      </PButton>
      <PButton size="compact" data-test="dismiss-secret" @click="$emit('dismiss')">{{ t('adminAccessKeys.dismissSecret') }}</PButton>
    </div>
    <slot />
  </div>
</template>

<style scoped>
.key-secret { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); padding-block: var(--p-space-8); overflow-wrap: anywhere; }
.key-secret > code { padding: var(--p-space-12); background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); font-family: var(--p-font-mono); user-select: all; }
.key-secret > p { color: var(--p-color-warning); }
</style>
