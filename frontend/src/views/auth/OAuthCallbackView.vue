<template>
  <AuthLayout :title="callbackTitle" :description="callbackDescription">
    <div v-if="isProcessing" class="waiting"><PSpinner :size="24" :label="t('common.processing')" announce /></div>
    <div v-else-if="needsRegistrationCompletion" class="entry-form" :aria-busy="isSubmitting">
      <PFormField v-slot="field" :label="t('auth.emailLabel')">
        <PInput :id="field.controlId" type="email" :model-value="registrationEmail" readonly disabled />
      </PFormField>
      <PFormField v-slot="field" :label="t('auth.passwordLabel')">
        <PPasswordInput :id="field.controlId" v-model="password" autocomplete="new-password"
          :placeholder="t('auth.createPasswordPlaceholder')" :disabled="isSubmitting"
          :controls="field.controlId"
          :show-label="t('auth.showPassword')" :hide-label="t('auth.hidePassword')" @keyup.enter="handleSubmitRegistration" />
      </PFormField>
      <PFormField v-slot="field" :label="t('auth.confirmPassword')">
        <PPasswordInput :id="field.controlId" v-model="confirmPassword" autocomplete="new-password"
          :placeholder="t('auth.confirmPasswordPlaceholder')" :disabled="isSubmitting"
          :controls="field.controlId"
          :show-label="t('auth.showPassword')" :hide-label="t('auth.hidePassword')" @keyup.enter="handleSubmitRegistration" />
      </PFormField>
      <PFormField v-if="invitationRequired" v-slot="field" :label="t('auth.invitationCodeLabel')">
        <PInput :id="field.controlId" v-model="invitationCode" type="text"
          :placeholder="t('auth.invitationCodePlaceholder')" :disabled="isSubmitting" @keyup.enter="handleSubmitRegistration" />
      </PFormField>
      <OAuthRegistrationChallenge ref="registrationChallenge" />
      <PInlineAlert v-if="registrationError" tone="danger" urgent>{{ registrationError }}</PInlineAlert>
      <PButton class="entry-submit" variant="primary" :loading="isSubmitting" :disabled="!canSubmitRegistration" @click="handleSubmitRegistration">
        {{ t(isSubmitting ? 'common.processing' : 'auth.oidc.completeRegistration') }}
      </PButton>
    </div>
    <div v-else-if="invalidCallback" class="entry-form">
      <PButton variant="primary" class="entry-submit" @click="router.replace('/login')">{{ t('auth.backToLogin') }}</PButton>
    </div>
    <div v-else class="entry-form">
      <PFormField v-for="item in copyFields" :key="item.label" v-slot="field" :label="item.label">
        <PInput :id="field.controlId" :model-value="item.value" readonly>
          <template #suffix>
            <PIconButton icon="copy" :label="t('common.copy') + ' ' + item.label" :disabled="!item.value" @click="copy(item.value)" />
          </template>
        </PInput>
      </PFormField>
    </div>
  </AuthLayout>
</template>

<script setup lang="ts">
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { PButton, PFormField, PIconButton, PInlineAlert, PInput, PPasswordInput, PSpinner } from '@/components/passion'
import OAuthRegistrationChallenge from '@/components/auth/OAuthRegistrationChallenge.vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore, useAuthStore } from '@/stores'
import { apiClient } from '@/api/client'
import { buildApiUrl } from '@/api/url'
import {
  exchangePendingOAuthCompletion,
  persistOAuthTokenContext,
  type OAuthTokenResponse
} from '@/api/auth'
import {
  clearAllAffiliateReferralCodes,
  loadOAuthAffiliateCode,
  oauthAffiliatePayload
} from '@/utils/oauthAffiliate'

const route = useRoute()
const router = useRouter()
const registrationChallenge = ref<InstanceType<typeof OAuthRegistrationChallenge> | null>(null)
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const appStore = useAppStore()
const authStore = useAuthStore()
const isProcessing = ref(false)
const isSubmitting = ref(false)
const needsRegistrationCompletion = ref(false)
const invitationRequired = ref(false)
const registrationEmail = ref('')
const password = ref('')
const confirmPassword = ref('')
const invitationCode = ref('')
const registrationError = ref('')
const pendingProvider = ref<'github' | 'google'>('github')
const redirectTo = ref('/dashboard')
const invalidCallback = ref(false)
const EMAIL_OAUTH_PENDING_PROVIDER_KEY = 'email_oauth_pending_provider'

