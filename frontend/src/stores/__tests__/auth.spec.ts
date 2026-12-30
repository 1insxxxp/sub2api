import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'

// Mock authAPI
const mockLogin = vi.fn()
const mockLogin2FA = vi.fn()
const mockLogout = vi.fn()
const mockGetCurrentUser = vi.fn()
const mockRegister = vi.fn()
const mockRefreshToken = vi.fn()

vi.mock('@/api', () => ({
  authAPI: {
    login: (...args: any[]) => mockLogin(...args),
    login2FA: (...args: any[]) => mockLogin2FA(...args),
    logout: (...args: any[]) => mockLogout(...args),
    getCurrentUser: (...args: any[]) => mockGetCurrentUser(...args),
    register: (...args: any[]) => mockRegister(...args),
    refreshToken: (...args: any[]) => mockRefreshToken(...args),
  },
  isTotp2FARequired: (response: any) => response?.requires_2fa === true,
}))

const fakeUser = {
  id: 1,
  username: 'testuser',
  email: 'test@example.com',
  role: 'user' as const,
  balance: 100,
  concurrency: 5,
  status: 'active' as const,
  allowed_groups: null,
  created_at: '2024-01-01',
  updated_at: '2024-01-01',
}

const fakeAdminUser = {
  ...fakeUser,
  id: 2,
  username: 'admin',
  email: 'admin@example.com',
  role: 'admin' as const,
}

const fakeSubAdminUser = {
  ...fakeUser,
  id: 3,
  username: 'subadmin',
  email: 'subadmin@example.com',
  role: 'sub_admin' as const,
}

const fakeAuthResponse = {
  access_token: 'test-token-123',
  refresh_token: 'refresh-token-456',
  expires_in: 3600,
  token_type: 'Bearer',
  user: { ...fakeUser },
}

function delayProfile() {
  type Profile = { data: typeof fakeUser & { run_mode?: 'standard' | 'simple' } }
  let resolve!: (value: Profile) => void
  let reject!: (error: unknown) => void
  mockGetCurrentUser.mockReturnValueOnce(new Promise<Profile>((ok, fail) => {
    resolve = ok
    reject = fail
  }))
  return { resolve, reject }
}

