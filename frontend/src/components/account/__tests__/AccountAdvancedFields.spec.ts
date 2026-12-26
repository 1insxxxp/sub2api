import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountPoolModeFields from '../AccountPoolModeFields.vue'
import AccountExplicitCacheFields from '../AccountExplicitCacheFields.vue'
import AccountErrorCodeFields from '../AccountErrorCodeFields.vue'
import AccountSessionSettings from '../AccountSessionSettings.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('AccountPoolModeFields', () => {
  const props = { enabled: true, retryCount: 3, statusCodes: '401, 429', defaultRetryCount: 3, maxRetryCount: 10, defaultStatusCodes: [401, 403, 429] }

  it('uses a labelled switch and linked controls', () => {
    const wrapper = mount(AccountPoolModeFields, { props })
    expect(wrapper.get('[role="switch"]').attributes('aria-label')).toBe('admin.accounts.poolMode')
    for (const input of wrapper.findAll('input')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
      expect(input.attributes('aria-describedby')).toBeTruthy()
    }
    expect(wrapper.get('section').attributes('aria-labelledby')).toBeTruthy()
    wrapper.unmount()
  })

  it('preserves retry numbers, zero and raw status-code drafts', async () => {
    const wrapper = mount(AccountPoolModeFields, { props })
    await wrapper.get('[data-testid="pool-mode-retry-count"]').setValue('0')
    await wrapper.get('[data-testid="pool-mode-retry-status-codes"]').setValue('401, 503, unfinished')
    expect(wrapper.emitted('update:retryCount')).toEqual([[0]])
    expect(wrapper.emitted('update:statusCodes')).toEqual([['401, 503, unfinished']])
    wrapper.unmount()
  })

  it('hides disabled settings without resetting their values', async () => {
    const wrapper = mount(AccountPoolModeFields, { props })
    await wrapper.get('[role="switch"]').trigger('click')
    expect(wrapper.emitted('update:enabled')).toEqual([[false]])
    await wrapper.setProps({ enabled: false })
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.emitted('update:retryCount')).toBeUndefined()
    expect(wrapper.emitted('update:statusCodes')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps invalid drafts from replacing the last valid retry value', async () => {
    const wrapper = mount(AccountPoolModeFields, { props })
    const input = wrapper.get('[data-testid="pool-mode-retry-count"]')
    await input.setValue('11')
    expect(wrapper.emitted('update:retryCount')).toBeUndefined()
    expect((input.element as HTMLInputElement).checkValidity()).toBe(false)
    await input.setValue('')
    expect(wrapper.emitted('update:retryCount')).toEqual([[null]])
    wrapper.unmount()
  })
})

describe('AccountExplicitCacheFields', () => {
  it('keeps existing cache test hooks and optional empty TTL', async () => {
    const wrapper = mount(AccountExplicitCacheFields, { props: { enabled: true, maxTtl: '' } })
    expect(wrapper.get('[data-testid="explicit-cache-upstream-toggle"]').attributes('aria-checked')).toBe('true')
    const ttl = wrapper.get('[data-testid="explicit-cache-upstream-max-ttl"]')
    expect((ttl.element as HTMLInputElement).value).toBe('')
    await ttl.setValue('1800')
    expect(wrapper.emitted('update:maxTtl')).toEqual([[1800]])
    await wrapper.setProps({ maxTtl: 1800 })
    await ttl.setValue('')
    expect(wrapper.emitted('update:maxTtl')?.at(-1)).toEqual([''])
    wrapper.unmount()
  })

  it('never clears TTL when cache is disabled', async () => {
    const wrapper = mount(AccountExplicitCacheFields, { props: { enabled: true, maxTtl: 3600 } })
    await wrapper.get('[role="switch"]').trigger('click')
    await wrapper.setProps({ enabled: false })
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.emitted('update:enabled')).toEqual([[false]])
    expect(wrapper.emitted('update:maxTtl')).toBeUndefined()
    wrapper.unmount()
  })

  it('gives repeated sections unique ids', () => {
    const wrapper = mount({ render: () => h('div', [h(AccountExplicitCacheFields, { enabled: true, maxTtl: 3600 }), h(AccountExplicitCacheFields, { enabled: true, maxTtl: 3600 })]) })
    const ids = wrapper.findAll('input').map(input => input.attributes('id'))
    expect(new Set(ids).size).toBe(2)
    wrapper.unmount()
  })
})

describe('AccountErrorCodeFields', () => {
  const props = { enabled: true, selectedCodes: [503, 401], customCode: null }

  it('requests preset changes without bypassing parent confirmation or mutating the list', async () => {
    const wrapper = mount(AccountErrorCodeFields, { props })
    const preset = wrapper.get('[data-testid="error-code-preset-429"]')
    await preset.trigger('click')
    expect(wrapper.emitted('toggle')).toEqual([[429]])
    expect(props.selectedCodes).toEqual([503, 401])
    expect(wrapper.get('[data-testid="error-code-preset-401"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid="selected-error-code"]').map(tag => tag.text())).toEqual(['401', '503'])
    wrapper.unmount()
  })

  it('supports add and remove actions without submitting the account form', async () => {
    const wrapper = mount(AccountErrorCodeFields, { props })
    const input = wrapper.get('[data-testid="custom-error-code-input"]')
    await input.setValue('502')
    expect(wrapper.emitted('update:customCode')).toEqual([[502]])
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('add')).toHaveLength(1)
    const remove = wrapper.get('[data-testid="remove-error-code-401"]')
    expect(remove.attributes('type')).toBe('button')
    expect(remove.attributes('aria-label')).toContain('401')
    await remove.trigger('click')
    expect(wrapper.emitted('remove')).toEqual([[401]])
    wrapper.unmount()
  })

  it('hides editing controls while disabled and keeps the configured list', async () => {
    const wrapper = mount(AccountErrorCodeFields, { props: { ...props, enabled: false } })
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.emitted('remove')).toBeUndefined()
    await wrapper.get('[role="switch"]').trigger('click')
    expect(wrapper.emitted('update:enabled')).toEqual([[true]])
    wrapper.unmount()
  })
})

