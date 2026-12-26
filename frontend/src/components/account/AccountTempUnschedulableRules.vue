<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PNumberInput, PRadioGroup, PSettingsSection, PSwitch } from '@/components/passion'
import type { TempUnschedRuleForm } from './AccountTempUnschedulableRules.types'
import './accountAdvancedFields.css'

defineProps<{
  presets: readonly { label: string; rule: TempUnschedRuleForm }[]
  ruleKey: (rule: TempUnschedRuleForm) => string
}>()
const enabled = defineModel<boolean>('enabled', { required: true })
const rules = defineModel<TempUnschedRuleForm[]>('rules', { required: true })
const emit = defineEmits<{
  add: [preset?: TempUnschedRuleForm]
  move: [index: number, direction: number]
  remove: [index: number]
}>()
const { t } = useI18n()
const instanceId = useId()
const scopeOptions = computed(() => ([
  { value: 'model' as const, label: t('admin.accounts.tempUnschedulable.scopeModel'), description: t('admin.accounts.tempUnschedulable.scopeModelDesc') },
  { value: 'account' as const, label: t('admin.accounts.tempUnschedulable.scopeAccount'), description: t('admin.accounts.tempUnschedulable.scopeAccountDesc') },
]))
</script>

<template>
  <PSettingsSection class="account-settings-section account-temp-rules" :title="t('admin.accounts.tempUnschedulable.title')"
    :description="t('admin.accounts.tempUnschedulable.hint')" data-testid="temp-unsched-rules-section">
    <template #aside>
      <PSwitch v-model="enabled" :label="t('admin.accounts.tempUnschedulable.title')" hide-label />
    </template>
    <template v-if="enabled">
      <PInlineAlert tone="neutral">{{ t('admin.accounts.tempUnschedulable.notice') }}</PInlineAlert>
      <div class="account-temp-presets">
        <PButton v-for="preset in presets" :key="preset.label" variant="secondary" size="compact" @click="emit('add', preset.rule)">
          <template #leading><PIcon name="plus" /></template>{{ preset.label }}
        </PButton>
      </div>
      <section v-for="(rule, index) in rules" :key="ruleKey(rule)" class="account-temp-rule"
        :aria-labelledby="`${instanceId}-${ruleKey(rule)}-title`" data-testid="temp-unsched-rule">
        <header class="account-temp-rule-heading">
          <h3 :id="`${instanceId}-${ruleKey(rule)}-title`">{{ t('admin.accounts.tempUnschedulable.ruleIndex', { index: index + 1 }) }}</h3>
          <div class="account-temp-rule-actions">
            <PIconButton icon="chevronUp" :label="t('admin.accounts.tempUnschedulable.moveUp', { index: index + 1 })"
              :disabled="index === 0" data-testid="temp-unsched-move-up" @click="emit('move', index, -1)" />
            <PIconButton icon="chevronDown" :label="t('admin.accounts.tempUnschedulable.moveDown', { index: index + 1 })"
              :disabled="index === rules.length - 1" data-testid="temp-unsched-move-down" @click="emit('move', index, 1)" />
            <PIconButton icon="trash" :label="t('admin.accounts.tempUnschedulable.removeRule', { index: index + 1 })"
              data-testid="temp-unsched-remove" @click="emit('remove', index)" />
          </div>
        </header>
        <div class="account-settings-fields">
          <PNumberInput v-model="rule.error_code" :label="t('admin.accounts.tempUnschedulable.errorCode')" :min="100" :max="599" :precision="0"
            :placeholder="t('admin.accounts.tempUnschedulable.errorCodePlaceholder')" data-testid="temp-unsched-error-code" />
          <PNumberInput v-model="rule.duration_minutes" :label="t('admin.accounts.tempUnschedulable.durationMinutes')" :min="1" :precision="0"
            :placeholder="t('admin.accounts.tempUnschedulable.durationPlaceholder')" data-testid="temp-unsched-duration" />
        </div>
        <PRadioGroup v-model="rule.scope" :label="t('admin.accounts.tempUnschedulable.scope')" :options="scopeOptions"
          :help="t('admin.accounts.tempUnschedulable.scopeHint')" orientation="horizontal" data-testid="temp-unsched-scope" />
        <PFormField v-slot="field" :label="t('admin.accounts.tempUnschedulable.keywords')" :help="t('admin.accounts.tempUnschedulable.keywordsHint')">
          <PInput :id="field.controlId" v-model="rule.keywords" :aria-describedby="field.describedBy"
            :placeholder="t('admin.accounts.tempUnschedulable.keywordsPlaceholder')" data-testid="temp-unsched-keywords" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.accounts.tempUnschedulable.description')">
          <PInput :id="field.controlId" v-model="rule.description" :aria-describedby="field.describedBy"
            :placeholder="t('admin.accounts.tempUnschedulable.descriptionPlaceholder')" data-testid="temp-unsched-description" />
        </PFormField>
      </section>
      <PButton variant="secondary" class="account-temp-add" data-testid="temp-unsched-add" @click="emit('add')">
        <template #leading><PIcon name="plus" /></template>{{ t('admin.accounts.tempUnschedulable.addRule') }}
      </PButton>
    </template>
  </PSettingsSection>
</template>

<style scoped>
.account-temp-presets { display: flex; flex-wrap: wrap; gap: var(--p-space-8); min-width: 0; }
.account-temp-rule { display: grid; min-width: 0; gap: var(--p-space-16); padding-block: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); }
.account-temp-rule-heading { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); min-width: 0; }
.account-temp-rule-heading h3 { margin: 0; min-width: 0; font: var(--p-type-label); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.account-temp-rule-actions { display: flex; flex-shrink: 0; gap: var(--p-space-2); }
.account-temp-add { justify-self: start; max-width: 100%; }
@media (max-width: 639px) { .account-temp-add { justify-self: stretch; } }
</style>
