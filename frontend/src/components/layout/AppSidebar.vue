<template>
  <aside
    id="app-sidebar"
    ref="sidebarRef"
    class="sidebar mobile-sidebar-layer"
    :inert="(isMobileViewport && !mobileOpen) || undefined"
    :role="mobileDrawerOpen ? 'dialog' : undefined"
    :aria-modal="mobileDrawerOpen || undefined"
    :aria-label="siteName"
    tabindex="-1"
    @keydown="handleDrawerKeydown"
    :class="[
      sidebarCollapsed ? 'w-16' : 'w-64',
      { '-translate-x-full lg:translate-x-0': !mobileOpen, 'sidebar-menu-visible': accountMenuOpen && mobileOpen }
    ]"
  >
    <!-- Logo/Brand -->
    <div class="sidebar-header" :class="{ 'sidebar-header-collapsed': sidebarCollapsed }">
      <router-link
        to="/home"
        class="sidebar-logo flex items-center justify-center overflow-hidden transition-opacity hover:opacity-80"
        :aria-label="siteName || t('nav.home')"
        @click="handleMenuItemClick('/home')"
      >
        <PublicLogo class="h-full w-full object-contain" />
      </router-link>
      <div class="sidebar-brand" :class="{ 'sidebar-brand-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">
        <span class="sidebar-brand-title">{{ siteName }}</span>
        <VersionBadge class="sidebar-version-badge" :version="siteVersion" />
      </div>
    </div>

    <SidebarSearch
      v-if="!isMobileViewport && !sidebarCollapsed && searchSections.length"
      :sections="searchSections"
      @navigate="handleMenuItemClick"
    />

    <SidebarSections v-if="sections?.title.value && !isUserSettingsRoute"
      :available="!sidebarCollapsed && !isMobileViewport" />

    <!-- Navigation -->
    <nav v-show="!sections?.target.value || isUserSettingsRoute" ref="sidebarNavRef" class="sidebar-nav scrollbar-hide sidebar-nav-shell">
      <!-- Admin View: Admin menu first, then personal menu -->
      <template v-if="isAdmin">
        <!-- Admin Section -->
        <div class="sidebar-section">
          <template v-for="item in adminNavItems" :key="item.path">
            <!-- Collapsible group (has children) -->
            <template v-if="item.children?.length">
              <button
                type="button"
                class="sidebar-link mb-1 w-full"
                :class="{
                  'sidebar-link-active': isGroupActive(item) && !isGroupExpanded(item),
                  'sidebar-link-collapsed': sidebarCollapsed
                }"
                :title="sidebarCollapsed ? item.label : undefined"
                @click="handleGroupClick(item)"
              >
                <component :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span
                  class="sidebar-label sidebar-label-flex"
                  :class="{ 'sidebar-label-collapsed': sidebarCollapsed }"
                  :aria-hidden="sidebarCollapsed ? 'true' : 'false'"
                >
                  <span class="min-w-0 truncate">{{ item.label }}</span>
                  <ChevronDownIcon
                    class="h-4 w-4 flex-shrink-0 transition-transform duration-200"
                    :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                  />
                </span>
              </button>
              <!-- Children -->
              <div v-if="!sidebarCollapsed && isGroupExpanded(item)" class="mb-1 ml-4 border-l border-gray-200 pl-2 dark:border-dark-600">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="sidebar-link mb-0.5 py-1.5 text-sm"
                  :class="{ 'sidebar-link-active': route.path === child.path }"
                  @click="handleMenuItemClick(child.path)"
                >
                  <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
                  <span>{{ child.label }}</span>
                </router-link>
              </div>
            </template>
            <!-- Normal item (no children) -->
            <template v-else>
              <a
                v-if="item.externalUrl"
                :href="item.externalUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </a>
              <router-link
                v-else
                :to="item.path"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                :id="
                  item.path === '/admin/accounts'
                    ? 'sidebar-channel-manage'
                    : item.path === '/admin/groups'
                      ? 'sidebar-group-manage'
                      : item.path === '/admin/redeem'
                        ? 'sidebar-wallet'
                        : undefined
                "
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </router-link>
            </template>
          </template>
        </div>

        <!-- Personal Section for Admin (hidden in simple mode) -->
        <div v-if="!authStore.isSimpleMode" class="sidebar-section">
          <template v-for="section in personalSidebarSections" :key="section.key">
            <div class="sidebar-section-title" :class="{ 'sidebar-section-title-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">
              <span class="sidebar-section-title-text" :class="{ 'sidebar-section-title-text-collapsed': sidebarCollapsed }">{{ section.label }}</span>
            </div>
            <template v-for="item in section.items" :key="item.path">
              <a
                v-if="item.externalUrl"
                :href="item.externalUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </a>
              <router-link
                v-else
                :to="item.path"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : undefined"
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </router-link>
            </template>
          </template>
        </div>
      </template>

      <!-- Regular User View -->
      <template v-else-if="canShowUserNavigation">
        <div class="sidebar-section">
          <template v-for="section in sidebarSections" :key="section.key">
            <div class="sidebar-section-title" :class="{ 'sidebar-section-title-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">
              <span class="sidebar-section-title-text" :class="{ 'sidebar-section-title-text-collapsed': sidebarCollapsed }">{{ section.label }}</span>
            </div>
            <template v-for="item in section.items" :key="item.path">
              <a
                v-if="item.externalUrl"
                :href="item.externalUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </a>
              <router-link
                v-else
                :to="item.path"
                class="sidebar-link mb-1"
                :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
                :title="sidebarCollapsed ? item.label : undefined"
                :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : undefined"
                @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ item.label }}</span>
              </router-link>
            </template>
          </template>
        </div>
      </template>

    </nav>

    <!-- Bottom Section -->
    <div class="sidebar-footer-shell mt-auto">
      <div v-if="user" ref="accountMenuRef" class="sidebar-account-menu" :class="{ 'sidebar-account-menu-collapsed': sidebarCollapsed }"
        @focusout="handleAccountFocusOut">
        <transition name="sidebar-account-popover">
          <div
            v-if="accountMenuOpen"
            id="sidebar-account-dialog"
            ref="accountMenuPopoverRef"
            class="sidebar-account-popover"
            role="dialog"
            aria-modal="false"
            :aria-label="t('common.userMenu')"
            tabindex="-1"
            @keydown="handleAccountPopoverKeydown"
          >
            <router-link
              to="/settings"
              class="sidebar-account-identity"
              :title="t('nav.profile')"
              @click="closeAccountMenu"
            >
              <span class="min-w-0 flex-1">
                <span class="flex items-baseline gap-2">
                  <span class="sidebar-account-identity-name truncate">{{ displayName }}</span>
                  <span class="sidebar-account-identity-role">{{ t('admin.users.roles.' + user.role) }}</span>
                </span>
                <span class="sidebar-account-identity-email block truncate">{{ user.email }}</span>
              </span>
              <span class="sr-only">{{ t('nav.profile') }}</span>
              <Icon name="cog" size="sm" />
            </router-link>

            <div class="sidebar-account-actions">
              <router-link to="/keys" class="sidebar-account-item" @click="closeAccountMenu">
                <span>{{ t('nav.apiKeys') }}</span>
                <Icon name="key" size="sm" />
              </router-link>
              <router-link
                v-if="flagPayment()"
                to="/purchase"
                class="sidebar-account-item"
                data-test="sidebar-account-wallet"
                @click="closeAccountMenu"
              >
                <span>{{ t('nav.wallet') }}</span>
                <Icon name="creditCard" size="sm" />
              </router-link>
              <button
                ref="settingsTrigger"
                type="button"
                class="sidebar-account-item w-full"
                aria-haspopup="dialog"
                aria-controls="sidebar-navigation-settings"
                :aria-expanded="sidebarMenuSettingsOpen"
                @click="openSidebarSettings"
                @keydown.right.prevent="openSidebarSettings"
              >
                <span>{{ t('nav.sidebarSettings') }}</span>
                <Icon name="chevronRight" size="sm" />
              </button>
              <a
                v-if="docUrl"
                :href="docUrl"
                class="sidebar-account-item"
                target="_blank"
                rel="noopener noreferrer"
                @click="closeAccountMenu"
              >
                <span>{{ t('nav.docs') }}</span>
                <Icon name="book" size="sm" />
              </a>
              <router-link v-if="onlineSupportEnabled" to="/support" class="sidebar-account-item" @click="closeAccountMenu">
                <span>{{ t('common.contactSupport') }}</span>
                <Icon name="chat" size="sm" />
              </router-link>
              <div v-if="contactInfo" class="sidebar-account-contact">
                {{ contactInfo }}
              </div>
              <button v-if="showOnboardingButton" type="button" class="sidebar-account-item w-full" @click="handleReplayGuide">
                <span>{{ $t('onboarding.restartTour') }}</span>
                <Icon name="questionCircle" size="sm" />
              </button>
            </div>

            <div class="sidebar-account-signout">
              <button type="button" class="sidebar-account-item w-full" @click="handleLogout">
                <span>{{ t('nav.logout') }}</span>
                <Icon name="login" size="sm" />
              </button>
            </div>
          </div>
        </transition>

        <transition name="sidebar-account-subpanel">
          <div
            v-if="accountMenuOpen && sidebarMenuSettingsOpen"
            id="sidebar-navigation-settings"
            class="sidebar-account-subpanel"
            role="dialog"
            aria-modal="false"
            :aria-label="t('nav.sidebarSettings')"
            tabindex="-1"
            @keydown="handleAccountPopoverKeydown"
          >
            <header class="sidebar-account-subpanel-header">
              <button
                type="button"
                class="sidebar-account-subpanel-back"
                :aria-label="t('common.back')"
                @click="closeSidebarSettings"
              >
                <Icon name="chevronLeft" size="sm" aria-hidden="true" />
                <span>{{ t('common.back') }}</span>
              </button>
              <span class="sidebar-account-subpanel-title">{{ t('nav.sidebarSettings') }}</span>
              <div class="sidebar-account-subpanel-actions">
                <button type="button" class="sidebar-account-subpanel-reset" @click="resetSidebarPreferences">
                  {{ t('nav.sidebarSettingsReset') }}
                </button>
                <button
                  type="button"
                  class="sidebar-account-subpanel-close"
                  :aria-label="t('common.close')"
                  @click="closeAccountMenuAndRestoreFocus"
                >
                  <Icon name="x" size="sm" aria-hidden="true" />
                </button>
              </div>
            </header>
            <SidebarItemsPanel
              :items="sidebarOptions"
              :show-toolbar="false"
              @visibility="setSidebarItemVisibility"
              @reset="resetSidebarPreferences"
            />
          </div>
        </transition>

        <div
          class="sidebar-user-row"
          :class="{ 'sidebar-user-row-collapsed': sidebarCollapsed }"
          data-test="sidebar-user-row"
        >
          <div class="sidebar-account-controls">
            <button
              type="button"
              ref="accountMenuTriggerRef"
              data-test="sidebar-account-trigger"
              class="sidebar-account-trigger"
              :class="{ 'sidebar-account-trigger-collapsed': sidebarCollapsed, 'sidebar-account-trigger-open': accountMenuOpen }"
              :aria-label="`${t('common.userMenu')} ${displayName}`"
              :title="displayName"
              :aria-expanded="accountMenuOpen"
              aria-haspopup="dialog"
              @click="toggleAccountMenu"
              @keyup.tab="closeAccountMenu"
            >
              <PAvatar v-if="avatarUrl" :src="avatarUrl" :name="displayName" :size="20" />
              <DefaultUserAvatar v-else size="xs" />
              <span v-if="!sidebarCollapsed" class="sidebar-account-trigger-copy truncate">{{ displayName }}</span>
              <span v-if="!sidebarCollapsed" class="sidebar-account-more" aria-hidden="true">
                <Icon name="more" size="sm" />
              </span>
            </button>
            <AnnouncementBell v-if="!sidebarCollapsed" class="sidebar-account-announcement" @click="closeAccountMenu" />
          </div>
        </div>
      </div>

    </div>
  </aside>

  <!-- Mobile Overlay -->
  <transition name="fade">
    <div
      v-if="mobileOpen"
      class="mobile-sidebar-overlay fixed inset-0 z-50 bg-black/50 lg:hidden"
      @click="closeMobile"
      @touchmove.prevent
    ></div>
  </transition>
