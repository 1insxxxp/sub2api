<script setup lang="ts">
defineProps<{ title: string; description?: string; dirty?: boolean; saving?: boolean }>()
</script>

<template>
  <section class="p-settings" :data-dirty="dirty" :aria-busy="saving">
    <div><h2>{{ title }}</h2><p v-if="description">{{ description }}</p></div>
    <div class="p-fields"><slot /><div v-if="$slots.actions" class="p-actions"><slot name="actions" /></div></div>
  </section>
</template>
