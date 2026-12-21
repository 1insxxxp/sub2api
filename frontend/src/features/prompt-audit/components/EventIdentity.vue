<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import type { PromptSnapshot } from '../types'

defineProps<{ snapshot: PromptSnapshot }>()
const { t } = useI18n()
const fields = [
  { key: 'username', label: 'user' },
  { key: 'user_email', label: 'email' },
  { key: 'api_key_name', label: 'apiKey' },
] as const
function copy(value: string) { void navigator.clipboard?.writeText(value) }
</script>

<template>
  <dl class="identity-fields">
    <template v-for="field in fields" :key="field.key">
      <dt>{{ t('admin.promptAudit.events.' + field.label) }}</dt>
      <dd>
        <span :title="snapshot[field.key]">{{ snapshot[field.key] || '—' }}</span>
        <PIconButton v-if="snapshot[field.key]" icon="copy" size="compact" @click="copy(snapshot[field.key])"
          :label="t('common.copy') + ' ' + t('admin.promptAudit.events.' + field.label)" />
      </dd>
    </template>
  </dl>
</template>

<style scoped>
.identity-fields { display: grid; grid-template-columns: minmax(auto, 34%) minmax(0, 1fr); align-items: center; column-gap: var(--p-space-8); font: var(--p-type-caption); }
dt { color: var(--p-color-text-secondary); }
dd { display: flex; align-items: center; gap: var(--p-space-4); }
dd span { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
@container (max-width: 999px) { dd span { white-space: normal; overflow-wrap: anywhere; } }
</style>
