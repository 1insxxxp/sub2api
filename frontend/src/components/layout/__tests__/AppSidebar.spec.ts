import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')
const workspaceShellPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../styles/workspace-shell.css')
const workspaceShellSource = readFileSync(workspaceShellPath, 'utf8')
const zhCommonPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../i18n/locales/zh/common.ts')
const zhCommonSource = readFileSync(zhCommonPath, 'utf8')
const enCommonPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../i18n/locales/en/common.ts')
const enCommonSource = readFileSync(enCommonPath, 'utf8')

describe('AppSidebar custom SVG styles', () => {
  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar scroll position persistence', () => {
  it('binds a template ref to the sidebar nav element', () => {
    expect(componentSource).toContain('ref="sidebarNavRef"')
    expect(componentSource).toContain('sidebar-nav')
  })

  it('declares sidebarNavRef in script setup', () => {
    expect(componentSource).toContain("const sidebarNavRef = ref<HTMLElement | null>(null)")
  })

  it('saves scroll position on beforeUnmount', () => {
    expect(componentSource).toContain('onBeforeUnmount')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop')
  })

  it('restores scroll position on mount', () => {
    expect(componentSource).toContain('onMounted')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('nextTick')
  })
})

describe('AppSidebar collapsible groups', () => {
  it('lets the user collapse a group even while a child route is active', () => {
    // The expand state must come from the user's override first, falling back
    // to the active-route heuristic only when the user has not clicked yet.
    expect(componentSource).toContain('const groupExpandOverrides = ref<Map<string, boolean>>(new Map())')
    expect(componentSource).not.toContain('expandedGroups.value.has(item.path) || isGroupActive(item)')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })
})

