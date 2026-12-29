import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PIconButton, PTooltip } from '../index'
import { tooltipPosition } from '../overlays/tooltipPosition'

const popover = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'showPopover')
const hidePopover = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'hidePopover')
const wrappers: VueWrapper[] = []
let clock = 0

function render(props: Record<string, unknown> = {}, trigger = () => h('button', { type: 'button' }, 'Refresh')) {
  const wrapper = mount(PTooltip, {
    props: { content: 'Keep the current filters', ...props }, slots: { trigger }, attachTo: document.body,
  })
  wrappers.push(wrapper)
  return wrapper
}

async function pointer(element: Element, type: string, pointerType = 'mouse') {
  const event = new Event(type, { bubbles: type !== 'pointerenter' && type !== 'pointerleave' })
  Object.defineProperty(event, 'pointerType', { value: pointerType })
  element.dispatchEvent(event)
  await nextTick()
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(clock += 10000)
  Object.defineProperty(HTMLElement.prototype, 'showPopover', { configurable: true, value: vi.fn() })
  Object.defineProperty(HTMLElement.prototype, 'hidePopover', { configurable: true, value: vi.fn() })
})

afterEach(() => {
  wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  vi.clearAllTimers()
  vi.useRealTimers()
  if (popover) Object.defineProperty(HTMLElement.prototype, 'showPopover', popover)
  else Reflect.deleteProperty(HTMLElement.prototype, 'showPopover')
  if (hidePopover) Object.defineProperty(HTMLElement.prototype, 'hidePopover', hidePopover)
  else Reflect.deleteProperty(HTMLElement.prototype, 'hidePopover')
  document.body.replaceChildren()
})

