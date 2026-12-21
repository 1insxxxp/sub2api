import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import AdminWorkbenchSettings from '../AdminWorkbenchSettings.vue'

const { actor, api } = vi.hoisted(() => ({
  actor: { user: { id: 1, role: 'admin' }, token: 'session-one' },
  api: { getSettings: vi.fn(), listGrants: vi.fn(), getAll: vi.fn() },
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => reactive(actor) }))
vi.mock('@/api/admin', () => ({ adminAPI: {
  subAdminCommission: api,
  groups: { getAll: api.getAll },
} }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/components/admin/workbench/TrialConfigDialog.vue', () => ({
  default: { name: 'TrialConfigDialog', emits: ['close', 'saved'], template: '<div data-test="trial-config" />' },
}))
vi.mock('@/components/admin/workbench/ModelProbeConfigDialog.vue', () => ({
  default: { name: 'ModelProbeConfigDialog', emits: ['close', 'saved'], template: '<div data-test="probe-config" />' },
}))

const views: VueWrapper[] = []
function create() {
  const view = mount(AdminWorkbenchSettings, { global: { stubs: {
    Icon: true,
    BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
    SubAdminCommissionExclusionsDialog: { template: '<div data-test="commission-exclusions" />' },
  } } })
  views.push(view)
  return view
}

beforeEach(() => {
  vi.resetAllMocks()
  Object.assign(reactive(actor), { user: { id: 1, role: 'admin' }, token: 'session-one' })
  api.getSettings.mockResolvedValue({ commission_rate: 0.12 })
  api.listGrants.mockResolvedValue([])
  api.getAll.mockResolvedValue([])
})
afterEach(() => { views.splice(0).forEach(view => view.unmount()) })

describe('workbench system settings', () => {
  it('shows all five actions without loading their settings before opening', async () => {
    const view = create()
    await flushPromises()
    for (const action of ['commission-settings-open', 'commission-exclusions-open', 'commission-inclusions-open', 'trial-settings', 'probe-configure']) {
      expect(view.get(`[data-test="${action}"]`).attributes('type')).toBe('button')
      expect(view.get(`[data-test="${action}"]`).classes()).toContain('p-button')
    }
    expect(view.findComponent({ name: 'TrialConfigDialog' }).exists()).toBe(false)
    expect(view.findComponent({ name: 'ModelProbeConfigDialog' }).exists()).toBe(false)
    expect(api.getSettings).not.toHaveBeenCalled()
    expect(api.listGrants).not.toHaveBeenCalled()
    expect(api.getAll).not.toHaveBeenCalled()
  })

  it('opens the original commission settings and blacklist independently', async () => {
    const view = create()
    await view.get('[data-test="commission-settings-open"]').trigger('click')
    await flushPromises()
    expect(api.getSettings).toHaveBeenCalledTimes(1)
    expect(view.find('[data-test="commission-rate-controls"]').exists()).toBe(true)
    expect(view.find('[data-test="commission-exclusions"]').exists()).toBe(false)
    await view.get('[data-test="commission-exclusions-open"]').trigger('click')
    expect(view.find('[data-test="commission-exclusions"]').exists()).toBe(true)
  })

  it.each([
    ['trial-settings', 'TrialConfigDialog'],
    ['probe-configure', 'ModelProbeConfigDialog'],
  ])('opens %s lazily and closes on save or dismissal', async (action, component) => {
    const view = create()
    await view.get(`[data-test="${action}"]`).trigger('click')
    view.getComponent({ name: component }).vm.$emit('saved')
    await flushPromises()
    expect(view.findComponent({ name: component }).exists()).toBe(false)
    await view.get(`[data-test="${action}"]`).trigger('click')
    view.getComponent({ name: component }).vm.$emit('close')
    await flushPromises()
    expect(view.findComponent({ name: component }).exists()).toBe(false)
  })

  it.each(['sub_admin', 'user'])('hides management for %s', async role => {
    reactive(actor).user.role = role
    const view = create()
    await flushPromises()
    expect(view.find('[data-test="workbench-settings"]').exists()).toBe(false)
    expect(api.getSettings).not.toHaveBeenCalled()
  })

  it.each(['id', 'token', 'role'])('resets open dialogs and cached settings after an identity %s change', async field => {
    const view = create()
    await view.get('[data-test="commission-settings-open"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="trial-settings"]').trigger('click')
    await view.get('[data-test="probe-configure"]').trigger('click')
    if (field === 'id') reactive(actor).user.id = 2
    if (field === 'token') reactive(actor).token = 'session-two'
    if (field === 'role') reactive(actor).user.role = 'sub_admin'
    await flushPromises()
    expect(view.find('[data-test="commission-rate-controls"]').exists()).toBe(false)
    expect(view.findComponent({ name: 'TrialConfigDialog' }).exists()).toBe(false)
    expect(view.findComponent({ name: 'ModelProbeConfigDialog' }).exists()).toBe(false)
    if (field !== 'role') {
      await view.get('[data-test="commission-settings-open"]').trigger('click')
      await flushPromises()
      expect(api.getSettings).toHaveBeenCalledTimes(2)
    }
  })
})
