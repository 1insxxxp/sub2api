<template>
  <AuthLayout appearance="verify" :title="t('auth.checkYourEmail')">
    <PInlineAlert v-if="!hasRegisterData" tone="warning" :title="t('auth.sessionExpired')">
      {{ t('auth.sessionExpiredDesc') }}
    </PInlineAlert>
    <template v-else>
      <p class="auth-verify-sent">
        {{ t('auth.sendCodeDesc') }}
        <strong class="auth-verify-email">{{ email }}</strong>
      </p>
      <form class="entry-form auth-verify-form" :aria-busy="isLoading" @submit.prevent="handleVerify">
        <PFormField
          id="code"
          v-slot="field"
          class="auth-verify-code-field"
          :label="t('auth.verificationCode')"
          :error="errors.code"
          :help="t('auth.verificationCodeHint')"
        >
          <div class="auth-verify-code-control" :class="{ 'is-invalid': field.invalid, 'is-focused': codeFocused }">
            <div class="auth-verify-code-cells" aria-hidden="true" data-testid="verification-code-cells">
              <span
                v-for="index in 6"
                :key="index"
                class="auth-verify-code-cell"
                :class="{
                  'is-active': codeFocused && index - 1 === activeCodeIndex && verifyCode.length < 6,
                  'has-value': Boolean(verifyCode[index - 1])
                }"
              >
                {{ verifyCode[index - 1] }}
              </span>
            </div>
            <PInput
              :id="field.controlId"
              ref="codeInputRef"
              v-model="verifyCode"
              class="auth-verify-native-input"
              type="text"
              autocomplete="one-time-code"
              inputmode="numeric"
              required
              maxlength="6"
              :disabled="isLoading"
              :aria-label="t('auth.verificationCode')"
              :aria-invalid="field.invalid"
              :aria-describedby="field.describedBy"
              @focus="codeFocused = true"
              @blur="codeFocused = false"
              @update:model-value="handleVerificationCodeInput"
              @paste.prevent="handleCodePaste"
            />
          </div>
        </PFormField>

        <PInlineAlert v-if="errorMessage || errors.turnstile" tone="danger" urgent>
          {{ errorMessage || errors.turnstile }}
        </PInlineAlert>

        <div v-if="actionCaptchaEnabled || (turnstileEnabled && showResendTurnstile)">
          <TurnstileWidget
            ref="turnstileRef"
            :site-key="turnstileSiteKey"
            :turnstile-enabled="turnstileEnabled"
            :turnstile-site-key="turnstileSiteKey"
            :tencent-enabled="tencentCaptchaEnabled"
            :tencent-app-id="tencentCaptchaAppId"
            :tencent-region="tencentCaptchaRegion"
            :aliyun-enabled="aliyunCaptchaEnabled"
            :aliyun-scene-id="aliyunCaptchaSceneId"
            :aliyun-prefix="aliyunCaptchaPrefix"
            :aliyun-region="aliyunCaptchaRegion"
            @verify="onTurnstileVerify"
            @expire="onTurnstileExpire"
            @error="onTurnstileError"
          />
        </div>

        <div v-if="pendingOAuthCreateCaptchaEnabled">
          <TurnstileWidget
            ref="createAccountTurnstileRef"
            :site-key="turnstileSiteKey"
            :turnstile-enabled="turnstileEnabled"
            :turnstile-site-key="turnstileSiteKey"
            :tencent-enabled="tencentCaptchaEnabled"
            :tencent-app-id="tencentCaptchaAppId"
            :tencent-region="tencentCaptchaRegion"
            :aliyun-enabled="aliyunCaptchaEnabled"
            :aliyun-scene-id="aliyunCaptchaSceneId"
            :aliyun-prefix="aliyunCaptchaPrefix"
            :aliyun-region="aliyunCaptchaRegion"
            @verify="onCreateAccountTurnstileVerify"
            @expire="onCreateAccountTurnstileExpire"
            @error="onCreateAccountTurnstileError"
          />
        </div>

        <p v-if="isLoading" class="auth-verify-status" role="status" aria-live="polite">
          {{ t('auth.verifying') }}
        </p>

        <button type="submit" class="auth-verify-submit sr-only" :disabled="isLoading">
          {{ t('auth.verifyAndCreate') }}
        </button>
        <button
          v-if="verifyCode.length === 6 && (errorMessage || errors.turnstile)"
          type="button"
          class="auth-verify-action auth-verify-retry"
          :disabled="isLoading"
          @click="handleVerify"
        >
          {{ t('auth.verifyAndCreate') }}
        </button>

        <div class="auth-verify-options" aria-live="polite">
          <button type="button" class="auth-verify-action auth-verify-change" @click="handleBack">
            {{ t('auth.useDifferentEmail') }}
          </button>
          <span class="auth-verify-option-separator" aria-hidden="true">·</span>
          <span v-if="countdown > 0" class="auth-verify-countdown">
            {{ t('auth.resendCountdown', { countdown }) }}
          </span>
          <button
            v-else
            type="button"
            class="auth-verify-action auth-verify-resend"
            :disabled="isSendingCode || (turnstileEnabled && showResendTurnstile && !resendTurnstileToken)"
            @click="handleResendCode"
          >
            {{ t(isSendingCode ? 'auth.sendingCode' : captchaEnabled && !showResendTurnstile ? 'auth.clickToResend' : 'auth.resendCode') }}
          </button>
        </div>
      </form>
    </template>
    <template v-if="legalDocuments.length" #legal>
      <nav class="auth-verify-legal" :aria-label="t('legal.loginAgreementPrompt.relatedDocuments')">
        <RouterLink
          v-for="document in legalDocuments"
          :key="document.id || document.title"
          :to="{ name: 'LegalDocument', params: { documentId: document.id || document.title } }"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ document.title }}
        </RouterLink>
      </nav>
    </template>
  </AuthLayout>
