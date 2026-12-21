<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { gatewayPath, isBundledLogo } from '@/components/home/gatewayMark'

defineProps<{ marketing?: boolean }>()
const app = useAppStore()
const failed = ref('')
const logo = computed(() => sanitizeUrl(app.effectiveSiteLogo || '', { allowRelative: true, allowDataUrl: true }))
const source = computed(() => logo.value && logo.value !== failed.value ? logo.value : '/logo-passion-api-mark.png')
</script>

<template>
  <svg v-if="marketing && isBundledLogo(source)" class="gateway-mark" viewBox="0 0 192 168" fill="currentColor" aria-hidden="true">
    <path :d="gatewayPath" />
  </svg>
  <img v-else :src="source" alt="" @error="failed = logo" />
</template>
