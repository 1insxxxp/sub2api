<script setup lang="ts">
import { gatewayPath } from '@/components/home/gatewayMark'
import type { IllustrationScene } from '../types'
import WorkspaceArtwork from './WorkspaceArtwork.vue'

withDefaults(defineProps<{
  scene: IllustrationScene; size?: 'small' | 'default' | 'large'; label?: string; animated?: boolean
}>(), { size: 'default', animated: true })
</script>

<template>
  <svg class="p-illustration" :data-scene="scene" :data-size="size" :data-animated="animated"
    :viewBox="scene === 'workspace' ? '0 0 480 320' : '0 0 180 128'" width="144" height="102.4" fill="none" stroke="currentColor" stroke-width="1.7"
    stroke-linejoin="round" stroke-linecap="round" focusable="false" :aria-hidden="!label || undefined"
    :role="label ? 'img' : undefined" :aria-label="label || undefined">
    <WorkspaceArtwork v-if="scene === 'workspace'" />
    <g v-else :transform="scene === 'empty' ? undefined : 'translate(-6 0)'">
      <!-- The guides follow the cap, baseline and slant of the 192 × 168 mark. -->
      <g stroke-width="1" opacity=".22">
        <path d="M30 30h120M30 97.2h120" />
        <path d="M78 16 47.5 111M139.5 16 109 111" />
        <path stroke-dasharray="2 4" d="M40 47.2h100M40 77.2h100" />
        <path d="M33 60h8m-4-4v8m98 0h8m-4-4v8" />
      </g>
      <g transform="translate(52 30) scale(.4)">
        <path :d="gatewayPath" class="p-art-mark" :class="{ 'p-art-detail': scene === 'empty' }" />
      </g>
      <g v-if="scene !== 'empty'" transform="translate(125 87)" stroke-width="3">
        <g v-if="scene === 'search'" class="p-art-detail">
          <path d="m6 6 12 12" stroke-width="5" />
          <circle cx="-4" cy="-4" r="14" class="p-art-paper" />
          <path d="M-9-4H1" />
        </g>
        <g v-else-if="scene === 'offline'">
          <circle r="21" class="p-art-paper" stroke="none" />
          <path class="p-art-left" d="M-6 6h-5a6 6 0 0 1 0-12h5" />
          <path class="p-art-right" d="M6-6h5a6 6 0 0 1 0 12H6" />
          <path class="p-art-detail" d="M4-12-4 12" stroke="var(--p-color-danger)" />
        </g>
        <g v-else-if="scene === 'complete'">
          <circle r="18" class="p-art-paper" />
          <path class="p-art-detail p-art-tick" d="m-8 0 5 5 11-11" pathLength="1" />
        </g>
        <g v-else-if="scene === 'locked'" class="p-art-detail">
          <path d="M-9-4v-6a9 9 0 0 1 18 0v6" class="p-art-paper" />
          <rect x="-14" y="-5" width="28" height="22" rx="4" class="p-art-paper" />
          <path d="M0 4v4" stroke-width="4" />
        </g>
        <g v-else-if="scene === 'missing'" class="p-art-detail">
          <circle r="18" class="p-art-paper" />
          <path d="M-6-5a6 6 0 1 1 9 5Q0 2 0 4M0 10h.01" />
        </g>
      </g>
    </g>
  </svg>
</template>
