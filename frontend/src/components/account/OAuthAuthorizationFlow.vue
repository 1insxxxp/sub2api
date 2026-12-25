<template>
  <section class="oauth-flow" :aria-labelledby="titleId">
    <h4 :id="titleId" :class="{ 'p-visually-hidden': hideTitle }">{{ oauthTitle }}</h4>
    <PRadioGroup v-if="methodOptions.length > 1" v-model="inputMethod" data-testid="oauth-input-method"
      :label="methodLabel ?? t('admin.accounts.inputMethod')" :options="methodOptions" orientation="horizontal" />

    <OAuthCredentialInput v-if="inputMethod === 'refresh_token' || inputMethod === 'mobile_refresh_token'"
      v-model="refreshTokenInput" label="Refresh Token" :rows="3" :count="reauthorizing ? 0 : parsedRefreshTokenCount"
      :description="reauthorizing ? t('admin.accounts.oauth.reauthorizeCredential') : t(getOAuthKey('refreshTokenDesc'))"
      :placeholder="reauthorizing ? 'Refresh Token' : t(getOAuthKey('refreshTokenPlaceholder'))"
      :help="reauthorizing ? undefined : batchHint(parsedRefreshTokenCount)" :loading="loading" :error="error"
      :action="credentialAction('validating', 'validateAndCreate')" @submit="handleValidateRefreshToken" />
    <OAuthCredentialInput v-else-if="inputMethod === 'sso_cookie'" v-model="ssoCookieInput" :rows="5"
      :label="t(getOAuthKey('ssoCookieLabel'))"
      :description="reauthorizing ? t('admin.accounts.oauth.reauthorizeCredential') : t(getOAuthKey('ssoCookieDesc'))"
      :placeholder="t(getOAuthKey(reauthorizing ? 'ssoCookieLabel' : 'ssoCookiePlaceholder'))"
      :help="reauthorizing ? undefined : t(getOAuthKey('ssoCookieHint'))"
      :count="reauthorizing ? 0 : parsedSSOCount" :loading="loading" :error="error"
      :action="credentialAction('convertingSSO', 'convertSSOAndCreate')" @submit="handleImportSSO" />
    <OAuthCredentialInput v-else-if="inputMethod === 'email_password'" v-model="emailPasswordInput" :rows="4"
      :label="t(getOAuthKey('emailPasswordInputLabel'))" :description="t(getOAuthKey('emailPasswordDesc'))"
      :placeholder="t(getOAuthKey('emailPasswordPlaceholder'))" :help="t(getOAuthKey('emailPasswordHint'))"
      :count="parsedEmailPasswordCount" :loading="loading" :error="error"
      :action="t(getOAuthKey(loading ? 'validating' : 'validateAndCreate'))" @submit="handleAuthorizePassword" />
    <OAuthCredentialInput v-else-if="inputMethod === 'codex_session' || inputMethod === 'agent_identity'"
      v-model="codexSessionInput" :rows="8" :count="parsedCodexSessionCount" :loading="loading" :error="error"
      :label="t(codexPrefix + 'InputLabel')" :description="t(codexPrefix + 'Desc')"
      :placeholder="t(codexPrefix + 'Placeholder')" :help="t(codexPrefix + 'Hint')"
      :action="t(loading ? 'admin.accounts.oauth.openai.validating' : 'admin.accounts.oauth.openai.codexSessionImportAndCreate')"
      @submit="handleImportCodexSession" />
    <OAuthCredentialInput v-else-if="inputMethod === 'codex_pat'" v-model="codexPATInput" :rows="3"
      :label="t('admin.accounts.oauth.openai.codexPatInputLabel')" :description="t('admin.accounts.oauth.openai.codexPatDesc')"
      :placeholder="t('admin.accounts.oauth.openai.codexPatPlaceholder')" :help="t('admin.accounts.oauth.openai.codexPatHint')"
      :loading="loading" :error="error"
      :action="t(loading ? 'admin.accounts.oauth.openai.validating' : 'admin.accounts.oauth.openai.codexPatImportAndCreate')"
      @submit="handleImportCodexPAT" />
    <OAuthCredentialInput v-else-if="inputMethod === 'cookie'" v-model="sessionKeyInput" :rows="3"
      :label="t('admin.accounts.oauth.sessionKey')" :description="t('admin.accounts.oauth.cookieAutoAuthDesc')"
      :placeholder="t(allowMultiple ? 'admin.accounts.oauth.sessionKeyPlaceholder' : 'admin.accounts.oauth.sessionKeyPlaceholderSingle')"
      :count="allowMultiple ? parsedKeyCount : 0" :help="allowMultiple ? batchHint(parsedKeyCount) : undefined"
      :loading="loading" :error="error" :action="t(loading ? 'admin.accounts.oauth.authorizing' : 'admin.accounts.oauth.startAutoAuth')"
      @submit="handleCookieAuth">
      <template v-if="showHelp">
        <PButton data-testid="oauth-cookie-help" variant="ghost" size="compact" class="oauth-help"
          :aria-label="t('admin.accounts.oauth.howToGetSessionKey')" :aria-expanded="showHelpDialog"
          :aria-controls="helpId" @click="showHelpDialog = !showHelpDialog">
          <PIcon :name="showHelpDialog ? 'chevronDown' : 'chevronRight'" />
          {{ t('admin.accounts.oauth.howToGetSessionKey') }}
        </PButton>
        <div v-show="showHelpDialog" :id="helpId" class="oauth-instructions">
          <ol>
            <li>{{ t('admin.accounts.oauth.step1') }}</li>
            <li>{{ t('admin.accounts.oauth.step2') }}</li>
            <li>{{ t('admin.accounts.oauth.step3') }}</li>
            <li>{{ t('admin.accounts.oauth.step4') }}</li>
            <li>{{ t('admin.accounts.oauth.step5') }}</li>
            <li>{{ t('admin.accounts.oauth.step6') }}</li>
          </ol>
          <p>{{ t('admin.accounts.oauth.sessionKeyFormat') }}</p>
        </div>
      </template>
    </OAuthCredentialInput>

    <div v-else-if="inputMethod === 'manual'" class="oauth-manual">
      <p>{{ oauthFollowSteps }}</p>
      <ol class="oauth-steps">
        <li>
          <h5 :id="urlLabelId">{{ oauthStep1GenerateUrl }}</h5>
          <template v-if="showProjectId && platform === 'gemini'">
            <PFormField v-slot="field" :label="t('admin.accounts.oauth.gemini.projectIdLabel')"
              :help="t('admin.accounts.oauth.gemini.projectIdHint')">
              <PInput :id="field.controlId" v-model="projectId" :aria-describedby="field.describedBy"
                :placeholder="t('admin.accounts.oauth.gemini.projectIdPlaceholder')" :spellcheck="false" />
            </PFormField>
            <a href="https://console.cloud.google.com/" target="_blank" rel="noopener noreferrer">
              {{ t('admin.accounts.oauth.gemini.howToGetProjectId') }}
            </a>
          </template>
          <PButton v-if="!authUrl" variant="primary" :loading="loading" data-testid="oauth-generate" @click="handleGenerateUrl">
            {{ loading ? t('admin.accounts.oauth.generating') : oauthGenerateAuthUrl }}
          </PButton>
          <template v-else>
            <div class="oauth-url">
              <PInput :model-value="authUrl" readonly :aria-labelledby="urlLabelId" data-testid="oauth-auth-url" />
              <PIconButton :icon="copied ? 'check' : 'copy'" :label="t(copied ? 'common.copied' : 'common.copy')"
                variant="secondary" data-testid="oauth-copy-url" @click="handleCopyUrl" />
              <span class="p-visually-hidden" role="status" aria-live="polite">{{ copied ? t('common.copied') : '' }}</span>
            </div>
            <PButton variant="ghost" size="compact" :loading="loading" data-testid="oauth-regenerate" @click="handleRegenerate">
              {{ t('admin.accounts.oauth.regenerate') }}
            </PButton>
          </template>
        </li>
        <li>
          <h5>{{ oauthStep2OpenUrl }}</h5>
          <p>{{ oauthOpenUrlDesc }}</p>
          <PInlineAlert v-if="showLocalCallbackNotice" tone="neutral">{{ oauthImportantNotice }}</PInlineAlert>
          <PInlineAlert v-else-if="showProxyWarning" tone="warning">{{ t('admin.accounts.oauth.proxyWarning') }}</PInlineAlert>
        </li>
        <li>
          <h5>{{ oauthStep3EnterCode }}</h5>
          <p>{{ oauthAuthCodeDesc }}</p>
          <PFormField v-slot="field" :label="oauthAuthCode" :help="oauthAuthCodeHint">
            <PTextarea :id="field.controlId" v-model="authCodeInput" :aria-describedby="field.describedBy"
              data-testid="oauth-auth-code" :placeholder="oauthAuthCodePlaceholder" :rows="3"
              autocomplete="off" autocapitalize="off" :spellcheck="false" />
          </PFormField>
          <PInlineAlert v-if="platform === 'gemini'" tone="warning" :title="t('admin.accounts.oauth.gemini.stateWarningTitle')">
            {{ t('admin.accounts.oauth.gemini.stateWarningDesc') }}
          </PInlineAlert>
          <PInlineAlert v-if="error" tone="danger" urgent>{{ error }}</PInlineAlert>
        </li>
      </ol>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, computed, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import { PButton, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PRadioGroup, PTextarea, type RadioOption } from '@/components/passion'
