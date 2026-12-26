<script setup lang="ts">
import { gatewayPath } from '@/components/home/gatewayMark'
</script>

<template>
  <g stroke-width="2">
    <path d="M28 264h424M52 52h12m-6-6v12m350 2h12m-6-6v12M152 246h8m-4-4v8m170-184h8" stroke="var(--p-color-border-control)" opacity=".5" />
    <g v-for="(line, index) in ['M132 152h20q8 0 8-8v-12q0-8 8-8h12', 'M300 192h12q8 0 8-8v-28q0-8 8-8h20']" :key="line">
      <path :d="line" stroke="var(--p-color-border-control)" stroke-width="3" />
      <path :d="line" class="p-art-signal" :class="{ 'p-art-out': index === 1 }" pathLength="1" stroke="currentColor" stroke-width="3" />
    </g>
    <rect x="24" y="92" width="108" height="120" rx="7" class="p-art-paper" />
    <path d="M24 115h108M36 104h.1m7 0h.1m7 0h.1" stroke="var(--p-color-border-control)" />
    <path d="M52 157h52m-52 16h35m-35 16h43" stroke="var(--p-color-border-control)" />
    <path d="M51 142h12m-6-6v12m37-6h12" stroke="currentColor" stroke-width="3" />
    <rect x="348" y="92" width="108" height="120" rx="7" class="p-art-paper" />
    <path d="M348 115h108M360 104h.1m7 0h.1m7 0h.1" stroke="var(--p-color-border-control)" />
    <path d="M364 135h76v27h-76Zm0 39h76v22h-76Z" class="p-art-well" />
    <path d="M375 148h.1m0 37h.1" stroke="currentColor" stroke-width="5" />
    <path d="M388 146h37m-37 39h28" stroke="var(--p-color-border-control)" />
    <g class="p-art-detail">
      <rect x="180" y="64" width="120" height="188" rx="8" class="p-art-paper" />
      <path d="M180 98h120M196 81h.1m7 0h.1m7 0h.1" stroke="var(--p-color-border-control)" />
      <path d="M188 124h104m-104 70h104m-73.5-82-30 94m94-94-30 94" opacity=".22" stroke-width="1.5" />
      <path :d="gatewayPath" transform="translate(200 124) scale(.416667)" class="p-art-mark" />
      <path d="M196 225h88m-88 12h56" stroke="var(--p-color-border-control)" />
    </g>
  </g>
</template>
