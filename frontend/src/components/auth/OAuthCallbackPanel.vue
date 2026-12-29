<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PAvatar, PButton, PCheckbox, PFormField, PIcon, PInput, PPasswordInput, PSpinner } from '@/components/passion'

const props = defineProps<{
  provider: 'linuxdo' | 'dingtalk' | 'oidc' | 'wechat'
  providerName: string
  step: 'invitation' | 'adoption' | 'choice' | 'create' | 'bind' | 'totp' | 'none'
  processing: boolean
  busy: boolean
  adoptionRequired: boolean
  suggestedDisplayName: string
  suggestedAvatarUrl: string
  pendingEmail: string
  maskedEmail: string
  allowCreate?: boolean
}>()
const emit = defineEmits<{
  invite: []
  continue: []
  create: []
  bind: []
  login: []
  verify: []
}>()
const adoptDisplayName = defineModel<boolean>('adoptDisplayName', { required: true })
const adoptAvatar = defineModel<boolean>('adoptAvatar', { required: true })
const invitation = defineModel<string>('invitation', { required: true })
const email = defineModel<string>('email', { required: true })
const password = defineModel<string>('password', { required: true })
const totp = defineModel<string>('totp', { required: true })
const { t } = useI18n()
const wechat = computed(() => props.provider === 'wechat')
const textProvider = computed(() => wechat.value ? 'oidc' : props.provider)
</script>