</template>

<script setup lang="ts">
import { useRegistrationCaptcha } from '@/composables/useRegistrationCaptcha'
import { computed, nextTick, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AuthLayout } from '@/components/layout'
import { PFormField, PInlineAlert, PInput } from '@/components/passion'
import TurnstileWidget from '@/components/CaptchaChallenge.vue'
import { useAuthStore, useAppStore } from '@/stores'
import {
  persistOAuthTokenContext,
  getPublicSettings,
  isOAuthLoginCompletion,
  type PendingOAuthSendVerifyCodeResponse,
  sendPendingOAuthVerifyCode,
  sendVerifyCode,
} from '@/api/auth'
import { apiClient } from '@/api/client'
import { buildAuthErrorMessage } from '@/utils/authError'
import { extractApiErrorCode } from '@/utils/apiError'
import {
  formatRegistrationEmailSuffixWhitelistForMessage,
  isRegistrationEmailSuffixAllowed,
  normalizeRegistrationEmailSuffixWhitelist
} from '@/utils/registrationEmailPolicy'
import {
  clearAllAffiliateReferralCodes,
  loadAffiliateReferralCode,
  oauthAffiliatePayload
} from '@/utils/oauthAffiliate'
import type { LoginAgreementDocument } from '@/types'

const {
  turnstileEnabled, turnstileSiteKey, tencentCaptchaEnabled, tencentCaptchaAppId,
  tencentCaptchaRegion, aliyunCaptchaEnabled, aliyunCaptchaSceneId, aliyunCaptchaPrefix,
  aliyunCaptchaRegion, captchaEnabled, actionCaptchaEnabled, applyCaptchaSettings, refreshChallenge
} = useRegistrationCaptcha()

const { t, locale } = useI18n()

// ==================== Router & Stores ====================

const router = useRouter()
const authStore = useAuthStore()
const appStore = useAppStore()

// ==================== State ====================

const isLoading = ref<boolean>(false)
const isSendingCode = ref<boolean>(false)
const errorMessage = ref<string>('')
const verifyCode = ref<string>('')
const codeFocused = ref<boolean>(false)
const codeInputRef = ref<InstanceType<typeof PInput> | null>(null)
const countdown = ref<number>(0)
const settingsLoaded = ref(false)
const verificationComplete = ref(false)
let countdownTimer: ReturnType<typeof setInterval> | null = null
let verificationAttemptActive = false

// Registration data from sessionStorage
type PendingAuthTokenField = 'pending_auth_token' | 'pending_oauth_token'
type PendingAuthSessionSummary = {
  token: string
  token_field: PendingAuthTokenField
  provider: string
  redirect?: string
}
type PendingOAuthCreateAccountResponse = {
  auth_result?: string
  access_token: string
  refresh_token?: string
  expires_in?: number
  token_type?: string
  provider?: string
  redirect?: string
}

