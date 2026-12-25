import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { reactive } from 'vue'
import { parse } from 'vue/compiler-sfc'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import enRestored from '@/i18n/locales/en/restored'
import zhRestored from '@/i18n/locales/zh/restored'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppHeader.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')
const announcementBellPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../common/AnnouncementBell.vue')
const announcementBellSource = readFileSync(announcementBellPath, 'utf8')

const { getCheckinStatus, submitCheckin, showSuccess, showError, refreshUser } = vi.hoisted(() => ({
  getCheckinStatus: vi.fn(),
  submitCheckin: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  refreshUser: vi.fn()
}))

const routeState = reactive({
  name: 'Dashboard',
  meta: {
    titleKey: 'dashboard.title',
    descriptionKey: 'dashboard.welcomeMessage'
  },
  params: {}
})

const appStoreState = reactive({
  contactInfo: '',
  docUrl: '',
  cachedPublicSettings: null as null | Record<string, unknown>,
  toggleMobileSidebar: vi.fn(),
  showSuccess,
  showError
})

const authStore = reactive({
  user: {
    id: 12,
    username: 'alice',
    email: 'alice@example.com',
    role: 'user',
    balance: 10,
    avatar_url: ''
  },
  isAdmin: false,
  isSimpleMode: false,
  logout: vi.fn(),
  refreshUser
})

vi.mock('@/api/checkin', () => ({
  getCheckinStatus,
  submitCheckin
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStoreState,
  useAuthStore: () => authStore,
  useOnboardingStore: () => ({
    replay: vi.fn()
  })
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStoreState
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => ({
    customMenuItems: []
  })
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: vi.fn()
  }),
  useRoute: () => routeState
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  const messages: Record<string, string> = {
    'checkin.action': '签到',
    'checkin.checked': '已签到',
    'checkin.loading': '加载中',
    'checkin.success': '签到成功，获得 $3.00',
    'checkin.failed': '签到失败',
    'checkin.errors.CHECKIN_REVIEW_REJECTED': '本次签到审核未通过，如需复核请联系客服。',
    'checkin.eligibilityTitle': 'Check-in eligibility',
    'checkin.cumulativeEligibilityTitle': 'Cumulative eligibility',
    'checkin.dailyUsageSectionTitle': 'Daily check-in requirement',
    'checkin.eligibilitySatisfied': 'Cumulative spend reached {min}; current {current}',
    'checkin.eligibilityPending': 'Check-in unlocks at {min} cumulative spend; current {current}',
    'checkin.eligibilityEitherSatisfied': 'Usage or recharge requirement reached',
    'checkin.eligibilityEitherPending': 'Reach either usage or recharge requirement',
    'checkin.usageCriterion': 'Cumulative usage',
    'checkin.rechargeCriterion': 'Cumulative recharge',
    'checkin.dailyUsageCriterion': 'Requests today',
    'checkin.criterionProgress': '{current} / {min}',
    'checkin.countCriterionProgress': '{current} / {min}',
    'checkin.rewardBreakdown': 'Reward breakdown',
    'checkin.rewardCampaign': 'Reward campaign',
    'checkin.rewardCampaignLabel': 'Reward campaign: {name}',
    'checkin.baseReward': 'Random reward',
    'checkin.previousDayUsage': "Yesterday's usage",
    'checkin.usageRebate': 'Usage rebate',
    'checkin.estimatedUsageRebate': 'Estimated usage rebate',
    'checkin.creditedToday': 'Credited today',
    'checkin.streakBonus': 'Streak bonus',
    'checkin.noStreakBonusToday': 'No streak bonus today',
    'checkin.streakBonusTitle': 'Streak bonus rules',
    'checkin.nextStreakBonus': 'Streak day {day} earns an extra {amount}',
    'checkin.lotteryAttempts': 'Lottery attempts',
    'checkin.lotteryAttemptsWhenReached': 'When reached',
    'checkin.noLotteryAttemptsToday': 'No lottery attempts today',
    'checkin.streakLotteryTitle': 'Streak lottery rewards',
    'checkin.nextStreakLottery': 'Streak day {day} earns {count} lottery attempts',
    'checkin.noUpcomingStreakLottery': 'No upcoming lottery-attempt reward is configured',
    'dashboard.title': 'Dashboard',
    'dashboard.welcomeMessage': 'Welcome'
  }
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        if (key === 'checkin.success') {
          return `签到成功，获得 $${Number(params?.amount ?? 0).toFixed(2)}`
        }
        const template = messages[key] ?? key
        return template.replace(/\{(\w+)\}/g, (_, name: string) => String(params?.[name] ?? ''))
      }
    })
  }
})

