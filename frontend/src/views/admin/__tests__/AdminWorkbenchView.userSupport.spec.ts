import { beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { computed, h, reactive } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { WorkbenchAccess } from '@/api/admin/userSupport'
import AdminWorkbenchView from '../AdminWorkbenchView.vue'

const { state, route, replace, refresh, getWorkbenchAccess, balanceMounted, listTrials } = vi.hoisted(() => ({
  state: { id: 7, role: 'sub_admin', enabled: false, token: 'session-one' },
  route: { query: {} as Record<string, string>, fullPath: '/admin/workbench' },
  replace: vi.fn(), refresh: vi.fn(), getWorkbenchAccess: vi.fn(), balanceMounted: vi.fn(), listTrials: vi.fn(),
}))
vi.mock('@/api/admin/userSupport', () => ({ getWorkbenchAccess }))
vi.mock('@/api/admin/trials', () => ({ listTrials }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => { const current = reactive(state); return { get user() { return { id: current.id, role: current.role } }, get token() { return current.token }, get isAdmin() { return current.role === 'admin' } } } }))
vi.mock('@/composables/useUserSupportAccess', () => ({ useUserSupportAccess: () => ({ canAccess: computed(() => state.role === 'admin' || (state.role === 'sub_admin' && state.enabled)), refresh }) }))
vi.mock('vue-router', async original => ({ ...(await original<typeof import('vue-router')>()), useRoute: () => reactive(route), useRouter: () => ({ replace }) }))
vi.mock('vue-i18n', async original => ({ ...(await original<typeof import('vue-i18n')>()), useI18n: () => ({ t: (key: string) => key }) }))
const createView = () => mount(AdminWorkbenchView, { attachTo: document.body, global: { stubs: {
  AppLayout: { template: '<main data-test="layout"><slot /></main>' }, Icon: true,
  SubAdminCommissionPanel: { template: '<div data-test="commission" />' },
  BalanceTransferPanel: { setup() { const user = useAuthStore().user; const owner = `REDEEM-CODE-${user?.id}-${user?.role}`; balanceMounted(); return () => h('div', [h('span', { 'data-test': 'cached-balance-owner' }, owner)]) } }, AdminAffiliateLeaderboardPanel: true,
  UserSupportPanel: { template: '<div data-test="support-panel" />' },
  ModelProbePanel: { name: 'ModelProbePanel', template: '<div data-test="probe-panel" />' },
  QQModelMonitorPanel: { name: 'QQModelMonitorPanel', template: '<div data-test="qq-monitor-panel" />' },
  TrialManagementPanel: { name: 'TrialManagementPanel', template: '<div data-test="trial-panel" />' },
} } })
beforeEach(() => { state.id = 7; state.token = 'session-one'; state.role = 'sub_admin'; state.enabled = false; route.query = {}; route.fullPath = '/admin/workbench'; vi.clearAllMocks(); refresh.mockResolvedValue(false); listTrials.mockResolvedValue({ items: [], total: 0, pending_count: 3, page: 1, page_size: 1 }); getWorkbenchAccess.mockImplementation(async () => ({ commission: state.role === 'admin', affiliate_leaderboard: state.role === 'admin', user_support: state.role === 'admin' || state.enabled, balance_transfer: true })) })

