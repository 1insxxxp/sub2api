import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import QQModelMonitorPanel from '../QQModelMonitorPanel.vue'

const { getConfig, getStatus, saveConfig, fetchModels } = vi.hoisted(() => ({ getConfig: vi.fn(), getStatus: vi.fn(), saveConfig: vi.fn(), fetchModels: vi.fn() }))
vi.mock('@/api/admin/qqModelMonitor', () => ({ getQQModelMonitorConfig: getConfig, getQQModelMonitorStatus: getStatus, saveQQModelMonitorConfig: saveConfig, fetchQQModelMonitorModels: fetchModels }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key} ${JSON.stringify(values)}` : key }) }))

const groups = [{ group_id: 'a1', group_name: '群一', origin: 'qq:GroupMessage:a1', enabled: true, models: ['ais/gemini-4-argon'] }]
const mountPanel = () => mount(QQModelMonitorPanel)

beforeEach(() => {
  vi.clearAllMocks()
  getConfig.mockResolvedValue({ version: 'v1', groups })
  getStatus.mockResolvedValue({ version: 'v1', groups: [{ group_id: 'a1', last_run_at: '2026-12-04T01:00:00Z', last_status: 'success', model_results: [{ model: 'ais/gemini-4-argon', status: 'success', duration_ms: 2100 }] }] })
  saveConfig.mockResolvedValue({ version: 'v2', groups: [{ ...groups[0], models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] }] })
  fetchModels.mockResolvedValue(['ais/gemini-4-argon', 'dev/gemini-4-argon', 'claude-3-7-sonnet'])
})

describe('QQModelMonitorPanel', () => {
  it('loads groups and displays latest bot status', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.text()).toContain('群一')
    expect(wrapper.find('[data-test="bot-status-a1"]').exists()).toBe(true)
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

  it('loads a searchable model catalog and edits monitored models independently per group', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="model-catalog-key"]').setValue('transient-key')
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()
    expect(fetchModels).toHaveBeenCalledWith('transient-key')
    expect(wrapper.find('[data-test="group-card-a1"]').exists()).toBe(true)
    await wrapper.find('[data-test="model-catalog-search"]').setValue('CLAUDE')
    expect(wrapper.find('[data-test="catalog-model-a1-claude-3-7-sonnet"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="catalog-model-a1-dev/gemini-4-argon"]').exists()).toBe(false)
    await wrapper.find('[data-test="model-catalog-search"]').setValue('')
    await wrapper.find('[data-test="catalog-model-a1-dev/gemini-4-argon"] input[type="checkbox"]').setValue(true)
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith([{ group_id: 'a1', origin: 'qq:GroupMessage:a1', enabled: true, models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] }])
    expect(saveConfig.mock.calls[0][0]).not.toContainEqual(expect.objectContaining({ api_key: expect.anything() }))
  })

  it('shows the fetched model catalog even before a QQ group is configured', async () => {
    getConfig.mockResolvedValue({ version: 'v1', groups: [] })
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="model-catalog-key"]').setValue('transient-key')
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="catalog-model-none-ais/gemini-4-argon"]').exists()).toBe(true)
  })

  it('clears a previously loaded catalog when refreshing it fails', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="model-catalog-key"]').setValue('transient-key')
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="model-catalog"]').exists()).toBe(true)

    fetchModels.mockRejectedValueOnce(new Error('upstream unavailable'))
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="model-catalog"]').exists()).toBe(false)
    expect(wrapper.find('[role="alert"]').text()).toContain('qqModelMonitor.catalogError')
  })

  it('does not mark monitor settings dirty when the catalog is only fetched', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="model-catalog-key"]').setValue('transient-key')
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('button.btn-primary').attributes('disabled')).toBeDefined()
    expect(saveConfig).not.toHaveBeenCalled()
  })

  it('preserves a monitored model missing from the latest catalog', async () => {
    getConfig.mockResolvedValue({ version: 'v1', groups: [{ ...groups[0], models: ['old-provider/retired-model'] }] })
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.find('[data-test="model-catalog-key"]').setValue('transient-key')
    await wrapper.find('[data-test="fetch-model-catalog"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('old-provider/retired-model')
    await wrapper.find('[data-test="catalog-model-a1-dev/gemini-4-argon"] input[type="checkbox"]').setValue(true)
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith([{ group_id: 'a1', origin: 'qq:GroupMessage:a1', enabled: true, models: ['old-provider/retired-model', 'dev/gemini-4-argon'] }])
  })

  it('keeps configuration usable when bot status is offline', async () => {
    getStatus.mockRejectedValue(new Error('offline'))
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.find('textarea').exists()).toBe(true)
    expect(wrapper.find('[data-test="bot-status-a1"]').exists()).toBe(false)
  })
})
