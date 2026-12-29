import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PNumberInput } from '@/components/passion'
import SetupWizardView from '../SetupWizardView.vue'

const { testDatabase, testRedis, install } = vi.hoisted(() => ({ testDatabase: vi.fn(), testRedis: vi.fn(), install: vi.fn() }))
vi.mock('@/api/setup', () => ({ testDatabase, testRedis, install }))
vi.mock('@/api/client', () => ({ buildGatewayUrl: (path: string) => path }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/PublicLogo.vue', () => ({ default: { template: '<img alt="" />' } }))
vi.mock('@/components/layout/PublicPreferences.vue', () => ({ default: { template: '<span />' } }))

const mountWizard = () => mount(SetupWizardView, { attachTo: document.body })
const next = async (wrapper: ReturnType<typeof mountWizard>) => { await wrapper.get('[data-test=setup-next]').trigger('click'); await flushPromises() }
const testDB = async (wrapper: ReturnType<typeof mountWizard>) => { await wrapper.get('[data-test=setup-test-db]').trigger('click'); await flushPromises() }
const testCache = async (wrapper: ReturnType<typeof mountWizard>) => { await wrapper.get('[data-test=setup-test-redis]').trigger('click'); await flushPromises() }

beforeEach(() => {
  vi.clearAllMocks()
  testDatabase.mockResolvedValue(undefined)
  testRedis.mockResolvedValue(undefined)
  install.mockResolvedValue({ restart: true })
})
afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals() })

describe('SetupWizardView', () => {
  it('uses the shared number input with integer bounds for database and Redis values', async () => {
    const wrapper = mountWizard()
    const databasePort = wrapper.findComponent(PNumberInput)
    expect(databasePort.exists()).toBe(true)
    expect(databasePort.props()).toMatchObject({ min: 1, max: 65535, step: 1, precision: 0, required: true })
    expect(wrapper.get('#database-port').attributes('inputmode')).toBe('numeric')

    await wrapper.get('#database-port').setValue('')
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    await wrapper.get('#database-port').setValue('5432')
    await testDB(wrapper)
    await next(wrapper)

    const redisNumbers = wrapper.findAllComponents(PNumberInput)
    expect(redisNumbers).toHaveLength(2)
    expect(redisNumbers.map(component => component.props('min'))).toEqual([1, 0])
    expect(redisNumbers.every(component => component.props('precision') === 0 && component.props('required'))).toBe(true)
    wrapper.unmount()
  })

  it('requires the tested database snapshot and keeps Redis TLS only on the Redis step', async () => {
    const wrapper = mountWizard()
    expect(wrapper.find('[role=switch]').exists()).toBe(false)
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    await wrapper.get('#database-password').setValue('fixture-password')
    await testDB(wrapper)
    expect(testDatabase).toHaveBeenCalledWith(expect.objectContaining({ password: 'fixture-password', port: 5432 }))
    await wrapper.get('#database-host').setValue('changed-host')
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    await testDB(wrapper)
    await next(wrapper)
    expect(wrapper.get('[role=switch]').attributes('aria-checked')).toBe('false')
    await wrapper.get('[role=switch]').trigger('click')
    await testCache(wrapper)
    expect(testRedis).toHaveBeenCalledWith(expect.objectContaining({ enable_tls: true, port: 6379, db: 0 }))
    await wrapper.get('#redis-db').setValue('2')
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('does not accept a delayed connection check for newly edited parameters', async () => {
    let resolve!: () => void
    testDatabase.mockReturnValue(new Promise<void>(done => { resolve = done }))
    const wrapper = mountWizard()
    await wrapper.get('[data-test=setup-test-db]').trigger('click')
    await wrapper.get('#database-host').setValue('changed-during-check')
    resolve()
    await flushPromises()
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('shows connection failures and allows a successful retry', async () => {
    testDatabase.mockRejectedValueOnce({ response: { data: { detail: 'Connection unavailable' } } })
    const wrapper = mountWizard()
    await testDB(wrapper)
    expect(wrapper.get('[role=alert]').text()).toContain('Connection unavailable')
    await testDB(wrapper)
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('submits once, masks the review, and stops readiness checks on unmount', async () => {
    vi.useFakeTimers()
    const fetch = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ data: { needs_setup: true } }) })
    vi.stubGlobal('fetch', fetch)
    const wrapper = mountWizard()
    await wrapper.get('#database-password').setValue('database-secret')
    await testDB(wrapper)
    await next(wrapper)
    await wrapper.get('#redis-password').setValue('redis-secret')
    await testCache(wrapper)
    await next(wrapper)
    await wrapper.get('#admin-email').setValue('admin@example.invalid')
    await wrapper.get('#admin-password').setValue('admin-secret')
    await wrapper.get('#admin-confirm').setValue('mismatch')
    expect(wrapper.get('[data-test=setup-next]').attributes('disabled')).toBeDefined()
    await wrapper.get('#admin-confirm').setValue('admin-secret')
    await next(wrapper)
    for (const secret of ['admin-secret', 'database-secret', 'redis-secret']) expect(wrapper.text()).not.toContain(secret)
    const button = wrapper.get('[data-test=setup-install]')
    await Promise.all([button.trigger('click'), button.trigger('click')])
    await flushPromises()
    expect(install).toHaveBeenCalledTimes(1)
    expect(install).toHaveBeenCalledWith(expect.objectContaining({
      database: expect.objectContaining({ password: 'database-secret' }),
      redis: expect.objectContaining({ password: 'redis-secret' }),
      admin: { email: 'admin@example.invalid', password: 'admin-secret' }
    }))
    expect(wrapper.find('[data-test=setup-back]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(3000)
    expect(fetch).toHaveBeenCalledTimes(1)
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(10000)
    expect(fetch).toHaveBeenCalledTimes(1)
  })
})
