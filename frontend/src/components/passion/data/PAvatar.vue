<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  src?: string; name: string; size?: 24 | 32 | 40 | 48; decorative?: boolean; fallback?: string
}>(), { size: 32, decorative: true })
const emit = defineEmits<{ error: [] }>()
const failed = ref(false)
const loaded = ref(false)
const initials = computed(() => {
  const text = props.fallback?.trim() || props.name.trim() || '?'
  const words = text.split(/\s+/)
  const first = Array.from(words[0])[0]
  return words.length > 1 ? first + Array.from(words[words.length - 1])[0] : Array.from(text).slice(0, 2).join('')
})
watch(() => props.src, () => { failed.value = false; loaded.value = false })
function onError() {
  if (failed.value) return
  failed.value = true
  emit('error')
}
</script>

<template>
  <span class="p-avatar" :data-size="size" :style="{ width: `${size}px`, height: `${size}px` }" :aria-hidden="decorative || undefined"
    :role="!decorative && (!src || failed) ? 'img' : undefined" :aria-label="!decorative && (!src || failed) ? name : undefined">
    <span v-if="!loaded || failed" aria-hidden="true">{{ initials }}</span>
    <img v-if="src && !failed" :key="src" :src="src" :alt="decorative ? '' : name" :width="size" :height="size"
      :style="{ opacity: loaded ? 1 : 0 }" referrerpolicy="no-referrer" @load="loaded = true" @error="onError" />
  </span>
</template>