</template>

<script setup lang="ts">
import { computed, h, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import VersionBadge from '@/components/common/VersionBadge.vue'
import DefaultUserAvatar from '@/components/common/DefaultUserAvatar.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import { PAvatar } from '@/components/passion'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { sanitizeUrl } from '@/utils/url'
import PublicLogo from './PublicLogo.vue'
import { onlineSupportEnabled } from '@/components/support/onlineSupport'
import SidebarSearch from './SidebarSearch.vue'
import SidebarSections from './SidebarSections.vue'
import SidebarItemsPanel from './SidebarItemsPanel.vue'
import { workspaceSectionsKey } from '@/composables/useWorkspaceSections'
import { resolveCustomMenuNavigation } from '@/utils/custom-menu-navigation'
import { orderSidebarItems } from '@/utils/sidebar-order'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import type { CustomMenuItem } from '@/types'

interface NavItem {
  path: string
  externalUrl?: string
  label: string
  icon: unknown
  iconSvg?: string
  section?: SidebarSectionKey
  hideInSimpleMode?: boolean
  children?: NavItem[]
  /**
   * When true, the parent item only toggles the expand/collapse state and
   * does NOT navigate to its `path`. The `path` is purely a stable key.
   */
  expandOnly?: boolean
  /**
   * 可选的功能开关 getter。返回 false 时菜单项被隐藏；返回 undefined/true 时显示。
   * 宽容策略（undefined → 显示）避免 public settings 未加载完成时菜单闪烁消失。
   * Getter 里访问的 reactive 来源（store / composable）会被 computed 自动追踪，
   * 开关切换时菜单自动更新。
   */
  featureFlag?: () => boolean | undefined
}

type SidebarSectionKey = 'workspace' | 'models' | 'billing' | 'account'

interface SidebarSection {
  key: SidebarSectionKey
  label: string
  items: NavItem[]
}

// applyFeatureFlags 递归过滤掉 featureFlag() === false 的节点（含子节点）。
// 使用 `!== false` 宽容语义：undefined（设置未加载）或 true 都视为显示。
function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      out.push({ ...item, children: applyFeatureFlags(item.children) })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t } = useI18n()

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const mobileOpen = computed(() => appStore.mobileOpen)
const isMobileViewport = useMediaQuery('(max-width: 1023px)')
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed && !isMobileViewport.value)
const mobileDrawerOpen = computed(() => isMobileViewport.value && mobileOpen.value)
const sidebarRef = ref<HTMLElement | null>(null)
let drawerTrigger: HTMLElement | null = null
const isAdmin = computed(() => authStore.isAdmin)
const sidebarNavRef = ref<HTMLElement | null>(null)
const sections = inject(workspaceSectionsKey, null)
const isUserSettingsRoute = computed(() => route.name === 'Settings')
const sidebarMenuSettingsOpen = ref(false)
const settingsTrigger = ref<HTMLButtonElement | null>(null)
const accountMenuOpen = ref(false)
const accountMenuRef = ref<HTMLElement | null>(null)
const accountMenuPopoverRef = ref<HTMLElement | null>(null)
const accountMenuTriggerRef = ref<HTMLButtonElement | null>(null)
const sidebarVisibility = ref<Record<string, boolean>>({})
const sidebarVisibilityKey = computed(() => `passion-sidebar-visibility:${authStore.user?.id ?? 'guest'}`)
const fixedSidebarPaths = new Set(['/dashboard', '/checkin', '/keys', '/settings'])

