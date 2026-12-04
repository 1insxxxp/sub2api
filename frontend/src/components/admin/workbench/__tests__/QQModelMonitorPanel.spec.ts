import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import QQModelMonitorPanel from '../QQModelMonitorPanel.vue'

const { getConfig, getStatus, saveConfig } = vi.hoisted(() => ({ getConfig: vi.fn(), getStatus: vi.fn(), saveConfig: vi.fn() }))
vi.mock('@/api/admin/qqModelMonitor', () => ({ getQQModelMonitorConfig: getConfig, getQQModelMonitorStatus: getStatus, saveQQModelMonitorConfig: saveConfig }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key} ${JSON.stringify(values)}` : key }) }))

const groups = [{ group_id: 'a1', group_name: '群一', origin: 'qq:GroupMessage:a1', enabled: true, models: ['ais/gemini-4-argon'] }]
const mountPanel = () => mount(QQModelMonitorPanel)

beforeEach(() => {
  vi.clearAllMocks()
  getConfig.mockResolvedValue({ version: 'v1', groups })
  getStatus.mockResolvedValue({ version: 'v1', groups: [{ group_id: 'a1', last_run_at: '2026-12-04T01:00:00Z', last_status: 'success', model_results: [{ model: 'ais/gemini-4-argon', status: 'success', duration_ms: 2100 }] }] })
  saveConfig.mockResolvedValue({ version: 'v2', groups: [{ ...groups[0], models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] }] })
})

describe('QQModelMonitorPanel', () => {
  it('loads groups and displays latest bot status', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.text()).toContain('群一')
    expect(wrapper.find('[data-test="bot-status"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('ais/gemini-4-argon')
    expect(wrapper.text()).toContain('qqModelMonitor.modelStatus.success')
    expect(wrapper.find('textarea').element.value).toBe('ais/gemini-4-argon')
    expect(wrapper.find('button.btn-primary').attributes('disabled')).toBeDefined()
  })

  it('deduplicates model ids and saves each group enabled state', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('textarea').setValue('ais/gemini-4-argon, dev/gemini-4-argon\ndev/gemini-4-argon')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith([{ group_id: 'a1', origin: 'qq:GroupMessage:a1', enabled: true, models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] }])
    expect(wrapper.text()).toContain('qqModelMonitor.saved')
  })

  it('adds a group to an empty config with the official bot origin and saves it', async () => {
    getConfig.mockResolvedValue({ version: 'v1', groups: [] })
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="new-group-id"]').setValue('987654321')
    await wrapper.find('[data-test="add-group-form"]').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('987654321')
    expect(wrapper.find('button.btn-primary').attributes('disabled')).toBeDefined()
    await wrapper.find('textarea').setValue('ais/gemini-4-argon')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith([{ group_id: '987654321', origin: 'qq_official:GroupMessage:987654321', enabled: true, models: ['ais/gemini-4-argon'] }])
  })

  it('preserves existing origins on save and removes a group from the saved config', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="remove-group-a1"]').trigger('click')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith([])
    expect(wrapper.text()).toContain('qqModelMonitor.saved')
  })

  it('keeps configuration usable when bot status is offline', async () => {
    getStatus.mockRejectedValue(new Error('offline'))
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.find('textarea').exists()).toBe(true)
    expect(wrapper.find('[data-test="bot-status"]').exists()).toBe(false)
  })
})
