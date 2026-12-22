<template>
  <AuthLayout appearance="register">
    <template #header-action><RouterLink to="/login" class="entry-switch">{{ t('auth.signIn') }}</RouterLink></template>
    <PInlineAlert v-if="!registrationEnabled && settingsLoaded" tone="warning">{{ t('auth.registrationDisabled') }}</PInlineAlert>
    <form v-else v-show="emailFormVisible" id="register-email" class="entry-form" :aria-busy="isLoading" @submit.prevent="handleRegister">
      <PFormField id="email" v-slot="field" class="entry-input" :label="t('auth.emailLabel')" :error="errors.email" :help="emailHint">
        <PInput :id="field.controlId" v-model="formData.email" autocomplete="email" required type="email"
          ref="emailInput"
          :disabled="registrationActionDisabled" :aria-invalid="field.invalid" :aria-describedby="field.describedBy"
          :placeholder="t('auth.emailPlaceholder')" />
      </PFormField>
      <PFormField id="password" v-slot="field" class="entry-input" :label="t('auth.passwordLabel')" :error="errors.password">
        <PInput :id="field.controlId" v-model="formData.password" :type="showPassword ? 'text' : 'password'"
          required autocomplete="new-password" :disabled="registrationActionDisabled" :aria-invalid="field.invalid"
          :aria-describedby="field.describedBy" :placeholder="t('home.entry.newPassword')">
          <template #suffix>
            <PIconButton :icon="showPassword ? 'eyeOff' : 'eye'" :label="t(showPassword ? 'auth.hidePassword' : 'auth.showPassword')"
              aria-controls="password" :aria-pressed="showPassword" :disabled="registrationActionDisabled" @click="showPassword = !showPassword" />
          </template>
        </PInput>
      </PFormField>
      <PFormField id="confirmPassword" v-slot="field" class="entry-input" :label="t('auth.confirmPassword')" :error="errors.confirmPassword">
        <PInput :id="field.controlId" v-model="confirmPassword" :type="showConfirmPassword ? 'text' : 'password'"
          required autocomplete="new-password" :disabled="registrationActionDisabled" :aria-invalid="field.invalid"
          :aria-describedby="field.describedBy" :placeholder="t('auth.confirmPasswordPlaceholder')">
          <template #suffix>
            <PIconButton :icon="showConfirmPassword ? 'eyeOff' : 'eye'" :label="t(showConfirmPassword ? 'auth.hidePassword' : 'auth.showPassword')"
              aria-controls="confirmPassword" :aria-pressed="showConfirmPassword" :disabled="registrationActionDisabled"
              @click="showConfirmPassword = !showConfirmPassword" />
          </template>
        </PInput>
      </PFormField>
      <PFormField v-if="invitationCodeEnabled" id="invitation_code" v-slot="field" required :label="t('auth.invitationCodeLabel')"
        :error="errors.invitation_code || (invitationValidation.invalid ? invitationValidation.message : '')"
        :help="invitationValidation.valid ? t('auth.invitationCodeValid') : ''">
        <PInput :id="field.controlId" v-model="formData.invitation_code" :disabled="registrationActionDisabled"
          :aria-invalid="field.invalid" :aria-describedby="field.describedBy" aria-required="true"
          :placeholder="t('auth.invitationCodePlaceholder')" @input="handleInvitationCodeInput">
          <template #suffix>
            <PSpinner v-if="invitationValidating" :label="t('auth.invitationCodeValidating')" announce />
            <PIcon v-else-if="invitationValidation.valid" name="checkCircle" data-tone="success" />
          </template>
        </PInput>
      </PFormField>
      <PFormField v-else-if="affiliateEnabled && !affiliateReferralResolving && !affiliateReferralLocked"
        id="affiliate_code" v-slot="field" data-testid="affiliate-invitation-field"
        :label="`${t('auth.invitationCodeLabel')} (${t('common.optional')})`">
        <PInput v-model="formData.aff_code" :id="field.controlId" :disabled="registrationActionDisabled"
          :aria-invalid="!!affiliateReferralError" :aria-describedby="affiliateReferralError ? 'referral-error' : undefined"
          :placeholder="t('auth.invitationCodePlaceholder')" />
        <span v-if="affiliateReferralError" id="referral-error" data-testid="affiliate-referral-error" role="alert" class="p-danger">
          {{ affiliateReferralError }}
        </span>
      </PFormField>
      <PFormField v-if="promoCodeEnabled" id="promo_code" v-slot="field" :label="`${t('auth.promoCodeLabel')} (${t('common.optional')})`"
        :error="promoValidation.invalid ? promoValidation.message : ''"
        :help="promoValidation.valid ? t('auth.promoCodeValid', { amount: promoValidation.bonusAmount?.toFixed(2) }) : ''">
        <PInput :id="field.controlId" v-model="formData.promo_code" :disabled="registrationActionDisabled"
          :aria-invalid="field.invalid" :aria-describedby="field.describedBy" :placeholder="t('auth.promoCodePlaceholder')" @input="handlePromoCodeInput">
          <template #suffix>
            <PSpinner v-if="promoValidating" :label="t('auth.promoCodeValidating')" announce />
            <PIcon v-else-if="promoValidation.valid" name="checkCircle" data-tone="success" />
          </template>
        </PInput>
      </PFormField>
    </form>
    <div v-if="showOAuthLogin && registrationEnabled" v-show="!emailStep" class="entry-providers">
      <EmailOAuthButtons
        stacked
        :disabled="registrationActionDisabled"
        :aff-code="formData.aff_code"
        :affiliate-referral-locked="affiliateReferralLocked"
        :allow-route-affiliate-fallback="affiliateReferralLegacyFallback"
        :promo-code="formData.promo_code"
        :github-enabled="githubOAuthEnabled"
        :google-enabled="googleOAuthEnabled"
        :show-divider="false"
        @start="handleOAuthStart"
      />

      <div v-if="showOtherProviders || (!githubOAuthEnabled && !googleOAuthEnabled)" class="entry-provider-stack">
        <LinuxDoOAuthSection v-if="linuxdoOAuthEnabled" :disabled="registrationActionDisabled"
          :aff-code="formData.aff_code" :affiliate-referral-locked="affiliateReferralLocked"
          :allow-route-affiliate-fallback="affiliateReferralLegacyFallback" :promo-code="formData.promo_code"
          :show-divider="false" @start="handleOAuthStart" />
        <WechatOAuthSection v-if="wechatOAuthEnabled" :disabled="registrationActionDisabled"
          :aff-code="formData.aff_code" :affiliate-referral-locked="affiliateReferralLocked"
          :allow-route-affiliate-fallback="affiliateReferralLegacyFallback"
          :show-divider="false" @start="handleOAuthStart" />
        <OidcOAuthSection v-if="oidcOAuthEnabled" :disabled="registrationActionDisabled"
          :provider-name="oidcOAuthProviderName" :aff-code="formData.aff_code"
          :affiliate-referral-locked="affiliateReferralLocked" :allow-route-affiliate-fallback="affiliateReferralLegacyFallback"
          :show-divider="false" @start="handleOAuthStart" />
      </div>
      <button v-if="(githubOAuthEnabled || googleOAuthEnabled) && (linuxdoOAuthEnabled || wechatOAuthEnabled || oidcOAuthEnabled)"
        type="button" class="entry-text-button" :aria-expanded="showOtherProviders" @click="showOtherProviders = !showOtherProviders">
        {{ t(showOtherProviders ? 'home.entry.fewerOptions' : 'home.entry.moreRegistrationOptions') }}
      </button>
    </div>
    <button v-if="registrationEnabled && showOAuthLogin && !emailStep" ref="emailContinue" type="button" class="entry-text-button entry-email-link"
      data-testid="register-email-continue" :disabled="isLoading || !settingsLoaded || affiliateReferralResolving" @click="openEmailForm">
      {{ t('home.entry.emailContinue') }}<PIcon name="arrowRight" size="small" />
    </button>
    <div v-if="registrationEnabled && captchaEnabled" class="entry-agreement" data-testid="registration-turnstile">
      <TurnstileWidget ref="turnstileRef" :turnstile-enabled="turnstileEnabled" :turnstile-site-key="turnstileSiteKey"
        :tencent-enabled="tencentCaptchaEnabled" :tencent-app-id="tencentCaptchaAppId" :tencent-region="tencentCaptchaRegion"
        :aliyun-enabled="aliyunCaptchaEnabled" :aliyun-scene-id="aliyunCaptchaSceneId" :aliyun-prefix="aliyunCaptchaPrefix"
        :aliyun-region="aliyunCaptchaRegion" @verify="onTurnstileVerify" @expire="onTurnstileExpire" @error="onTurnstileError" />
    </div>
    <PInlineAlert v-if="errors.turnstile || errorMessage" class="entry-agreement" tone="danger" urgent>{{ errors.turnstile || errorMessage }}</PInlineAlert>
    <div v-if="registrationEnabled && loginAgreementEnabled && (loginAgreementMode === 'checkbox' || !agreementAccepted)" class="entry-agreement">
      <LoginAgreementPrompt :accepted="agreementAccepted" :documents="loginAgreementDocuments" :mode="loginAgreementMode"
        :updated-at="loginAgreementUpdatedAt" :visible="showAgreementModal" @accept="acceptLoginAgreement"
        @reject="rejectLoginAgreement" @open="showAgreementModal = true" />
    </div>
    <PButton v-if="registrationEnabled && emailFormVisible" form="register-email" type="submit" variant="primary"
      class="entry-submit" :loading="isLoading" :disabled="registrationActionDisabled || (turnstileEnabled && !turnstileToken)">
      {{ isLoading ? t('auth.processing') : emailVerifyEnabled ? t('auth.continue') : t('auth.createAccount') }}
    </PButton>
    <button v-if="registrationEnabled && emailStep" type="button" class="entry-text-button entry-email-back"
      data-testid="register-email-back" :disabled="isLoading" @click="closeEmailForm">
      <PIcon name="arrowLeft" size="small" />{{ t('home.entry.otherMethods') }}
    </button>
    <template #footer>
      {{ t('auth.alreadyHaveAccount') }} <RouterLink to="/login">{{ t('auth.signIn') }}</RouterLink>
    </template>
  </AuthLayout>