const mountHeader = async () => {
  const AppHeader = (await import('../AppHeader.vue')).default
  const wrapper = mount(AppHeader, {
    global: {
      plugins: [createPinia()],
      stubs: {
        AnnouncementBell: true,
        LocaleSwitcher: true,
        SubscriptionProgressMini: true,
        RouterLink: {
          props: ['to'],
          template: '<a><slot /></a>'
        }
      },
      mocks: {
        $t: (key: string) => key
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('AppHeader available token estimate', () => {
  it('does not render or import the temporary available token estimate', () => {
    expect(componentSource).not.toContain('availableTokensLabel')
    expect(componentSource).not.toContain('availableTokensTooltip')
    expect(componentSource).not.toContain('@/utils/tokenBalance')
  })
})

describe('AppHeader shared admin shell', () => {
  beforeEach(() => {
    appStoreState.contactInfo = ''
    appStoreState.docUrl = ''
    appStoreState.cachedPublicSettings = null
    appStoreState.toggleMobileSidebar.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    getCheckinStatus.mockReset()
    getCheckinStatus.mockResolvedValue({
      enabled: false,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-17',
      reward_amount: null
    })
  })

  it('renders the unified header toolbar chrome and balance pill hook', async () => {
    const wrapper = await mountHeader()

    expect(wrapper.get('header').classes()).toContain('app-header-shell')
    expect(wrapper.find('.app-header-toolbar').exists()).toBe(true)
    expect(wrapper.find('.app-header-actions').exists()).toBe(true)
    expect(wrapper.find('[data-test="header-balance-pill"]').exists()).toBe(true)
  })

  it('refreshes the displayed balance and keeps the button busy until the request finishes', async () => {
    const wrapper = await mountHeader()
    let finishRefresh!: () => void
    refreshUser.mockReturnValueOnce(new Promise<void>(resolve => { finishRefresh = resolve }))

    const button = wrapper.get('[data-test="header-balance-refresh"]')
    await button.trigger('click')
    expect(button.attributes('disabled')).toBeDefined()
    expect(button.attributes('aria-busy')).toBe('true')

    authStore.user.balance = 27
    finishRefresh()
    await flushPromises()

    expect(wrapper.get('[data-test="header-balance-pill"]').text()).toContain('$27')
    expect(button.attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps model plaza available as a compact mobile header action', async () => {
    appStoreState.cachedPublicSettings = {
      model_plaza_enabled: true
    }

    const wrapper = await mountHeader()
    const link = wrapper.get('[data-test="header-model-plaza-link"]')

    expect(link.attributes('aria-label')).toBe('nav.modelPlaza')
    expect(link.attributes('title')).toBe('nav.modelPlaza')
    expect(link.classes()).toContain('inline-flex')
    expect(link.classes()).not.toContain('hidden')
    expect(link.classes()).not.toContain('sm:flex')
    expect(link.classes()).toContain('h-9')
    expect(link.classes()).toContain('w-9')
    expect(link.classes()).toContain('sm:w-auto')
    expect(link.text()).toContain('nav.modelPlaza')
  })

  it('keeps the locale switcher visible and keeps the mobile action row on one line', async () => {
    const wrapper = await mountHeader()
    const locale = wrapper.get('[data-test="header-locale-switcher"]')

    expect(locale.classes()).not.toContain('hidden')
    expect(locale.classes()).not.toContain('sm:block')
    expect(styleSource).toMatch(/\.app-header-actions\s*\{[^}]*flex-nowrap/)
  })

  it('uses aligned 36px mobile actions with distinct functional palette hooks', async () => {
    appStoreState.cachedPublicSettings = {
      model_plaza_enabled: true
    }
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-17',
      reward_amount: null
    })

    const wrapper = await mountHeader()
    const menu = wrapper.get('button[aria-label="Toggle Menu"]')
    const modelPlaza = wrapper.get('[data-test="header-model-plaza-link"]')
    const checkin = wrapper.get('[data-test="daily-checkin-button"]')
    const userMenu = wrapper.get('button[aria-label="User Menu"]')
    const controls = [menu, modelPlaza, checkin, userMenu]
    const mobileHeaderCss = styleSource.match(/@media \(max-width: 639px\) \{([\s\S]*?)\n {2}\}\n\n {2}\.app-header-balance-pill/)?.[1]
    const mobileToolbarRule = mobileHeaderCss?.match(/\.app-header-toolbar\s*\{([^}]*)\}/)?.[1]
    const compactActionRule = mobileHeaderCss?.match(/\.app-header-mobile-action\s*\{([^}]*)\}/)?.[1]
    const compactHoverRule = mobileHeaderCss?.match(/\.app-header-mobile-action:hover:not\(:disabled\)\s*\{([^}]*)\}/)?.[1]
    const compactActiveRule = mobileHeaderCss?.match(/\.app-header-mobile-action:active:not\(:disabled\)\s*\{([^}]*)\}/)?.[1]
    const compactFocusRule = mobileHeaderCss?.match(/\.app-header-mobile-action:focus-visible\s*\{([^}]*)\}/)?.[1]

    controls.forEach((control) => {
      expect(control.classes()).toContain('app-header-mobile-action')
    })
    expect(menu.classes()).toContain('app-header-action-navigation')
    expect(modelPlaza.classes()).toContain('app-header-action-models')
    expect(checkin.classes()).toContain('app-header-action-checkin')
    expect(announcementBellSource).toContain('app-header-action-announcements')
    expect(mobileToolbarRule).toContain('--app-header-mobile-control-size: 2.25rem')
    expect(compactActionRule).toContain('width: var(--app-header-mobile-control-size)')
    expect(compactActionRule).toContain('height: var(--app-header-mobile-control-size)')
    expect(compactActionRule).toContain('border-color: rgb(var(--header-action-rgb) / 0.2)')
    expect(compactActionRule).toContain('background: rgb(var(--header-action-rgb) / 0.08)')
    expect(compactHoverRule).toContain('background: rgb(var(--header-action-rgb) / 0.14)')
    expect(compactActiveRule).toContain('background: rgb(var(--header-action-rgb) / 0.2)')
    expect(compactFocusRule).toContain('rgb(var(--header-action-rgb) / 0.22)')
  })

  it('assigns restrained blue, amber, cyan, and emerald palettes to mobile actions', () => {
    const mobileHeaderCss = styleSource.match(/@media \(max-width: 639px\) \{([\s\S]*?)\n {2}\}\n\n {2}\.app-header-balance-pill/)?.[1] ?? ''
    const palette = (selector: string) => mobileHeaderCss.match(new RegExp(`\\.${selector}\\s*\\{([^}]*)\\}`))?.[1] ?? ''

    expect(palette('app-header-action-navigation')).toContain('--header-action-rgb: 37 99 235')
    expect(palette('app-header-action-announcements')).toContain('--header-action-rgb: 245 158 11')
    expect(palette('app-header-action-models')).toContain('--header-action-rgb: 6 182 212')
    expect(palette('app-header-action-checkin')).toContain('--header-action-rgb: 16 185 129')
  })

  it('uses valid custom-property color syntax for mobile header theme surfaces', () => {
    const mobileHeaderCss = styleSource.match(/@media \(max-width: 639px\) \{([\s\S]*?)\n {2}\}\n\n {2}\.app-header-balance-pill/)?.[1] ?? ''
    const compactActionRule = mobileHeaderCss.match(/\.app-header-mobile-action\s*\{([^}]*)\}/)?.[1]
    const compactHoverRule = mobileHeaderCss.match(/\.app-header-mobile-action:hover:not\(:disabled\)\s*\{([^}]*)\}/)?.[1]
    const compactFocusRule = mobileHeaderCss.match(/\.app-header-mobile-action:focus-visible\s*\{([^}]*)\}/)?.[1]
    const compactDarkRule = mobileHeaderCss.match(/\.dark \.app-header-mobile-action\s*\{([^}]*)\}/)?.[1]
    const subscriptionRule = mobileHeaderCss.match(/\.app-header-actions \.subscription-progress-trigger\s*\{([^}]*)\}/)?.[1]
    const subscriptionHoverRule = mobileHeaderCss.match(/\.app-header-actions \.subscription-progress-trigger:hover\s*\{([^}]*)\}/)?.[1]
    const subscriptionFocusRule = mobileHeaderCss.match(/\.app-header-actions \.subscription-progress-trigger:focus-visible\s*\{([^}]*)\}/)?.[1]
    const subscriptionDarkRule = mobileHeaderCss.match(/\.dark \.app-header-actions \.subscription-progress-trigger\s*\{([^}]*)\}/)?.[1]

    expect(subscriptionRule).toContain('--header-action-rgb: 124 58 237')
    expect(subscriptionRule).toContain('rgb(var(--header-action-rgb) / 0.24)')
    expect(subscriptionRule).toContain('rgb(var(--header-action-rgb) / 0.1)')
    expect(subscriptionHoverRule).toContain('rgb(var(--header-action-rgb) / 0.35)')
    expect(subscriptionHoverRule).toContain('rgb(var(--header-action-rgb) / 0.16)')
    for (const rule of [compactFocusRule, subscriptionFocusRule]) {
      expect(rule).toContain('rgb(var(--header-action-rgb) / 0.22)')
    }
    expect(subscriptionDarkRule).toContain('rgb(var(--header-action-rgb) / 0.3)')
    expect(subscriptionDarkRule).toContain('rgb(var(--header-action-rgb) / 0.18)')
    expect(compactActionRule).toContain('rgb(var(--header-action-rgb) / 0.08)')
    expect(compactHoverRule).toContain('rgb(var(--header-action-rgb) / 0.14)')
    expect(compactDarkRule).toContain('rgb(var(--header-action-rgb) / 0.16)')
    expect(mobileHeaderCss).not.toContain('rgba(var(--brand-rgb),')
    expect(mobileHeaderCss).not.toContain('rgba(var(--brand-cyan-rgb),')
  })

  it('renders the mobile user avatar without a decorative frame', async () => {
    const wrapper = await mountHeader()
    const trigger = wrapper.get('button[aria-label="User Menu"]')
    const avatar = wrapper.get('[data-test="header-user-avatar"]')
    const mobileHeaderCss = styleSource.match(/@media \(max-width: 639px\) \{([\s\S]*?)\n {2}\}\n\n {2}\.app-header-balance-pill/)?.[1] ?? ''
    const triggerRule = mobileHeaderCss.match(/\.app-header-user-trigger\s*\{([^}]*)\}/)?.[1]
    const avatarRule = mobileHeaderCss.match(/\.app-header-user-avatar\s*\{([^}]*)\}/)?.[1]

    expect(trigger.classes()).toContain('app-header-user-trigger')
    expect(avatar.classes()).toContain('app-header-user-avatar')
    expect(triggerRule).toContain('border-color: transparent')
    expect(triggerRule).toContain('background: transparent')
    expect(triggerRule).toContain('box-shadow: none')
    expect(avatarRule).toContain('box-shadow: none')
  })

  it('keeps the worst-case mobile toolbar budget within 320px using its CSS constants', () => {
    const mobileHeaderCss = styleSource.match(/@media \(max-width: 639px\) \{([\s\S]*?)\n {2}\}\n\n {2}\.app-header-balance-pill/)?.[1] ?? ''
    const toolbarRule = mobileHeaderCss.match(/\.app-header-toolbar\s*\{([^}]*)\}/)?.[1]
    const actionsRule = mobileHeaderCss.match(/\.app-header-actions\s*\{([^}]*)\}/)?.[1]
    const compactActionRule = mobileHeaderCss.match(/\.app-header-mobile-action\s*\{([^}]*)\}/)?.[1]
    const subscriptionRule = mobileHeaderCss.match(/\.app-header-actions \.subscription-progress-trigger\s*\{([^}]*)\}/)?.[1]
    const readRemPropertyInPx = (name: string) => {
      const match = toolbarRule?.match(new RegExp(`--${name}:\\s*([0-9.]+)rem`))
      expect(match).not.toBeNull()
      return Number(match?.[1] ?? Number.NaN) * 16
    }
    const announcementTrigger = announcementBellSource.match(/<button\s+[\s\S]*?<\/button>/)?.[0] ?? ''
    const template = parse(componentSource).descriptor.template?.content ?? ''
    const fixedControlCount = (template.match(/app-header-mobile-action/g) ?? []).length
      + (announcementTrigger.includes('app-header-mobile-action') ? 1 : 0)

    expect(fixedControlCount).toBe(5)
    expect(toolbarRule).toContain('gap: var(--app-header-mobile-gap)')
    expect(toolbarRule).toContain('padding-inline: var(--app-header-mobile-inline-padding)')
    expect(actionsRule).toContain('gap: var(--app-header-mobile-gap)')
    expect(compactActionRule).toContain('width: var(--app-header-mobile-control-size)')
    expect(subscriptionRule).toContain('width: var(--app-header-mobile-subscription-width)')

    const budgetPx = fixedControlCount * readRemPropertyInPx('app-header-mobile-control-size')
      + readRemPropertyInPx('app-header-mobile-subscription-width')
      + fixedControlCount * readRemPropertyInPx('app-header-mobile-gap')
      + 2 * readRemPropertyInPx('app-header-mobile-inline-padding')

    expect(budgetPx).toBe(292)
    expect(budgetPx).toBeLessThanOrEqual(320)
  })

  it('applies the shared compact mobile action style to the announcement trigger', () => {
    const announcementTrigger = announcementBellSource.match(/<button\s+[\s\S]*?<\/button>/)?.[0]

    expect(announcementTrigger).toContain('app-header-mobile-action')
  })

  it('uses the shared default avatar in the header when no custom avatar exists', async () => {
    authStore.user = {
      id: 12,
      username: 'xiapeng8618',
      email: 'xiapeng8618@example.com',
      role: 'user',
      balance: 0,
      avatar_url: ''
    }

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="header-user-avatar"]').find('[data-testid="default-user-avatar"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="header-user-avatar"]').text()).not.toContain('XI')
  })

  it('keeps the user dropdown compact on desktop', async () => {
    const wrapper = await mountHeader()

    await wrapper.get('button[aria-label="User Menu"]').trigger('click')

    const menu = wrapper.get('.profile-menu')
    expect(menu.classes()).toContain('w-[19rem]')
    expect(menu.classes()).not.toContain('w-[22rem]')
  })
})

