import { mount } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import PStat from '../data/PStat.vue'

const reduced = ref('no-preference')
vi.mock('@vueuse/core', () => ({ usePreferredReducedMotion: () => reduced }))

const money = (value: number) => `$${value.toFixed(2)}`
const props = { label: 'Balance', value: 100, animated: true, formatValue: money }

afterEach(() => {
  reduced.value = 'no-preference'
})

describe('PStat animated numeric values', () => {
  it('rolls only changed digits, carries into new columns and keeps the actual text accessible', async () => {
    const wrapper = mount(PStat, { props: { ...props, value: 9.99 } })
    const reels = () => wrapper.findAll('[aria-hidden="true"]').map(el => el.attributes('data-reel'))
    expect(reels()).toHaveLength(3)
    await wrapper.setProps({ value: 10 })
    expect(wrapper.get('dd').text()).toBe('$10.00')
    expect(reels()).toEqual(['0\n1', '9\n0', '9\n0', '9\n0'])
    await wrapper.setProps({ value: 9.98 })
    expect(wrapper.get('.p-stat-roll').classes()).toContain('is-descending')
    expect(reels()).toEqual(['9\n0', '9\n0', '8\n9\n0'])
    await wrapper.get('.p-stat-strip').trigger('animationend')
    expect(wrapper.get('dd').text()).toBe('$9.98')
    expect(reels()).toHaveLength(0)
    await wrapper.setProps({ value: 9.981 })
    expect(reels()).toHaveLength(0)
    await wrapper.setProps({ value: 9.99 })
    expect(reels()).toEqual(['8\n9'])
    wrapper.unmount()
  })

  it('can skip the entrance on remount without disabling later transitions', async () => {
    const wrapper = mount(PStat, { props: { ...props, animated: 'updates' } })
    expect(wrapper.get('dd').text()).toBe('$100.00')
    expect(wrapper.find('.p-stat-roll').exists()).toBe(false)
    await wrapper.setProps({ value: 130 })
    expect(wrapper.get('.p-stat-strip').attributes('data-reel')).toBe('0\n1\n2\n3')
    reduced.value = 'reduce'
    await nextTick()
    expect(wrapper.get('dd').text()).toBe('$130.00')
    expect(wrapper.find('.p-stat-roll').exists()).toBe(false)
    wrapper.unmount()
  })

  it('respects reduced motion and distinguishes missing values, loading, and zero', async () => {
    reduced.value = 'reduce'
    const wrapper = mount(PStat, { props })
    const value = () => wrapper.get('dd').text()
    expect(value()).toBe('$100.00')
    expect(wrapper.find('.p-stat-roll').exists()).toBe(false)
    await wrapper.setProps({ value: -3.75 })
    expect(value()).toBe('$-3.75')
    await wrapper.setProps({ value: 0 })
    expect(value()).toBe('$0.00')
    await wrapper.setProps({ value: null })
    expect(value()).toBe('-')
    await wrapper.setProps({ loading: true })
    expect(value()).toBe('…')
    wrapper.unmount()
  })
})
