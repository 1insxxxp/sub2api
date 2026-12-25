import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { defineComponent, nextTick } from 'vue'
import PMenu from '../overlays/PMenu.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

function setup() {
  const choose = vi.fn()
  const wrapper = mount(defineComponent({
    components: { PMenu },
    setup: () => ({ choose, items: [
      { key: 'a', label: 'Alpha' }, { key: 'b', label: 'Beta', disabled: true },
      { key: 'c', label: 'Clear', tone: 'danger', separatorBefore: true },
    ] }),
    template: '<PMenu label="Actions" :items="items" @select="choose"><template #trigger="menu"><button v-bind="menu.triggerProps">Open</button></template></PMenu>',
  }), { attachTo: document.body })
  const trigger = wrapper.get('button')
  const entries = () => Array.from(document.querySelectorAll<HTMLElement>('[role=menuitem]'))
  return { trigger, entries, choose }
}

async function key(value: string) {
  document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key: value, bubbles: true, cancelable: true }))
  await nextTick()
}

describe('PMenu', () => {
  it('supports reverse entry, wrap, Home, End, prefix search and Escape', async () => {
    const { trigger, entries, choose } = setup()
    await trigger.trigger('keydown', { key: 'ArrowUp' })
    await nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(document.activeElement).toBe(entries()[2])
    await key('ArrowDown')
    expect(document.activeElement).toBe(entries()[0])
    await key('End')
    expect(document.activeElement).toBe(entries()[2])
    await key('Home')
    await key('b')
    expect(document.activeElement).toBe(entries()[1])
    entries()[1].click()
    expect(choose).not.toHaveBeenCalled()
    await key('Escape')
    expect(document.activeElement).toBe(trigger.element)
    expect(entries()).toHaveLength(0)
  })
  it('returns focus before selecting once and dismisses on outside press', async () => {
    const { trigger, entries, choose } = setup()
    await trigger.trigger('click')
    await nextTick()
    const first = entries()[0]
    first.click()
    first.click()
    await nextTick()
    expect(choose).toHaveBeenCalledTimes(1)
    expect(choose).toHaveBeenCalledWith('a')
    expect(document.activeElement).toBe(trigger.element)
    await trigger.trigger('click')
    document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
    await nextTick()
    expect(entries()).toHaveLength(0)
  })
})