import OAuthCredentialInput from './OAuthCredentialInput.vue'
import type { AddMethod, AuthInputMethod } from '@/composables/useAccountOAuth'
import type { AccountPlatform } from '@/types'
import { adminAPI } from '@/api/admin'

interface Props {
  addMethod: AddMethod
  authUrl?: string
  sessionId?: string
  loading?: boolean
  error?: string
  hideTitle?: boolean
  reauthorizing?: boolean
  showHelp?: boolean
  showProxyWarning?: boolean
  allowMultiple?: boolean
  methodLabel?: string
  showCookieOption?: boolean // Whether to show cookie auto-auth option
  showRefreshTokenOption?: boolean // Whether to show refresh token input option (OpenAI only)
  showMobileRefreshTokenOption?: boolean // Whether to show mobile refresh token option (OpenAI only)
  showSessionTokenOption?: boolean
  showAccessTokenOption?: boolean
  showCodexSessionImportOption?: boolean
  showAgentIdentityOption?: boolean
  showCodexPatOption?: boolean
  showSsoOption?: boolean
  /** Grok email----password login (admin; password never persisted). */
  showEmailPasswordOption?: boolean
  showManualOption?: boolean
  initialInputMethod?: AuthInputMethod
  /**
   * Prefill for Grok email----password reauth. Password is never stored;
   * pass only the email (or "email----") so the operator types the password.
   */
  initialEmailPassword?: string
  platform?: AccountPlatform // Platform type for different UI/text
  showProjectId?: boolean // New prop to control project ID visibility
}

