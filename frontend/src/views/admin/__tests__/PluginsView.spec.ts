import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import PluginsView from '../PluginsView.vue'
import { PDialog, PEmptyState, PPageHeader } from '@/components/passion'
import type { PluginUISession } from '@/api/admin'
import '../../user/__tests__/nativeDialog'

enableAutoUnmount(afterEach)

const {
  listPlugins,
  uploadPlugin,
  enablePlugin,
  disablePlugin,
  removePlugin,
  getPluginConfig,
  testPlugin,
  pluginStatus,
  showError,
  savePluginConfig,
  createUISession,
  stepUpRun,
} = vi.hoisted(() => ({
  listPlugins: vi.fn(),
  uploadPlugin: vi.fn(),
  enablePlugin: vi.fn(),
  disablePlugin: vi.fn(),
  removePlugin: vi.fn(),
  getPluginConfig: vi.fn(),
  testPlugin: vi.fn(),
  pluginStatus: vi.fn(),
  showError: vi.fn(),
  savePluginConfig: vi.fn(),
  createUISession: vi.fn(),
  stepUpRun: vi.fn((action: () => Promise<unknown>) => action()),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    plugins: {
      list: listPlugins,
      upload: uploadPlugin,
      enable: enablePlugin,
      disable: disablePlugin,
      remove: removePlugin,
      getConfig: getPluginConfig,
      saveConfig: savePluginConfig,
      test: testPlugin,
      status: pluginStatus,
      createUISession,
    },
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError,
    showSuccess: vi.fn(),
    showInfo: vi.fn(),
  }),
}))

vi.mock('@/composables/useStepUp', () => ({
  useStepUp: () => ({ run: stepUpRun }),
  isStepUpBlocked: () => false,
  isStepUpCancelled: () => false,
  stepUpBlockReason: () => '',
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key }),
}))

const plugin = {
  id: 7,
  plugin_key: 'local.test.transport',
  name: 'Test Transport',
  version: '1.0.0',
  description: '',
  author: 'test',
  manifest: {
    schema_version: 1,
    id: 'local.test.transport',
    name: 'Test Transport',
    version: '1.0.0',
    requires: {
      sub2api: '>=0.1.0',
      plugin_protocol: 1,
      transport_api: 1,
      ui_bridge: 1,
    },
    capabilities: [],
    ui: { entrypoint: 'ui/index.html' },
  },
  binary_sha256: 'a'.repeat(64),
  signature_status: 'trusted' as const,
  state: 'disabled' as const,
  last_error: '',
  installed_at: '2026-08-22T00:00:00Z',
  updated_at: '2026-08-22T00:00:00Z',
  bindings: [
    {
      id: 1,
      plugin_id: 7,
      capability: 'openai.oauth.outbound_transport.v1',
      platform: 'openai',
      account_type: 'oauth',
      enabled: false,
      rollout_percent: 100,
    },
  ],
  compatibility: {
    compatible: true,
    tested: true,
    status: 'compatible' as const,
    message: '',
    current_sub2api_version: '0.1.0',
    required_sub2api_version: '>=0.1.0',
    recommended_sub2api_version: '0.1.0',
    plugin_protocol: 1,
    transport_api: 1,
    ui_bridge: 1,
  },
  runtime_healthy: false,
  runtime_message: '',
}

function mountView() {
  return mount(PluginsView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Icon: true,
        TotpStepUpDialog: true,
      },
    },
  })
}

