<template>
  <AuthLayout :title="t('auth.resetPasswordTitle')" :description="isSuccess || isInvalidLink ? undefined : t('auth.resetPasswordHint')">
    <div v-if="isInvalidLink" class="entry-form">
      <PInlineAlert tone="warning" :title="t('auth.invalidResetLink')">{{ t('auth.invalidResetLinkHint') }}</PInlineAlert>
      <RouterLink to="/forgot-password" class="entry-link">{{ t('auth.requestNewResetLink') }}</RouterLink>
    </div>
    <div v-else-if="isSuccess" class="entry-form">
      <PInlineAlert tone="success" :title="t('auth.passwordResetSuccess')">{{ t('auth.passwordResetSuccessHint') }}</PInlineAlert>
      <RouterLink to="/login" class="entry-link"><PIcon name="login" />{{ t('auth.signIn') }}</RouterLink>
    </div>
    <form v-else class="entry-form" :aria-busy="isLoading" @submit.prevent="handleSubmit">
      <PFormField id="email" :label="t('auth.emailLabel')">
        <PInput id="email" :model-value="email" type="email" readonly disabled />
      </PFormField>
      <PFormField id="password" v-slot="field" :label="t('auth.newPassword')" :error="errors.password">
        <PInput id="password" v-model="formData.password" :type="showPassword ? 'text' : 'password'" required
          autocomplete="new-password" :disabled="isLoading" :placeholder="t('auth.newPasswordPlaceholder')"
          :aria-invalid="field.invalid" :aria-describedby="field.describedBy">
          <template #suffix>
            <PIconButton :icon="showPassword ? 'eyeOff' : 'eye'" :label="t(showPassword ? 'auth.hidePassword' : 'auth.showPassword')"
              :aria-pressed="showPassword" aria-controls="password" :disabled="isLoading" @click="showPassword = !showPassword" />
          </template>
        </PInput>
      </PFormField>
      <PFormField id="confirmPassword" v-slot="field" :label="t('auth.confirmPassword')" :error="errors.confirmPassword">
        <PInput id="confirmPassword" v-model="formData.confirmPassword" :type="showConfirmPassword ? 'text' : 'password'" required
          autocomplete="new-password" :disabled="isLoading" :placeholder="t('auth.confirmPasswordPlaceholder')"
          :aria-invalid="field.invalid" :aria-describedby="field.describedBy">
          <template #suffix>
            <PIconButton :icon="showConfirmPassword ? 'eyeOff' : 'eye'" :label="t(showConfirmPassword ? 'auth.hidePassword' : 'auth.showPassword')"
              :aria-pressed="showConfirmPassword" aria-controls="confirmPassword" :disabled="isLoading" @click="showConfirmPassword = !showConfirmPassword" />
          </template>
        </PInput>
      </PFormField>
      <PInlineAlert v-if="errorMessage" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>
      <PButton type="submit" variant="primary" class="entry-submit" :loading="isLoading" :disabled="isLoading">
        <template #leading><PIcon name="checkCircle" /></template>
        {{ t(isLoading ? 'auth.resettingPassword' : 'auth.resetPassword') }}
      </PButton>
    </form>
    <template v-if="!isSuccess" #footer>
      <p>{{ t('auth.rememberedPassword') }}<RouterLink to="/login">{{ t('auth.signIn') }}</RouterLink></p>
    </template>
  </AuthLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AuthLayout } from '@/components/layout'
import { PButton, PFormField, PIcon, PIconButton, PInlineAlert, PInput } from '@/components/passion'
import { resetPassword } from '@/api/auth'

const { t } = useI18n()

const route = useRoute()

// ==================== State ====================

const isLoading = ref<boolean>(false)
const isSuccess = ref<boolean>(false)
const errorMessage = ref<string>('')
const showPassword = ref<boolean>(false)
const showConfirmPassword = ref<boolean>(false)

// URL parameters
const email = ref<string>('')
const token = ref<string>('')

const formData = reactive({
  password: '',
  confirmPassword: ''
})

const errors = reactive({
  password: '',
  confirmPassword: ''
})

// Check if the reset link is valid (has email and token)
const isInvalidLink = computed(() => !email.value || !token.value)

// ==================== Lifecycle ====================

onMounted(() => {
  // Get email and token from URL query parameters
  email.value = (route.query.email as string) || ''
  token.value = (route.query.token as string) || ''
})

// ==================== Validation ====================

function validateForm(): boolean {
  errors.password = ''
  errors.confirmPassword = ''

  let isValid = true

  // Password validation
  if (!formData.password) {
    errors.password = t('auth.passwordRequired')
    isValid = false
  } else if (formData.password.length < 6) {
    errors.password = t('auth.passwordMinLength')
    isValid = false
  }

  // Confirm password validation
  if (!formData.confirmPassword) {
    errors.confirmPassword = t('auth.confirmPasswordRequired')
    isValid = false
  } else if (formData.password !== formData.confirmPassword) {
    errors.confirmPassword = t('auth.passwordsDoNotMatch')
    isValid = false
  }

  return isValid
}

// ==================== Form Handlers ====================

async function handleSubmit(): Promise<void> {
  errorMessage.value = ''

  if (!validateForm()) {
    return
  }

  isLoading.value = true

  try {
    await resetPassword({
      email: email.value,
      token: token.value,
      new_password: formData.password
    })

    isSuccess.value = true
  } catch (error: unknown) {
    const err = error as { message?: string; response?: { data?: { detail?: string; code?: string } } }

    // Check for invalid/expired token error
    if (err.response?.data?.code === 'INVALID_RESET_TOKEN') {
      errorMessage.value = t('auth.invalidOrExpiredToken')
    } else if (err.response?.data?.detail) {
      errorMessage.value = err.response.data.detail
    } else if (err.message) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = t('auth.resetPasswordFailed')
    }
  } finally {
    isLoading.value = false
  }
}
</script>