// Per-group expand/collapse overrides. A group with no entry follows the
// automatic behavior (expanded while the active route is one of its children);
// a chevron click records the user's choice, which wins over the automatic
// state so an active group can still be collapsed manually.
const groupExpandOverrides = ref<Map<string, boolean>>(new Map())

// Site settings from appStore (cached, no flicker)
const siteName = computed(() => appStore.siteName)
const siteVersion = computed(() => appStore.siteVersion)
const user = computed(() => authStore.user)
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const displayName = computed(() => user.value?.username?.trim() || user.value?.email?.split('@')[0] || '')
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const showOnboardingButton = computed(() => !authStore.isSimpleMode && user.value?.role === 'admin')

async function toggleAccountMenu() {
  if (accountMenuOpen.value) {
    closeAccountMenu()
    return
  }
  accountMenuOpen.value = true
  await nextTick()
  accountMenuPopoverRef.value?.focus({ preventScroll: true })
}

function closeAccountMenu(): void {
  sidebarMenuSettingsOpen.value = false
  accountMenuOpen.value = false
}

function openSidebarSettings(): void {
  sidebarMenuSettingsOpen.value = true
  void nextTick(() => {
    const firstFocusable = accountMenuRef.value?.querySelector<HTMLElement>('#sidebar-navigation-settings button')
    firstFocusable?.focus({ preventScroll: true })
  })
}

function closeSidebarSettings(): void {
  sidebarMenuSettingsOpen.value = false
  void nextTick(() => requestAnimationFrame(() => settingsTrigger.value?.focus({ preventScroll: true })))
}

function handleAccountPopoverKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    if (sidebarMenuSettingsOpen.value) closeSidebarSettings()
    else closeAccountMenuAndRestoreFocus()
    return
  }
  if (event.key === 'ArrowLeft' && sidebarMenuSettingsOpen.value) {
    event.preventDefault()
    closeSidebarSettings()
  }
}

function closeAccountMenuAndRestoreFocus(): void {
  closeAccountMenu()
  void nextTick(() => accountMenuTriggerRef.value?.focus({ preventScroll: true }))
}

async function handleLogout() {
  closeAccountMenu()
  try {
    await authStore.logout()
  } catch (error) {
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeAccountMenu()
  onboardingStore.replay()
}

function handleAccountMenuOutsideClick(event: MouseEvent) {
  if (accountMenuRef.value && !accountMenuRef.value.contains(event.target as Node)) {
    closeAccountMenu()
  }
}

function handleAccountFocusOut(event: FocusEvent) {
  if (!(event.relatedTarget instanceof Node)) return
  if (!accountMenuRef.value?.contains(event.relatedTarget)) closeAccountMenu()
}

// SVG Icon Components
const ModelRankingIcon = { render: () => h(Icon, { name: 'trophy' }) }
const ModelStatusIcon = { render: () => h(Icon, { name: 'cloud' }) }
const AdminDashboardIcon = { render: () => h(Icon, { name: 'home' }) }
const AdminWorkbenchIcon = { render: () => h(Icon, { name: 'cpu' }) }
const AdminUsersIcon = { render: () => h(Icon, { name: 'userCircle' }) }
const AdminChannelsIcon = { render: () => h(Icon, { name: 'database' }) }
const AdminSubscriptionsIcon = { render: () => h(Icon, { name: 'sync' }) }
const OpsIcon = { render: () => h(Icon, { name: 'terminal' }) }
const SecurityAuditIcon = { render: () => h(Icon, { name: 'lock' }) }
const AdminRedeemIcon = { render: () => h(Icon, { name: 'inbox' }) }
const CheckinsAdminIcon = { render: () => h(Icon, { name: 'clipboard' }) }
const LotteryAdminIcon = { render: () => h(Icon, { name: 'fire' }) }
const AffiliateAdminIcon = { render: () => h(Icon, { name: 'link' }) }
const OrderManagementIcon = { render: () => h(Icon, { name: 'calculator' }) }
const AdminUsageIcon = { render: () => h(Icon, { name: 'dollar' }) }
const AuditLogsIcon = { render: () => h(Icon, { name: 'document' }) }
const AdminSettingsIcon = { render: () => h(Icon, { name: 'sliders' }) }
const ModerationIcon = { render: () => h(Icon, { name: 'ban' }) }
const PromptAuditIcon = { render: () => h(Icon, { name: 'brain' }) }
const AffiliateInviteIcon = { render: () => h(Icon, { name: 'userPlus' }) }
const AffiliateSummaryIcon = { render: () => h(Icon, { name: 'trendingUp' }) }
const AffiliateRebateIcon = { render: () => h(Icon, { name: 'coins' }) }
const AffiliateTransferIcon = { render: () => h(Icon, { name: 'swap' }) }
const PaymentDashboardIcon = { render: () => h(Icon, { name: 'chart' }) }
const PaymentPlansIcon = { render: () => h(Icon, { name: 'badge' }) }

const DashboardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3.75 6A2.25 2.25 0 016 3.75h2.25A2.25 2.25 0 0110.5 6v2.25a2.25 2.25 0 01-2.25 2.25H6a2.25 2.25 0 01-2.25-2.25V6zM3.75 15.75A2.25 2.25 0 016 13.5h2.25a2.25 2.25 0 012.25 2.25V18a2.25 2.25 0 01-2.25 2.25H6A2.25 2.25 0 013.75 18v-2.25zM13.5 6a2.25 2.25 0 012.25-2.25H18A2.25 2.25 0 0120.25 6v2.25A2.25 2.25 0 0118 10.5h-2.25a2.25 2.25 0 01-2.25-2.25V6zM13.5 15.75a2.25 2.25 0 012.25-2.25H18a2.25 2.25 0 012.25 2.25V18A2.25 2.25 0 0118 20.25h-2.25A2.25 2.25 0 0113.5 18v-2.25z'
        })
      ]
    )
}

const CheckinCalendarIcon = {
  render: () => h(Icon, { name: 'calendar' }),
}

const KeyIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z'
        })
      ]
    )
}

const BatchImageIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.827 6.175A2.31 2.31 0 015.186 7.23c-.38.054-.757.112-1.134.175C2.999 7.58 2.25 8.507 2.25 9.574V18a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9.574c0-1.067-.75-1.994-1.802-2.169a47.865 47.865 0 00-1.134-.175 2.31 2.31 0 01-1.64-1.055l-.822-1.316a2.25 2.25 0 00-1.906-1.059H9.554a2.25 2.25 0 00-1.906 1.059l-.821 1.316z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M16.5 12.75a4.5 4.5 0 11-9 0 4.5 4.5 0 019 0zM18.75 10.5h.008v.008h-.008V10.5z'
        })
      ]
    )
}

const SparklesIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.813 15.904 9 18.75l-.813-2.846a4.5 4.5 0 00-3.091-3.091L2.25 12l2.846-.813a4.5 4.5 0 003.091-3.091L9 5.25l.813 2.846a4.5 4.5 0 003.091 3.091L15.75 12l-2.846.813a4.5 4.5 0 00-3.091 3.091zM18.259 8.715 18 9.75l-.259-1.035a3.375 3.375 0 00-2.456-2.456L14.25 6l1.035-.259a3.375 3.375 0 002.456-2.456L18 2.25l.259 1.035a3.375 3.375 0 002.456 2.456L21.75 6l-1.035.259a3.375 3.375 0 00-2.456 2.456zM16.894 20.567 16.5 21.75l-.394-1.183a2.25 2.25 0 00-1.423-1.423L13.5 18.75l1.183-.394a2.25 2.25 0 001.423-1.423l.394-1.183.394 1.183a2.25 2.25 0 001.423 1.423l1.183.394-1.183.394a2.25 2.25 0 00-1.423 1.423z'
        })
      ]
    )
}

const ChartIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z'
        })
      ]
    )
}

const GiftIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M21 11.25v8.25a1.5 1.5 0 01-1.5 1.5H5.25a1.5 1.5 0 01-1.5-1.5v-8.25M12 4.875A2.625 2.625 0 109.375 7.5H12m0-2.625V7.5m0-2.625A2.625 2.625 0 1114.625 7.5H12m0 0V21m-8.625-9.75h18c.621 0 1.125-.504 1.125-1.125v-1.5c0-.621-.504-1.125-1.125-1.125h-18c-.621 0-1.125.504-1.125 1.125v1.5c0 .621.504 1.125 1.125 1.125z'
        })
      ]
    )
}

const UsersIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z'
        })
      ]
    )
}

const FolderIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z'
        })
      ]
    )
}

const ChannelIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0l4.179 2.25L12 17.25 2.25 12m15.321-2.25l4.179 2.25L12 17.25l-9.75-5.25'
        })
      ]
    )
}

const CreditCardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 8.25h19.5M2.25 9h19.5m-16.5 5.25h6m-6 2.25h3m-3.75 3h15a2.25 2.25 0 002.25-2.25V6.75A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25v10.5A2.25 2.25 0 004.5 19.5z'
        })
      ]
    )
}

const RechargeSubscriptionIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'currentColor', viewBox: '0 0 1024 1024' },
      [
        h('path', {
          d: 'M512 992C247.3 992 32 776.7 32 512S247.3 32 512 32s480 215.3 480 480c0 84.4-22.2 167.4-64.2 240-8.9 15.3-28.4 20.6-43.7 11.7-15.3-8.8-20.5-28.4-11.7-43.7 36.4-62.9 55.6-134.8 55.6-208 0-229.4-186.6-416-416-416S96 282.6 96 512s186.6 416 416 416c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M640 512H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32zM640 640H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4l-128-128c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c12.5 12.5 12.5 32.8 0 45.3-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4-12.5-12.5-12.5-32.8 0-45.3l128-128c12.5-12.5 32.8-12.5 45.3 0s12.5 32.8 0 45.3l-128 128c-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 736c-17.7 0-32-14.3-32-32V448c0-17.7 14.3-32 32-32s32 14.3 32 32v256c0 17.7-14.3 32-32 32zM896 992H512c-17.7 0-32-14.3-32-32s14.3-32 32-32h306.8l-73.4-73.4c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c9.2 9.2 11.9 22.9 6.9 34.9S908.9 992 896 992z'
        })
      ]
    )
}

const GlobeIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918m15.686 0A8.959 8.959 0 0121 12c0 .778-.099 1.533-.284 2.253m0 0A17.919 17.919 0 0112 16.5c-3.162 0-6.133-.815-8.716-2.247m0 0A9.015 9.015 0 013 12c0-1.605.42-3.113 1.157-4.418'
        })
      ]
    )
}

const ServerIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z'
        })
      ]
    )
}

const PluginIcon = {
  render: () => h(Icon, { name: 'cube' })
}

const ModelPlazaIcon = {
  render: () => h(Icon, { name: 'layers' })
}

const MCPIcon = {
  render: () => h(Icon, { name: 'mcp' })
}

const BellIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M14.857 17.082a23.848 23.848 0 005.454-1.31A8.967 8.967 0 0118 9.75V9a6 6 0 10-12 0v.75a8.967 8.967 0 01-2.312 6.022c1.733.64 3.56 1.085 5.455 1.31m5.714 0a24.255 24.255 0 01-5.714 0m5.714 0a3 3 0 11-5.714 0'
        })
      ]
    )
}

const CogIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 12a3 3 0 11-6 0 3 3 0 016 0z'
        })
      ]
    )
}

const OrderIcon = {
  render: () => h(Icon, { name: 'receipt' })
}

const SignalIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.348 14.651a3.75 3.75 0 010-5.303m5.304 0a3.75 3.75 0 010 5.303m-7.425 2.122a6.75 6.75 0 010-9.546m9.546 0a6.75 6.75 0 010 9.546M5.106 18.894c-3.808-3.807-3.808-9.98 0-13.788m13.788 0c3.808 3.807 3.808 9.98 0 13.788M12 12h.008v.008H12V12zm.375 0a.375.375 0 11-.75 0 .375.375 0 01.75 0z'
        })
      ]
    )
}

const ChannelMonitorIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('rect', {
          x: '3.75',
          y: '4.5',
          width: '16.5',
          height: '15',
          rx: '2.25',
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.75 12h2.25l1.5-3 2.25 6 1.5-3h3.75'
        })
      ]
    )
}

const CustomLinkIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M13.19 8.688a4.5 4.5 0 011.242 7.244l-4.5 4.5a4.5 4.5 0 01-6.364-6.364l1.757-1.757m13.35-.622l1.757-1.757a4.5 4.5 0 00-6.364-6.364l-4.5 4.5a4.5 4.5 0 001.242 7.244'
        })
      ]
    )
}

const ShieldIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z'
        })
      ]
    )
}

const PriceTagIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.568 3H5.25A2.25 2.25 0 003 5.25v4.318c0 .597.237 1.17.659 1.591l9.581 9.581c.699.699 1.78.872 2.607.33a18.095 18.095 0 005.223-5.223c.542-.827.369-1.908-.33-2.607L11.16 3.66A2.25 2.25 0 009.568 3z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6 6h.008v.008H6V6z'
        })
      ]
    )
}

const PromoCodesIcon = { render: () => h(Icon, { name: 'percent' }) }
const AdminOrdersIcon = { render: () => h(Icon, { name: 'listChecks' }) }

const ChevronDownIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'm19.5 8.25-7.5 7.5-7.5-7.5'
        })
      ]
    )
}

// Public-settings flags go through the registry in utils/featureFlags.ts,
// which handles the opt-in vs opt-out fallback when settings haven't loaded
// yet. Admin-only flags (not in public settings) stay inline below.
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = makeSidebarFlag(FeatureFlags.payment)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagModelPlaza = makeSidebarFlag(FeatureFlags.modelPlaza)

const ReleaseIcon = { render: () => h(Icon, { name: 'clock' }) }
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagImageStudio = makeSidebarFlag(FeatureFlags.imageStudio)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagBatchImageAccess = () => canUseBatchImage.value
const flagLottery = makeSidebarFlag(FeatureFlags.lottery)

function customMenuIcon(item: Pick<CustomMenuItem, 'label' | 'icon_svg'>): unknown {
  if (item.icon_svg?.trim()) return null
  return item.label.trim() === t('nav.channelMonitor') ? ChannelMonitorIcon : CustomLinkIcon
}

function customMenuSection(item: Pick<CustomMenuItem, 'label' | 'section'>): SidebarSectionKey {
  if (item.section === 'workspace' || item.section === 'models' || item.section === 'billing' || item.section === 'account') {
    return item.section
  }
  const label = item.label.trim().toLocaleLowerCase()
  const modelPlazaLabels = new Set([
    t('nav.modelPlaza').trim().toLocaleLowerCase(),
    '模型广场',
    'model plaza',
  ])
  return modelPlazaLabels.has(label) ? 'models' : 'account'
}

// 简易模式不显示管理员的个人区，两种布局仍使用相同的渠道入口和开关。
function channelNavItems(): NavItem[] {
  return [
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, featureFlag: flagChannelMonitor },
  ]
}

// buildSelfNavItems 构造用户自己的导航项（用户端主菜单和管理员的"我的账户"子菜单共享这组声明）。
// withDashboard=true 时包含仪表盘（用户端），false 时不含（管理员的个人区已经有独立仪表盘入口）。
//
// 条目顺序：密钥 → 用量 → 可用渠道 → 渠道状态 → 订阅/支付 → 兑换/资料。
// 可用渠道紧挨渠道状态之上，让用户"先看自己能用什么、再看对应状态"。
function buildSelfNavItems(withDashboard: boolean): NavItem[] {
  const items: NavItem[] = []
  if (appStore.backendModeEnabled && authStore.isSubAdmin) {
    return [
      { path: '/admin/workbench', label: t('nav.adminWorkbench'), icon: ShieldIcon, section: 'workspace' },
      { path: '/model-status', label: t('nav.modelStatus'), icon: ModelStatusIcon, section: 'models' },
    ]
  }
  if (authStore.isSubAdmin) {
    items.push({ path: '/admin/workbench', label: t('nav.adminWorkbench'), icon: ShieldIcon, section: 'workspace' })
  }
  if (withDashboard) {
    items.push({ path: '/dashboard', label: t('nav.dashboard'), icon: DashboardIcon, section: 'workspace' })
  }
  items.push(
    { path: '/checkin', label: t('nav.dailyCheckin'), icon: CheckinCalendarIcon, section: 'workspace' },
    { path: '/model-plaza', label: t('nav.modelPlaza'), icon: ModelPlazaIcon, section: 'models', featureFlag: flagModelPlaza },
    { path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon, section: 'models' },
    { path: '/images', label: t('nav.imageStudio'), icon: SparklesIcon, section: 'workspace', hideInSimpleMode: true, featureFlag: flagImageStudio },
    { path: '/batch-image', label: t('nav.batchImage'), icon: BatchImageIcon, section: 'models', hideInSimpleMode: true, featureFlag: flagBatchImageAccess },
    { path: '/usage', label: t('nav.usage'), icon: ChartIcon, section: 'models', hideInSimpleMode: true },
    { path: '/model-ranking', label: t('nav.modelRanking'), icon: ModelRankingIcon, section: 'models', hideInSimpleMode: true },
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, section: 'models', featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, section: 'models', featureFlag: flagChannelMonitor },
    { path: '/model-status', label: t('nav.modelStatus'), icon: ModelStatusIcon, section: 'models' },
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: CreditCardIcon, section: 'billing', hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/purchase', label: t('payment.title'), icon: RechargeSubscriptionIcon, section: 'billing', hideInSimpleMode: true },
    ...(flagPayment() ? ([
      { path: '/orders', label: t('nav.myOrders'), icon: OrderIcon, section: 'billing', hideInSimpleMode: true },
    ] as NavItem[]) : []),
    { path: '/lottery', label: t('nav.lottery'), icon: GiftIcon, section: 'billing', hideInSimpleMode: true, featureFlag: flagLottery },
    { path: '/affiliate', label: t('nav.affiliate'), icon: UsersIcon, section: 'billing', hideInSimpleMode: true, featureFlag: flagAffiliate },
    { path: '/settings', label: t('nav.accountSettings'), icon: CogIcon, section: 'account' },
    { path: '/release-notes', label: t('nav.releaseNotes'), icon: ReleaseIcon, section: 'account' },
    { path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon, section: 'account', featureFlag: flagMCP },
    ...customMenuItemsForUser.value.map((item): NavItem => ({
      ...resolveCustomMenuNavigation(item),
      label: item.label,
      icon: customMenuIcon(item),
      iconSvg: item.icon_svg,
      section: customMenuSection(item),
    })),
  )
  return items
}

// finalizeNav 合并三重过滤：featureFlag 过滤 + simple 模式过滤。
function finalizeNav(items: NavItem[]): NavItem[] {
  const visible = applyFeatureFlags(items)
  return authStore.isSimpleMode ? visible.filter(item => !item.hideInSimpleMode) : visible
}

// Apply the site's configured order after permissions and feature flags, then
// keep the admin workbench anchored at the top of the user's workspace group.
function orderUserSidebarItems(items: NavItem[]): NavItem[] {
  const adminWorkbench = items.filter(item => item.path === '/admin/workbench')
  const orderable = items.filter(item => item.path !== '/admin/workbench')
  return [
    ...adminWorkbench,
    ...orderSidebarItems(orderable, appStore.cachedPublicSettings?.user_sidebar_order),
  ]
}

// User navigation items (for regular users)
const userNavItems = computed((): NavItem[] => orderUserSidebarItems(finalizeNav(buildSelfNavItems(true))))
function isSidebarItemFixed(path: string): boolean {
  return fixedSidebarPaths.has(path)
}

function isSidebarItemVisible(path: string): boolean {
  return isSidebarItemFixed(path) || sidebarVisibility.value[path] !== false
}

function loadSidebarVisibility(): void {
  try {
    const raw = localStorage.getItem(sidebarVisibilityKey.value)
    const parsed = raw ? JSON.parse(raw) : {}
    sidebarVisibility.value = parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    sidebarVisibility.value = {}
  }
}

function persistSidebarVisibility(): void {
  try { localStorage.setItem(sidebarVisibilityKey.value, JSON.stringify(sidebarVisibility.value)) } catch { /* storage may be unavailable */ }
}

function setSidebarItemVisibility(path: string, visible: boolean): void {
  if (isSidebarItemFixed(path)) return
  sidebarVisibility.value = { ...sidebarVisibility.value, [path]: visible }
  persistSidebarVisibility()
}