describe('useAuthStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    vi.useFakeTimers()
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  // --- login ---

  describe('login', () => {
    it('成功登录后设置 token 和 user', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()

      await store.login({ email: 'test@example.com', password: '123456' })

      expect(store.token).toBe('test-token-123')
      expect(store.user).toEqual(fakeUser)
      expect(store.isAuthenticated).toBe(true)
      expect(localStorage.getItem('auth_token')).toBe('test-token-123')
      expect(localStorage.getItem('auth_user')).toBe(JSON.stringify(fakeUser))
    })

    it('登录失败时清除状态并抛出错误', async () => {
      mockLogin.mockRejectedValue(new Error('Invalid credentials'))
      const store = useAuthStore()

      await expect(store.login({ email: 'test@example.com', password: 'wrong' })).rejects.toThrow(
        'Invalid credentials'
      )

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(store.isAuthenticated).toBe(false)
    })

    it('需要 2FA 时返回响应但不设置认证状态', async () => {
      const twoFAResponse = { requires_2fa: true, temp_token: 'temp-123' }
      mockLogin.mockResolvedValue(twoFAResponse)
      const store = useAuthStore()

      const result = await store.login({ email: 'test@example.com', password: '123456' })

      expect(result).toEqual(twoFAResponse)
      expect(store.token).toBeNull()
      expect(store.isAuthenticated).toBe(false)
    })
  })

  describe('role permissions', () => {
    it('treats sub-admin as admin workbench capable but not full admin', async () => {
      mockLogin.mockResolvedValue({
        ...fakeAuthResponse,
        user: fakeSubAdminUser,
      })
      const store = useAuthStore()

      await store.login({ email: 'subadmin@example.com', password: '123456' })

      expect(store.isAdmin).toBe(false)
      expect(store.isSubAdmin).toBe(true)
      expect(store.canAccessAdminWorkbench).toBe(true)
    })
  })

  // --- login2FA ---

  describe('login2FA', () => {
    it('2FA 验证成功后设置认证状态', async () => {
      mockLogin2FA.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()

      const user = await store.login2FA('temp-123', '654321')

      expect(store.token).toBe('test-token-123')
      expect(store.user).toEqual(fakeUser)
      expect(user).toEqual(fakeUser)
      expect(mockLogin2FA).toHaveBeenCalledWith({
        temp_token: 'temp-123',
        totp_code: '654321',
      })
    })

    it('2FA 验证失败时清除状态并抛出错误', async () => {
      mockLogin2FA.mockRejectedValue(new Error('Invalid TOTP'))
      const store = useAuthStore()

      await expect(store.login2FA('temp-123', '000000')).rejects.toThrow('Invalid TOTP')
      expect(store.token).toBeNull()
      expect(store.isAuthenticated).toBe(false)
    })
  })

  // --- logout ---

  it('keeps the support bubble preference through token refresh and app reload, then resets it on a new login', async () => {
    mockLogin.mockResolvedValue(fakeAuthResponse)
    mockLogout.mockResolvedValue(undefined)
    mockGetCurrentUser.mockResolvedValue({ data: fakeUser })
    mockRefreshToken.mockResolvedValue({
      access_token: 'renewed-access-token', refresh_token: 'renewed-refresh-token', expires_in: 3600,
    })
    const credentials = { email: 'test@example.com', password: '123456' }
    const store = useAuthStore()
    await store.login(credentials)
    store.dismissSupportBubble()

    await vi.advanceTimersByTimeAsync(3480_000)
    expect(store.token).toBe('renewed-access-token')
    expect(store.supportBubbleDismissed).toBe(true)

    setActivePinia(createPinia())
    const restored = useAuthStore()
    restored.checkAuth()
    expect(restored.supportBubbleDismissed).toBe(true)

    await restored.logout()
    await restored.login(credentials)
    expect(restored.supportBubbleDismissed).toBe(false)

    restored.dismissSupportBubble()
    await restored.setToken('oauth-access-token')
    expect(restored.supportBubbleDismissed).toBe(false)
  })

  describe('logout', () => {
    it('注销后清除所有状态和 localStorage', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      mockLogout.mockResolvedValue(undefined)
      const store = useAuthStore()

      // 先登录
      await store.login({ email: 'test@example.com', password: '123456' })
      expect(store.isAuthenticated).toBe(true)

      // 注销
      await store.logout()

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(store.isAuthenticated).toBe(false)
      expect(localStorage.getItem('auth_token')).toBeNull()
      expect(localStorage.getItem('auth_user')).toBeNull()
      expect(localStorage.getItem('refresh_token')).toBeNull()
      expect(localStorage.getItem('token_expires_at')).toBeNull()
    })
  })

  // --- checkAuth ---

  describe('checkAuth', () => {
    it('从 localStorage 恢复持久化状态', () => {
      localStorage.setItem('auth_token', 'saved-token')
      localStorage.setItem('auth_user', JSON.stringify(fakeUser))

      // Mock refreshUser (getCurrentUser) 防止后台刷新报错
      mockGetCurrentUser.mockResolvedValue({ data: fakeUser })

      const store = useAuthStore()
      store.checkAuth()

      expect(store.token).toBe('saved-token')
      expect(store.user).toEqual(fakeUser)
      expect(store.isAuthenticated).toBe(true)
    })

    it('localStorage 无数据时保持未认证状态', () => {
      const store = useAuthStore()
      store.checkAuth()

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(store.isAuthenticated).toBe(false)
    })

    it('localStorage 中用户数据损坏时清除状态', () => {
      localStorage.setItem('auth_token', 'saved-token')
      localStorage.setItem('auth_user', 'invalid-json{{{')

      const store = useAuthStore()
      store.checkAuth()

      expect(store.token).toBeNull()
      expect(store.user).toBeNull()
      expect(localStorage.getItem('auth_token')).toBeNull()
    })

    it('恢复 refresh token 和过期时间', () => {
      const futureTs = String(Date.now() + 3600_000)
      localStorage.setItem('auth_token', 'saved-token')
      localStorage.setItem('auth_user', JSON.stringify(fakeUser))
      localStorage.setItem('refresh_token', 'saved-refresh')
      localStorage.setItem('token_expires_at', futureTs)

      mockGetCurrentUser.mockResolvedValue({ data: fakeUser })

      const store = useAuthStore()
      store.checkAuth()

      expect(store.isAuthenticated).toBe(true)
    })

    it('恢复持久化 pending auth session', () => {
      localStorage.setItem(
        'pending_auth_session',
        JSON.stringify({
          token: 'pending-token',
          token_field: 'pending_auth_token',
          provider: 'wechat',
          redirect: '/profile',
        })
      )

      const store = useAuthStore()
      store.checkAuth()

      expect(store.hasPendingAuthSession).toBe(true)
      expect(store.pendingAuthSession).toEqual({
        token: 'pending-token',
        token_field: 'pending_auth_token',
        provider: 'wechat',
        redirect: '/profile',
      })
    })
  })

  describe('pending auth session', () => {
    it('persists and clears pending auth session state', () => {
      const store = useAuthStore()

      store.setPendingAuthSession({
        token: 'pending-token',
        token_field: 'pending_auth_token',
        provider: 'wechat',
        redirect: '/profile',
      })

      expect(store.hasPendingAuthSession).toBe(true)
      expect(JSON.parse(localStorage.getItem('pending_auth_session') || 'null')).toEqual({
        token: 'pending-token',
        token_field: 'pending_auth_token',
        provider: 'wechat',
        redirect: '/profile',
      })

      store.clearPendingAuthSession()

      expect(store.hasPendingAuthSession).toBe(false)
      expect(localStorage.getItem('pending_auth_session')).toBeNull()
    })

    it('restores a persisted pending oauth session without requiring a token value', () => {
      const firstStore = useAuthStore()

      firstStore.setPendingAuthSession({
        token: '',
        token_field: 'pending_oauth_token',
        provider: 'oidc',
        redirect: '/welcome',
        adoption_required: true,
        suggested_display_name: 'OIDC Nick'
      })

      setActivePinia(createPinia())
      const restoredStore = useAuthStore()
      restoredStore.checkAuth()

      expect(restoredStore.isAuthenticated).toBe(false)
      expect(restoredStore.hasPendingAuthSession).toBe(true)
      expect(restoredStore.pendingAuthSession).toEqual({
        token: '',
        token_field: 'pending_oauth_token',
        provider: 'oidc',
        redirect: '/welcome',
        adoption_required: true,
        suggested_display_name: 'OIDC Nick',
        suggested_avatar_url: undefined
      })
    })

    it('preserves pending auth session when registration fails', async () => {
      const store = useAuthStore()
      store.setPendingAuthSession({
        token: 'pending-token',
        token_field: 'pending_auth_token',
        provider: 'oidc',
        redirect: '/register',
      })
      mockRegister.mockRejectedValue(new Error('Register failed'))

      await expect(
        store.register({ email: 'user@example.com', password: 'secret-123' })
      ).rejects.toThrow('Register failed')

      expect(store.hasPendingAuthSession).toBe(true)
      expect(store.pendingAuthSession).toEqual({
        token: 'pending-token',
        token_field: 'pending_auth_token',
        provider: 'oidc',
        redirect: '/register',
      })
    })
  })

  // --- isAdmin ---

  describe('isAdmin', () => {
    it('管理员用户返回 true', async () => {
      const adminResponse = { ...fakeAuthResponse, user: { ...fakeAdminUser } }
      mockLogin.mockResolvedValue(adminResponse)
      const store = useAuthStore()

      await store.login({ email: 'admin@example.com', password: '123456' })

      expect(store.isAdmin).toBe(true)
    })

    it('普通用户返回 false', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()

      await store.login({ email: 'test@example.com', password: '123456' })

      expect(store.isAdmin).toBe(false)
    })

    it('未登录时返回 false', () => {
      const store = useAuthStore()
      expect(store.isAdmin).toBe(false)
    })
  })

  // --- manager page role ---

  describe('manager page role', () => {
    it('二级管理员不是完整管理员，但可以访问管理员页面', async () => {
      const subAdminResponse = { ...fakeAuthResponse, user: { ...fakeSubAdminUser } }
      mockLogin.mockResolvedValue(subAdminResponse)
      const store = useAuthStore()

      await store.login({ email: 'subadmin@example.com', password: '123456' })

      expect(store.isAdmin).toBe(false)
      expect(store.isSubAdmin).toBe(true)
      expect(store.canAccessManagerPage).toBe(true)
    })

    it('普通用户不能访问管理员页面', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()

      await store.login({ email: 'test@example.com', password: '123456' })

      expect(store.isSubAdmin).toBe(false)
      expect(store.canAccessManagerPage).toBe(false)
    })
  })

  // --- refreshUser ---

  describe('refreshUser', () => {
    it.each(['success', 'unauthorized'])('keeps another tab session after a stale OAuth profile response: %s', async (outcome) => {
      const store = useAuthStore()
      const pending = delayProfile()
      const oldLogin = store.setToken('old-callback')
      localStorage.setItem('auth_token', 'new-tab')
      localStorage.setItem('auth_user', JSON.stringify(fakeAdminUser))

      if (outcome === 'success') {
        pending.resolve({ data: fakeUser })
        await expect(oldLogin).rejects.toMatchObject({ code: 'AUTH_SESSION_CHANGED' })
      } else {
        pending.reject({ status: 401 })
        await expect(oldLogin).rejects.toMatchObject({ status: 401 })
      }
      expect(localStorage.getItem('auth_token')).toBe('new-tab')
      expect(JSON.parse(localStorage.getItem('auth_user')!)).toEqual(fakeAdminUser)
      expect(store.user).toBeNull()
    })

    it('keeps explicit refreshes independent and shares the newest pending request', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: fakeUser.email, password: '123456' })
      let finishOld!: (value: { data: typeof fakeUser }) => void
      let finishNew!: (value: { data: typeof fakeUser }) => void
      mockGetCurrentUser
        .mockReturnValueOnce(new Promise((resolve) => { finishOld = resolve }))
        .mockReturnValueOnce(new Promise((resolve) => { finishNew = resolve }))
      const initial = store.refreshUser({ reuseInFlight: true })
      const explicit = store.refreshUser()
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(2)
      finishOld({ data: fakeUser })
      await initial
      const shared = store.refreshUser({ reuseInFlight: true })
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(2)
      finishNew({ data: { ...fakeUser, balance: 120 } })
      expect((await explicit).balance).toBe(120)
      expect((await shared).balance).toBe(120)
      expect(store.user?.balance).toBe(120)
    })

    it('clears the current session when a shared request is unauthorized', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: fakeUser.email, password: '123456' })
      mockGetCurrentUser.mockRejectedValueOnce({ status: 401 })
      const results = await Promise.allSettled([
        store.refreshUser({ reuseInFlight: true }),
        store.refreshUser({ reuseInFlight: true }),
      ])
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(1)
      expect(results.every((result) => result.status === 'rejected')).toBe(true)
      expect(store.isAuthenticated).toBe(false)
      expect(localStorage.getItem('auth_token')).toBeNull()
    })

    it('shares initialization requests only when explicitly requested', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: fakeUser.email, password: '123456' })
      let finish!: (value: { data: typeof fakeUser }) => void
      mockGetCurrentUser.mockReturnValueOnce(new Promise((resolve) => { finish = resolve }))
      const first = store.refreshUser({ reuseInFlight: true })
      const second = store.refreshUser({ reuseInFlight: true })
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(1)
      finish({ data: fakeUser })
      expect(await first).toEqual(fakeUser)
      expect(await second).toEqual(fakeUser)
      mockGetCurrentUser.mockResolvedValueOnce({ data: { ...fakeUser, balance: 120 } })
      expect((await store.refreshUser({ reuseInFlight: true })).balance).toBe(120)
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(2)
    })

    it('shares failures without caching them or clearing a valid session', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: fakeUser.email, password: '123456' })
      const failure = new Error('Temporary network failure')
      mockGetCurrentUser.mockRejectedValueOnce(failure)
      const results = await Promise.allSettled([
        store.refreshUser({ reuseInFlight: true }),
        store.refreshUser({ reuseInFlight: true }),
      ])
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(1)
      expect(results).toEqual([
        { status: 'rejected', reason: failure }, { status: 'rejected', reason: failure },
      ])
      expect(store.isAuthenticated).toBe(true)
      mockGetCurrentUser.mockResolvedValueOnce({ data: fakeUser })
      await expect(store.refreshUser({ reuseInFlight: true })).resolves.toEqual(fakeUser)
    })

    it("never reuses another session's request or lets its error log out the new user", async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: fakeUser.email, password: '123456' })
      let rejectOld!: (reason: unknown) => void
      mockGetCurrentUser.mockReturnValueOnce(new Promise((_resolve, reject) => { rejectOld = reject }))
      const old = store.refreshUser({ reuseInFlight: true })
      const oldFailure = expect(old).rejects.toEqual({ status: 401 })
      mockLogin.mockResolvedValueOnce({ ...fakeAuthResponse, user: fakeAdminUser })
      await store.login({ email: fakeAdminUser.email, password: '123456' })
      mockGetCurrentUser.mockResolvedValueOnce({ data: fakeAdminUser })
      await expect(store.refreshUser({ reuseInFlight: true })).resolves.toEqual(fakeAdminUser)
      rejectOld({ status: 401 })
      await oldFailure
      expect(store.user).toEqual(fakeAdminUser)
      expect(store.isAuthenticated).toBe(true)
      expect(mockGetCurrentUser).toHaveBeenCalledTimes(2)
    })

    it('刷新用户数据并更新 localStorage', async () => {
      mockLogin.mockResolvedValue(fakeAuthResponse)
      const store = useAuthStore()
      await store.login({ email: 'test@example.com', password: '123456' })

      const updatedUser = { ...fakeUser, username: 'updated-name' }
      mockGetCurrentUser.mockResolvedValue({ data: updatedUser })

      const result = await store.refreshUser()

      expect(result).toEqual(updatedUser)
      expect(store.user).toEqual(updatedUser)
      expect(JSON.parse(localStorage.getItem('auth_user')!)).toEqual(updatedUser)
    })

    it('未认证时抛出错误', async () => {
      const store = useAuthStore()
      await expect(store.refreshUser()).rejects.toThrow('Not authenticated')
    })

    it('keeps the latest balance when the startup refresh finishes after a newer refresh', async () => {
      localStorage.setItem('auth_token', fakeAuthResponse.access_token)
      localStorage.setItem('auth_user', JSON.stringify(fakeUser))
      let finishStartupRefresh!: (response: { data: typeof fakeUser }) => void
      const startupRefresh = new Promise<{ data: typeof fakeUser }>((resolve) => {
        finishStartupRefresh = resolve
      })
      const updatedUser = { ...fakeUser, balance: fakeUser.balance + 20 }
      mockGetCurrentUser.mockReturnValueOnce(startupRefresh).mockResolvedValueOnce({ data: updatedUser })

      const store = useAuthStore()
      store.checkAuth()
      await store.refreshUser()
      finishStartupRefresh({ data: fakeUser })
      await startupRefresh

      expect(store.user?.balance).toBe(updatedUser.balance)
      expect(JSON.parse(localStorage.getItem('auth_user')!).balance).toBe(updatedUser.balance)
    })
  })

  // --- isSimpleMode ---

  describe('isSimpleMode', () => {
    it('run_mode 为 simple 时返回 true', async () => {
      const simpleResponse = {
        ...fakeAuthResponse,
        user: { ...fakeUser, run_mode: 'simple' as const },
      }
      mockLogin.mockResolvedValue(simpleResponse)
      const store = useAuthStore()

      await store.login({ email: 'test@example.com', password: '123456' })

      expect(store.isSimpleMode).toBe(true)
    })

    it('默认为 standard 模式', () => {
      const store = useAuthStore()
      expect(store.isSimpleMode).toBe(false)
    })
  })
})