const email = ref<string>('')
const password = ref<string>('')
const initialTurnstileToken = ref<string>('')
const initialTencentCaptchaRandstr = ref<string>('')
const promoCode = ref<string>('')
const invitationCode = ref<string>('')
const affCode = ref<string>('')
const affiliateReferralLocked = ref<boolean>(false)
const pendingAuthToken = ref<string>('')
const pendingAuthTokenField = ref<PendingAuthTokenField>('pending_auth_token')
const pendingProvider = ref<string>('')
const pendingRedirect = ref<string>('')
const pendingAdoptionDecision = ref<{
  adoptDisplayName?: boolean
  adoptAvatar?: boolean
} | null>(null)
const hasRegisterData = ref<boolean>(false)
const legalDocuments = ref<LoginAgreementDocument[]>([])

// Public settings
const siteName = ref<string>('Passion')
const registrationEmailSuffixWhitelist = ref<string[]>([])
// 域名限量注册开关：开启时非白名单域名可注册 1 个账户（由后端判定），前端不做白名单预检。
const emailDomainQuotaEnabled = ref<boolean>(false)

// Turnstile for resend
const turnstileRef = ref<InstanceType<typeof TurnstileWidget> | null>(null)
const createAccountTurnstileRef = ref<InstanceType<typeof TurnstileWidget> | null>(null)
const resendTurnstileToken = ref<string>('')
const resendTencentCaptchaRandstr = ref<string>('')
const createAccountTurnstileToken = ref<string>('')
const createAccountTencentCaptchaRandstr = ref<string>('')
const showResendTurnstile = ref<boolean>(false)
// 动作触发式验证码（腾讯/阿里云）：重发验证码、创建账号时弹窗验证

const errors = ref({
  code: '',
  turnstile: ''
})

const pendingOAuthCreateTurnstileRequired = computed(
  () => isPendingOAuthFlow() && turnstileEnabled.value
)
const pendingOAuthCreateCaptchaEnabled = computed(
  () => isPendingOAuthFlow() && captchaEnabled.value
)
const activeCodeIndex = computed(() => Math.min(verifyCode.value.length, 5))

watch([verifyCode, settingsLoaded], ([value, ready]) => {
  errors.value.code = ''
  if (ready && /^\d{6}$/.test(value)) {
    void handleVerify()
  }
})

// ==================== Lifecycle ====================

onMounted(async () => {
  const activePendingSession = authStore.pendingAuthSession as PendingAuthSessionSummary | null
  let verificationCodeExpiresAt: number | null = null

  // Load registration data from sessionStorage
  const registerDataStr = sessionStorage.getItem('register_data')
  if (registerDataStr) {
    try {
      const registerData = JSON.parse(registerDataStr)
      if (
        typeof registerData.verification_code_expires_at === 'number' &&
        Number.isFinite(registerData.verification_code_expires_at) &&
        registerData.verification_code_expires_at > 0
      ) {
        verificationCodeExpiresAt = registerData.verification_code_expires_at
      }
      email.value = registerData.email || ''
      password.value = registerData.password || ''
      initialTurnstileToken.value =
        registerData.tencent_captcha_ticket || registerData.turnstile_token || ''
      initialTencentCaptchaRandstr.value = registerData.tencent_captcha_randstr || ''
      promoCode.value = registerData.promo_code || ''
      invitationCode.value = registerData.invitation_code || ''
      affiliateReferralLocked.value = registerData.affiliate_referral_locked === true
      affCode.value = affiliateReferralLocked.value
        ? ''
        : registerData.aff_code || loadAffiliateReferralCode()
      if (affiliateReferralLocked.value) {
        clearAllAffiliateReferralCodes()
      }
      pendingAuthToken.value = registerData.pending_auth_token || activePendingSession?.token || ''
      pendingAuthTokenField.value = registerData.pending_auth_token_field || activePendingSession?.token_field || 'pending_auth_token'
      pendingProvider.value = registerData.pending_provider || activePendingSession?.provider || ''
      pendingRedirect.value = registerData.pending_redirect || activePendingSession?.redirect || ''
      pendingAdoptionDecision.value = registerData.pending_adoption_decision
        ? {
            adoptDisplayName: registerData.pending_adoption_decision.adopt_display_name === true,
            adoptAvatar: registerData.pending_adoption_decision.adopt_avatar === true
          }
        : null
      hasRegisterData.value = !!(email.value && password.value)
    } catch {
      hasRegisterData.value = false
    }
  } else if (activePendingSession) {
    pendingAuthToken.value = activePendingSession.token
    pendingAuthTokenField.value = activePendingSession.token_field
    pendingProvider.value = activePendingSession.provider
    pendingRedirect.value = activePendingSession.redirect || ''
  }

  if (hasRegisterData.value) {
    await nextTick()
    codeInputRef.value?.focus()
  }

  // Load public settings
  try {
    const settings = await getPublicSettings('registration')
    applyCaptchaSettings(settings)
    siteName.value = settings.site_name || 'Passion'
    registrationEmailSuffixWhitelist.value = normalizeRegistrationEmailSuffixWhitelist(
      settings.registration_email_suffix_whitelist || []
    )
    emailDomainQuotaEnabled.value = settings.registration_email_domain_quota_enabled === true
    legalDocuments.value = settings.login_agreement_enabled && Array.isArray(settings.login_agreement_documents)
      ? settings.login_agreement_documents.filter((document) => document.title?.trim())
      : []
  } catch (error) {
    console.error('Failed to load public settings:', error)
  } finally {
    settingsLoaded.value = true
  }

  // New registrations send on Continue; preserve the countdown across refreshes.
  if (hasRegisterData.value) {
    if (!isPendingOAuthFlow() && verificationCodeExpiresAt !== null) {
      startCountdown(Math.max(0, Math.ceil((verificationCodeExpiresAt - Date.now()) / 1000)))
    } else {
      await sendCode()
    }
  }
})

