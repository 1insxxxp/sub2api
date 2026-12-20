<script setup lang="ts">
import { computed, useId } from 'vue'

const props = defineProps<{ label: string; id?: string; help?: string; error?: string; required?: boolean }>()
const generated = useId()
const controlId = computed(() => props.id || `p-control-${generated}`)
const describedBy = computed(() => props.error || props.help ? `${controlId.value}-message` : undefined)
</script>

<template>
  <div class="p-field">
    <label :for="controlId">{{ label }}<span v-if="required" class="p-danger" aria-hidden="true"> *</span></label>
    <slot :control-id="controlId" :described-by="describedBy" :invalid="!!error" />
    <span v-if="error || help" :id="describedBy" class="p-help" :class="{ 'p-danger': error }"
      :role="error ? 'alert' : undefined">{{ error || help }}</span>
  </div>
</template>
