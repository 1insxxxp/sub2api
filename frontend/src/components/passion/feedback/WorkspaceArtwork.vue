<script setup lang="ts">
const links = [
  'M71 123 34 142Q10 154 34 166L90 194Q110 204 90 214L72 223Q52 233 72 243L94 254Q110 262 126 254L164 235',
  'M319 208 391 244Q410 254 430 244L450 234Q470 224 450 214L401 190Q384 181 401 172L433 156Q451 147 433 138L404 123'
]
</script>

<template>
  <g stroke-width="1.8">
    <g stroke="var(--p-color-border-control)" opacity=".5" stroke-width="1.2">
      <path d="M53 201 356 50m64 145L129 50m-6 233 310-155M357 283 47 128" stroke-dasharray="3 7" />
      <path d="M49 73h12m-6-6v12M365 52h10m-5-5v10M407 269h12m-6-6v12M160 285h8m-4-4v8" />
      <path d="m94 90 46-23m196-2 34 17M161 267l55 28M268 294l54-27" />
    </g>
    <path d="M124 226 240 168 356 226 240 285Z" fill="var(--p-color-border-control)" stroke="none" opacity=".2" />
    <g v-for="(line, index) in links" :key="line">
      <path :d="line" stroke-width="10" />
      <path :d="line" stroke-width="6" stroke="var(--p-color-brand-soft)" />
      <path :d="line" class="p-art-signal" :class="{ 'p-art-out': index === 1 }" pathLength="1" stroke="var(--p-color-brand)" stroke-width="6" />
    </g>
    <g v-for="x in [71, 409]" :key="x" :transform="`translate(${x} 108)`">
      <path d="M-34 0 0-17 34 0v15L0 32l-34-17Z" class="p-art-side" />
      <path d="M0 17 34 0v15L0 32Z" class="p-art-well" />
      <path d="M-34 0 0-17 34 0 0 17Z" class="p-art-paper" />
      <path d="m-12 0 12-6 12 6-12 6Z" class="p-art-mark" />
      <path d="m-25 11 8 4m3 1 4 2m20 1 15-8" stroke-width="3" />
    </g>
    <g v-for="level in [2, 1, 0]" :key="level" :transform="`translate(0 ${level * 27})`">
      <path class="p-art-paper" d="M128 145v16q0 5 6 8l98 49q8 4 16 0l98-49q6-3 6-8v-16Z" />
      <path class="p-art-side" d="M240 198v22q4 0 8-2l98-49q6-3 6-8v-16Z" />
      <path class="p-art-paper" d="M134 139 232 90q8-4 16 0l98 49q12 6 0 12l-98 49q-8 4-16 0l-98-49q-12-6 0-12Z" />
      <g transform="matrix(1 .5 0 1 140 161)">
        <rect x="0" y="-3" width="23" height="7" rx="2" class="p-art-mark" />
        <path d="M32 0h.1m7 0h.1m7 0h.1" stroke-width="3.5" stroke="var(--p-color-brand)" />
        <path d="M62 0h22" />
      </g>
      <g transform="matrix(1 -.5 0 1 255 205)">
        <path v-for="i in 9" :key="i" :d="`M${i*5} -4v8`" />
        <rect x="58" y="-4" width="26" height="8" rx="2" fill="currentColor" />
        <path d="M64 0h7m5 0h2" stroke="var(--p-color-surface)" />
      </g>
    </g>
    <path class="p-art-well" d="M174 145 240 112 306 145 240 178Z" />
    <path stroke="var(--p-color-brand)" d="M194 145 240 122 286 145 240 168ZM149 145h25m132 0h25m-91 33v13" />
    <g stroke="var(--p-color-brand)" stroke-dasharray="3 5">
      <path d="M188 91v46m104-46v46m-52-23v46" />
    </g>
    <g class="p-art-detail">
      <path class="p-art-well" d="M169 69v19q0 5 5 8l58 29q8 4 16 0l58-29q5-3 5-8V69Z" />
      <path class="p-art-side" d="M240 105v22q4 0 8-2l58-29q5-3 5-8V69Z" />
      <path class="p-art-mark" stroke="var(--p-color-brand)" d="M174 64 232 35q8-4 16 0l58 29q10 5 0 10l-58 29q-8 4-16 0l-58-29q-10-5 0-10Z" />
      <g transform="matrix(1 .5 -1 .5 240 69)" stroke="var(--p-color-on-brand)">
        <rect x="-30" y="-30" width="60" height="60" rx="7" opacity=".52" />
        <path d="M-11 17v-34H4a10 10 0 0 1 0 20h-15" stroke-width="7" />
      </g>
      <path d="m180 86 13 6.5m5 2.5 5 2.5m78 0 20-10" stroke="var(--p-color-brand)" stroke-width="3" />
    </g>
  </g>
</template>