onUnmounted(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
})

// ==================== Countdown ====================

function startCountdown(seconds: number): void {
  countdown.value = seconds

  if (countdownTimer) {
    clearInterval(countdownTimer)
  }

  countdownTimer = setInterval(() => {
    if (countdown.value > 0) {
      countdown.value--
    } else {
      if (countdownTimer) {
        clearInterval(countdownTimer)
        countdownTimer = null
      }
    }
  }, 1000)
}

// ==================== Turnstile Handlers ====================

function onTurnstileVerify(token: string, randstr = ''): void {
  resendTurnstileToken.value = token
  resendTencentCaptchaRandstr.value = randstr
  errors.value.turnstile = ''
}

function onTurnstileExpire(): void {
  resendTurnstileToken.value = ''
  resendTencentCaptchaRandstr.value = ''
  errors.value.turnstile = t('auth.turnstileExpired')
}

function onTurnstileError(): void {
  resendTurnstileToken.value = ''
  resendTencentCaptchaRandstr.value = ''
  errors.value.turnstile = t('auth.turnstileFailed')
}

function onCreateAccountTurnstileVerify(token: string, randstr = ''): void {
  createAccountTurnstileToken.value = token
  createAccountTencentCaptchaRandstr.value = randstr
  errors.value.turnstile = ''
  if (verifyCode.value.length === 6) void handleVerify()
}

function onCreateAccountTurnstileExpire(): void {
  createAccountTurnstileToken.value = ''
  createAccountTencentCaptchaRandstr.value = ''
  errors.value.turnstile = t('auth.turnstileExpired')
}

function onCreateAccountTurnstileError(): void {
  createAccountTurnstileToken.value = ''
  createAccountTencentCaptchaRandstr.value = ''
  errors.value.turnstile = t('auth.turnstileFailed')
}

function resetCreateAccountTurnstile(): void {
  createAccountTurnstileToken.value = ''
  createAccountTencentCaptchaRandstr.value = ''
  createAccountTurnstileRef.value?.reset()
}

async function acquireResendActionProof(): Promise<boolean> {
  if (!actionCaptchaEnabled.value) return true

  const proof = await turnstileRef.value?.verifyAction()
  if (!proof) return false

  resendTurnstileToken.value = proof.token
  resendTencentCaptchaRandstr.value = proof.randstr
  return true
}

async function acquireCreateAccountActionProof(): Promise<boolean> {
  if (!isPendingOAuthFlow() || !actionCaptchaEnabled.value) return true

  const proof = await createAccountTurnstileRef.value?.verifyAction()
  if (!proof) return false

  createAccountTurnstileToken.value = proof.token
  createAccountTencentCaptchaRandstr.value = proof.randstr
  return true
}

function isPendingOAuthFlow(): boolean {
  return Boolean(pendingProvider.value.trim())
}

// 域名限量注册开启时交由后端按额度判定；pending OAuth / 换绑流程沿用后端策略，前端不预检。
function shouldBypassRegistrationEmailPolicy(): boolean {
  return (
    emailDomainQuotaEnabled.value || isPendingOAuthFlow() || Boolean(pendingAuthToken.value.trim())
  )
}

