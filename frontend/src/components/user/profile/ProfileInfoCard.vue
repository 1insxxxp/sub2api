<template>
  <div class="profile-info-stack">
    <section data-testid="profile-overview-hero" class="profile-overview-card" :aria-label="t('nav.profile')">
      <div class="profile-overview-identity">
        <div class="profile-avatar-frame">
          <img v-if="avatarUrl" data-testid="profile-overview-avatar-image" :src="avatarUrl" :alt="displayName"
            class="profile-overview-avatar-image h-full w-full object-cover">
          <DefaultUserAvatar v-else size="lg" />
        </div>
        <div class="profile-identity-copy">
          <h2>{{ displayName }}</h2>
          <p>{{ primaryEmailDisplay || '-' }}</p>
          <div v-if="user" class="profile-inline">
            <PStatusBadge :tone="user.role === 'admin' ? 'brand' : 'neutral'"
              :label="user.role === 'admin' ? t('profile.administrator') : t('profile.user')" />
            <PStatusBadge :tone="user.status === 'active' ? 'success' : 'danger'"
              :label="user.status === 'active' ? t('common.active') : t('common.disabled')" />
          </div>
        </div>
      </div>
      <div class="profile-summary">
        <PStat data-testid="profile-overview-metric-balance" :label="t('profile.accountBalance')" :value="formatCurrency(user?.balance || 0)" />
        <PStat data-testid="profile-overview-metric-concurrency" :label="t('profile.concurrencyLimit')" :value="user?.concurrency || 0" />
        <PStat data-testid="profile-overview-metric-member-since" :label="t('profile.memberSince')" :value="memberSinceLabel" />
      </div>
    </section>
    <PSettingsSection data-testid="profile-basics-panel" :title="t('profile.editProfile')">
      <ProfileAvatarCard :user="user" embedded />
      <ProfileEditForm :initial-username="user?.username || ''" embedded />
      <div v-if="sourceHints.length" class="profile-sources">
        <p v-for="hint in sourceHints" :key="hint.key"><PIcon name="link" size="small" />{{ hint.text }}</p>
      </div>
    </PSettingsSection>
    <ProfileIdentityBindingsSection data-testid="profile-auth-bindings-panel" :user="user" :linuxdo-enabled="linuxdoEnabled"
      :dingtalk-enabled="dingtalkEnabled" :oidc-enabled="oidcEnabled" :oidc-provider-name="oidcProviderName"
      :wechat-enabled="wechatEnabled" :wechat-open-enabled="wechatOpenEnabled" :wechat-mp-enabled="wechatMpEnabled" compact />
  </div>
</template>

<script setup lang="ts">
import { PIcon, PSettingsSection, PStat, PStatusBadge } from '@/components/passion'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DefaultUserAvatar from '@/components/common/DefaultUserAvatar.vue'
import ProfileAvatarCard from '@/components/user/profile/ProfileAvatarCard.vue'
import ProfileEditForm from '@/components/user/profile/ProfileEditForm.vue'
import ProfileIdentityBindingsSection from '@/components/user/profile/ProfileIdentityBindingsSection.vue'
import type { User, UserAuthBindingStatus, UserAuthProvider, UserProfileSourceContext } from '@/types'

const props = withDefaults(defineProps<{
  user: User | null
  linuxdoEnabled?: boolean
  dingtalkEnabled?: boolean
  oidcEnabled?: boolean
  oidcProviderName?: string
  wechatEnabled?: boolean
  wechatOpenEnabled?: boolean
  wechatMpEnabled?: boolean
}>(), {
  linuxdoEnabled: false,
  dingtalkEnabled: false,
  oidcEnabled: false,
  oidcProviderName: 'OIDC',
  wechatEnabled: false,
  wechatOpenEnabled: undefined,
  wechatMpEnabled: undefined,
})

const { t } = useI18n()

function normalizeBindingStatus(binding: boolean | UserAuthBindingStatus | undefined): boolean | null {
  if (typeof binding === 'boolean') {
    return binding
  }
  if (!binding) {
    return null
  }
  if (typeof binding.bound === 'boolean') {
    return binding.bound
  }
  return Boolean(binding.provider_subject || binding.issuer || binding.provider_key)
}

