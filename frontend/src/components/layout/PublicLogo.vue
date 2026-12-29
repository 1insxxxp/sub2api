<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { gatewayPath, isBundledLogo } from '@/components/home/gatewayMark'

const app = useAppStore()
const failed = ref('')
const logo = computed(() => sanitizeUrl(app.effectiveSiteLogo || '', { allowRelative: true, allowDataUrl: true }))
const useGateway = computed(() => !logo.value || logo.value === failed.value || isBundledLogo(logo.value))
</script>

<template>
  <svg v-if="useGateway" class="gateway-mark" viewBox="0 0 192 168" fill="currentColor" aria-hidden="true">
    <path :d="gatewayPath" />
  </svg>
  <img v-else :key="logo" :src="logo" alt="" @error="failed = logo" />
</template>

<style scoped>
.gateway-mark, img { flex: none; object-fit: contain; }
</style>
