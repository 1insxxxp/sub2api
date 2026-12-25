import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')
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
    expect(styleSource).toContain('.sidebar-nav-shell')
    expect(styleSource).toContain('.sidebar-footer-shell')
  })

  it('keeps theme controls in the header without a sidebar palette picker', () => {
    expect(componentSource).not.toContain('PThemePicker')
    expect(componentSource).not.toContain('usePassionPreferences')
    expect(componentSource).not.toContain('@click="toggleTheme"')
  })

  it('offers keyboard-accessible navigation search without replacing route permissions', () => {
    expect(componentSource).toContain('data-test="sidebar-navigation-search"')
    expect(componentSource).toContain('handleNavigationSearchShortcut')
    expect(componentSource).toContain("filterSidebarNavigationEntries(adminNavItems.value, navigationSearchQuery.value)")
    expect(componentSource).toContain('v-for="item in filteredSidebarMenuItems"')
    expect(componentSource).toContain('v-for="item in filteredPersonalSidebarMenuItems"')
    expect(componentSource).toContain('role="status"')
    expect(componentSource).toContain("window.removeEventListener('keydown', handleNavigationSearchShortcut)")
  })

  it('keeps regular user navigation under the account section heading', () => {
    expect(componentSource).toContain('class="sidebar-section-title user-sidebar-section-title"')
    expect(componentSource).toContain("{{ t('nav.myAccount') }}")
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

  it('keeps the sidebar account identity compact and uses shared circular action controls', () => {
    expect(componentSource).toContain('class="sidebar-user-row"')
    expect(componentSource).toContain("'sidebar-user-row-collapsed': sidebarCollapsed")
    expect(componentSource).toContain('data-test="sidebar-user-row"')
    expect(componentSource).toContain('class="sidebar-account-controls"')
    expect(componentSource).toContain('class="sidebar-account-more"')
    expect(componentSource).toContain('<AnnouncementBell v-if="!sidebarCollapsed" class="sidebar-account-announcement" />')
    expect(componentSource).toContain('{{ displayName }}')
    expect(componentSource).not.toMatch(/class="sidebar-account-trigger-copy"[\s\S]*?user\.email/)
    expect(componentSource).toContain('min-height: 2.5rem;')
    expect(componentSource).toContain('@media (max-width: 1023px)')
    expect(componentSource).toContain('width: 2rem;')
    expect(componentSource).toContain('width: 1.25rem;')
    expect(componentSource).toContain('border-radius: 9999px;')
  })

  it('moves focus into the account popover and restores it after Escape', () => {
    expect(componentSource).toContain('aria-haspopup="dialog"')
    expect(componentSource).toContain('@click="toggleAccountMenu"')
    expect(componentSource).toContain('accountMenuPopoverRef.value?.focus({ preventScroll: true })')
    expect(componentSource).toContain('@keydown.esc.stop.prevent="closeAccountMenuAndRestoreFocus"')
    expect(componentSource).toContain('accountMenuTriggerRef.value?.focus({ preventScroll: true })')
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
      /\{ path: '\/images', label: t\('nav\.imageStudio'\), icon: SparklesIcon, hideInSimpleMode: true, featureFlag: flagImageStudio \}/,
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
    expect(componentSource).toContain("v-else-if=\"!appStore.backendModeEnabled || authStore.canAccessAdminWorkbench\"")
    expect(componentSource).toContain('const canAccessAdminWorkbench = computed(() => authStore.canAccessAdminWorkbench)')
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

  it('derives the purchase entry label from the site billing mode', () => {
    expect(componentSource).toContain("import { resolveSiteBillingMode } from '@/utils/siteBillingMode'")
    expect(componentSource).toMatch(/case 'recharge_only':\s*return t\('nav\.recharge'\)/)
    expect(componentSource).toMatch(/case 'subscription_only':\s*return t\('nav\.subscribe'\)/)
    expect(componentSource).toMatch(/path: '\/purchase'[^\n]*label: purchaseNavLabel\.value/)
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})