</template>

<script setup lang="ts">
import { useRegistrationCaptcha } from '@/composables/useRegistrationCaptcha'
import { computed, ref, reactive, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AuthLayout } from '@/components/layout'
import LinuxDoOAuthSection from '@/components/auth/LinuxDoOAuthSection.vue'
import OidcOAuthSection from '@/components/auth/OidcOAuthSection.vue'
import WechatOAuthSection from '@/components/auth/WechatOAuthSection.vue'
import EmailOAuthButtons from '@/components/auth/EmailOAuthButtons.vue'
import LoginAgreementPrompt from '@/components/auth/LoginAgreementPrompt.vue'
import { PButton, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PSpinner } from '@/components/passion'
import TurnstileWidget from '@/components/CaptchaChallenge.vue'
import { useAuthStore, useAppStore } from '@/stores'
import {
  buildOAuthLoginStartURL,
  getAffiliateReferralStatus,
  getPublicSettings,
  isWeChatWebOAuthEnabled,
  resolveAffiliateReferral,
  sendVerifyCode,
  startOAuthLogin,
  type OAuthLoginStart,
  validatePromoCode,
  validateInvitationCode
} from '@/api/auth'
import { buildAuthErrorMessage } from '@/utils/authError'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import {
  formatRegistrationEmailSuffixWhitelistForMessage,
  isNumericQQRegistrationEmail,
  isRegistrationEmailSuffixAllowed,
  normalizeRegistrationEmailSuffixWhitelist
} from '@/utils/registrationEmailPolicy'
import {
  clearAffiliateReferralCode,
  confirmAffiliateReferralLock,
  loadAffiliateReferralCode,
  pickOAuthAffiliateCode,
  resolveAffiliateReferralCode
} from '@/utils/oauthAffiliate'
import type { LoginAgreementDocument } from '@/types'