describe('AppSidebar shared shell structure', () => {
  it('keeps the sidebar frame hooks used by the unified admin shell', () => {
    expect(componentSource).toContain('class="sidebar-nav scrollbar-hide sidebar-nav-shell"')
    expect(componentSource).toContain('class="sidebar-footer-shell')
    expect(componentSource).not.toContain('SidebarBalance')
    expect(styleSource).toContain('.sidebar-nav-shell')
    expect(styleSource).toContain('.sidebar-footer-shell')
  })

  it('keeps the user settings page from duplicating its settings section in the sidebar', () => {
    expect(componentSource).toContain("const isUserSettingsRoute = computed(() => route.name === 'Settings')")
    expect(componentSource).toContain('v-if="sections?.title.value && !isUserSettingsRoute"')
    expect(componentSource).toContain('v-show="!sections?.target.value || isUserSettingsRoute"')
  })

  it('keeps theme controls in the header without a sidebar palette picker', () => {
    expect(componentSource).not.toContain('PThemePicker')
    expect(componentSource).not.toContain('usePassionPreferences')
    expect(componentSource).not.toContain('@click="toggleTheme"')
  })

  it('mounts search only in the expanded desktop sidebar without changing the menu', () => {
    expect(componentSource).toMatch(/<SidebarSearch\s+v-if="!isMobileViewport && !sidebarCollapsed && searchSections.length"/)
    expect(componentSource).toContain(':sections="searchSections"')
    expect(componentSource).toContain('canShowUserNavigation.value ? sidebarSections.value : []')
    expect(componentSource).toContain('authStore.isSimpleMode ? [] : personalSidebarSections.value')
    expect(componentSource).not.toContain('@reorder="setSidebarOrder"')
    expect(componentSource).toContain('@visibility="setSidebarItemVisibility"')
    expect(componentSource).toContain('v-for="section in sidebarSections"')
    expect(componentSource).toContain('v-for="section in personalSidebarSections"')
    expect(workspaceShellSource).not.toContain('.sidebar-search-shell')
  })

  it('renders user navigation through named sidebar groups', () => {
    expect(componentSource).toContain('v-for="section in sidebarSections"')
    expect(componentSource).toContain('v-for="section in personalSidebarSections"')
    expect(zhCommonSource).toContain('workspace: \'工作台\'')
    expect(zhCommonSource).toContain('billing: \'资金账户\'')
  })

  it('places Model Plaza in model services and gives each user entry a distinct icon', () => {
    expect(componentSource).toContain("{ path: '/model-plaza', label: t('nav.modelPlaza'), icon: ModelPlazaIcon, section: 'models'")
    expect(componentSource).toContain("const ModelPlazaIcon = {\n  render: () => h(Icon, { name: 'layers' })")
    expect(componentSource).toContain("{ path: '/usage', label: t('nav.usage'), icon: ChartIcon")
    expect(componentSource).toContain("{ path: '/model-ranking', label: t('nav.modelRanking'), icon: ModelRankingIcon")
    expect(componentSource).toContain("{ path: '/model-status', label: t('nav.modelStatus'), icon: ModelStatusIcon")
    expect(componentSource).toContain("{ path: '/purchase', label: t('payment.title'), icon: RechargeSubscriptionIcon, section: 'billing'")
    expect(componentSource).toContain("{ path: '/release-notes', label: t('nav.releaseNotes'), icon: ReleaseIcon, section: 'account'")
    expect(componentSource).not.toContain("{ path: '/redeem', label: t('nav.redeem')")
    expect(componentSource).toContain("{ path: '/lottery', label: t('nav.lottery'), icon: GiftIcon")
    expect(componentSource).toContain("const AdminDashboardIcon = { render: () => h(Icon, { name: 'home' }) }")
    expect(componentSource).toContain("const AdminUsageIcon = { render: () => h(Icon, { name: 'dollar' }) }")
    expect(componentSource).toContain("const AffiliateRebateIcon = { render: () => h(Icon, { name: 'coins' }) }")
    expect(componentSource).toContain("const AffiliateTransferIcon = { render: () => h(Icon, { name: 'swap' }) }")
    expect(componentSource).toContain("const OrderIcon = {\n  render: () => h(Icon, { name: 'receipt' })\n}")
  })

  it('keeps a configured Model Plaza custom link in model services', () => {
    expect(componentSource).toContain('function customMenuSection(item: Pick<CustomMenuItem, \'label\' | \'section\'>): SidebarSectionKey')
    expect(componentSource).toContain("return modelPlazaLabels.has(label) ? 'models' : 'account'")
    expect(componentSource).toContain('section: customMenuSection(item)')
  })

  it('keeps named sidebar groups visually separated in the workspace theme', () => {
    expect(workspaceShellSource).toContain('.sidebar-section-title:not(:first-child)')
    expect(workspaceShellSource).toMatch(/\.sidebar-section-title:not\(:first-child\)\s*\{[^}]*border-top: 1px solid var\(--workspace-chrome-rule\)/)
    expect(workspaceShellSource).toMatch(/\.sidebar-section-title\s*\{[^}]*color: var\(--workspace-nav-section-text\);[^}]*font: 500 12px\/16px var\(--p-font-sans\);/)
  })

  it('uses semantic theme colors for account details and external actions', () => {
    expect(componentSource).toContain('class="sidebar-account-identity-name truncate text-sm font-semibold"')
    expect(componentSource).toContain('class="sidebar-account-identity-email truncate text-xs"')
    expect(componentSource).toContain('class="sidebar-account-identity-role mt-1 text-[11px]"')
    expect(componentSource).toContain('class="sidebar-account-external-icon ml-auto"')
    expect(componentSource).toContain('class="sidebar-account-contact-text min-w-0 break-all font-medium"')
    const accountBlock = componentSource.split('<div class="sidebar-account-identity">')[1].split('</div>')[0]
    expect(accountBlock).not.toMatch(/text-slate-|dark:text-/)
  })

  it('places account settings in the user sidebar and keeps it fixed', () => {
    expect(componentSource).toContain("const fixedSidebarPaths = new Set(['/dashboard', '/checkin', '/keys', '/settings'])")
    expect(componentSource).toContain("{ path: '/settings', label: t('nav.accountSettings')")
    expect(componentSource).not.toContain("{ path: '/profile', label: t('nav.profile')")
    expect(componentSource).toContain("{ path: '/checkin', label: t('nav.dailyCheckin')")
    expect(componentSource).toContain('data-test="sidebar-account-trigger"')
    expect(componentSource).toContain('class="sidebar-account-popover"')
    expect(componentSource).toContain('role="dialog"')
    expect(componentSource).toContain('aria-modal="false"')
    expect(componentSource).not.toContain('role="menuitem"')
  })

  it('uses the account popover for profile access without a duplicate home shortcut', () => {
    const accountActions = componentSource.split('<div class="sidebar-account-actions">')[1].split('</div>')[0]

    expect(accountActions).toContain('to="/settings"')
    expect(accountActions).toContain('<Icon name="user" size="sm" />')
    expect(accountActions).toContain("{{ t('nav.profile') }}")
    expect(accountActions).not.toContain('to="/home"')
    expect(accountActions).not.toContain("{{ t('nav.home') }}")
    expect(accountActions).not.toContain("{{ t('nav.accountSettings') }}")
  })

  it('keeps the sidebar account identity compact and uses shared circular action controls', () => {
    expect(componentSource).toContain('class="sidebar-user-row"')
    expect(componentSource).toContain("'sidebar-user-row-collapsed': sidebarCollapsed")
    expect(componentSource).toContain('data-test="sidebar-user-row"')
    expect(componentSource).toContain('class="sidebar-account-controls"')
    expect(componentSource).toContain('class="sidebar-account-more"')
    expect(componentSource).toContain('<AnnouncementBell v-if="!sidebarCollapsed" class="sidebar-account-announcement"')
    const button = componentSource.split('data-test="sidebar-account-trigger"')[1].split('</button>')[0]
    expect(button).toContain('v-if="avatarUrl"')
    expect(button).toContain(':size="20"')
    expect(button).toContain('<DefaultUserAvatar v-else size="xs" />')
    expect(componentSource).toContain('<DefaultUserAvatar v-else size="sm" />')
    expect(button).toContain('class="sidebar-account-trigger-copy truncate">{{ displayName }}')
    expect(button).not.toContain('user.email')
    expect(componentSource).toContain('--account-target: 44px;')
    expect(componentSource).toContain('--account-circle: 24px;')
    expect(componentSource).toContain('min-height: var(--account-target);')
  })

  it('adds a wallet shortcut to the account popover and routes to recharge', () => {
    expect(componentSource).toContain('data-test="sidebar-account-wallet"')
    expect(componentSource).toContain('v-if="flagPayment()"')
    expect(componentSource).toContain('to="/purchase"')
    expect(componentSource).toContain('<Icon name="creditCard" size="sm" />')
    expect(componentSource).toContain("{{ t('nav.wallet') }}")
    expect(zhCommonSource).toContain("wallet: '钱包'")
    expect(enCommonSource).toContain("wallet: 'Wallet'")
  })

  it('moves focus into the account popover and restores it after Escape', () => {
    expect(componentSource).toContain('aria-haspopup="dialog"')
    expect(componentSource).toContain('@click="toggleAccountMenu"')
    expect(componentSource).toContain('accountMenuPopoverRef.value?.focus({ preventScroll: true })')
    expect(componentSource).toContain('@keydown="handleAccountPopoverKeydown"')
    expect(componentSource).toContain('if (sidebarMenuSettingsOpen.value) closeSidebarSettings()')
    expect(componentSource).toContain('accountMenuTriggerRef.value?.focus({ preventScroll: true })')
  })

  it('opens sidebar navigation preferences inside the account popover instead of a drawer', () => {
    expect(componentSource).toContain('aria-controls="sidebar-navigation-settings"')
    expect(componentSource).toContain('@click="openSidebarSettings"')
    expect(componentSource).toContain('id="sidebar-navigation-settings"')
    expect(componentSource).toContain('class="sidebar-account-subpanel"')
    expect(componentSource).toContain(':show-toolbar="false"')
    expect(componentSource).not.toContain('<PDrawer')
    expect(componentSource).not.toContain('sidebar-items-dialog')
    expect(componentSource).not.toContain('side="right"')
  })

  it('does not expose the sidebar collapse control or balance-transfer page entry', () => {
    expect(componentSource).not.toContain('@click="toggleSidebar"')
    expect(componentSource).not.toContain("path: '/balance-transfer'")
  })

  it('keeps the site brand name visible beside the sidebar brand mark', () => {
    expect(componentSource).toContain('<PublicLogo class="h-full w-full object-contain" />')
    expect(componentSource).toContain('{{ siteName }}')
    expect(componentSource).toContain('class="sidebar-brand-title"')
    expect(componentSource).toContain('class="sidebar-version-badge" :version="siteVersion"')
  })
})