describe('AppHeader daily check-in entry', () => {
  beforeEach(() => {
    getCheckinStatus.mockReset()
    submitCheckin.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    refreshUser.mockReset()
    authStore.user = {
      id: 12,
      username: 'alice',
      email: 'alice@example.com',
      role: 'user',
      balance: 10,
      avatar_url: ''
    }
  })

  it('renders a disabled loading entry before status arrives and updates the same button in place', async () => {
    let resolveStatus!: (status: Record<string, unknown>) => void
    getCheckinStatus.mockImplementation(() => new Promise(resolve => { resolveStatus = resolve }))
    const wrapper = await mountHeader()
    try {
      const button = wrapper.get('[data-test="daily-checkin-button"]')
      expect(button.attributes('disabled')).toBeDefined()
      expect(button.attributes('aria-busy')).toBe('true')
      expect(button.attributes('aria-label')).toBe('加载中')
      button.element.parentElement?.dispatchEvent(new MouseEvent('mouseenter'))
      await button.trigger('click')
      await flushPromises()
      expect(button.attributes('aria-expanded')).toBe('false')
      expect(submitCheckin).not.toHaveBeenCalled()

      resolveStatus({ enabled: true, blacklisted: false, checked_in: true, eligible: true })
      await flushPromises()
      const readyButton = wrapper.get('[data-test="daily-checkin-button"]')
      expect(readyButton.element).toBe(button.element)
      expect(readyButton.attributes('disabled')).toBeUndefined()
      expect(readyButton.attributes('aria-busy')).toBe('false')
      expect(readyButton.attributes('aria-label')).toBe('已签到')
    } finally {
      wrapper.unmount()
    }
  })

  it.each([
    { enabled: false, blacklisted: false },
    { enabled: true, blacklisted: true }
  ])('removes the loading entry when status disallows check-in: %j', async (status) => {
    let resolveStatus!: (status: Record<string, unknown>) => void
    getCheckinStatus.mockImplementation(() => new Promise(resolve => { resolveStatus = resolve }))
    const wrapper = await mountHeader()
    try {
      expect(wrapper.find('[data-test="daily-checkin-button"]').exists()).toBe(true)
      resolveStatus(status)
      await flushPromises()
      expect(wrapper.find('[data-test="daily-checkin-button"]').exists()).toBe(false)
      expect(submitCheckin).not.toHaveBeenCalled()
    } finally {
      wrapper.unmount()
    }
  })

  it('clears the loading entry after a failed status request', async () => {
    let rejectStatus!: (error: Error) => void
    getCheckinStatus.mockImplementation(() => new Promise((_resolve, reject) => { rejectStatus = reject }))
    const errorLog = vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = await mountHeader()
    try {
      expect(wrapper.find('[data-test="daily-checkin-button"]').exists()).toBe(true)
      rejectStatus(new Error('Status unavailable'))
      await flushPromises()
      expect(wrapper.find('[data-test="daily-checkin-button"]').exists()).toBe(false)
      expect(submitCheckin).not.toHaveBeenCalled()
    } finally {
      wrapper.unmount()
      errorLog.mockRestore()
    }
  })

  it('hides the check-in button for blacklisted users', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      checked_in: false,
      blacklisted: true,
      checkin_date: '2026-06-05',
      reward_amount: null
    })

    const wrapper = await mountHeader()

    expect(getCheckinStatus).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-test="daily-checkin-button"]').exists()).toBe(false)
  })

  it('shows the appeal message after a rejected check-in', async () => {
    getCheckinStatus.mockResolvedValue({ enabled: true, checked_in: false, eligible: true, blacklisted: false })
    submitCheckin.mockRejectedValue({ reason: 'CHECKIN_REVIEW_REJECTED', message: 'original message' })
    const wrapper = await mountHeader()
    await wrapper.get('[data-test="daily-checkin-button"]').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('本次签到审核未通过，如需复核请联系客服。')
    expect(refreshUser).not.toHaveBeenCalled()
  })

  it.each(['CHECKIN_CONFIRMED_IDENTITY_REVIEW_REQUIRED', 'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REJECTED', 'CHECKIN_ASSOCIATION_REVIEW_REQUIRED', 'CHECKIN_ASSOCIATION_REVIEW_REJECTED'])(
    'localizes the confirmed identity check-in error %s', async reason => {
      getCheckinStatus.mockResolvedValue({ enabled: true, checked_in: false, eligible: true, blacklisted: false })
      submitCheckin.mockRejectedValue({ reason, message: 'original message' })
      const wrapper = await mountHeader()
      await wrapper.get('[data-test="daily-checkin-button"]').trigger('click')
      await flushPromises()
      expect(showError).toHaveBeenCalledWith(`checkin.errors.${reason}`)
      expect(refreshUser).not.toHaveBeenCalled()
      wrapper.unmount()
    }
  )

  it.each(['CHECKIN_CONFIRMED_IDENTITY_REVIEW_REQUIRED', 'CHECKIN_CONFIRMED_IDENTITY_REVIEW_REJECTED', 'CHECKIN_ASSOCIATION_REVIEW_REQUIRED', 'CHECKIN_ASSOCIATION_REVIEW_REJECTED'])(
    'provides English and Chinese messages for %s', reason => {
      expect(enRestored.checkin.errors).toHaveProperty(reason, expect.any(String))
      expect(zhRestored.checkin.errors).toHaveProperty(reason, expect.any(String))
      for (const locale of [enRestored, zhRestored]) {
        const messages = locale.checkin.errors
        const generic = reason.endsWith('REJECTED') ? messages.CHECKIN_REVIEW_REJECTED : messages.CHECKIN_REVIEW_REQUIRED
        expect(messages[reason as keyof typeof messages]).toBe(generic)
      }
    }
  )

  it('marks the button checked and refreshes balance after a successful check-in', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-05',
      reward_amount: null
    })
    submitCheckin.mockResolvedValue({
      enabled: true,
      blacklisted: false,
      checked_in: true,
      already_checked_in: false,
      reward_amount: 3,
      balance_before: 10,
      balance_after: 13,
      checkin_date: '2026-06-05'
    })
    refreshUser.mockImplementation(async () => {
      authStore.user = { ...authStore.user, balance: 13 }
      return authStore.user
    })

    const wrapper = await mountHeader()
    const button = wrapper.get('[data-test="daily-checkin-button"]')

    expect(button.text()).toContain('签到')

    await button.trigger('click')
    await flushPromises()

    expect(submitCheckin).toHaveBeenCalledTimes(1)
    expect(refreshUser).toHaveBeenCalledTimes(1)
    expect(showSuccess).toHaveBeenCalledWith('签到成功，获得 $3.00')
    expect(wrapper.get('[data-test="daily-checkin-button"]').text()).toContain('已签到')
    expect(wrapper.text()).toContain('$13.00')
    expect(button.attributes('aria-expanded')).toBe('true')

    button.element.parentElement?.dispatchEvent(new MouseEvent('mouseleave'))
    await wrapper.vm.$nextTick()
    expect(button.attributes('aria-expanded')).toBe('true')
  })

  it('keeps the check-in button visible on mobile when enabled', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-05',
      reward_amount: null
    })

    const wrapper = await mountHeader()
    const buttonWrapper = wrapper.get('[data-test="daily-checkin-button"]').element.parentElement

    expect(buttonWrapper?.classList.contains('hidden')).toBe(false)
    expect(buttonWrapper?.classList.contains('sm:inline-flex')).toBe(false)
    expect(buttonWrapper?.classList.contains('inline-flex')).toBe(true)
  })

  it('hides the check-in label until sm without removing its accessible name', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-05',
      reward_amount: null
    })

    const wrapper = await mountHeader()
    const button = wrapper.get('[data-test="daily-checkin-button"]')
    const label = button.get('[data-test="daily-checkin-label"]')

    expect(button.attributes('aria-label')).toBe('签到')
    expect(button.attributes('title')).toBe('签到')
    expect(label.classes()).toContain('hidden')
    expect(label.classes()).toContain('sm:inline-grid')
    expect(label.classes()).not.toContain('min-[360px]:inline')
  })

  it('explains eligibility and streak rewards in the hover panel', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: true,
      blacklisted: false,
      checkin_date: '2026-06-15',
      reward_amount: 2,
      base_reward_amount: 2,
      bonus_reward_amount: 0,
      total_reward_amount: 2,
      current_streak: 1,
      lifetime_checkin_days: 1,
      min_total_usage_usd: 10,
      total_usage_usd: 18.5,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      min_daily_usage_count: 5,
      today_usage_count: 5,
      next_streak_rule: {
        day: 7,
        lottery_attempts: 10
      },
      recent_records: []
    })

    const wrapper = await mountHeader()
    const text = wrapper.text()

    expect(text).toContain('Cumulative eligibility')
    expect(text).toContain('Cumulative spend reached $10.00; current $18.50')
    expect(text).toContain('Reward breakdown')
    expect(text).toContain('Random reward')
    expect(text).toContain('No lottery attempts today')
    expect(text).toContain('Streak lottery rewards')
    expect(text).toContain('Streak day 7 earns 10 lottery attempts')
    expect(wrapper.get('[data-test="daily-checkin-count-progress"]').attributes('style')).toContain('width: 100%')
  })

  it('shows previous-day usage and the deterministic rebate estimate before check-in', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 4,
      previous_day_usage_amount: 50,
      estimated_usage_rebate: 4,
      min_total_usage_usd: 0,
      total_usage_usd: 50,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: []
    })

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="checkin-base-reward"]').text()).toContain('checkin.randomReward')
    expect(wrapper.get('[data-test="checkin-previous-day-usage"]').text()).toContain('$50.00')
    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toContain('$4.00')
  })

  it('shows the active reward campaign before check-in without replacing reward details', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-08-16',
      reward_campaign_id: 42,
      reward_campaign_name: 'Summer surprise',
      reward_amount: null,
      current_streak: 2,
      lifetime_checkin_days: 8,
      previous_day_usage_amount: 25,
      estimated_usage_rebate: 2,
      min_total_usage_usd: 0,
      total_usage_usd: 25,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: []
    })

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="checkin-reward-campaign"]').text()).toBe('Summer surprise')
    expect(wrapper.get('[data-test="checkin-reward-campaign"]').attributes('title')).toBe('Reward campaign: Summer surprise')
    expect(wrapper.get('[data-test="checkin-base-reward"]').text()).toContain('checkin.randomReward')
    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toContain('$2.00')
  })

  it('shows the actual reward breakdown and credits the total reward after check-in', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 6,
      lifetime_checkin_days: 6,
      previous_day_usage_amount: 50,
      estimated_usage_rebate: 4,
      min_total_usage_usd: 0,
      total_usage_usd: 50,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: []
    })
    submitCheckin.mockResolvedValue({
      enabled: true,
      eligible: true,
      blacklisted: false,
      checked_in: true,
      already_checked_in: false,
      checkin_date: '2026-06-16',
      reward_amount: 3,
      base_reward_amount: 0.8,
      previous_day_usage_amount: 50,
      usage_rebate_amount: 4,
      estimated_usage_rebate: 4,
      bonus_reward_amount: 0,
      lottery_attempts_reward: 1,
      reward_cap_adjustment: 0,
      total_reward_amount: 4.8,
      current_streak: 7,
      lifetime_checkin_days: 7,
      min_total_usage_usd: 0,
      total_usage_usd: 50,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      balance_before: 10,
      balance_after: 14.8,
      recent_records: []
    })

    const wrapper = await mountHeader()
    await wrapper.get('[data-test="daily-checkin-button"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-test="checkin-base-reward"]').text()).toContain('$0.80')
    expect(wrapper.get('[data-test="checkin-previous-day-usage"]').text()).toContain('$50.00')
    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toContain('$4.00')
    expect(wrapper.get('[data-test="checkin-lottery-attempts"]').text()).toContain('1')
    expect(wrapper.get('[data-test="checkin-total-reward"]').text()).toContain('$4.80')
    expect(showSuccess).toHaveBeenCalledWith('签到成功，获得 $4.80')
  })

  it('shows zero usage, capped rebates, and auditable recent record details', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 2,
      previous_day_usage_amount: 1000,
      estimated_usage_rebate: 8,
      min_total_usage_usd: 0,
      total_usage_usd: 1000,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: [
        {
          id: 1,
          user_id: 12,
          checkin_date: '2026-06-15',
          streak_day: 2,
          base_reward_amount: 0.5,
          previous_day_usage_amount: 0,
          usage_rebate_amount: 0,
          bonus_reward_amount: 0,
          reward_cap_adjustment: 0,
          total_reward_amount: 0.5,
          reward_amount: 0.5,
          balance_before: 10,
          balance_after: 10.5,
          created_at: '2026-06-15T01:00:00Z'
        }
      ]
    })

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toContain('$8.00')
    expect(wrapper.get('[data-test="recent-checkin-previous-day-usage"]').text()).toContain('$0.00')
    expect(wrapper.get('[data-test="recent-checkin-usage-rebate"]').text()).toContain('$0.00')
    expect(wrapper.get('[data-test="recent-checkin-total"]').text()).toContain('$0.50')
  })

  it('keeps the stored campaign name on historical rewards after check-in', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: true,
      blacklisted: false,
      checkin_date: '2026-08-16',
      reward_campaign_id: 52,
      reward_campaign_name: 'Current snapshot',
      reward_amount: 4.8,
      base_reward_amount: 0.8,
      previous_day_usage_amount: 50,
      usage_rebate_amount: 3,
      bonus_reward_amount: 1,
      total_reward_amount: 4.8,
      current_streak: 7,
      lifetime_checkin_days: 12,
      min_total_usage_usd: 0,
      total_usage_usd: 50,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: [
        {
          id: 51,
          user_id: 12,
          checkin_date: '2026-08-15',
          streak_day: 6,
          base_reward_amount: 0.5,
          previous_day_usage_amount: 25,
          usage_rebate_amount: 2,
          bonus_reward_amount: 0,
          reward_cap_adjustment: 0,
          total_reward_amount: 2.5,
          reward_amount: 2.5,
          reward_campaign_id: 41,
          reward_campaign_name: 'Archived snapshot',
          balance_before: 10,
          balance_after: 12.5,
          created_at: '2026-08-15T01:00:00Z'
        }
      ]
    })

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="checkin-reward-campaign"]').text()).toBe('Current snapshot')
    expect(wrapper.get('[data-test="recent-checkin-reward-campaign"]').text()).toBe('Archived snapshot')
    expect(wrapper.get('[data-test="checkin-base-reward"]').text()).toBe('$0.80')
    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toBe('$3.00')
    expect(wrapper.get('[data-test="checkin-streak-bonus"]').text()).toContain('$1.00')
    expect(wrapper.get('[data-test="checkin-total-reward"]').text()).toBe('$4.80')
    expect(wrapper.get('[data-test="recent-checkin-total"]').text()).toBe('+$2.50')
  })

  it('keeps 120-character current and historical campaign names visible and keyboard accessible in narrow cards', async () => {
    const longCampaignName = 'C'.repeat(120)
    expect(longCampaignName).toHaveLength(120)
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: true,
      blacklisted: false,
      checkin_date: '2026-08-16',
      reward_campaign_id: 52,
      reward_campaign_name: `  ${longCampaignName}  `,
      reward_amount: 4.8,
      base_reward_amount: 0.8,
      previous_day_usage_amount: 50,
      usage_rebate_amount: 3,
      bonus_reward_amount: 1,
      total_reward_amount: 4.8,
      current_streak: 7,
      lifetime_checkin_days: 12,
      min_total_usage_usd: 0,
      total_usage_usd: 50,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: [
        {
          id: 51,
          user_id: 12,
          checkin_date: '2026-08-15',
          streak_day: 6,
          base_reward_amount: 0.5,
          previous_day_usage_amount: 25,
          usage_rebate_amount: 2,
          bonus_reward_amount: 0,
          reward_cap_adjustment: 0,
          total_reward_amount: 2.5,
          reward_amount: 2.5,
          reward_campaign_id: 41,
          reward_campaign_name: `  ${longCampaignName}  `,
          balance_before: 10,
          balance_after: 12.5,
          created_at: '2026-08-15T01:00:00Z'
        }
      ]
    })

    const wrapper = await mountHeader()
    document.body.appendChild(wrapper.element)
    const chips = [
      wrapper.get('[data-test="checkin-reward-campaign"]'),
      wrapper.get('[data-test="recent-checkin-reward-campaign"]')
    ]

    for (const chip of chips) {
      chip.element.parentElement?.setAttribute('style', 'width: 8rem')
      expect(chip.text()).toBe(longCampaignName)
      expect(chip.attributes('title')).toBe(`Reward campaign: ${longCampaignName}`)
      expect(chip.attributes('aria-label')).toBe(`Reward campaign: ${longCampaignName}`)
      expect(chip.attributes('tabindex')).toBe('0')
      expect(chip.attributes('role')).toBe('note')
      expect(chip.classes()).toContain('max-w-full')
      expect(chip.classes()).toContain('whitespace-normal')
      expect(chip.classes()).toContain('break-words')
      expect(chip.classes()).toContain('[overflow-wrap:anywhere]')
      expect(chip.classes()).not.toContain('truncate')
      expect(chip.element).toBeInstanceOf(HTMLElement)
      if (chip.element instanceof HTMLElement) chip.element.focus()
      expect(document.activeElement).toBe(chip.element)
    }
    expect(wrapper.get('[data-test="checkin-base-reward"]').text()).toBe('$0.80')
    expect(wrapper.get('[data-test="checkin-usage-rebate"]').text()).toBe('$3.00')
    expect(wrapper.get('[data-test="checkin-streak-bonus"]').text()).toContain('$1.00')
    expect(wrapper.get('[data-test="checkin-total-reward"]').text()).toBe('$4.80')
    expect(componentSource).not.toContain('dark:bg-cyan-400/12')
    expect(componentSource).toContain('dark:bg-cyan-400/10')
    wrapper.unmount()
  })

  it('does not render empty campaign chips for baseline rewards', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: true,
      blacklisted: false,
      checkin_date: '2026-08-16',
      reward_campaign_id: null,
      reward_campaign_name: '   ',
      reward_amount: 1,
      current_streak: 1,
      lifetime_checkin_days: 1,
      min_total_usage_usd: 0,
      total_usage_usd: 0,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: []
    })

    const wrapper = await mountHeader()

    expect(wrapper.find('[data-test="checkin-reward-campaign"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="recent-checkin-reward-campaign"]').exists()).toBe(false)
  })

  it('keeps the reward breakdown viewport-bound on narrow screens', () => {
    expect(componentSource).toContain('max-w-[calc(100vw-1rem)]')
    expect(componentSource).toContain('daily-checkin-popover')
    expect(componentSource).toContain('daily-checkin-popover-body')
    expect(componentSource).toContain('max-height: min(42rem, calc(100dvh - 5rem))')
    expect(componentSource).toContain('overflow-y: auto')
    expect(componentSource).toContain('@media (max-width: 420px)')
    expect(componentSource).toContain(':global(.app-header-shell)')
    expect(componentSource).toContain('backdrop-filter: none')
    expect(componentSource).toContain('position: fixed')
    expect(componentSource).toContain('top: auto')
    expect(componentSource).toContain('bottom: max(0.75rem, env(safe-area-inset-bottom, 0px))')
    expect(componentSource).toContain('max-height: min(38rem, calc(100dvh')
    expect(componentSource).toContain('grid-cols-[minmax(0,1fr),auto]')
    expect(componentSource).toContain('break-words')
    expect(componentSource).toContain('tabular-nums')
    expect(componentSource).toContain('daily-checkin-backdrop')
    expect(componentSource).toContain(':disabled="!isMobileCheckinPopover"')
    expect(componentSource).toContain('inset-x-2 bottom-2')
    expect(componentSource).toContain('app-header-floating-panel-open')
  })

  it('lets an already checked-in user open and close reward details without submitting again', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: true,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: 1,
      current_streak: 2,
      lifetime_checkin_days: 5,
      recent_records: []
    })

    const wrapper = await mountHeader()
    const button = wrapper.get('[data-test="daily-checkin-button"]')

    expect(button.attributes('disabled')).toBeUndefined()
    expect(button.attributes('aria-expanded')).toBe('false')
    await button.trigger('click')
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(submitCheckin).not.toHaveBeenCalled()

    await wrapper.get('header').trigger('keydown', { key: 'Escape' })
    expect(button.attributes('aria-expanded')).toBe('false')
  })

  it('keeps the mobile checkin open on height-only resize and retains its placement on close', async () => {
    const width = window.innerWidth
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 390 })
    getCheckinStatus.mockResolvedValue({ enabled: true, eligible: true, checked_in: true, recent_records: [] })
    const wrapper = await mountHeader()
    try {
      const button = wrapper.get('[data-test="daily-checkin-button"]')
      await button.trigger('click')
      window.dispatchEvent(new Event('resize'))
      await flushPromises()
      expect(button.attributes('aria-expanded')).toBe('true')
      await wrapper.get('header').trigger('keydown', { key: 'Escape' })
      expect(document.querySelector('[data-test="daily-checkin-popover"]')?.classList.contains('fixed')).toBe(true)
      await button.trigger('click')
      Object.defineProperty(window, 'innerWidth', { configurable: true, value: 1024 })
      window.dispatchEvent(new Event('resize'))
      await flushPromises()
      expect(button.attributes('aria-expanded')).toBe('false')
    } finally {
      wrapper.unmount()
      Object.defineProperty(window, 'innerWidth', { configurable: true, value: width })
    }
  })

  it('lets an ineligible user inspect eligibility details without submitting', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: false,
      ineligible_reason: 'insufficient_spend',
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      min_total_usage_usd: 50,
      total_usage_usd: 5,
      recent_records: []
    })

    const wrapper = await mountHeader()
    const button = wrapper.get('[data-test="daily-checkin-button"]')

    expect(button.attributes('disabled')).toBeUndefined()
    await button.trigger('click')
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(submitCheckin).not.toHaveBeenCalled()
  })

  it('preserves desktop pointer preview without submitting', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      recent_records: []
    })

    const wrapper = await mountHeader()
    const container = wrapper.get('[data-test="daily-checkin-button"]').element.parentElement
    const button = wrapper.get('[data-test="daily-checkin-button"]')

    container?.dispatchEvent(new MouseEvent('mouseenter'))
    await wrapper.vm.$nextTick()
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(submitCheckin).not.toHaveBeenCalled()

    container?.dispatchEvent(new MouseEvent('mouseleave'))
    await wrapper.vm.$nextTick()
    expect(button.attributes('aria-expanded')).toBe('false')
  })

  it('renders the eligibility progress bar based on cumulative spend and caps at 100%', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      min_total_usage_usd: 50,
      total_usage_usd: 73.77,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      recent_records: []
    })

    const wrapper = await mountHeader()
    const progress = wrapper.get('[data-test="daily-checkin-usage-progress"]')

    expect(progress.attributes('style')).toContain('width: 100%')
  })

  it('separates the daily request threshold from cumulative check-in eligibility', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: false,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      min_total_usage_usd: 10,
      total_usage_usd: 10,
      min_total_recharge_usd: 0,
      total_recharge_usd: 0,
      min_daily_usage_count: 5,
      today_usage_count: 2,
      recent_records: []
    })

    const wrapper = await mountHeader()
    const eligibility = wrapper.get('[data-test="daily-checkin-eligibility"]')
    const dailyRequirement = wrapper.get('[data-test="daily-checkin-daily-usage"]')

    expect(eligibility.text()).toContain('Cumulative usage')
    expect(eligibility.text()).not.toContain('Requests today')
    expect(eligibility.find('[data-test="daily-checkin-count-progress"]').exists()).toBe(false)
    expect(dailyRequirement.text()).toContain('Requests today')
    expect(dailyRequirement.get('[data-test="daily-checkin-count-progress"]').attributes('style')).toContain('width: 40%')
  })

  it('renders usage and recharge progress and enables check-in when recharge qualifies', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: true,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      min_total_usage_usd: 10,
      total_usage_usd: 4,
      min_total_recharge_usd: 20,
      total_recharge_usd: 20,
      recent_records: []
    })

    const wrapper = await mountHeader()

    expect(wrapper.get('[data-test="daily-checkin-usage-progress"]').attributes('style')).toContain('width: 40%')
    expect(wrapper.get('[data-test="daily-checkin-recharge-progress"]').attributes('style')).toContain('width: 100%')
    expect(wrapper.text()).toContain('Cumulative usage')
    expect(wrapper.text()).toContain('Cumulative recharge')
    expect(wrapper.get('[data-test="daily-checkin-button"]').attributes('disabled')).toBeUndefined()
  })

  it('omits disabled eligibility criteria', async () => {
    getCheckinStatus.mockResolvedValue({
      enabled: true,
      eligible: false,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-16',
      reward_amount: null,
      current_streak: 0,
      lifetime_checkin_days: 0,
      min_total_usage_usd: 0,
      total_usage_usd: 100,
      min_total_recharge_usd: 20,
      total_recharge_usd: 5,
      ineligible_reason: 'insufficient_usage_or_recharge',
      recent_records: []
    })

    const wrapper = await mountHeader()

    expect(wrapper.find('[data-test="daily-checkin-usage-progress"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="daily-checkin-recharge-progress"]').attributes('style')).toContain('width: 25%')
    expect(wrapper.get('[data-test="daily-checkin-button"]').attributes('disabled')).toBeUndefined()
  })
})