function resolvePendingOAuthCallbackRoute(provider: string): string {
  switch (provider.trim().toLowerCase()) {
    case 'linuxdo':
      return '/auth/linuxdo/callback'
    case 'oidc':
      return '/auth/oidc/callback'
    case 'wechat':
      return '/auth/wechat/callback'
    default:
      return '/auth/callback'
  }
}

function isPendingOAuthSessionResponse(data: PendingOAuthCreateAccountResponse): boolean {
  return data.auth_result === 'pending_session'
}

function getPendingOAuthSendCodeSessionResponse(
  data: PendingOAuthSendVerifyCodeResponse,
): PendingOAuthSendVerifyCodeResponse | null {
  return data.auth_result === 'pending_session' ? data : null
}

function persistPendingOAuthSession(provider: string, redirect?: string): void {
  authStore.setPendingAuthSession({
    token: pendingAuthToken.value,
    token_field: pendingAuthTokenField.value,
    provider: provider.trim() || pendingProvider.value.trim(),
    redirect: redirect || pendingRedirect.value || undefined,
  })
}

// ==================== Send Code ====================

async function sendCode(): Promise<void> {
  isSendingCode.value = true
  errorMessage.value = ''
  let requestSucceeded = false
  let captchaProofUsed = false
  let verificationCodeExpiresAt: number | undefined

  try {
    if (!shouldBypassRegistrationEmailPolicy() && !isRegistrationEmailSuffixAllowed(email.value, registrationEmailSuffixWhitelist.value)) {
      errorMessage.value = buildEmailSuffixNotAllowedMessage()
      return
    }

    const requestPayload = {
      email: email.value,
      [pendingAuthTokenField.value]: pendingAuthToken.value || undefined,
      // 优先使用重发时新获取的 token（因为初始 token 可能已被使用）
      turnstile_token:
        turnstileEnabled.value || aliyunCaptchaEnabled.value
          ? resendTurnstileToken.value || initialTurnstileToken.value || undefined
          : undefined,
      tencent_captcha_ticket: tencentCaptchaEnabled.value
        ? resendTurnstileToken.value || initialTurnstileToken.value || undefined
        : undefined,
      tencent_captcha_randstr: tencentCaptchaEnabled.value
        ? resendTencentCaptchaRandstr.value || initialTencentCaptchaRandstr.value || undefined
        : undefined
    } as Parameters<typeof sendVerifyCode>[0]
    captchaProofUsed = Boolean(
      requestPayload.turnstile_token || requestPayload.tencent_captcha_ticket
    )
    const response = isPendingOAuthFlow()
      ? await sendPendingOAuthVerifyCode(requestPayload)
      : await sendVerifyCode(requestPayload)
    requestSucceeded = true

    const pendingSendCodeSession = isPendingOAuthFlow()
      ? getPendingOAuthSendCodeSessionResponse(response as PendingOAuthSendVerifyCodeResponse)
      : null
    if (pendingSendCodeSession) {
      sessionStorage.removeItem('register_data')
      persistPendingOAuthSession(
        pendingSendCodeSession.provider || pendingProvider.value,
        pendingSendCodeSession.redirect,
      )
      await router.push(
        resolvePendingOAuthCallbackRoute(pendingSendCodeSession.provider || pendingProvider.value),
      )
      return
    }

    startCountdown(response.countdown)
    if (!isPendingOAuthFlow()) {
      verificationCodeExpiresAt = Date.now() + response.countdown * 1000
    }

    showResendTurnstile.value = false
  } catch (error: unknown) {
    if (await refreshChallenge(error) && turnstileEnabled.value) showResendTurnstile.value = true
    errorMessage.value = buildRegistrationErrorMessage(error, t('auth.sendCodeFailed'))
  } finally {
    if (captchaProofUsed || verificationCodeExpiresAt !== undefined) {
      persistRegistrationVerification(verificationCodeExpiresAt)
    }
    if (captchaProofUsed) {
      initialTurnstileToken.value = ''
      initialTencentCaptchaRandstr.value = ''
      resendTurnstileToken.value = ''
      resendTencentCaptchaRandstr.value = ''
      turnstileRef.value?.reset()
      if (!requestSucceeded && turnstileEnabled.value) {
        showResendTurnstile.value = true
      }
    }
    isSendingCode.value = false
  }
}

