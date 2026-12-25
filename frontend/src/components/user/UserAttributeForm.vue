<template>
  <div v-if="attributes.length" class="p-fields p-form-divider">
    <template v-for="attr in attributes" :key="attr.id">
      <fieldset v-if="attr.type === 'multi_select'" class="p-field">
        <legend>{{ attr.name }}<span v-if="attr.required" class="p-danger" aria-hidden="true"> *</span></legend>
        <div class="p-controls">
          <PCheckbox v-for="opt in attr.options" :key="opt.value" :label="opt.label" :value="opt.value"
            :model-value="isOptionSelected(attr.id, opt.value)" @update:model-value="toggleMultiSelectOption(attr.id, opt.value)" />
        </div>
        <p v-if="attr.description" class="p-help">{{ attr.description }}</p>
      </fieldset>
      <PFormField v-else v-slot="{ controlId, describedBy }" :label="attr.name" :help="attr.description" :required="attr.required">
        <div v-if="attr.type === 'number'" class="p-input">
          <input :id="controlId" :aria-describedby="describedBy" :value="localValues[attr.id]" type="number"
            :required="attr.required" :placeholder="attr.placeholder" :min="attr.validation?.min" :max="attr.validation?.max"
            @input="setValue(attr.id, ($event.target as HTMLInputElement).value)" />
        </div>
        <PTextarea v-else-if="attr.type === 'textarea'" :id="controlId" :aria-describedby="describedBy" :rows="3"
          :model-value="localValues[attr.id] ?? ''" :required="attr.required" :placeholder="attr.placeholder"
          @update:model-value="setValue(attr.id, $event)" />
        <PSelect v-else-if="attr.type === 'select'" :id="controlId" :aria-describedby="describedBy" :label="attr.name"
          :options="attr.options || []" :model-value="localValues[attr.id] ?? null" :placeholder="attr.placeholder || attr.name"
          @update:model-value="setValue(attr.id, $event ?? '')" />
        <PInput v-else :id="controlId" :aria-describedby="describedBy" :type="attr.type" :model-value="localValues[attr.id] ?? ''"
          :required="attr.required" :placeholder="attr.placeholder" @update:model-value="setValue(attr.id, $event)" />
      </PFormField>
    </template>
  </div>
  <PSpinner v-else-if="loading" label="" />
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { adminAPI } from '@/api/admin'
import type { UserAttributeDefinition, UserAttributeValuesMap } from '@/types'
import { PCheckbox, PFormField, PInput, PSelect, PSpinner, PTextarea } from '@/components/passion'

interface Props {
  userId?: number
  modelValue: UserAttributeValuesMap
}

interface Emits {
  (e: 'update:modelValue', value: UserAttributeValuesMap): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const loading = ref(false)
const attributes = ref<UserAttributeDefinition[]>([])
const localValues = ref<UserAttributeValuesMap>({})
let requestVersion = 0

const loadAttributes = async () => {
  loading.value = true
  try {
    attributes.value = await adminAPI.userAttributes.listEnabledDefinitions()
  } catch (error) {
    console.error('Failed to load attributes:', error)
  } finally {
    loading.value = false
  }
}

const loadUserValues = async () => {
  if (!props.userId) return
  const version = ++requestVersion

  try {
    const values = await adminAPI.userAttributes.getUserAttributeValues(props.userId)
    if (version !== requestVersion) return
    const valuesMap: UserAttributeValuesMap = {}
    values.forEach(v => {
      valuesMap[v.attribute_id] = v.value
    })
    localValues.value = { ...valuesMap }
    emit('update:modelValue', localValues.value)
  } catch (error) {
    console.error('Failed to load user attribute values:', error)
  }
}

const emitChange = () => {
  emit('update:modelValue', { ...localValues.value })
}

function setValue(id: number, value: string) {
  localValues.value[id] = value
  emitChange()
}

const isOptionSelected = (attrId: number, optionValue: string): boolean => {
  const value = localValues.value[attrId]
  if (!value) return false
  try {
    const arr = JSON.parse(value)
    return Array.isArray(arr) && arr.includes(optionValue)
  } catch {
    return false
  }
}

const toggleMultiSelectOption = (attrId: number, optionValue: string) => {
  let arr: string[] = []
  const value = localValues.value[attrId]
  if (value) {
    try {
      arr = JSON.parse(value)
      if (!Array.isArray(arr)) arr = []
    } catch {
      arr = []
    }
  }

  const index = arr.indexOf(optionValue)
  if (index > -1) {
    arr.splice(index, 1)
  } else {
    arr.push(optionValue)
  }

  localValues.value[attrId] = JSON.stringify(arr)
  emitChange()
}

watch(() => props.modelValue, (newVal) => {
  if (newVal && Object.keys(newVal).length > 0) {
    localValues.value = { ...newVal }
  }
}, { immediate: true })

watch(() => props.userId, (newUserId, _, onCleanup) => {
  onCleanup(() => { requestVersion++ })
  localValues.value = {}
  if (newUserId) {
    loadUserValues()
  }
}, { immediate: true })

onMounted(() => {
  loadAttributes()
})
</script>

<style scoped>
.p-controls { flex-wrap: wrap; column-gap: var(--p-space-16); }
</style>