type EmailOAuthPendingCompletion = Partial<OAuthTokenResponse> & {
  error?: string
  provider?: string
  redirect?: string
  email?: string
  resolved_email?: string
  invitation_required?: boolean
}

const code = computed(() => (route.query.code as string) || '')
const state = computed(() => (route.query.state as string) || '')
const error = computed(
  () => (route.query.error as string) || (route.query.error_description as string) || ''
)

const fullUrl = computed(() => {
  if (typeof window === 'undefined') return ''
  return window.location.href
})
const providerName = computed(() =>
  pendingProvider.value === 'google' ? 'Google' : 'GitHub'
)
const registrationHint = computed(() =>
  invitationRequired.value
    ? t('auth.oidc.invitationRequired', { providerName: providerName.value })
    : t('auth.oidc.completeRegistration')
)
const callbackTitle = computed(() => {
  if (needsRegistrationCompletion.value) return t('auth.oidc.callbackTitle', { providerName: providerName.value })
  return t(invalidCallback.value ? 'auth.oauth.invalidCallbackTitle' : 'auth.oauth.callbackTitle')
})
const callbackDescription = computed(() => {
  if (needsRegistrationCompletion.value) return registrationHint.value
  return t(invalidCallback.value ? 'auth.oauth.invalidCallbackHint' : 'auth.oauth.callbackHint')
})
const copyFields = computed(() => [
  { label: t('auth.oauth.code'), value: code.value },
  { label: t('auth.oauth.state'), value: state.value },
  { label: t('auth.oauth.fullUrl'), value: fullUrl.value },
])
const canSubmitRegistration = computed(() => {
  if (!registrationEmail.value.trim()) return false
  if (password.value.length < 6) return false
  if (password.value !== confirmPassword.value) return false
  if (invitationRequired.value && !invitationCode.value.trim()) return false
  return true
})

function parseFragmentParams(): URLSearchParams {
  const raw = typeof window !== 'undefined' ? window.location.hash : ''
  const hash = raw.startsWith('#') ? raw.slice(1) : raw
  return new URLSearchParams(hash)
}

function readTokenResponse(params: URLSearchParams): OAuthTokenResponse | null {
  const accessToken = params.get('access_token')?.trim() || ''
  if (!accessToken) return null

  const response: OAuthTokenResponse = { access_token: accessToken }
  const refreshToken = params.get('refresh_token')?.trim() || ''
  if (refreshToken) response.refresh_token = refreshToken
  const expiresIn = Number.parseInt(params.get('expires_in')?.trim() || '', 10)
  if (Number.isFinite(expiresIn) && expiresIn > 0) response.expires_in = expiresIn
  const tokenType = params.get('token_type')?.trim() || ''
  if (tokenType) response.token_type = tokenType
  return response
}

function sanitizeRedirectPath(path: string | null | undefined): string {
  if (!path) return '/dashboard'
  if (!path.startsWith('/')) return '/dashboard'
  if (path.startsWith('//')) return '/dashboard'
  if (path.includes('://')) return '/dashboard'
  if (path.includes('\n') || path.includes('\r')) return '/dashboard'
  return path
}

function readPendingEmailOAuthProvider(): 'github' | 'google' | null {
  if (typeof window === 'undefined') return null
  const provider = window.sessionStorage.getItem(EMAIL_OAUTH_PENDING_PROVIDER_KEY)
  if (provider === 'github' || provider === 'google') return provider
  return null
}

function redirectProviderCallbackToBackend(provider: 'github' | 'google'): void {
  if (typeof window === 'undefined') return
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(route.query)) {
    if (Array.isArray(value)) {
      value.forEach((item) => {
        if (item != null) params.append(key, String(item))
      })
    } else if (value != null) {
      params.set(key, String(value))
    }
  }
  const suffix = params.toString() ? `?${params.toString()}` : ''
  window.location.href = buildApiUrl(`/auth/oauth/${provider}/callback${suffix}`)
}

async function finalizeTokenResponse(tokenResponse: OAuthTokenResponse, redirect: string) {
  persistOAuthTokenContext(tokenResponse)
  await authStore.setToken(tokenResponse.access_token)
  if (typeof window !== 'undefined') {
    window.sessionStorage.removeItem(EMAIL_OAUTH_PENDING_PROVIDER_KEY)
  }
  clearAllAffiliateReferralCodes()
  await router.replace(sanitizeRedirectPath(redirect))
}