describe('AppSidebar mobile layering', () => {
  it('keeps the mobile drawer above the header and its backdrop below the drawer', () => {
    expect(componentSource).toContain('class="sidebar mobile-sidebar-layer"')
    expect(componentSource).toContain('class="mobile-sidebar-overlay fixed inset-0 z-50 bg-black/50 lg:hidden"')
    expect(componentSource).toContain('mobile-sidebar-layer')
    expect(componentSource).toContain('.mobile-sidebar-layer')
  })

  it('keeps the drawer content independently scrollable on touch screens', () => {
    expect(componentSource).toContain('height: 100dvh;')
    expect(componentSource).toContain('overflow-y: auto;')
    expect(componentSource).toContain('touch-action: pan-y;')
    expect(componentSource).toContain('-webkit-overflow-scrolling: touch;')
  })
})

describe('AppSidebar collapse motion', () => {
  it('does not transition every link property while the active image studio item collapses', () => {
    const sidebarLinkBlockMatch = styleSource.match(/\.sidebar-link\s*\{[\s\S]*?\n {2}\}/)

    expect(sidebarLinkBlockMatch).not.toBeNull()
    expect(sidebarLinkBlockMatch?.[0]).not.toContain('transition-all')
    expect(sidebarLinkBlockMatch?.[0]).toContain('transition-property:')
  })
})

