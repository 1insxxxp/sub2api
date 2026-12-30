<script setup lang="ts">
defineProps<{ title: string; description?: string; embedded?: boolean; keepMobileIntro?: boolean }>()
</script>

<template>
  <header class="p-page-header"
    :data-mobile-intro="!embedded && description && !$slots.actions && !keepMobileIntro ? '' : undefined"
    :data-page-heading="!embedded && (description || $slots.actions) ? '' : undefined"
    :data-toolbar-heading="!embedded && !description && !$slots.actions ? '' : undefined">
    <div class="p-page-header-copy">
      <h2 v-if="embedded" class="p-page-title">{{ title }}</h2>
      <h1 v-else class="p-page-title">{{ title }}</h1>
      <p v-if="description" class="p-page-description">{{ description }}</p>
    </div>
    <div v-if="$slots.actions" class="p-actions" data-page-actions><slot name="actions" /></div>
  </header>
</template>