function persistRegistrationVerification(expiresAt?: number): void {
  const registerDataStr = sessionStorage.getItem('register_data')
  if (!registerDataStr) return

  try {
    const registerData = JSON.parse(registerDataStr) as Record<string, unknown>
    if (expiresAt !== undefined) {
      registerData.verification_code_expires_at = expiresAt
    }
    delete registerData.turnstile_token
    delete registerData.tencent_captcha_ticket
    delete registerData.tencent_captcha_randstr
    sessionStorage.setItem('register_data', JSON.stringify(registerData))
  } catch {
    // Invalid registration state is handled by the existing onMounted parser.
  }
}

// ==================== Handlers ====================

async function handleResendCode(): Promise<void> {
  if (isSendingCode.value || isLoading.value || countdown.value > 0) return

  // Turnstile stays staged; Tencent is acquired from this action.
  if (turnstileEnabled.value && !showResendTurnstile.value) {
    showResendTurnstile.value = true
    return
  }

  if (turnstileEnabled.value && !resendTurnstileToken.value) {
    errors.value.turnstile = t('auth.completeVerification')
    return
  }

  if (!(await acquireResendActionProof())) {
    return
  }

  await sendCode()
}

function validateForm(): boolean {
  errors.value.code = ''

  if (!verifyCode.value.trim()) {
    errors.value.code = t('auth.codeRequired')
    return false
  }

  if (!/^\d{6}$/.test(verifyCode.value.trim())) {
    errors.value.code = t('auth.invalidCode')
    return false
  }

  return true
}

async function handleVerify(): Promise<void> {
  if (verificationAttemptActive || verificationComplete.value || !hasRegisterData.value || !settingsLoaded.value) return

  verificationAttemptActive = true
  errorMessage.value = ''

  try {
    if (!validateForm()) return

    if (!shouldBypassRegistrationEmailPolicy() && !isRegistrationEmailSuffixAllowed(email.value, registrationEmailSuffixWhitelist.value)) {
      errorMessage.value = buildEmailSuffixNotAllowedMessage()
      return
    }

    if (pendingOAuthCreateTurnstileRequired.value && !createAccountTurnstileToken.value) {
      errors.value.turnstile = t('auth.completeVerification')
      return
    }

    if (!(await acquireCreateAccountActionProof())) return

    isLoading.value = true

    if (isPendingOAuthFlow()) {
      const payload: Record<string, unknown> = {
        email: email.value,
        password: password.value,
        verify_code: verifyCode.value.trim(),
        ...((turnstileEnabled.value || aliyunCaptchaEnabled.value) &&
        createAccountTurnstileToken.value
          ? { turnstile_token: createAccountTurnstileToken.value }
          : {}),
        ...(tencentCaptchaEnabled.value && createAccountTurnstileToken.value
          ? {
              tencent_captcha_ticket: createAccountTurnstileToken.value,
              tencent_captcha_randstr: createAccountTencentCaptchaRandstr.value
          }
          : {}),
        ...oauthAffiliatePayload(
          affiliateReferralLocked.value ? '' : affCode.value || loadAffiliateReferralCode()
        ),
      }
      if (invitationCode.value) {
        payload.invitation_code = invitationCode.value
      }
      if (pendingAdoptionDecision.value?.adoptDisplayName !== undefined) {
        payload.adopt_display_name = pendingAdoptionDecision.value.adoptDisplayName
      }
      if (pendingAdoptionDecision.value?.adoptAvatar !== undefined) {
        payload.adopt_avatar = pendingAdoptionDecision.value.adoptAvatar
      }

      const { data } = await apiClient.post<PendingOAuthCreateAccountResponse>(
        '/auth/oauth/pending/create-account',
        payload
      )
      if (isPendingOAuthSessionResponse(data)) {
        verificationComplete.value = true
        sessionStorage.removeItem('register_data')
        persistPendingOAuthSession(data.provider || pendingProvider.value, data.redirect)
        await router.push(resolvePendingOAuthCallbackRoute(data.provider || pendingProvider.value))
        return
      }
      if (!isOAuthLoginCompletion(data)) {
        throw new Error(t('auth.verifyFailed'))
      }

      persistOAuthTokenContext(data)
      await authStore.setToken(data.access_token)
      authStore.clearPendingAuthSession?.()
    } else {
      // Register with verification code
      await authStore.register({
        email: email.value,
        password: password.value,
        verify_code: verifyCode.value.trim(),
        turnstile_token:
          turnstileEnabled.value || aliyunCaptchaEnabled.value
            ? initialTurnstileToken.value || undefined
            : undefined,
        tencent_captcha_ticket: tencentCaptchaEnabled.value ? initialTurnstileToken.value || undefined : undefined,
        tencent_captcha_randstr: tencentCaptchaEnabled.value ? initialTencentCaptchaRandstr.value || undefined : undefined,
        promo_code: promoCode.value || undefined,
        invitation_code: invitationCode.value || undefined,
        ...(!affiliateReferralLocked.value && affCode.value ? { aff_code: affCode.value } : {})
      })
    }

    // Clear session data
    verificationComplete.value = true
    sessionStorage.removeItem('register_data')
    clearAllAffiliateReferralCodes()

    // Show success toast
    appStore.showSuccess(t('auth.accountCreatedSuccess', { siteName: siteName.value }))

    // Redirect to dashboard
    await router.push(pendingRedirect.value || '/dashboard')
  } catch (error: unknown) {
    if (await refreshChallenge(error) && turnstileEnabled.value) showResendTurnstile.value = true
    errorMessage.value = buildRegistrationErrorMessage(error, t('auth.verifyFailed'))
  } finally {
    initialTurnstileToken.value = ''
    initialTencentCaptchaRandstr.value = ''
    if (pendingOAuthCreateCaptchaEnabled.value) {
      resetCreateAccountTurnstile()
    }
    isLoading.value = false
    verificationAttemptActive = false
    if (errorMessage.value) {
      await nextTick()
      codeInputRef.value?.focus()
      codeInputRef.value?.select()
    }
  }
}

