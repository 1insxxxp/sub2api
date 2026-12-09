import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest'
import { parse } from 'vue/compiler-sfc'
import SupportYolk from '../SupportYolk.vue'
import source from '../SupportYolk.vue?raw'

const base = { motion: 'free', side: 'right', pressed: false } as const
const style = document.createElement('style')

// Vitest omits SFC styles. Apply them so the mounted parts expose their poses in jsdom.
beforeAll(() => {
  style.textContent = parse(source).descriptor.styles[0].content
  document.head.append(style)
})
afterAll(() => style.remove())
enableAutoUnmount(afterEach)

describe('SupportYolk ambient gestures', () => {
  it.each([
    ['peek', '.yolk'],
    ['stretch', '.hand-left'],
    ['rub', '.face i:last-child'],
    ['swing', '.feet i'],
    ['salute', '.hand-right'],
    ['sing', '.music-notes i'],
    ['dance', '.hand-left'],
    ['play', '.play-ball'],
    ['shades', '.sunglasses'],
    ['launch', '.egg'],
    ['celebrate', '.confetti i'],
    ['doze', '.sleep-marks i'],
    ['fried-rice', '.fried-rice'],
  ] as const)('plays %s once and restores the original pose when cleared', async (ambient, part) => {
    const view = mount(SupportYolk, { props: base, attachTo: document.body })
    const animation = () => getComputedStyle(view.get(part).element).animation
    const idle = animation()

    await view.setProps({ ambient })
    const gesture = animation()
    expect(gesture).not.toBe(idle)
    expect(gesture).not.toMatch(/infinite|none/)
    const duration = gesture.match(/\b([\d.]+)(ms|s)\b/)
    expect(duration).toBeTruthy()
    const ms = Number(duration![1]) * (duration![2] === 's' ? 1000 : 1)
    expect(ms).toBeGreaterThan(0)
    expect(ms).toBeLessThanOrEqual(2400)

    await view.setProps({ ambient: undefined })
    expect(animation()).toBe(idle)
  })

  it.each([
    ['click', { pressed: true, reaction: 'wave' }],
    ['hold', { held: true }],
    ['attention', { attentive: true }],
  ] as const)('gives %s priority over an active salute', async (_, interaction) => {
    const view = mount(SupportYolk, { props: { ...base, ambient: 'salute' }, attachTo: document.body })
    const hand = view.get('.hand-right').element
    const salute = getComputedStyle(hand).animation

    await view.setProps(interaction)
    const reference = mount(SupportYolk, { props: { ...base, ...interaction }, attachTo: document.body })
    expect(getComputedStyle(hand).animation).not.toBe(salute)
    expect(getComputedStyle(hand).animation).toBe(getComputedStyle(reference.get('.hand-right').element).animation)
  })

  it.each([
    ['left', false, '1', '-1'],
    ['right', true, '-1', '1'],
  ] as const)('aims the rocket inward from the %s side', (side, launchDown, facing, vertical) => {
    const view = mount(SupportYolk, { props: { ...base, ambient: 'launch', side, launchDown }, attachTo: document.body })
    const pose = getComputedStyle(view.element)
    expect(pose.getPropertyValue('--launch-facing').trim()).toBe(facing)
    expect(pose.getPropertyValue('--launch-vertical').trim()).toBe(vertical)
  })

  it('keeps the walking gaze pointed in the supplied travel direction throughout a walk', () => {
    const view = mount(SupportYolk, { props: { ...base, motion: 'walking' }, attachTo: document.body })
    const face = getComputedStyle(view.get('.face').element)
    expect(face.transform).toContain('var(--support-walk-direction')
    expect(face.animation || 'none').toBe('none')
  })

  it.each(['free', 'resting', 'walking'] as const)('keeps the original eye placement while %s', (motion) => {
    const view = mount(SupportYolk, { props: { ...base, motion }, attachTo: document.body })
    const face = getComputedStyle(view.get('.face').element)
    expect(face.justifyContent).toBe('space-between')
    expect(face.inset).toBe('12px 8px auto')
    expect(face.insetInline || '8px').toBe('8px')
  })
})
