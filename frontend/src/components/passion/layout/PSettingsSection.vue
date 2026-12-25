<script setup lang="ts">
import { useId } from 'vue'

withDefaults(defineProps<{
  title: string
  description?: string
  dirty?: boolean
  saving?: boolean
  layout?: 'split' | 'panel'
}>(), { layout: 'split' })
const headingId = useId()
const descriptionId = `${headingId}-description`
</script>

<template>
  <section class="p-settings" :data-layout="layout" :aria-labelledby="headingId" :data-dirty="dirty" :aria-busy="saving">
    <div class="p-settings-heading">
      <h2 :id="headingId">{{ title }}</h2>
      <p v-if="description" :id="descriptionId">{{ description }}</p>
      <div v-if="$slots.aside" class="p-settings-aside"><slot name="aside" /></div>
    </div>
    <div v-if="$slots.default || ($slots.actions && layout === 'split')" class="p-fields">
      <slot :control-attrs="{ 'aria-labelledby': headingId, 'aria-describedby': description ? descriptionId : undefined }" />
      <div v-if="$slots.actions && layout === 'split'" class="p-actions"><slot name="actions" /></div>
    </div>
    <footer v-if="$slots.actions && layout === 'panel'" class="p-actions"><slot name="actions" /></footer>
  </section>
</template>