function handleBack(): void {
  // Clear session data
  sessionStorage.removeItem('register_data')

  // Go back to registration
  router.push('/register')
}

function handleVerificationCodeInput(value: string): void {
  const cleaned = (value || '').replace(/\D/g, '').slice(0, 6)
  if (cleaned !== value) verifyCode.value = cleaned
}

function handleCodePaste(event: ClipboardEvent): void {
  verifyCode.value = (event.clipboardData?.getData('text') || '').replace(/\D/g, '').slice(0, 6)
}

function buildEmailSuffixNotAllowedMessage(): string {
  const normalizedWhitelist = normalizeRegistrationEmailSuffixWhitelist(
    registrationEmailSuffixWhitelist.value
  )
  if (normalizedWhitelist.length === 0) {
    return t('auth.emailSuffixNotAllowed')
  }
  const separator = String(locale.value || '').toLowerCase().startsWith('zh') ? '、' : ', '
  return t('auth.emailSuffixNotAllowedWithAllowed', {
    suffixes: formatRegistrationEmailSuffixWhitelistForMessage(normalizedWhitelist, {
      separator,
      more: (count) => t('auth.emailSuffixAllowedMore', { count })
    })
  })
}

function buildRegistrationErrorMessage(error: unknown, fallback: string): string {
  const code = extractApiErrorCode(error)
  if (code === 'EMAIL_EXISTS') {
    return t('auth.emailAlreadyRegistered')
  }
  if (code === 'QQ_EMAIL_NUMERIC_REQUIRED') {
    return t('auth.qqEmailNumericRequired')
  }
  if (code === 'REGISTRATION_NOT_ALLOWED' || code === 'REGISTRATION_COOLDOWN' || code === 'REGISTRATION_CAPTCHA_REQUIRED' || code === 'REGISTRATION_CAPTCHA_UNAVAILABLE') {
    return t(`auth.errors.${code}`)
  }
  if (code === 'EMAIL_DOMAIN_REGISTRATION_LIMIT') {
    return t('auth.emailDomainRegistrationLimit')
  }
  if (extractApiErrorCode(error) === 'EMAIL_BLOCKED') {
    return t('auth.errors.EMAIL_BLOCKED')
  }
  return buildAuthErrorMessage(error, { fallback })
}
</script>

<style scoped>
.auth-verify-sent {
  margin: 0;
  text-align: center;
  overflow-wrap: anywhere;
  color: var(--p-color-text-secondary);
  font-size: 14px;
  line-height: 22px;
}

.auth-verify-email {
  color: var(--p-color-text);
  font-weight: 600;
  overflow-wrap: anywhere;
}

.auth-verify-form {
  display: grid;
  gap: 24px;
  margin-top: 32px;
}

.auth-verify-code-field {
  display: grid;
  gap: 0;
  min-width: 0;
}

.auth-verify-code-field :deep(> label),
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.sr-only:not(:focus):not(:active) {
  clip-path: inset(50%);
}