const props = withDefaults(defineProps<Props>(), {
  authUrl: '',
  sessionId: '',
  loading: false,
  error: '',
  showHelp: true,
  showProxyWarning: true,
  allowMultiple: false,
  showCookieOption: true,
  showRefreshTokenOption: false,
  showMobileRefreshTokenOption: false,
  showSessionTokenOption: false,
  showAccessTokenOption: false,
  showCodexSessionImportOption: false,
  showAgentIdentityOption: false,
  showCodexPatOption: false,
  showSsoOption: false,
  showEmailPasswordOption: false,
  showManualOption: true,
  initialInputMethod: 'manual',
  initialEmailPassword: '',
  platform: 'anthropic',
  showProjectId: true
})

const emit = defineEmits<{
  'generate-url': []
  'exchange-code': [code: string]
  'cookie-auth': [sessionKey: string]
  'validate-refresh-token': [refreshToken: string]
  'validate-mobile-refresh-token': [refreshToken: string]
  'validate-session-token': [sessionToken: string]
  'import-access-token': [accessToken: string]
  'import-codex-session': [content: string]
  'import-codex-pat': [accessToken: string]
  'import-sso': [content: string]
  'authorize-password': [emailPasswordInput: string]
  'update:inputMethod': [method: AuthInputMethod]
}>()

