import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en/qqModelMonitor'
import zh from '@/i18n/locales/zh/qqModelMonitor'
import type { QQModelMonitorConfig } from '@/api/admin/qqModelMonitor'
import QQModelMonitorPanel from '../QQModelMonitorPanel.vue'

const { getConfig, getStatus, saveConfig, get } = vi.hoisted(() => ({
  getConfig: vi.fn(), getStatus: vi.fn(), saveConfig: vi.fn(), get: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  apiClient: {
    get,
    put: async (_path: string, config: QQModelMonitorConfig) => ({ data: await saveConfig(config) }),
  },
}))

const group = { group_id: 'a1', group_name: '群一', origin: 'qq:GroupMessage:a1', enabled: true, models: ['retired/model'] }
const enrolled = { group_id: 'b2', group_name: '群二', origin: 'bot:GroupMessage:b2', enabled: false, models: [] }
const config = { version: 'v1', groups: [group] }
const pollInterval = 15_000
const saveButton = '[data-test="save-monitor-config"]'

function mountPanel(locale = 'en') {
  const i18n = createI18n({ legacy: false, locale, messages: { en: { qqModelMonitor: en }, zh: { qqModelMonitor: zh } } })
  return mount(QQModelMonitorPanel, { global: { plugins: [i18n] } })
}

async function chooseSelectOption(panel: ReturnType<typeof mountPanel>, selector: string, label: string) {
  const trigger = panel.get(selector)
  await trigger.trigger('keydown', { key: 'Enter' })
  const listbox = panel.get(`[id="${trigger.attributes('aria-controls')}"]`)
  const option = listbox.findAll('[role="option"]').find(item => item.text() === label)
  if (!option) throw new Error(`Missing select option: ${label}`)
  await option.trigger('click')
}

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(done => { resolve = done })
  return { promise, resolve }
}

