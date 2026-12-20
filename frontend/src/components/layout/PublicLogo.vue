<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const app = useAppStore()
const failed = ref('')
const logo = computed(() => sanitizeUrl(app.effectiveSiteLogo || '', { allowRelative: true, allowDataUrl: true }))
</script>

<template>
  <img :src="logo && logo !== failed ? logo : '/logo-passion-api-mark.png'" alt="" @error="failed = logo" />
</template>