function resetSidebarPreferences(): void {
  sidebarVisibility.value = {}
  persistSidebarVisibility()
}

watch(sidebarVisibilityKey, () => {
  closeAccountMenu()
  loadSidebarVisibility()
}, { immediate: true })
watch(() => route.fullPath, closeAccountMenu)
watch([mobileDrawerOpen, sidebarCollapsed], closeAccountMenu)

// Personal navigation items (for admin's "My Account" section, without Dashboard).
// Admins access 可用渠道 from this section just like regular users — there is no
// separate admin entry, since the page is purely a user-facing view.
const personalNavItems = computed(() => orderUserSidebarItems(finalizeNav(buildSelfNavItems(false))))
const sidebarMenuItems = computed((): NavItem[] => isAdmin.value ? personalNavItems.value : userNavItems.value)
const sidebarOptions = computed(() => sidebarMenuItems.value.map(item => ({
  path: item.path, label: item.label, section: item.section || 'account',
  fixed: isSidebarItemFixed(item.path), visible: isSidebarItemVisible(item.path),
})))
const visibleSidebarMenuItems = computed(() => sidebarMenuItems.value.filter(item => isSidebarItemVisible(item.path)))
const visiblePersonalSidebarMenuItems = computed(() => personalNavItems.value.filter(item => isSidebarItemVisible(item.path)))

const sidebarSectionOrder: SidebarSectionKey[] = ['workspace', 'models', 'billing', 'account']
const sidebarSectionLabels = computed<Record<SidebarSectionKey, string>>(() => ({
  workspace: t('nav.sidebarGroups.workspace'),
  models: t('nav.sidebarGroups.models'),
  billing: t('nav.sidebarGroups.billing'),
  account: t('nav.sidebarGroups.account'),
}))

function groupSidebarItems(items: NavItem[]): SidebarSection[] {
  const groups = new Map<SidebarSectionKey, NavItem[]>()
  for (const item of items) {
    const key = item.section || 'account'
    const group = groups.get(key) || []
    group.push(item)
    groups.set(key, group)
  }
  return sidebarSectionOrder
    .map(key => ({ key, label: sidebarSectionLabels.value[key], items: groups.get(key) || [] }))
    .filter(section => section.items.length > 0)
}

const sidebarSections = computed(() => groupSidebarItems(visibleSidebarMenuItems.value))
const personalSidebarSections = computed(() => groupSidebarItems(visiblePersonalSidebarMenuItems.value))

// Custom menu items filtered by visibility
const customMenuItemsForUser = computed(() => {
  const items = appStore.cachedPublicSettings?.custom_menu_items ?? []
  return items
    .filter((item) => item.visibility === 'user')
    .sort((a, b) => a.sort_order - b.sort_order)
})

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => item.visibility === 'admin')
    .sort((a, b) => a.sort_order - b.sort_order)
})

// Admin navigation items
const adminNavItems = computed((): NavItem[] => {
  const monitor: NavItem = {
    path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, featureFlag: flagChannelMonitor
  }
  const baseItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: AdminDashboardIcon },
    { path: '/admin/workbench', label: t('nav.adminWorkbench'), icon: AdminWorkbenchIcon },
    { path: '/admin/ops', label: t('nav.ops'), icon: OpsIcon, featureFlag: flagOpsMonitoring },
    { path: '/admin/users', label: t('nav.users'), icon: AdminUsersIcon, hideInSimpleMode: true },
    { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: AdminChannelsIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon },
        { path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: ChannelMonitorIcon, featureFlag: flagChannelMonitor },
      ],
    },
    // 「仅充值」站点连管理端的「订阅管理」入口也一并收起（路由本身不拦截）。
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: AdminSubscriptionsIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon },
    { path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement },
    { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon },
    { path: '/admin/release-notes', label: t('nav.reviewNotes'), icon: ReleaseIcon },
    { path: '/admin/invoices', label: t('nav.invoiceReview'), icon: OrderIcon },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon },
    {
      path: '/admin/security-audit',
      label: t('nav.securityAudit'),
      icon: SecurityAuditIcon,
      expandOnly: true,
      featureFlag: flagRiskControl,
      children: [
        { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: ModerationIcon },
        { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: PromptAuditIcon },
      ],
    },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: AdminRedeemIcon, hideInSimpleMode: true },
    { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: PromoCodesIcon, hideInSimpleMode: true },
    { path: '/admin/checkins', label: t('nav.checkins'), icon: CheckinsAdminIcon, hideInSimpleMode: true },
    { path: '/admin/lottery', label: t('nav.lotteryManagement'), icon: LotteryAdminIcon, hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: AffiliateAdminIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/affiliates/summary', label: t('nav.affiliateSummary'), icon: AffiliateSummaryIcon },
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: AffiliateInviteIcon },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: AffiliateRebateIcon },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: AffiliateTransferIcon },
      ],
    },
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: OrderManagementIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAdminPayment,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: PaymentDashboardIcon },
        { path: '/admin/orders', label: t('nav.orderList'), icon: AdminOrdersIcon },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: PaymentPlansIcon },
      ],
    },
    { path: '/admin/usage', label: t('nav.adminUsage'), icon: AdminUsageIcon },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: AuditLogsIcon, hideInSimpleMode: true }
  ]

  const visible = applyFeatureFlags(baseItems)

  // 简易模式保留监控配置，不展开渠道定价、订阅等完整管理菜单。
  if (authStore.isSimpleMode) {
    const filtered = visible.filter(item => !item.hideInSimpleMode)
    if (flagChannelMonitor()) filtered.push(monitor)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon })
    filtered.push(...applyFeatureFlags(channelNavItems()))
    if (flagMCP()) filtered.push({ path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon })
    filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: AdminSettingsIcon })
    for (const cm of customMenuItemsForAdmin.value) {
      filtered.push({ ...resolveCustomMenuNavigation(cm), label: cm.label, icon: customMenuIcon(cm), iconSvg: cm.icon_svg })
    }
    return filtered
  }

  visible.push({ path: '/admin/settings', label: t('nav.settings'), icon: AdminSettingsIcon })
  for (const cm of customMenuItemsForAdmin.value) {
    visible.push({ ...resolveCustomMenuNavigation(cm), label: cm.label, icon: customMenuIcon(cm), iconSvg: cm.icon_svg })
  }
  return visible
})

const canShowUserNavigation = computed(() => !appStore.backendModeEnabled || authStore.canAccessAdminWorkbench)
const searchSections = computed(() => {
  if (!isAdmin.value) return canShowUserNavigation.value ? sidebarSections.value : []
  return [
    { label: t('nav.adminNavigation'), items: adminNavItems.value },
    ...(authStore.isSimpleMode ? [] : personalSidebarSections.value),
  ]
})

function closeMobile() {
  appStore.setMobileOpen(false)
}

function handleDrawerKeydown(event: KeyboardEvent) {
  if (!mobileDrawerOpen.value || event.defaultPrevented) return
  if (event.key === 'Escape') {
    event.preventDefault()
    closeMobile()
  } else if (event.key === 'Tab') {
    const focusable = Array.from(sidebarRef.value?.querySelectorAll<HTMLElement>(
      'a[href], button:not(:disabled), input:not(:disabled):not([type="radio"]), input[type="radio"]:checked:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'
    ) ?? []).filter(element => element.getClientRects().length > 0)
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    if (!first) {
      event.preventDefault()
    } else if (event.shiftKey && (document.activeElement === first || document.activeElement === sidebarRef.value)) {
      event.preventDefault()
      last?.focus()
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault()
      first.focus()
    }
  }
}