describe('AccountSessionSettings', () => {
  const props = {
    windowCostEnabled: true, windowCostLimit: 25.5, windowCostStickyReserve: 2,
    sessionLimitEnabled: true, maxSessions: 4, sessionIdleTimeout: 5,
    rpmLimitEnabled: true, baseRpm: 60, rpmStrategy: 'tiered' as const, rpmStickyBuffer: 10,
    userMsgQueueMode: '', tlsFingerprintEnabled: true, tlsFingerprintProfileId: null,
    tlsFingerprintProfiles: [{ id: 7, name: 'Profile' }], sessionIdMaskingEnabled: true,
    cacheTtlOverrideEnabled: true, cacheTtlOverrideTarget: '5m', customBaseUrlEnabled: true, customBaseUrl: 'https://relay.invalid',
  }

  it('renders labelled shared controls without native selects or nested settings panels', () => {
    const wrapper = mount(AccountSessionSettings, { props })
    expect(wrapper.find('select').exists()).toBe(false)
    expect(wrapper.find('.p-settings .p-settings').exists()).toBe(false)
    for (const input of wrapper.findAll('input:not([type="radio"])')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(wrapper.findAll('[role="switch"]').length).toBe(7)
    wrapper.unmount()
  })

  it('preserves monetary decimals, numeric types and relay text', async () => {
    const wrapper = mount(AccountSessionSettings, { props })
    await wrapper.get('[data-testid="window-cost-limit"]').setValue('12.75')
    await wrapper.get('[data-testid="max-sessions"]').setValue('6')
    await wrapper.get('[data-testid="session-relay-url"]').setValue('https://draft.invalid/v1')
    expect(wrapper.emitted('update:windowCostLimit')).toEqual([[12.75]])
    expect(wrapper.emitted('update:maxSessions')).toEqual([[6]])
    expect(wrapper.emitted('update:customBaseUrl')).toEqual([['https://draft.invalid/v1']])
    wrapper.unmount()
  })

  it('keeps message queue independent from the RPM switch', async () => {
    const wrapper = mount(AccountSessionSettings, { props: { ...props, rpmLimitEnabled: false } })
    expect(wrapper.find('[data-testid="base-rpm"]').exists()).toBe(false)
    const queue = wrapper.get('[data-testid="user-message-queue-mode"]')
    expect(queue.exists()).toBe(true)
    await queue.findAll('input[type="radio"]')[2].setValue(true)
    expect(wrapper.emitted('update:userMsgQueueMode')).toEqual([['serialize']])
    wrapper.unmount()
  })

  it('changes the RPM strategy without clearing stored sticky reserve', async () => {
    const wrapper = mount(AccountSessionSettings, { props })
    const strategy = wrapper.get('[data-testid="rpm-strategy"]')
    await strategy.findAll('input[type="radio"]')[1].setValue(true)
    expect(wrapper.emitted('update:rpmStrategy')).toEqual([['sticky_exempt']])
    await wrapper.setProps({ rpmStrategy: 'sticky_exempt' })
    expect(wrapper.find('[data-testid="rpm-sticky-buffer"]').exists()).toBe(false)
    expect(wrapper.emitted('update:rpmStickyBuffer')).toBeUndefined()
    wrapper.unmount()
  })

  it('preserves random/default fingerprint and cache duration values', async () => {
    const wrapper = mount(AccountSessionSettings, { props })
    const selectors = wrapper.findAllComponents({ name: 'PSelect' })
    expect(selectors[0].props('options').map((option: { value: unknown }) => option.value)).toEqual(['', -1, 7])
    selectors[0].vm.$emit('update:modelValue', -1)
    selectors[0].vm.$emit('update:modelValue', '')
    selectors[1].vm.$emit('update:modelValue', '1h')
    expect(wrapper.emitted('update:tlsFingerprintProfileId')).toEqual([[-1], [null]])
    expect(wrapper.emitted('update:cacheTtlOverrideTarget')).toEqual([['1h']])
    wrapper.unmount()
  })

  it('disables fields by visibility without emitting destructive updates', () => {
    const wrapper = mount(AccountSessionSettings, { props: {
      ...props, windowCostEnabled: false, sessionLimitEnabled: false, rpmLimitEnabled: false,
      tlsFingerprintEnabled: false, cacheTtlOverrideEnabled: false, customBaseUrlEnabled: false,
    } })
    expect(wrapper.findAll('input').every(input => input.attributes('type') === 'radio')).toBe(true)
    expect(wrapper.emitted()).toEqual({})
    wrapper.unmount()
  })
})
