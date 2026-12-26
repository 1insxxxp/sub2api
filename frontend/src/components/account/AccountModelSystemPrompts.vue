<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PFormField, PIcon, PIconButton, PInput, PSettingsSection, PTextarea } from '@/components/passion'
import './accountAdvancedFields.css'

const rows = defineModel<Array<{ id: number; model: string; prompt: string }>>('rows', { required: true })
const emit = defineEmits<{ add: []; remove: [index: number] }>()
const { t } = useI18n()
const id = `account-model-prompts-${useId()}`
</script>

<template>
  <PSettingsSection class="account-settings-section account-model-prompts" :title="t('admin.accounts.modelSystemPrompts')"
    :description="t('admin.accounts.modelSystemPromptsHint')" data-testid="model-system-prompts-section">
    <div v-for="(row, index) in rows" :key="row.id" class="account-model-prompt" data-testid="model-system-prompt-row">
      <div class="account-model-prompt-heading">
        <PFormField v-slot="field" :id="`${id}-${row.id}-model`" :label="t('admin.accounts.modelSystemPromptModelPlaceholder')">
          <PInput :id="field.controlId" v-model="row.model" :placeholder="t('admin.accounts.modelSystemPromptModelPlaceholder')"
            :data-testid="`model-system-prompt-model-${index}`" />
        </PFormField>
        <PIconButton icon="trash" :label="t('admin.accounts.removeModelSystemPrompt', { model: row.model || String(index + 1) })"
          :data-testid="`remove-model-system-prompt-${index}`" @click="emit('remove', index)" />
      </div>
      <PFormField v-slot="field" :id="`${id}-${row.id}-prompt`" :label="t('admin.accounts.modelSystemPromptTextPlaceholder')">
        <PTextarea :id="field.controlId" v-model="row.prompt" :rows="5" :placeholder="t('admin.accounts.modelSystemPromptTextPlaceholder')"
          :data-testid="`model-system-prompt-text-${index}`" />
      </PFormField>
    </div>
    <PButton variant="secondary" class="account-model-prompt-add" data-testid="add-model-system-prompt" @click="emit('add')">
      <template #leading><PIcon name="plus" /></template>{{ t('admin.accounts.addModelSystemPrompt') }}
    </PButton>
  </PSettingsSection>
</template>

<style scoped>
.account-model-prompt { display: grid; min-width: 0; gap: var(--p-space-16); }
.account-model-prompt + .account-model-prompt { border-top: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-16); }
.account-model-prompt-heading { display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: var(--p-space-8); }
.account-model-prompt :deep(:is(input, textarea)) { font-family: var(--p-font-mono); }
.account-model-prompt-add { justify-self: start; max-width: 100%; }
@media (max-width: 639px) { .account-model-prompt-add { justify-self: stretch; } }
</style>