describe('管理员插件页二次验证', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    stepUpRun.mockImplementation((action: () => Promise<unknown>) => action())
    listPlugins.mockResolvedValue([plugin])
    uploadPlugin.mockResolvedValue(plugin)
    enablePlugin.mockResolvedValue(plugin)
    disablePlugin.mockResolvedValue(plugin)
    removePlugin.mockResolvedValue(undefined)
    getPluginConfig.mockResolvedValue({})
    testPlugin.mockResolvedValue({ success: true, message: 'ok', latency_ms: 1 })
    pluginStatus.mockResolvedValue({ healthy: true, message: 'running' })
    savePluginConfig.mockResolvedValue({ enabled: true })
    createUISession.mockResolvedValue({
      url: '/api/v1/plugin-ui/token/index.html#bridge_token=bridge',
      bridge_token: 'bridge',
      ui_bridge_version: 1,
      expires_at: '2026-08-22T01:00:00Z',
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    document.body.innerHTML = ''
  })

  it('启用插件通过 step-up 控制器执行', async () => {
    const wrapper = mountView()
    await flushPromises()

    const button = wrapper.findAll('button').find((item) => item.text().includes('admin.plugins.enable'))
    expect(button).toBeDefined()
    await button!.trigger('click')
    await flushPromises()

    expect(stepUpRun).toHaveBeenCalledTimes(1)
    expect(enablePlugin).toHaveBeenCalledWith(7, 100, false)
  })

  it.each([7, 8])('keeps the latest session when reopening configuration for plugin %s', async (id) => {
    let resolveOld!: (session: PluginUISession) => void
    createUISession.mockReturnValueOnce(new Promise<PluginUISession>((resolve) => { resolveOld = resolve }))
    listPlugins.mockResolvedValue([plugin, { ...plugin, id: 8, name: 'Other Transport' }])
    const wrapper = mountView()
    await flushPromises()
    const buttons = wrapper.findAll('[data-test="plugin-configure"]')
    await buttons[0].trigger('click')
    wrapper.getComponent(PDialog).vm.$emit('close', 'trigger')
    await buttons[id === 7 ? 0 : 1].trigger('click')
    await flushPromises()
    const currentURL = wrapper.get('iframe').attributes('src')

    resolveOld({ url: '/obsolete-session', bridge_token: 'old', ui_bridge_version: 1, expires_at: '' })
    await flushPromises()
    expect(wrapper.get('iframe').attributes('src')).toBe(currentURL)
  })

  it('ignores an old session error while the reopened configuration is loading', async () => {
    let rejectOld!: (error: Error) => void
    let resolveCurrent!: (session: PluginUISession) => void
    createUISession
      .mockReturnValueOnce(new Promise((_, reject) => { rejectOld = reject }))
      .mockReturnValueOnce(new Promise<PluginUISession>((resolve) => { resolveCurrent = resolve }))
    const wrapper = mountView()
    await flushPromises()
    const button = wrapper.get('[data-test="plugin-configure"]')
    await button.trigger('click')
    wrapper.getComponent(PDialog).vm.$emit('close', 'trigger')
    await button.trigger('click')
    rejectOld(new Error('obsolete failure'))
    await flushPromises()

    expect(wrapper.text()).not.toContain('obsolete failure')
    expect(wrapper.text()).toContain('admin.plugins.loadingUI')
    resolveCurrent({ url: '/current-session', bridge_token: 'current', ui_bridge_version: 1, expires_at: '' })
    await flushPromises()
    await wrapper.get('iframe').trigger('load')
    expect(wrapper.get('iframe').attributes('src')).toBe('/current-session')
    expect(wrapper.text()).not.toContain('admin.plugins.loadingUI')
  })

  it('does not restore a session after the configuration dialog closes', async () => {
    let resolveSession!: (session: PluginUISession) => void
    createUISession.mockReturnValueOnce(new Promise<PluginUISession>((resolve) => { resolveSession = resolve }))
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-configure"]').trigger('click')
    wrapper.getComponent(PDialog).vm.$emit('close', 'trigger')
    resolveSession({ url: '/closed-session', bridge_token: 'old', ui_bridge_version: 1, expires_at: '' })
    await flushPromises()
    expect(wrapper.find('iframe').exists()).toBe(false)
  })

  it('上传插件通过 step-up 控制器执行', async () => {
    const wrapper = mountView()
    await flushPromises()
    const input = wrapper.get('input[type="file"]')
    Object.defineProperty(input.element, 'files', {
      configurable: true,
      value: [new File(['plugin'], 'transport.s2plugin', { type: 'application/zip' })],
    })

    await input.trigger('change')
    await flushPromises()

    expect(stepUpRun).toHaveBeenCalledTimes(1)
    expect(uploadPlugin).toHaveBeenCalledTimes(1)
  })

  it('uses shared surfaces and associates the traffic label with its native slider', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.findComponent(PPageHeader).exists()).toBe(true)
    expect(wrapper.get('.plugins-page').attributes('data-palette')).toBe('blue')
    const slider = wrapper.get('input[type="range"]')
    expect(wrapper.get(`label[for="${slider.attributes('id')}"]`).text()).toBe('admin.plugins.rollout')
    expect(slider.attributes('aria-valuetext')).toBe('100%')
    expect(wrapper.get('.plugin-notes').attributes('open')).toBeUndefined()
  })

  it('keeps a failed initial list distinct from an empty list and supports retry', async () => {
    listPlugins.mockRejectedValueOnce(new Error('list unavailable'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('[data-test="plugin-list-error"]').text()).toContain('list unavailable')
    expect(wrapper.findComponent(PEmptyState).exists()).toBe(false)
    await wrapper.get('[data-test="plugin-list-error"] button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="plugin-list-error"]').exists()).toBe(false)
    expect(wrapper.findAll('.plugin-card')).toHaveLength(1)
  })

  it('retains installed plugins when a refresh fails', async () => {
    const wrapper = mountView()
    await flushPromises()
    listPlugins.mockRejectedValueOnce(new Error('refresh unavailable'))
    await wrapper.get('[data-test="plugin-refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('.plugin-card').text()).toContain(plugin.name)
    expect(wrapper.find('[data-test="plugin-list-error"]').exists()).toBe(true)
    expect(wrapper.findComponent(PEmptyState).exists()).toBe(false)
  })

  it('shows an empty state only after a successful empty response', async () => {
    listPlugins.mockResolvedValue([])
    const wrapper = mountView()
    await nextTick()
    expect(wrapper.find('.plugin-loading').exists()).toBe(true)
    expect(wrapper.findComponent(PEmptyState).exists()).toBe(false)
    await flushPromises()
    expect(wrapper.findComponent(PEmptyState).exists()).toBe(true)
    expect(wrapper.find('.plugin-loading').exists()).toBe(false)
  })

  it('passes the selected percentage through the original enable API', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('input[type="range"]').setValue('37')
    expect(wrapper.get('output').text()).toBe('37%')
    await wrapper.get('[data-test="plugin-enable"]').trigger('click')
    await flushPromises()
    expect(enablePlugin).toHaveBeenCalledWith(7, 37, false)
  })

  it.each(['starting', 'incompatible'])('prevents enabling a %s plugin', async (state) => {
    listPlugins.mockResolvedValue([{ ...plugin, state, compatibility: { ...plugin.compatibility, compatible: state !== 'incompatible' } }])
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('[data-test="plugin-enable"]').attributes('disabled')).toBeDefined()
    expect(enablePlugin).not.toHaveBeenCalled()
  })

  it('preserves the enabled binding restrictions and disable confirmation', async () => {
    listPlugins.mockResolvedValue([{ ...plugin, state: 'enabled', bindings: [{ ...plugin.bindings[0], enabled: true }] }])
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('input[type="range"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-test="plugin-uninstall"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-test="plugin-disable"]').trigger('click')
    expect(wrapper.get('.p-confirm-dialog').text()).toContain(plugin.name)
    await wrapper.get('[data-confirm-cancel]').trigger('click')
    expect(disablePlugin).not.toHaveBeenCalled()
    await wrapper.get('[data-test="plugin-disable"]').trigger('click')
    await wrapper.get('[data-confirm-action]').trigger('click')
    await flushPromises()
    expect(disablePlugin).toHaveBeenCalledWith(7)
    expect(stepUpRun).toHaveBeenCalledTimes(1)
  })

  it('preserves untested-version consent', async () => {
    listPlugins.mockResolvedValue([{ ...plugin, compatibility: { ...plugin.compatibility, tested: false, status: 'untested' } }])
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-enable"]').trigger('click')
    await wrapper.get('[data-confirm-cancel]').trigger('click')
    expect(enablePlugin).not.toHaveBeenCalled()
    await wrapper.get('[data-test="plugin-enable"]').trigger('click')
    await wrapper.get('[data-confirm-action]').trigger('click')
    await flushPromises()
    expect(enablePlugin).toHaveBeenCalledWith(7, 100, true)
  })

  it('requires confirmation and step-up to uninstall', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-uninstall"]').trigger('click')
    await wrapper.get('dialog.p-confirm-dialog').trigger('cancel')
    expect(removePlugin).not.toHaveBeenCalled()
    await wrapper.get('[data-test="plugin-uninstall"]').trigger('click')
    await wrapper.get('[data-confirm-action]').trigger('click')
    await flushPromises()
    expect(removePlugin).toHaveBeenCalledWith(7)
    expect(stepUpRun).toHaveBeenCalledTimes(1)
  })

  it('tests plugins through step-up and prevents concurrent card actions', async () => {
    let resolveTest!: (result: unknown) => void
    testPlugin.mockReturnValueOnce(new Promise(resolve => { resolveTest = resolve }))
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-test"]').trigger('click')
    expect(testPlugin).toHaveBeenCalledWith(7)
    expect(stepUpRun).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-test="plugin-enable"]').attributes('disabled')).toBeDefined()
    resolveTest({ success: false, message: 'fixture failed' })
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('fixture failed')
    expect(wrapper.get('[data-test="plugin-enable"]').attributes('disabled')).toBeUndefined()
  })

  it('rejects other file extensions without uploading', async () => {
    const wrapper = mountView()
    await flushPromises()
    const input = wrapper.get('input[type="file"]')
    Object.defineProperty(input.element, 'files', { configurable: true, value: [new File(['bad'], 'plugin.zip')] })
    await input.trigger('change')
    expect(showError).toHaveBeenCalledWith('admin.plugins.fileRequired')
    expect(uploadPlugin).not.toHaveBeenCalled()
    expect((input.element as HTMLInputElement).value).toBe('')
  })

  it('retries UI session failures without removing iframe sandbox restrictions', async () => {
    createUISession.mockRejectedValueOnce(new Error('ui session unavailable'))
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-configure"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('dialog').text()).toContain('ui session unavailable')
    await wrapper.get('dialog .p-error-state button').trigger('click')
    await flushPromises()
    const frame = wrapper.get('iframe')
    expect(frame.attributes('sandbox')).toBe('allow-scripts')
    expect(frame.attributes('referrerpolicy')).toBe('no-referrer')
    await frame.trigger('load')
    expect(wrapper.find('.plugin-ui-status').exists()).toBe(false)
  })

  async function configure() {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="plugin-configure"]').trigger('click')
    await flushPromises()
    await wrapper.get('iframe').trigger('load')
    const frame = wrapper.get('iframe').element as HTMLIFrameElement
    const postMessage = vi.spyOn(frame.contentWindow!, 'postMessage')
    function send(data: Record<string, unknown>, origin = 'null', source: MessageEventSource | null = frame.contentWindow) {
      window.dispatchEvent(new MessageEvent('message', { origin, source, data: {
        source: 'sub2api-plugin-ui', bridge_token: 'bridge', ...data,
      } }))
    }
    return { wrapper, frame, postMessage, send }
  }

  it('accepts configuration, test and read-only status messages from the verified frame', async () => {
    const { send, postMessage } = await configure()
    send({ type: 'config.load', request_id: 'load' })
    await flushPromises()
    expect(getPluginConfig).toHaveBeenCalledWith(7)
    expect(postMessage).toHaveBeenLastCalledWith(expect.objectContaining({ type: 'config.load.result', ok: true, bridge_token: 'bridge' }), '*')
    send({ type: 'config.save', request_id: 'save', config: { mode: 'test' } })
    await flushPromises()
    expect(savePluginConfig).toHaveBeenCalledWith(7, { mode: 'test' })
    send({ type: 'config.test', request_id: 'test' })
    await flushPromises()
    expect(testPlugin).toHaveBeenCalledWith(7)
    expect(stepUpRun).toHaveBeenCalledTimes(2)
    send({ type: 'plugin.status', request_id: 'status' })
    await flushPromises()
    expect(pluginStatus).toHaveBeenCalledWith(7)
    expect(stepUpRun).toHaveBeenCalledTimes(2)
  })

  it('rejects untrusted message origins, sources, tokens and malformed request ids', async () => {
    const { send } = await configure()
    send({ type: 'config.load', request_id: 'wrong-origin' }, 'https://example.invalid')
    send({ type: 'config.load', request_id: 'wrong-frame' }, 'null', window)
    send({ type: 'config.load', request_id: 'wrong-token', bridge_token: 'wrong' })
    send({ type: 'config.load', request_id: 'wrong-source', source: 'other' })
    send({ type: 'config.load', request_id: '  ' })
    send({ type: 'config.load' })
    await flushPromises()
    expect(getPluginConfig).not.toHaveBeenCalled()
  })

  it('rejects duplicate in-flight requests and drops responses after iframe navigation', async () => {
    let resolveConfig!: (config: Record<string, unknown>) => void
    getPluginConfig.mockReturnValueOnce(new Promise(resolve => { resolveConfig = resolve }))
    const { wrapper, send, postMessage } = await configure()
    send({ type: 'config.load', request_id: 'one' })
    send({ type: 'config.load', request_id: 'one' })
    expect(getPluginConfig).toHaveBeenCalledTimes(1)
    await wrapper.get('iframe').trigger('load')
    resolveConfig({ mode: 'old' })
    await flushPromises()
    expect(postMessage).not.toHaveBeenCalled()
  })

  it('clamps resize messages and removes the frame when the dialog closes', async () => {
    const { wrapper, send } = await configure()
    send({ type: 'ui.resize', height: 2000 })
    await flushPromises()
    expect(wrapper.get('.plugin-ui-container').attributes('style')).toContain('960px')
    send({ type: 'ui.resize', height: 10 })
    await flushPromises()
    expect(wrapper.get('.plugin-ui-container').attributes('style')).toContain('520px')
    await wrapper.get('dialog').trigger('cancel')
    expect(wrapper.find('iframe').exists()).toBe(false)
  })

  it('does not forward an older response into a new session that reuses its request id', async () => {
    let resolveOld!: (config: Record<string, unknown>) => void
    let resolveCurrent!: (config: Record<string, unknown>) => void
    getPluginConfig
      .mockReturnValueOnce(new Promise(resolve => { resolveOld = resolve }))
      .mockReturnValueOnce(new Promise(resolve => { resolveCurrent = resolve }))
    const { wrapper, send } = await configure()
    send({ type: 'config.load', request_id: 'shared-id' })
    wrapper.getComponent(PDialog).vm.$emit('close', 'trigger')
    await nextTick()
    await wrapper.get('[data-test="plugin-configure"]').trigger('click')
    await flushPromises()
    const frame = wrapper.get('iframe').element as HTMLIFrameElement
    const postMessage = vi.spyOn(frame.contentWindow!, 'postMessage')
    window.dispatchEvent(new MessageEvent('message', { origin: 'null', source: frame.contentWindow, data: {
      source: 'sub2api-plugin-ui', bridge_token: 'bridge', type: 'config.load', request_id: 'shared-id',
    } }))
    resolveOld({ mode: 'obsolete' })
    await flushPromises()
    expect(postMessage).not.toHaveBeenCalled()
    resolveCurrent({ mode: 'current' })
    await flushPromises()
    expect(postMessage).toHaveBeenCalledWith(expect.objectContaining({ config: { mode: 'current' } }), '*')
  })

  it('keeps a deferred verified write bound to its original plugin', async () => {
    let runWrite!: () => Promise<unknown>
    stepUpRun.mockImplementationOnce((action: () => Promise<unknown>) => new Promise(resolve => {
      runWrite = () => action().then(resolve)
    }))
    listPlugins.mockResolvedValue([plugin, { ...plugin, id: 8, name: 'Other Transport' }])
    const { wrapper, send } = await configure()
    send({ type: 'config.save', request_id: 'save-old', config: { mode: 'old-plugin' } })
    wrapper.getComponent(PDialog).vm.$emit('close', 'trigger')
    await nextTick()
    await wrapper.findAll('[data-test="plugin-configure"]')[1].trigger('click')
    await flushPromises()
    await runWrite()
    await flushPromises()
    expect(savePluginConfig).toHaveBeenCalledWith(7, { mode: 'old-plugin' })
  })
})
