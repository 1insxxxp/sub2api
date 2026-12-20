<script setup lang="ts">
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
    <g v-if="scene !== 'workspace'" stroke="var(--p-color-border-control)" stroke-width="1.2" opacity=".55">
      <path d="M16 104H164M25 92h8m114 0h8M34 111h16m82 0h10" />
      <path d="M21 100v8m138-8v8M38 31h8m-4-4v8m94-10h6m-3-3v6" />
    </g>
    <WorkspaceArtwork v-if="scene === 'workspace'" />
    <g v-else-if="scene === 'empty'">
      <path class="p-art-side" d="M30 74 52 38q2-4 6-4h65q4 0 6 4l21 36v22q0 7-7 7H37q-7 0-7-7Z" />
      <path class="p-art-well" d="M40 77 58 43h65l18 34Z" />
      <g class="p-art-detail">
        <path class="p-art-paper" stroke-dasharray="4 4" d="M64 60V16h39l13 13v31Z" />
        <path d="M103 16v13h13M78 42h24m-12-8v16" stroke="var(--p-color-brand)" />
      </g>
      <path class="p-art-paper" d="M30 74h41l6 9h26l6-9h41v22q0 7-7 7H37q-7 0-7-7Z" />
      <rect x="77" y="91" width="26" height="5" rx="2" class="p-art-mark" />
      <path d="M39 91h15m-15 4h9m85-3h7" stroke-width="1.2" />
    </g>
    <g v-else-if="scene === 'search'">
      <g transform="rotate(-10 78 65)">
        <rect x="42" y="27" width="83" height="67" rx="5" class="p-art-side" />
        <path d="M51 34h17" />
      </g>
      <rect x="45" y="32" width="88" height="68" rx="5" class="p-art-paper" />
      <path class="p-art-well" d="M45 47V37q0-5 5-5h78q5 0 5 5v10Z" />
      <path d="M54 39h.1m6 0h.1m6 0h.1" stroke-width="3" />
      <path d="M56 59h35M56 69h47M56 79h27M56 89h18" stroke="var(--p-color-border-control)" />
      <g class="p-art-detail">
        <path d="m126 82 21 21" stroke-width="8" />
        <path d="m130 86 17 17" stroke="var(--p-color-brand)" stroke-width="5" />
        <circle cx="111" cy="66" r="24" class="p-art-mark" />
        <circle cx="111" cy="66" r="19" class="p-art-well" />
        <path d="M98 61q3-8 12-8" stroke="var(--p-color-surface)" stroke-width="3" />
        <path d="M104 66h14" stroke="var(--p-color-brand)" stroke-width="3" />
      </g>
    </g>
    <g v-else-if="scene === 'offline'">
      <g transform="rotate(-17 90 65)">
        <g class="p-art-left">
          <path d="M16 64h30" stroke-width="10" /><path d="M16 64h30" stroke-width="6" stroke="var(--p-color-surface-muted)" />
          <path class="p-art-side" d="M63 53h14v6H63Zm0 16h14v6H63Z" />
          <rect x="35" y="54" width="16" height="20" rx="4" class="p-art-mark" />
          <rect x="44" y="45" width="23" height="38" rx="5" class="p-art-paper" />
          <path d="M52 56v16m6-16v16" />
        </g>
        <g class="p-art-right">
          <path d="M138 64h26" stroke-width="10" /><path d="M138 64h26" stroke-width="6" stroke="var(--p-color-surface-muted)" />
          <rect x="127" y="54" width="17" height="20" rx="4" class="p-art-mark" />
          <rect x="105" y="45" width="30" height="38" rx="5" class="p-art-paper" />
          <path class="p-art-well" d="M105 46h9v36h-9Z" /><path d="M121 55h6m-6 5h6" />
        </g>
        <path class="p-art-detail" stroke="var(--p-color-danger)" stroke-width="2.6" d="m81 44-5-8m14 4V28m9 16 6-8M90 88v9m-8-12-6 7m22-7 6 7" />
      </g>
    </g>
    <g v-else-if="scene === 'complete'">
      <path class="p-art-side" d="M34 95V37q0-5 5-5h31l9 9h54q6 0 6 6v48Z" />
      <g transform="rotate(7 90 56)">
        <rect x="62" y="18" width="62" height="64" rx="4" class="p-art-paper" />
        <path d="M73 30h18m-18 8h38m-38 8h30" stroke="var(--p-color-border-control)" />
      </g>
      <path class="p-art-well" d="m34 97-5-38q-1-6 5-6h41l8 7h55q5 0 4 5l-4 32q-1 6-7 6H42q-7 0-8-6Z" />
      <path d="M46 69h20m-20 6h13" />
      <g class="p-art-detail">
        <circle cx="123" cy="80" r="26" class="p-art-mark" />
        <path class="p-art-tick" d="m111 80 8 8 16-17" stroke="var(--p-color-on-brand)" stroke-width="4" pathLength="1" />
      </g>
    </g>
    <g v-else-if="scene === 'locked'">
      <path class="p-art-side" d="M36 60h107v33q0 10-10 10H46q-10 0-10-10Z" />
      <rect x="36" y="35" width="107" height="30" rx="6" class="p-art-paper" />
      <rect x="36" y="68" width="107" height="30" rx="6" class="p-art-paper" />
      <path d="M48 50h.1m0 33h.1" stroke="var(--p-color-brand)" stroke-width="6" />
      <path d="M60 48h18m-18 5h10M60 81h17m-17 5h10" />
      <g class="p-art-detail">
        <path d="M101 57V38a16 16 0 0 1 32 0v19" stroke-width="9" />
        <path d="M101 57V38a16 16 0 0 1 32 0v19" stroke="var(--p-color-surface)" stroke-width="5" />
        <rect x="90" y="51" width="54" height="43" rx="6" class="p-art-mark" />
        <circle cx="117" cy="69" r="5" fill="var(--p-color-on-brand)" stroke="none" />
        <path d="M117 73v6" stroke="var(--p-color-on-brand)" stroke-width="4" />
      </g>
    </g>
    <g v-else-if="scene === 'missing'">
      <path class="p-art-paper" d="m25 94 13-54 35-12 33 12 33-10 15 56-43 15-38-11-43 10Z" />
      <path class="p-art-side" d="m73 28 33 12 5 61-38-11Z" />
      <path d="M43 81q-1-28 25-19t30 13q17 7 28-7" stroke="var(--p-color-brand)" stroke-width="2.5" stroke-dasharray="3 5" />
      <circle cx="43" cy="81" r="5" class="p-art-mark" />
      <g class="p-art-detail">
        <path class="p-art-well" d="M124 65q-21-19-21-32a21 21 0 1 1 42 0q0 13-21 32Z" />
        <path d="m118 27 12 12m0-12-12 12" stroke="var(--p-color-brand)" stroke-width="3" />
      </g>
    </g>
  </svg>
</template>