describe('PTooltip', () => {
  it('waits on first hover and links the explanation only while open', async () => {
    const wrapper = render()
    const button = wrapper.get('button')
    await pointer(button.element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(299)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(1)
    const tip = wrapper.get('[role=tooltip]')
    expect(button.attributes('aria-describedby')).toBe(tip.attributes('id'))
    expect(tip.attributes('data-ready')).toBe('true')
    expect(tip.attributes('popover')).toBe('manual')
    expect(HTMLElement.prototype.showPopover).toHaveBeenCalledOnce()
    await pointer(button.element, 'pointerleave')
    await vi.advanceTimersByTimeAsync(80)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    expect(button.attributes('aria-describedby')).toBeUndefined()
  })

  it('does not intercept Escape after tabbing away from a keyboard hint', async () => {
    const wrapper = render()
    const button = wrapper.get('button').element
    button.focus()
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    button.blur()
    const escape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    document.dispatchEvent(escape)
    expect(escape.defaultPrevented).toBe(false)
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('opens on focus immediately and consumes Escape while keeping focus', async () => {
    vi.setSystemTime(0)
    const wrapper = render()
    const button = wrapper.get('button')
    button.element.focus()
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    const event = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    const bubble = vi.fn()
    document.addEventListener('keydown', bubble)
    button.element.dispatchEvent(event)
    await nextTick()
    document.removeEventListener('keydown', bubble)
    expect(event.defaultPrevented).toBe(true)
    expect(bubble).not.toHaveBeenCalled()
    expect(document.activeElement).toBe(button.element)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    await pointer(button.element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(500)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    button.element.blur()
    await pointer(button.element, 'pointerleave')
    button.element.focus()
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
  })

  it('consumes the first Escape from a tooltip inside an open dialog', async () => {
    const dialogKeydown = vi.fn()
    const wrapper = mount(defineComponent({
      components: { PTooltip },
      setup: () => ({ dialogKeydown }),
      template: '<dialog open @keydown="dialogKeydown"><PTooltip content="Close dialog"><template #trigger><button>Close</button></template></PTooltip></dialog>',
    }), { attachTo: document.body })
    wrappers.push(wrapper)
    const button = wrapper.get('button').element
    button.focus()
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)

    const escape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    button.dispatchEvent(escape)
    await nextTick()

    expect(escape.defaultPrevented).toBe(true)
    expect(dialogKeydown).not.toHaveBeenCalled()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('keeps the hint open while the pointer enters its text', async () => {
    const wrapper = render({ openDelay: 0 })
    const button = wrapper.get('button')
    await pointer(button.element, 'pointerenter')
    await pointer(button.element, 'pointerleave')
    await pointer(wrapper.get('[role=tooltip]').element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(500)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    await pointer(wrapper.get('[role=tooltip]').element, 'pointerleave')
    await vi.advanceTimersByTimeAsync(80)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('has one active hint and hands hover to the next control without another delay', async () => {
    const first = render()
    const second = render({ content: 'Second hint' })
    await pointer(first.get('button').element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(300)
    await pointer(first.get('button').element, 'pointerleave')
    await pointer(second.get('button').element, 'pointerenter')
    expect(first.find('[role=tooltip]').exists()).toBe(false)
    expect(second.get('[role=tooltip]').text()).toBe('Second hint')
    expect(document.querySelectorAll('[role=tooltip]')).toHaveLength(1)
    first.get('button').element.focus()
    await nextTick()
    expect(first.find('[role=tooltip]').exists()).toBe(true)
    expect(second.find('[role=tooltip]').exists()).toBe(false)
  })

  it('ignores touch hover and the focus generated by a touch press', async () => {
    const wrapper = render({ openDelay: 0 })
    const button = wrapper.get('button')
    await pointer(button.element, 'pointerenter', 'touch')
    await pointer(button.element, 'pointerdown', 'touch')
    button.element.focus()
    await vi.advanceTimersByTimeAsync(1000)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('preserves component refs, attributes and one original click without a wrapper element', async () => {
    const control = ref<InstanceType<typeof PIconButton> | null>(null)
    const click = vi.fn()
    const originalFocus = vi.fn()
    const wrapper = render({ openDelay: 0 }, () => h(PIconButton, {
      ref: control, icon: 'refresh', label: 'Refresh', tooltip: false, onClick: click, onFocusin: originalFocus,
      'data-command': 'refresh', 'aria-describedby': 'existing-help',
    }))
    await nextTick()
    const button = wrapper.get('button')
    const original = control.value
    expect(button.element.parentElement?.hasAttribute('data-v-app')).toBe(true)
    expect(button.attributes('title')).toBeUndefined()
    expect(button.attributes('data-command')).toBe('refresh')
    await pointer(button.element, 'pointerenter')
    expect(control.value).toBe(original)
    expect(button.attributes('aria-describedby')?.split(' ')).toEqual(['existing-help', wrapper.get('[role=tooltip]').attributes('id')])
    button.element.focus()
    await nextTick()
    expect(originalFocus).toHaveBeenCalledOnce()
    await pointer(button.element, 'pointerdown')
    await button.trigger('click')
    expect(click).toHaveBeenCalledOnce()
    expect(button.attributes('aria-describedby')).toBe('existing-help')
  })

  it.each(['scroll', 'resize', 'outside'])('dismisses on %s and clears hover state before reopening', async cause => {
    const wrapper = render({ openDelay: 0 })
    const button = wrapper.get('button')
    await pointer(button.element, 'pointerenter')
    await pointer(wrapper.get('[role=tooltip]').element, 'pointerenter')
    if (cause === 'scroll') document.dispatchEvent(new Event('scroll'))
    else if (cause === 'resize') window.dispatchEvent(new Event('resize'))
    else await pointer(document.body, 'pointerdown')
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    await pointer(button.element, 'pointerleave')
    await pointer(button.element, 'pointerenter')
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    await pointer(button.element, 'pointerleave')
    await vi.advanceTimersByTimeAsync(80)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it.each([{ disabled: true }, { content: '  ' }])('does not open for an unavailable tooltip %j', async props => {
    const wrapper = render(props)
    await pointer(wrapper.get('button').element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(500)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    expect(wrapper.get('button').attributes('aria-describedby')).toBeUndefined()
  })

  it('closes when the trigger or its ancestor becomes disabled or hidden', async () => {
    const unavailable = ref(false)
    const wrapper = render({ openDelay: 0 }, () => h('button', { disabled: unavailable.value }, 'Save'))
    await pointer(wrapper.get('button').element, 'pointerenter')
    unavailable.value = true
    await flushPromises()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    unavailable.value = false
    await nextTick()
    await pointer(wrapper.get('button').element, 'pointerleave')
    await pointer(wrapper.get('button').element, 'pointerenter')
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    wrapper.get('button').element.parentElement!.setAttribute('inert', '')
    await flushPromises()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('cancels pending timers on unmount and emits no later open event', async () => {
    const wrapper = render()
    await pointer(wrapper.get('button').element, 'pointerenter')
    wrapper.unmount()
    wrappers.splice(wrappers.indexOf(wrapper), 1)
    await vi.advanceTimersByTimeAsync(500)
    expect(wrapper.emitted('update:open')).toBeUndefined()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('ignores a delayed native close event from an already replaced panel', async () => {
    const wrapper = render({ openDelay: 0, closeDelay: 0 })
    const button = wrapper.get('button')
    await pointer(button.element, 'pointerenter')
    const previous = wrapper.get('[role=tooltip]').element
    await pointer(button.element, 'pointerleave')
    await vi.advanceTimersByTimeAsync(0)
    await pointer(button.element, 'pointerenter')
    const current = wrapper.get('[role=tooltip]').element
    expect(current).not.toBe(previous)
    const stale = new Event('toggle')
    Object.defineProperty(stale, 'newState', { value: 'closed' })
    previous.dispatchEvent(stale)
    await nextTick()
    expect(wrapper.get('[role=tooltip]').element).toBe(current)
    const currentClose = new Event('toggle')
    Object.defineProperty(currentClose, 'newState', { value: 'closed' })
    current.dispatchEvent(currentClose)
    await nextTick()
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })

  it('uses a native title when the Popover API is unavailable', async () => {
    Reflect.deleteProperty(HTMLElement.prototype, 'showPopover')
    const wrapper = render({ openDelay: 0 })
    await pointer(wrapper.get('button').element, 'pointerenter')
    expect(wrapper.get('button').attributes('title')).toBe('Keep the current filters')
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    expect(wrapper.get('button').attributes('aria-describedby')).toBeUndefined()
  })

  it('accepts a fragment with one real trigger and leaves multiple roots unchanged', async () => {
    const wrapper = mount(defineComponent({ components: { PTooltip }, template: '<PTooltip content="Help"><template #trigger><!-- comment --><button>Save</button></template></PTooltip>' }), { attachTo: document.body })
    wrappers.push(wrapper)
    await wrapper.get('button').trigger('focusin')
    expect(wrapper.find('[role=tooltip]').exists()).toBe(true)
    const multiple = mount(PTooltip, { props: { content: 'Help' }, slots: { trigger: '<button>One</button><button>Two</button>' }, attachTo: document.body })
    wrappers.push(multiple)
    await multiple.get('button').trigger('focusin')
    expect(multiple.find('[role=tooltip]').exists()).toBe(false)
  })

  it('uses sensible delay defaults for non-finite values', async () => {
    const wrapper = render({ openDelay: NaN, closeDelay: Infinity })
    await pointer(wrapper.get('button').element, 'pointerenter')
    await vi.advanceTimersByTimeAsync(299)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(1)
    await pointer(wrapper.get('button').element, 'pointerleave')
    await vi.advanceTimersByTimeAsync(80)
    expect(wrapper.find('[role=tooltip]').exists()).toBe(false)
  })
})

describe('tooltipPosition', () => {
  const anchor = { left: 100, right: 140, top: 100, bottom: 140, width: 40, height: 40 }
  const viewport = { left: 0, top: 0, width: 400, height: 400 }
  const size = { width: 80, height: 30 }
  it.each([
    ['top', 80, 64], ['bottom', 80, 146], ['left', 14, 105], ['right', 146, 105],
    ['top-start', 100, 64], ['top-end', 60, 64], ['right-start', 146, 100],
  ] as const)('places %s with a six-pixel gap', (placement, left, top) => {
    expect(tooltipPosition(anchor, size, viewport, placement)).toEqual({ left, top, placement })
  })
  it('flips at the edge and clamps within a visual viewport', () => {
    expect(tooltipPosition({ ...anchor, top: 3, bottom: 43 }, size, viewport, 'top').placement).toBe('bottom')
    expect(tooltipPosition(anchor, { width: 800, height: 800 }, { ...viewport, left: 20, top: 10 }, 'right')).toMatchObject({ left: 28, top: 18 })
  })
  it('resolves RTL logical alignment and malformed placements', () => {
    expect(tooltipPosition(anchor, size, viewport, 'top-start', true).left).toBe(60)
    expect(tooltipPosition(anchor, size, viewport, 'invalid' as never)).toEqual({ left: 80, top: 64, placement: 'top' })
  })
  it('moves a wide hint above or below the trigger when neither horizontal side fits', () => {
    const narrow = { left: 0, top: 0, width: 320, height: 900 }
    const trigger = { left: 72, right: 116, top: 428, bottom: 472, width: 44, height: 44 }
    const position = tooltipPosition(trigger, { width: 280, height: 50 }, narrow, 'right-start')
    expect(position).toEqual({ left: 32, top: 372, placement: 'top-start' })
    expect(position.top + 50).toBeLessThan(trigger.top)
  })
})