const { t } = useI18n()
const passwordAuthEnabled = ref(false)
const emailPasswordOptionEnabled = computed(
  () => props.showEmailPasswordOption && props.platform === 'grok' && passwordAuthEnabled.value
)

const showLocalCallbackNotice = computed(() => props.platform === 'openai' || props.platform === 'grok')

// Get translation key based on platform
const getOAuthKey = (key: string) => {
  if (props.platform === 'openai') return `admin.accounts.oauth.openai.${key}`
  if (props.platform === 'gemini') return `admin.accounts.oauth.gemini.${key}`
  if (props.platform === 'antigravity') return `admin.accounts.oauth.antigravity.${key}`
  if (props.platform === 'grok') return `admin.accounts.oauth.grok.${key}`
  return `admin.accounts.oauth.${key}`
}

function credentialAction(busyKey: string, createKey: string) {
  if (props.reauthorizing) return t(props.loading ? 'admin.accounts.oauth.verifying' : 'admin.accounts.oauth.completeAuth')
  return t(getOAuthKey(props.loading ? busyKey : createKey))
}

// Computed translations for current platform
const oauthTitle = computed(() => t(getOAuthKey('title')))
const oauthFollowSteps = computed(() => t(getOAuthKey('followSteps')))
const oauthStep1GenerateUrl = computed(() => t(getOAuthKey('step1GenerateUrl')))
const oauthGenerateAuthUrl = computed(() => t(getOAuthKey('generateAuthUrl')))
const oauthStep2OpenUrl = computed(() => t(getOAuthKey('step2OpenUrl')))
const oauthOpenUrlDesc = computed(() => t(getOAuthKey('openUrlDesc')))
const oauthStep3EnterCode = computed(() => t(getOAuthKey('step3EnterCode')))
const oauthAuthCodeDesc = computed(() => t(getOAuthKey('authCodeDesc')))
const oauthAuthCode = computed(() => t(getOAuthKey('authCode')))
const oauthAuthCodePlaceholder = computed(() => t(getOAuthKey('authCodePlaceholder')))
const oauthAuthCodeHint = computed(() => t(getOAuthKey('authCodeHint')))
const oauthImportantNotice = computed(() => {
  if (props.platform === 'openai') return t('admin.accounts.oauth.openai.importantNotice')
  if (props.platform === 'antigravity') return t('admin.accounts.oauth.antigravity.importantNotice')
  if (props.platform === 'grok') return t('admin.accounts.oauth.grok.importantNotice')
  return ''
})

// Local state
const inputMethod = ref<AuthInputMethod>(props.initialInputMethod)
const codexPrefix = computed(() => inputMethod.value === 'agent_identity'
  ? 'admin.accounts.oauth.openai.agentIdentity' : 'admin.accounts.oauth.openai.codexSession')
const authCodeInput = ref('')
const sessionKeyInput = ref('')
const refreshTokenInput = ref('')
const sessionTokenInput = ref('')
const codexSessionInput = ref('')
const codexPATInput = ref('')
const ssoCookieInput = ref('')
const emailPasswordInput = ref(props.initialEmailPassword || '')
const showHelpDialog = ref(false)
const oauthState = ref('')
const projectId = ref('')

watch(
  () => [props.platform, props.showEmailPasswordOption] as const,
  async ([platform, requested]) => {
    passwordAuthEnabled.value = false
    if (platform !== 'grok' || !requested) return
    try {
      const capabilities = await adminAPI.grok.getCapabilities()
      passwordAuthEnabled.value = capabilities.password_auth_enabled
    } catch {
      // Fail closed; the backend enforces the same capability.
    }
  },
  { immediate: true }
)

watch(emailPasswordOptionEnabled, (enabled) => {
  if (!enabled && inputMethod.value === 'email_password') inputMethod.value = 'manual'
})

