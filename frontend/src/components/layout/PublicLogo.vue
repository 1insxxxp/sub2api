<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { bundledLogoAsset } from '@/utils/bundledLogo.mjs'

const app = useAppStore()
const failed = ref('')
const logo = computed(() => sanitizeUrl(app.effectiveSiteLogo || '', { allowRelative: true, allowDataUrl: true }))
const source = computed(() => {
  const bundled = bundledLogoAsset(logo.value)
  if (bundled) return bundled
  if (logo.value && logo.value !== failed.value) return logo.value
  return '/logo-passion-api-mark.svg'
})

function handleError(): void {
  failed.value = source.value
}
</script>

<template>
  <img :key="source" :src="source" alt="" @error="handleError" />
</template>

<style scoped>
img { flex: none; object-fit: contain; }
</style>
