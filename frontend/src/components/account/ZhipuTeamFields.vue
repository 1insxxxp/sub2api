<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PIcon, PInput, PSettingsSection } from '@/components/passion'
import './accountAdvancedFields.css'

const organization = defineModel<string>('organization', { required: true })
const project = defineModel<string>('project', { required: true })
const { t } = useI18n()
const id = `zhipu-team-${useId()}`
</script>

<template>
  <PSettingsSection v-slot="section" class="account-settings-section zhipu-team-fields"
    :title="t('admin.accounts.cnProviders.zhipuTeam.title')"
    :description="t('admin.accounts.cnProviders.zhipuTeam.hint')">
    <div class="account-settings-fields">
      <PFormField v-slot="field" :id="`${id}-organization`" :label="t('admin.accounts.cnProviders.zhipuTeam.organization')">
        <PInput :id="field.controlId" v-model="organization" type="text" :aria-describedby="section.controlAttrs['aria-describedby']"
          :placeholder="t('admin.accounts.cnProviders.zhipuTeam.organizationPlaceholder')" data-testid="zhipu-organization" />
      </PFormField>
      <PFormField v-slot="field" :id="`${id}-project`" :label="t('admin.accounts.cnProviders.zhipuTeam.project')">
        <PInput :id="field.controlId" v-model="project" type="text" :aria-describedby="section.controlAttrs['aria-describedby']"
          :placeholder="t('admin.accounts.cnProviders.zhipuTeam.projectPlaceholder')" data-testid="zhipu-project" />
      </PFormField>
    </div>
    <details class="zhipu-team-help">
      <summary>{{ t('admin.accounts.cnProviders.zhipuTeam.help.title') }}<PIcon name="chevronDown" size="small" /></summary>
      <ol>
        <li v-for="step in [1, 2, 3, 4]" :key="step">{{ t(`admin.accounts.cnProviders.zhipuTeam.help.step${step}`) }}</li>
      </ol>
      <code>{{ t('admin.accounts.cnProviders.zhipuTeam.help.example') }}</code>
    </details>
  </PSettingsSection>
</template>

<style scoped>
.zhipu-team-fields { min-width: 0; }
summary { display: flex; align-items: center; gap: var(--p-space-8); width: fit-content; max-width: 100%; min-height: var(--p-size-touch-target); list-style: none; cursor: pointer; font: var(--p-type-label); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
summary::-webkit-details-marker { display: none; }
summary:hover { color: var(--p-color-text); }
summary:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
summary .p-icon { flex: none; transition: transform var(--p-motion-feedback); }
details[open] summary .p-icon { transform: rotate(180deg); }
ol { display: grid; gap: var(--p-space-8); margin-block: var(--p-space-8) var(--p-space-12); padding-inline-start: var(--p-space-20); list-style: decimal; font: var(--p-type-body); color: var(--p-color-text-secondary); }
li, code { overflow-wrap: anywhere; }
code { display: block; font: var(--p-type-caption); font-family: var(--p-font-mono); color: var(--p-color-text); user-select: all; }
@media (prefers-reduced-motion: reduce) { summary .p-icon { transition: none; } }
</style>