const methodOptions = computed(() => {
  const options: RadioOption<AuthInputMethod>[] = []
  const add = (enabled: boolean, value: AuthInputMethod, key: string) => {
    if (enabled) options.push({ value, label: t(key) })
  }
  add(props.showManualOption, 'manual', 'admin.accounts.oauth.manualAuth')
  add(props.showCookieOption, 'cookie', 'admin.accounts.oauth.cookieAutoAuth')
  add(props.showRefreshTokenOption, 'refresh_token', getOAuthKey('refreshTokenAuth'))
  add(props.showSsoOption, 'sso_cookie', getOAuthKey('ssoCookieAuth'))
  add(emailPasswordOptionEnabled.value, 'email_password', getOAuthKey('emailPasswordAuth'))
  add(props.showMobileRefreshTokenOption, 'mobile_refresh_token', 'admin.accounts.oauth.openai.mobileRefreshTokenAuth')
  add(props.showSessionTokenOption, 'session_token', getOAuthKey('sessionTokenAuth'))
  add(props.showAccessTokenOption, 'access_token', 'admin.accounts.oauth.openai.accessTokenAuth')
  add(props.showCodexSessionImportOption, 'codex_session', 'admin.accounts.oauth.openai.codexSessionAuth')
  add(props.showAgentIdentityOption, 'agent_identity', 'admin.accounts.oauth.openai.agentIdentityAuth')
  add(props.showCodexPatOption, 'codex_pat', 'admin.accounts.oauth.openai.codexPatAuth')
  return options
})

const titleId = useId()
const helpId = useId()
const urlLabelId = useId()
const batchHint = (count: number) => count > 1 ? t('admin.accounts.oauth.batchCreateAccounts', { count }) : undefined

// Clipboard
const { copied, copyToClipboard } = useClipboard()

// Computed
const parsedKeyCount = computed(() => {
  return sessionKeyInput.value
    .split('\n')
    .map((k) => k.trim())
    .filter((k) => k).length
})

// Computed: count of refresh tokens entered
const parsedRefreshTokenCount = computed(() => {
  return refreshTokenInput.value
    .split('\n')
    .map((rt) => rt.trim())
    .filter((rt) => rt).length
})

const parsedCodexSessionCount = computed(() => {
  const trimmed = codexSessionInput.value.trim()
  if (!trimmed) return 0
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) return 1
  return trimmed
    .split('\n')
    .map((item) => item.trim())
    .filter((item) => item).length
})

const parsedSSOCount = computed(() => {
  return ssoCookieInput.value
    .split('\n')
    .map((item) => item.trim())
    .filter((item) => item).length
})

const parsedEmailPasswordCount = computed(() => {
  return emailPasswordInput.value
    .split('\n')
    .map((item) => item.trim())
    .filter((item) => item && item.includes('----')).length
})

const handleAuthorizePassword = () => {
  if (emailPasswordInput.value.trim()) {
    emit('authorize-password', emailPasswordInput.value)
  }
}

// Watchers
watch(() => props.initialInputMethod, (newVal) => {
  inputMethod.value = newVal
})

watch(
  () => props.initialEmailPassword,
  (newVal) => {
    // Only prefill when the field is empty so we never overwrite operator input.
    if (newVal && !emailPasswordInput.value.trim()) {
      emailPasswordInput.value = newVal
    }
  }
)

watch(inputMethod, (newVal) => {
  emit('update:inputMethod', newVal)
})

// Auto-extract code from callback URL (OpenAI/Gemini/Antigravity/Grok)
// e.g., http://localhost:8085/callback?code=xxx...&state=...
watch(authCodeInput, (newVal) => {
  if (props.platform !== 'openai' && props.platform !== 'gemini' && props.platform !== 'antigravity' && props.platform !== 'grok') return

  const trimmed = newVal.trim()
  // Check if it looks like a URL with code parameter
  if (trimmed.includes('code=')) {
    try {
      // Try to parse as URL
      const url = trimmed.includes('?') ? new URL(trimmed) : new URL(`http://localhost/callback?${trimmed.replace(/^\?/, '')}`)
      const code = url.searchParams.get('code')
      const stateParam = url.searchParams.get('state')
      if ((props.platform === 'openai' || props.platform === 'gemini' || props.platform === 'antigravity' || props.platform === 'grok') && stateParam) {
        oauthState.value = stateParam
      }
      if (code && code !== trimmed) {
        // Replace the input with just the code
        authCodeInput.value = code
      }
    } catch {
      // If URL parsing fails, try regex extraction
      const match = trimmed.match(/[?&]code=([^&]+)/)
      const stateMatch = trimmed.match(/[?&]state=([^&]+)/)
      if ((props.platform === 'openai' || props.platform === 'gemini' || props.platform === 'antigravity' || props.platform === 'grok') && stateMatch && stateMatch[1]) {
        oauthState.value = stateMatch[1]
      }
      if (match && match[1] && match[1] !== trimmed) {
        authCodeInput.value = match[1]
      }
    }
  }
})

