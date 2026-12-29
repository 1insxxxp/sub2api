<script lang="ts">
import { Comment, Fragment, Text, cloneVNode, computed, defineComponent, h, nextTick, onBeforeUnmount, ref, useId, watch, type ComponentPublicInstance, type PropType, type VNode } from 'vue'
import type { Placement } from '../types'
import { tooltipPosition } from './tooltipPosition'

const groups = new WeakMap<Document, { lastClosed: number | null; current?: { close: () => void } }>()

function delay(value: number, fallback: number) {
  return Number.isFinite(value) ? Math.max(0, value) : fallback
}

function singleTrigger(nodes: VNode[]): VNode | undefined {
  const elements = nodes.flatMap(node => node.type === Fragment && Array.isArray(node.children)
    ? node.children as VNode[] : [node]).filter(node => node.type !== Comment && !(node.type === Text && !String(node.children).trim()))
  return elements.length === 1 && elements[0].type !== Text ? elements[0] : undefined
}

export default defineComponent({
  name: 'PTooltip',
  inheritAttrs: false,
  props: {
    content: { type: String, required: true },
    placement: { type: String as PropType<Placement>, default: 'top' },
    disabled: Boolean,
    openDelay: { type: Number, default: 300 },
    closeDelay: { type: Number, default: 80 },
  },
  emits: { 'update:open': (_value: boolean) => true },
  setup(props, { slots, emit, expose }) {
    const id = useId()
    const anchor = ref<HTMLElement>()
    const panel = ref<HTMLElement>()
    const open = ref(false)
    const pending = ref(false)
    const ready = ref(false)
    const supportsPopover = ref(false)
    const actualPlacement = ref(props.placement as string)
    const enabled = computed(() => !props.disabled && props.content.trim().length > 0)
    let openTimer: ReturnType<typeof setTimeout> | undefined
    let closeTimer: ReturnType<typeof setTimeout> | undefined
    let hovered = false
    let panelHovered = false
    let focused = false
    let suppressed = false
    let touchAt: number | null = null
    let disposed = false
    const owner = { close: () => close() }

    function group() {
      const doc = anchor.value?.ownerDocument
      if (!doc) return
      let result = groups.get(doc)
      if (!result) { result = { lastClosed: null }; groups.set(doc, result) }
      return result
    }
    function clearTimers() {
      clearTimeout(openTimer)
      clearTimeout(closeTimer)
      openTimer = closeTimer = undefined
      pending.value = false
    }
    function close() {
      clearTimers()
      panelHovered = false
      if (!open.value) return
      open.value = false
      ready.value = false
      const state = group()
      if (state?.current === owner) { state.current = undefined; state.lastClosed = Date.now() }
      if (panel.value?.isConnected) panel.value.hidePopover?.()
      if (!disposed) emit('update:open', false)
    }
    function dismiss() { suppressed = true; close() }
    function usable() {
      const element = anchor.value
      return enabled.value && supportsPopover.value && element?.isConnected && !element.ownerDocument.hidden
        && !element.matches(':disabled, [aria-disabled="true"]') && !element.closest('[hidden], [inert], [aria-hidden="true"]')
    }
    async function show() {
      clearTimers()
      if (disposed || suppressed || !usable() || (!hovered && !focused)) return
      const state = group()
      if (state?.current !== owner) state?.current?.close()
      if (state) state.current = owner
      if (open.value) return
      open.value = true
      ready.value = false
      emit('update:open', true)
      await nextTick()
      const element = anchor.value
      const tip = panel.value
      if (!open.value || !element || !tip?.isConnected) return
      try { tip.showPopover?.() } catch { return close() }
      const win = element.ownerDocument.defaultView
      if (!win) return close()
      const viewport = win.visualViewport
      const bounds = { left: viewport?.offsetLeft ?? 0, top: viewport?.offsetTop ?? 0,
        width: viewport?.width ?? win.innerWidth, height: viewport?.height ?? win.innerHeight }
      tip.style.maxWidth = `${Math.max(0, Math.min(280, bounds.width - 16))}px`
      tip.style.maxHeight = `${Math.max(0, bounds.height - 16)}px`
      const rect = tip.getBoundingClientRect()
      const position = tooltipPosition(element.getBoundingClientRect(), rect, bounds, props.placement,
        win.getComputedStyle(element).direction === 'rtl')
      tip.style.left = `${position.left}px`
      tip.style.top = `${position.top}px`
      actualPlacement.value = position.placement
      ready.value = true
    }
    function scheduleOpen(immediate = false) {
      clearTimers()
      if (suppressed || !usable()) return
      const state = group()
      const warm = !!state?.current || (state?.lastClosed != null && Date.now() - state.lastClosed < 1000)
      const wait = immediate || warm ? 0 : delay(props.openDelay, 300)
      if (!wait) { void show(); return }
      pending.value = true
      openTimer = setTimeout(() => void show(), wait)
    }
    function scheduleClose() {
      clearTimers()
      if (hovered || panelHovered || focused) return
      closeTimer = setTimeout(close, delay(props.closeDelay, 80))
    }
    function enter(event: PointerEvent) {
      if (event.pointerType === 'touch') return
      hovered = true
      scheduleOpen()
    }
    function leave(event: PointerEvent) {
      if (event.pointerType === 'touch') return
      hovered = false
      suppressed = false
      scheduleClose()
    }
    function focus() {
      if (!focused && !hovered && (touchAt === null || Date.now() - touchAt >= 800)) suppressed = false
      focused = true
      if (touchAt !== null && Date.now() - touchAt < 800) return
      scheduleOpen(true)
    }
    function blur(event: FocusEvent) {
      if (anchor.value?.contains(event.relatedTarget as Node)) return
      focused = false
      suppressed = false
      if (!hovered && !panelHovered) close()
    }
    function pointerDown(event: PointerEvent) {
      if (event.pointerType === 'touch') touchAt = Date.now()
      dismiss()
    }
    function setAnchor(value: Element | ComponentPublicInstance | null) {
      const element = value && ('$el' in value ? value.$el : value)
      const next = element instanceof HTMLElement ? element : undefined
      if (anchor.value !== next) {
        close()
        anchor.value = next
        supportsPopover.value = typeof next?.showPopover === 'function'
        hovered = focused = suppressed = false
      }
    }
    watch(() => [props.content, props.disabled, props.placement], dismiss)
    watch(() => open.value || pending.value, (active, _, cleanup) => {
      const element = anchor.value
      const doc = element?.ownerDocument
      const win = doc?.defaultView
      if (!active || !element || !doc || !win) return
      const scrolled = (event: Event) => { if (!panel.value?.contains(event.target as Node)) dismiss() }
      const keydown = (event: KeyboardEvent) => {
        if (event.key !== 'Escape') return
        const wasOpen = open.value
        dismiss()
        // Consume the first Escape even inside a dialog. This lets the user
        // dismiss the tooltip before the dialog itself handles Escape.
        if (wasOpen) {
          event.preventDefault()
          event.stopPropagation()
        }
      }
      const outside = (event: Event) => {
        if (!element.contains(event.target as Node) && !panel.value?.contains(event.target as Node)) dismiss()
      }
      const visibility = () => { if (doc.hidden) dismiss() }
      doc.addEventListener('scroll', scrolled, true)
      doc.addEventListener('keydown', keydown, true)
      doc.addEventListener('pointerdown', outside, true)
      doc.addEventListener('visibilitychange', visibility)
      win.addEventListener('resize', dismiss)
      win.visualViewport?.addEventListener('resize', dismiss)
      win.visualViewport?.addEventListener('scroll', dismiss)
      const observer = new MutationObserver(() => { if (!usable()) dismiss() })
      observer.observe(element, { attributes: true, attributeFilter: ['disabled', 'aria-disabled', 'hidden'] })
      for (let parent = element.parentElement; parent; parent = parent.parentElement) {
        observer.observe(parent, { attributes: true, attributeFilter: ['hidden', 'inert', 'aria-hidden'] })
      }
      cleanup(() => {
        doc.removeEventListener('scroll', scrolled, true)
        doc.removeEventListener('keydown', keydown, true)
        doc.removeEventListener('pointerdown', outside, true)
        doc.removeEventListener('visibilitychange', visibility)
        win.removeEventListener('resize', dismiss)
        win.visualViewport?.removeEventListener('resize', dismiss)
        win.visualViewport?.removeEventListener('scroll', dismiss)
        observer.disconnect()
      })
    }, { flush: 'post' })
    onBeforeUnmount(() => { disposed = true; close() })
    expose({ dismiss })

    return () => {
      const describedBy = enabled.value && open.value ? id : undefined
      const nodes = slots.trigger?.({ describedBy }) ?? []
      const trigger = singleTrigger(nodes)
      if (!trigger) return h(Fragment, nodes)
      const description = [...new Set([trigger.props?.['aria-describedby'], describedBy].filter(Boolean).join(' ').split(/\s+/).filter(Boolean))].join(' ') || undefined
      const node = cloneVNode(trigger, {
        ref: setAnchor, 'aria-describedby': description,
        ...(!supportsPopover.value && enabled.value ? { title: props.content } : {}),
        onPointerenter: enter, onPointerleave: leave, onPointerdown: pointerDown,
        onFocusin: focus, onFocusout: blur,
      }, true)
      return h(Fragment, [node, open.value && h('span', {
        id, ref: panel, class: 'p-tooltip', role: 'tooltip', popover: 'manual',
        'data-ready': ready.value, 'data-placement': actualPlacement.value,
        onPointerenter: () => { panelHovered = true; clearTimers() },
        onPointerleave: () => { panelHovered = false; scheduleClose() },
        onToggle: (event: Event & { newState?: string }) => {
          if (event.target === panel.value && event.newState === 'closed' && open.value) dismiss()
        },
      }, props.content)])
    }
  },
})
</script>

<style scoped>
.p-tooltip { position: fixed; inset: auto; z-index: var(--p-layer-popover); box-sizing: border-box; margin: 0; padding: var(--p-space-6) var(--p-space-8); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-raised); color: var(--p-color-text); box-shadow: var(--p-color-shadow-popover); font: var(--p-type-caption); overflow: auto; overflow-wrap: anywhere; white-space: normal; }
.p-tooltip[data-ready='false'] { visibility: hidden; }
</style>
