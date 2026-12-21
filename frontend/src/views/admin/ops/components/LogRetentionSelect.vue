<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PNumberInput, PSelect } from '@/components/passion'

const props = defineProps<{
  modelValue: number
  label: string
  allowForever?: boolean
}>()
const emit = defineEmits<{
  'update:modelValue': [value: number]
  validityChange: [detail: { valid: boolean }]
}>()
const { t } = useI18n()
const presets = [1, 3, 7, 14, 30, 60, 90, 180, 365]
const custom = ref(false)
const bufferValid = ref(true)
const options = computed(() => [
  ...(props.allowForever ? [{ value: 0, label: t('admin.ops.systemLogs.retentionForever') }] : []),
  ...presets.map(days => ({ value: days, label: t('admin.ops.systemLogs.retentionDaysOption', { days }) })),
  { value: 'custom' as const, label: t('admin.ops.systemLogs.retentionDaysCustom') }
])
const selection = computed(() => custom.value || !(presets.includes(props.modelValue) || (props.allowForever && props.modelValue === 0)) ? 'custom' : props.modelValue)
const valid = computed(() => selection.value === 'custom'
  ? bufferValid.value && Number.isInteger(props.modelValue) && props.modelValue >= 1 && props.modelValue <= 3650
  : true)
watch(valid, value => emit('validityChange', { valid: value }), { immediate: true, flush: 'sync' })

function select(value: string | number | null) {
  custom.value = value === 'custom'
  if (typeof value === 'number') emit('update:modelValue', value)
}
</script>

<template>
  <div class="log-retention">
    <PFormField v-slot="field" :label="label">
      <PSelect :id="field.controlId" :model-value="selection" :options="options" :label="label" @update:model-value="select" />
    </PFormField>
    <PFormField v-if="selection === 'custom'" v-slot="field" :label="`${label} · ${t('admin.ops.systemLogs.retentionDaysCustom')}`">
      <PNumberInput
        :id="field.controlId"
        :model-value="Number.isFinite(modelValue) ? modelValue : null"
        :min="1"
        :max="3650"
        :precision="0"
        required
        @update:model-value="emit('update:modelValue', $event ?? Number.NaN)"
        @validity-change="bufferValid = $event.valid"
      />
    </PFormField>
  </div>
</template>

<style scoped>
.log-retention { display: grid; gap: var(--p-space-8); min-width: 0; }
</style>
