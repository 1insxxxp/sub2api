<template>
  <AppLayout>
    <div v-bind="appearance" data-testid="profile-shell" class="passion-ui user-workspace profile-account-shell mx-auto w-full max-w-6xl">
      <div class="user-settings-layout">
        <Teleport :to="sectionTarget ?? 'body'" :disabled="!sectionTarget">
        <nav class="user-settings-nav p-mobile-section-nav" :aria-label="t('profile.settingsNavigation.label')">
          <a
            v-for="section in settingsSections"
            :key="section.id"
            :href="`#${section.id}`"
            class="user-settings-nav-link"
            :class="{ 'user-settings-nav-link-active': activeSection === section.id }"
            :aria-current="activeSection === section.id ? 'location' : undefined"
            @click="activeSection = section.id"
          >
            <template v-if="section.shortLabel">
              <span class="hidden sm:inline">{{ section.label }}</span>
              <span class="sm:hidden">{{ section.shortLabel }}</span>
            </template>
            <template v-else>{{ section.label }}</template>
          </a>
        </nav>
        </Teleport>

        <div class="user-settings-content">
          <section id="settings-profile" class="user-settings-section" :aria-label="settingsSections[0].label">
            <ProfileInfoCard :user="user" :linuxdo-enabled="linuxdoOAuthEnabled" :dingtalk-enabled="dingtalkOAuthEnabled"
              :oidc-enabled="oidcOAuthEnabled" :oidc-provider-name="oidcOAuthProviderName" :wechat-enabled="wechatOAuthEnabled"
              :wechat-open-enabled="wechatOAuthOpenEnabled" :wechat-mp-enabled="wechatOAuthMPEnabled" />
          </section>

          <section id="settings-security" class="user-settings-section" :aria-label="settingsSections[1].label">
            <ProfilePasswordForm />
            <ProfileTotpCard />
            <ProfilePasskeyCard :enabled="passkeyEnabled" />
          </section>

          <section id="settings-notifications" class="user-settings-section" :aria-label="settingsSections[2].label">
            <ProfileBalanceNotifyCard v-if="user && balanceLowNotifyEnabled" :enabled="user.balance_notify_enabled ?? true"
              :threshold="user.balance_notify_threshold" :extra-emails="user.balance_notify_extra_emails ?? []"
              :system-default-threshold="systemDefaultThreshold" :user-email="user.email" />
            <PSettingsSection v-if="contactInfo" layout="panel" :title="t('common.contactSupport')">
              <p class="profile-support">{{ contactInfo }}</p>
            </PSettingsSection>
          </section>

          <section v-if="showAccountDeletion" id="settings-account" class="user-settings-section" :aria-label="settingsSections[3].label">
            <ProfileDangerZoneCard />
          </section>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { PSettingsSection } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { provideWorkspaceSections } from '@/composables/useWorkspaceSections'
import '@/styles/profile-settings.css'
import { computed, onBeforeUnmount, onMounted, ref, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import ProfileBalanceNotifyCard from '@/components/user/profile/ProfileBalanceNotifyCard.vue'
import ProfileDangerZoneCard from '@/components/user/profile/ProfileDangerZoneCard.vue'
import ProfileInfoCard from '@/components/user/profile/ProfileInfoCard.vue'
import ProfilePasswordForm from '@/components/user/profile/ProfilePasswordForm.vue'
import ProfileTotpCard from '@/components/user/profile/ProfileTotpCard.vue'
import ProfilePasskeyCard from '@/components/user/profile/ProfilePasskeyCard.vue'
import { isWeChatWebOAuthEnabled } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const sectionTarget = provideWorkspaceSections(computed(() => t('nav.accountSettings')))
const route = useRoute()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()
const user = computed(() => authStore.user)

const contactInfo = ref('')
const balanceLowNotifyEnabled = ref(false)
const systemDefaultThreshold = ref(0)
const linuxdoOAuthEnabled = ref(false)
const dingtalkOAuthEnabled = ref(false)
const wechatOAuthEnabled = ref(false)
const wechatOAuthOpenEnabled = ref<boolean | undefined>(undefined)
const wechatOAuthMPEnabled = ref<boolean | undefined>(undefined)
const oidcOAuthEnabled = ref(false)
const oidcOAuthProviderName = ref('OIDC')
const passkeyEnabled = ref(false)
const accountDeletionEnabled = ref(false)
const showAccountDeletion = computed(() =>
  accountDeletionEnabled.value && !!user.value && user.value.role !== 'admin'
)
const settingsSections = computed<{ id: string; label: string; shortLabel?: string }[]>(() => [
  { id: 'settings-profile', label: t('profile.settingsNavigation.profile') },
  { id: 'settings-security', label: t('profile.settingsNavigation.security'), shortLabel: t('profile.settingsNavigation.securityShort') },
  { id: 'settings-notifications', label: t('profile.settingsNavigation.notifications'), shortLabel: t('profile.settingsNavigation.notificationsShort') },
  ...(showAccountDeletion.value ? [{ id: 'settings-account', label: t('profile.settingsNavigation.account') }] : [])
])
const activeSection = ref('settings-profile')
let sectionObserver: IntersectionObserver | null = null

watch(() => route.hash, (hash) => {
  const sectionId = hash.slice(1)
  if (settingsSections.value.some(section => section.id === sectionId)) {
    activeSection.value = sectionId
  }
})

onMounted(async () => {
  await nextTick()
  if (typeof IntersectionObserver !== 'undefined') {
    sectionObserver = new IntersectionObserver((entries) => {
      const visible = entries
        .filter(entry => entry.isIntersecting)
        .sort((left, right) => left.boundingClientRect.top - right.boundingClientRect.top)[0]
      if (visible?.target.id) activeSection.value = visible.target.id
    }, { rootMargin: '-72px 0px -68% 0px', threshold: 0 })
    document.querySelectorAll<HTMLElement>('.user-settings-section[id]').forEach(section => sectionObserver?.observe(section))
  }

  const profileRefresh = authStore.refreshUser().catch((error) => {
    console.error('Failed to refresh profile:', error)
  })

  const settingsLoad = appStore.fetchPublicSettings(true)
    .then((freshSettings) => {
      accountDeletionEnabled.value = freshSettings !== null && (freshSettings.account_deletion_enabled ?? true)
      const settings = freshSettings ?? appStore.cachedPublicSettings
      if (!settings) {
        return
      }
      contactInfo.value = settings.contact_info || ''
      balanceLowNotifyEnabled.value = settings.balance_low_notify_enabled ?? false
      systemDefaultThreshold.value = settings.balance_low_notify_threshold ?? 0
      linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled ?? false
      dingtalkOAuthEnabled.value = settings.dingtalk_oauth_enabled ?? false
      wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
      wechatOAuthOpenEnabled.value = typeof settings.wechat_oauth_open_enabled === 'boolean'
        ? settings.wechat_oauth_open_enabled
        : undefined
      wechatOAuthMPEnabled.value = typeof settings.wechat_oauth_mp_enabled === 'boolean'
        ? settings.wechat_oauth_mp_enabled
        : undefined
      oidcOAuthEnabled.value = settings.oidc_oauth_enabled ?? false
      oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
      passkeyEnabled.value = settings.passkey_enabled === true
    })
    .catch((error) => {
      console.error('Failed to load settings:', error)
    })

  await Promise.all([profileRefresh, settingsLoad])
})

onBeforeUnmount(() => {
  sectionObserver?.disconnect()
  sectionObserver = null
})
</script>