const {
  turnstileEnabled, turnstileSiteKey, tencentCaptchaEnabled, tencentCaptchaAppId,
  tencentCaptchaRegion, aliyunCaptchaEnabled, aliyunCaptchaSceneId, aliyunCaptchaPrefix,
  aliyunCaptchaRegion, captchaEnabled, actionCaptchaEnabled, applyCaptchaSettings, refreshChallenge
} = useRegistrationCaptcha()

const { t, locale } = useI18n()
const LOGIN_AGREEMENT_STORAGE_KEY = 'sub2api_login_agreement_consent'

// ==================== Router & Stores ====================

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const appStore = useAppStore()

// ==================== State ====================

const isLoading = ref<boolean>(false)
const settingsLoaded = ref<boolean>(false)
const errorMessage = ref<string>('')
const emailStep = ref(false)
const emailInput = ref<InstanceType<typeof PInput> | null>(null)
const emailContinue = ref<HTMLButtonElement | null>(null)
const showOtherProviders = ref(false)

async function openEmailForm() {
  emailStep.value = true
  await nextTick()
  emailInput.value?.focus()
}
async function closeEmailForm() {
  emailStep.value = false
  showPassword.value = false
  showConfirmPassword.value = false
  await nextTick()
  emailContinue.value?.focus()
}

const showPassword = ref<boolean>(false)
const affiliateReferralLocked = ref<boolean>(false)
const affiliateReferralResolving = ref<boolean>(true)
const affiliateReferralError = ref<string>('')
const affiliateReferralLegacyFallback = ref<boolean>(false)
let affiliateReferralRequestGeneration = 0
const showConfirmPassword = ref<boolean>(false)
const confirmPassword = ref('')

