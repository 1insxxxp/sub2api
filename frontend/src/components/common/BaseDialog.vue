<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="show"
        class="modal-overlay passion-ui p-form-dialog"
        v-bind="theme"
        :class="{ 'modal-neutral': neutralAppearance }"
        :style="[zIndexStyle, viewportStyle]"
        :aria-labelledby="dialogId"
        role="dialog"
        aria-modal="true"
        @keydown.tab="handleTab"
        @click.self="handleClose"
      >
        <!-- Modal panel -->
        <div
          ref="dialogRef"
          class="modal-content p-form-panel"
          :data-width="width"
          tabindex="-1"
          @click.stop
        >
          <!-- Header -->
          <header class="modal-header">
            <h3 :id="dialogId" class="modal-title">
              {{ title }}
            </h3>
            <PIconButton
              v-if="showCloseButton"
              icon="x"
              size="compact"
              :label="closeLabel"
              @click="emit('close')"
            />
          </header>

          <!-- Body -->
          <div ref="modalBodyRef" class="modal-body modal-neutral-body modal-body-scroll">
            <slot></slot>
          </div>

          <!-- Footer -->
          <footer v-if="$slots.footer" class="modal-footer admin-dialog-footer modal-neutral-footer modal-footer-wrap">
            <slot name="footer"></slot>
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script lang="ts">
let dialogIdCounter = 0
const openDialogs = new Map<string, () => number>()

function topDialogId(): string | undefined {
  let topId: string | undefined
  let highestZIndex = -Infinity
  for (const [id, getZIndex] of openDialogs) {
    const zIndex = getZIndex()
    if (zIndex >= highestZIndex) {
      highestZIndex = zIndex
      topId = id
    }
  }
  return topId
}
</script>

<script setup lang="ts">
import { computed, getCurrentInstance, watch, onMounted, onUnmounted, ref, nextTick } from 'vue'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import { cycleDialogFocus, PIconButton } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAdminAppearance } from '@/composables/useAdminAppearance'

const viewport = useVisibleViewport()
const theme = usePassionAppearance()
const globals = getCurrentInstance()?.appContext.config.globalProperties
const closeLabel = computed(() => globals?.$t?.('common.close') ?? 'Close')
const viewportStyle = computed(() => ({
  top: `${viewport.value.top}px`,
  left: `${viewport.value.left}px`,
  width: `${viewport.value.width}px`,
  height: `${viewport.value.height}px`,
  bottom: 'auto',
  right: 'auto',
  '--dialog-viewport-height': `${viewport.value.height}px`,
}))

// 生成唯一ID以避免多个对话框时ID冲突
const dialogId = `modal-title-${++dialogIdCounter}`

// 焦点管理
const dialogRef = ref<HTMLElement | null>(null)
const modalBodyRef = ref<HTMLElement | null>(null)
let previousActiveElement: HTMLElement | null = null

type DialogWidth = 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full'

interface Props {
  show: boolean
  title: string
  width?: DialogWidth
  appearance?: 'default' | 'neutral'
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  showCloseButton?: boolean
  zIndex?: number
}

interface Emits {
  (e: 'close'): void
}

const props = withDefaults(defineProps<Props>(), {
  width: 'normal',
  closeOnEscape: true,
  closeOnClickOutside: false,
  showCloseButton: true,
  zIndex: 50
})

const emit = defineEmits<Emits>()
const adminAppearance = useAdminAppearance()
const neutralAppearance = computed(() => props.appearance === 'neutral' || (props.appearance === undefined && adminAppearance.value))

// Custom z-index style (overrides the default z-50 from CSS)
const zIndexStyle = computed(() => {
  return props.zIndex !== 50 ? { zIndex: props.zIndex } : undefined
})

const handleTab = (event: KeyboardEvent) => {
  if (dialogRef.value && topDialogId() === dialogId) {
    cycleDialogFocus(event, event.currentTarget as HTMLElement, dialogRef.value)
  }
}

const handleClose = () => {
  if (props.closeOnClickOutside) {
    emit('close')
  }
}

const handleEscape = (event: KeyboardEvent) => {
  if (event.isComposing || (event.target instanceof Element && event.target.closest('dialog[open]'))) return
  if (props.show && props.closeOnEscape && event.key === 'Escape' && !event.defaultPrevented && topDialogId() === dialogId) {
    event.preventDefault()
    emit('close')
  }
}

const unregisterDialog = () => {
  const wasTopmost = topDialogId() === dialogId
  openDialogs.delete(dialogId)
  document.body.classList.toggle('modal-open', openDialogs.size > 0)
  if (wasTopmost && previousActiveElement?.isConnected) {
    previousActiveElement.focus({ preventScroll: true })
  }
  previousActiveElement = null
}

// Prevent body scroll when modal is open and manage focus
watch(
  () => props.show,
  async (isOpen) => {
    if (isOpen) {
      // 保存当前焦点元素
      previousActiveElement = document.activeElement as HTMLElement
      openDialogs.set(dialogId, () => props.zIndex)
      document.body.classList.add('modal-open')

      // 等待DOM更新后设置焦点到对话框
      await nextTick()
      if (!props.show) return
      if (modalBodyRef.value) {
        modalBodyRef.value.scrollTop = 0
      }
      if (dialogRef.value && topDialogId() === dialogId) {
        const panel = dialogRef.value
        const initial = panel.querySelector<HTMLElement>('[autofocus]:not(:disabled)')
          ?? panel.querySelector<HTMLElement>('button:enabled, a[href], input:enabled:not([type="hidden"]), select:enabled, textarea:enabled, [tabindex="0"]')
        const target = initial ?? panel
        target.focus({ preventScroll: true })
      }
    } else {
      unregisterDialog()
    }
  },
  { immediate: true }
)

onMounted(() => {
  document.addEventListener('keydown', handleEscape)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleEscape)
  unregisterDialog()
})
</script>
