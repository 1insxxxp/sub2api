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

const settings = {
  checkin_mode: 'enforce', registration_mode: 'enforce', window_minutes: 5,
  registration_identity_limit_enabled: true,
  challenge_count: 3, cooldown_count: 6, cooldown_minutes: 15,
  association_threshold: 6, association_require_browser: false,
}
const submit = '[data-test="risk-settings-form"]'
const mountSettings = async () => {
  const wrapper = mount(CheckinRiskSettings)
  await flushPromises()
  return wrapper
}

describe('single check-in protection switch', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    config.mockResolvedValue({ ...settings, registration_hits_today: { challenge: 8, cooldown: 1 } })
    saveConfig.mockImplementation(async input => ({ ...input }))
  })

  it('saves the independent repeated registration switch and restores server state', async () => {
    const wrapper = await mountSettings()
    const toggle = wrapper.get('[aria-label="admin.checkinRisk.registrationIdentityLimit"]')
    expect(toggle.attributes('aria-checked')).toBe('true')
    await toggle.trigger('click')
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, registration_identity_limit_enabled: false })
    expect(toggle.attributes('aria-checked')).toBe('false')
  })

  it.each([['observe', 'false'], ['enforce', 'true'], ['strict', 'true']])(
    'shows saved mode %s as switch %s without changing settings on load', async (mode, checked) => {
      config.mockResolvedValue({ ...settings, checkin_mode: mode })
      const wrapper = await mountSettings()
      expect(wrapper.get('[role="switch"]').attributes('aria-checked')).toBe(checked)
      expect(wrapper.get('[role="switch"]').attributes('aria-label')).toBe('admin.checkinRisk.checkinProtection')
      expect(wrapper.find('input[name="association_threshold"]').exists()).toBe(true)
      expect(wrapper.find('input[name="association_require_browser"]').exists()).toBe(false)
      expect(wrapper.findAllComponents(Select)).toHaveLength(1)
      expect(saveConfig).not.toHaveBeenCalled()
    },
  )

  it('enables the fixed policy and preserves registration configuration', async () => {
    config.mockResolvedValue({ ...settings, checkin_mode: 'observe', association_threshold: 1, association_require_browser: false })
    const wrapper = await mountSettings()
    await wrapper.get('[role="switch"]').trigger('click')
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, association_threshold: 1 })
    expect(showSuccess).toHaveBeenCalledWith('admin.checkinRisk.saved')
  })

  it('disables interception when switched off', async () => {
    const wrapper = await mountSettings()
    await wrapper.get('[role="switch"]').trigger('click')
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, checkin_mode: 'observe' })
  })

  it('normalizes legacy strict settings to the approved policy on save only', async () => {
    config.mockResolvedValue({ ...settings, checkin_mode: 'strict', association_threshold: 3, association_require_browser: false })
    const wrapper = await mountSettings()
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, association_threshold: 3 })
  })

  it('retains independent registration controls and validation', async () => {
    const wrapper = await mountSettings()
    const registration = wrapper.getComponent(Select)
    expect(registration.props('modelValue')).toBe('enforce')
    registration.vm.$emit('update:modelValue', 'observe')
    await wrapper.get('input[name="window_minutes"]').setValue(10)
    await wrapper.get('input[name="cooldown_count"]').setValue(3)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).not.toHaveBeenCalled()
    await wrapper.get('input[name="cooldown_count"]').setValue(8)
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, registration_mode: 'observe', window_minutes: 10, cooldown_count: 8 })
  })

  it('blocks duplicate submissions and disables controls while saving', async () => {
    let finish!: (value: typeof settings) => void
    saveConfig.mockReturnValue(new Promise(resolve => { finish = resolve }))
    const wrapper = await mountSettings()
    await wrapper.get(submit).trigger('submit')
    expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[role="switch"]').attributes('disabled')).toBeDefined()
    await wrapper.get(submit).trigger('submit')
    expect(saveConfig).toHaveBeenCalledTimes(1)
    finish({ ...settings, checkin_mode: 'observe' })
    await flushPromises()
    expect(wrapper.get('[role="switch"]').attributes('aria-checked')).toBe('false')
  })

  it('retains the edited switch after a failed save and allows retry', async () => {
    saveConfig.mockRejectedValueOnce(new Error('Save failed'))
    const wrapper = await mountSettings()
    await wrapper.get('[role="switch"]').trigger('click')
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalled()
    expect(wrapper.get('[role="switch"]').attributes('aria-checked')).toBe('false')
    await wrapper.get(submit).trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenLastCalledWith({ ...settings, checkin_mode: 'observe' })
    expect(showSuccess).toHaveBeenCalled()
  })

  it('can retry a failed load', async () => {
    config.mockRejectedValueOnce(new Error('Load failed'))
    const wrapper = await mountSettings()
    expect(wrapper.find(submit).exists()).toBe(false)
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="switch"]').attributes('aria-checked')).toBe('true')
  })
})