// Public settings
const registrationEnabled = ref<boolean>(true)
const emailVerifyEnabled = ref<boolean>(false)
// Public settings are injected into the app store before Vue mounts. Use that
// value for the first render so a disabled promo-code field never flashes
// while the async settings request is still in flight. If injection is
// unavailable, fail closed until the request explicitly enables the field.
const promoCodeEnabled = ref<boolean>(
  appStore.cachedPublicSettings?.promo_code_enabled === true
)
const invitationCodeEnabled = ref<boolean>(false)
const affiliateEnabled = ref<boolean>(false)
const siteName = ref<string>('Passion')
const linuxdoOAuthEnabled = ref<boolean>(false)
const wechatOAuthEnabled = ref<boolean>(false)
const oidcOAuthEnabled = ref<boolean>(false)
const oidcOAuthProviderName = ref<string>('OIDC')
const githubOAuthEnabled = ref<boolean>(false)
const googleOAuthEnabled = ref<boolean>(false)
const registrationEmailSuffixWhitelist = ref<string[]>([])
const registrationQQNumericOnly = ref<boolean>(false)
const emailHint = computed(() => {
  if (registrationQQNumericOnly.value) return t('auth.qqEmailNumericRequired')
  if (emailDomainQuotaEnabled.value) return ''
  const suffixes = registrationEmailSuffixWhitelist.value
  return suffixes.length > 0 && suffixes.length <= 3 ? t('home.entry.emailHint', { suffixes: suffixes.join(', ') }) : ''
})
// 域名限量注册开关：开启时非白名单域名可注册 1 个账户（由后端判定），前端不做白名单预检。
const emailDomainQuotaEnabled = ref<boolean>(false)
const loginAgreementEnabled = ref<boolean>(false)
const loginAgreementMode = ref<'modal' | 'checkbox' | string>('modal')
const loginAgreementUpdatedAt = ref<string>('')
const loginAgreementRevision = ref<string>('')
const loginAgreementDocuments = ref<LoginAgreementDocument[]>([])
const agreementAccepted = ref<boolean>(false)
const showAgreementModal = ref<boolean>(false)

// Turnstile
const turnstileRef = ref<InstanceType<typeof TurnstileWidget> | null>(null)
const turnstileToken = ref<string>('')
const tencentCaptchaRandstr = ref<string>('')
// 动作触发式验证码（腾讯/阿里云）：提交、OAuth 启动时弹窗验证

// Promo code validation
const promoValidating = ref<boolean>(false)
const promoValidation = reactive({
  valid: false,
  invalid: false,
  bonusAmount: null as number | null,
  message: ''
})
let promoValidateTimeout: ReturnType<typeof setTimeout> | null = null

// Invitation code validation
const invitationValidating = ref<boolean>(false)
const invitationValidation = reactive({
  valid: false,
  invalid: false,
  message: ''
})
let invitationValidateTimeout: ReturnType<typeof setTimeout> | null = null

const formData = reactive({
  email: '',
  password: '',
  promo_code: '',
  invitation_code: '',
  aff_code: ''
})

const errors = reactive({
  email: '',
  password: '',
  confirmPassword: '',
  turnstile: '',
  invitation_code: ''
})

const validationToastMessage = computed(() =>
  errors.email ||
  errors.password ||
  errors.confirmPassword ||
  (invitationValidation.invalid ? invitationValidation.message : '') ||
  errors.invitation_code ||
  (promoValidation.invalid ? promoValidation.message : '') ||
  errors.turnstile ||
  ''
)

const showOAuthLogin = computed(
  () =>
    linuxdoOAuthEnabled.value ||
    wechatOAuthEnabled.value ||
    oidcOAuthEnabled.value ||
    githubOAuthEnabled.value ||
    googleOAuthEnabled.value
)

const emailFormVisible = computed(() => emailStep.value || (settingsLoaded.value && !showOAuthLogin.value))

const agreementGateActive = computed(
  () => loginAgreementEnabled.value && !agreementAccepted.value
)

const registrationActionDisabled = computed(
  () =>
    isLoading.value ||
    !settingsLoaded.value ||
    affiliateReferralResolving.value ||
    agreementGateActive.value
)

watch(validationToastMessage, (value, previousValue) => {
  if (value && value !== previousValue) {
    appStore.showError(value)
  }
})

function syncAffiliateReferralCode(): string {
  const code = resolveAffiliateReferralCode(route.query.aff, route.query.aff_code)
  if (code) {
    formData.aff_code = code
  }
  return code
}

function isLegacyAffiliateReferralEndpointError(error: unknown): boolean {
  const status = Number((error as { status?: unknown } | null)?.status)
  return status === 404 || status === 405
}

function applyConfirmedAffiliateReferralLock(locked: boolean): void {
  affiliateReferralLocked.value = confirmAffiliateReferralLock({ locked })
  if (affiliateReferralLocked.value) {
    formData.aff_code = ''
    affiliateReferralError.value = ''
  }
}

function enableLegacyAffiliateReferralFallback(): void {
  affiliateReferralLegacyFallback.value = true
  affiliateReferralLocked.value = false
  affiliateReferralError.value = ''
  syncAffiliateReferralCode()
}