<template>
  <div v-if="step !== 'none'" class="entry-form callback-panel" :aria-busy="busy">
    <section v-if="adoptionRequired && (suggestedDisplayName || suggestedAvatarUrl)" class="profile-options">
      <h2>{{ t('auth.oauthFlow.profileDetailsTitle', { providerName }) }}</h2>
      <p>{{ t('auth.oauthFlow.profileDetailsDescription', { providerName }) }}</p>
      <PCheckbox v-if="suggestedDisplayName" v-model="adoptDisplayName" :disabled="busy"
        :label="`${t('auth.oauthFlow.useDisplayName')} · ${suggestedDisplayName}`" />
      <div v-if="suggestedAvatarUrl" class="avatar-option">
        <PAvatar :src="suggestedAvatarUrl" :name="t('auth.oauthFlow.avatarAlt', { providerName })" :size="40" :decorative="false" />
        <PCheckbox v-model="adoptAvatar" :disabled="busy" :label="t('auth.oauthFlow.useAvatar')" />
        <details>
          <summary>{{ t('auth.oauthFlow.avatarAddress') }}</summary>
          <p>{{ suggestedAvatarUrl }}</p>
        </details>
      </div>
    </section>
    <template v-if="step === 'invitation'">
      <PFormField v-slot="field" :label="t('auth.invitationCodeLabel')"
        :help="t(`auth.${textProvider}.invitationRequired`, { providerName })">
        <PInput :id="field.controlId" v-model="invitation" type="text" :aria-describedby="field.describedBy"
          :placeholder="t('auth.invitationCodePlaceholder')" :disabled="busy" @keyup.enter="emit('invite')" />
      </PFormField>
      <slot name="challenge" />
      <PButton variant="primary" class="entry-submit" :disabled="!invitation.trim()" :loading="busy" @click="emit('invite')">
        {{ t(`auth.${textProvider}.${busy ? 'completing' : 'completeRegistration'}`) }}
      </PButton>
      <slot name="existing" />
    </template>
    <template v-else-if="step === 'adoption'">
      <p>{{ t('auth.oauthFlow.reviewProfileBeforeContinue', { providerName }) }}</p>
      <PButton variant="primary" class="entry-submit" :loading="busy" @click="emit('continue')">
        {{ t(busy ? 'common.processing' : 'auth.continue') }}
      </PButton>
    </template>
    <template v-else-if="step === 'choice'">
      <div>
        <h2>{{ t('auth.oauthFlow.chooseHowToContinue') }}</h2>
        <p>{{ !wechat && pendingEmail ? t('auth.oauthFlow.suggestedEmail', { email: pendingEmail }) : t('auth.oauthFlow.chooseAccountActionHint') }}</p>
      </div>
      <PButton :variant="wechat ? 'primary' : 'secondary'" :data-testid="`${provider}-choice-bind-existing`"
        :disabled="busy" @click="emit('bind')">
        <template #leading><PIcon name="login" /></template>{{ t('auth.oauthFlow.bindExistingAccount') }}
      </PButton>
      <PButton :variant="wechat ? 'secondary' : 'primary'" :data-testid="`${provider}-choice-create-account`"
        :disabled="busy" @click="emit('create')">{{ t('auth.oauthFlow.createNewAccount') }}</PButton>
    </template>
    <template v-else-if="step === 'create'">
      <p>{{ t('auth.oauthFlow.createAccountHint') }}</p>
      <slot name="registration" />
    </template>
    <template v-else-if="step === 'bind'">
      <p>{{ t(wechat ? 'auth.oauthFlow.bindSignInToExistingAccount' : 'auth.oauthFlow.bindLoginHint', { providerName }) }}</p>
      <slot name="current">
        <PFormField v-slot="field" :label="t('auth.emailLabel')">
          <PInput :id="field.controlId" v-model="email" :data-testid="`${provider}-bind-login-email`" type="email"
            autocomplete="username" :placeholder="t('auth.emailPlaceholder')" :disabled="busy" @keyup.enter="emit('login')" />
        </PFormField>
        <PFormField v-slot="field" :label="t('auth.passwordLabel')">
          <PPasswordInput :id="field.controlId" v-model="password" :data-testid="`${provider}-bind-login-password`"
            autocomplete="current-password" :placeholder="t('auth.passwordPlaceholder')" :disabled="busy"
            :controls="field.controlId"
            :show-label="t('auth.showPassword')" :hide-label="t('auth.hidePassword')" @keyup.enter="emit('login')" />
        </PFormField>
        <PButton variant="primary" class="entry-submit" :data-testid="`${provider}-bind-login-submit`" :loading="busy"
          :disabled="!email.trim() || !password" @click="emit('login')">{{ t(busy ? 'common.processing' : 'auth.oauthFlow.logInAndBind') }}</PButton>
      </slot>
    </template>
    <template v-else-if="step === 'totp'">
      <PFormField v-slot="field" :label="t('auth.verificationCode')"
        :help="t('auth.oauthFlow.totpHint', { providerName, account: maskedEmail || t('auth.oauthFlow.yourAccount') })">
        <PInput :id="field.controlId" v-model="totp" :data-testid="`${provider}-bind-login-totp`" :aria-describedby="field.describedBy"
          type="text" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456"
          :disabled="busy" @keyup.enter="emit('verify')" />
      </PFormField>
      <PButton variant="primary" class="entry-submit" :data-testid="`${provider}-bind-login-totp-submit`" :loading="busy"
        :disabled="totp.trim().length !== 6" @click="emit('verify')">{{ t(busy ? 'common.processing' : 'auth.oauthFlow.verifyAndContinue') }}</PButton>
    </template>
    <PButton v-if="allowCreate && step === 'bind'" :data-testid="`${provider}-return-to-create`"
      :disabled="busy" @click="emit('create')">
      {{ t(wechat ? 'auth.oauthFlow.createNewAccount' : 'auth.oauthFlow.useDifferentEmail') }}
    </PButton>
  </div>
  <div v-else-if="processing" class="callback-processing"><PSpinner :size="24" :label="t('common.processing')" announce /></div>
  <div v-else class="entry-form"><RouterLink to="/login" class="entry-link">{{ t('auth.backToLogin') }}</RouterLink></div>
</template>

<style scoped>
.callback-panel { overflow-wrap: anywhere; }
.callback-panel :deep(.p-button) { min-height: var(--p-size-touch-target); }
.callback-processing { display: flex; justify-content: center; }
.profile-options { display: grid; gap: var(--p-space-8); padding-bottom: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.profile-options :deep(.p-check) { justify-content: start; min-width: 0; }
.profile-options :deep(input[type=checkbox]) { flex-shrink: 0; }
.callback-panel h2 { font: var(--p-type-label); }
.callback-panel p { color: var(--p-color-text-secondary); font: var(--p-type-body); }
h2 + p { margin-top: var(--p-space-4); }
.avatar-option { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; column-gap: var(--p-space-12); }
.avatar-option details { grid-column: 2; }
.avatar-option summary { cursor: pointer; color: var(--p-color-text-secondary); font: var(--p-type-caption); padding-block: var(--p-space-12); }
.avatar-option p { font: var(--p-type-caption); }
</style>