describe('AppSidebar image studio entry', () => {
  it('uses the shared image studio feature flag', () => {
    expect(componentSource).not.toContain('imageStudioAPI')
    expect(componentSource).not.toContain('refreshImageStudioFlag')
    expect(componentSource).toContain('const flagImageStudio = makeSidebarFlag(FeatureFlags.imageStudio)')
    expect(componentSource).toMatch(
      /\{ path: '\/images', label: t\('nav\.imageStudio'\), icon: SparklesIcon, section: 'workspace', hideInSimpleMode: true, featureFlag: flagImageStudio \}/,
    )
  })
})

describe('AppSidebar global user ordering', () => {
  it('exposes the model plaza as an orderable user entry and applies the public order', () => {
    expect(componentSource).toContain("import { orderSidebarItems } from '@/utils/sidebar-order'")
    expect(componentSource).toContain("{ path: '/model-plaza', label: t('nav.modelPlaza')")
    expect(componentSource).toContain('orderSidebarItems(')
    expect(componentSource).toContain('user_sidebar_order')
  })
})

describe('AppSidebar admin entries', () => {
  it('exposes the admin workbench entry from the admin sidebar', () => {
    expect(componentSource).toMatch(
      /\{ path: '\/admin\/workbench', label: t\('nav\.adminWorkbench'\), icon: [A-Za-z]+Icon \}/,
    )
  })

  it('keeps the check-in management route visible from the admin sidebar', () => {
    expect(componentSource).toMatch(
      /\{ path: '\/admin\/checkins', label: t\('nav\.checkins'\), icon: [A-Za-z]+Icon, hideInSimpleMode: true \}/,
    )
  })

  it('does not expose the legacy manager page beside the workbench', () => {
    const buildSelfNav = componentSource.match(/function buildSelfNavItems[\s\S]*?return items\n}/)?.[0] ?? ''
    const adminNav = componentSource.match(/const adminNavItems = computed[\s\S]*?return finalizeNav\(baseItems\)\n}/)?.[0] ?? ''

    expect(buildSelfNav).not.toContain("path: '/manager'")
    expect(adminNav).not.toContain("path: '/manager'")
  })

  it('distinguishes management destinations from the matching personal pages', () => {
    expect(componentSource).toContain("path: '/admin/usage', label: t('nav.adminUsage')")
    expect(componentSource).toContain("path: '/admin/lottery', label: t('nav.lotteryManagement')")
    expect(componentSource).toContain("path: '/admin/affiliates',\n      label: t('nav.affiliateManagement')")
    expect(componentSource).toContain("path: '/admin/orders', label: t('nav.orderList')")

    expect(zhCommonSource).toContain("adminUsage: '全站用量'")
    expect(zhCommonSource).toContain("lotteryManagement: '抽奖管理'")
    expect(zhCommonSource).toContain("affiliateManagement: '邀请管理'")
    expect(zhCommonSource).toContain("orderList: '订单列表'")
    expect(enCommonSource).toContain("adminUsage: 'Global Usage'")
    expect(enCommonSource).toContain("lotteryManagement: 'Lottery Management'")
    expect(enCommonSource).toContain("affiliateManagement: 'Affiliate Management'")
    expect(enCommonSource).toContain("orderList: 'Order List'")
  })
})