async function refreshAffiliateReferralLock(): Promise<void> {
  const generation = ++affiliateReferralRequestGeneration
  affiliateReferralResolving.value = true
  affiliateReferralError.value = ''
  affiliateReferralLegacyFallback.value = false
  const queryCode = pickOAuthAffiliateCode(route.query.aff, route.query.aff_code)

  try {
    if (queryCode) {
      try {
        const result = await resolveAffiliateReferral(queryCode)
        if (generation !== affiliateReferralRequestGeneration) return
        applyConfirmedAffiliateReferralLock(result.valid && result.locked)
        if (!affiliateReferralLocked.value) {
          affiliateReferralError.value = t('auth.affiliateReferralInvalid')
        }
        return
      } catch (error) {
        if (generation !== affiliateReferralRequestGeneration) return
        if (isLegacyAffiliateReferralEndpointError(error)) {
          enableLegacyAffiliateReferralFallback()
          return
        }

        // Invalid links must not replace a valid lock that is already present.
        try {
          const status = await getAffiliateReferralStatus()
          if (generation !== affiliateReferralRequestGeneration) return
          applyConfirmedAffiliateReferralLock(status.locked)
          if (!affiliateReferralLocked.value) {
            affiliateReferralError.value = t('auth.affiliateReferralInvalid')
          }
          return
        } catch (statusError) {
          if (generation !== affiliateReferralRequestGeneration) return
          if (isLegacyAffiliateReferralEndpointError(statusError)) {
            enableLegacyAffiliateReferralFallback()
            return
          }
          affiliateReferralLocked.value = false
          affiliateReferralError.value = t('auth.affiliateReferralInvalid')
          return
        }
      }
    }

    try {
      const status = await getAffiliateReferralStatus()
      if (generation !== affiliateReferralRequestGeneration) return
      applyConfirmedAffiliateReferralLock(status.locked)
    } catch (error) {
      if (generation !== affiliateReferralRequestGeneration) return
      if (isLegacyAffiliateReferralEndpointError(error)) {
        enableLegacyAffiliateReferralFallback()
      } else {
        // A transient status failure must not block direct registration.
        affiliateReferralLocked.value = false
      }
    }
  } finally {
    if (generation === affiliateReferralRequestGeneration) {
      affiliateReferralResolving.value = false
    }
  }
}

// ==================== Lifecycle ====================

onMounted(async () => {
  void refreshAffiliateReferralLock()

  try {
    const settings = await getPublicSettings('registration')
    registrationEnabled.value = settings.registration_enabled
    emailVerifyEnabled.value = settings.email_verify_enabled
    promoCodeEnabled.value = settings.promo_code_enabled
    invitationCodeEnabled.value = settings.invitation_code_enabled
    affiliateEnabled.value = settings.affiliate_enabled
    applyCaptchaSettings(settings)
    siteName.value = settings.site_name || 'Passion'
    linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled
    wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
    oidcOAuthEnabled.value = settings.oidc_oauth_enabled
    oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
    githubOAuthEnabled.value = settings.github_oauth_enabled
    googleOAuthEnabled.value = settings.google_oauth_enabled
    registrationEmailSuffixWhitelist.value = normalizeRegistrationEmailSuffixWhitelist(
      settings.registration_email_suffix_whitelist || []
    )
    registrationQQNumericOnly.value = settings.registration_qq_numeric_only === true
    emailDomainQuotaEnabled.value = settings.registration_email_domain_quota_enabled === true
    applyLoginAgreementSettings(settings)

    // Read promo code from URL parameter only if promo code is enabled
    if (promoCodeEnabled.value) {
      const promoParam = route.query.promo as string
      if (promoParam) {
        formData.promo_code = promoParam
        // Validate the promo code from URL
        await validatePromoCodeDebounced(promoParam)
      }
    }
  } catch (error) {
    console.error('Failed to load public settings:', error)
    loginAgreementEnabled.value = false
    agreementAccepted.value = true
  } finally {
    settingsLoaded.value = true
  }
})

watch(
  () => [route.query.aff, route.query.aff_code],
  () => {
    void refreshAffiliateReferralLock()
  }
)

onUnmounted(() => {
  if (promoValidateTimeout) {
    clearTimeout(promoValidateTimeout)
  }
  if (invitationValidateTimeout) {
    clearTimeout(invitationValidateTimeout)
  }
})

// ==================== Login Agreement ====================