function isEmailBound(user: User | null | undefined): boolean {
  if (typeof user?.email_bound === 'boolean') {
    return user.email_bound
  }

  const nested = user?.auth_bindings?.email ?? user?.identity_bindings?.email
  const normalized = normalizeBindingStatus(nested)
  return normalized ?? false
}

const avatarUrl = computed(() => props.user?.avatar_url?.trim() || '')
const displayName = computed(() => props.user?.username?.trim() || props.user?.email?.trim() || t('profile.user'))
const primaryEmailDisplay = computed(() => {
  const email = props.user?.email?.trim() || ''
  if (!email) {
    return ''
  }
  if (email.endsWith('.invalid') && !isEmailBound(props.user)) {
    return ''
  }
  return email
})
const memberSinceLabel = computed(() => {
  const raw = props.user?.created_at?.trim()
  if (!raw) {
    return '-'
  }

  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) {
    return '-'
  }

  return new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'short',
  }).format(date)
})

const providerLabels = computed<Record<UserAuthProvider, string>>(() => ({
  email: t('profile.authBindings.providers.email'),
  linuxdo: t('profile.authBindings.providers.linuxdo'),
  dingtalk: t('profile.authBindings.providers.dingtalk'),
  oidc: t('profile.authBindings.providers.oidc', { providerName: props.oidcProviderName }),
  wechat: t('profile.authBindings.providers.wechat'),
  github: 'GitHub',
  google: 'Google'
}))

function formatCurrency(value: number): string {
  return `$${value.toFixed(2)}`
}

function normalizeProvider(value: string): UserAuthProvider | null {
  const normalized = value.trim().toLowerCase()
  if (
    normalized === 'email' ||
    normalized === 'linuxdo' ||
    normalized === 'dingtalk' ||
    normalized === 'wechat' ||
    normalized === 'github' ||
    normalized === 'google'
  ) {
    return normalized
  }
  if (normalized === 'oidc' || normalized.startsWith('oidc:') || normalized.startsWith('oidc/')) {
    return 'oidc'
  }
  return null
}

function readObjectString(source: Record<string, unknown>, ...keys: string[]): string {
  for (const key of keys) {
    const value = source[key]
    if (typeof value === 'string' && value.trim()) {
      return value.trim()
    }
  }
  return ''
}

function resolveThirdPartySource(
  rawSource: string | UserProfileSourceContext | null | undefined
): { provider: UserAuthProvider; label: string } | null {
  if (!rawSource) {
    return null
  }

  if (typeof rawSource === 'string') {
    const provider = normalizeProvider(rawSource)
    if (!provider || provider === 'email') {
      return null
    }
    return {
      provider,
      label: providerLabels.value[provider]
    }
  }

  const sourceRecord = rawSource as Record<string, unknown>
  const provider = normalizeProvider(
    readObjectString(sourceRecord, 'provider', 'source', 'provider_type', 'auth_provider')
  )
  if (!provider || provider === 'email') {
    return null
  }

  const explicitLabel = readObjectString(
    sourceRecord,
    'provider_label',
    'label',
    'provider_name',
    'providerName'
  )

  return {
    provider,
    label: explicitLabel || providerLabels.value[provider]
  }
}

const sourceHints = computed(() => {
  const currentUser = props.user
  if (!currentUser) {
    return []
  }

  const hints: Array<{ key: string; text: string }> = []
  const avatarSource = resolveThirdPartySource(
    currentUser.profile_sources?.avatar ?? currentUser.avatar_source
  )
  const usernameSource = resolveThirdPartySource(
    currentUser.profile_sources?.username ??
      currentUser.profile_sources?.display_name ??
      currentUser.profile_sources?.nickname ??
      currentUser.display_name_source ??
      currentUser.username_source ??
      currentUser.nickname_source
  )

  if (avatarSource) {
    hints.push({
      key: 'avatar',
      text: t('profile.authBindings.source.avatar', { providerName: avatarSource.label })
    })
  }

  if (usernameSource) {
    hints.push({
      key: 'username',
      text: t('profile.authBindings.source.username', { providerName: usernameSource.label })
    })
  }

  return hints
})
</script>