watch(mobileDrawerOpen, async (open) => {
  if (open) {
    drawerTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null
    await nextTick()
    if (mobileDrawerOpen.value) sidebarRef.value?.focus({ preventScroll: true })
  } else {
    const trigger = drawerTrigger
    drawerTrigger = null
    await nextTick()
    if (!mobileDrawerOpen.value && isMobileViewport.value && trigger?.isConnected) {
      trigger.focus({ preventScroll: true })
    }
  }
})

function handleMenuItemClick(itemPath: string) {
  if (mobileOpen.value) {
    setTimeout(() => {
      appStore.setMobileOpen(false)
    }, 150)
  }

  // Map paths to tour selectors
  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': '[data-tour="sidebar-my-keys"]'
  }

  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep(selector)) {
    onboardingStore.nextStep(500)
  }
}

function isActive(path: string): boolean {
  return route.path === path || (path !== '/settings' && route.path.startsWith(path + '/'))
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some(child => route.path === child.path)
}

function isGroupExpanded(item: NavItem): boolean {
  const override = groupExpandOverrides.value.get(item.path)
  if (override !== undefined) return override
  return isGroupActive(item)
}

function toggleGroup(item: NavItem) {
  groupExpandOverrides.value.set(item.path, !isGroupExpanded(item))
}

/**
 * Click handler for collapsible parent items.
 * - When sidebar is collapsed: do nothing (children are not visible).
 * - When `expandOnly` is true: only toggle expand state.
 * - Otherwise (default, e.g. /admin/orders): navigate to the parent path
 *   (router-link semantics) and ensure the group is expanded.
 */
function handleGroupClick(item: NavItem) {
  if (sidebarCollapsed.value) return
  if (item.expandOnly) {
    toggleGroup(item)
    return
  }
  // Push to path and ensure expanded
  if (route.path !== item.path) {
    router.push(item.path)
  }
  groupExpandOverrides.value.set(item.path, true)
}

