<template>
  <AppLayout>
    <div v-bind="appearance" data-testid="profile-shell" class="passion-ui profile-account-shell mx-auto w-full max-w-6xl">
      <PPageHeader :title="t('nav.profile')" />
      <ProfileInfoCard :user="user" :linuxdo-enabled="linuxdoOAuthEnabled" :dingtalk-enabled="dingtalkOAuthEnabled"
        :oidc-enabled="oidcOAuthEnabled" :oidc-provider-name="oidcOAuthProviderName" :wechat-enabled="wechatOAuthEnabled"
        :wechat-open-enabled="wechatOAuthOpenEnabled" :wechat-mp-enabled="wechatOAuthMPEnabled" />
      <ProfilePasswordForm />
      <ProfileTotpCard />
      <ProfilePasskeyCard :enabled="passkeyEnabled" />
      <ProfileBalanceNotifyCard v-if="user && balanceLowNotifyEnabled" :enabled="user.balance_notify_enabled ?? true"
        :threshold="user.balance_notify_threshold" :extra-emails="user.balance_notify_extra_emails ?? []"
        :system-default-threshold="systemDefaultThreshold" :user-email="user.email" />
      <PSettingsSection v-if="contactInfo" :title="t('common.contactSupport')">
        <p class="profile-support">{{ contactInfo }}</p>
      </PSettingsSection>
      <ProfileDangerZoneCard v-if="showAccountDeletion" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { PPageHeader, PSettingsSection } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import '@/styles/profile-settings.css'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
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

onMounted(async () => {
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
</script>