function hasOAuthTokenResponse(value: Partial<OAuthTokenResponse>): value is OAuthTokenResponse {
  return typeof value.access_token === 'string' && value.access_token.trim() !== ''
}

async function resumePendingEmailOAuth() {
  isProcessing.value = true
  try {
    const completion = await exchangePendingOAuthCompletion() as EmailOAuthPendingCompletion
    const completionRedirect = completion.redirect || '/dashboard'
    if (hasOAuthTokenResponse(completion)) {
      await finalizeTokenResponse(completion, completionRedirect)
      return
    }

    const provider = String(completion.provider || '').toLowerCase()
    if (provider === 'github' || provider === 'google') {
      pendingProvider.value = provider
    }
    redirectTo.value = sanitizeRedirectPath(completionRedirect)

    if (completion.error === 'invitation_required' || completion.error === 'registration_completion_required') {
      invitationRequired.value = completion.error === 'invitation_required' || completion.invitation_required === true
      registrationEmail.value = String(completion.resolved_email || completion.email || '').trim()
      needsRegistrationCompletion.value = true
      isProcessing.value = false
      return
    }

    appStore.showError(completion.error || t('auth.loginFailed'))
  } catch (e: unknown) {
    const err = e as { message?: string; response?: { data?: { message?: string } } }
    const message = err.response?.data?.message || err.message || t('auth.loginFailed')
    appStore.showError(message)
    invalidCallback.value = true
  } finally {
    if (!needsRegistrationCompletion.value) {
      isProcessing.value = false
    }
  }
}

async function handleSubmitRegistration() {
  registrationError.value = ''
  if (!registrationEmail.value.trim()) {
    registrationError.value = t('auth.emailRequired')
    return
  }
  if (password.value.length < 6) {
    registrationError.value = t('auth.passwordMinLength')
    return
  }
  if (password.value !== confirmPassword.value) {
    registrationError.value = t('auth.passwordsDoNotMatch')
    return
  }
  const code = invitationCode.value.trim()
  if (invitationRequired.value && !code) return

  isSubmitting.value = true
  try {
    const proof = registrationChallenge.value ? await registrationChallenge.value.proof() : {}
    if (!proof) {
      registrationError.value = t('auth.completeVerification')
      return
    }
    const payload: { password: string; invitation_code?: string; aff_code?: string } = {
      ...proof,
      password: password.value,
      ...oauthAffiliatePayload(loadOAuthAffiliateCode())
    }
    if (invitationRequired.value) {
      payload.invitation_code = code
    }
    const { data } = await apiClient.post<OAuthTokenResponse>(
      `/auth/oauth/${pendingProvider.value}/complete-registration`,
      payload
    )
    await finalizeTokenResponse(data, redirectTo.value)
  } catch (e: unknown) {
    await registrationChallenge.value?.failed(e)
    const err = e as { message?: string; response?: { data?: { message?: string } } }
    registrationError.value =
      err.response?.data?.message || err.message || t('auth.oidc.completeRegistrationFailed')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(async () => {
  const params = parseFragmentParams()
  const tokenResponse = readTokenResponse(params)
  const fragmentError = params.get('error') || ''
  const fragmentErrorDescription =
    params.get('error_description') || params.get('error_message') || ''

  if (fragmentError) {
    appStore.showError(fragmentErrorDescription || fragmentError)
    return
  }
  if (!tokenResponse) {
    if (route.path === '/auth/oauth/callback') {
      const pendingEmailOAuthProvider = readPendingEmailOAuthProvider()
      if (pendingEmailOAuthProvider && code.value && state.value) {
        redirectProviderCallbackToBackend(pendingEmailOAuthProvider)
        return
      }
      await resumePendingEmailOAuth()
    }
    return
  }

  isProcessing.value = true
  try {
    await finalizeTokenResponse(tokenResponse, params.get('redirect') || '/dashboard')
  } catch (error: unknown) {
    const message = (error as { message?: string })?.message || t('auth.loginFailed')
    appStore.showError(message)
    isProcessing.value = false
  }
})

watch(
  error,
  (message) => {
    if (message) {
      appStore.showError(message)
    }
  },
  { immediate: true }
)

const copy = (value: string) => {
  if (!value) return
  copyToClipboard(value)
}
</script>