function applyLoginAgreementSettings(settings: {
  login_agreement_enabled?: boolean
  login_agreement_mode?: string
  login_agreement_updated_at?: string
  login_agreement_revision?: string
  login_agreement_documents?: LoginAgreementDocument[]
}): void {
  const documents = Array.isArray(settings.login_agreement_documents)
    ? settings.login_agreement_documents.filter((doc) => doc.title?.trim())
    : []
  loginAgreementDocuments.value = documents
  loginAgreementEnabled.value = settings.login_agreement_enabled === true && documents.length > 0
  loginAgreementMode.value = settings.login_agreement_mode === 'checkbox' ? 'checkbox' : 'modal'
  loginAgreementUpdatedAt.value = settings.login_agreement_updated_at || ''
  loginAgreementRevision.value =
    settings.login_agreement_revision ||
    `${loginAgreementUpdatedAt.value}:${documents.map((doc) => `${doc.id}:${doc.title}`).join('|')}`

  agreementAccepted.value = !loginAgreementEnabled.value || hasAcceptedLoginAgreement(loginAgreementRevision.value)
  showAgreementModal.value =
    loginAgreementEnabled.value && !agreementAccepted.value && loginAgreementMode.value !== 'checkbox'
}

function hasAcceptedLoginAgreement(revision: string): boolean {
  if (!revision) {
    return false
  }
  try {
    const raw = localStorage.getItem(LOGIN_AGREEMENT_STORAGE_KEY)
    if (!raw) {
      return false
    }
    const parsed = JSON.parse(raw) as { revision?: string }
    return parsed.revision === revision
  } catch {
    return false
  }
}

function acceptLoginAgreement(): void {
  if (loginAgreementRevision.value) {
    localStorage.setItem(
      LOGIN_AGREEMENT_STORAGE_KEY,
      JSON.stringify({
        revision: loginAgreementRevision.value,
        accepted_at: new Date().toISOString()
      })
    )
  }
  agreementAccepted.value = true
  showAgreementModal.value = false
}

function rejectLoginAgreement(): void {
  localStorage.removeItem(LOGIN_AGREEMENT_STORAGE_KEY)
  agreementAccepted.value = false
  showAgreementModal.value = false
}

// ==================== Promo Code Validation ====================

function handlePromoCodeInput(): void {
  const code = formData.promo_code.trim()

  // Clear previous validation
  promoValidation.valid = false
  promoValidation.invalid = false
  promoValidation.bonusAmount = null
  promoValidation.message = ''

  if (!code) {
    promoValidating.value = false
    return
  }

  // Debounce validation
  if (promoValidateTimeout) {
    clearTimeout(promoValidateTimeout)
  }

  promoValidateTimeout = setTimeout(() => {
    validatePromoCodeDebounced(code)
  }, 500)
}

async function validatePromoCodeDebounced(code: string): Promise<void> {
  if (!code.trim()) return

  promoValidating.value = true

  try {
    const result = await validatePromoCode(code)

    if (result.valid) {
      promoValidation.valid = true
      promoValidation.invalid = false
      promoValidation.bonusAmount = result.bonus_amount || 0
      promoValidation.message = ''
    } else {
      promoValidation.valid = false
      promoValidation.invalid = true
      promoValidation.bonusAmount = null
      // 根据错误码显示对应的翻译
      promoValidation.message = getPromoErrorMessage(result.error_code)
    }
  } catch (error) {
    console.error('Failed to validate promo code:', error)
    promoValidation.valid = false
    promoValidation.invalid = true
    promoValidation.message = t('auth.promoCodeInvalid')
  } finally {
    promoValidating.value = false
  }
}

function getPromoErrorMessage(errorCode?: string): string {
  switch (errorCode) {
    case 'PROMO_CODE_NOT_FOUND':
      return t('auth.promoCodeNotFound')
    case 'PROMO_CODE_EXPIRED':
      return t('auth.promoCodeExpired')
    case 'PROMO_CODE_DISABLED':
      return t('auth.promoCodeDisabled')
    case 'PROMO_CODE_MAX_USED':
      return t('auth.promoCodeMaxUsed')
    case 'PROMO_CODE_ALREADY_USED':
      return t('auth.promoCodeAlreadyUsed')
    default:
      return t('auth.promoCodeInvalid')
  }
}

// ==================== Invitation Code Validation ====================

function handleInvitationCodeInput(): void {
  const code = formData.invitation_code.trim()

  // Clear previous validation
  invitationValidation.valid = false
  invitationValidation.invalid = false
  invitationValidation.message = ''
  errors.invitation_code = ''

  if (!code) {
    return
  }

  // Debounce validation
  if (invitationValidateTimeout) {
    clearTimeout(invitationValidateTimeout)
  }

  invitationValidateTimeout = setTimeout(() => {
    validateInvitationCodeDebounced(code)
  }, 500)
}

async function validateInvitationCodeDebounced(code: string): Promise<void> {
  invitationValidating.value = true

  try {
    const result = await validateInvitationCode(code)

    if (result.valid) {
      invitationValidation.valid = true
      invitationValidation.invalid = false
      invitationValidation.message = ''
    } else {
      invitationValidation.valid = false
      invitationValidation.invalid = true
      invitationValidation.message = getInvitationErrorMessage(result.error_code)
    }
  } catch {
    invitationValidation.valid = false
    invitationValidation.invalid = true
    invitationValidation.message = t('auth.invitationCodeInvalid')
  } finally {
    invitationValidating.value = false
  }
}