function setVisibility(state: DocumentVisibilityState) {
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue(state)
  document.dispatchEvent(new Event('visibilitychange'))
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.resetAllMocks()
  setVisibility('visible')
  getConfig.mockResolvedValue(config)
  getStatus.mockResolvedValue({ groups: [{ group_id: 'a1', last_run_at: '2026-12-04T01:00:00Z', last_status: 'success', model_results: [{ model: 'retired/model', status: 'success', duration_ms: 2100 }] }] })
  saveConfig.mockImplementation(async update => ({ ...update, version: 'v2' }))
  get.mockImplementation(async (path: string) => {
    if (path === '/admin/qq-model-monitor/config') return { data: await getConfig() }
    if (path === '/admin/qq-model-monitor/status') return { data: await getStatus() }
    throw new Error('Unexpected endpoint: ' + path)
  })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('QQModelMonitorPanel', () => {
  it('keeps routing IDs separate from numeric group numbers, reported names and editable notes', async () => {
    const openId = 'ABCD1234567890F12345EF67'
    const unnamed = { ...group, group_id: openId, group_name: openId, origin: 'qq_official:GroupMessage:' + openId }
    const numeric = { ...enrolled, group_id: '12345678', group_name: '', origin: 'onebot:GroupMessage:12345678' }
    getConfig.mockResolvedValueOnce({ version: 'v1', groups: [group, unnamed, numeric] })
    const panel = mountPanel('zh')
    await flushPromises()
    const card = panel.get('[data-test="group-card-' + openId + '"]')
    expect(card.get('h4').text()).toBe('未命名群 · ABCD…EF67')
    expect(card.get('details code').text()).toBe(openId)
    expect(panel.get('[data-test="group-card-a1"] h4').text()).toBe('群一')
    expect(panel.get('[data-test="group-card-12345678"] h4').text()).toBe('12345678')
    await card.get('input[type="text"]').setValue('技术交流群')
    expect(card.get('h4').text()).toBe('技术交流群')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[0][0].groups[1]).toEqual({ ...unnamed, group_remark: '技术交流群' })
    expect(panel.get('[data-test="group-card-' + openId + '"] h4').text()).toBe('技术交流群')
  })

  it.each(['en', 'zh'])('explains in-group enrollment and only loads configuration and bot status (%s)', async locale => {
    getConfig.mockResolvedValue({ version: 'v1', groups: [] })
    const panel = mountPanel(locale)
    await flushPromises()
    expect(panel.text()).toContain('/设置模型监控')
    expect(panel.find('[data-test="empty-groups"]').exists()).toBe(true)
    expect(panel.find('input[type="password"], #new-group-id, [data-test="add-group-form"]').exists()).toBe(false)
    expect(panel.find('[data-test="model-catalog"], [data-test="fetch-model-catalog"]').exists()).toBe(false)
    expect(get.mock.calls.map(([path]) => path).sort()).toEqual(['/admin/qq-model-monitor/config', '/admin/qq-model-monitor/status'])
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
  })

  it('shows a newly enrolled group on a visible poll, paused until configured and enabled', async () => {
    const panel = mountPanel()
    await flushPromises()
    expect(panel.get('[data-test="bot-status-a1"]').text()).toContain('2.1s')
    getConfig.mockResolvedValue({ version: 'enrolled', groups: [group, enrolled] })
    await vi.advanceTimersByTimeAsync(pollInterval)
    const card = panel.get('[data-test="group-card-b2"]')
    const enabled = card.get('[role="switch"]')
    expect(enabled.attributes('aria-checked')).toBe('false')
    await enabled.trigger('click')
    expect(enabled.attributes('aria-checked')).toBe('true')
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
    await card.get('textarea').setValue('new/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[0][0]).toEqual({ version: 'enrolled', groups: [group, { ...enrolled, enabled: true, models: ['new/model'] }] })
    expect(card.get('[data-test="selected-models-b2"]').text()).toContain('new/model')
    expect(panel.text()).toContain(en.saved)
  })

  it('keeps status text and meaning independent of the palette and group switch', async () => {
    getStatus.mockResolvedValueOnce({ groups: [{ group_id: 'a1', last_status: 'partial', last_run_at: '2026-12-04T01:00:00Z',
      model_results: ['success', 'error', 'timeout'].map(status => ({ model: 'test/' + status, status, duration_ms: 1000 })) }] })
    const panel = mountPanel('zh')
    await flushPromises()
    const results = panel.findAll('[data-test="bot-status-a1"] .p-status')
    expect(results.map(item => item.text())).toEqual(['正常', '异常', '超时'])
    expect(results.map(item => item.attributes('data-tone'))).toEqual(['success', 'danger', 'warning'])
    expect(panel.get('[role=switch]').attributes('aria-checked')).toBe('true')
    expect(saveConfig).not.toHaveBeenCalled()
  })

  it('keeps existing models, normalizes manual entries, and uses the returned version for the next save', async () => {
    const panel = mountPanel()
    await flushPromises()
    expect(panel.find('[data-test="model-catalog"]').exists()).toBe(false)
    await panel.get('textarea').setValue('retired/model, new/model\nnew/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[0][0]).toEqual({ version: 'v1', groups: [{ ...group, models: ['retired/model', 'new/model'] }] })
    await panel.get('[data-test="remove-group-a1"]').trigger('click')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[1][0]).toEqual({ version: 'v2', groups: [] })
  })

  it('allows editing and saving when bot status is offline', async () => {
    getStatus.mockRejectedValue(new Error('offline'))
    const panel = mountPanel()
    await flushPromises()
    await panel.get('textarea').setValue('manual/model')
    expect(panel.find('[data-test="bot-status-a1"]').exists()).toBe(false)
    expect(panel.get('textarea').element.value).toBe('manual/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[0][0]).toEqual({ version: 'v1', groups: [{ ...group, models: ['retired/model', 'manual/model'] }] })
  })

  it('keeps the draft on conflict and on failed reload until an explicit reload succeeds', async () => {
    saveConfig.mockRejectedValueOnce({ status: 409 })
    const panel = mountPanel()
    await flushPromises()
    await panel.get('textarea').setValue('draft/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(panel.get('[role="alert"]').text()).toMatch(/reload/i)
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
    getConfig.mockResolvedValue({ version: 'v3', groups: [enrolled] })
    await vi.advanceTimersByTimeAsync(pollInterval)
    expect(panel.get('textarea').element.value).toBe('draft/model')
    getConfig.mockRejectedValueOnce(new Error('offline'))
    await panel.get('[data-test="reload-conflict"]').trigger('click')
    await flushPromises()
    expect(panel.get('textarea').element.value).toBe('draft/model')
    getConfig.mockResolvedValueOnce({ groups: [enrolled] })
    await panel.get('[data-test="reload-conflict"]').trigger('click')
    await flushPromises()
    expect(panel.get('textarea').element.value).toBe('draft/model')
    await panel.get('[data-test="reload-conflict"]').trigger('click')
    await flushPromises()
    expect(panel.find('[data-test="group-card-a1"]').exists()).toBe(false)
    expect(panel.get('[data-test="group-card-b2"]').text()).toContain('群二')
    expect(panel.find('[data-test="reload-conflict"]').exists()).toBe(false)
  })

  it('requires a configuration version before allowing a save', async () => {
    getConfig.mockResolvedValueOnce({ groups: [group] })
    const panel = mountPanel()
    await flushPromises()
    await panel.get('textarea').setValue('draft/model')
    expect(panel.get('[role="alert"]').text()).toMatch(/reload/i)
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
    expect(saveConfig).not.toHaveBeenCalled()
  })

  it('protects edits made during a pending refresh and retains their base version', async () => {
    const panel = mountPanel()
    await flushPromises()
    const refresh = deferred<QQModelMonitorConfig>()
    getConfig.mockReturnValueOnce(refresh.promise)
    await vi.advanceTimersByTimeAsync(pollInterval)
    await panel.get('textarea').setValue('draft/model')
    refresh.resolve({ version: 'another-version', groups: [enrolled] })
    await flushPromises()
    expect(panel.get('textarea').element.value).toBe('draft/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    expect(saveConfig.mock.calls[0][0]).toEqual({ version: 'v1', groups: [{ ...group, models: ['retired/model', 'draft/model'] }] })
  })

  it('ignores an outdated refresh response even after a save makes the editor clean again', async () => {
    const panel = mountPanel()
    await flushPromises()
    const refresh = deferred<QQModelMonitorConfig>()
    getConfig.mockReturnValueOnce(refresh.promise)
    await vi.advanceTimersByTimeAsync(pollInterval)
    await panel.get('textarea').setValue('saved/model')
    await panel.get(saveButton).trigger('click')
    await flushPromises()
    refresh.resolve(config)
    await flushPromises()
    expect(panel.get('[data-test="selected-models-a1"]').text()).toContain('saved/model')
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
  })

  it('pastes several names as tags, keeps their order and removes individual tags', async () => {
    const panel = mountPanel('zh')
    await flushPromises()
    await panel.get('textarea').trigger('paste', { clipboardData: { getData: () => 'a/model，b；c\nd a/model' } })
    const tags = panel.get('[data-test="selected-models-a1"]')
    expect(tags.findAll('code').map(tag => tag.text())).toEqual(['retired/model', 'a/model', 'b', 'c', 'd'])
    await tags.get('[aria-label="移除模型 b"]').trigger('click')
    await panel.get('textarea').setValue('typed/model')
    await panel.get('textarea').trigger('keydown.enter')
    expect(panel.get('textarea').element.value).toBe('')
    await panel.get(saveButton).trigger('click')
    expect(saveConfig.mock.calls[0][0].groups[0].models).toEqual(['retired/model', 'a/model', 'c', 'd', 'typed/model'])
  })

  it('pastes and removes models only in the targeted group card', async () => {
    getConfig.mockResolvedValue({ version: 'v1', groups: [enrolled, group] })
    const panel = mountPanel()
    await flushPromises()
    const card = panel.get('[data-test="group-card-a1"]')
    await card.get('textarea').trigger('paste', { clipboardData: { getData: () => 'lab/a,lab/b,lab/c' } })
    await card.get('[aria-label="Remove model lab/b"]').trigger('click')
    await panel.get(saveButton).trigger('click')
    expect(saveConfig.mock.calls[0][0].groups).toEqual([enrolled, { ...group, models: ['retired/model', 'lab/a', 'lab/c'] }])
  })

  it('saves billing sections, display mode, and same-price model order', async () => {
    const models = ['token-a/model', 'token-b/model', 'paid-a/model', 'paid-b/model']
    getConfig.mockResolvedValue({ version: 'v1', groups: [{ ...group, models }] })
    const panel = mountPanel('en')
    await flushPromises()

    await chooseSelectOption(panel, '[data-test="model-billing-a1-token-b/model"]', 'Per request')
    await chooseSelectOption(panel, '[data-test="model-billing-a1-paid-a/model"]', 'Per request')
    await chooseSelectOption(panel, '[data-test="model-mode-a1-token-a/model"]', 'Success rate')
    await panel.get('[data-test="move-model-up-a1-paid-a/model"]').trigger('click')
    await panel.get(saveButton).trigger('click')
    await flushPromises()

    expect(saveConfig.mock.calls[0][0].groups).toEqual([{
      ...group,
      models: ['token-a/model', 'paid-a/model', 'token-b/model', 'paid-b/model'],
      usage_models: ['paid-a/model', 'token-b/model'],
      success_rate_models: ['token-a/model'],
    }])
  })

  it('rejects oversized batches without partially applying or discarding input', async () => {
    const models = Array.from({ length: 99 }, (_, i) => 'model-' + i)
    getConfig.mockResolvedValue({ version: 'v1', groups: [{ ...group, models }] })
    const panel = mountPanel('zh')
    await flushPromises()
    await panel.get('textarea').trigger('paste', { clipboardData: { getData: () => 'new/model,another/model' } })
    expect(panel.get('textarea').element.value).toBe('new/model,another/model')
    expect(panel.get('textarea').attributes('aria-invalid')).toBe('true')
    expect(panel.get('[role=alert]').text()).toContain('100')
    expect(panel.get('[data-test="selected-models-a1"]').findAll('code')).toHaveLength(99)
    expect(panel.get(saveButton).attributes('disabled')).toBeDefined()
    await panel.get('textarea').setValue('new/model')
    await panel.get(saveButton).trigger('click')
    expect(saveConfig.mock.calls[0][0].groups[0].models).toEqual([...models, 'new/model'])
  })

  it('only requests data while visible and ignores obsolete responses after hiding or unmounting', async () => {
    setVisibility('hidden')
    const panel = mountPanel()
    await vi.advanceTimersByTimeAsync(pollInterval * 2)
    expect(get).not.toHaveBeenCalled()

    const stale = deferred<QQModelMonitorConfig>()
    getConfig.mockReturnValueOnce(stale.promise)
    setVisibility('visible')
    await flushPromises()
    expect(get).toHaveBeenCalledTimes(2)
    setVisibility('hidden')
    await vi.advanceTimersByTimeAsync(pollInterval * 2)
    expect(get).toHaveBeenCalledTimes(2)
    setVisibility('visible')
    await flushPromises()
    stale.resolve({ version: 'stale', groups: [] })
    await flushPromises()
    expect(panel.get('[data-test="group-card-a1"]').exists()).toBe(true)

    panel.unmount()
    expect(vi.getTimerCount()).toBe(0)
    vi.clearAllMocks()
    setVisibility('visible')
    await vi.advanceTimersByTimeAsync(pollInterval * 2)
    expect(get).not.toHaveBeenCalled()
  })
})