describe('AppSidebar sub-admin entries', () => {
  it('uses admin workbench access instead of full admin access for the regular view', () => {
    expect(componentSource).toContain('v-else-if="canShowUserNavigation"')
    expect(componentSource).toContain('computed(() => !appStore.backendModeEnabled || authStore.canAccessAdminWorkbench)')
    expect(componentSource).toContain('to="/home"')
  })

  it('keeps the workbench entry out of the full-admin personal menu', () => {
    const buildSelfNav = componentSource.match(/function buildSelfNavItems[\s\S]*?return items\n}/)?.[0] ?? ''

    expect(buildSelfNav).toContain('authStore.isSubAdmin')
    expect(buildSelfNav).toContain('appStore.backendModeEnabled && authStore.isSubAdmin')
    expect(buildSelfNav).toContain('if (authStore.isSubAdmin)')
    expect(buildSelfNav).not.toContain('appStore.backendModeEnabled && canAccessAdminWorkbench.value')
    expect(buildSelfNav).not.toContain('if (canAccessAdminWorkbench.value)')
  })
})

describe('AppSidebar custom menu external links', () => {
  it('renders selected custom menus as safe new-tab links', () => {
    expect(componentSource).toContain('item.externalUrl')
    expect(componentSource).toContain('target="_blank"')
    expect(componentSource).toContain('rel="noopener noreferrer"')
    expect(componentSource).toContain('resolveCustomMenuNavigation')
  })
})

describe('AppSidebar subscription feature flag', () => {
  it('gates the My Subscriptions entry behind the subscription public-settings flag', () => {
    expect(componentSource).toContain('const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)')
    expect(componentSource).toMatch(/path: '\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('also hides the admin Subscription Management entry on recharge-only sites', () => {
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('keeps top-up and redeem together and gates orders behind payment', () => {
    expect(componentSource).toMatch(/path: '\/purchase'[^\n]*label: t\('payment\.title'\)/)
    expect(componentSource).toMatch(/path: '\/orders'[^\n]*label: t\('nav\.myOrders'\)/)
    expect(componentSource).not.toMatch(/path: '\/redeem'[^\n]*label: t\('nav\.redeem'\)/)
    expect(zhCommonSource).toContain('sidebarGroups: {')
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, section: 'account', featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})
