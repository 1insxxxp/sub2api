<script setup lang="ts">
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
</script>

<template>
  <button class="p-motion-button" type="button" :disabled="disabled"><span><slot /></span></button>
</template>

<style scoped>
.p-motion-button { position: relative; isolation: isolate; overflow: hidden; min-height: 44px; padding: 0 18px; border: 1px solid var(--p-color-brand); border-radius: 6px; background: var(--p-color-brand); color: var(--p-color-on-brand); font: inherit; font-weight: 600; cursor: pointer; transition: transform 140ms ease, filter 140ms ease; }
.p-motion-button::before { content: ''; position: absolute; z-index: -1; inset: 0; background: currentColor; opacity: 0; transform: scale(.65); transition: transform 250ms ease-out, opacity 250ms ease-out; }
.p-motion-button:hover { filter: brightness(1.08); }
.p-motion-button:active { transform: scale(.97); }
.p-motion-button:active::before { opacity: .18; transform: scale(1); transition: none; }
.p-motion-button:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 3px; }
.p-motion-button:disabled { opacity: .5; cursor: not-allowed; }
@media (prefers-reduced-motion: reduce) { .p-motion-button, .p-motion-button::before { transition: none; } .p-motion-button:active { transform: none; } }
</style>