describe('User Support inside admin workbench', () => {
  it('shows the support tab to the primary admin inside the shared layout and page header', async () => {
    state.role = 'admin'
    const view = createView(); await flushPromises()
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(true)
    expect(view.find('[role="tab"][data-value="qq-model-monitor"]').exists()).toBe(true)
    await view.get('[role="tab"][data-value="user-support"]').trigger('click')
    expect(view.find('[data-test="support-panel"]').exists()).toBe(true)
    expect(view.findAll('[data-test="layout"]')).toHaveLength(1)
    expect(view.find('h1').text()).toBe('adminWorkbench.title')
    expect(replace).toHaveBeenCalledWith({ query: { tab: 'user-support' } })
    view.unmount()
  })
  it('rechecks tab permissions when navigating within the workbench', async () => {
    const view = createView(); await flushPromises()
    const calls = getWorkbenchAccess.mock.calls.length
    reactive(route).fullPath = '/admin/workbench?tab=balance-transfer'
    await flushPromises()
    expect(getWorkbenchAccess).toHaveBeenCalledTimes(calls + 1)
    view.unmount()
  })
  it.each([
    'commission', 'balance-transfer', 'affiliate-leaderboard', 'user-support', 'trials', 'model-probes',
  ])('keeps the %s tab mounted while route permissions are refreshed', async tab => {
    state.role = 'admin'
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    const badgeRequests = listTrials.mock.calls.length
    let resolveAccess!: (access: WorkbenchAccess) => void
    getWorkbenchAccess.mockImplementationOnce(() => new Promise<WorkbenchAccess>(resolve => { resolveAccess = resolve }))

    await view.get(`[role="tab"][data-value="${tab}"]`).trigger('click')
    const panelId = view.get(`[role="tab"][data-value="${tab}"]`).attributes('aria-controls')
    const panel = view.get(`[id="${panelId}"]`).element
    const currentRoute = reactive(route)
    currentRoute.query = { tab }
    currentRoute.fullPath = `/admin/workbench?tab=${tab}`
    await flushPromises()

    expect(view.findAll('[role="tab"]')).toHaveLength(7)
    expect(view.get(`[role="tab"][data-value="${tab}"]`).attributes('aria-selected')).toBe('true')
    expect(view.get(`[id="${panelId}"]`).element).toBe(panel)
    expect(listTrials).toHaveBeenCalledTimes(badgeRequests)

    resolveAccess({ commission: true, affiliate_leaderboard: true, user_support: true, balance_transfer: true })
    await flushPromises()
    expect(view.get(`[id="${panelId}"]`).element).toBe(panel)
  })

  it('removes tabs when a route permission refresh fails', async () => {
    state.enabled = true
    route.query = { tab: 'user-support' }
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    getWorkbenchAccess.mockRejectedValueOnce({ status: 403 })
    reactive(route).fullPath = '/admin/workbench?tab=user-support'
    await flushPromises()
    expect(view.findAll('[role="tab"]')).toHaveLength(0)
    expect(view.find('[data-test="support-panel"]').exists()).toBe(false)
    expect(view.text()).toContain('userSupport.errors.accessUnavailable')
  })

  it('applies revoked permissions after a route refresh without restoring stale grants', async () => {
    state.enabled = true
    route.query = { tab: 'user-support' }
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    let resolveStaleAccess!: (access: WorkbenchAccess) => void
    getWorkbenchAccess.mockImplementationOnce(() => new Promise<WorkbenchAccess>(resolve => { resolveStaleAccess = resolve }))
    reactive(route).fullPath = '/admin/workbench?tab=user-support'
    await flushPromises()

    getWorkbenchAccess.mockResolvedValueOnce({ commission: false, affiliate_leaderboard: false, user_support: false, balance_transfer: true })
    reactive(route).fullPath = '/admin/workbench?tab=user-support&refresh=1'
    await flushPromises()
    expect(view.find('[data-test="support-panel"]').exists()).toBe(false)
    expect(view.get('[role="tab"][data-value="balance-transfer"]').attributes('aria-selected')).toBe('true')

    resolveStaleAccess({ commission: false, affiliate_leaderboard: false, user_support: true, balance_transfer: true })
    await flushPromises()
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
  })

  it('clears the previous actor permissions until the new session is checked', async () => {
    state.enabled = true
    route.query = { tab: 'user-support' }
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    let resolveAccess!: (access: WorkbenchAccess) => void
    getWorkbenchAccess.mockImplementationOnce(() => new Promise<WorkbenchAccess>(resolve => { resolveAccess = resolve }))
    reactive(state).token = 'session-two'
    await flushPromises()
    expect(view.findAll('[role="tab"]')).toHaveLength(0)
    expect(view.find('[data-test="support-panel"]').exists()).toBe(false)

    resolveAccess({ commission: false, affiliate_leaderboard: false, user_support: false, balance_transfer: true })
    await flushPromises()
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
    expect(view.find('[data-test="cached-balance-owner"]').exists()).toBe(true)
  })
  it('requires explicit permission for sub-admins', async () => {
    const denied = createView(); await flushPromises()
    expect(denied.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
    expect(denied.find('[role="tab"][data-value="commission"]').exists()).toBe(false)
    expect(denied.find('[role="tab"][data-value="affiliate-leaderboard"]').exists()).toBe(false)
    denied.unmount()
    state.enabled = true; route.query = { tab: 'user-support' }
    const allowed = createView(); await flushPromises()
    expect(allowed.find('[data-test="support-panel"]').exists()).toBe(true)
    expect(allowed.find('[data-test="commission"]').exists()).toBe(false)
    expect(getWorkbenchAccess).toHaveBeenCalled()
    allowed.unmount()
  })
  it('keeps support-only staff out of earnings and ranking panels', async () => {
    state.enabled = true
    const view = createView(); await flushPromises()
    expect(view.findAll('[role="tab"]').map(tab => tab.attributes('data-value'))).toEqual(['balance-transfer', 'user-support', 'trials', 'model-probes'])
    expect(view.find('[data-test="commission"]').exists()).toBe(false)
    const balance = view.get('[role="tab"][data-value="balance-transfer"]')
    ;(balance.element as HTMLButtonElement).focus()
    await balance.trigger('keydown', { key: 'End' })
    expect(view.get('[role="tab"][data-value="balance-transfer"]').attributes('aria-selected')).toBe('true')
    await view.get('[role="tab"][data-value="model-probes"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(view.get('[role="tab"][data-value="model-probes"]').attributes('aria-selected')).toBe('true')
    view.unmount()
  })

  it('fails closed for all tabs when the access request fails', async () => {
    getWorkbenchAccess.mockRejectedValue({ status: 403, message: 'https://secret.invalid/sk-secret' })
    const view = createView(); await flushPromises()
    expect(view.findAll('[role="tab"]')).toHaveLength(0)
    expect(view.find('[data-test="cached-balance-owner"]').exists()).toBe(false)
    expect(view.text()).toContain('userSupport.errors.accessUnavailable')
    expect(view.html()).not.toContain('secret.invalid')
    view.unmount()
  })

  it.each([
    { change: { id: 8 }, expected: 'REDEEM-CODE-8-sub_admin' },
    { change: { role: 'admin' }, expected: 'REDEEM-CODE-7-admin' },
    { change: { token: 'session-two' }, expected: 'REDEEM-CODE-7-sub_admin' },
  ])('destroys cached redeem-code panels when actor state changes: $change', async ({ change, expected }) => {
    route.query = { tab: 'balance-transfer' }
    const view = createView(); await flushPromises()
    expect(view.get('[data-test="cached-balance-owner"]').text()).toBe('REDEEM-CODE-7-sub_admin')
    Object.assign(reactive(state), change)
    await flushPromises()
    expect(view.get('[data-test="cached-balance-owner"]').text()).toBe(expected)
    expect(balanceMounted).toHaveBeenCalledTimes(2)
    view.unmount()
  })

  it('rejects ordinary users even with an enabled response or a support query', async () => {
    state.role = 'user'; state.enabled = true; route.query = { tab: 'user-support' }; refresh.mockResolvedValue(true)
    const view = createView(); await flushPromises()
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
    expect(view.find('[role="tab"][data-value="trials"]').exists()).toBe(false)
    expect(view.find('[data-test="support-panel"]').exists()).toBe(false)
    view.unmount()
  })
})

describe('Trial management shares user support capability', () => {
  it('shows the pending badge and updates it from the active panel', async () => {
    state.enabled = true
    const view = createView(); await flushPromises()
    expect(view.get('[data-value="trials"] .p-tab-count').text()).toBe('3')
    expect(listTrials).toHaveBeenCalledWith({ status: 'pending', page: 1, page_size: 1 }, expect.anything())
    await view.get('[role="tab"][data-value="trials"]').trigger('click')
    expect(view.find('[data-test="trial-panel"]').exists()).toBe(true)
    view.getComponent({ name: 'TrialManagementPanel' }).vm.$emit('pending-count', 2)
    await flushPromises()
    expect(view.get('[data-value="trials"] .p-tab-count').text()).toBe('2')
    view.getComponent({ name: 'TrialManagementPanel' }).vm.$emit('access-denied')
    await flushPromises()
    expect(view.find('[role="tab"][data-value="trials"]').exists()).toBe(false)
    expect(view.find('[data-test="trial-panel"]').exists()).toBe(false)
    view.unmount()
  })
  it('requires user-support permission for direct trial links', async () => {
    route.query = { tab: 'trials' }
    const denied = createView(); await flushPromises()
    expect(denied.find('[data-test="trial-panel"]').exists()).toBe(false)
    expect(listTrials).not.toHaveBeenCalled()
    denied.unmount()
    state.enabled = true
    const allowed = createView(); await flushPromises()
    expect(allowed.find('[data-test="trial-panel"]').exists()).toBe(true)
    expect(listTrials).not.toHaveBeenCalled()
    allowed.unmount()
  })
})


describe('Model probes share user support capability', () => {
  it('ignores a pending permission response after a panel reports access denied', async () => {
    state.enabled = true
    route.query = { tab: 'model-probes' }
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    let resolveAccess!: (access: WorkbenchAccess) => void
    getWorkbenchAccess.mockImplementationOnce(() => new Promise<WorkbenchAccess>(resolve => { resolveAccess = resolve }))
    reactive(route).fullPath = '/admin/workbench?tab=model-probes'
    await flushPromises()

    view.getComponent({ name: 'ModelProbePanel' }).vm.$emit('access-denied')
    await flushPromises()
    expect(view.find('[role="tab"][data-value="model-probes"]').exists()).toBe(false)

    resolveAccess({ commission: false, affiliate_leaderboard: false, user_support: true, balance_transfer: false })
    await flushPromises()
    expect(view.find('[role="tab"][data-value="model-probes"]').exists()).toBe(false)
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
    expect(view.find('[role="tab"][data-value="trials"]').exists()).toBe(false)
    expect(view.find('[role="tab"][data-value="balance-transfer"]').exists()).toBe(false)
  })

  it('still fails closed when a pending refresh rejects after a panel reports access denied', async () => {
    state.enabled = true
    route.query = { tab: 'model-probes' }
    const view = createView()
    onTestFinished(() => view.unmount())
    await flushPromises()
    let rejectAccess!: (reason: { status: number }) => void
    getWorkbenchAccess.mockImplementationOnce(() => new Promise<WorkbenchAccess>((_resolve, reject) => { rejectAccess = reject }))
    reactive(route).fullPath = '/admin/workbench?tab=model-probes'
    await flushPromises()

    view.getComponent({ name: 'ModelProbePanel' }).vm.$emit('access-denied')
    await flushPromises()
    rejectAccess({ status: 403 })
    await flushPromises()
    expect(view.findAll('[role="tab"]')).toHaveLength(0)
    expect(view.text()).toContain('userSupport.errors.accessUnavailable')
  })

  it('removes both support-powered tabs when probe access is revoked', async () => {
    state.enabled = true; route.query = { tab: 'model-probes' }
    const view = createView(); await flushPromises()
    view.getComponent({ name: 'ModelProbePanel' }).vm.$emit('access-denied')
    await flushPromises()
    expect(view.find('[role="tab"][data-value="model-probes"]').exists()).toBe(false)
    expect(view.find('[role="tab"][data-value="user-support"]').exists()).toBe(false)
    expect(view.find('[data-test="probe-panel"]').exists()).toBe(false)
    view.unmount()
  })
  it('opens the model probe tab only with the existing support grant', async () => {
    route.query = { tab: 'model-probes' }
    const denied = createView(); await flushPromises(); expect(denied.find('[role="tab"][data-value="model-probes"]').exists()).toBe(false); denied.unmount()
    state.enabled = true
    const allowed = createView(); await flushPromises(); expect(allowed.find('[data-test="probe-panel"]').exists()).toBe(true)
    expect(allowed.get('[role="tab"][data-value="model-probes"]').attributes('aria-selected')).toBe('true'); allowed.unmount()
  })
})