function getInvitationErrorMessage(errorCode?: string): string {
  switch (errorCode) {
    case 'INVITATION_CODE_NOT_FOUND':
      return t('auth.invitationCodeInvalid')
    case 'INVITATION_CODE_INVALID':
      return t('auth.invitationCodeInvalid')
    case 'INVITATION_CODE_USED':
      return t('auth.invitationCodeInvalid')
    case 'INVITATION_CODE_DISABLED':
      return t('auth.invitationCodeInvalid')
    default:
      return t('auth.invitationCodeInvalid')
  }
}

// ==================== Turnstile Handlers ====================

function onTurnstileVerify(token: string, randstr = ''): void {
  turnstileToken.value = token
  tencentCaptchaRandstr.value = randstr
  errors.turnstile = ''
}

function onTurnstileExpire(): void {
  turnstileToken.value = ''
  tencentCaptchaRandstr.value = ''
  errors.turnstile = t('auth.turnstileExpired')
}

function onTurnstileError(): void {
  turnstileToken.value = ''
  tencentCaptchaRandstr.value = ''
  errors.turnstile = t('auth.turnstileFailed')
}

function resetCaptchaProof(): void {
  turnstileRef.value?.reset()
  turnstileToken.value = ''
  tencentCaptchaRandstr.value = ''
  errors.turnstile = ''
}

async function acquireActionProof(): Promise<boolean> {
  if (!actionCaptchaEnabled.value) return true

  const proof = await turnstileRef.value?.verifyAction()
  if (!proof) return false

  turnstileToken.value = proof.token
  tencentCaptchaRandstr.value = proof.randstr
  return true
}

async function handleOAuthStart(request: OAuthLoginStart): Promise<void> {
  if (registrationActionDisabled.value) return

  const cloudflareProof = turnstileEnabled.value ? turnstileToken.value : ''
  if (turnstileEnabled.value && !cloudflareProof) {
    errors.turnstile = t('auth.completeVerification')
    appStore.showError(errors.turnstile)
    return
  }
  if (!actionCaptchaEnabled.value && !cloudflareProof) {
    window.location.href = buildOAuthLoginStartURL(request)
    return
  }

  isLoading.value = true
  try {
    const proof = actionCaptchaEnabled.value
      ? await turnstileRef.value?.verifyAction()
      : { token: cloudflareProof, randstr: '' }
    if (!proof) return

    const result = await startOAuthLogin(
      request,
      tencentCaptchaEnabled.value
        ? {
            tencent_captcha_ticket: proof.token,
            tencent_captcha_randstr: proof.randstr
          }
        : { turnstile_token: proof.token }
    )
    window.location.href = result.authorize_url
  } catch (error: unknown) {
    errorMessage.value = extractI18nErrorMessage(
      error,
      t,
      'auth.errors',
      t('auth.turnstileFailed')
    )
    appStore.showError(errorMessage.value)
  } finally {
    resetCaptchaProof()
    isLoading.value = false
  }
}

// ==================== Validation ====================

function validateEmail(email: string): boolean {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email)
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

function validateForm(): boolean {
  // Reset errors
  errors.email = ''
  errors.password = ''
  errors.confirmPassword = ''
  errors.turnstile = ''
  errors.invitation_code = ''

  let isValid = true

  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.registerRequiredWarning'))
    if (loginAgreementMode.value !== 'checkbox') {
      showAgreementModal.value = true
    }
    return false
  }

  // Email validation
  if (!formData.email.trim()) {
    errors.email = t('auth.emailRequired')
    isValid = false
  } else if (!validateEmail(formData.email)) {
    errors.email = t('auth.invalidEmail')
    isValid = false
  } else if (
    registrationQQNumericOnly.value &&
    !isNumericQQRegistrationEmail(formData.email)
  ) {
    errors.email = t('auth.qqEmailNumericRequired')
    isValid = false
  } else if (
    !emailDomainQuotaEnabled.value &&
    !isRegistrationEmailSuffixAllowed(formData.email, registrationEmailSuffixWhitelist.value)
  ) {
    // 域名限量注册关闭时保持严格白名单预检；开启时交给后端按域名额度判定
    errors.email = buildEmailSuffixNotAllowedMessage()
    isValid = false
  }

  // Password validation
  if (!formData.password) {
    errors.password = t('auth.passwordRequired')
    isValid = false
  } else if (formData.password.length < 6) {
    errors.password = t('auth.passwordMinLength')
    isValid = false
  }

  // Confirm password validation
  if (!confirmPassword.value) {
    errors.confirmPassword = t('auth.confirmPasswordRequired')
    isValid = false
  } else if (formData.password !== confirmPassword.value) {
    errors.confirmPassword = t('auth.passwordsDoNotMatch')
    isValid = false
  }

  // Invitation code validation (required when enabled)
  if (invitationCodeEnabled.value) {
    if (!formData.invitation_code.trim()) {
      errors.invitation_code = t('auth.invitationCodeRequired')
      isValid = false
    }
  }

  // Turnstile validation
  if (turnstileEnabled.value && !turnstileToken.value) {
    errors.turnstile = t('auth.completeVerification')
    isValid = false
  }

  return isValid
}

