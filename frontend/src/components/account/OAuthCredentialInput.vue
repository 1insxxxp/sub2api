<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PFormField, PInlineAlert, PTextarea } from '@/components/passion'

const value = defineModel<string>({ required: true })
defineProps<{
  label: string
  description: string
  placeholder: string
  help?: string
  rows: number
  count?: number
  action: string
  loading: boolean
  error?: string
}>()
defineEmits<{ submit: [] }>()
const { t } = useI18n()
</script>

<template>
  <div class="oauth-credential-input">
    <p>{{ description }}</p>
    <PFormField v-slot="field" :label="label" :help="help">
      <PTextarea :id="field.controlId" v-model="value" :aria-describedby="field.describedBy"
        :rows="rows" :placeholder="placeholder" autocomplete="off" autocapitalize="off" :spellcheck="false" />
    </PFormField>
    <slot />
    <PInlineAlert v-if="error" tone="danger" urgent>{{ error }}</PInlineAlert>
    <div class="oauth-actions">
      <PBadge v-if="count && count > 1">{{ t('admin.accounts.oauth.keysCount', { count }) }}</PBadge>
      <PButton variant="primary" data-testid="oauth-credential-submit" :loading="loading"
        :disabled="!value.trim()" @click="$emit('submit')">{{ action }}</PButton>
    </div>
  </div>
</template>

<style scoped>
.oauth-credential-input { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
.oauth-credential-input p { color: var(--p-color-text-secondary); font: var(--p-type-body); }
.oauth-actions { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--p-space-8); }
.oauth-actions button { max-width: 100%; white-space: normal; overflow-wrap: anywhere; }
@media (max-width: 480px) {
  .oauth-actions button { width: 100%; }
}
</style>
