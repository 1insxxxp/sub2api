import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const routerSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), '../index.ts'),
  'utf8',
)

type NavigationGuard = (
  to: Record<string, any>,
  from: Record<string, any>,
  next: ReturnType<typeof vi.fn>
) => Promise<void>

const routerHarness = vi.hoisted(() => ({
  guard: null as NavigationGuard | null,
  routes: [] as Array<Record<string, any>>,
}))
const { supportRefresh } = vi.hoisted(() => ({ supportRefresh: vi.fn() }))
vi.mock('@/composables/useUserSupportAccess', () => ({ useUserSupportAccess: () => ({ refresh: supportRefresh }) }))

const authStore = vi.hoisted(() => ({
  checkAuth: vi.fn(),
  isAuthenticated: true,
  isAdmin: false,
  canAccessAdminWorkbench: false,
  isSimpleMode: false,
  hasPendingAuthSession: false,
}))

const adminComplianceStore = vi.hoisted(() => ({
  initialized: false,
  fetchStatus: vi.fn(),
  requireAcknowledgement: vi.fn(),
}))

const appStore = vi.hoisted(() => ({
  siteName: 'Sub2API',
  backendModeEnabled: false,
  publicSettingsLoaded: false,
  cachedPublicSettings: null as null | {
    payment_enabled?: boolean
    risk_control_enabled?: boolean
    image_studio_enabled?: boolean
    lottery_enabled?: boolean
    subscription_enabled?: boolean
    custom_menu_items?: []
  },
  fetchPublicSettings: vi.fn(),
}))

vi.mock('vue-router', () => ({
  createWebHistory: vi.fn(() => ({})),
  createRouter: vi.fn((options) => {
    routerHarness.routes = options.routes
    return {
      beforeEach: vi.fn((guard: NavigationGuard) => {
        routerHarness.guard = guard
      }),
      afterEach: vi.fn(),
      onError: vi.fn(),
    }
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => ({ customMenuItems: [] }),
}))

vi.mock('@/stores/adminCompliance', () => ({
  useAdminComplianceStore: () => adminComplianceStore,
}))

vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({
    startNavigation: vi.fn(),
    endNavigation: vi.fn(),
    isLoading: { value: false },
  }),
}))

vi.mock('@/composables/useRoutePrefetch', () => ({
  useRoutePrefetch: () => ({
    triggerPrefetch: vi.fn(),
    cancelPendingPrefetch: vi.fn(),
    resetPrefetchState: vi.fn(),
  }),
}))

function createDeferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  const promise = new Promise<T>((resolvePromise) => {
    resolve = resolvePromise
  })
  return { promise, resolve }
}

function runGuard(meta: Record<string, unknown>, path: string) {
  if (!routerHarness.guard) {
    throw new Error('router guard was not registered')
  }

  const next = vi.fn()
  const navigation = routerHarness.guard(
    {
      path,
      fullPath: path,
      name: 'FeatureRoute',
      params: {},
      meta: { requiresAuth: true, ...meta },
    },
    {},
    next
  )
  return { navigation, next }
}