// ==================== Form Handlers ====================

async function handleRegister(): Promise<void> {
  // Clear previous error
  errorMessage.value = ''

  // Validate form
  if (!validateForm()) {
    return
  }

  // Check promo code validation status
  if (formData.promo_code.trim()) {
    // If promo code is being validated, wait
    if (promoValidating.value) {
      errorMessage.value = t('auth.promoCodeValidating')
      return
    }
    // If promo code is invalid, block submission
    if (promoValidation.invalid) {
      errorMessage.value = t('auth.promoCodeInvalidCannotRegister')
      return
    }
  }

  // Check invitation code validation status (if enabled and code provided)
  if (invitationCodeEnabled.value) {
    // If still validating, wait
    if (invitationValidating.value) {
      errorMessage.value = t('auth.invitationCodeValidating')
      return
    }
    // If invitation code is invalid, block submission
    if (invitationValidation.invalid) {
      errorMessage.value = t('auth.invitationCodeInvalidCannotRegister')
      return
    }
    // If invitation code is required but not validated yet
    if (formData.invitation_code.trim() && !invitationValidation.valid) {
      errorMessage.value = t('auth.invitationCodeValidating')
      // Trigger validation
      await validateInvitationCodeDebounced(formData.invitation_code.trim())
      if (!invitationValidation.valid) {
        errorMessage.value = t('auth.invitationCodeInvalidCannotRegister')
        return
      }
    }
  }

  if (!(await acquireActionProof())) {
    return
  }

  isLoading.value = true

  try {
    const affCode = affiliateReferralLocked.value
      ? ''
      : formData.aff_code.trim() || loadAffiliateReferralCode()
    if (affCode) {
      formData.aff_code = affCode
    }

    // If email verification is enabled, redirect to verification page
    if (emailVerifyEnabled.value) {
      sessionStorage.removeItem('register_data')
      const registrationData = {
        email: formData.email.trim(),
        password: formData.password,
        promo_code: formData.promo_code || undefined,
        invitation_code: formData.invitation_code || undefined,
        affiliate_referral_locked: affiliateReferralLocked.value,
        ...(affCode ? { aff_code: affCode } : {})
      }
      const verification = await sendVerifyCode({
        email: registrationData.email,
        turnstile_token:
          turnstileEnabled.value || aliyunCaptchaEnabled.value ? turnstileToken.value : undefined,
        tencent_captcha_ticket: tencentCaptchaEnabled.value ? turnstileToken.value : undefined,
        tencent_captcha_randstr: tencentCaptchaEnabled.value ? tencentCaptchaRandstr.value : undefined
      })
      // Store registration data in sessionStorage
      sessionStorage.setItem(
        'register_data',
        JSON.stringify({
          ...registrationData,
          verification_code_expires_at: Date.now() + verification.countdown * 1000
        })
      )

      // Navigate to email verification page
      await router.push('/email-verify')
      return
    }

    // Otherwise, directly register
    await authStore.register({
      email: formData.email,
      password: formData.password,
      turnstile_token:
        turnstileEnabled.value || aliyunCaptchaEnabled.value ? turnstileToken.value : undefined,
      tencent_captcha_ticket: tencentCaptchaEnabled.value ? turnstileToken.value : undefined,
      tencent_captcha_randstr: tencentCaptchaEnabled.value ? tencentCaptchaRandstr.value : undefined,
      promo_code: formData.promo_code || undefined,
      invitation_code: formData.invitation_code || undefined,
      ...(affCode ? { aff_code: affCode } : {})
    })
    clearAffiliateReferralCode()

    // Show success toast
    appStore.showSuccess(t('auth.accountCreatedSuccess', { siteName: siteName.value }))

    // Redirect to dashboard
    await router.push('/dashboard')
  } catch (error: unknown) {
    // Handle registration error
    await refreshChallenge(error)
    errorMessage.value = buildRegistrationErrorMessage(error, t('auth.registrationFailed'))

    // Also show error toast
    appStore.showError(errorMessage.value)
  } finally {
    if (captchaEnabled.value) {
      resetCaptchaProof()
    }
    isLoading.value = false
  }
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
