import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinRiskSettings from '../CheckinRiskSettings.vue'
import Select from '@/components/common/Select.vue'

const { config, saveConfig, showSuccess, showError } = vi.hoisted(() => ({
  config: vi.fn(), saveConfig: vi.fn(), showSuccess: vi.fn(), showError: vi.fn(),
}))
vi.mock('@/api/admin/checkinRisk', () => ({ checkinRisk: { config, saveConfig } }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess, showError }) }))

const legacySettings = {
  checkin_mode: 'strict', registration_mode: 'enforce', window_minutes: 5,
  challenge_count: 3, cooldown_count: 6, cooldown_minutes: 15,
}
const settings = { ...legacySettings, association_threshold: 2, association_require_browser: true }
const threshold = 'input[name="association_threshold"]'
const browser = 'input[name="association_require_browser"]'
const submit = '[data-test="risk-settings-form"]'
const mountSettings = async () => {
  const wrapper = mount(CheckinRiskSettings)
  await flushPromises()
  return wrapper
}

describe('check-in association settings', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    config.mockResolvedValue({ ...settings, registration_hits_today: { challenge: 8, cooldown: 1 } })
    saveConfig.mockImplementation(async input => ({ ...input }))
  })

  it('loads saved values, keeps registration controls and offers strict mode for check-in only', async () => {
    config.mockResolvedValue({ ...settings, association_threshold: 3, association_require_browser: false })
    const wrapper = await mountSettings()
    expect((wrapper.get(threshold).element as HTMLInputElement).value).toBe('3')
    expect(wrapper.get(threshold).attributes()).toMatchObject({ min: '1', max: '3', step: '1', required: '' })
    expect((wrapper.get(browser).element as HTMLInputElement).checked).toBe(false)
    for (const field of ['window_minutes', 'challenge_count', 'cooldown_count', 'cooldown_minutes'] as const) {
      expect((wrapper.get(`input[name="${field}"]`).element as HTMLInputElement).value).toBe(String(settings[field]))
    }
    const modes = wrapper.findAllComponents(Select)
    const checkin = modes.find(mode => mode.props('ariaLabel') === 'admin.checkinRisk.checkin_mode')!
    const registration = modes.find(mode => mode.props('ariaLabel') === 'admin.checkinRisk.registration_mode')!
    expect(checkin.props('modelValue')).toBe('strict')
    expect(checkin.props('options')).toContainEqual({ value: 'strict', label: 'admin.checkinRisk.strict' })
    expect(registration.props('modelValue')).toBe('enforce')
    expect(registration.props('options')).not.toContainEqual(expect.objectContaining({ value: 'strict' }))
    expect(wrapper.text()).toContain('admin.checkinRisk.strictHint')
  })

  it.each([
    [{}, 2, true],
    [{ association_threshold: 1 }, 1, true],
    [{ association_require_browser: false }, 2, false],
  ])('defaults only missing association fields: %j', async (fields, expectedThreshold, expectedBrowser) => {
    config.mockResolvedValue({ ...legacySettings, ...fields })
    const wrapper = await mountSettings()
    expect((wrapper.get(threshold).element as HTMLInputElement).value).toBe(String(expectedThreshold))
    expect((wrapper.get(browser).element as HTMLInputElement).checked).toBe(expectedBrowser)
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledWith({
      ...legacySettings, association_threshold: expectedThreshold, association_require_browser: expectedBrowser,
    })
  })

  it.each([1, 2, 3].flatMap(value => [true, false].map(required => [value, required] as const)))(
    'edits and saves threshold %i with browser required %s', async (value, required) => {
      const wrapper = await mountSettings()
      await wrapper.get(threshold).setValue(value)
      await wrapper.get(browser).setValue(required)
      expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
      await wrapper.get(submit).trigger('submit')
      await flushPromises()
      expect(saveConfig).toHaveBeenCalledTimes(1)
      expect(saveConfig).toHaveBeenCalledWith({
        ...settings, association_threshold: value, association_require_browser: required,
      })
      expect(showSuccess).toHaveBeenCalledWith('admin.checkinRisk.saved')
      expect(wrapper.text()).toContain('admin.checkinRisk.hitsToday')
    },
  )

  it.each([0, -1, 4, 1.5, ''])('rejects invalid threshold %s even on direct form submission', async value => {
    const wrapper = await mountSettings()
    await wrapper.get(threshold).setValue(value)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get(threshold).attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('[role="alert"]').text()).toBe('admin.checkinRisk.associationThresholdError')
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).not.toHaveBeenCalled()
    await wrapper.get(threshold).setValue(2)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('retains registration threshold validation', async () => {
    const wrapper = await mountSettings()
    await wrapper.get('input[name="cooldown_count"]').setValue(3)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toBe('admin.checkinRisk.thresholdError')
  })

  it('disables editing during save and applies the returned settings', async () => {
    let finish!: (value: typeof settings) => void
    saveConfig.mockReturnValue(new Promise(resolve => { finish = resolve }))
    const wrapper = await mountSettings()
    await wrapper.get(submit).trigger('submit')
    expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledTimes(1)
    finish({ ...settings, association_threshold: 1, association_require_browser: false })
    await flushPromises()
    expect(wrapper.get('fieldset').attributes('disabled')).toBeUndefined()
    expect((wrapper.get(threshold).element as HTMLInputElement).value).toBe('1')
    expect((wrapper.get(browser).element as HTMLInputElement).checked).toBe(false)
  })

  it('keeps edited values on save failure and allows retry', async () => {
    saveConfig.mockRejectedValueOnce(new Error('Save failed'))
    const wrapper = await mountSettings()
    await wrapper.get(threshold).setValue(1)
    await wrapper.get(browser).setValue(false)
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalled()
    expect(showSuccess).not.toHaveBeenCalled()
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenLastCalledWith({ ...settings, association_threshold: 1, association_require_browser: false })
    expect(showSuccess).toHaveBeenCalled()
  })

  it('can retry a failed load', async () => {
    config.mockRejectedValueOnce(new Error('Load failed'))
    const wrapper = await mountSettings()
    expect(wrapper.find(submit).exists()).toBe(false)
    expect(wrapper.find('[role="alert"]').exists()).toBe(true)
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.find(submit).exists()).toBe(true)
    expect((wrapper.get(threshold).element as HTMLInputElement).value).toBe('2')
  })
})