// Fetch admin settings (for feature-gated nav items like Ops).
watch(
  isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

onMounted(() => {
  document.addEventListener('pointerdown', handleAccountMenuOutsideClick)
  void refreshBatchImageAccess()
  if (isAdmin.value) {
    adminSettingsStore.fetch()
  }
  // Restore sidebar scroll position after route change re-mounts the component
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', handleAccountMenuOutsideClick)
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})

</script>

<style scoped>
.mobile-sidebar-layer {
  z-index: 40;
}

.mobile-sidebar-layer:focus {
  outline: none;
}

@media (max-width: 1023px) {
  /* Both drawer layers must sit above the sticky header (z-index: 50). */
  .mobile-sidebar-layer {
    z-index: 60;
    height: 100dvh;
    max-height: 100dvh;
    overflow: hidden;
    overscroll-behavior: contain;
  }

  /* Keep the drawer clipped while it slides away, but let its flyouts reach the viewport. */
  .mobile-sidebar-layer.sidebar-menu-visible { overflow: visible; }

  .mobile-sidebar-overlay {
    z-index: 55;
    touch-action: none;
  }

  .sidebar-nav {
    min-height: 0;
    overflow-y: auto;
    touch-action: pan-y;
    overscroll-behavior-y: contain;
    -webkit-overflow-scrolling: touch;
  }

}

.sidebar-logo {
  flex: 0 0 2.25rem;
  min-width: 2.25rem;
}

.sidebar-header-collapsed {
  gap: 0;
  padding-left: 1.125rem;
  padding-right: 1.125rem;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
  flex: 1 1 auto;
  white-space: nowrap;
  transition:
    max-width 0.22s ease,
    opacity 0.14s ease,
    transform 0.14s ease;
  max-width: 12rem;
}

.sidebar-brand-title {
  display: block;
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-version-badge {
  flex: 0 0 auto;
}

.sidebar-brand-collapsed {
  max-width: 0;
  overflow: hidden;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

.sidebar-link-collapsed {
  gap: 0;
  padding-left: 0.875rem;
  padding-right: 0.875rem;
}

.sidebar-section-title {
  position: relative;
  display: flex;
  align-items: center;
  min-height: 1.25rem;
  overflow: hidden;
  white-space: nowrap;
}

.sidebar-section-title-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    opacity 0.16s ease,
    transform 0.16s ease;
}

.sidebar-section-title::after {
  content: '';
  position: absolute;
  left: 0.75rem;
  right: 0.75rem;
  top: 50%;
  height: 1px;
  background: rgb(229 231 235);
  opacity: 0;
  transform: translateY(-50%);
  transition: opacity 0.18s ease;
}

.dark .sidebar-section-title::after {
  background: rgb(55 65 81);
}

.sidebar-section-title-text-collapsed {
  opacity: 0;
  transform: translateX(-4px);
}

.sidebar-section-title-collapsed::after {
  opacity: 1;
  transition-delay: 0.08s;
}

.sidebar-label {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    max-width 0.2s ease,
    opacity 0.12s ease,
    transform 0.12s ease;
  max-width: 12rem;
}

.sidebar-label-flex {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.sidebar-label-collapsed {
  max-width: 0;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

/* Custom SVG icon in sidebar: constrain size without overriding uploaded SVG colors */
.sidebar-svg-icon {
  color: currentColor;
}

.sidebar-svg-icon :deep(svg) {
  display: block;
  width: 1.25rem;
  height: 1.25rem;
}

.sidebar-account-menu {
  --account-width: min(288px, calc(100vw - 24px));
  --account-bottom: calc(100% + var(--p-space-2));
  --account-left: 0px;
  --account-height: calc(100dvh - 96px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
  position: relative;
  min-width: 0;
}

.sidebar-user-row {
  --account-target: 44px;
  --account-circle: 24px;
  --account-edge: color-mix(in srgb, var(--p-color-text) 9%, transparent);
}

.sidebar-account-controls {
  display: flex;
  align-items: center;
  min-width: 0;
  padding-inline-end: 2px;
}

.sidebar-account-trigger {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  min-height: var(--account-target);
  align-items: center;
  gap: var(--p-space-8);
  padding: 0 2px 0 1px;
  border-radius: 9999px;
  color: var(--p-color-text);
  font: var(--p-type-body);
  line-height: 20px;
  text-align: left;
}

.sidebar-account-trigger:focus-visible,
.sidebar-account-item:focus-visible,
.sidebar-account-subpanel-back:focus-visible,
.sidebar-account-subpanel-reset:focus-visible,
.sidebar-account-subpanel-close:focus-visible {
  outline: 2px solid var(--p-color-focus, #888888);
  outline-offset: 2px;
}

.sidebar-account-trigger-copy {
  min-width: 0;
  flex: 1 1 auto;
}

.sidebar-account-more,
.sidebar-account-announcement :deep(.p-button-content) {
  display: inline-flex;
  width: var(--account-circle);
  height: var(--account-circle);
  flex: none;
  align-items: center;
  justify-content: center;
  color: var(--p-color-text-secondary);
  background: var(--p-color-surface);
  border: 1px solid var(--account-edge);
  border-radius: 9999px;
  transition: background-color var(--p-motion-feedback), color var(--p-motion-feedback);
}

.sidebar-account-more :deep(svg) { width: 14px; height: 14px; }
.sidebar-account-announcement :deep(.p-icon) { width: 16px; height: 16px; }

.sidebar-account-trigger:is(:hover, :focus-visible, [aria-expanded="true"]) .sidebar-account-more,
.sidebar-account-announcement :deep(button:is(:hover, :focus-visible, [aria-expanded="true"]) .p-button-content) {
  background: var(--workspace-nav-selected);
  color: var(--p-color-text);
}

.sidebar-account-announcement :deep(button.p-button.p-icon-button) {
  width: var(--account-target);
  height: var(--account-target);
  border: 0;
  border-radius: 9999px;
  background: transparent;
  box-shadow: none;
}

:global(.dark .sidebar-user-row) {
  --account-edge: rgb(255 255 255 / 16%);
}

.sidebar-user-row-collapsed .sidebar-account-trigger {
  justify-content: center;
  padding-inline: 0;
}

.sidebar-user-row-collapsed .sidebar-account-controls { padding-inline-end: 0; }
.sidebar-user-row-collapsed .sidebar-account-trigger:is(:hover, [aria-expanded="true"]) { background: var(--p-color-hover); }

.sidebar-account-popover,
.sidebar-account-subpanel {
  position: absolute;
  width: var(--account-width);
  max-height: var(--account-height);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: 12px;
  background: var(--p-color-surface-raised);
  box-shadow: var(--p-color-shadow-popover);
}

.sidebar-account-popover {
  z-index: 80;
  bottom: var(--account-bottom);
  left: var(--account-left);
  overflow-y: auto;
  overscroll-behavior: contain;
}

.sidebar-account-menu-collapsed {
  --account-bottom: 0px;
  --account-left: calc(100% + 10px);
  --account-height: calc(100dvh - 32px);
}

.sidebar-account-menu-collapsed .sidebar-account-subpanel {
  left: calc(100% + var(--account-width) + 20px);
}

.sidebar-account-identity,
.sidebar-account-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--p-space-12);
  color: var(--p-color-text);
  font: 400 14px/20px var(--p-font-sans);
  text-align: start;
  text-decoration: none;
}

.sidebar-account-identity {
  padding: 14px;
  border-bottom: 1px solid var(--p-color-border-subtle);
}

.sidebar-account-identity:focus-visible {
  outline: 2px solid var(--p-color-focus);
  outline-offset: -3px;
}

.sidebar-account-identity-name { font-weight: 500; }
.sidebar-account-identity-role {
  flex: none;
  font-size: 12px;
  color: var(--p-color-text-secondary);
}
.sidebar-account-identity-email {
  font-size: 13px;
  line-height: 18px;
  color: var(--p-color-text-secondary);
}

.sidebar-account-actions,
.sidebar-account-signout { padding: var(--p-space-6); }

.sidebar-account-signout {
  border-top: 1px solid var(--p-color-border-subtle);
  background: color-mix(in srgb, var(--p-color-surface-muted) 50%, var(--p-color-surface-raised));
}

.sidebar-account-subpanel {
  z-index: 81;
  bottom: var(--account-bottom);
  left: calc(var(--account-width) + 10px);
  display: flex;
  height: min(31rem, var(--account-height));
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
}

.sidebar-account-subpanel-header {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  min-height: 3.25rem;
  align-items: center;
  gap: var(--p-space-8);
  padding: 0.5rem 0.625rem;
  border-bottom: 1px solid var(--p-color-border-subtle);
}

.sidebar-account-subpanel-back,
.sidebar-account-subpanel-close {
  display: inline-flex;
  min-height: var(--p-target);
  align-items: center;
  justify-self: start;
  gap: var(--p-space-4);
  padding-inline: var(--p-space-6);
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
}

.sidebar-account-subpanel-back:hover,
.sidebar-account-subpanel-close:hover {
  background: var(--p-color-hover);
  color: var(--p-color-text);
}

.sidebar-account-subpanel-close {
  justify-self: end;
  padding-inline: var(--p-space-8);
}

.sidebar-account-subpanel-actions {
  display: inline-flex;
  min-width: 0;
  align-items: center;
  justify-self: end;
  gap: var(--p-space-4);
}

.sidebar-account-subpanel-reset {
  min-height: var(--p-target);
  max-width: 5.5rem;
  overflow: hidden;
  padding-inline: var(--p-space-4);
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-secondary);
  font: var(--p-type-caption);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-account-subpanel-reset:hover {
  background: var(--p-color-hover);
  color: var(--p-color-text);
}

.sidebar-account-subpanel-title {
  min-width: 0;
  color: var(--p-color-text);
  font: var(--p-type-label);
  font-weight: 600;
  text-align: center;
  white-space: nowrap;
}

.sidebar-account-subpanel :deep(.sidebar-items-panel-content) {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  padding: 0.75rem;
}

.sidebar-account-subpanel :deep(.sidebar-items-panel-content > .item-list) {
  min-height: 0;
  flex: 1 1 auto;
  max-height: none;
}

@media (prefers-reduced-motion: no-preference) {
  .sidebar-account-subpanel-enter-active,
  .sidebar-account-subpanel-leave-active {
    transition: opacity var(--p-motion-overlay-enter) var(--p-motion-easing), transform var(--p-motion-overlay-enter) var(--p-motion-easing);
  }

  .sidebar-account-subpanel-enter-from,
  .sidebar-account-subpanel-leave-to {
    opacity: 0;
    transform: translateX(-0.5rem);
  }
}

@media (max-width: 639px) {
  .sidebar-account-subpanel {
    left: 0;
  }
}

.sidebar-account-item {
  min-height: max(var(--p-target), var(--p-size-control-default));
  padding-inline: var(--p-space-8);
  border-radius: var(--p-radius-control);
}

.sidebar-account-identity:hover,
.sidebar-account-item:is(:hover, [aria-expanded="true"]) { background: var(--p-color-hover); }

:is(.sidebar-account-identity, .sidebar-account-item) > svg {
  flex: none;
  width: 18px;
  height: 18px;
  margin-inline-end: -1px;
  color: var(--p-color-text-secondary);
  stroke-width: 1.9;
}

.sidebar-account-contact {
  padding: var(--p-space-8);
  overflow-wrap: anywhere;
  color: var(--p-color-text-secondary);
  font: var(--p-type-caption);
}

@media (prefers-reduced-motion: no-preference) {
  .sidebar-account-popover-enter-active,
  .sidebar-account-popover-leave-active { transition: opacity var(--p-motion-overlay-enter) var(--p-motion-easing), transform var(--p-motion-overlay-enter) var(--p-motion-easing); }
  .sidebar-account-popover-enter-from,
  .sidebar-account-popover-leave-to { opacity: 0; transform: translateY(var(--p-space-4)); }
}

@media (prefers-reduced-motion: reduce) {
  .sidebar-account-more,
  .sidebar-account-announcement :deep(.p-button-content) { transition: none; }
}

@media (max-width: 1023px) {
  .sidebar-account-menu { --account-width: min(288px, 100%); }
  .sidebar-user-row { --account-target: var(--p-size-touch-target); }
  .sidebar-account-item { min-height: var(--p-size-touch-target); }
}
</style>
