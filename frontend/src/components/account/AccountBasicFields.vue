<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput, PTextarea } from '@/components/passion'

withDefaults(defineProps<{
  nameLabel: string; nameTour?: string; namePlaceholder?: string
  nameRequired?: boolean; nameHint?: string
}>(), { nameRequired: true })
const name = defineModel<string>('name', { required: true })
const notes = defineModel<string>('notes', { required: true })
const { t } = useI18n()
const id = `account-basic-${useId()}`
</script>

<template>
  <div class="account-basic-fields">
    <div class="p-field">
      <div class="account-name-heading">
        <label :for="`${id}-name`">{{ nameLabel }}<span v-if="nameRequired" class="p-danger" aria-hidden="true"> *</span></label>
        <slot name="name-action" />
      </div>
      <PInput :id="`${id}-name`" v-model="name" type="text" :required="nameRequired"
        :placeholder="namePlaceholder" :data-tour="nameTour" :aria-describedby="nameHint ? `${id}-hint` : undefined" />
      <span v-if="nameHint" :id="`${id}-hint`" class="p-help">{{ nameHint }}</span>
    </div>
    <PFormField v-slot="field" :id="`${id}-notes`" :label="t('admin.accounts.notes')" :help="t('admin.accounts.notesHint')">
      <PTextarea :id="field.controlId" v-model="notes" :rows="3" :placeholder="t('admin.accounts.notesPlaceholder')" :aria-describedby="field.describedBy" />
    </PFormField>
  </div>
</template>

<style scoped>
.account-basic-fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); }
.account-name-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--p-space-8); min-width: 0; }
.account-name-heading label { overflow-wrap: anywhere; }
</style>
