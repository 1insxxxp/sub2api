<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { PButton, PIcon } from '@/components/passion'

const props = defineProps<{
  files: readonly File[]
  label: string
  chooseLabel: string
  emptyLabel: string
  accept: string
  help: string
  multiple?: boolean
  disabled?: boolean
}>()
const emit = defineEmits<{ select: [files: File[]] }>()
const id = useId()
const inputId = `${id}-file`
const labelId = `${id}-label`
const helpId = `${id}-help`
const input = ref<HTMLInputElement>()
const depth = ref(0)
const active = computed(() => depth.value > 0)
watch(() => props.disabled, locked => { if (locked) depth.value = 0 })

function select(files: FileList | File[] | null) {
  if (props.disabled) return
  const selected = Array.from(files || [])
  if (selected.length) emit('select', props.multiple ? selected : selected.slice(0, 1))
}
function onChange(event: Event) {
  const target = event.target as HTMLInputElement
  select(target.files)
  target.value = ''
}
function enter(event: DragEvent) {
  event.preventDefault()
  if (props.disabled) return
  depth.value++
}
function over(event: DragEvent) {
  event.preventDefault()
  if (props.disabled) return
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
}
function leave(event: DragEvent) {
  event.preventDefault()
  if (props.disabled) return
  depth.value = Math.max(0, depth.value - 1)
}
function drop(event: DragEvent) {
  event.preventDefault()
  if (props.disabled) return
  depth.value = 0
  select(event.dataTransfer?.files || null)
}
</script>

<template>
  <div class="data-import-field p-field" role="group" :aria-labelledby="labelId" :aria-disabled="disabled || undefined">
    <label :id="labelId" :for="inputId">{{ label }}</label>
    <div class="data-import-drop" :data-active="active" :data-disabled="disabled"
      @dragenter="enter" @dragover="over" @dragleave="leave" @drop="drop">
      <div class="data-import-files">
        <ul v-if="files.length" :aria-label="label">
          <li v-for="(file, index) in files" :key="index"><PIcon name="document" size="small" /><span dir="auto">{{ file.name }}</span></li>
        </ul>
        <p v-else>{{ emptyLabel }}</p>
        <p :id="helpId" class="data-import-help">{{ help }}</p>
      </div>
      <PButton :disabled="disabled" :aria-describedby="helpId" @click="input?.click()">
        <template #leading><PIcon name="upload" size="small" /></template>{{ chooseLabel }}
      </PButton>
    </div>
    <input :id="inputId" ref="input" type="file" hidden :accept="accept" :multiple="multiple" :disabled="disabled" @change="onChange" />
  </div>
</template>

<style scoped>
.data-import-field { min-inline-size: 0; }
.data-import-drop { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--p-space-16); padding: var(--p-space-16); border: 1px dashed var(--p-color-border-control); border-radius: var(--p-radius-control); background: var(--p-color-surface); }
.data-import-drop[data-active="true"] { background: var(--p-color-hover); border-color: var(--p-color-text); }
.data-import-drop[data-disabled="true"] { color: var(--p-color-text-disabled); }
.data-import-files { min-inline-size: 0; flex: 1 1 12rem; }
.data-import-files ul { display: grid; gap: var(--p-space-8); list-style: none; margin: 0; padding: 0; }
.data-import-files li { display: flex; align-items: start; gap: var(--p-space-8); }
.data-import-files li > .p-icon { flex: none; margin-block-start: var(--p-space-4); }
.data-import-files li > span { min-inline-size: 0; overflow-wrap: anywhere; }
.data-import-files p { margin: 0; overflow-wrap: anywhere; }
.data-import-files .data-import-help { margin-block-start: var(--p-space-8); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.data-import-drop > .p-button { flex: none; }
</style>