.sr-only:focus-visible {
  position: static;
  width: auto;
  height: auto;
  margin: 0;
  clip-path: none;
}

.auth-verify-code-field :deep(> .p-help:not(.p-danger)) {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
}

.auth-verify-code-control {
  position: relative;
  min-width: 0;
}

.auth-verify-code-cells {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 8px;
}

.auth-verify-code-cell {
  position: relative;
  display: grid;
  place-items: center;
  min-width: 0;
  height: 48px;
  border: 1px solid var(--public-rule);
  border-radius: 6px;
  background: var(--public-input-surface);
  color: var(--public-input-text);
  font-size: 20px;
  font-weight: 500;
  line-height: 24px;
  transition: border-color 120ms ease, box-shadow 120ms ease;
}

.auth-verify-code-cell.is-active {
  border-color: var(--p-color-input-focus);
  box-shadow: var(--p-control-focus-shadow);
}

.auth-verify-code-cell.is-active::after {
  width: 1px;
  height: 20px;
  background: var(--p-color-input-focus);
  content: '';
  animation: auth-verify-caret 1s steps(2, start) infinite;
}

.auth-verify-code-control.is-invalid .auth-verify-code-cell {
  border-color: var(--p-color-danger);
}

.auth-verify-code-control.is-invalid.is-focused .auth-verify-code-cell.is-active {
  box-shadow: inset 0 0 0 1px var(--p-color-danger);
}

.auth-verify-form .auth-verify-code-control :deep(.p-input),
.auth-verify-form .auth-verify-code-control :deep(.p-input:hover),
.auth-verify-form .auth-verify-code-control :deep(.p-input:focus-within) {
  position: absolute;
  inset: 0;
  z-index: 1;
  width: 100%;
  height: 48px;
  min-height: 48px;
  padding: 0;
  border: 0;
  background: transparent;
  box-shadow: none;
  cursor: text;
}

.auth-verify-form .auth-verify-code-control :deep(.p-input input),
.auth-verify-form .auth-verify-code-control :deep(.p-input input:autofill),
.auth-verify-form .auth-verify-code-control :deep(.p-input input:-webkit-autofill) {
  width: 100%;
  height: 48px;
  min-height: 48px;
  padding: 0;
  color: transparent;
  caret-color: transparent;
  background: transparent;
  box-shadow: none;
  cursor: text;
  -webkit-text-fill-color: transparent;
}

.auth-verify-status {
  margin: -12px 0 -12px;
  color: var(--p-color-text-secondary);
  text-align: center;
  font-size: 13px;
  line-height: 20px;
}

.auth-verify-options {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 0 8px;
  margin-top: -12px;
  color: var(--p-color-text-secondary);
  text-align: center;
  font-size: 13px;
  line-height: 20px;
}

.auth-verify-option-separator { color: var(--p-color-border-control); }
.auth-verify-countdown { min-height: 44px; display: inline-flex; align-items: center; }

.auth-verify-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  border: 0;
  padding: 0 8px;
  background: transparent;
  color: var(--p-color-text-secondary);
  font: inherit;
  cursor: pointer;
  transition: color 120ms ease;
}

.auth-verify-action:hover:not(:disabled) {
  color: var(--public-ink);
}

.auth-verify-action:focus-visible {
  outline: 2px solid var(--p-color-focus);
  outline-offset: 2px;
  border-radius: 4px;
}

.auth-verify-action:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.auth-verify-change {
  min-height: 44px;
  padding-inline: 0;
}

.auth-verify-retry { justify-self: center; margin-top: -12px; color: var(--p-color-brand); }

.auth-verify-options .auth-verify-resend {
  min-height: 44px;
  margin: 0;
  padding-inline: 0;
  color: var(--p-color-text-secondary);
}

.auth-verify-form > :deep(.p-inline-alert) {
  margin: 0;
}

@media (forced-colors: active) {
  .auth-verify-code-cell { border-color: CanvasText; }
  .auth-verify-code-cell.is-active { outline: 2px solid Highlight; }
}

@keyframes auth-verify-caret {
  to { visibility: hidden; }
}

@media (max-width: 639px) {
  .auth-verify-form { margin-top: 30px; }
  .auth-verify-code-cells { gap: 8px; }
  .auth-verify-options { column-gap: 6px; }
}

@media (prefers-reduced-motion: reduce) {
  .auth-verify-code-cell,
  .auth-verify-action { transition: none; }
  .auth-verify-code-cell.is-active::after { animation: none; }
}
</style>
