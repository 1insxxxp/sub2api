import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import TrialConfigDialog from '../TrialConfigDialog.vue'

const { getTrialConfig, saveTrialConfig, actor } = vi.hoisted(() => ({
  getTrialConfig: vi.fn(), saveTrialConfig: vi.fn(),
  actor: { user: { id: 1, role: 'admin' }, token: 'session' },
}))
vi.mock('@/api/admin/trials', () => ({ getTrialConfig, saveTrialConfig }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => reactive(actor) }))
const config = () => ({ enabled: true, amount: 15, ai_base_url: '', ai_model: '', ai_key_configured: true })
const views: VueWrapper[] = []
async function render() {
  const view = mount(TrialConfigDialog, { attachTo: document.body, global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport, common: { cancel: '取消' } } } })], stubs: { Icon: true, transition: true } } })
  views.push(view)
  await flushPromises()
  return view
}
function input(name: string) { return document.querySelector<HTMLInputElement>(`[data-test="trial-config-${name}"]`)! }
async function setInput(name: string, value: string) { input(name).value = value; input(name).dispatchEvent(new Event('input', { bubbles: true })); await flushPromises() }
async function submit() { document.querySelector<HTMLFormElement>('#trial-config-form')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })); await flushPromises() }
beforeEach(() => {
  vi.resetAllMocks()
  reactive(actor).user = { id: 1, role: 'admin' }
  getTrialConfig.mockResolvedValue(config())
  saveTrialConfig.mockResolvedValue(config())
})
afterEach(() => { views.splice(0).forEach(view => view.unmount()); document.body.innerHTML = '' })

describe('trial settings', () => {
  it('loads the default integer amount and preserves a blank key', async () => {
    const view = await render()
    expect(input('amount').value).toBe('15')
    expect(input('key').value).toBe('')
    await submit()
    expect(saveTrialConfig).toHaveBeenCalledWith({ enabled: true, amount: 15, ai_base_url: '', ai_model: '' }, expect.anything())
    expect(view.emitted('saved')).toHaveLength(1)
  })
  it.each(['', '0', '-1', '1.5', '1001'])('rejects invalid amount %s before submitting', async value => {
    await render(); await setInput('amount', value); await submit()
    expect(saveTrialConfig).not.toHaveBeenCalled()
    expect(document.querySelector<HTMLButtonElement>('[data-test="trial-config-save"]')!.disabled).toBe(true)
  })
  it.each(['1', '1000'])('accepts boundary amount %s', async value => {
    await render(); await setInput('amount', value); await submit()
    expect(saveTrialConfig.mock.calls[0][0].amount).toBe(Number(value))
  })
  it('clears a configured key only with the explicit flag', async () => {
    await render(); await setInput('key', 'replacement')
    input('clear-key').click(); await flushPromises(); await submit()
    expect(input('key')).toBeNull()
    expect(saveTrialConfig).toHaveBeenCalledWith({ enabled: true, amount: 15, ai_base_url: '', ai_model: '', clear_ai_key: true }, expect.anything())
  })
  it('sends a nonblank replacement key', async () => {
    await render(); await setInput('key', 'replacement'); await submit()
    expect(saveTrialConfig.mock.calls[0][0].ai_api_key).toBe('replacement')
  })
  it('keeps the loaded form after a save failure and serializes saves', async () => {
    await render()
    let rejectSave!: (value: unknown) => void
    saveTrialConfig.mockReturnValueOnce(new Promise((_resolve, reject) => { rejectSave = reject }))
    await submit(); await submit()
    expect(saveTrialConfig).toHaveBeenCalledTimes(1)
    rejectSave(new Error('network')); await flushPromises()
    expect(document.body.textContent).toContain('配置保存失败')
    expect(input('amount').value).toBe('15')
  })
  it('closes and aborts when the admin session changes', async () => {
    const view = await render()
    reactive(actor).user = { id: 1, role: 'sub_admin' }; await flushPromises()
    expect(view.emitted('close')).toHaveLength(1)
    expect(document.querySelector('#trial-config-form')).toBeNull()
    expect(getTrialConfig.mock.calls[0][0].aborted).toBe(true)
  })
})
