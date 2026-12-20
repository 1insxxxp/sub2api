<script setup lang="ts">
import { ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import PIconButton from '../controls/PIconButton.vue'
import PDialog from '../overlays/PDialog.vue'

defineProps<{ navigationLabel: string; closeLabel: string }>()
const desktop = useMediaQuery('(min-width: 1024px)')
const opened = ref(false)
const close = () => { opened.value = false }
watch(desktop, close)
</script>

<template>
  <div class="p-shell">
    <nav v-if="desktop" class="p-sidebar" :aria-label="navigationLabel"><slot name="navigation" :close="close" /></nav>
    <PDialog v-else v-model:open="opened" side="left" :title="navigationLabel" :close-label="closeLabel" close-on-backdrop>
      <nav :aria-label="navigationLabel"><slot name="navigation" :close="close" /></nav>
    </PDialog>
    <div>
      <header class="p-header">
        <PIconButton v-if="!desktop" icon="menu" :label="navigationLabel" :aria-expanded="opened" @click="opened = true" />
        <slot name="header" />
      </header>
      <main class="p-main"><slot /></main>
    </div>
    <slot name="overlays" />
  </div>
</template>
