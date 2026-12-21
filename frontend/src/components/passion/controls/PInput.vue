<script setup lang="ts">
import { ref } from 'vue'

defineOptions({ inheritAttrs: false })
const value = defineModel<string>({ required: true })
const input = ref<HTMLInputElement>()
defineExpose({ focus: () => input.value?.focus(), select: () => input.value?.select() })
</script>

<template>
  <div class="p-input" @click.self="input?.focus()">
    <slot name="prefix" />
    <input ref="input" v-model="value" v-bind="$attrs" />
    <slot name="suffix" />
  </div>
</template>