// Methods
const handleGenerateUrl = () => {
  emit('generate-url')
}

const handleCopyUrl = () => {
  if (props.authUrl) {
    copyToClipboard(props.authUrl, false)
  }
}

const handleRegenerate = () => {
  authCodeInput.value = ''
  emit('generate-url')
}

const handleCookieAuth = () => {
  if (sessionKeyInput.value.trim()) {
    emit('cookie-auth', sessionKeyInput.value)
  }
}

const handleValidateRefreshToken = () => {
  if (refreshTokenInput.value.trim()) {
    if (inputMethod.value === 'mobile_refresh_token') {
      emit('validate-mobile-refresh-token', refreshTokenInput.value.trim())
    } else {
      emit('validate-refresh-token', refreshTokenInput.value.trim())
    }
  }
}

const handleImportCodexSession = () => {
  if (codexSessionInput.value.trim()) {
    emit('import-codex-session', codexSessionInput.value.trim())
  }
}

const handleImportCodexPAT = () => {
  if (codexPATInput.value.trim()) {
    emit('import-codex-pat', codexPATInput.value.trim())
  }
}

const handleImportSSO = () => {
  if (ssoCookieInput.value.trim()) {
    emit('import-sso', ssoCookieInput.value.trim())
  }
}

// Expose methods and state
defineExpose({
  authCode: authCodeInput,
  oauthState,
  projectId,
  sessionKey: sessionKeyInput,
  refreshToken: refreshTokenInput,
  sessionToken: sessionTokenInput,
  codexSession: codexSessionInput,
  codexPAT: codexPATInput,
  ssoCookie: ssoCookieInput,
  emailPassword: emailPasswordInput,
  inputMethod,
  reset: () => {
    authCodeInput.value = ''
    oauthState.value = ''
    projectId.value = ''
    sessionKeyInput.value = ''
    refreshTokenInput.value = ''
    sessionTokenInput.value = ''
    codexSessionInput.value = ''
    codexPATInput.value = ''
    ssoCookieInput.value = ''
    emailPasswordInput.value = ''
    inputMethod.value = props.initialInputMethod
    showHelpDialog.value = false
  }
})
</script>

<style scoped>
.oauth-flow, .oauth-steps > li { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); min-width: 0; }
.oauth-flow { font: var(--p-type-body); color: var(--p-color-text); overflow-wrap: anywhere; }
.oauth-flow h4 { font: var(--p-type-section); }
.oauth-flow h5 { font: var(--p-type-label); }
.oauth-manual p, .oauth-instructions { color: var(--p-color-text-secondary); white-space: pre-line; }
.oauth-instructions { font: var(--p-type-caption); }
.oauth-instructions ol { padding-inline-start: var(--p-space-20); list-style: decimal; }
.oauth-steps { counter-reset: step; }
.oauth-steps > li { border-top: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-16); margin-block-start: var(--p-space-16); counter-increment: step; }
.oauth-steps h5 { display: flex; align-items: baseline; gap: var(--p-space-8); }
.oauth-steps h5::before { content: counter(step, decimal-leading-zero); color: var(--p-color-text-secondary); font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.oauth-steps a { justify-self: start; display: inline-flex; align-items: center; min-height: var(--p-size-touch-target); color: var(--p-color-text-secondary); font: var(--p-type-caption); text-decoration: underline; text-underline-offset: 3px; }
.oauth-steps a:hover { color: var(--p-color-text); }
.oauth-steps a:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 3px; }
.oauth-url { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-8); }
.oauth-help, .oauth-steps > li > button { justify-self: start; max-width: 100%; white-space: normal; }
@media (max-width: 480px) {
  .oauth-steps > li > button[data-variant="primary"] { width: 100%; }
}
</style>
