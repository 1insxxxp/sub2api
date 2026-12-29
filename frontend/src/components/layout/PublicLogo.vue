<script setup lang="ts">
import { gatewayPath } from '@/components/home/gatewayMark'
</script>

<template>
  <svg class="gateway-mark" viewBox="0 0 192 168" fill="currentColor" aria-hidden="true">
    <path :d="gatewayPath" />
  </svg>
</template>

<style scoped>
.gateway-mark { flex: none; display: block; object-fit: contain; }
</style>