describe('feature route guard', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    supportRefresh.mockReset().mockResolvedValue(false)
    authStore.isAuthenticated = true
    authStore.isAdmin = false
    authStore.canAccessAdminWorkbench = false
    authStore.isSimpleMode = false
    appStore.backendModeEnabled = false
    appStore.publicSettingsLoaded = false
    appStore.cachedPublicSettings = null
    appStore.fetchPublicSettings.mockReset()
    adminComplianceStore.initialized = false
    adminComplianceStore.fetchStatus.mockReset()
    adminComplianceStore.requireAcknowledgement.mockReset()
  })

  it.each(['/home', '/login', '/register'])('keeps the floating assistant off %s even with a session', path => {
    const record = routerHarness.routes.find(route => route.path === path)
    expect(record?.meta.hideSupport).toBe(true)
    expect(routerHarness.routes.find(route => route.path === '/dashboard')?.meta.hideSupport).toBeFalsy()
  })

  it('marks the image studio route as feature protected', () => {
    expect(routerSource).toMatch(
      /path: '\/images',[\s\S]*?requiresImageStudio: true[\s\S]*?titleKey: 'imageStudio\.title'/,
    )
  })

  it('allows visitors to view model status even in backend mode', async () => {
    authStore.isAuthenticated = false
    appStore.backendModeEnabled = true
    const { navigation, next } = runGuard({ requiresAuth: false }, '/model-status')
    await navigation
    expect(next).toHaveBeenCalledWith()
  })

  it('marks the lottery route as feature protected', () => {
    expect(routerSource).toMatch(
      /path: '\/lottery',[\s\S]*?requiresLottery: true[\s\S]*?titleKey: 'lottery\.title'/,
    )
  })

  it('marks the admin workbench route as workbench protected', () => {
    expect(routerSource).toMatch(
      /path: '\/admin\/workbench',[\s\S]*?requiresAdminWorkbench: true[\s\S]*?titleKey: 'adminWorkbench\.title'/,
    )
  })

  it('keeps the unified purchase page available when online payment is disabled', async () => {
    appStore.cachedPublicSettings = { payment_enabled: false }
    appStore.publicSettingsLoaded = true

    const { navigation, next } = runGuard({ requiresAuth: true }, '/purchase')
    await navigation

    expect(next).toHaveBeenCalledWith()
  })

  it('redirects the legacy redeem route to the unified purchase redeem tab', () => {
    const route = routerHarness.routes.find(item => item.path === '/redeem')

    expect(route?.redirect({ query: { source: 'legacy' }, hash: '#code' })).toEqual({
      path: '/purchase',
      query: { source: 'legacy', tab: 'redeem' },
      hash: '#code',
    })
    expect(route?.component).toBeUndefined()
  })

  it('redirects the old support URL into a role-protected workbench tab', () => {
    const route = routerHarness.routes.find(item => item.path === '/admin/user-support')
    expect(route?.redirect).toEqual({ path: '/admin/workbench', query: { tab: 'user-support' } })
    expect(route?.meta.requiresAdminWorkbench).toBe(true)
    expect(route?.component).toBeUndefined()
  })

  it('opens the floating support window from the legacy user support URL', () => {
    const route = routerHarness.routes.find(item => item.path === '/support')
    expect(route?.meta).toMatchObject({ requiresAuth: true, requiresAdmin: false })
    expect(route?.redirect({ query: { filter: 'active' }, hash: '#summary' })).toEqual({
      path: '/dashboard', query: { filter: 'active', support: 'open' }, hash: '#summary',
    })
    expect(route?.component).toBeUndefined()
  })

  it('rejects ordinary users from the support alias even if previously authorized', async () => {
    supportRefresh.mockResolvedValue(true)
    const { navigation, next } = runGuard({ requiresAdminWorkbench: true }, '/admin/user-support')
    await navigation
    expect(next).toHaveBeenCalledWith('/dashboard')
    expect(supportRefresh).not.toHaveBeenCalled()
  })

  it('allows sub-admins into the workbench in backend mode', async () => {
    appStore.backendModeEnabled = true
    authStore.canAccessAdminWorkbench = true
    const { navigation, next } = runGuard({ requiresAdminWorkbench: true }, '/admin/workbench')
    await navigation
    expect(next).toHaveBeenCalledWith()
  })

  it('does not create a support-only backend login exception for ordinary users', async () => {
    appStore.backendModeEnabled = true
    supportRefresh.mockResolvedValue(true)
    const { navigation, next } = runGuard({ requiresAuth: false }, '/login')
    await navigation
    expect(next).not.toHaveBeenCalledWith('/admin/user-support')
    expect(supportRefresh).not.toHaveBeenCalled()
  })

  it.each(['/login', '/register'])('keeps %s reachable for a signed-in ordinary user in backend mode', async (path) => {
    appStore.backendModeEnabled = true
    supportRefresh.mockResolvedValue(true)

    const dashboard = runGuard({}, '/dashboard')
    await dashboard.navigation
    expect(dashboard.next).toHaveBeenCalledWith('/login')

    const authPage = runGuard({ requiresAuth: false }, path)
    await authPage.navigation
    expect(authPage.next).toHaveBeenCalledOnce()
    expect(authPage.next).toHaveBeenCalledWith()
    expect(supportRefresh).not.toHaveBeenCalled()
  })

  it('does not expand support access to full admin routes', async () => {
    supportRefresh.mockResolvedValue(true)
    const { navigation, next } = runGuard({ requiresAdmin: true }, '/admin/users')
    await navigation
    expect(next).toHaveBeenCalledWith('/dashboard')
  })

  it('registers balance transfer as an authenticated user page without workbench privileges', () => {
    const route = routerHarness.routes.find((item) => item.path === '/balance-transfer')
    expect(route).toBeDefined()
    expect(route?.meta).toMatchObject({ requiresAuth: true, requiresAdmin: false })
    expect(route?.meta.requiresAdminWorkbench).not.toBe(true)
    expect(route?.meta.requiresManager).not.toBe(true)
  })

  it('lets an ordinary user manage their own balance-transfer history', async () => {
    const { navigation, next } = runGuard({}, '/balance-transfer')
    await navigation
    expect(next).toHaveBeenCalledWith()
  })

  it('keeps the workbench unavailable to an ordinary user using the transfer page', async () => {
    const { navigation, next } = runGuard({ requiresAdminWorkbench: true }, '/admin/workbench')
    await navigation
    expect(next).toHaveBeenCalledWith('/dashboard')
  })

  it('requires login before opening the balance-transfer page', async () => {
    authStore.isAuthenticated = false
    const { navigation, next } = runGuard({}, '/balance-transfer')
    await navigation
    expect(next).toHaveBeenCalledWith({ path: '/login', query: { redirect: '/balance-transfer' } })
  })

  it('keeps balance transfer unavailable in simple mode', async () => {
    authStore.isSimpleMode = true
    const { navigation, next } = runGuard({}, '/balance-transfer')
    await navigation
    expect(next).toHaveBeenCalledWith('/dashboard')
  })

  it('does not widen backend-mode access for the balance-transfer page', async () => {
    appStore.backendModeEnabled = true
    const { navigation, next } = runGuard({}, '/balance-transfer')
    await navigation
    expect(next).toHaveBeenCalledWith('/login')
  })

  it('allows a sub admin to open the admin workbench route', async () => {
    authStore.canAccessAdminWorkbench = true

    const { navigation, next } = runGuard({ requiresAdminWorkbench: true }, '/admin/workbench')
    await navigation

    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it('redirects a sub admin away from full admin routes', async () => {
    authStore.canAccessAdminWorkbench = true

    const { navigation, next } = runGuard({ requiresAdmin: true }, '/admin/users')
    await navigation

    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith('/admin/workbench')
  })

  it('waits for the first public-settings request before deciding payment access', async () => {
    const deferred = createDeferred<{ payment_enabled: boolean }>()
    appStore.fetchPublicSettings.mockImplementation(async () => {
      const settings = await deferred.promise
      appStore.cachedPublicSettings = settings
      appStore.publicSettingsLoaded = true
      return settings
    })

    const { navigation, next } = runGuard({ requiresPayment: true }, '/purchase')

    await vi.waitFor(() => expect(appStore.fetchPublicSettings).toHaveBeenCalledTimes(1))
    expect(next).not.toHaveBeenCalled()

    deferred.resolve({ payment_enabled: true })
    await navigation
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it.each([
    ['payment', { requiresPayment: true }, '/purchase'],
    ['risk control', { requiresRiskControl: true }, '/admin/risk-control'],
    ['image studio', { requiresImageStudio: true }, '/images'],
    ['lottery', { requiresLottery: true }, '/lottery'],
    ['subscription', { requiresSubscription: true }, '/subscriptions'],
  ])('does not treat a failed %s settings load as explicitly disabled', async (_name, meta, path) => {
    authStore.isAdmin = meta.requiresRiskControl === true
    appStore.fetchPublicSettings.mockResolvedValue(null)

    const { navigation, next } = runGuard(meta, path)
    await navigation

    expect(appStore.publicSettingsLoaded).toBe(false)
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it.each([
    ['payment', { requiresPayment: true }, { payment_enabled: false }, '/dashboard'],
    [
      'risk control',
      { requiresRiskControl: true },
      { risk_control_enabled: false },
      '/admin/settings',
    ],
    ['image studio', { requiresImageStudio: true }, { image_studio_enabled: false }, '/dashboard'],
    ['lottery', { requiresLottery: true }, { lottery_enabled: false }, '/dashboard'],
    ['subscription', { requiresSubscription: true }, { subscription_enabled: false }, '/dashboard'],
  ])('redirects when loaded settings explicitly disable %s', async (_name, meta, settings, target) => {
    authStore.isAdmin = meta.requiresRiskControl === true
    appStore.cachedPublicSettings = settings
    appStore.publicSettingsLoaded = true

    const { navigation, next } = runGuard(meta, '/feature')
    await navigation

    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith(target)
  })

  it('does not request admin compliance status for sub-admin workbench access', async () => {
    authStore.isAdmin = false
    authStore.canAccessAdminWorkbench = true

    const { navigation, next } = runGuard({ requiresAdminWorkbench: true }, '/admin/workbench')
    await navigation

    expect(adminComplianceStore.fetchStatus).not.toHaveBeenCalled()
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })
})

describe('subscription route guard (opt-out flag)', () => {
  beforeEach(() => {
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    appStore.publicSettingsLoaded = true
    appStore.fetchPublicSettings.mockReset()
  })

  it.each([
    ['missing key', {}],
    ['explicit true', { subscription_enabled: true }],
  ])('lets /subscriptions through when the flag is %s', async (_name, settings) => {
    appStore.cachedPublicSettings = settings

    const { navigation, next } = runGuard({ requiresSubscription: true }, '/subscriptions')
    await navigation

    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it('sends admins to the admin dashboard when subscriptions are disabled', async () => {
    authStore.isAdmin = true
    appStore.cachedPublicSettings = { subscription_enabled: false }

    const { navigation, next } = runGuard({ requiresSubscription: true }, '/subscriptions')
    await navigation

    expect(next).toHaveBeenCalledWith('/admin/dashboard')
  })
})