describe('AppHeader user menu', () => {
  beforeEach(() => {
    getCheckinStatus.mockReset()
    getCheckinStatus.mockResolvedValue({
      enabled: false,
      checked_in: false,
      blacklisted: false,
      checkin_date: '2026-06-17',
      reward_amount: null
    })
    authStore.user = {
      id: 12,
      username: 'alice',
      email: 'alice@example.com',
      role: 'admin',
      balance: 10,
      avatar_url: ''
    }
  })

  it('renders a compact narrow account menu', async () => {
    const wrapper = await mountHeader()

    await wrapper.get('[aria-label="User Menu"]').trigger('click')
    await flushPromises()

    const menu = wrapper.get('[role="menu"]')
    expect(menu.classes()).toContain('w-[19rem]')
    expect(menu.classes()).not.toContain('w-[22rem]')

    const avatar = wrapper.get('.profile-menu-avatar')
    expect(avatar.classes()).toContain('h-9')
    expect(avatar.classes()).toContain('w-9')
    expect(avatar.classes()).not.toContain('h-11')

    expect(componentSource).toContain('min-height: 36px')
    expect(componentSource).toContain('border-radius: 10px')
    expect(componentSource).not.toContain('min-height: 44px')
    expect(componentSource).not.toContain('border-radius: 20px;')
  })
})
